package task

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"datacenter/app"
	"datacenter/engine"

	"github.com/segmentio/kafka-go"
	"go.uber.org/zap"
)

type liveStats struct {
	writtenRows int64
	totalRows   int64
	lastCursor  string
	speed       float64
}

type worker struct {
	cfg       app.TaskConfig
	cancel    context.CancelFunc
	stopping  chan struct{}
	stopOnce  sync.Once
	done      chan struct{}
	rateLimit atomic.Int64
	batchSize atomic.Int64

	statsMu sync.Mutex
	stats   liveStats
}

func (w *worker) requestStop() {
	w.stopOnce.Do(func() { close(w.stopping) })
}

func (w *worker) setStats(written, total int64, cursor string, speed float64) {
	w.statsMu.Lock()
	w.stats.writtenRows = written
	w.stats.totalRows = total
	w.stats.lastCursor = cursor
	w.stats.speed = speed
	w.statsMu.Unlock()
}

func (w *worker) getStats() liveStats {
	w.statsMu.Lock()
	defer w.statsMu.Unlock()
	return w.stats
}

var (
	mu         sync.Mutex
	workers    = map[string]*worker{}
	rootCtx    context.Context
	rootCancel context.CancelFunc
	reg        *engine.Registry
)

func getRegistry() *engine.Registry {
	mu.Lock()
	defer mu.Unlock()
	return reg
}

// StartRuntime 初始化 TASK 运行时；将上次进程退出残留的 running 任务标记为 paused（不自动重跑）。
func StartRuntime(ctx context.Context, registry *engine.Registry) {
	mu.Lock()
	if rootCancel != nil {
		rootCancel()
		rootCancel = nil
	}
	rootCtx = ctx
	reg = registry
	mu.Unlock()

	list, err := app.ListTasks(ctx)
	if err != nil {
		app.Logger.Error("list tasks on start", zap.Error(err))
		return
	}
	for _, cfg := range list {
		if cfg.Status == app.TaskStatusRunning {
			if err := app.UpdateTaskState(ctx, cfg.Name, app.TaskStatusPaused, "服务重启，任务已自动暂停", "", ""); err != nil {
				app.Logger.Warn("mark stale running task paused", zap.String("name", cfg.Name), zap.Error(err))
			}
		}
	}
}

// WorkerRunning 返回任务 worker 是否正在运行。
func WorkerRunning(name string) bool {
	mu.Lock()
	defer mu.Unlock()
	_, ok := workers[strings.ToLower(name)]
	return ok
}

func getLiveStats(name string) (liveStats, bool) {
	mu.Lock()
	w, ok := workers[strings.ToLower(name)]
	mu.Unlock()
	if !ok {
		return liveStats{}, false
	}
	return w.getStats(), true
}

// StartWorker 启动一个 TASK worker。
func StartWorker(cfg app.TaskConfig) error {
	cfg.Name = strings.ToLower(cfg.Name)
	mu.Lock()
	defer mu.Unlock()
	if rootCtx == nil {
		rootCtx, rootCancel = context.WithCancel(context.Background())
	}
	if old, ok := workers[cfg.Name]; ok {
		delete(workers, cfg.Name)
		mu.Unlock()
		stopWorkerLocked(old)
		mu.Lock()
	}
	ctx, cancel := context.WithCancel(rootCtx)
	w := &worker{
		cfg:      cfg,
		cancel:   cancel,
		stopping: make(chan struct{}),
		done:     make(chan struct{}),
	}
	w.rateLimit.Store(cfg.RateLimit)
	bs := cfg.BatchSize
	if bs <= 0 {
		bs = 2000
	}
	w.batchSize.Store(bs)
	w.setStats(cfg.WrittenRows, cfg.TotalRows, cfg.LastCursor, 0)
	workers[cfg.Name] = w
	app.AddWorker()
	go func() {
		defer app.DoneWorker()
		defer func() {
			mu.Lock()
			if workers[cfg.Name] == w {
				delete(workers, cfg.Name)
			}
			mu.Unlock()
			close(w.done)
		}()
		runWorker(ctx, w)
	}()
	return nil
}

// StopWorker 停止指定 TASK worker。
func StopWorker(name string) {
	name = strings.ToLower(name)
	mu.Lock()
	w, ok := workers[name]
	if ok {
		delete(workers, name)
	}
	mu.Unlock()
	if !ok {
		return
	}
	stopWorkerLocked(w)
}

func updateWorkerRateLimit(name string, rateLimit, batchSize int64) {
	mu.Lock()
	w, ok := workers[strings.ToLower(name)]
	mu.Unlock()
	if !ok {
		return
	}
	w.rateLimit.Store(rateLimit)
	if batchSize > 0 {
		w.batchSize.Store(batchSize)
	}
}

func stopWorkerLocked(w *worker) {
	w.requestStop()
	w.cancel()
	<-w.done
}

type cdcEvent struct {
	Op     string         `json:"o"`
	Table  string         `json:"t"`
	TS     int64          `json:"s"`
	Before map[string]any `json:"b"`
	After  map[string]any `json:"a"`
}

func runWorker(ctx context.Context, w *worker) {
	cfg := w.cfg
	r := getRegistry()
	if r == nil {
		markFailed(cfg.Name, "服务还没准备好")
		return
	}
	srcEng, ok := r.Get(cfg.SrcDB)
	if !ok {
		markFailed(cfg.Name, fmt.Sprintf("找不到源引擎 %q", cfg.SrcDB))
		return
	}
	srcSQL, ok := engine.AsSQLAccess(srcEng)
	if !ok {
		markFailed(cfg.Name, fmt.Sprintf("源引擎 %q 不支持 SQL 查询", cfg.SrcDB))
		return
	}
	dstEng, ok := r.Get(cfg.DstDB)
	if !ok {
		markFailed(cfg.Name, fmt.Sprintf("找不到目标引擎 %q", cfg.DstDB))
		return
	}
	dstKafka, ok := engine.AsKafkaAccess(dstEng)
	if !ok {
		markFailed(cfg.Name, fmt.Sprintf("目标引擎 %q 不是 Kafka", cfg.DstDB))
		return
	}

	cursorCols, desc, _, err := parseCursorSpec(cfg.CursorCols)
	if err != nil {
		markFailed(cfg.Name, err.Error())
		return
	}

	db := srcSQL.SQLDB()
	totalRows := cfg.TotalRows
	writtenRows := cfg.WrittenRows
	lastCursorStr := cfg.LastCursor

	// 首次运行先统计总行数用于进度展示
	if totalRows == 0 && writtenRows == 0 {
		countSQL := fmt.Sprintf("SELECT COUNT(*) FROM `%s`", cfg.SrcTable)
		if cfg.WhereClause != "" {
			countSQL += fmt.Sprintf(" WHERE (%s)", cfg.WhereClause)
		}
		if err := db.QueryRowContext(ctx, countSQL).Scan(&totalRows); err != nil {
			if shouldStop(ctx, w.stopping) {
				return
			}
			markFailed(cfg.Name, fmt.Sprintf("统计总行数失败：%v", err))
			return
		}
		_ = app.UpdateTaskTotalRows(context.Background(), cfg.Name, totalRows)
		w.setStats(writtenRows, totalRows, lastCursorStr, 0)
	}

	var cursorVals []any
	if lastCursorStr != "" {
		cursorVals, err = decodeCursor(lastCursorStr)
		if err != nil {
			markFailed(cfg.Name, fmt.Sprintf("解析断点游标失败：%v", err))
			return
		}
		if len(cursorVals) != len(cursorCols) {
			markFailed(cfg.Name, "断点游标列数不匹配")
			return
		}
	}

	kw := &kafka.Writer{
		Addr:         kafka.TCP(dstKafka.KafkaBrokers()...),
		Topic:        cfg.Topic,
		Transport:    dstKafka.KafkaTransport(),
		Balancer:     &kafka.Hash{},
		RequiredAcks: kafka.RequireOne,
		Compression:  kafka.Snappy,
		BatchSize:    10000,
		BatchBytes:   32 << 20,
		BatchTimeout: 10 * time.Millisecond,
		Async:        false,
	}
	defer kw.Close()

	orderBy := buildOrderBy(cursorCols, desc)

	type preparedBatch struct {
		msgs       []kafka.Message
		nextCursor []any
		count      int
		isLast     bool
		err        error
	}

	// 读库+编码 与 写Kafka 流水线并发：预取最多 2 批，隐藏 DB 往返与 JSON 编码耗时；
	// 断点只在 Kafka 实际写完后才由主协程推进，确保暂停/退出绝不丢数据。
	readCtx, readCancel := context.WithCancel(ctx)
	defer readCancel()
	batchCh := make(chan preparedBatch, 2)

	go func() {
		defer close(batchCh)
		cur := cursorVals
		for {
			if shouldStop(readCtx, w.stopping) {
				return
			}
			bs := w.batchSize.Load()
			if bs <= 0 {
				bs = 2000
			}
			query, args := buildPageQuery(cfg.SrcTable, cfg.WhereClause, cursorCols, orderBy, desc, cur, bs)
			rows, err := db.QueryContext(readCtx, query, args...)
			if err != nil {
				if shouldStop(readCtx, w.stopping) {
					return
				}
				select {
				case batchCh <- preparedBatch{err: fmt.Errorf("查询源表数据失败：%w", err)}:
				case <-readCtx.Done():
				}
				return
			}
			msgs, nextCursor, count, scanErr := scanBatchToMessages(rows, cfg.SrcTable, cfg.KeyTemplate, cursorCols, int(bs))
			_ = rows.Close()
			if scanErr != nil {
				if shouldStop(readCtx, w.stopping) {
					return
				}
				select {
				case batchCh <- preparedBatch{err: fmt.Errorf("scan batch: %w", scanErr)}:
				case <-readCtx.Done():
				}
				return
			}
			isLast := int64(count) < bs
			cur = nextCursor
			select {
			case batchCh <- preparedBatch{msgs: msgs, nextCursor: nextCursor, count: count, isLast: isLast}:
			case <-readCtx.Done():
				return
			case <-w.stopping:
				return
			}
			if isLast || count == 0 {
				return
			}
		}
	}()

	lastPersist := time.Now()
	dirtyProgress := false
	flushProgress := func() {
		if !dirtyProgress {
			return
		}
		_ = app.UpdateTaskProgress(context.Background(), cfg.Name, writtenRows, lastCursorStr)
		lastPersist = time.Now()
		dirtyProgress = false
	}
	defer flushProgress()

	for b := range batchCh {
		if shouldStop(ctx, w.stopping) {
			return
		}
		if b.err != nil {
			markFailed(cfg.Name, b.err.Error())
			return
		}
		if b.count == 0 {
			flushProgress()
			now := time.Now().Format("2006-01-02 15:04:05")
			if writtenRows > totalRows {
				totalRows = writtenRows
				_ = app.UpdateTaskTotalRows(context.Background(), cfg.Name, totalRows)
			}
			w.setStats(writtenRows, totalRows, lastCursorStr, 0)
			_ = app.UpdateTaskState(context.Background(), cfg.Name, app.TaskStatusCompleted, "", "", now)
			app.Logger.Info("task completed",
				zap.String("name", cfg.Name),
				zap.Int64("written_rows", writtenRows))
			return
		}

		writeStart := time.Now()
		if err := writeKafkaBatch(ctx, w.stopping, kw, b.msgs); err != nil {
			if shouldStop(ctx, w.stopping) {
				return
			}
			markFailed(cfg.Name, fmt.Sprintf("写入 Kafka 失败：%v", err))
			return
		}

		writtenRows += int64(b.count)
		if encodedCursor, err := json.Marshal(b.nextCursor); err == nil {
			lastCursorStr = string(encodedCursor)
		}
		dirtyProgress = true
		if time.Since(lastPersist) >= time.Second {
			flushProgress()
		}

		// 限速控制（支持运行中动态调整）
		elapsed := time.Since(writeStart)
		rateLimit := w.rateLimit.Load()
		if rateLimit > 0 {
			minDur := time.Duration(float64(b.count) / float64(rateLimit) * float64(time.Second))
			if elapsed < minDur {
				if !sleep(ctx, w.stopping, minDur-elapsed) {
					return
				}
				elapsed = time.Since(writeStart)
			}
		}
		var speed float64
		if elapsed > 0 {
			speed = float64(b.count) / elapsed.Seconds()
		}
		w.setStats(writtenRows, totalRows, lastCursorStr, speed)

		if b.isLast {
			flushProgress()
			now := time.Now().Format("2006-01-02 15:04:05")
			if writtenRows > totalRows {
				totalRows = writtenRows
				_ = app.UpdateTaskTotalRows(context.Background(), cfg.Name, totalRows)
			}
			w.setStats(writtenRows, totalRows, lastCursorStr, 0)
			_ = app.UpdateTaskState(context.Background(), cfg.Name, app.TaskStatusCompleted, "", "", now)
			app.Logger.Info("task completed",
				zap.String("name", cfg.Name),
				zap.Int64("written_rows", writtenRows))
			return
		}
	}
}

func markFailed(name, msg string) {
	now := time.Now().Format("2006-01-02 15:04:05")
	_ = app.UpdateTaskState(context.Background(), name, app.TaskStatusFailed, msg, "", now)
	app.Logger.Error("task failed", zap.String("name", name), zap.String("error", msg))
}

func buildOrderBy(cursorCols []string, desc bool) string {
	dir := "ASC"
	if desc {
		dir = "DESC"
	}
	parts := make([]string, len(cursorCols))
	for i, c := range cursorCols {
		parts[i] = fmt.Sprintf("`%s` %s", c, dir)
	}
	return strings.Join(parts, ", ")
}

func buildPageQuery(table, whereClause string, cursorCols []string, orderBy string, desc bool, cursorVals []any, limit int64) (string, []any) {
	var conds []string
	var args []any
	if whereClause != "" {
		conds = append(conds, fmt.Sprintf("(%s)", whereClause))
	}
	op := ">"
	if desc {
		op = "<"
	}
	if len(cursorVals) > 0 {
		if len(cursorCols) == 1 {
			conds = append(conds, fmt.Sprintf("`%s` %s ?", cursorCols[0], op))
			args = append(args, cursorVals[0])
		} else {
			colList := make([]string, len(cursorCols))
			phList := make([]string, len(cursorCols))
			for i, c := range cursorCols {
				colList[i] = fmt.Sprintf("`%s`", c)
				phList[i] = "?"
				args = append(args, cursorVals[i])
			}
			conds = append(conds, fmt.Sprintf("(%s) %s (%s)", strings.Join(colList, ", "), op, strings.Join(phList, ", ")))
		}
	}
	var sb strings.Builder
	sb.WriteString("SELECT * FROM `")
	sb.WriteString(table)
	sb.WriteString("`")
	if len(conds) > 0 {
		sb.WriteString(" WHERE ")
		sb.WriteString(strings.Join(conds, " AND "))
	}
	sb.WriteString(" ORDER BY ")
	sb.WriteString(orderBy)
	sb.WriteString(" LIMIT ?")
	args = append(args, limit)
	return sb.String(), args
}

type colKind uint8

const (
	colKindOther colKind = iota
	colKindInt
	colKindFloat
)

func scanBatchToMessages(rows *sql.Rows, table, keyTmpl string, cursorCols []string, capHint int) ([]kafka.Message, []any, int, error) {
	cols, err := rows.Columns()
	if err != nil {
		return nil, nil, 0, err
	}
	colTypes, err := rows.ColumnTypes()
	if err != nil {
		return nil, nil, 0, err
	}
	kinds := make([]colKind, len(cols))
	for i, ct := range colTypes {
		if ct == nil {
			continue
		}
		dbType := strings.ToUpper(ct.DatabaseTypeName())
		switch {
		case strings.Contains(dbType, "INT"):
			kinds[i] = colKindInt
		case strings.Contains(dbType, "FLOAT"), strings.Contains(dbType, "DOUBLE"), strings.Contains(dbType, "DECIMAL"):
			kinds[i] = colKindFloat
		}
	}
	cursorIdx := make([]int, len(cursorCols))
	for i, cc := range cursorCols {
		found := -1
		for j, c := range cols {
			if strings.EqualFold(c, cc) {
				found = j
				break
			}
		}
		if found < 0 {
			return nil, nil, 0, fmt.Errorf("cursor column %q not found in result", cc)
		}
		cursorIdx[i] = found
	}

	rawVals := make([]any, len(cols))
	scanPtrs := make([]any, len(cols))
	for i := range rawVals {
		scanPtrs[i] = &rawVals[i]
	}

	if capHint < 64 {
		capHint = 64
	}
	msgs := make([]kafka.Message, 0, capHint)
	var lastCursor []any
	count := 0
	batchTS := time.Now().UnixMilli()

	for rows.Next() {
		for i := range rawVals {
			rawVals[i] = nil
		}
		if err := rows.Scan(scanPtrs...); err != nil {
			return nil, nil, count, err
		}
		rowMap := make(map[string]any, len(cols))
		for i, col := range cols {
			rowMap[col] = normalizeSQLValue(rawVals[i], kinds[i])
		}
		ev := cdcEvent{
			Op:     "c",
			Table:  table,
			TS:     batchTS,
			Before: nil,
			After:  rowMap,
		}
		val, err := json.Marshal(ev)
		if err != nil {
			return nil, nil, count, err
		}
		msg := kafka.Message{Value: val}
		if key := renderKey(keyTmpl, table, rowMap); key != "" {
			msg.Key = []byte(key)
		}
		msgs = append(msgs, msg)

		lastCursor = make([]any, len(cursorIdx))
		for i, idx := range cursorIdx {
			lastCursor[i] = rowMap[cols[idx]]
		}
		count++
	}
	if err := rows.Err(); err != nil {
		return nil, nil, count, err
	}
	return msgs, lastCursor, count, nil
}

func normalizeSQLValue(v any, kind colKind) any {
	if v == nil {
		return nil
	}
	switch x := v.(type) {
	case time.Time:
		return x.Format("2006-01-02 15:04:05")
	case []byte:
		s := string(x)
		switch kind {
		case colKindInt:
			if n, err := strconv.ParseInt(s, 10, 64); err == nil {
				return n
			}
			if u, err := strconv.ParseUint(s, 10, 64); err == nil {
				return u
			}
		case colKindFloat:
			if f, err := strconv.ParseFloat(s, 64); err == nil {
				return f
			}
		}
		return s
	default:
		return x
	}
}

func decodeCursor(raw string) ([]any, error) {
	dec := json.NewDecoder(bytes.NewReader([]byte(raw)))
	dec.UseNumber()
	var arr []any
	if err := dec.Decode(&arr); err != nil {
		return nil, err
	}
	for i, v := range arr {
		if num, ok := v.(json.Number); ok {
			if iv, err := num.Int64(); err == nil {
				arr[i] = iv
			} else if fv, err := num.Float64(); err == nil {
				arr[i] = fv
			} else {
				arr[i] = num.String()
			}
		}
	}
	return arr, nil
}

func writeKafkaBatch(ctx context.Context, stopping <-chan struct{}, w *kafka.Writer, msgs []kafka.Message) error {
	const chunkSize = 5000
	for start := 0; start < len(msgs); start += chunkSize {
		if shouldStop(ctx, stopping) {
			return fmt.Errorf("task stopped")
		}
		end := start + chunkSize
		if end > len(msgs) {
			end = len(msgs)
		}
		writeCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
		err := w.WriteMessages(writeCtx, msgs[start:end]...)
		cancel()
		if err != nil {
			return err
		}
	}
	return nil
}

func renderKey(tmpl, table string, row map[string]any) string {
	if tmpl == "" {
		return ""
	}
	var b strings.Builder
	b.Grow(len(tmpl) + 16)
	for i := 0; i < len(tmpl); {
		if tmpl[i] != '{' {
			b.WriteByte(tmpl[i])
			i++
			continue
		}
		j := strings.IndexByte(tmpl[i:], '}')
		if j < 0 {
			b.WriteString(tmpl[i:])
			break
		}
		j += i
		ph := tmpl[i+1 : j]
		switch {
		case ph == "table":
			b.WriteString(table)
		case strings.HasPrefix(ph, "."):
			if v, ok := row[ph[1:]]; ok && v != nil {
				b.WriteString(fmt.Sprint(v))
			}
		default:
			b.WriteByte('{')
			b.WriteString(ph)
			b.WriteByte('}')
		}
		i = j + 1
	}
	return b.String()
}

func shouldStop(ctx context.Context, stopping <-chan struct{}) bool {
	select {
	case <-stopping:
		return true
	default:
	}
	return ctx.Err() != nil
}

func sleep(ctx context.Context, stopping <-chan struct{}, d time.Duration) bool {
	if d <= 0 {
		return !shouldStop(ctx, stopping)
	}
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-t.C:
		return true
	case <-stopping:
		return false
	case <-ctx.Done():
		return false
	}
}

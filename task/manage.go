package task

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"sync"
	"time"

	"datacenter/app"
	"datacenter/engine"

	"go.uber.org/zap"
)

var (
	sqlSrcTypes = map[string]struct{}{
		"mysql": {},
		"tidb":  {},
	}
	reIdent  = regexp.MustCompile(`^[a-zA-Z_][a-zA-Z0-9_]*$`)
	reName   = regexp.MustCompile(`^[a-zA-Z0-9_.-]+$`)
	createMu sync.Mutex
)

// Item 是返回给前端的任务列表/详情项。
type Item struct {
	Name             string  `json:"name"`
	SrcDB            string  `json:"src_db"`
	SrcTable         string  `json:"src_table"`
	WhereClause      string  `json:"where_clause"`
	CursorCols       string  `json:"cursor_cols"`
	DstDB            string  `json:"dst_db"`
	Topic            string  `json:"topic"`
	KeyTemplate      string  `json:"key_template"`
	BatchSize        int64   `json:"batch_size"`
	RateLimit        int64   `json:"rate_limit"`
	TopicPartitions  int     `json:"topic_partitions"`
	TopicReplication int     `json:"topic_replication"`
	RetentionMS      string  `json:"retention_ms"`
	RetentionBytes   string  `json:"retention_bytes"`
	Status           string  `json:"status"`
	Active           bool    `json:"active"`
	TotalRows        int64   `json:"total_rows"`
	WrittenRows      int64   `json:"written_rows"`
	Progress         float64 `json:"progress"` // 0..100
	Speed            float64 `json:"speed"`    // rows/s
	LastCursor       string  `json:"last_cursor"`
	ErrorMsg         string  `json:"error_msg"`
	StartedAt        string  `json:"started_at"`
	FinishedAt       string  `json:"finished_at"`
	CreateTime       string  `json:"create_time"`
}

// CreateRequest 创建 TASK 的请求参数。
type CreateRequest struct {
	Name             string `json:"name"`
	SrcEngine        string `json:"src_engine"`
	SrcTable         string `json:"src_table"`
	WhereClause      string `json:"where_clause"`
	CursorCols       string `json:"cursor_cols"`
	DstEngine        string `json:"dst_engine"`
	Topic            string `json:"topic"`
	KeyTemplate      string `json:"key_template"`
	BatchSize        int64  `json:"batch_size"`
	RateLimit        int64  `json:"rate_limit"`
	TopicPartitions  int    `json:"topic_partitions"`
	TopicReplication int    `json:"topic_replication"`
	RetentionMS      string `json:"retention_ms"`
	RetentionBytes   string `json:"retention_bytes"`
}

func buildItem(c app.TaskConfig) Item {
	st, active := getLiveStats(c.Name)
	written := c.WrittenRows
	total := c.TotalRows
	cursor := c.LastCursor
	var speed float64
	if active {
		if st.writtenRows > written {
			written = st.writtenRows
		}
		if st.totalRows > 0 {
			total = st.totalRows
		}
		if st.lastCursor != "" {
			cursor = st.lastCursor
		}
		speed = st.speed
	}
	var progress float64
	if c.Status == app.TaskStatusCompleted {
		progress = 100
	} else if total > 0 {
		progress = float64(written) * 100 / float64(total)
		if progress > 100 {
			progress = 100
		}
	}
	parts, repl := normalizeTopicCreate(c.TopicPartitions, c.TopicReplication)
	return Item{
		Name:             c.Name,
		SrcDB:            c.SrcDB,
		SrcTable:         c.SrcTable,
		WhereClause:      c.WhereClause,
		CursorCols:       c.CursorCols,
		DstDB:            c.DstDB,
		Topic:            c.Topic,
		KeyTemplate:      c.KeyTemplate,
		BatchSize:        c.BatchSize,
		RateLimit:        c.RateLimit,
		TopicPartitions:  parts,
		TopicReplication: repl,
		RetentionMS:      c.RetentionMS,
		RetentionBytes:   c.RetentionBytes,
		Status:           c.Status,
		Active:           active,
		TotalRows:        total,
		WrittenRows:      written,
		Progress:         progress,
		Speed:            speed,
		LastCursor:       cursor,
		ErrorMsg:         c.ErrorMsg,
		StartedAt:        c.StartedAt,
		FinishedAt:       c.FinishedAt,
		CreateTime:       c.CreateTime,
	}
}

// List 返回全部 TASK 列表。
func List(ctx context.Context) ([]Item, error) {
	cfgs, err := app.ListTasks(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]Item, 0, len(cfgs))
	for _, c := range cfgs {
		out = append(out, buildItem(c))
	}
	return out, nil
}

// Get 返回单个 TASK 详情。
func Get(ctx context.Context, name string) (Item, error) {
	c, err := app.GetTask(ctx, name)
	if err != nil {
		return Item{}, err
	}
	return buildItem(c), nil
}

// Create 校验参数与索引后创建并启动 TASK。
func Create(ctx context.Context, req CreateRequest) error {
	createMu.Lock()
	defer createMu.Unlock()

	name := strings.ToLower(strings.TrimSpace(req.Name))
	if name == "" || !reName.MatchString(name) {
		return fmt.Errorf("任务名称 %q 格式不对，只能用字母、数字、下划线、点或短横线", req.Name)
	}
	srcName := strings.ToLower(strings.TrimSpace(req.SrcEngine))
	dstName := strings.ToLower(strings.TrimSpace(req.DstEngine))
	table := strings.TrimSpace(req.SrcTable)
	whereClause := strings.TrimSpace(req.WhereClause)
	topic := strings.TrimSpace(req.Topic)
	keyTmpl := strings.TrimSpace(req.KeyTemplate)

	if srcName == "" {
		return fmt.Errorf("请选择源引擎")
	}
	if !reIdent.MatchString(table) {
		return fmt.Errorf("源表名 %q 格式不对", table)
	}
	if strings.Contains(whereClause, ";") {
		return fmt.Errorf("WHERE 条件里不能包含分号 ;")
	}
	if dstName == "" {
		return fmt.Errorf("请选择目标 Kafka")
	}
	if topic == "" {
		return fmt.Errorf("请选择目标 Topic")
	}
	if req.RateLimit <= 0 {
		return fmt.Errorf("限速必须大于 0")
	}
	cursorCols, _, normalizedCursor, err := parseCursorSpec(req.CursorCols)
	if err != nil {
		return err
	}

	r := getRegistry()
	if r == nil {
		return fmt.Errorf("服务还没准备好，请稍后再试")
	}

	srcEng, ok := r.Get(srcName)
	if !ok {
		return fmt.Errorf("找不到源引擎 %q", srcName)
	}
	if _, ok := sqlSrcTypes[strings.ToLower(srcEng.Type())]; !ok {
		return fmt.Errorf("源引擎 %q 类型是 %q，只支持 mysql 或 tidb", srcName, srcEng.Type())
	}
	srcSQL, ok := engine.AsSQLAccess(srcEng)
	if !ok {
		return fmt.Errorf("源引擎 %q 不支持 SQL 查询", srcName)
	}

	dstEng, ok := r.Get(dstName)
	if !ok {
		return fmt.Errorf("找不到目标引擎 %q", dstName)
	}
	dstKafka, ok := engine.AsKafkaAccess(dstEng)
	if !ok {
		return fmt.Errorf("目标引擎 %q 不是 Kafka", dstName)
	}

	// 校验游标索引 + 最后一列唯一/主键约束 + WHERE 条件索引
	if err := validateCursorAndWhere(ctx, srcSQL, table, cursorCols, whereClause); err != nil {
		return err
	}

	// 校验目标 topic 必须已存在（不自动建 topic）
	if _, err := dstKafka.TopicPartitions(ctx, topic); err != nil {
		return fmt.Errorf("目标 Topic %q 不存在或无法访问：%w", topic, err)
	}

	batchSize := calcBatchSize(req.RateLimit)
	now := time.Now().Format("2006-01-02 15:04:05")
	cfg := app.TaskConfig{
		Name:        name,
		SrcDB:       srcName,
		SrcTable:    table,
		WhereClause: whereClause,
		CursorCols:  normalizedCursor,
		DstDB:       dstName,
		Topic:       topic,
		KeyTemplate: keyTmpl,
		BatchSize:   batchSize,
		RateLimit:   req.RateLimit,
		Status:      app.TaskStatusRunning,
		StartedAt:   now,
	}
	if err := app.AddTask(ctx, cfg); err != nil {
		return err
	}
	if err := StartWorker(cfg); err != nil {
		_ = app.DeleteTask(context.Background(), cfg.Name)
		return err
	}
	app.Logger.Info("task created",
		zap.String("name", cfg.Name),
		zap.String("src", cfg.SrcDB+"."+cfg.SrcTable),
		zap.String("cursor", cfg.CursorCols),
		zap.String("dst", cfg.DstDB+"."+cfg.Topic),
		zap.Int64("rate_limit", cfg.RateLimit))
	return nil
}

// Pause 暂停运行中的 TASK；已完成的任务禁止暂停。
func Pause(ctx context.Context, name string) error {
	createMu.Lock()
	defer createMu.Unlock()

	cfg, err := app.GetTask(ctx, name)
	if err != nil {
		return err
	}
	if cfg.Status == app.TaskStatusCompleted {
		return fmt.Errorf("任务 %q 已经完成了，不能暂停", cfg.Name)
	}
	if cfg.Status != app.TaskStatusRunning {
		return fmt.Errorf("任务 %q 当前状态是 %s，只有运行中的任务才能暂停", cfg.Name, cfg.Status)
	}
	StopWorker(cfg.Name)
	if err := app.UpdateTaskState(ctx, cfg.Name, app.TaskStatusPaused, "", "", ""); err != nil {
		return err
	}
	app.Logger.Info("task paused", zap.String("name", cfg.Name))
	return nil
}

// Resume 恢复已暂停或失败的 TASK；已完成的任务禁止恢复。
func Resume(ctx context.Context, name string) error {
	createMu.Lock()
	defer createMu.Unlock()

	cfg, err := app.GetTask(ctx, name)
	if err != nil {
		return err
	}
	if cfg.Status == app.TaskStatusCompleted {
		return fmt.Errorf("任务 %q 已经完成了，不能恢复", cfg.Name)
	}
	if cfg.Status == app.TaskStatusRunning && WorkerRunning(cfg.Name) {
		return nil
	}
	cfg.Status = app.TaskStatusRunning
	cfg.ErrorMsg = ""
	if err := app.UpdateTaskState(ctx, cfg.Name, app.TaskStatusRunning, "", "", ""); err != nil {
		return err
	}
	if err := StartWorker(cfg); err != nil {
		return err
	}
	app.Logger.Info("task resumed", zap.String("name", cfg.Name))
	return nil
}

// Drop 停止（如在运行）并删除 TASK 记录。
func Drop(ctx context.Context, name string) error {
	createMu.Lock()
	defer createMu.Unlock()

	cfg, err := app.GetTask(ctx, name)
	if err != nil {
		return err
	}
	StopWorker(cfg.Name)
	if err := app.DeleteTask(ctx, cfg.Name); err != nil {
		return err
	}
	app.Logger.Info("task dropped", zap.String("name", cfg.Name))
	return nil
}

// UpdateRateLimit 修改 TASK 限速（必须 > 0，已完成任务不可修改；运行中即时生效）。
func UpdateRateLimit(ctx context.Context, name string, rateLimit int64) error {
	createMu.Lock()
	defer createMu.Unlock()

	if rateLimit <= 0 {
		return fmt.Errorf("限速必须大于 0")
	}
	cfg, err := app.GetTask(ctx, name)
	if err != nil {
		return err
	}
	if cfg.Status == app.TaskStatusCompleted {
		return fmt.Errorf("任务 %q 已经完成了，不能修改限速", cfg.Name)
	}
	batchSize := calcBatchSize(rateLimit)
	if err := app.UpdateTaskRateLimit(ctx, cfg.Name, rateLimit, batchSize); err != nil {
		return err
	}
	updateWorkerRateLimit(cfg.Name, rateLimit, batchSize)
	app.Logger.Info("task rate_limit updated",
		zap.String("name", cfg.Name),
		zap.Int64("rate_limit", rateLimit),
		zap.Int64("batch_size", batchSize))
	return nil
}

func parseCursorSpec(raw string) (cols []string, desc bool, normalized string, err error) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return nil, false, "", fmt.Errorf("请填写游标列（例如 id、id desc 或 a,b desc）")
	}
	// 检查末尾是否指定了排序方向 asc / desc（如 "a,b desc" 等价于 "a desc, b desc"）
	fields := strings.Fields(s)
	if len(fields) >= 2 {
		last := strings.ToLower(fields[len(fields)-1])
		if last == "asc" || last == "desc" {
			desc = last == "desc"
			s = strings.TrimSpace(strings.Join(fields[:len(fields)-1], " "))
		}
	}
	parts := strings.Split(s, ",")
	seen := map[string]struct{}{}
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		col := strings.TrimSpace(p)
		if col == "" {
			continue
		}
		if !reIdent.MatchString(col) {
			return nil, false, "", fmt.Errorf("游标列名 %q 格式不对", col)
		}
		low := strings.ToLower(col)
		if _, dup := seen[low]; dup {
			return nil, false, "", fmt.Errorf("游标列重复了：%q", col)
		}
		seen[low] = struct{}{}
		out = append(out, col)
	}
	if len(out) == 0 {
		return nil, false, "", fmt.Errorf("请填写游标列（例如 id、id desc 或 a,b desc）")
	}
	dir := "asc"
	if desc {
		dir = "desc"
	}
	return out, desc, strings.Join(out, ",") + " " + dir, nil
}

type tableIndex struct {
	name      string
	nonUnique int
	cols      []string
}

func validateCursorAndWhere(ctx context.Context, srcSQL engine.SQLAccess, table string, cursorCols []string, whereClause string) error {
	schema := strings.TrimSpace(srcSQL.DataSource().Database)
	if schema == "" {
		return fmt.Errorf("source engine has empty database")
	}
	db := srcSQL.SQLDB()

	// 1. 读取表索引
	rows, err := db.QueryContext(ctx, `
		SELECT INDEX_NAME, NON_UNIQUE, COLUMN_NAME
		FROM information_schema.STATISTICS
		WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ?
		ORDER BY INDEX_NAME, SEQ_IN_INDEX`, schema, table)
	if err != nil {
		return fmt.Errorf("query table indexes: %w", err)
	}
	defer rows.Close()

	idxMap := map[string]*tableIndex{}
	var indexes []*tableIndex
	for rows.Next() {
		var idxName, colName string
		var nonUnique int
		if err := rows.Scan(&idxName, &nonUnique, &colName); err != nil {
			return fmt.Errorf("scan table index: %w", err)
		}
		idx, ok := idxMap[idxName]
		if !ok {
			idx = &tableIndex{name: idxName, nonUnique: nonUnique}
			idxMap[idxName] = idx
			indexes = append(indexes, idx)
		}
		idx.cols = append(idx.cols, colName)
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("read table indexes: %w", err)
	}
	if len(indexes) == 0 {
		return fmt.Errorf("表 %q 不存在或者没有任何索引", table)
	}

	// 1a. 游标列必须是某个索引的前缀且顺序完全一致
	hasOrderIndex := false
	for _, idx := range indexes {
		if len(idx.cols) < len(cursorCols) {
			continue
		}
		match := true
		for i, c := range cursorCols {
			if !strings.EqualFold(idx.cols[i], c) {
				match = false
				break
			}
		}
		if match {
			hasOrderIndex = true
			break
		}
	}
	if !hasOrderIndex {
		return fmt.Errorf("游标列（%s）在表 %q 上没有对应的索引（组合游标必须是组合索引的最左前缀，且顺序要一致）",
			strings.Join(cursorCols, ","), table)
	}

	// 1b. 游标最后一列必须有单列 UNIQUE 索引或主键索引（PRIMARY）
	lastCol := cursorCols[len(cursorCols)-1]
	lastColUnique := false
	for _, idx := range indexes {
		if idx.nonUnique == 0 && len(idx.cols) == 1 && strings.EqualFold(idx.cols[0], lastCol) {
			lastColUnique = true
			break
		}
	}
	if !lastColUnique {
		return fmt.Errorf("游标最后一列 %q 必须有唯一索引（UNIQUE）或主键索引（PRIMARY KEY）", lastCol)
	}

	// 2. WHERE 条件必须命中索引
	if whereClause != "" {
		if err := validateWhereUsesIndex(ctx, db, table, whereClause); err != nil {
			return err
		}
	}
	return nil
}

func validateWhereUsesIndex(ctx context.Context, db *sql.DB, table, whereClause string) error {
	q := fmt.Sprintf("EXPLAIN SELECT 1 FROM `%s` WHERE (%s) LIMIT 1", table, whereClause)
	rows, err := db.QueryContext(ctx, q)
	if err != nil {
		return fmt.Errorf("WHERE 条件语法有误或无法校验索引：%w", err)
	}
	defer rows.Close()

	cols, err := rows.Columns()
	if err != nil {
		return fmt.Errorf("explain columns: %w", err)
	}
	colIdx := map[string]int{}
	for i, c := range cols {
		colIdx[strings.ToLower(c)] = i
	}

	// 区分 MySQL EXPLAIN 与 TiDB EXPLAIN
	_, hasMySQLKey := colIdx["key"]
	_, hasMySQLType := colIdx["type"]
	_, hasTiDBAccess := colIdx["access object"]

	vals := make([]sql.RawBytes, len(cols))
	ptrs := make([]any, len(cols))
	for i := range vals {
		ptrs[i] = &vals[i]
	}

	rowCount := 0
	mysqlIndexed := false
	tidbFullScan := false
	tidbIndexed := false

	for rows.Next() {
		if err := rows.Scan(ptrs...); err != nil {
			return fmt.Errorf("scan explain: %w", err)
		}
		rowCount++
		if hasMySQLKey && hasMySQLType {
			keyVal := strings.TrimSpace(string(vals[colIdx["key"]]))
			typeVal := strings.ToUpper(strings.TrimSpace(string(vals[colIdx["type"]])))
			extraVal := ""
			if idx, ok := colIdx["extra"]; ok {
				extraVal = strings.ToLower(string(vals[idx]))
			}
			// Impossible WHERE（如 1=0）或命中索引且非 ALL
			if strings.Contains(extraVal, "impossible where") {
				mysqlIndexed = true
			} else if keyVal != "" && typeVal != "ALL" {
				mysqlIndexed = true
			}
		} else if hasTiDBAccess {
			idVal := strings.TrimSpace(string(vals[colIdx["id"]]))
			accVal := strings.ToLower(strings.TrimSpace(string(vals[colIdx["access object"]])))
			if strings.Contains(idVal, "TableFullScan") {
				tidbFullScan = true
			}
			if strings.Contains(idVal, "IndexRangeScan") ||
				strings.Contains(idVal, "IndexLookUp") ||
				strings.Contains(idVal, "Point_Get") ||
				strings.Contains(idVal, "Batch_Point_Get") ||
				strings.Contains(idVal, "TableRangeScan") ||
				strings.Contains(accVal, "index:") {
				tidbIndexed = true
			}
		}
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("read explain: %w", err)
	}
	if rowCount == 0 {
		return fmt.Errorf("无法校验 WHERE 条件是否走索引（执行计划为空）")
	}
	if hasMySQLKey && hasMySQLType {
		if !mysqlIndexed {
			return fmt.Errorf("WHERE 条件没有走到索引，禁止全表扫描，请改用带索引的字段")
		}
		return nil
	}
	if hasTiDBAccess {
		if tidbFullScan || !tidbIndexed {
			return fmt.Errorf("WHERE 条件没有走到索引，禁止全表扫描，请改用带索引的字段")
		}
		return nil
	}
	return errors.New("无法从 EXPLAIN 结果判断 WHERE 条件是否走索引")
}

func calcBatchSize(rateLimit int64) int64 {
	if rateLimit <= 0 {
		return 5000
	}
	if rateLimit <= 2000 {
		if rateLimit < 100 {
			return 100
		}
		return rateLimit
	}
	bs := rateLimit / 2
	if bs < 2000 {
		bs = 2000
	}
	if bs > 10000 {
		bs = 10000
	}
	return bs
}

func normalizeTopicCreate(parts, repl int) (int, int) {
	if parts < 1 {
		parts = 3
	}
	if repl < 1 {
		repl = 1
	}
	return parts, repl
}

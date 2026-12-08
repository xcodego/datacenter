package cdc

import (
	"context"
	"database/sql"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"datacenter/app"
	"datacenter/engine"

	"github.com/go-mysql-org/go-mysql/mysql"
	"github.com/go-mysql-org/go-mysql/replication"
	"github.com/segmentio/kafka-go"
	"go.uber.org/zap"
)

func runMySQLCDC(ctx context.Context, stopping <-chan struct{}, cfg app.CDCConfig, src engine.SQLAccess, w *kafka.Writer) (string, error) {
	ds := src.DataSource()
	schema := strings.TrimSpace(ds.Database)
	if schema == "" {
		return "", fmt.Errorf("mysql source %s has empty database", cfg.SrcDB)
	}
	pos, err := mysqlStartPos(ctx, cfg, src)
	if err != nil {
		return "", err
	}
	host, port, err := ds.HostPort(3306)
	if err != nil {
		return "", err
	}
	tlsCfg, err := ds.BuildTLSConfig()
	if err != nil {
		return "", err
	}
	syncer := replication.NewBinlogSyncer(replication.BinlogSyncerConfig{
		ServerID:        serverID(cfg.Name),
		Flavor:          "mysql",
		Host:            host,
		Port:            uint16(port),
		User:            ds.User,
		Password:        ds.Password,
		TLSConfig:       tlsCfg,
		HeartbeatPeriod: 30 * time.Second,
		ReadTimeout:     90 * time.Second,
		UseDecimal:      true,
		ParseTime:       true,
		RowsEventDecodeFunc: func(event *replication.RowsEvent, data []byte) error {
			pos, err := event.DecodeHeader(data)
			if err != nil {
				return err
			}
			if event.Table == nil || !schemaMatch(event.Table.Schema, schema) {
				return nil
			}
			return event.DecodeData(pos, data)
		},
	})
	defer syncer.Close()

	streamer, err := syncer.StartSync(pos)
	if err != nil {
		return "", fmt.Errorf("start binlog sync: %w", err)
	}
	app.Logger.Info("cdc mysql binlog started",
		zap.String("name", cfg.Name), zap.String("src", cfg.SrcDB), zap.String("schema", schema),
		zap.String("file", pos.Name), zap.Uint32("pos", pos.Pos), zap.String("topic", cfg.Topic))

	colCache := map[string][]string{}
	curFile := pos.Name
	var lastSave time.Time
	// writtenPos：已成功写出（或无可写事件已安全跳过）的点位；未写出缓冲对应点位可丢，靠重启从 writtenPos 重放。
	var writtenPos mysql.Position
	var pendingPos mysql.Position // 当前 outBuf 覆盖到的最高点位
	var (
		outBuf       []kafka.Message
		pendingSince time.Time
		flushEvery   = 50 * time.Millisecond
	)
	const flushSize = 200
	checkpointOf := func() string {
		if writtenPos.Name == "" {
			return ""
		}
		return formatCheckpoint(writtenPos)
	}
	flushOut := func(force bool) error {
		if len(outBuf) == 0 {
			return nil
		}
		if !force && len(outBuf) < flushSize && time.Since(pendingSince) < flushEvery {
			return nil
		}
		if err := publishMessages(ctx, stopping, w, outBuf); err != nil {
			return err
		}
		outBuf = outBuf[:0]
		pendingSince = time.Time{}
		writtenPos = pendingPos
		return nil
	}
	// advanceWritten 在无待写缓冲时推进点位（rotate / 无输出事件）；有缓冲时不能越过未写出数据。
	advanceWritten := func(p mysql.Position) {
		if p.Name == "" || len(outBuf) > 0 {
			return
		}
		writtenPos = p
		pendingPos = p
	}

	for {
		if shouldStop(ctx, stopping) {
			// 丢弃未写出缓冲；只带回已写出点位。
			return checkpointOf(), nil
		}
		var (
			evCtx    context.Context
			evCancel context.CancelFunc
		)
		if len(outBuf) == 0 {
			evCtx, evCancel = eventWait(ctx, stopping)
		} else {
			evCtx, evCancel = context.WithTimeout(ctx, flushEvery)
		}
		ev, err := streamer.GetEvent(evCtx)
		evCancel()
		if err != nil {
			if shouldStop(ctx, stopping) {
				return checkpointOf(), nil
			}
			if len(outBuf) > 0 && (evCtx.Err() != nil || isTimeoutErr(err)) {
				if err := flushOut(true); err != nil {
					return checkpointOf(), err
				}
				continue
			}
			if err := flushOut(true); err != nil {
				app.Logger.Error("cdc write flush failed", zap.String("name", cfg.Name), zap.Error(err))
			}
			return checkpointOf(), err
		}
		switch e := ev.Event.(type) {
		case *replication.RotateEvent:
			if err := flushOut(true); err != nil {
				return checkpointOf(), err
			}
			curFile = string(e.NextLogName)
			advanceWritten(mysql.Position{Name: curFile, Pos: uint32(e.Position)})
		case *replication.RowsEvent:
			tm := e.Table
			if tm == nil || !schemaMatch(tm.Schema, schema) {
				continue
			}
			if len(e.Rows) == 0 {
				continue
			}
			cols := columnNames(context.WithoutCancel(ctx), src.SQLDB(), tm, colCache)
			msgs, err := encodeMySQLRows(cfg.KeyTemplate, tm, cols, e, ev.Header.EventType, ev.Header.Timestamp)
			if err != nil {
				return checkpointOf(), err
			}
			outBuf = append(outBuf, msgs...)
			if pendingSince.IsZero() {
				pendingSince = time.Now()
			}
			pendingPos = mysql.Position{Name: curFile, Pos: ev.Header.LogPos}
			if err := flushOut(false); err != nil {
				return checkpointOf(), err
			}
		default:
			if err := flushOut(false); err != nil {
				return checkpointOf(), err
			}
			if ev.Header.LogPos > 0 && curFile != "" {
				advanceWritten(mysql.Position{Name: curFile, Pos: ev.Header.LogPos})
			}
		}
		if writtenPos.Name != "" && (lastSave.IsZero() || time.Since(lastSave) >= 2*time.Second) {
			saveCheckpoint(cfg.Name, formatCheckpoint(writtenPos))
			lastSave = time.Now()
		}
	}
}

func schemaMatch(schema []byte, want string) bool {
	return strings.EqualFold(string(schema), want)
}

func isTimeoutErr(err error) bool {
	if err == nil {
		return false
	}
	if err == context.DeadlineExceeded || err == context.Canceled {
		return true
	}
	s := err.Error()
	return strings.Contains(s, "timeout") || strings.Contains(s, "deadline") || strings.Contains(s, "i/o timeout")
}

func mysqlStartPos(ctx context.Context, cfg app.CDCConfig, src engine.SQLAccess) (mysql.Position, error) {
	if cfg.Checkpoint != "" {
		return parseCheckpoint(cfg.Checkpoint)
	}
	qctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	pos, err := queryBinlogPos(qctx, src.SQLDB())
	if err != nil {
		return mysql.Position{}, err
	}
	saveCheckpoint(cfg.Name, formatCheckpoint(pos))
	return pos, nil
}

func queryBinlogPos(ctx context.Context, db *sql.DB) (mysql.Position, error) {
	var lastErr error
	for _, q := range []string{"SHOW MASTER STATUS", "SHOW BINARY LOG STATUS"} {
		pos, err := scanBinlogPos(ctx, db, q)
		if err == nil {
			return pos, nil
		}
		lastErr = err
	}
	if lastErr == nil {
		lastErr = fmt.Errorf("show master/binary log status failed")
	}
	return mysql.Position{}, lastErr
}

func scanBinlogPos(ctx context.Context, db *sql.DB, q string) (mysql.Position, error) {
	rows, err := db.QueryContext(ctx, q)
	if err != nil {
		return mysql.Position{}, err
	}
	defer rows.Close()
	cols, err := rows.Columns()
	if err != nil {
		return mysql.Position{}, err
	}
	if !rows.Next() {
		if err := rows.Err(); err != nil {
			return mysql.Position{}, err
		}
		return mysql.Position{}, fmt.Errorf("empty result from %s", q)
	}
	vals := make([]any, len(cols))
	ptrs := make([]any, len(cols))
	for i := range vals {
		ptrs[i] = &vals[i]
	}
	if err := rows.Scan(ptrs...); err != nil {
		return mysql.Position{}, err
	}
	file := anyString(vals[0])
	pos := anyUint32(vals[1])
	if file == "" {
		return mysql.Position{}, fmt.Errorf("empty binlog file from %s", q)
	}
	return mysql.Position{Name: file, Pos: pos}, nil
}

func anyString(v any) string {
	switch x := v.(type) {
	case string:
		return x
	case []byte:
		return string(x)
	default:
		if v == nil {
			return ""
		}
		return fmt.Sprint(v)
	}
}

func anyUint32(v any) uint32 {
	switch x := v.(type) {
	case int64:
		return uint32(x)
	case uint64:
		return uint32(x)
	case int32:
		return uint32(x)
	case []byte:
		n, _ := strconv.ParseUint(string(x), 10, 32)
		return uint32(n)
	case string:
		n, _ := strconv.ParseUint(x, 10, 32)
		return uint32(n)
	default:
		return 0
	}
}

func formatCheckpoint(p mysql.Position) string {
	return p.Name + ":" + strconv.FormatUint(uint64(p.Pos), 10)
}

func parseCheckpoint(s string) (mysql.Position, error) {
	i := strings.LastIndexByte(s, ':')
	if i <= 0 {
		return mysql.Position{}, fmt.Errorf("invalid mysql checkpoint %q", s)
	}
	pos, err := strconv.ParseUint(s[i+1:], 10, 32)
	if err != nil {
		return mysql.Position{}, fmt.Errorf("invalid mysql checkpoint %q: %w", s, err)
	}
	return mysql.Position{Name: s[:i], Pos: uint32(pos)}, nil
}

func columnNames(ctx context.Context, db *sql.DB, tm *replication.TableMapEvent, cache map[string][]string) []string {
	if tm.ColumnName != nil && len(tm.ColumnName) > 0 {
		out := make([]string, len(tm.ColumnName))
		ok := true
		for i, n := range tm.ColumnName {
			if len(n) == 0 {
				ok = false
				break
			}
			out[i] = string(n)
		}
		if ok {
			return out
		}
	}
	schema, table := string(tm.Schema), string(tm.Table)
	key := strings.ToLower(schema + "." + table)
	if cols, ok := cache[key]; ok {
		return cols
	}
	if db == nil {
		return nil
	}
	qctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	rows, err := db.QueryContext(qctx,
		`SELECT COLUMN_NAME FROM INFORMATION_SCHEMA.COLUMNS WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ? ORDER BY ORDINAL_POSITION`,
		schema, table)
	if err != nil {
		return nil
	}
	defer rows.Close()
	var cols []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil
		}
		cols = append(cols, name)
	}
	if err := rows.Err(); err != nil || len(cols) == 0 {
		return nil
	}
	cache[key] = cols
	return cols
}

func encodeMySQLRows(keyTmpl string, tm *replication.TableMapEvent, cols []string, e *replication.RowsEvent, evType replication.EventType, ts uint32) ([]kafka.Message, error) {
	table := string(tm.Table)
	tsMS := int64(ts) * 1000
	n := len(e.Rows)
	evs := make([]event, 0, n)
	switch evType {
	case replication.WRITE_ROWS_EVENTv0, replication.WRITE_ROWS_EVENTv1, replication.WRITE_ROWS_EVENTv2:
		for _, row := range e.Rows {
			after := rowToMap(cols, row)
			evs = append(evs, event{Op: "c", Table: table, TS: tsMS, After: after})
		}
	case replication.DELETE_ROWS_EVENTv0, replication.DELETE_ROWS_EVENTv1, replication.DELETE_ROWS_EVENTv2:
		for _, row := range e.Rows {
			before := rowToMap(cols, row)
			evs = append(evs, event{Op: "d", Table: table, TS: tsMS, Before: before})
		}
	case replication.UPDATE_ROWS_EVENTv0, replication.UPDATE_ROWS_EVENTv1, replication.UPDATE_ROWS_EVENTv2:
		for i := 0; i+1 < n; i += 2 {
			before := rowToMap(cols, e.Rows[i])
			after := rowToMap(cols, e.Rows[i+1])
			evs = append(evs, event{Op: "u", Table: table, TS: tsMS, Before: before, After: after})
		}
	}
	msgs := make([]kafka.Message, 0, len(evs))
	for _, ev := range evs {
		msg, err := encodeKafkaMessage(renderKey(keyTmpl, ev.Table, ev.Before, ev.After), ev)
		if err != nil {
			return nil, err
		}
		msgs = append(msgs, msg)
	}
	return msgs, nil
}

func rowToMap(cols []string, row []any) map[string]any {
	m := make(map[string]any, len(row))
	for i, v := range row {
		name := "col" + strconv.Itoa(i)
		if i < len(cols) && cols[i] != "" {
			name = cols[i]
		}
		m[name] = normalizeValue(v)
	}
	return m
}

func normalizeValue(v any) any {
	switch x := v.(type) {
	case nil:
		return nil
	case []byte:
		return string(x)
	case time.Time:
		return x.UTC().Format(time.RFC3339Nano)
	case float32:
		if math.IsNaN(float64(x)) || math.IsInf(float64(x), 0) {
			return nil
		}
		return float64(x)
	case float64:
		if math.IsNaN(x) || math.IsInf(x, 0) {
			return nil
		}
		return x
	default:
		return v
	}
}

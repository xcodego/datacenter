package sink

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"datacenter/app"

	"go.uber.org/zap"
)

func quoteIdent(typ, name string) string {
	if typ == "risingwave" {
		return `"` + strings.ReplaceAll(name, `"`, `""`) + `"`
	}
	return "`" + strings.ReplaceAll(name, "`", "``") + "`"
}

// quoteTable 支持 schema.table 写法，分别加引号。
func quoteTable(typ, name string) string {
	schema, tbl := splitQualified(name)
	if schema == "" {
		return quoteIdent(typ, tbl)
	}
	return quoteIdent(typ, schema) + "." + quoteIdent(typ, tbl)
}

func sqlPlaceholder(typ string) func(int) string {
	if typ == "risingwave" {
		return func(i int) string { return fmt.Sprintf("$%d", i) }
	}
	return func(int) string { return "?" }
}

// sqlValue 把 JSON 值转成驱动可接受的参数：数字转 int64/uint64/float64，对象/数组转 JSON 文本。
func sqlValue(v any) any {
	switch x := v.(type) {
	case json.Number:
		if n, err := x.Int64(); err == nil {
			return n
		}
		if u, err := strconv.ParseUint(x.String(), 10, 64); err == nil {
			return u
		}
		if f, err := x.Float64(); err == nil {
			return f
		}
		return x.String()
	case map[string]any, []any:
		b, err := json.Marshal(x)
		if err != nil {
			return fmt.Sprint(x)
		}
		return string(b)
	default:
		return v
	}
}

// writeSQLUpsert 一条多值 INSERT 写出。
// mysql/tidb：ON DUPLICATE KEY UPDATE；doris（Unique Key）/ clickhouse（ReplacingMergeTree）/
// risingwave（主键表默认 ON CONFLICT OVERWRITE）同键直接 INSERT 由表引擎覆盖。
// TiDB AUTO_RANDOM 列默认从 upsert 列中忽略；若 unique_id 本身是 AUTO_RANDOM，则保留并开启
// allow_auto_random_explicit_insert，以便按主键幂等同步。
func writeSQLUpsert(ctx context.Context, cfg writerCfg, t *target, cols []string, rows []row) error {
	if len(rows) == 0 {
		return nil
	}
	uids := parseUniqueIDs(cfg.UniqueID)
	if len(uids) == 0 {
		return fmt.Errorf("unique_id required for upsert")
	}
	needAutoRandomInsert := false
	if len(cfg.AutoRandomCols) > 0 {
		cols, needAutoRandomInsert = filterUpsertColsSkipAutoRandom(cols, cfg.AutoRandomCols, uids)
	}
	if len(cols) == 0 {
		return fmt.Errorf("no columns for upsert")
	}
	var b strings.Builder
	b.WriteString("INSERT INTO ")
	b.WriteString(quoteTable(t.typ, cfg.DstTable))
	b.WriteByte('(')
	for i, c := range cols {
		if i > 0 {
			b.WriteByte(',')
		}
		b.WriteString(quoteIdent(t.typ, c))
	}
	b.WriteString(") VALUES ")
	args := make([]any, 0, len(rows)*len(cols))
	ph := sqlPlaceholder(t.typ)
	for ri, r := range rows {
		if ri > 0 {
			b.WriteByte(',')
		}
		b.WriteByte('(')
		for ci, c := range cols {
			if ci > 0 {
				b.WriteByte(',')
			}
			b.WriteString(ph(len(args) + 1))
			args = append(args, sqlValue(r[c]))
		}
		b.WriteByte(')')
	}

	switch t.typ {
	case "mysql", "tidb":
		setCols := make([]string, 0, len(cols))
		for _, c := range cols {
			if !isUniqueCol(c, uids) {
				setCols = append(setCols, c)
			}
		}
		b.WriteString(" ON DUPLICATE KEY UPDATE ")
		if len(setCols) == 0 {
			// 仅有唯一列：写成 id=id 保持语法合法
			q := quoteIdent(t.typ, uids[0])
			b.WriteString(q + "=" + q)
		} else {
			for i, c := range setCols {
				if i > 0 {
					b.WriteByte(',')
				}
				q := quoteIdent(t.typ, c)
				b.WriteString(q + "=VALUES(" + q + ")")
			}
		}
	case "doris", "clickhouse", "risingwave":
	default:
		return fmt.Errorf("unsupported sql upsert type %s", t.typ)
	}
	if needAutoRandomInsert {
		return execSQLAllowAutoRandom(ctx, t, b.String(), args...)
	}
	return execSQL(ctx, t, b.String(), args...)
}

func writeSQLDeletes(ctx context.Context, cfg writerCfg, t *target, rows []row) error {
	if len(rows) == 0 {
		return nil
	}
	uids := parseUniqueIDs(cfg.UniqueID)
	var b strings.Builder
	b.WriteString("DELETE FROM ")
	b.WriteString(quoteTable(t.typ, cfg.DstTable))
	b.WriteString(" WHERE ")
	args := make([]any, 0, len(rows)*len(uids))
	ph := sqlPlaceholder(t.typ)
	if len(uids) == 1 {
		b.WriteString(quoteIdent(t.typ, uids[0]))
		b.WriteString(" IN (")
		for i, r := range rows {
			if i > 0 {
				b.WriteByte(',')
			}
			b.WriteString(ph(len(args) + 1))
			args = append(args, sqlValue(r[uids[0]]))
		}
		b.WriteByte(')')
	} else {
		// (u1=? AND u2=?) OR (u1=? AND u2=?) ...
		for i, r := range rows {
			if i > 0 {
				b.WriteString(" OR ")
			}
			b.WriteByte('(')
			for j, id := range uids {
				if j > 0 {
					b.WriteString(" AND ")
				}
				b.WriteString(quoteIdent(t.typ, id))
				b.WriteByte('=')
				b.WriteString(ph(len(args) + 1))
				args = append(args, sqlValue(r[id]))
			}
			b.WriteByte(')')
		}
	}
	return execSQL(ctx, t, b.String(), args...)
}

func execSQL(ctx context.Context, t *target, query string, args ...any) error {
	if _, err := t.sql.SQLDB().ExecContext(ctx, query, args...); err != nil {
		return fmt.Errorf("sink sql on %s: %w", t.name, err)
	}
	return nil
}

// execSQLAllowAutoRandom 在同一连接上开启 TiDB 显式写入 AUTO_RANDOM，再执行 upsert。
func execSQLAllowAutoRandom(ctx context.Context, t *target, query string, args ...any) error {
	conn, err := t.sql.SQLDB().Conn(ctx)
	if err != nil {
		return fmt.Errorf("sink sql on %s: %w", t.name, err)
	}
	defer conn.Close()
	if _, err := conn.ExecContext(ctx, "SET @@allow_auto_random_explicit_insert = 1"); err != nil {
		return fmt.Errorf("sink sql on %s: enable allow_auto_random_explicit_insert: %w", t.name, err)
	}
	if _, err := conn.ExecContext(ctx, query, args...); err != nil {
		return fmt.Errorf("sink sql on %s: %w", t.name, err)
	}
	return nil
}

// loadTiDBAutoRandomCols 启动下游时加载 AUTO_RANDOM 列到 writerCfg。
func loadTiDBAutoRandomCols(ctx context.Context, t *target, table string) ([]string, error) {
	cols, err := sqlTiDBAutoRandomColumns(ctx, t, table)
	if err != nil {
		return nil, err
	}
	if len(cols) > 0 {
		app.Logger.Info("sink tidb auto_random columns",
			zap.String("engine", t.name),
			zap.String("table", table),
			zap.Strings("columns", cols))
	}
	return cols, nil
}

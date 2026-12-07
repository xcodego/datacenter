package engine

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"datacenter/app"

	"github.com/ClickHouse/clickhouse-go/v2"
)

type clickhouseEngine struct {
	name string
	ds   app.DataSource
	db   *sql.DB
	info map[string]any
}

func newClickHouse(name string, ds app.DataSource) (*clickhouseEngine, error) {
	tlsCfg, err := ds.BuildTLSConfig()
	if err != nil {
		return nil, err
	}
	opts := &clickhouse.Options{
		Addr: []string{fmt.Sprintf("%s:%d", ds.Host, ds.Port)},
		Auth: clickhouse.Auth{
			Database: ds.Database,
			Username: ds.User,
			Password: ds.Password,
		},
		TLS:         tlsCfg,
		DialTimeout: 5 * time.Second,
	}
	_ = name
	db := clickhouse.OpenDB(opts)
	db.SetMaxOpenConns(5)
	db.SetMaxIdleConns(2)
	return &clickhouseEngine{name: name, ds: ds, db: db, info: ds.MaskedInfo()}, nil
}

func (e *clickhouseEngine) Name() string         { return e.name }
func (e *clickhouseEngine) Type() string         { return e.ds.Type }
func (e *clickhouseEngine) Info() map[string]any { return e.info }
func (e *clickhouseEngine) Close() error         { return e.db.Close() }

func (e *clickhouseEngine) Health(ctx context.Context) error {
	return e.db.PingContext(ctx)
}

func (e *clickhouseEngine) Browse(ctx context.Context, path BrowsePath) (*BrowseResult, error) {
	// Prefer configured database, same as mysql/tidb page.
	dbName := path.Database
	if dbName == "" {
		dbName = e.ds.Database
	}
	if dbName == "" {
		rows, err := e.db.QueryContext(ctx, `SHOW DATABASES`)
		if err != nil {
			return nil, err
		}
		defer rows.Close()
		var nodes []BrowseNode
		for rows.Next() {
			var name string
			if err := rows.Scan(&name); err != nil {
				return nil, err
			}
			nodes = append(nodes, BrowseNode{ID: name, Name: name, Kind: "database", Leaf: false})
		}
		return &BrowseResult{Nodes: nodes}, rows.Err()
	}
	// 物化视图：与 tables 平级展示
	if path.Kind == "materialized_view" {
		if path.Table == "" {
			return e.browseMViews(ctx, dbName)
		}
		return e.browseMViewDetail(ctx, dbName, path.Table)
	}

	if path.Table == "" {
		// 普通表（排除物化视图及其内部存储表 .inner*）
		rows, err := e.db.QueryContext(ctx, fmt.Sprintf(
			"SELECT name FROM system.tables WHERE database = %s AND engine != 'MaterializedView' AND name NOT LIKE '.inner%%' ORDER BY name",
			chQuote(dbName),
		))
		if err != nil {
			return nil, err
		}
		defer rows.Close()
		var nodes []BrowseNode
		for rows.Next() {
			var name string
			if err := rows.Scan(&name); err != nil {
				return nil, err
			}
			nodes = append(nodes, BrowseNode{
				ID: dbName + "." + name, Name: name, Kind: "table", Leaf: true,
				Meta: map[string]any{"database": dbName},
			})
		}
		return &BrowseResult{Nodes: nodes}, rows.Err()
	}

	return e.describeColumns(ctx, dbName, path.Table, dbName+"."+path.Table)
}

func chQuote(s string) string {
	return "'" + strings.ReplaceAll(strings.ReplaceAll(s, `\`, `\\`), "'", `\'`) + "'"
}

// describeColumns 返回表/物化视图的字段节点（DESCRIBE TABLE）。
func (e *clickhouseEngine) describeColumns(ctx context.Context, dbName, table, idPrefix string) (*BrowseResult, error) {
	rows, err := e.db.QueryContext(ctx, fmt.Sprintf(
		"DESCRIBE TABLE %s.%s", quoteIdent(dbName), quoteIdent(table),
	))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	cols, err := rows.Columns()
	if err != nil {
		return nil, err
	}
	var nodes []BrowseNode
	for rows.Next() {
		vals := make([]any, len(cols))
		ptrs := make([]any, len(cols))
		for i := range vals {
			ptrs[i] = &vals[i]
		}
		if err := rows.Scan(ptrs...); err != nil {
			return nil, err
		}
		raw := map[string]any{}
		for i, c := range cols {
			raw[c] = asString(vals[i])
		}
		field := fmt.Sprint(raw["name"])
		if field == "" || field == "<nil>" {
			field = fmt.Sprint(asString(vals[0]))
		}
		typ := fmt.Sprint(raw["type"])
		nullable := "NO"
		if strings.HasPrefix(strings.ToUpper(typ), "NULLABLE(") {
			nullable = "YES"
		}
		def := ""
		if v := raw["default_expression"]; v != nil {
			def = fmt.Sprint(v)
			if def == "<nil>" {
				def = ""
			}
		}
		comment := ""
		if v := raw["comment"]; v != nil {
			comment = fmt.Sprint(v)
			if comment == "<nil>" {
				comment = ""
			}
		}
		meta := map[string]any{
			"Type":    typ,
			"Null":    nullable,
			"Default": def,
			"Extra":   "",
			"Comment": comment,
		}
		for k, v := range raw {
			meta[k] = v
		}
		nodes = append(nodes, BrowseNode{
			ID: idPrefix + "." + field, Name: field, Kind: "column", Leaf: true, Meta: meta,
		})
	}
	return &BrowseResult{Nodes: nodes}, rows.Err()
}

// mviewInfoColumns 展示在 mview 详情里的 system.tables 字段。
const mviewInfoColumns = "name, engine, comment, as_select, total_rows, total_bytes, metadata_modification_time, create_table_query"

func (e *clickhouseEngine) scanMViewRow(rows *sql.Rows) (string, map[string]any, error) {
	cols, err := rows.Columns()
	if err != nil {
		return "", nil, err
	}
	vals := make([]any, len(cols))
	ptrs := make([]any, len(cols))
	for i := range vals {
		ptrs[i] = &vals[i]
	}
	if err := rows.Scan(ptrs...); err != nil {
		return "", nil, err
	}
	meta := map[string]any{}
	name := ""
	for i, c := range cols {
		v := asString(vals[i])
		if v == nil {
			meta[c] = ""
		} else {
			meta[c] = fmt.Sprint(deref(v))
		}
		if c == "name" {
			name = fmt.Sprint(meta[c])
		}
	}
	return name, meta, nil
}

// deref 展开 database/sql 返回的指针类型（clickhouse-go 对 Nullable 列可能返回 *T）。
func deref(v any) any {
	switch t := v.(type) {
	case *string:
		if t == nil {
			return ""
		}
		return *t
	case *uint64:
		if t == nil {
			return ""
		}
		return *t
	case *time.Time:
		if t == nil {
			return ""
		}
		return t.Format("2006-01-02 15:04:05")
	case time.Time:
		return t.Format("2006-01-02 15:04:05")
	default:
		return v
	}
}

func (e *clickhouseEngine) browseMViews(ctx context.Context, dbName string) (*BrowseResult, error) {
	rows, err := e.db.QueryContext(ctx, fmt.Sprintf(
		"SELECT %s FROM system.tables WHERE database = %s AND engine = 'MaterializedView' ORDER BY name",
		mviewInfoColumns, chQuote(dbName),
	))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var nodes []BrowseNode
	for rows.Next() {
		name, meta, err := e.scanMViewRow(rows)
		if err != nil {
			return nil, err
		}
		meta["database"] = dbName
		nodes = append(nodes, BrowseNode{
			ID: dbName + ".mv." + name, Name: name, Kind: "materialized_view", Leaf: true, Meta: meta,
		})
	}
	return &BrowseResult{Nodes: nodes}, rows.Err()
}

func (e *clickhouseEngine) browseMViewDetail(ctx context.Context, dbName, mvName string) (*BrowseResult, error) {
	colRes, err := e.describeColumns(ctx, dbName, mvName, dbName+".mv."+mvName)
	if err != nil {
		return nil, err
	}

	info := map[string]any{"database": dbName}
	if rows, err := e.db.QueryContext(ctx, fmt.Sprintf(
		"SELECT %s FROM system.tables WHERE database = %s AND name = %s",
		mviewInfoColumns, chQuote(dbName), chQuote(mvName),
	)); err == nil {
		defer rows.Close()
		if rows.Next() {
			if _, meta, err := e.scanMViewRow(rows); err == nil {
				for k, v := range meta {
					info[k] = v
				}
			}
		}
	}
	// 建表语句：SHOW CREATE TABLE 对物化视图同样有效，格式化后更易读
	createSQL := ""
	if rows, err := e.db.QueryContext(ctx, fmt.Sprintf(
		"SHOW CREATE TABLE %s.%s", quoteIdent(dbName), quoteIdent(mvName),
	)); err == nil {
		defer rows.Close()
		if rows.Next() {
			var s string
			if err := rows.Scan(&s); err == nil {
				createSQL = s
			}
		}
	}
	if createSQL == "" {
		createSQL = fmt.Sprint(info["create_table_query"])
	}
	info["CreateSQL"] = createSQL
	delete(info, "create_table_query")
	nodes := append([]BrowseNode{{
		ID: dbName + ".mv." + mvName + ".__info", Name: mvName, Kind: "materialized_view_info", Leaf: true, Meta: info,
	}}, colRes.Nodes...)
	return &BrowseResult{Nodes: nodes}, nil
}

func (e *clickhouseEngine) Query(ctx context.Context, req QueryRequest) (*QueryResult, error) {
	if strings.TrimSpace(req.SQL) == "" {
		return nil, fmt.Errorf("sql required")
	}
	rows, err := e.db.QueryContext(ctx, req.SQL)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanSQLRows(rows, defaultLimit(req.Limit), req.Offset)
}

func (e *clickhouseEngine) Mutate(ctx context.Context, req MutateRequest) (*MutateResult, error) {
	if strings.TrimSpace(req.SQL) == "" {
		return nil, fmt.Errorf("sql required")
	}
	res, err := e.db.ExecContext(ctx, req.SQL)
	if err != nil {
		return nil, err
	}
	n, _ := res.RowsAffected()
	return &MutateResult{Affected: n, Message: "ok"}, nil
}

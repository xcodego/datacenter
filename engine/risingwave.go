package engine

import (
	"context"
	"database/sql"
	"fmt"
	"net/url"
	"strings"
	"time"

	"datacenter/app"

	_ "github.com/jackc/pgx/v5/stdlib"
)

type risingwaveEngine struct {
	name string
	ds   app.DataSource
	db   *sql.DB
	info map[string]any
}

func newRisingWave(name string, ds app.DataSource) (*risingwaveEngine, error) {
	q := url.Values{}
	q.Set("sslmode", "disable")
	q.Set("connect_timeout", "5")
	if ds.TLSEnabled() {
		if ds.TLS.InsecureSkipVerify || ds.TLS.CAFile == "" {
			q.Set("sslmode", "require")
		} else {
			q.Set("sslmode", "verify-full")
			q.Set("sslrootcert", ds.TLS.CAFile)
		}
		if ds.TLS.CertFile != "" && ds.TLS.KeyFile != "" {
			q.Set("sslcert", ds.TLS.CertFile)
			q.Set("sslkey", ds.TLS.KeyFile)
		}
	}
	// 用 url.URL 构造，保证用户名/密码/库名中的特殊字符被正确转义
	u := url.URL{
		Scheme:   "postgres",
		User:     url.UserPassword(ds.User, ds.Password),
		Host:     ds.Addr(),
		Path:     "/" + ds.Database,
		RawQuery: q.Encode(),
	}
	db, err := sql.Open("pgx", u.String())
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(16)
	db.SetMaxIdleConns(8)
	return &risingwaveEngine{name: name, ds: ds, db: db, info: ds.MaskedInfo()}, nil
}

func (e *risingwaveEngine) Name() string         { return e.name }
func (e *risingwaveEngine) Type() string         { return e.ds.Type }
func (e *risingwaveEngine) Info() map[string]any { return e.info }
func (e *risingwaveEngine) Close() error         { return e.db.Close() }

func (e *risingwaveEngine) Health(ctx context.Context) error {
	return e.db.PingContext(ctx)
}

func pgQuoteIdent(s string) string {
	return `"` + strings.ReplaceAll(s, `"`, `""`) + `"`
}

// rwDisplayType 把 information_schema.columns.data_type 的标准名映射回建表时使用的简写，
// 例如 character varying → varchar，timestamp without time zone → timestamp。
func rwDisplayType(typ string) string {
	switch strings.ToLower(strings.TrimSpace(typ)) {
	case "character varying":
		return "varchar"
	case "character":
		return "char"
	case "timestamp without time zone":
		return "timestamp"
	case "timestamp with time zone":
		return "timestamptz"
	case "time without time zone":
		return "time"
	case "time with time zone":
		return "timetz"
	default:
		return typ
	}
}

func rwFormatCell(v any) string {
	switch t := v.(type) {
	case nil:
		return ""
	case []byte:
		return string(t)
	case time.Time:
		return t.Format("2006-01-02 15:04:05")
	default:
		return fmt.Sprint(t)
	}
}

func (e *risingwaveEngine) Browse(ctx context.Context, path BrowsePath) (*BrowseResult, error) {
	// TiDB-like: prefer public (or path schema) under connected database.
	schema := path.Schema
	if schema == "" {
		schema = "public"
	}

	switch path.Kind {
	case "materialized_view":
		if path.Table == "" {
			return e.browseMViews(ctx, schema)
		}
		return e.browseMViewDetail(ctx, schema, path.Table)
	case "sink":
		if path.Table == "" {
			return e.browseSinks(ctx, schema)
		}
		return e.browseSinkDetail(ctx, schema, path.Table)
	}

	if path.Table == "" {
		// 仅列 BASE TABLE，MV 和 SINK 有各自平级分组
		rows, err := e.db.QueryContext(ctx, `
SELECT table_name FROM information_schema.tables
WHERE table_schema = $1 AND table_type = 'BASE TABLE'
ORDER BY 1`, schema)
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
				ID: schema + "." + name, Name: name, Kind: "table", Leaf: true,
				Meta: map[string]any{"schema": schema},
			})
		}
		return &BrowseResult{Nodes: nodes}, rows.Err()
	}

	return e.describeColumns(ctx, schema, path.Table, schema+"."+path.Table)
}

// describeColumns 返回表 / 物化视图 / sink 的字段（合并 DESCRIBE 的列注释）。
func (e *risingwaveEngine) describeColumns(ctx context.Context, schema, objName, idPrefix string) (*BrowseResult, error) {
	comments := map[string]string{}
	if dRows, err := e.db.QueryContext(ctx, fmt.Sprintf("DESCRIBE %s.%s", pgQuoteIdent(schema), pgQuoteIdent(objName))); err == nil {
		defer dRows.Close()
		for dRows.Next() {
			var n, typ string
			var isHidden sql.NullBool
			var desc sql.NullString
			if err := dRows.Scan(&n, &typ, &isHidden, &desc); err == nil && desc.Valid && isHidden.Valid && !isHidden.Bool {
				comments[n] = desc.String
			}
		}
	}

	rows, err := e.db.QueryContext(ctx, `
SELECT column_name, data_type, is_nullable, column_default
FROM information_schema.columns
WHERE table_schema = $1 AND table_name = $2
ORDER BY ordinal_position`, schema, objName)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var nodes []BrowseNode
	for rows.Next() {
		var col, typ, nullable string
		var def sql.NullString
		if err := rows.Scan(&col, &typ, &nullable, &def); err != nil {
			return nil, err
		}
		defVal := ""
		if def.Valid {
			defVal = def.String
		}
		nullFlag := "NO"
		if strings.EqualFold(nullable, "YES") {
			nullFlag = "YES"
		}
		typ = rwDisplayType(typ)
		nodes = append(nodes, BrowseNode{
			ID: idPrefix + "." + col, Name: col, Kind: "column", Leaf: true,
			Meta: map[string]any{
				"Type":      typ,
				"data_type": typ,
				"Null":      nullFlag,
				"Default":   defVal,
				"Extra":     "",
				"Comment":   comments[col],
				"schema":    schema,
			},
		})
	}
	return &BrowseResult{Nodes: nodes}, rows.Err()
}

func (e *risingwaveEngine) showCreate(ctx context.Context, kind, schema, objName string) string {
	rows, err := e.db.QueryContext(ctx, fmt.Sprintf(
		"SHOW CREATE %s %s.%s", kind, pgQuoteIdent(schema), pgQuoteIdent(objName),
	))
	if err != nil {
		return ""
	}
	defer rows.Close()
	if rows.Next() {
		var n, sqlText string
		if err := rows.Scan(&n, &sqlText); err == nil {
			return sqlText
		}
	}
	return ""
}

func (e *risingwaveEngine) browseMViews(ctx context.Context, schema string) (*BrowseResult, error) {
	rows, err := e.db.QueryContext(ctx, `
SELECT mv.id, mv.name, mv.append_only, mv.background_ddl, mv.created_at, mv.definition
FROM rw_catalog.rw_materialized_views mv
JOIN rw_catalog.rw_schemas s ON s.id = mv.schema_id
WHERE s.name = $1
ORDER BY mv.name`, schema)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var nodes []BrowseNode
	for rows.Next() {
		var id int64
		var name, def string
		var appendOnly, bgDDL bool
		var createdAt any
		if err := rows.Scan(&id, &name, &appendOnly, &bgDDL, &createdAt, &def); err != nil {
			return nil, err
		}
		nodes = append(nodes, BrowseNode{
			ID: schema + ".mv." + name, Name: name, Kind: "materialized_view", Leaf: true,
			Meta: map[string]any{
				"schema":         schema,
				"id":             fmt.Sprint(id),
				"name":           name,
				"append_only":    fmt.Sprint(appendOnly),
				"background_ddl": fmt.Sprint(bgDDL),
				"created_at":     rwFormatCell(createdAt),
				"definition":     def,
			},
		})
	}
	return &BrowseResult{Nodes: nodes}, rows.Err()
}

func (e *risingwaveEngine) browseMViewDetail(ctx context.Context, schema, mvName string) (*BrowseResult, error) {
	colRes, err := e.describeColumns(ctx, schema, mvName, schema+".mv."+mvName)
	if err != nil {
		return nil, err
	}
	info := map[string]any{"schema": schema, "name": mvName}
	if rows, err := e.db.QueryContext(ctx, `
SELECT mv.id, mv.append_only, mv.background_ddl, mv.created_at, mv.initialized_at, mv.definition
FROM rw_catalog.rw_materialized_views mv
JOIN rw_catalog.rw_schemas s ON s.id = mv.schema_id
WHERE s.name = $1 AND mv.name = $2`, schema, mvName); err == nil {
		defer rows.Close()
		if rows.Next() {
			var id int64
			var appendOnly, bgDDL bool
			var createdAt, initAt any
			var def string
			if err := rows.Scan(&id, &appendOnly, &bgDDL, &createdAt, &initAt, &def); err == nil {
				info["id"] = fmt.Sprint(id)
				info["append_only"] = fmt.Sprint(appendOnly)
				info["background_ddl"] = fmt.Sprint(bgDDL)
				info["created_at"] = rwFormatCell(createdAt)
				info["initialized_at"] = rwFormatCell(initAt)
				info["definition"] = def
			}
		}
	}
	createSQL := e.showCreate(ctx, "MATERIALIZED VIEW", schema, mvName)
	if createSQL == "" {
		createSQL = fmt.Sprint(info["definition"])
	}
	info["CreateSQL"] = createSQL
	delete(info, "definition")

	nodes := append([]BrowseNode{{
		ID: schema + ".mv." + mvName + ".__info", Name: mvName, Kind: "materialized_view_info", Leaf: true, Meta: info,
	}}, colRes.Nodes...)
	return &BrowseResult{Nodes: nodes}, nil
}

func (e *risingwaveEngine) browseSinks(ctx context.Context, schema string) (*BrowseResult, error) {
	rows, err := e.db.QueryContext(ctx, `
SELECT sk.id, sk.name, sk.connector, sk.sink_type, sk.created_at, sk.definition
FROM rw_catalog.rw_sinks sk
JOIN rw_catalog.rw_schemas s ON s.id = sk.schema_id
WHERE s.name = $1
ORDER BY sk.name`, schema)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var nodes []BrowseNode
	for rows.Next() {
		var id int64
		var name, connector, sinkType, def string
		var createdAt any
		if err := rows.Scan(&id, &name, &connector, &sinkType, &createdAt, &def); err != nil {
			return nil, err
		}
		nodes = append(nodes, BrowseNode{
			ID: schema + ".sink." + name, Name: name, Kind: "sink", Leaf: true,
			Meta: map[string]any{
				"schema":     schema,
				"id":         fmt.Sprint(id),
				"name":       name,
				"connector":  connector,
				"sink_type":  sinkType,
				"created_at": rwFormatCell(createdAt),
				"definition": def,
			},
		})
	}
	return &BrowseResult{Nodes: nodes}, rows.Err()
}

func (e *risingwaveEngine) browseSinkDetail(ctx context.Context, schema, sinkName string) (*BrowseResult, error) {
	colRes, err := e.describeColumns(ctx, schema, sinkName, schema+".sink."+sinkName)
	if err != nil {
		return nil, err
	}
	info := map[string]any{"schema": schema, "name": sinkName}
	if rows, err := e.db.QueryContext(ctx, `
SELECT sk.id, sk.connector, sk.sink_type, sk.created_at, sk.initialized_at,
       COALESCE(sk.connector_props::VARCHAR, ''), COALESCE(sk.format_encode_options::VARCHAR, ''), sk.definition
FROM rw_catalog.rw_sinks sk
JOIN rw_catalog.rw_schemas s ON s.id = sk.schema_id
WHERE s.name = $1 AND sk.name = $2`, schema, sinkName); err == nil {
		defer rows.Close()
		if rows.Next() {
			var id int64
			var connector, sinkType, connProps, fmtOpts, def string
			var createdAt, initAt any
			if err := rows.Scan(&id, &connector, &sinkType, &createdAt, &initAt, &connProps, &fmtOpts, &def); err == nil {
				info["id"] = fmt.Sprint(id)
				info["connector"] = connector
				info["sink_type"] = sinkType
				info["created_at"] = rwFormatCell(createdAt)
				info["initialized_at"] = rwFormatCell(initAt)
				if connProps != "" && connProps != "null" {
					info["connector_props"] = connProps
				}
				if fmtOpts != "" && fmtOpts != "null" {
					info["format_encode_options"] = fmtOpts
				}
				info["definition"] = def
			}
		}
	}
	createSQL := e.showCreate(ctx, "SINK", schema, sinkName)
	if createSQL == "" {
		createSQL = fmt.Sprint(info["definition"])
	}
	info["CreateSQL"] = createSQL
	delete(info, "definition")

	nodes := append([]BrowseNode{{
		ID: schema + ".sink." + sinkName + ".__info", Name: sinkName, Kind: "sink_info", Leaf: true, Meta: info,
	}}, colRes.Nodes...)
	return &BrowseResult{Nodes: nodes}, nil
}

func (e *risingwaveEngine) Query(ctx context.Context, req QueryRequest) (*QueryResult, error) {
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

func (e *risingwaveEngine) Mutate(ctx context.Context, req MutateRequest) (*MutateResult, error) {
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

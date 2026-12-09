package engine

import (
	"context"
	"database/sql"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"

	"datacenter/app"

	mysqlDriver "github.com/go-sql-driver/mysql"
)

type mysqlFamily struct {
	name string
	typ  string
	ds   app.DataSource
	db   *sql.DB
	info map[string]any
}

func newMySQLFamily(name string, ds app.DataSource) (*mysqlFamily, error) {
	q := url.Values{}
	q.Set("parseTime", "true")
	q.Set("charset", "utf8mb4")
	q.Set("interpolateParams", "true")
	tlsCfg, err := ds.BuildTLSConfig()
	if err != nil {
		return nil, err
	}
	if tlsCfg != nil {
		cfgName := "dc-" + name
		if err := mysqlDriver.RegisterTLSConfig(cfgName, tlsCfg); err != nil {
			return nil, fmt.Errorf("mysql tls: %w", err)
		}
		q.Set("tls", cfgName)
	}
	dsn := fmt.Sprintf("%s:%s@tcp(%s)/%s?%s",
		ds.User, ds.Password, ds.Addr(), ds.Database, q.Encode())
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(16)
	db.SetMaxIdleConns(8)
	e := &mysqlFamily{name: name, typ: ds.Type, ds: ds, db: db, info: ds.MaskedInfo()}
	return e, nil
}

func (e *mysqlFamily) Name() string         { return e.name }
func (e *mysqlFamily) Type() string         { return e.typ }
func (e *mysqlFamily) Info() map[string]any { return e.info }
func (e *mysqlFamily) Close() error         { return e.db.Close() }

func (e *mysqlFamily) Health(ctx context.Context) error {
	return e.db.PingContext(ctx)
}

func (e *mysqlFamily) Browse(ctx context.Context, path BrowsePath) (*BrowseResult, error) {
	// Prefer configured database; only list that DB's tables.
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

	// Doris async materialized views
	if e.typ == "doris" && path.Kind == "materialized_view" {
		if path.Table == "" {
			return e.browseDorisMViews(ctx, dbName)
		}
		return e.browseDorisMViewDetail(ctx, dbName, path.Table)
	}

	if path.Table == "" {
		mvNames := map[string]struct{}{}
		if e.typ == "doris" {
			if names, err := e.listDorisMVNames(ctx, dbName); err == nil {
				for _, n := range names {
					mvNames[n] = struct{}{}
				}
			}
		}
		rows, err := e.db.QueryContext(ctx, `SHOW TABLES FROM `+quoteIdent(dbName))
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
			if _, isMV := mvNames[name]; isMV {
				continue
			}
			nodes = append(nodes, BrowseNode{
				ID: dbName + "." + name, Name: name, Kind: "table", Leaf: true,
				Meta: map[string]any{"database": dbName},
			})
		}
		return &BrowseResult{Nodes: nodes}, rows.Err()
	}
	rows, err := e.db.QueryContext(ctx, fmt.Sprintf("SHOW FULL COLUMNS FROM %s.%s", quoteIdent(dbName), quoteIdent(path.Table)))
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
		field := fmt.Sprint(asString(vals[0]))
		meta := map[string]any{}
		for i, c := range cols {
			meta[c] = asString(vals[i])
		}
		nodes = append(nodes, BrowseNode{ID: dbName + "." + path.Table + "." + field, Name: field, Kind: "column", Leaf: true, Meta: meta})
	}
	return &BrowseResult{Nodes: nodes}, rows.Err()
}

func (e *mysqlFamily) listDorisMVNames(ctx context.Context, dbName string) ([]string, error) {
	q := fmt.Sprintf(`SELECT Name FROM mv_infos("database"="%s")`, strings.ReplaceAll(dbName, `"`, `\"`))
	rows, err := e.db.QueryContext(ctx, q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var names []string
	for rows.Next() {
		var n string
		if err := rows.Scan(&n); err != nil {
			return nil, err
		}
		if n != "" {
			names = append(names, n)
		}
	}
	return names, rows.Err()
}

func (e *mysqlFamily) browseDorisMViews(ctx context.Context, dbName string) (*BrowseResult, error) {
	q := fmt.Sprintf(`SELECT Id, Name, JobName, State, SchemaChangeDetail, RefreshState, RefreshInfo, QuerySql, MvProperties, MvPartitionInfo, SyncWithBaseTables FROM mv_infos("database"="%s")`,
		strings.ReplaceAll(dbName, `"`, `\"`))
	rows, err := e.db.QueryContext(ctx, q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var nodes []BrowseNode
	for rows.Next() {
		var id any
		var name, job, state, scDetail, refreshState, refreshInfo, querySQL, props, partInfo string
		var sync any
		if err := rows.Scan(&id, &name, &job, &state, &scDetail, &refreshState, &refreshInfo, &querySQL, &props, &partInfo, &sync); err != nil {
			return nil, err
		}
		nodes = append(nodes, BrowseNode{
			ID: dbName + ".mv." + name, Name: name, Kind: "materialized_view", Leaf: true,
			Meta: map[string]any{
				"database":              dbName,
				"Id":                    asString(id),
				"JobName":               job,
				"State":                 state,
				"SchemaChangeDetail":    scDetail,
				"RefreshState":          refreshState,
				"RefreshInfo":           refreshInfo,
				"QuerySql":              querySQL,
				"MvProperties":          props,
				"MvPartitionInfo":       partInfo,
				"SyncWithBaseTables":    asString(sync),
			},
		})
	}
	return &BrowseResult{Nodes: nodes}, rows.Err()
}

func (e *mysqlFamily) browseDorisMViewDetail(ctx context.Context, dbName, mvName string) (*BrowseResult, error) {
	// columns
	colRows, err := e.db.QueryContext(ctx, fmt.Sprintf("SHOW FULL COLUMNS FROM %s.%s", quoteIdent(dbName), quoteIdent(mvName)))
	if err != nil {
		return nil, err
	}
	defer colRows.Close()
	cols, err := colRows.Columns()
	if err != nil {
		return nil, err
	}
	var nodes []BrowseNode
	for colRows.Next() {
		vals := make([]any, len(cols))
		ptrs := make([]any, len(cols))
		for i := range vals {
			ptrs[i] = &vals[i]
		}
		if err := colRows.Scan(ptrs...); err != nil {
			return nil, err
		}
		field := fmt.Sprint(asString(vals[0]))
		meta := map[string]any{}
		for i, c := range cols {
			meta[c] = asString(vals[i])
		}
		nodes = append(nodes, BrowseNode{
			ID: dbName + ".mv." + mvName + "." + field, Name: field, Kind: "column", Leaf: true, Meta: meta,
		})
	}
	if err := colRows.Err(); err != nil {
		return nil, err
	}

	createSQL := ""
	createRows, err := e.db.QueryContext(ctx, fmt.Sprintf("SHOW CREATE MATERIALIZED VIEW %s.%s", quoteIdent(dbName), quoteIdent(mvName)))
	if err == nil {
		defer createRows.Close()
		cCols, _ := createRows.Columns()
		iCreate := -1
		for i, c := range cCols {
			lc := strings.ToLower(c)
			if strings.Contains(lc, "create") {
				iCreate = i
				break
			}
		}
		if createRows.Next() {
			vals := make([]any, len(cCols))
			ptrs := make([]any, len(cCols))
			for i := range vals {
				ptrs[i] = &vals[i]
			}
			if err := createRows.Scan(ptrs...); err == nil && iCreate >= 0 {
				createSQL = fmt.Sprint(asString(vals[iCreate]))
			}
		}
	}

	infoMeta := map[string]any{"database": dbName, "CreateSQL": createSQL}
	infoQ := fmt.Sprintf(`SELECT Id, Name, JobName, State, SchemaChangeDetail, RefreshState, RefreshInfo, QuerySql, MvProperties, MvPartitionInfo, SyncWithBaseTables FROM mv_infos("database"="%s") WHERE Name = '%s'`,
		strings.ReplaceAll(dbName, `"`, `\"`), strings.ReplaceAll(mvName, `'`, `''`))
	if infoRows, err := e.db.QueryContext(ctx, infoQ); err == nil {
		defer infoRows.Close()
		iCols, _ := infoRows.Columns()
		if infoRows.Next() {
			vals := make([]any, len(iCols))
			ptrs := make([]any, len(iCols))
			for i := range vals {
				ptrs[i] = &vals[i]
			}
			if err := infoRows.Scan(ptrs...); err == nil {
				for i, c := range iCols {
					infoMeta[c] = asString(vals[i])
				}
			}
		}
	}

	nodes = append([]BrowseNode{{
		ID: dbName + ".mv." + mvName + ".__info", Name: mvName, Kind: "materialized_view_info", Leaf: true,
		Meta: infoMeta,
	}}, nodes...)
	return &BrowseResult{Nodes: nodes}, nil
}

func (e *mysqlFamily) Query(ctx context.Context, req QueryRequest) (*QueryResult, error) {
	if strings.TrimSpace(req.SQL) == "" {
		return nil, fmt.Errorf("sql required")
	}
	limit := defaultLimit(req.Limit)
	var out *QueryResult
	err := e.withKillOnCancel(ctx, func(conn *sql.Conn) error {
		rows, err := conn.QueryContext(ctx, req.SQL)
		if err != nil {
			return err
		}
		defer rows.Close()
		out, err = scanSQLRows(rows, limit, req.Offset)
		return err
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (e *mysqlFamily) Mutate(ctx context.Context, req MutateRequest) (*MutateResult, error) {
	sqlText := req.SQL
	if sqlText == "" {
		return nil, fmt.Errorf("sql required")
	}
	var affected int64
	err := e.withKillOnCancel(ctx, func(conn *sql.Conn) error {
		res, err := conn.ExecContext(ctx, sqlText)
		if err != nil {
			return err
		}
		affected, _ = res.RowsAffected()
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &MutateResult{Affected: affected, Message: "ok"}, nil
}

// withKillOnCancel 在独占连接上执行 fn；ctx 被取消时额外发送 KILL QUERY，
// 让服务端真正停止长时间运行的语句（仅关闭客户端连接并不保证服务端终止）。
func (e *mysqlFamily) withKillOnCancel(ctx context.Context, fn func(conn *sql.Conn) error) error {
	conn, err := e.db.Conn(ctx)
	if err != nil {
		return err
	}
	defer conn.Close()

	var connID int64
	// 取不到连接 ID（个别兼容引擎不支持）时退化为仅关闭连接
	if err := conn.QueryRowContext(ctx, "SELECT CONNECTION_ID()").Scan(&connID); err != nil {
		connID = 0
	}

	done := make(chan struct{})
	defer close(done)
	if connID > 0 {
		go func() {
			select {
			case <-ctx.Done():
				kctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
				defer cancel()
				_, _ = e.db.ExecContext(kctx, fmt.Sprintf("KILL QUERY %d", connID))
			case <-done:
			}
		}()
	}
	return fn(conn)
}

func quoteIdent(s string) string {
	return "`" + strings.ReplaceAll(s, "`", "``") + "`"
}

// jsMaxSafeInteger 是 JS Number.MAX_SAFE_INTEGER；超出后 JSON 传到前端会丢精度。
const jsMaxSafeInteger = int64(9007199254740991)

func asString(v any) any {
	switch t := v.(type) {
	case nil:
		return nil
	case []byte:
		return string(t)
	case int64:
		if t > jsMaxSafeInteger || t < -jsMaxSafeInteger {
			return strconv.FormatInt(t, 10)
		}
		return t
	case int32:
		return int64(t)
	case int:
		return asString(int64(t))
	case uint64:
		if t > uint64(jsMaxSafeInteger) {
			return strconv.FormatUint(t, 10)
		}
		return t
	case uint32:
		return uint64(t)
	case uint:
		return asString(uint64(t))
	default:
		return t
	}
}

func scanSQLRows(rows *sql.Rows, limit, offset int) (*QueryResult, error) {
	cols, err := rows.Columns()
	if err != nil {
		return nil, err
	}
	var outRows [][]any
	idx := 0
	hasMore := false
	for rows.Next() {
		if idx < offset {
			vals := make([]any, len(cols))
			ptrs := make([]any, len(cols))
			for i := range vals {
				ptrs[i] = &vals[i]
			}
			_ = rows.Scan(ptrs...)
			idx++
			continue
		}
		if len(outRows) >= limit {
			hasMore = true
			break
		}
		vals := make([]any, len(cols))
		ptrs := make([]any, len(cols))
		for i := range vals {
			ptrs[i] = &vals[i]
		}
		if err := rows.Scan(ptrs...); err != nil {
			return nil, err
		}
		row := make([]any, len(cols))
		for i, v := range vals {
			row[i] = asString(v)
		}
		outRows = append(outRows, row)
		idx++
	}
	return &QueryResult{Columns: cols, Rows: outRows, Limit: limit, Offset: offset, HasMore: hasMore}, rows.Err()
}

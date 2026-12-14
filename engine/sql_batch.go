package engine

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"
)

// SQLBatchRequest 一次在同一连接上串行执行多条 SQL。
// 是否开事务由语句自身决定（BEGIN/COMMIT 等），服务端不自动包事务。
type SQLBatchRequest struct {
	Statements []string `json:"statements"`
	Limit      int      `json:"limit,omitempty"`
}

// SQLBatchStmtResult 单条语句结果（query 或 mutate）。
type SQLBatchStmtResult struct {
	Index    int      `json:"index"`
	SQL      string   `json:"sql"`
	OK       bool     `json:"ok"`
	Kind     string   `json:"kind"` // query | mutate
	Ms       int64    `json:"ms"`
	Columns  []string `json:"columns,omitempty"`
	Rows     [][]any  `json:"rows,omitempty"`
	Limit    int      `json:"limit,omitempty"`
	Offset   int      `json:"offset,omitempty"`
	HasMore  bool     `json:"has_more,omitempty"`
	Affected int64    `json:"affected,omitempty"`
	Message  string   `json:"message,omitempty"`
	Error    string   `json:"error,omitempty"`
}

// SQLBatchResult 批量执行结果；遇错即停，已执行的仍返回。
type SQLBatchResult struct {
	Results []SQLBatchStmtResult `json:"results"`
	Stopped bool                 `json:"stopped"`
}

// SQLBatchRunner 支持同连接批量执行的引擎（MySQL/TiDB/Doris/ClickHouse/RisingWave）。
type SQLBatchRunner interface {
	ExecSQLBatch(ctx context.Context, req SQLBatchRequest) (*SQLBatchResult, error)
}

func stripSQLCommentsForClass(text string) string {
	return strings.TrimSpace(
		regexpReplaceComments(text),
	)
}

func regexpReplaceComments(text string) string {
	// 轻量剥注释，仅用于判断读写；不用于改写下发语句
	var b strings.Builder
	b.Grow(len(text))
	inSingle, inDouble, inBacktick := false, false, false
	inLine := false
	inBlock := false
	for i := 0; i < len(text); i++ {
		ch := text[i]
		next := byte(0)
		if i+1 < len(text) {
			next = text[i+1]
		}
		if inLine {
			if ch == '\n' {
				inLine = false
				b.WriteByte(ch)
			}
			continue
		}
		if inBlock {
			if ch == '*' && next == '/' {
				i++
				inBlock = false
			}
			continue
		}
		if inSingle {
			b.WriteByte(ch)
			if ch == '\'' {
				if next == '\'' {
					b.WriteByte(next)
					i++
				} else {
					inSingle = false
				}
			}
			continue
		}
		if inDouble {
			b.WriteByte(ch)
			if ch == '"' {
				inDouble = false
			}
			continue
		}
		if inBacktick {
			b.WriteByte(ch)
			if ch == '`' {
				inBacktick = false
			}
			continue
		}
		if ch == '-' && next == '-' {
			inLine = true
			i++
			continue
		}
		if ch == '#' {
			inLine = true
			continue
		}
		if ch == '/' && next == '*' {
			inBlock = true
			i++
			continue
		}
		if ch == '\'' {
			inSingle = true
			b.WriteByte(ch)
			continue
		}
		if ch == '"' {
			inDouble = true
			b.WriteByte(ch)
			continue
		}
		if ch == '`' {
			inBacktick = true
			b.WriteByte(ch)
			continue
		}
		b.WriteByte(ch)
	}
	return b.String()
}

func isReadSQLStmt(stmt string) bool {
	upper := strings.ToUpper(strings.Join(strings.Fields(stripSQLCommentsForClass(stmt)), " "))
	return strings.HasPrefix(upper, "SELECT") ||
		strings.HasPrefix(upper, "WITH") ||
		strings.HasPrefix(upper, "SHOW") ||
		strings.HasPrefix(upper, "DESC") ||
		strings.HasPrefix(upper, "DESCRIBE") ||
		strings.HasPrefix(upper, "EXPLAIN")
}

// execSQLBatchOnConn 在已占用的连接上串行执行；遇错停止后续语句。
func execSQLBatchOnConn(ctx context.Context, conn *sql.Conn, stmts []string, limit int) *SQLBatchResult {
	limit = defaultLimit(limit)
	out := &SQLBatchResult{Results: make([]SQLBatchStmtResult, 0, len(stmts))}
	for i, raw := range stmts {
		stmt := strings.TrimSpace(raw)
		if stmt == "" {
			continue
		}
		item := SQLBatchStmtResult{Index: i + 1, SQL: stmt}
		t0 := time.Now()
		if isReadSQLStmt(stmt) {
			item.Kind = "query"
			rows, err := conn.QueryContext(ctx, stmt)
			if err != nil {
				item.OK = false
				item.Error = err.Error()
				item.Ms = time.Since(t0).Milliseconds()
				out.Results = append(out.Results, item)
				out.Stopped = true
				break
			}
			qr, err := scanSQLRows(rows, limit, 0)
			_ = rows.Close()
			item.Ms = time.Since(t0).Milliseconds()
			if err != nil {
				item.OK = false
				item.Error = err.Error()
				out.Results = append(out.Results, item)
				out.Stopped = true
				break
			}
			item.OK = true
			item.Columns = qr.Columns
			item.Rows = qr.Rows
			item.Limit = qr.Limit
			item.Offset = qr.Offset
			item.HasMore = qr.HasMore
			item.Message = qr.Message
			out.Results = append(out.Results, item)
			continue
		}
		item.Kind = "mutate"
		res, err := conn.ExecContext(ctx, stmt)
		item.Ms = time.Since(t0).Milliseconds()
		if err != nil {
			item.OK = false
			item.Error = err.Error()
			out.Results = append(out.Results, item)
			out.Stopped = true
			break
		}
		n, _ := res.RowsAffected()
		item.OK = true
		item.Affected = n
		item.Message = "ok"
		out.Results = append(out.Results, item)
	}
	if len(out.Results) == 0 {
		out.Results = append(out.Results, SQLBatchStmtResult{
			Index: 1, SQL: "", OK: false, Error: "没有可执行的语句",
		})
		out.Stopped = true
	}
	return out
}

func (e *mysqlFamily) ExecSQLBatch(ctx context.Context, req SQLBatchRequest) (*SQLBatchResult, error) {
	if len(req.Statements) == 0 {
		return nil, fmt.Errorf("statements required")
	}
	var out *SQLBatchResult
	err := e.withKillOnCancel(ctx, func(conn *sql.Conn) error {
		out = execSQLBatchOnConn(ctx, conn, req.Statements, req.Limit)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (e *risingwaveEngine) ExecSQLBatch(ctx context.Context, req SQLBatchRequest) (*SQLBatchResult, error) {
	return execSQLBatchWithDB(ctx, e.db, req)
}

func (e *clickhouseEngine) ExecSQLBatch(ctx context.Context, req SQLBatchRequest) (*SQLBatchResult, error) {
	return execSQLBatchWithDB(ctx, e.db, req)
}

func execSQLBatchWithDB(ctx context.Context, db *sql.DB, req SQLBatchRequest) (*SQLBatchResult, error) {
	if db == nil {
		return nil, fmt.Errorf("sql db not available")
	}
	if len(req.Statements) == 0 {
		return nil, fmt.Errorf("statements required")
	}
	conn, err := db.Conn(ctx)
	if err != nil {
		return nil, err
	}
	defer conn.Close()
	return execSQLBatchOnConn(ctx, conn, req.Statements, req.Limit), nil
}

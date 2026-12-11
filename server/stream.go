package server

import (
	"context"
	"database/sql"
	"fmt"
	"regexp"
	"strings"
)

const (
	defaultStreamBatch = 2000
	maxStreamBatch     = 20000
)

var reStreamIdent = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

// cursorStreamOpts 按游标分批读取的参数（与 TASK 的 keyset 分页保持一致）。
type cursorStreamOpts struct {
	Quote       func(string) string
	Placeholder func(n int) string
	Cursor      []string
	Desc        bool
	Batch       int
}

// parseStreamCursor 解析 "id"、"id desc"、"a,b desc" 形式的游标规格。
func parseStreamCursor(raw string) ([]string, bool, error) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return nil, false, fmt.Errorf("需要指定 cursor 游标列（例如 id、id desc 或 a,b desc）")
	}
	desc := false
	fields := strings.Fields(s)
	if len(fields) >= 2 {
		last := strings.ToLower(fields[len(fields)-1])
		if last == "asc" || last == "desc" {
			desc = last == "desc"
			s = strings.Join(fields[:len(fields)-1], " ")
		}
	}
	seen := map[string]struct{}{}
	var cols []string
	for _, p := range strings.Split(s, ",") {
		col := strings.TrimSpace(p)
		if col == "" {
			continue
		}
		if !reStreamIdent.MatchString(col) {
			return nil, false, fmt.Errorf("游标列名 %q 格式不对", col)
		}
		low := strings.ToLower(col)
		if _, dup := seen[low]; dup {
			return nil, false, fmt.Errorf("游标列重复了：%q", col)
		}
		seen[low] = struct{}{}
		cols = append(cols, col)
	}
	if len(cols) == 0 {
		return nil, false, fmt.Errorf("需要指定 cursor 游标列（例如 id、id desc 或 a,b desc）")
	}
	return cols, desc, nil
}

// streamDialect 返回引擎类型对应的标识符引号与占位符写法。
func streamDialect(engineType string) (func(string) string, func(int) string, error) {
	switch strings.ToLower(engineType) {
	case "mysql", "tidb", "doris", "clickhouse":
		return func(s string) string { return "`" + s + "`" }, func(int) string { return "?" }, nil
	case "risingwave":
		return func(s string) string { return `"` + s + `"` }, func(n int) string { return fmt.Sprintf("$%d", n) }, nil
	}
	return nil, nil, fmt.Errorf("引擎类型 %s 暂不支持 engine.stream", engineType)
}

// buildStreamQuery 生成一批查询：SELECT * FROM (用户SQL) AS t WHERE 游标 > 上次值 ORDER BY 游标 LIMIT n。
func buildStreamQuery(sqlText string, opt cursorStreamOpts, last []any) (string, []any) {
	q := opt.Quote
	var conds []string
	var args []any
	if last != nil {
		op := ">"
		if opt.Desc {
			op = "<"
		}
		if len(opt.Cursor) == 1 {
			args = append(args, last[0])
			conds = append(conds, fmt.Sprintf("%s.%s %s %s", q("t"), q(opt.Cursor[0]), op, opt.Placeholder(len(args))))
		} else {
			colList := make([]string, len(opt.Cursor))
			phList := make([]string, len(opt.Cursor))
			for i, c := range opt.Cursor {
				colList[i] = q("t") + "." + q(c)
				args = append(args, last[i])
				phList[i] = opt.Placeholder(len(args))
			}
			conds = append(conds, fmt.Sprintf("(%s) %s (%s)", strings.Join(colList, ", "), op, strings.Join(phList, ", ")))
		}
	}

	dir := "ASC"
	if opt.Desc {
		dir = "DESC"
	}
	var sb strings.Builder
	sb.WriteString("SELECT * FROM (")
	sb.WriteString(sqlText)
	sb.WriteString(") AS ")
	sb.WriteString(q("t"))
	if len(conds) > 0 {
		sb.WriteString(" WHERE ")
		sb.WriteString(strings.Join(conds, " AND "))
	}
	sb.WriteString(" ORDER BY ")
	for i, c := range opt.Cursor {
		if i > 0 {
			sb.WriteString(", ")
		}
		sb.WriteString(q("t"))
		sb.WriteString(".")
		sb.WriteString(q(c))
		sb.WriteString(" ")
		sb.WriteString(dir)
	}
	args = append(args, opt.Batch)
	sb.WriteString(" LIMIT ")
	sb.WriteString(opt.Placeholder(len(args)))
	return sb.String(), args
}

// readStreamBatch 执行一批查询并一次性读入内存，读完立即释放连接。
func readStreamBatch(ctx context.Context, db *sql.DB, q string, args []any) ([]string, [][]any, error) {
	rows, err := db.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()
	cols, err := rows.Columns()
	if err != nil {
		return nil, nil, err
	}
	var out [][]any
	for rows.Next() {
		if err := ctx.Err(); err != nil {
			return nil, nil, err
		}
		vals := make([]any, len(cols))
		ptrs := make([]any, len(cols))
		for i := range vals {
			ptrs[i] = &vals[i]
		}
		if err := rows.Scan(ptrs...); err != nil {
			return nil, nil, err
		}
		for i, v := range vals {
			if b, ok := v.([]byte); ok {
				vals[i] = string(b)
			}
		}
		out = append(out, vals)
	}
	if err := rows.Err(); err != nil {
		return nil, nil, err
	}
	return cols, out, nil
}

// streamByCursor 按游标分批读取：每批一条 LIMIT 查询，批次之间不占用游标。
// onRow 返回 false 时立即停止，后续批次不再查询，最多只浪费当前批次的读取。
func streamByCursor(
	ctx context.Context,
	db *sql.DB,
	sqlText string,
	opt cursorStreamOpts,
	onRow func(cols []string, vals []any, idx int64) (bool, error),
) (int64, error) {
	if opt.Batch <= 0 {
		opt.Batch = defaultStreamBatch
	}
	if opt.Batch > maxStreamBatch {
		opt.Batch = maxStreamBatch
	}
	var last []any
	var count int64
	for {
		if err := ctx.Err(); err != nil {
			return count, err
		}
		q, args := buildStreamQuery(sqlText, opt, last)
		cols, batch, err := readStreamBatch(ctx, db, q, args)
		if err != nil {
			return count, err
		}
		idxs := make([]int, len(opt.Cursor))
		for i, c := range opt.Cursor {
			idxs[i] = -1
			for j, col := range cols {
				if strings.EqualFold(col, c) {
					idxs[i] = j
					break
				}
			}
			if idxs[i] < 0 {
				return count, fmt.Errorf("游标列 %s 不在 SQL 的查询结果中", c)
			}
		}
		for _, row := range batch {
			if err := ctx.Err(); err != nil {
				return count, err
			}
			count++
			cont, err := onRow(cols, row, count)
			if err != nil {
				return count, err
			}
			if !cont {
				return count, nil
			}
			if err := ctx.Err(); err != nil {
				return count, err
			}
		}
		if len(batch) < opt.Batch {
			return count, nil
		}
		lastRow := batch[len(batch)-1]
		last = make([]any, len(idxs))
		for i, idx := range idxs {
			v := lastRow[idx]
			if v == nil {
				return count, fmt.Errorf("游标列 %s 的值为 NULL，无法分批读取", opt.Cursor[i])
			}
			last[i] = v
		}
	}
}

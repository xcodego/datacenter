package server

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"testing"

	_ "modernc.org/sqlite"
)

func openStreamTestDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	// 内存库每个连接各自一份数据，必须限制为单连接
	db.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = db.Close() })
	return db
}

func streamTestOpt(cursor []string, desc bool, batch int) cursorStreamOpts {
	return cursorStreamOpts{
		Quote:       func(s string) string { return `"` + s + `"` },
		Placeholder: func(int) string { return "?" },
		Cursor:      cursor,
		Desc:        desc,
		Batch:       batch,
	}
}

func TestStreamByCursorSingleColumnBatches(t *testing.T) {
	db := openStreamTestDB(t)
	mustExec(t, db, `CREATE TABLE t (id INTEGER PRIMARY KEY, name TEXT)`)
	mustExec(t, db, `WITH RECURSIVE s(n) AS (SELECT 1 UNION ALL SELECT n+1 FROM s WHERE n < 5005)
		INSERT INTO t(id, name) SELECT n, 'n' || n FROM s`)

	var got []int64
	count, err := streamByCursor(context.Background(), db, "SELECT id, name FROM t",
		streamTestOpt([]string{"id"}, false, 2000),
		func(cols []string, vals []any, idx int64) (bool, error) {
			got = append(got, vals[0].(int64))
			return true, nil
		})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if count != 5005 || len(got) != 5005 {
		t.Fatalf("want 5005 rows, got count=%d len=%d", count, len(got))
	}
	for i, v := range got {
		if v != int64(i+1) {
			t.Fatalf("row %d: want id %d, got %d (跨批次丢行或重复)", i, i+1, v)
		}
	}
}

func TestStreamByCursorDescending(t *testing.T) {
	db := openStreamTestDB(t)
	mustExec(t, db, `CREATE TABLE t (id INTEGER PRIMARY KEY)`)
	mustExec(t, db, `WITH RECURSIVE s(n) AS (SELECT 1 UNION ALL SELECT n+1 FROM s WHERE n < 10)
		INSERT INTO t(id) SELECT n FROM s`)

	var got []int64
	_, err := streamByCursor(context.Background(), db, "SELECT id FROM t",
		streamTestOpt([]string{"id"}, true, 3),
		func(cols []string, vals []any, idx int64) (bool, error) {
			got = append(got, vals[0].(int64))
			return true, nil
		})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(got) != 10 || got[0] != 10 || got[9] != 1 {
		t.Fatalf("want descending 10..1, got %v", got)
	}
}

func TestStreamByCursorEarlyStop(t *testing.T) {
	db := openStreamTestDB(t)
	mustExec(t, db, `CREATE TABLE t (id INTEGER PRIMARY KEY)`)
	mustExec(t, db, `WITH RECURSIVE s(n) AS (SELECT 1 UNION ALL SELECT n+1 FROM s WHERE n < 5000)
		INSERT INTO t(id) SELECT n FROM s`)

	count, err := streamByCursor(context.Background(), db, "SELECT id FROM t",
		streamTestOpt([]string{"id"}, false, 2000),
		func(cols []string, vals []any, idx int64) (bool, error) {
			return idx < 10, nil
		})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if count != 10 {
		t.Fatalf("want stop after 10 rows, got %d", count)
	}
}

func TestStreamByCursorCompositeKey(t *testing.T) {
	db := openStreamTestDB(t)
	mustExec(t, db, `CREATE TABLE t (grp INTEGER, id INTEGER)`)
	mustExec(t, db, `WITH RECURSIVE s(n) AS (SELECT 1 UNION ALL SELECT n+1 FROM s WHERE n < 20)
		INSERT INTO t(grp, id) SELECT n % 3, n FROM s`)

	var got []string
	count, err := streamByCursor(context.Background(), db, "SELECT grp, id FROM t",
		streamTestOpt([]string{"grp", "id"}, false, 4),
		func(cols []string, vals []any, idx int64) (bool, error) {
			got = append(got, fmt.Sprintf("%d:%d", vals[0].(int64), vals[1].(int64)))
			return true, nil
		})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if count != 20 || len(got) != 20 {
		t.Fatalf("want 20 rows, got count=%d len=%d", count, len(got))
	}
	seen := map[string]bool{}
	for _, k := range got {
		if seen[k] {
			t.Fatalf("duplicate row %s across batches", k)
		}
		seen[k] = true
	}
	// 结果应按 (grp, id) 升序排列
	for i := 1; i < len(got); i++ {
		var g1, i1, g2, i2 int64
		fmt.Sscanf(got[i-1], "%d:%d", &g1, &i1)
		fmt.Sscanf(got[i], "%d:%d", &g2, &i2)
		if g1 > g2 || (g1 == g2 && i1 >= i2) {
			t.Fatalf("order broken at %d: %s then %s", i, got[i-1], got[i])
		}
	}
}

func TestStreamByCursorMissingColumn(t *testing.T) {
	db := openStreamTestDB(t)
	mustExec(t, db, `CREATE TABLE t (id INTEGER PRIMARY KEY, name TEXT)`)
	mustExec(t, db, `INSERT INTO t(id, name) VALUES (1, 'a')`)

	_, err := streamByCursor(context.Background(), db, "SELECT name FROM t",
		streamTestOpt([]string{"id"}, false, 10),
		func(cols []string, vals []any, idx int64) (bool, error) { return true, nil })
	// 数据库在首批查询时即报 no such column，错误信息需包含列名便于定位
	if err == nil || !strings.Contains(err.Error(), "id") {
		t.Fatalf("expected missing cursor column error mentioning id, got: %v", err)
	}
}

func TestParseStreamCursor(t *testing.T) {
	cases := []struct {
		raw     string
		cols    string
		desc    bool
		wantErr bool
	}{
		{raw: "id", cols: "id"},
		{raw: "id desc", cols: "id", desc: true},
		{raw: "a,b DESC", cols: "a,b", desc: true},
		{raw: " a , b ", cols: "a,b"},
		{raw: "", wantErr: true},
		{raw: "a b", wantErr: true},
		{raw: "id;drop", wantErr: true},
		{raw: "id,ID", wantErr: true},
	}
	for _, c := range cases {
		cols, desc, err := parseStreamCursor(c.raw)
		if c.wantErr {
			if err == nil {
				t.Fatalf("%q: expected error", c.raw)
			}
			continue
		}
		if err != nil {
			t.Fatalf("%q: unexpected error: %v", c.raw, err)
		}
		if strings.Join(cols, ",") != c.cols || desc != c.desc {
			t.Fatalf("%q: got cols=%v desc=%v", c.raw, cols, desc)
		}
	}
}

func TestStreamDialect(t *testing.T) {
	for _, typ := range []string{"mysql", "tidb", "doris", "clickhouse"} {
		if _, _, err := streamDialect(typ); err != nil {
			t.Fatalf("%s should be supported: %v", typ, err)
		}
	}
	if _, _, err := streamDialect("redis"); err == nil {
		t.Fatal("redis should not support engine.stream")
	}
}

// 参数顺序：engine.stream(name, sql, opts, fn)，fn 必须在最后。
// 这两个用例都在查找引擎之前失败，因此可以安全地传入 nil registry。
func TestStreamLuaArgOrder(t *testing.T) {
	// 新顺序：opts 在第 3 位，能通过参数解析并报出 cursor 缺失
	err := runLuaScript(context.Background(), nil,
		`engine.stream("x", "select 1", {}, function() end)`, nil, nil)
	if err == nil || !strings.Contains(err.Error(), "cursor") {
		t.Fatalf("new order: expected cursor-missing error, got: %v", err)
	}
	// 旧顺序：fn 在第 3 位，必须被拒绝
	err = runLuaScript(context.Background(), nil,
		`engine.stream("x", "select 1", function() end, {})`, nil, nil)
	if err == nil {
		t.Fatal("old order (fn in 3rd position) should be rejected")
	}
}

func TestStreamCancelMidBatch(t *testing.T) {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	mustExec(t, db, `CREATE TABLE items (id INTEGER PRIMARY KEY)`)
	for i := 1; i <= 100; i++ {
		mustExec(t, db, fmt.Sprintf(`INSERT INTO items (id) VALUES (%d)`, i))
	}
	ctx, cancel := context.WithCancel(context.Background())
	opt := cursorStreamOpts{
		Quote:       func(s string) string { return `"` + s + `"` },
		Placeholder: func(int) string { return "?" },
		Cursor:      []string{"id"},
		Batch:       100,
	}
	count, err := streamByCursor(ctx, db, "SELECT id FROM items", opt,
		func(cols []string, vals []any, idx int64) (bool, error) {
			if idx == 3 {
				cancel()
			}
			return true, nil
		})
	if err != context.Canceled {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
	if count != 3 {
		t.Fatalf("expected stop immediately after row 3, got count=%d", count)
	}
}

func mustExec(t *testing.T, db *sql.DB, q string) {
	t.Helper()
	if _, err := db.Exec(q); err != nil {
		t.Fatalf("exec %q: %v", q, err)
	}
}

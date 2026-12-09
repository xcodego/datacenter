package sink

import (
	"encoding/json"
	"testing"
)

func TestPrepareBatchLastOpWins(t *testing.T) {
	rows := []row{
		{"_op": "c", "id": json.Number("1"), "v": "a"},
		{"_op": "u", "id": json.Number("1"), "v": "b"},
		{"_op": "c", "id": json.Number("2"), "v": "x"},
		{"_op": "d", "id": json.Number("2")},
		{"_op": "d", "id": json.Number("3")},
		{"_op": "c", "id": json.Number("3"), "v": "y"},
	}
	ins, upd, del, err := prepareBatch(rows, "id", true)
	if err != nil {
		t.Fatal(err)
	}
	if len(upd) != 1 || upd[0]["v"] != "b" {
		t.Fatalf("updates = %v", upd)
	}
	if len(ins) != 1 || ins[0]["v"] != "y" {
		t.Fatalf("inserts = %v", ins)
	}
	if len(del) != 2 {
		t.Fatalf("deletes = %v", del)
	}

	ins, _, del, err = prepareBatch(rows, "id", false)
	if err != nil {
		t.Fatal(err)
	}
	if len(del) != 0 || len(ins) != 2 {
		t.Fatalf("enable_delete=false: inserts=%v deletes=%v", ins, del)
	}

	if _, _, _, err := prepareBatch([]row{{"_op": "u"}}, "id", false); err == nil {
		t.Fatal("want error for update without unique_id")
	}
	if _, _, _, err := prepareBatch([]row{{"_op": "x", "id": 1}}, "id", false); err == nil {
		t.Fatal("want error for invalid _op")
	}
}

func TestParseJSONRowsKeepsBigInt(t *testing.T) {
	rows, err := parseJSONRows([]byte(`{"_op":"c","id":1234567890123456789}`))
	if err != nil {
		t.Fatal(err)
	}
	if got := sqlValue(rows[0]["id"]); got != int64(1234567890123456789) {
		t.Fatalf("id = %#v", got)
	}
}

func TestRenderKey(t *testing.T) {
	r := row{"id": json.Number("7"), "user": map[string]any{"name": "kent"}, "a.b": "dot", "a": "user", "b": "abc"}
	if got := renderKey("u:{.id}:{.user.name}:{.a.b}:{table}", r); got != "u:7:kent:dot:{table}" {
		t.Fatalf("renderKey = %q", got)
	}
	if got := renderKey("{.a}:{{.b}}", r); got != "user:{abc}" {
		t.Fatalf("renderKey hash tag = %q", got)
	}
	if got := renderKey("user:{abc}", r); got != "user:{abc}" {
		t.Fatalf("renderKey literal = %q", got)
	}
	if err := validateKeyTemplate("{.a}:{{.b}}", []string{"a", "b"}); err != nil {
		t.Fatalf("validateKeyTemplate = %v", err)
	}
	if err := validateKeyTemplate("{.a}:{{.missing}}", []string{"a", "b"}); err == nil {
		t.Fatal("want error for unknown column inside {{.missing}}")
	}
}

func TestCompileSQLRequiresOp(t *testing.T) {
	if _, _, err := compileSQL("SELECT id FROM t"); err == nil {
		t.Fatal("want error when first column is not _op")
	}
	if _, _, err := compileSQL("SELECT * FROM t"); err == nil {
		t.Fatal("want error for SELECT *")
	}
}

func TestRedisKeyTypeAndValues(t *testing.T) {
	if kt, err := normalizeRedisKeyType("redis", ""); err != nil || kt != "string" {
		t.Fatalf("default redis key_type = %q, %v", kt, err)
	}
	if kt, err := normalizeRedisKeyType("redis_cluster", "hash"); err != nil || kt != "hash" {
		t.Fatalf("hash key_type = %q, %v", kt, err)
	}
	if _, err := normalizeRedisKeyType("redis", "list"); err == nil {
		t.Fatal("want error for invalid redis key_type")
	}
	if kt, err := normalizeRedisKeyType("kafka", "hash"); err != nil || kt != "" {
		t.Fatalf("non-redis key_type = %q, %v", kt, err)
	}

	r := row{"id": json.Number("7"), "name": "kent"}
	if v, err := redisValue(r, []string{"name"}); err != nil || v != "kent" {
		t.Fatalf("redisValue single = %q, %v", v, err)
	}
	if v, err := redisValue(r, []string{"id", "name"}); err != nil || v != `{"id":7,"name":"kent"}` {
		t.Fatalf("redisValue multi = %q, %v", v, err)
	}
	h1, err := redisHashFields(r, []string{"name"})
	if err != nil || len(h1) != 1 || h1["name"] != "kent" {
		t.Fatalf("redisHashFields single = %#v, %v", h1, err)
	}
	h2, err := redisHashFields(r, []string{"id", "name"})
	if err != nil || len(h2) != 2 || h2["id"] != "7" || h2["name"] != "kent" {
		t.Fatalf("redisHashFields multi = %#v, %v", h2, err)
	}
}

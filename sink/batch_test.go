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
	if _, err := normalizeRedisKeyType("redis", "stream"); err == nil {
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

func TestRedisZSet(t *testing.T) {
	if kt, err := normalizeRedisKeyType("redis", "zset"); err != nil || kt != "zset" {
		t.Fatalf("zset key_type = %q, %v", kt, err)
	}
	if m, err := normalizeRedisZSetMode("redis", "zset", ""); err != nil || m != "update" {
		t.Fatalf("default zset_mode = %q, %v", m, err)
	}
	if m, err := normalizeRedisZSetMode("redis_cluster", "zset", "nx"); err != nil || m != "nx" {
		t.Fatalf("nx zset_mode = %q, %v", m, err)
	}
	if _, err := normalizeRedisZSetMode("redis", "zset", "xx"); err == nil {
		t.Fatal("want error for invalid zset_mode")
	}
	if m, err := normalizeRedisZSetMode("redis", "hash", "nx"); err != nil || m != "" {
		t.Fatalf("non-zset zset_mode = %q, %v", m, err)
	}

	if err := validateRedisZSetCols([]string{"id", "member", "score"}); err != nil {
		t.Fatalf("validateRedisZSetCols valid: %v", err)
	}
	if err := validateRedisZSetCols([]string{"id", "member"}); err == nil {
		t.Fatal("want error when score missing")
	}
	if err := validateRedisZSetCols([]string{"id", "score"}); err == nil {
		t.Fatal("want error when member missing")
	}

	rows := []row{
		{"k": "a", "member": "u1", "score": json.Number("10")},
		{"k": "a", "member": "u2", "score": "20.5"},
		{"k": "a", "member": "u1", "score": 30},
		{"k": "b", "member": "u3", "score": 1},
	}

	// 无 nx（update 模式）：u1 取最后一条 30
	upd, err := mergeRedisZSetWrites("rank:{.k}", rows, false)
	if err != nil {
		t.Fatalf("mergeRedisZSetWrites update: %v", err)
	}
	if len(upd) != 2 || upd[0].key != "rank:a" || len(upd[0].members) != 2 {
		t.Fatalf("unexpected entries: %#v", upd)
	}
	if upd[0].members[0].Member != "u1" || upd[0].members[0].Score != 30 {
		t.Fatalf("update mode want u1=30, got %#v", upd[0].members[0])
	}
	if upd[0].members[1].Member != "u2" || upd[0].members[1].Score != 20.5 {
		t.Fatalf("update mode want u2=20.5, got %#v", upd[0].members[1])
	}

	// 有 nx 模式：u1 取第一条 10
	nx, err := mergeRedisZSetWrites("rank:{.k}", rows, true)
	if err != nil {
		t.Fatalf("mergeRedisZSetWrites nx: %v", err)
	}
	if nx[0].members[0].Member != "u1" || nx[0].members[0].Score != 10 {
		t.Fatalf("nx mode want u1=10, got %#v", nx[0].members[0])
	}

	// deletes 合并去重
	dels, err := mergeRedisZSetDeletes("rank:{.k}", rows)
	if err != nil {
		t.Fatalf("mergeRedisZSetDeletes: %v", err)
	}
	if len(dels) != 2 || dels[0].key != "rank:a" || len(dels[0].members) != 2 {
		t.Fatalf("unexpected delete entries: %#v", dels)
	}

	if _, err := redisZSetScore("not-a-number"); err == nil {
		t.Fatal("want error for non-numeric score")
	}
	if _, err := redisZSetScore(nil); err == nil {
		t.Fatal("want error for nil score")
	}
}

func TestRedisList(t *testing.T) {
	if kt, err := normalizeRedisKeyType("redis", "list"); err != nil || kt != "list" {
		t.Fatalf("list key_type = %q, %v", kt, err)
	}
	if m, err := normalizeRedisListMode("redis", "list", ""); err != nil || m != "rpush" {
		t.Fatalf("default list_mode = %q, %v", m, err)
	}
	if m, err := normalizeRedisListMode("redis_cluster", "list", "LPush"); err != nil || m != "lpush" {
		t.Fatalf("lpush list_mode = %q, %v", m, err)
	}
	if _, err := normalizeRedisListMode("redis", "list", "push"); err == nil {
		t.Fatal("want error for invalid list_mode")
	}
	if m, err := normalizeRedisListMode("redis", "string", "lpush"); err != nil || m != "" {
		t.Fatalf("non-list list_mode = %q, %v", m, err)
	}

	rows := []row{
		{"k": "a", "v": "1"},
		{"k": "b", "v": "x"},
		{"k": "a", "v": "2"},
	}
	entries, err := mergeRedisListWrites("q:{.k}", []string{"v"}, rows)
	if err != nil {
		t.Fatalf("mergeRedisListWrites: %v", err)
	}
	if len(entries) != 2 || entries[0].key != "q:a" || len(entries[0].values) != 2 || entries[0].values[0] != "1" || entries[0].values[1] != "2" {
		t.Fatalf("unexpected list entries: %#v", entries)
	}
}

func TestRedisSet(t *testing.T) {
	if kt, err := normalizeRedisKeyType("redis", "set"); err != nil || kt != "set" {
		t.Fatalf("set key_type = %q, %v", kt, err)
	}

	rows := []row{
		{"k": "g1", "a": "u1", "b": json.Number("1")},
		{"k": "g1", "a": "u1", "b": json.Number("1")},
		{"k": "g1", "a": "u2", "b": json.Number("2")},
		{"k": "g2", "a": "u3", "b": json.Number("3")},
	}
	entries, err := mergeRedisSetMembers("s:{.k}", []string{"a", "b"}, rows)
	if err != nil {
		t.Fatalf("mergeRedisSetMembers: %v", err)
	}
	if len(entries) != 2 || entries[0].key != "s:g1" || len(entries[0].members) != 2 {
		t.Fatalf("unexpected set entries: %#v", entries)
	}
	if entries[0].members[0] != `{"a":"u1","b":1}` || entries[0].members[1] != `{"a":"u2","b":2}` {
		t.Fatalf("unexpected set members: %#v", entries[0].members)
	}
}

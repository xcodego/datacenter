package engine

import (
	"reflect"
	"testing"
)

func TestNormalizeRedisScanResult(t *testing.T) {
	t.Run("SCAN", func(t *testing.T) {
		got := normalizeRedisResult([]string{"scan", "0"}, []any{"17", []any{"k1", "k2"}})
		if !reflect.DeepEqual(got.Columns, []string{"index", "key"}) {
			t.Fatalf("columns = %v", got.Columns)
		}
		wantRows := [][]any{{0, "k1"}, {1, "k2"}}
		if !reflect.DeepEqual(got.Rows, wantRows) {
			t.Fatalf("rows = %#v, want %#v", got.Rows, wantRows)
		}
		raw, ok := got.Raw.(map[string]any)
		if !ok || raw["cursor"] != "17" {
			t.Fatalf("raw = %#v", got.Raw)
		}
	})

	t.Run("HSCAN", func(t *testing.T) {
		got := normalizeRedisResult([]string{"HSCAN", "h", "0"}, []any{"0", []any{"f1", "v1", "f2", "v2"}})
		if !reflect.DeepEqual(got.Columns, []string{"field", "value"}) {
			t.Fatalf("columns = %v", got.Columns)
		}
		wantRows := [][]any{{"f1", "v1"}, {"f2", "v2"}}
		if !reflect.DeepEqual(got.Rows, wantRows) {
			t.Fatalf("rows = %#v, want %#v", got.Rows, wantRows)
		}
		if got.Message != "cursor: 0" {
			t.Fatalf("message = %q", got.Message)
		}
	})

	t.Run("SSCAN", func(t *testing.T) {
		got := normalizeRedisResult([]string{"sscan", "s", "0"}, []any{"3", []any{"m1", "m2"}})
		if !reflect.DeepEqual(got.Columns, []string{"index", "member"}) {
			t.Fatalf("columns = %v", got.Columns)
		}
		wantRows := [][]any{{0, "m1"}, {1, "m2"}}
		if !reflect.DeepEqual(got.Rows, wantRows) {
			t.Fatalf("rows = %#v, want %#v", got.Rows, wantRows)
		}
	})

	t.Run("ZSCAN empty", func(t *testing.T) {
		got := normalizeRedisResult([]string{"zscan", "z", "0"}, []any{"42", []any{}})
		if !reflect.DeepEqual(got.Columns, []string{"member", "score"}) {
			t.Fatalf("columns = %v", got.Columns)
		}
		if len(got.Rows) != 0 {
			t.Fatalf("rows = %#v, want empty", got.Rows)
		}
		raw, ok := got.Raw.(map[string]any)
		if !ok || raw["cursor"] != "42" {
			t.Fatalf("raw = %#v", got.Raw)
		}
	})
}

func TestNormalizeRedisHashResults(t *testing.T) {
	t.Run("HGETALL resp3 map[any]any", func(t *testing.T) {
		got := normalizeRedisResult([]string{"HGETALL", "u:1"}, map[any]any{
			"name":    "nora",
			"balance": "88.80",
		})
		if !reflect.DeepEqual(got.Columns, []string{"field", "value"}) {
			t.Fatalf("columns = %v", got.Columns)
		}
		wantRows := [][]any{{"balance", "88.80"}, {"name", "nora"}}
		if !reflect.DeepEqual(got.Rows, wantRows) {
			t.Fatalf("rows = %#v, want %#v", got.Rows, wantRows)
		}
	})

	t.Run("HGETALL resp2 []any", func(t *testing.T) {
		got := normalizeRedisResult([]string{"hgetall", "u:1"}, []any{"name", "nora", "balance", "88.80"})
		if !reflect.DeepEqual(got.Columns, []string{"field", "value"}) {
			t.Fatalf("columns = %v", got.Columns)
		}
		wantRows := [][]any{{"name", "nora"}, {"balance", "88.80"}}
		if !reflect.DeepEqual(got.Rows, wantRows) {
			t.Fatalf("rows = %#v, want %#v", got.Rows, wantRows)
		}
	})

	t.Run("HMGET", func(t *testing.T) {
		got := normalizeRedisResult([]string{"hmget", "u:1", "name", "missing", "balance"}, []any{"nora", nil, "88.80"})
		if !reflect.DeepEqual(got.Columns, []string{"field", "value"}) {
			t.Fatalf("columns = %v", got.Columns)
		}
		wantRows := [][]any{{"name", "nora"}, {"missing", "(nil)"}, {"balance", "88.80"}}
		if !reflect.DeepEqual(got.Rows, wantRows) {
			t.Fatalf("rows = %#v, want %#v", got.Rows, wantRows)
		}
	})
}

func TestNormalizeRedisStructuredResults(t *testing.T) {
	t.Run("MGET", func(t *testing.T) {
		got := normalizeRedisResult([]string{"MGET", "k1", "k2"}, []any{"v1", nil})
		if !reflect.DeepEqual(got.Columns, []string{"key", "value"}) {
			t.Fatalf("columns = %v", got.Columns)
		}
		want := [][]any{{"k1", "v1"}, {"k2", "(nil)"}}
		if !reflect.DeepEqual(got.Rows, want) {
			t.Fatalf("rows = %#v, want %#v", got.Rows, want)
		}
	})

	t.Run("ZMSCORE", func(t *testing.T) {
		got := normalizeRedisResult([]string{"ZMSCORE", "z", "a", "b"}, []any{"1.5", nil})
		if !reflect.DeepEqual(got.Columns, []string{"member", "score"}) {
			t.Fatalf("columns = %v", got.Columns)
		}
		want := [][]any{{"a", "1.5"}, {"b", "(nil)"}}
		if !reflect.DeepEqual(got.Rows, want) {
			t.Fatalf("rows = %#v, want %#v", got.Rows, want)
		}
	})

	t.Run("SMISMEMBER", func(t *testing.T) {
		got := normalizeRedisResult([]string{"SMISMEMBER", "s", "m1", "m2"}, []any{int64(1), int64(0)})
		if !reflect.DeepEqual(got.Columns, []string{"member", "exists"}) {
			t.Fatalf("columns = %v", got.Columns)
		}
		want := [][]any{{"m1", "1"}, {"m2", "0"}}
		if !reflect.DeepEqual(got.Rows, want) {
			t.Fatalf("rows = %#v, want %#v", got.Rows, want)
		}
	})

	t.Run("GEOPOS", func(t *testing.T) {
		got := normalizeRedisResult([]string{"GEOPOS", "g", "bj", "none"}, []any{[]any{"116.4", "39.9"}, nil})
		if !reflect.DeepEqual(got.Columns, []string{"member", "longitude", "latitude"}) {
			t.Fatalf("columns = %v", got.Columns)
		}
		want := [][]any{{"bj", "116.4", "39.9"}, {"none", "(nil)", "(nil)"}}
		if !reflect.DeepEqual(got.Rows, want) {
			t.Fatalf("rows = %#v, want %#v", got.Rows, want)
		}
	})

	t.Run("ZRANGE WITHSCORES resp3 nested", func(t *testing.T) {
		got := normalizeRedisResult([]string{"ZRANGE", "z", "0", "-1", "WITHSCORES"}, []any{[]any{"a", "1"}, []any{"b", "2"}})
		if !reflect.DeepEqual(got.Columns, []string{"member", "score"}) {
			t.Fatalf("columns = %v", got.Columns)
		}
		want := [][]any{{"a", "1"}, {"b", "2"}}
		if !reflect.DeepEqual(got.Rows, want) {
			t.Fatalf("rows = %#v, want %#v", got.Rows, want)
		}
	})

	t.Run("HRANDFIELD WITHVALUES resp2 flat", func(t *testing.T) {
		got := normalizeRedisResult([]string{"HRANDFIELD", "h", "2", "WITHVALUES"}, []any{"f1", "v1", "f2", "v2"})
		if !reflect.DeepEqual(got.Columns, []string{"field", "value"}) {
			t.Fatalf("columns = %v", got.Columns)
		}
		want := [][]any{{"f1", "v1"}, {"f2", "v2"}}
		if !reflect.DeepEqual(got.Rows, want) {
			t.Fatalf("rows = %#v, want %#v", got.Rows, want)
		}
	})

	t.Run("XRANGE", func(t *testing.T) {
		got := normalizeRedisResult([]string{"XRANGE", "s", "-", "+"}, []any{
			[]any{"1-0", []any{"k", "v"}},
		})
		if !reflect.DeepEqual(got.Columns, []string{"id", "fields"}) {
			t.Fatalf("columns = %v", got.Columns)
		}
		want := [][]any{{"1-0", `{"k":"v"}`}}
		if !reflect.DeepEqual(got.Rows, want) {
			t.Fatalf("rows = %#v, want %#v", got.Rows, want)
		}
	})
}

func TestRedisClusterAddrMap(t *testing.T) {
	t.Run("preserve port on same host with single seed", func(t *testing.T) {
		m := &redisClusterAddrMap{
			byAdvert: map[string]string{
				"172.23.63.176:7001": "8.221.139.218:7001",
				"172.23.63.176:0":    "8.221.139.218:7001",
			},
			byHost: map[string]string{
				"172.23.63.176": "8.221.139.218",
			},
		}
		if got := m.mapAddr("172.23.63.176:7001"); got != "8.221.139.218:7001" {
			t.Fatalf("7001 = %q", got)
		}
		if got := m.mapAddr("172.23.63.176:7003"); got != "8.221.139.218:7003" {
			t.Fatalf("7003 = %q, want 8.221.139.218:7003", got)
		}
		if got := m.mapAddr("172.23.63.176:0"); got != "8.221.139.218:7001" {
			t.Fatalf(":0 = %q", got)
		}
	})

	t.Run("explicit host_from and host_to", func(t *testing.T) {
		m := &redisClusterAddrMap{
			hostFrom: "172.23.63.176",
			hostTo:   "8.221.139.218",
			byAdvert: map[string]string{},
			byHost:   map[string]string{},
		}
		if got := m.mapAddr("172.23.63.176:7003"); got != "8.221.139.218:7003" {
			t.Fatalf("got = %q, want 8.221.139.218:7003", got)
		}
	})
}

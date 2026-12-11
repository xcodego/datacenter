package server

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"datacenter/engine"

	lua "github.com/yuin/gopher-lua"
)

func TestRunLuaScript(t *testing.T) {
	var prints []string
	var lastReport any
	code := `
		print("hello", 123)
		local s = json.encode({ a = 1, b = "x" })
		local o = json.decode(s)
		print("decoded:", o.b)
		report({ { id = 1, name = "first" } })
		report({ { id = 2, name = "second" } })
	`
	err := runLuaScript(context.Background(), nil, code,
		func(line string) { prints = append(prints, line) },
		func(val any) { lastReport = val },
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(prints) != 2 || prints[0] != "hello\t123" || prints[1] != "decoded:\tx" {
		t.Fatalf("unexpected prints: %#v", prints)
	}
	arr, ok := lastReport.([]any)
	if !ok || len(arr) != 1 {
		t.Fatalf("unexpected report: %#v", lastReport)
	}
}

func TestRunLuaScriptPrintTableAsJSON(t *testing.T) {
	var prints []string
	code := `
		print({ a = 1, b = { 2, 3 }, c = "x" })
		print("row:", { id = 7, tags = { "a", "b" }, empty = {} })
		local self = {}
		self.me = self
		print(self)
		print({ fn = print })
		print(nil, true, 1.5)
	`
	err := runLuaScript(context.Background(), nil, code,
		func(line string) { prints = append(prints, line) }, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := []string{
		`{"a":1,"b":[2,3],"c":"x"}`,
		`row:` + "\t" + `{"empty":{},"id":7,"tags":["a","b"]}`,
		`{"me":"<循环引用>"}`,
		`{"fn":"<function>"}`,
		"nil\ttrue\t1.5",
	}
	if len(prints) != len(want) {
		t.Fatalf("unexpected prints: %#v", prints)
	}
	for i := range want {
		if prints[i] != want[i] {
			t.Fatalf("print[%d] = %q, want %q", i, prints[i], want[i])
		}
	}
}

func TestRunLuaScriptCancel(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 80*time.Millisecond)
	defer cancel()
	err := runLuaScript(ctx, nil, `
		for i = 1, 100 do
			sleep(50)
		end
	`, nil, nil)
	if err == nil || !strings.Contains(err.Error(), "已取消") {
		t.Fatalf("expected cancel error, got: %v", err)
	}
}

func TestRunLuaScriptTableConcatLarge(t *testing.T) {
	var prints []string
	code := `
		local p = {}
		for i = 1, 10000 do p[#p+1] = "r" end
		print(#table.concat(p, ","))
		print(table.concat({ "a", 2, "c", "d" }, "-", 2, 3))
		print(table.concat({ "a", "b" }, ",", 3, 2))
	`
	err := runLuaScript(context.Background(), nil, code,
		func(line string) { prints = append(prints, line) }, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := []string{"19999", "2-c", ""}
	if len(prints) != len(want) {
		t.Fatalf("unexpected prints: %#v", prints)
	}
	for i := range want {
		if prints[i] != want[i] {
			t.Fatalf("print[%d] = %q, want %q", i, prints[i], want[i])
		}
	}
}

func TestStructToLuaQueryResult(t *testing.T) {
	L := lua.NewState(lua.Options{SkipOpenLibs: true})
	defer L.Close()
	qr := &engine.QueryResult{
		Columns: []string{"id", "name"},
		Rows:    [][]any{{int64(1), "alice"}, {int64(2), "bob"}},
		Limit:   10,
		HasMore: true,
		Message: "ok",
	}
	lv := structToLua(L, qr)
	got, ok := luaToGo(lv).(map[string]any)
	if !ok {
		t.Fatalf("expected map, got %T", luaToGo(lv))
	}
	if got["limit"] != int64(10) || got["has_more"] != true || got["message"] != "ok" {
		t.Fatalf("unexpected meta fields: %#v", got)
	}
	rows, ok := got["rows"].([]any)
	if !ok || len(rows) != 2 {
		t.Fatalf("unexpected rows: %#v", got["rows"])
	}
}

func BenchmarkStructToLuaQueryResult(b *testing.B) {
	const rows, cols = 10000, 10
	data := make([][]any, rows)
	for i := range data {
		r := make([]any, cols)
		for c := range r {
			switch c % 3 {
			case 0:
				r[c] = int64(i)
			case 1:
				r[c] = fmt.Sprintf("user_%d", i%100)
			default:
				r[c] = float64(i) * 1.5
			}
		}
		data[i] = r
	}
	qr := &engine.QueryResult{
		Columns: []string{"c0", "c1", "c2", "c3", "c4", "c5", "c6", "c7", "c8", "c9"},
		Rows:    data,
		Limit:   rows,
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		L := lua.NewState(lua.Options{SkipOpenLibs: true})
		_ = structToLua(L, qr)
		L.Close()
	}
}

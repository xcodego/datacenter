package server

import (
	"context"
	"strings"
	"testing"
	"time"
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

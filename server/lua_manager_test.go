package server

import (
	"context"
	"database/sql"
	"fmt"
	"sync"
	"testing"
	"time"

	"datacenter/app"

	_ "modernc.org/sqlite"
)

func setupTestMetaDB(t *testing.T) {
	t.Helper()
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	db.SetMaxOpenConns(1)
	_, err = db.Exec(`
CREATE TABLE IF NOT EXISTS saved_queries (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  engine TEXT NOT NULL,
  name TEXT NOT NULL,
  sql_text TEXT NOT NULL DEFAULT '',
  updated_at TEXT NOT NULL,
  UNIQUE(engine, name)
);`)
	if err != nil {
		t.Fatalf("create saved_queries: %v", err)
	}
	prev := app.Meta
	app.Meta = db
	if err := app.InitLuaTaskTables(); err != nil {
		t.Fatalf("InitLuaTaskTables: %v", err)
	}
	t.Cleanup(func() {
		_ = db.Close()
		app.Meta = prev
	})
}

func TestLuaTaskGracefulStop(t *testing.T) {
	setupTestMetaDB(t)
	q, err := app.CreateSavedQuery(app.LuaEngineKey, "graceful", `
		function loop()
			print("tick")
			sleep(5000)
			print("bye")
		end
	`)
	if err != nil {
		t.Fatalf("create query: %v", err)
	}

	mgr := NewLuaManager(nil, 2*time.Second)
	if err := mgr.Start(q.ID); err != nil {
		t.Fatalf("Start: %v", err)
	}
	time.Sleep(80 * time.Millisecond)

	// 运行中不可应用
	if _, err := mgr.ApplyDraft(q.ID, `print("new")`); err == nil {
		t.Fatalf("expected ApplyDraft to fail while running")
	}

	start := time.Now()
	if err := mgr.Stop(q.ID); err != nil {
		t.Fatalf("Stop: %v", err)
	}
	if elapsed := time.Since(start); elapsed > time.Second {
		t.Fatalf("graceful stop took too long: %v", elapsed)
	}

	// 停止后可应用
	if _, err := mgr.ApplyDraft(q.ID, `print("updated")`); err != nil {
		t.Fatalf("ApplyDraft after stop failed: %v", err)
	}

	// 检查 print 中包含优雅退出日志 "bye"
	snap, err := mgr.Subscribe(1, q.ID, "print")
	if err != nil {
		t.Fatalf("Subscribe: %v", err)
	}
	lines, _ := snap["lines"].([]string)
	foundBye := false
	for _, l := range lines {
		if l == "bye" {
			foundBye = true
		}
	}
	if !foundBye {
		t.Fatalf("expected graceful exit print 'bye', got %v", lines)
	}
}

func TestLuaTaskForceStopTimeout(t *testing.T) {
	setupTestMetaDB(t)
	// 纯死循环，不检查 running()
	q, err := app.CreateSavedQuery(app.LuaEngineKey, "spin", `
		local x = 0
		while true do
			x = x + 1
		end
	`)
	if err != nil {
		t.Fatalf("create query: %v", err)
	}

	mgr := NewLuaManager(nil, 200*time.Millisecond)
	if err := mgr.Start(q.ID); err != nil {
		t.Fatalf("Start: %v", err)
	}
	time.Sleep(50 * time.Millisecond)

	start := time.Now()
	if err := mgr.Stop(q.ID); err != nil {
		t.Fatalf("Stop: %v", err)
	}
	if elapsed := time.Since(start); elapsed < 150*time.Millisecond || elapsed > 2*time.Second {
		t.Fatalf("unexpected force stop duration: %v", elapsed)
	}
}

func TestLuaTaskWhileTrueWithSleepNoFlood(t *testing.T) {
	setupTestMetaDB(t)
	q, err := app.CreateSavedQuery(app.LuaEngineKey, "while_true_sleep", `
		while true do
			print("ff")
			sleep(1000)
		end
	`)
	if err != nil {
		t.Fatalf("create query: %v", err)
	}

	mgr := NewLuaManager(nil, 250*time.Millisecond)
	if err := mgr.Start(q.ID); err != nil {
		t.Fatalf("Start: %v", err)
	}
	time.Sleep(50 * time.Millisecond)

	if err := mgr.Stop(q.ID); err != nil {
		t.Fatalf("Stop: %v", err)
	}
	snap, err := mgr.Subscribe(1, q.ID, "print")
	if err != nil {
		t.Fatalf("Subscribe: %v", err)
	}
	lines, _ := snap["lines"].([]string)
	if len(lines) > 5 {
		t.Fatalf("expected no print flood on stop, got %d lines", len(lines))
	}
}

func TestLuaTaskConfirmedEditableGuard(t *testing.T) {
	setupTestMetaDB(t)
	q, err := app.CreateSavedQuery(app.LuaEngineKey, "guard", `
		function loop()
			sleep(5000)
		end
	`)
	if err != nil {
		t.Fatalf("create query: %v", err)
	}
	mgr := NewLuaManager(nil, 2*time.Second)
	if err := mgr.Start(q.ID); err != nil {
		t.Fatalf("Start: %v", err)
	}
	time.Sleep(50 * time.Millisecond)
	if err := mgr.EnsureConfirmedEditable(q.ID); err == nil {
		t.Fatalf("expected confirmed version to be locked while running")
	}
	if err := mgr.Stop(q.ID); err != nil {
		t.Fatalf("Stop: %v", err)
	}
	if err := mgr.EnsureConfirmedEditable(q.ID); err != nil {
		t.Fatalf("expected confirmed version editable after stop, got: %v", err)
	}
}

func TestLuaTimerModule(t *testing.T) {
	// 1. timer.after + timer.every(immediate=true, return false)
	var prints []string
	err := runLuaTaskScript(context.Background(), nil, nil, `
		local ran = timer.after(20, function()
			print("after-ok")
		end)
		print("ran=" .. tostring(ran))
		local n = timer.every(20, function(tick)
			print("tick=" .. tick)
			if tick >= 3 then return false end
		end, true)
		print("total=" .. n)
	`, func(s string) { prints = append(prints, s) }, nil)
	if err != nil {
		t.Fatalf("timer script failed: %v", err)
	}
	want := []string{"after-ok", "ran=true", "tick=1", "tick=2", "tick=3", "total=3"}
	if len(prints) != len(want) {
		t.Fatalf("unexpected prints: %v", prints)
	}
	for i := range want {
		if prints[i] != want[i] {
			t.Fatalf("prints[%d]=%q, want %q", i, prints[i], want[i])
		}
	}

	// 2. parseCronExpr 5-field and 6-field
	s5, err := parseCronExpr("*/5 * * * *")
	if err != nil {
		t.Fatalf("parseCronExpr 5-field: %v", err)
	}
	base := time.Date(2026, 12, 11, 10, 2, 10, 0, time.Local)
	next, ok := s5.next(base)
	if !ok || next.Minute() != 5 || next.Second() != 0 {
		t.Fatalf("unexpected 5-field next: %v ok=%v", next, ok)
	}
	s6, err := parseCronExpr("*/10 * * * * *")
	if err != nil {
		t.Fatalf("parseCronExpr 6-field: %v", err)
	}
	next6, ok := s6.next(base)
	if !ok || next6.Second() != 20 {
		t.Fatalf("unexpected 6-field next: %v ok=%v", next6, ok)
	}
}

func TestLuaManagerPushToSubscriber(t *testing.T) {
	setupTestMetaDB(t)
	q, err := app.CreateSavedQuery(app.LuaEngineKey, "push", `print("x")`)
	if err != nil {
		t.Fatalf("create query: %v", err)
	}
	mgr := NewLuaManager(nil, time.Second)
	var mu sync.Mutex
	var got []wsResponse
	cid := mgr.RegisterClient(func(r wsResponse) bool {
		mu.Lock()
		got = append(got, r)
		mu.Unlock()
		return true
	})
	defer mgr.UnregisterClient(cid)

	if _, err := mgr.Subscribe(cid, q.ID, "print"); err != nil {
		t.Fatalf("Subscribe: %v", err)
	}
	task := mgr.getOrCreateTask(q.ID)
	mgr.appendPrint(task, "hello")
	mgr.flushPushPrintsFor(task)

	mu.Lock()
	defer mu.Unlock()
	found := false
	for _, r := range got {
		if r.Event == "lua_task_print" {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected lua_task_print push to subscriber, got %d messages", len(got))
	}
}

func TestLuaManagerPrintCapAndClear(t *testing.T) {
	setupTestMetaDB(t)
	q, err := app.CreateSavedQuery(app.LuaEngineKey, "cap", `print("ok")`)
	if err != nil {
		t.Fatalf("create query: %v", err)
	}
	mgr := NewLuaManager(nil, time.Second)
	task := mgr.getOrCreateTask(q.ID)
	for i := 0; i < MaxLuaPrintLines+500; i++ {
		mgr.appendPrint(task, fmt.Sprintf("line-%d", i))
	}
	snap, err := mgr.Subscribe(1, q.ID, "print")
	if err != nil {
		t.Fatalf("Subscribe: %v", err)
	}
	lines := snap["lines"].([]string)
	if len(lines) != MaxLuaPrintLines {
		t.Fatalf("expected %d lines, got %d", MaxLuaPrintLines, len(lines))
	}
	if lines[0] != "line-500" || lines[len(lines)-1] != fmt.Sprintf("line-%d", MaxLuaPrintLines+499) {
		t.Fatalf("unexpected sliding window bounds: first=%q last=%q", lines[0], lines[len(lines)-1])
	}

	// 落盘后再次加载验证上限
	mgr.flushDBPrintsFor(task)
	loaded, err := app.LoadLuaTaskPrints(q.ID, MaxLuaPrintLines)
	if err != nil {
		t.Fatalf("LoadLuaTaskPrints: %v", err)
	}
	if len(loaded) != MaxLuaPrintLines {
		t.Fatalf("expected %d persisted lines, got %d", MaxLuaPrintLines, len(loaded))
	}

	// 清空
	if err := mgr.ClearPrint(q.ID); err != nil {
		t.Fatalf("ClearPrint: %v", err)
	}
	loaded, _ = app.LoadLuaTaskPrints(q.ID, MaxLuaPrintLines)
	if len(loaded) != 0 {
		t.Fatalf("expected 0 lines after clear, got %d", len(loaded))
	}
	_ = context.Background()
}

func TestLuaTaskOptionalLoopAndReturnFalse(t *testing.T) {
	// 1. 不定义 loop：顶层执行完直接正常退出，且全局 running 已移除
	var prints1 []string
	err := runLuaTaskScript(context.Background(), nil, nil, `
		print("once", tostring(running == nil))
	`, func(s string) { prints1 = append(prints1, s) }, nil)
	if err != nil {
		t.Fatalf("one-shot script failed: %v", err)
	}
	if len(prints1) != 1 || prints1[0] != "once\ttrue" {
		t.Fatalf("unexpected one-shot prints: %v", prints1)
	}

	// 2. 定义 function loop() 且返回 false：循环执行若干次后主动正常退出
	var prints2 []string
	err = runLuaTaskScript(context.Background(), nil, nil, `
		local n = 0
		function loop()
			n = n + 1
			print("round=" .. n)
			if n >= 3 then
				return false
			end
		end
	`, func(s string) { prints2 = append(prints2, s) }, nil)
	if err != nil {
		t.Fatalf("loop return false script failed: %v", err)
	}
	if len(prints2) != 3 || prints2[0] != "round=1" || prints2[2] != "round=3" {
		t.Fatalf("unexpected loop prints: %v", prints2)
	}

	// 3. 全局 loop 不是函数：报错
	err = runLuaTaskScript(context.Background(), nil, nil, `
		loop = 123
	`, nil, nil)
	if err == nil {
		t.Fatalf("expected error when global loop is not a function")
	}
}

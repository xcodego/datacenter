package server

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"datacenter/app"
	"datacenter/engine"

	gojson "github.com/goccy/go-json"
	"go.uber.org/zap"
)

const MaxLuaPrintLines = 10000

// LuaTaskSummary describes the runtime and draft state of a Lua script.
type LuaTaskSummary struct {
	QueryID    int64  `json:"query_id"`
	Status     string `json:"status"`
	LastError  string `json:"last_error"`
	PrintCount int    `json:"print_count"`
	HasReport  bool   `json:"has_report"`
	HasDraft   bool   `json:"has_draft"`
	DraftCode  string `json:"draft_code,omitempty"`
	StartedAt  string `json:"started_at"`
}

type wsClientEntry struct {
	id   uint64
	send func(wsResponse) bool
}

type luaTaskRuntime struct {
	queryID int64

	// opMu 串行化 Start / ApplyDraft / DeleteTask / 确定版本的通用更新，避免检查与写库之间交叉
	opMu sync.Mutex

	mu        sync.Mutex
	status    string // stopped | running | stopping | error
	lastError string
	startedAt string

	hasDraft  bool
	draftCode string

	hasReport bool
	reportVal any

	prints                  []string
	pendingDBPrints         []string
	pendingPushPrints       []string
	lastBroadcastPrintCount int

	// running state
	runCancel context.CancelFunc
	stopCh    chan struct{}
	stopOnce  sync.Once
	doneCh    chan struct{}
	shutting  bool // true when stopped by server shutdown (do not clear desired_running)
}

func newLuaTaskRuntime(qid int64) *luaTaskRuntime {
	return &luaTaskRuntime{
		queryID: qid,
		status:  "stopped",
	}
}

func (t *luaTaskRuntime) summaryLocked() LuaTaskSummary {
	return LuaTaskSummary{
		QueryID:    t.queryID,
		Status:     t.status,
		LastError:  t.lastError,
		PrintCount: len(t.prints),
		HasReport:  t.hasReport,
		HasDraft:   t.hasDraft,
		DraftCode:  t.draftCode,
		StartedAt:  t.startedAt,
	}
}

// LuaManager manages long-running Lua tasks, persistence, and on-demand WS subscriptions.
type LuaManager struct {
	reg         *engine.Registry
	stopTimeout time.Duration

	mu         sync.RWMutex
	tasks      map[int64]*luaTaskRuntime
	clients    map[uint64]*wsClientEntry
	printSubs  map[int64]map[uint64]struct{}
	reportSubs map[int64]map[uint64]struct{}
	nextClient atomic.Uint64

	rootCtx context.Context
}

func NewLuaManager(reg *engine.Registry, stopTimeout time.Duration) *LuaManager {
	if stopTimeout <= 0 {
		stopTimeout = 10 * time.Second
	}
	return &LuaManager{
		reg:         reg,
		stopTimeout: stopTimeout,
		tasks:       map[int64]*luaTaskRuntime{},
		clients:     map[uint64]*wsClientEntry{},
		printSubs:   map[int64]map[uint64]struct{}{},
		reportSubs:  map[int64]map[uint64]struct{}{},
	}
}

func (m *LuaManager) getOrCreateTask(qid int64) *luaTaskRuntime {
	m.mu.Lock()
	defer m.mu.Unlock()
	t, ok := m.tasks[qid]
	if !ok {
		t = newLuaTaskRuntime(qid)
		m.tasks[qid] = t
	}
	return t
}

// LockTaskOp locks the per-task operation mutex and returns the unlock func.
// Used to serialize confirmed-version writes with Start / ApplyDraft / DeleteTask.
func (m *LuaManager) LockTaskOp(queryID int64) func() {
	t := m.getOrCreateTask(queryID)
	t.opMu.Lock()
	return t.opMu.Unlock
}

// EnsureConfirmedEditable returns an error while the task is running or stopping:
// Lua script code cannot be modified while the task is active.
func (m *LuaManager) EnsureConfirmedEditable(queryID int64) error {
	t := m.getOrCreateTask(queryID)
	t.mu.Lock()
	active := t.status == "running" || t.status == "stopping"
	t.mu.Unlock()
	if active {
		return fmt.Errorf("任务运行中不可修改代码，请先停止任务")
	}
	return nil
}

// StartRuntime loads persisted task state/logs, auto-starts desired_running tasks,
// and runs background push/flush workers until ctx is canceled.
func (m *LuaManager) StartRuntime(ctx context.Context) {
	m.rootCtx = ctx

	// 1. Load persisted states and print buffers
	states, err := app.ListLuaTaskStates()
	if err != nil {
		if app.Logger != nil {
			app.Logger.Warn("load lua task states failed", zap.Error(err))
		}
	}
	var autoStartIDs []int64
	for qid, st := range states {
		t := m.getOrCreateTask(qid)
		t.mu.Lock()
		if st.DraftCode.Valid {
			t.hasDraft = true
			t.draftCode = st.DraftCode.String
		}
		if st.HasReport && st.ReportJSON.Valid {
			var v any
			if err := gojson.Unmarshal([]byte(st.ReportJSON.String), &v); err == nil {
				t.hasReport = true
				t.reportVal = v
			}
		}
		t.lastError = st.LastError
		t.startedAt = st.StartedAt
		if st.Status == "error" {
			t.status = "error"
		} else {
			t.status = "stopped"
		}
		if lines, err := app.LoadLuaTaskPrints(qid, MaxLuaPrintLines); err == nil && len(lines) > 0 {
			t.prints = lines
			t.lastBroadcastPrintCount = len(lines)
		}
		t.mu.Unlock()
		if st.DesiredRunning {
			autoStartIDs = append(autoStartIDs, qid)
		}
	}

	// 2. Auto-start tasks that were running before restart (preserve persisted print/report)
	for _, qid := range autoStartIDs {
		if err := m.start(qid, false); err != nil && app.Logger != nil {
			app.Logger.Warn("auto-start lua task failed", zap.Int64("query_id", qid), zap.Error(err))
		}
	}

	// 3. Background loop: push prints (100ms), flush prints to DB (500ms), graceful shutdown on ctx.Done()
	app.AddWorker()
	go func() {
		defer app.DoneWorker()
		pushTicker := time.NewTicker(100 * time.Millisecond)
		flushTicker := time.NewTicker(500 * time.Millisecond)
		defer pushTicker.Stop()
		defer flushTicker.Stop()

		for {
			select {
			case <-pushTicker.C:
				m.flushPushPrints()
			case <-flushTicker.C:
				m.flushDBPrints()
				m.broadcastPrintCountChanges()
			case <-ctx.Done():
				m.shutdownAll()
				return
			}
		}
	}()
}

func (m *LuaManager) shutdownAll() {
	m.mu.RLock()
	tasks := make([]*luaTaskRuntime, 0, len(m.tasks))
	for _, t := range m.tasks {
		tasks = append(tasks, t)
	}
	m.mu.RUnlock()

	var wg sync.WaitGroup
	for _, t := range tasks {
		t.mu.Lock()
		isActive := t.status == "running" || t.status == "stopping"
		doneCh := t.doneCh
		cancel := t.runCancel
		if isActive {
			t.shutting = true
			t.status = "stopping"
			t.stopOnce.Do(func() {
				if t.stopCh != nil {
					close(t.stopCh)
				}
			})
		}
		t.mu.Unlock()

		if isActive && doneCh != nil {
			wg.Add(1)
			go func(done <-chan struct{}, c context.CancelFunc) {
				defer wg.Done()
				timer := time.NewTimer(m.stopTimeout)
				defer timer.Stop()
				select {
				case <-done:
				case <-timer.C:
					if c != nil {
						c()
					}
					<-done
				}
			}(doneCh, cancel)
		}
	}
	wg.Wait()
	m.flushDBPrints()
}

// RegisterClient registers a WS connection for status broadcasts and on-demand subscriptions.
func (m *LuaManager) RegisterClient(send func(wsResponse) bool) uint64 {
	id := m.nextClient.Add(1)
	m.mu.Lock()
	m.clients[id] = &wsClientEntry{id: id, send: send}
	m.mu.Unlock()
	return id
}

// UnregisterClient removes a WS connection and all its subscriptions.
func (m *LuaManager) UnregisterClient(clientID uint64) {
	m.mu.Lock()
	delete(m.clients, clientID)
	for qid, subs := range m.printSubs {
		delete(subs, clientID)
		if len(subs) == 0 {
			delete(m.printSubs, qid)
		}
	}
	for qid, subs := range m.reportSubs {
		delete(subs, clientID)
		if len(subs) == 0 {
			delete(m.reportSubs, qid)
		}
	}
	m.mu.Unlock()
}

// Subscribe subscribes a WS client to print or report channel of a task and returns current snapshot.
func (m *LuaManager) Subscribe(clientID uint64, queryID int64, channel string) (map[string]any, error) {
	t := m.getOrCreateTask(queryID)
	switch channel {
	case "print":
		m.mu.Lock()
		if m.printSubs[queryID] == nil {
			m.printSubs[queryID] = map[uint64]struct{}{}
		}
		m.printSubs[queryID][clientID] = struct{}{}
		m.mu.Unlock()

		t.mu.Lock()
		lines := make([]string, len(t.prints))
		copy(lines, t.prints)
		t.mu.Unlock()
		return map[string]any{
			"query_id":  queryID,
			"lines":     lines,
			"max_lines": MaxLuaPrintLines,
		}, nil

	case "report":
		m.mu.Lock()
		if m.reportSubs[queryID] == nil {
			m.reportSubs[queryID] = map[uint64]struct{}{}
		}
		m.reportSubs[queryID][clientID] = struct{}{}
		m.mu.Unlock()

		t.mu.Lock()
		hasRep := t.hasReport
		val := t.reportVal
		t.mu.Unlock()
		return map[string]any{
			"query_id":   queryID,
			"has_report": hasRep,
			"value":      val,
		}, nil

	default:
		return nil, fmt.Errorf("不支持的订阅频道: %s", channel)
	}
}

// Unsubscribe removes a WS client subscription.
func (m *LuaManager) Unsubscribe(clientID uint64, queryID int64, channel string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if channel == "" || channel == "print" {
		if subs := m.printSubs[queryID]; subs != nil {
			delete(subs, clientID)
			if len(subs) == 0 {
				delete(m.printSubs, queryID)
			}
		}
	}
	if channel == "" || channel == "report" {
		if subs := m.reportSubs[queryID]; subs != nil {
			delete(subs, clientID)
			if len(subs) == 0 {
				delete(m.reportSubs, queryID)
			}
		}
	}
}

// ListSummaries returns summaries for all given query IDs.
func (m *LuaManager) ListSummaries(queryIDs []int64) map[int64]LuaTaskSummary {
	out := make(map[int64]LuaTaskSummary, len(queryIDs))
	for _, qid := range queryIDs {
		t := m.getOrCreateTask(qid)
		t.mu.Lock()
		out[qid] = t.summaryLocked()
		t.mu.Unlock()
	}
	return out
}

// Start launches a Lua task using its confirmed code in saved_queries,
// clearing previous server-side print and report output.
func (m *LuaManager) Start(queryID int64) error {
	return m.start(queryID, true)
}

func (m *LuaManager) start(queryID int64, clearOutput bool) error {
	unlock := m.LockTaskOp(queryID)
	defer unlock()
	q, err := app.GetSavedQueryByID(queryID, app.LuaEngineKey)
	if err != nil {
		return err
	}
	if q == nil {
		return fmt.Errorf("脚本不存在")
	}
	code := q.SQL
	if strings.TrimSpace(code) == "" {
		return fmt.Errorf("确定版本脚本为空，请先编辑并应用脚本")
	}
	if err := validateLuaSyntax(code); err != nil {
		return fmt.Errorf("脚本语法错误: %v", err)
	}

	t := m.getOrCreateTask(queryID)
	t.mu.Lock()
	if t.status == "running" || t.status == "stopping" {
		t.mu.Unlock()
		return fmt.Errorf("任务已在运行中")
	}

	if clearOutput {
		t.prints = nil
		t.pendingDBPrints = nil
		t.pendingPushPrints = nil
		t.hasReport = false
		t.reportVal = nil
	}

	runCtx, cancel := context.WithCancel(context.Background())
	stopCh := make(chan struct{})
	doneCh := make(chan struct{})
	now := time.Now().UTC().Format(time.RFC3339)

	t.status = "running"
	t.lastError = ""
	t.startedAt = now
	t.runCancel = cancel
	t.stopCh = stopCh
	t.stopOnce = sync.Once{}
	t.doneCh = doneCh
	t.shutting = false
	t.mu.Unlock()

	if clearOutput {
		_ = app.ClearLuaTaskPrints(queryID)
		_ = app.SaveLuaTaskReport(queryID, false, "")
		m.pushToSubscribers(m.printSubs, queryID, wsResponse{
			Event: "lua_task_print",
			OK:    true,
			Data: map[string]any{
				"query_id": queryID,
				"cleared":  true,
				"lines":    []string{},
			},
		})
		m.pushToSubscribers(m.reportSubs, queryID, wsResponse{
			Event: "lua_task_report",
			OK:    true,
			Data: map[string]any{
				"query_id":   queryID,
				"has_report": false,
				"value":      nil,
			},
		})
	}

	_ = app.SetLuaTaskDesiredRunning(queryID, true)
	_ = app.UpsertLuaTaskStatus(queryID, "running", "", now)
	m.broadcastStatus(queryID)

	go m.runTaskLoop(t, runCtx, stopCh, doneCh, code)
	return nil
}

func (m *LuaManager) runTaskLoop(
	t *luaTaskRuntime,
	runCtx context.Context,
	stopCh chan struct{},
	doneCh chan struct{},
	code string,
) {
	defer close(doneCh)

	err := runLuaTaskScript(
		runCtx,
		stopCh,
		m.reg,
		code,
		func(line string) {
			m.appendPrint(t, line)
		},
		func(val any) {
			m.setReport(t, val)
		},
	)

	t.mu.Lock()
	wasStopping := t.status == "stopping"
	wasShutting := t.shutting
	cancel := t.runCancel
	t.runCancel = nil
	t.stopCh = nil
	t.doneCh = nil
	t.shutting = false

	var newStatus, newErr string
	if wasStopping || wasShutting || runCtx.Err() != nil {
		newStatus = "stopped"
		newErr = ""
	} else if err != nil {
		newStatus = "error"
		newErr = err.Error()
	} else {
		newStatus = "stopped"
		newErr = ""
	}
	t.status = newStatus
	t.lastError = newErr
	startedAt := t.startedAt
	t.mu.Unlock()

	if cancel != nil {
		cancel()
	}

	if newErr != "" {
		m.appendPrint(t, "[ERROR] "+newErr)
	}
	if !wasShutting {
		_ = app.SetLuaTaskDesiredRunning(t.queryID, false)
	}
	_ = app.UpsertLuaTaskStatus(t.queryID, newStatus, newErr, startedAt)
	m.flushPushPrintsFor(t)
	m.flushDBPrintsFor(t)
	m.broadcastStatus(t.queryID)
}

// Stop triggers graceful stop (running() -> false, wakes sleep), and force-cancels after stopTimeout.
func (m *LuaManager) Stop(queryID int64) error {
	t := m.getOrCreateTask(queryID)
	t.mu.Lock()
	if t.status != "running" && t.status != "stopping" {
		t.mu.Unlock()
		return nil
	}
	t.status = "stopping"
	doneCh := t.doneCh
	cancel := t.runCancel
	t.stopOnce.Do(func() {
		if t.stopCh != nil {
			close(t.stopCh)
		}
	})
	startedAt := t.startedAt
	t.mu.Unlock()

	_ = app.SetLuaTaskDesiredRunning(queryID, false)
	_ = app.UpsertLuaTaskStatus(queryID, "stopping", "", startedAt)
	m.broadcastStatus(queryID)

	if doneCh == nil {
		return nil
	}

	timer := time.NewTimer(m.stopTimeout)
	defer timer.Stop()
	select {
	case <-doneCh:
		return nil
	case <-timer.C:
		if cancel != nil {
			cancel()
		}
		<-doneCh
		return nil
	}
}

// SaveDraft persists editing draft code without affecting the confirmed version or running task.
func (m *LuaManager) SaveDraft(queryID int64, code string) error {
	q, err := app.GetSavedQueryByID(queryID, app.LuaEngineKey)
	if err != nil {
		return err
	}
	if q == nil {
		return fmt.Errorf("脚本不存在")
	}
	t := m.getOrCreateTask(queryID)
	if code == q.SQL {
		if err := app.ClearLuaTaskDraft(queryID); err != nil {
			return err
		}
		t.mu.Lock()
		t.hasDraft = false
		t.draftCode = ""
		t.mu.Unlock()
	} else {
		if err := app.SaveLuaTaskDraft(queryID, code); err != nil {
			return err
		}
		t.mu.Lock()
		t.hasDraft = true
		t.draftCode = code
		t.mu.Unlock()
	}
	m.broadcastStatus(queryID)
	return nil
}

// DiscardDraft drops uncommitted draft changes.
func (m *LuaManager) DiscardDraft(queryID int64) error {
	if err := app.ClearLuaTaskDraft(queryID); err != nil {
		return err
	}
	t := m.getOrCreateTask(queryID)
	t.mu.Lock()
	t.hasDraft = false
	t.draftCode = ""
	t.mu.Unlock()
	m.broadcastStatus(queryID)
	return nil
}

// ApplyDraft validates syntax and promotes editing code to the confirmed version.
// Only allowed when the task is NOT running or stopping.
func (m *LuaManager) ApplyDraft(queryID int64, code string) (*app.SavedQuery, error) {
	unlock := m.LockTaskOp(queryID)
	defer unlock()
	q, err := app.GetSavedQueryByID(queryID, app.LuaEngineKey)
	if err != nil {
		return nil, err
	}
	if q == nil {
		return nil, fmt.Errorf("脚本不存在")
	}
	t := m.getOrCreateTask(queryID)
	t.mu.Lock()
	active := t.status == "running" || t.status == "stopping"
	t.mu.Unlock()
	if active {
		return nil, fmt.Errorf("任务运行中不可应用，请先停止任务")
	}
	if err := validateLuaSyntax(code); err != nil {
		return nil, fmt.Errorf("语法错误，无法应用: %v", err)
	}
	updated, err := app.UpdateSavedQuery(queryID, app.LuaEngineKey, q.Name, code)
	if err != nil {
		return nil, err
	}
	_ = app.ClearLuaTaskDraft(queryID)
	t.mu.Lock()
	t.hasDraft = false
	t.draftCode = ""
	t.mu.Unlock()
	m.broadcastStatus(queryID)
	return updated, nil
}

// ClearPrint clears both memory and persisted print logs for a task.
func (m *LuaManager) ClearPrint(queryID int64) error {
	t := m.getOrCreateTask(queryID)
	t.mu.Lock()
	t.prints = nil
	t.pendingDBPrints = nil
	t.pendingPushPrints = nil
	t.mu.Unlock()

	if err := app.ClearLuaTaskPrints(queryID); err != nil {
		return err
	}
	m.pushToSubscribers(m.printSubs, queryID, wsResponse{
		Event: "lua_task_print",
		OK:    true,
		Data: map[string]any{
			"query_id": queryID,
			"cleared":  true,
			"lines":    []string{},
		},
	})
	m.broadcastStatus(queryID)
	return nil
}

// ClearReport clears both memory and persisted report for a task.
func (m *LuaManager) ClearReport(queryID int64) error {
	t := m.getOrCreateTask(queryID)
	t.mu.Lock()
	t.hasReport = false
	t.reportVal = nil
	t.mu.Unlock()

	if err := app.SaveLuaTaskReport(queryID, false, ""); err != nil {
		return err
	}
	m.pushToSubscribers(m.reportSubs, queryID, wsResponse{
		Event: "lua_task_report",
		OK:    true,
		Data: map[string]any{
			"query_id":   queryID,
			"has_report": false,
			"value":      nil,
		},
	})
	m.broadcastStatus(queryID)
	return nil
}

// DeleteTask deletes runtime state and persisted task data; refuses if task is active.
func (m *LuaManager) DeleteTask(queryID int64) error {
	unlock := m.LockTaskOp(queryID)
	defer unlock()
	t := m.getOrCreateTask(queryID)
	t.mu.Lock()
	active := t.status == "running" || t.status == "stopping"
	t.mu.Unlock()
	if active {
		return fmt.Errorf("任务运行中无法删除，请先停止任务")
	}
	if err := app.DeleteLuaTaskData(queryID); err != nil {
		return err
	}
	m.mu.Lock()
	delete(m.tasks, queryID)
	delete(m.printSubs, queryID)
	delete(m.reportSubs, queryID)
	m.mu.Unlock()
	return nil
}

func (m *LuaManager) appendPrint(t *luaTaskRuntime, line string) {
	// 按换行拆分，确保行数统计精确
	parts := strings.Split(line, "\n")
	t.mu.Lock()
	t.prints = append(t.prints, parts...)
	if len(t.prints) > MaxLuaPrintLines {
		t.prints = t.prints[len(t.prints)-MaxLuaPrintLines:]
	}
	t.pendingDBPrints = append(t.pendingDBPrints, parts...)
	if len(t.pendingDBPrints) > MaxLuaPrintLines {
		t.pendingDBPrints = t.pendingDBPrints[len(t.pendingDBPrints)-MaxLuaPrintLines:]
	}
	if m.hasPrintSubscribers(t.queryID) {
		t.pendingPushPrints = append(t.pendingPushPrints, parts...)
		if len(t.pendingPushPrints) > MaxLuaPrintLines {
			t.pendingPushPrints = t.pendingPushPrints[len(t.pendingPushPrints)-MaxLuaPrintLines:]
		}
	}
	t.mu.Unlock()
}

func (m *LuaManager) setReport(t *luaTaskRuntime, val any) {
	b, err := gojson.Marshal(val)
	if err != nil {
		return
	}
	t.mu.Lock()
	hadReport := t.hasReport
	t.hasReport = true
	t.reportVal = val
	t.mu.Unlock()

	_ = app.SaveLuaTaskReport(t.queryID, true, string(b))

	m.pushToSubscribers(m.reportSubs, t.queryID, wsResponse{
		Event: "lua_task_report",
		OK:    true,
		Data: map[string]any{
			"query_id":   t.queryID,
			"has_report": true,
			"value":      val,
		},
	})
	if !hadReport {
		m.broadcastStatus(t.queryID)
	}
}

func (m *LuaManager) hasPrintSubscribers(queryID int64) bool {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return len(m.printSubs[queryID]) > 0
}

func (m *LuaManager) flushPushPrints() {
	m.mu.RLock()
	tasks := make([]*luaTaskRuntime, 0, len(m.tasks))
	for _, t := range m.tasks {
		tasks = append(tasks, t)
	}
	m.mu.RUnlock()
	for _, t := range tasks {
		m.flushPushPrintsFor(t)
	}
}

func (m *LuaManager) flushPushPrintsFor(t *luaTaskRuntime) {
	t.mu.Lock()
	if len(t.pendingPushPrints) == 0 {
		t.mu.Unlock()
		return
	}
	lines := t.pendingPushPrints
	t.pendingPushPrints = nil
	total := len(t.prints)
	t.mu.Unlock()

	m.pushToSubscribers(m.printSubs, t.queryID, wsResponse{
		Event: "lua_task_print",
		OK:    true,
		Data: map[string]any{
			"query_id":    t.queryID,
			"lines":       lines,
			"print_count": total,
		},
	})
}

func (m *LuaManager) flushDBPrints() {
	m.mu.RLock()
	tasks := make([]*luaTaskRuntime, 0, len(m.tasks))
	for _, t := range m.tasks {
		tasks = append(tasks, t)
	}
	m.mu.RUnlock()
	for _, t := range tasks {
		m.flushDBPrintsFor(t)
	}
}

func (m *LuaManager) flushDBPrintsFor(t *luaTaskRuntime) {
	t.mu.Lock()
	if len(t.pendingDBPrints) == 0 {
		t.mu.Unlock()
		return
	}
	lines := t.pendingDBPrints
	t.pendingDBPrints = nil
	t.mu.Unlock()

	if err := app.AppendLuaTaskPrints(t.queryID, lines, MaxLuaPrintLines); err != nil && app.Logger != nil {
		app.Logger.Warn("flush lua task prints failed", zap.Int64("query_id", t.queryID), zap.Error(err))
	}
}

// broadcastPrintCountChanges notifies clients every 500ms when a task's print_count changed,
// so collapsed print panels still show live line counts without pushing log bodies.
func (m *LuaManager) broadcastPrintCountChanges() {
	m.mu.RLock()
	tasks := make([]*luaTaskRuntime, 0, len(m.tasks))
	for _, t := range m.tasks {
		tasks = append(tasks, t)
	}
	m.mu.RUnlock()

	for _, t := range tasks {
		t.mu.Lock()
		changed := len(t.prints) != t.lastBroadcastPrintCount
		t.mu.Unlock()
		if changed {
			m.broadcastStatus(t.queryID)
		}
	}
}

func (m *LuaManager) pushToSubscribers(subMap map[int64]map[uint64]struct{}, queryID int64, resp wsResponse) {
	m.mu.RLock()
	subs := subMap[queryID]
	if len(subs) == 0 {
		m.mu.RUnlock()
		return
	}
	targets := make([]func(wsResponse) bool, 0, len(subs))
	for cid := range subs {
		if c, ok := m.clients[cid]; ok {
			targets = append(targets, c.send)
		}
	}
	m.mu.RUnlock()

	for _, send := range targets {
		send(resp)
	}
}

func (m *LuaManager) broadcastStatus(queryID int64) {
	t := m.getOrCreateTask(queryID)
	t.mu.Lock()
	t.lastBroadcastPrintCount = len(t.prints)
	sum := t.summaryLocked()
	t.mu.Unlock()

	m.mu.RLock()
	targets := make([]func(wsResponse) bool, 0, len(m.clients))
	for _, c := range m.clients {
		targets = append(targets, c.send)
	}
	m.mu.RUnlock()

	resp := wsResponse{
		Event: "lua_task_status",
		OK:    true,
		Data:  sum,
	}
	for _, send := range targets {
		send(resp)
	}
}

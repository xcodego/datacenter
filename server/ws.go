package server

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"

	"datacenter/app"
	"datacenter/engine"

	"github.com/gorilla/websocket"
	"go.uber.org/zap"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true },
}

type wsRequest struct {
	ID      string          `json:"id"`
	Action  string          `json:"action"`
	Token   string          `json:"token"`
	Engine  string          `json:"engine,omitempty"`
	Path    json.RawMessage `json:"path,omitempty"`
	Payload json.RawMessage `json:"payload,omitempty"`
}

type wsResponse struct {
	ID    string `json:"id"`
	Event string `json:"event,omitempty"`
	OK    bool   `json:"ok"`
	Data  any    `json:"data,omitempty"`
	Error string `json:"error,omitempty"`
}

func (s *Server) handleWS(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		app.Logger.Warn("ws upgrade failed", zap.Error(err))
		return
	}
	defer conn.Close()

	// 连接断开时取消所有进行中的请求
	connCtx, connCancel := context.WithCancel(context.Background())
	defer connCancel()

	var writeMu sync.Mutex
	send := func(resp wsResponse) bool {
		writeMu.Lock()
		defer writeMu.Unlock()
		return conn.WriteJSON(resp) == nil
	}

	var luaClientID uint64
	if s.luaMgr != nil {
		luaClientID = s.luaMgr.RegisterClient(send)
		defer s.luaMgr.UnregisterClient(luaClientID)
	}

	// 进行中的 query/mutate：id -> cancel，供客户端手动取消
	var inflightMu sync.Mutex
	inflight := map[string]context.CancelFunc{}

	for {
		_, data, err := conn.ReadMessage()
		if err != nil {
			return
		}
		var req wsRequest
		if err := json.Unmarshal(data, &req); err != nil {
			send(wsResponse{ID: "", OK: false, Error: "请求数据不是合法的 JSON"})
			continue
		}

		switch req.Action {
		case "cancel":
			if app.GetSession(req.Token) == nil {
				send(wsResponse{ID: req.ID, OK: false, Error: "unauthorized"})
				continue
			}
			var p struct {
				Target string `json:"target"`
			}
			_ = json.Unmarshal(req.Payload, &p)
			inflightMu.Lock()
			cancel := inflight[p.Target]
			inflightMu.Unlock()
			if cancel != nil {
				cancel()
			}
			send(wsResponse{ID: req.ID, OK: true, Data: map[string]any{"canceled": cancel != nil}})
			continue
		case "lua_exec":
			if app.GetSession(req.Token) == nil {
				send(wsResponse{ID: req.ID, OK: false, Error: "unauthorized"})
				continue
			}
			reqCopy := req
			ctx, cancel := context.WithCancel(connCtx)
			inflightMu.Lock()
			inflight[reqCopy.ID] = cancel
			inflightMu.Unlock()
			go func() {
				defer func() {
					inflightMu.Lock()
					delete(inflight, reqCopy.ID)
					inflightMu.Unlock()
					cancel()
				}()
				var p struct {
					Code string `json:"code"`
				}
				if err := json.Unmarshal(reqCopy.Payload, &p); err != nil {
					send(wsResponse{ID: reqCopy.ID, OK: false, Error: "请求参数格式错误"})
					return
				}
				start := time.Now()
				// 对高频 print 做固定频率合批限流（最多每 100ms 发 1 条），
				// 避免大量 WS 消息打满连接或阻塞前端主线程，确保「取消执行」随时秒级响应。
				var printMu sync.Mutex
				var printBuf []string
				var droppedLines int64
				const maxPrintBufLines = 1000
				flushPrint := func(force bool) {
					printMu.Lock()
					if (!force && ctx.Err() != nil) || (len(printBuf) == 0 && droppedLines == 0) {
						if !force && ctx.Err() != nil {
							printBuf = printBuf[:0]
							droppedLines = 0
						}
						printMu.Unlock()
						return
					}
					var text string
					if droppedLines > 0 {
						prefix := fmt.Sprintf("... (已省略 %d 行高频输出)", droppedLines)
						if len(printBuf) > 0 {
							text = prefix + "\n" + strings.Join(printBuf, "\n")
						} else {
							text = prefix
						}
					} else {
						text = strings.Join(printBuf, "\n")
					}
					printBuf = printBuf[:0]
					droppedLines = 0
					printMu.Unlock()
					if !force && ctx.Err() != nil {
						return
					}
					send(wsResponse{ID: reqCopy.ID, Event: "lua_print", OK: true, Data: map[string]any{"text": text}})
				}
				flushStop := make(chan struct{})
				flushDone := make(chan struct{})
				go func() {
					defer close(flushDone)
					ticker := time.NewTicker(100 * time.Millisecond)
					defer ticker.Stop()
					for {
						select {
						case <-ticker.C:
							if ctx.Err() == nil {
								flushPrint(false)
							}
						case <-ctx.Done():
							return
						case <-flushStop:
							return
						}
					}
				}()

				err := runLuaScript(
					ctx,
					s.reg,
					p.Code,
					func(line string) {
						if ctx.Err() != nil {
							return
						}
						printMu.Lock()
						if len(printBuf) >= maxPrintBufLines {
							// 滑动窗口：保留最新行，避免高频 print 撑爆内存
							drop := len(printBuf) - maxPrintBufLines + 1
							printBuf = printBuf[drop:]
							droppedLines += int64(drop)
						}
						printBuf = append(printBuf, line)
						printMu.Unlock()
					},
					func(val any) {
						if ctx.Err() != nil {
							return
						}
						send(wsResponse{ID: reqCopy.ID, Event: "lua_report", OK: true, Data: map[string]any{"value": val}})
					},
				)
				close(flushStop)
				<-flushDone
				if ctx.Err() == nil {
					flushPrint(true)
				}
				elapsed := time.Since(start).Milliseconds()
				if err != nil {
					errMsg := err.Error()
					if ctx.Err() != nil && !strings.HasPrefix(errMsg, "已取消") {
						errMsg = "已取消"
					}
					send(wsResponse{ID: reqCopy.ID, OK: false, Error: errMsg, Data: map[string]any{"elapsed_ms": elapsed}})
					return
				}
				send(wsResponse{ID: reqCopy.ID, OK: true, Data: map[string]any{"elapsed_ms": elapsed}})
			}()
			continue
		case "lua_task_list", "lua_task_start", "lua_task_stop",
			"lua_task_subscribe", "lua_task_unsubscribe",
			"lua_task_clear_print", "lua_task_clear_report":
			if app.GetSession(req.Token) == nil {
				send(wsResponse{ID: req.ID, OK: false, Error: "unauthorized"})
				continue
			}
			reqCopy := req
			if reqCopy.Action == "lua_task_stop" {
				// 优雅停止可能等待最多 lua_stop_timeout_sec 秒，放到协程里避免阻塞读循环
				go func() {
					send(s.handleLuaTask(luaClientID, &reqCopy))
				}()
				continue
			}
			if !send(s.handleLuaTask(luaClientID, &reqCopy)) {
				return
			}
			continue
		case "query", "mutate", "sql_batch":
			// 手动执行：不设超时，可被 cancel 中止；放到协程里，读循环才能继续接收 cancel
			reqCopy := req
			ctx, cancel := context.WithCancel(connCtx)
			inflightMu.Lock()
			inflight[reqCopy.ID] = cancel
			inflightMu.Unlock()
			go func() {
				defer func() {
					inflightMu.Lock()
					delete(inflight, reqCopy.ID)
					inflightMu.Unlock()
					cancel()
				}()
				resp := s.dispatch(ctx, &reqCopy)
				if !resp.OK && ctx.Err() != nil && !strings.HasPrefix(resp.Error, "已取消") {
					resp.Error = "已取消"
				}
				send(resp)
			}()
			continue
		}

		resp := s.dispatch(connCtx, &req)
		if !send(resp) {
			return
		}
	}
}

func (s *Server) dispatch(ctx context.Context, req *wsRequest) wsResponse {
	// 查询/变更由用户手动触发，可能运行很久：不设超时（由 cancel 手动中止）；其余请求保持 30s
	if req.Action != "query" && req.Action != "mutate" && req.Action != "sql_batch" {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, 30*time.Second)
		defer cancel()
	}

	if req.Action != "login" {
		sess := app.GetSession(req.Token)
		if sess == nil {
			return wsResponse{ID: req.ID, OK: false, Error: "unauthorized"}
		}
		switch req.Action {
		case "logout":
			app.DeleteSession(req.Token)
			return wsResponse{ID: req.ID, OK: true, Data: map[string]any{"ok": true}}
		case "totp_setup", "totp_enable", "totp_disable":
			return s.handleTOTP(req, sess)
		case "user_list", "user_create", "user_update", "user_reset_password", "user_clear_totp", "user_delete":
			if sess.Role != app.RoleAdmin {
				return wsResponse{ID: req.ID, OK: false, Error: "需要管理员权限"}
			}
			return s.handleUsers(req, sess)
		case "list_engines", "health", "browse", "query", "mutate", "sql_batch":
			return s.handleEngine(ctx, req)
		case "saved_query_list", "saved_query_create", "saved_query_update", "saved_query_delete":
			return s.handleSavedQueries(req)
		case "cdc_list", "cdc_create_mysql", "cdc_create_tidb", "cdc_pause", "cdc_resume", "cdc_drop", "cdc_export", "cdc_import":
			return s.handleCDC(ctx, req, sess)
		case "sink_list", "sink_create", "sink_add_downstream", "sink_drop_downstream",
			"sink_pause_downstream", "sink_resume_downstream", "sink_update_sql",
			"sink_pause", "sink_resume", "sink_drop", "sink_export", "sink_import":
			return s.handleSink(ctx, req, sess)
		case "task_list", "task_detail", "task_create", "task_update_rate_limit", "task_pause", "task_resume", "task_drop":
			return s.handleTask(ctx, req, sess)
		default:
			return wsResponse{ID: req.ID, OK: false, Error: "不支持的操作"}
		}
	}
	return s.handleLogin(req)
}

func (s *Server) handleLogin(req *wsRequest) wsResponse {
	var p struct {
		Username string `json:"username"`
		Password string `json:"password"`
		TOTPCode string `json:"totp_code"`
	}
	if err := json.Unmarshal(req.Payload, &p); err != nil {
		return wsResponse{ID: req.ID, OK: false, Error: "请求参数格式不对"}
	}
	res, err := app.Login(p.Username, p.Password, p.TOTPCode)
	if err != nil {
		return wsResponse{ID: req.ID, OK: false, Error: err.Error()}
	}
	return wsResponse{ID: req.ID, OK: true, Data: res}
}

func (s *Server) handleTOTP(req *wsRequest, sess *app.Session) wsResponse {
	switch req.Action {
	case "totp_setup":
		res, err := app.TOTPSetup(sess.UserID, sess.Username)
		if err != nil {
			return wsResponse{ID: req.ID, OK: false, Error: err.Error()}
		}
		return wsResponse{ID: req.ID, OK: true, Data: res}
	case "totp_enable":
		var p struct {
			Code string `json:"code"`
		}
		_ = json.Unmarshal(req.Payload, &p)
		if err := app.TOTPEnable(sess.UserID, p.Code); err != nil {
			return wsResponse{ID: req.ID, OK: false, Error: err.Error()}
		}
		return wsResponse{ID: req.ID, OK: true, Data: map[string]any{"totp_enabled": true}}
	case "totp_disable":
		var p struct {
			Password string `json:"password"`
			Code     string `json:"code"`
		}
		_ = json.Unmarshal(req.Payload, &p)
		if err := app.TOTPDisable(sess.UserID, p.Password, p.Code); err != nil {
			return wsResponse{ID: req.ID, OK: false, Error: err.Error()}
		}
		return wsResponse{ID: req.ID, OK: true, Data: map[string]any{"totp_enabled": false}}
	default:
		return wsResponse{ID: req.ID, OK: false, Error: "不支持的操作"}
	}
}

func (s *Server) handleUsers(req *wsRequest, sess *app.Session) wsResponse {
	switch req.Action {
	case "user_list":
		users, err := app.ListUsers()
		if err != nil {
			return wsResponse{ID: req.ID, OK: false, Error: err.Error()}
		}
		return wsResponse{ID: req.ID, OK: true, Data: users}
	case "user_create":
		var p struct {
			Username string `json:"username"`
			Password string `json:"password"`
			Role     string `json:"role"`
		}
		if err := json.Unmarshal(req.Payload, &p); err != nil {
			return wsResponse{ID: req.ID, OK: false, Error: "请求参数格式不对"}
		}
		if p.Role == "" {
			p.Role = app.RoleUser
		}
		u, err := app.CreateUser(p.Username, p.Password, p.Role)
		if err != nil {
			return wsResponse{ID: req.ID, OK: false, Error: err.Error()}
		}
		u.PasswordHash = ""
		u.TOTPSecret = ""
		return wsResponse{ID: req.ID, OK: true, Data: u}
	case "user_update":
		var p struct {
			ID      int64   `json:"id"`
			Role    *string `json:"role"`
			Enabled *bool   `json:"enabled"`
		}
		if err := json.Unmarshal(req.Payload, &p); err != nil {
			return wsResponse{ID: req.ID, OK: false, Error: "请求参数格式不对"}
		}
		if err := app.UpdateUser(p.ID, p.Role, p.Enabled); err != nil {
			return wsResponse{ID: req.ID, OK: false, Error: err.Error()}
		}
		if p.Enabled != nil && !*p.Enabled {
			app.InvalidateUserSessions(p.ID)
		}
		return wsResponse{ID: req.ID, OK: true, Data: map[string]any{"ok": true}}
	case "user_reset_password":
		var p struct {
			ID       int64  `json:"id"`
			Password string `json:"password"`
		}
		if err := json.Unmarshal(req.Payload, &p); err != nil {
			return wsResponse{ID: req.ID, OK: false, Error: "请求参数格式不对"}
		}
		if err := app.ResetUserPassword(p.ID, p.Password); err != nil {
			return wsResponse{ID: req.ID, OK: false, Error: err.Error()}
		}
		app.InvalidateUserSessions(p.ID)
		return wsResponse{ID: req.ID, OK: true, Data: map[string]any{"ok": true}}
	case "user_clear_totp":
		var p struct {
			ID int64 `json:"id"`
		}
		if err := json.Unmarshal(req.Payload, &p); err != nil {
			return wsResponse{ID: req.ID, OK: false, Error: "请求参数格式不对"}
		}
		if err := app.ClearUserTOTP(p.ID); err != nil {
			return wsResponse{ID: req.ID, OK: false, Error: err.Error()}
		}
		return wsResponse{ID: req.ID, OK: true, Data: map[string]any{"ok": true}}
	case "user_delete":
		var p struct {
			ID int64 `json:"id"`
		}
		if err := json.Unmarshal(req.Payload, &p); err != nil {
			return wsResponse{ID: req.ID, OK: false, Error: "请求参数格式不对"}
		}
		if err := app.DeleteUser(p.ID, sess.UserID); err != nil {
			return wsResponse{ID: req.ID, OK: false, Error: err.Error()}
		}
		app.InvalidateUserSessions(p.ID)
		return wsResponse{ID: req.ID, OK: true, Data: map[string]any{"ok": true}}
	default:
		return wsResponse{ID: req.ID, OK: false, Error: "不支持的操作"}
	}
}

func (s *Server) handleSavedQueries(req *wsRequest) wsResponse {
	switch req.Action {
	case "saved_query_list":
		var p struct {
			Engine string `json:"engine"`
		}
		_ = json.Unmarshal(req.Payload, &p)
		if p.Engine == "" {
			p.Engine = req.Engine
		}
		list, err := app.ListSavedQueries(p.Engine)
		if err != nil {
			return wsResponse{ID: req.ID, OK: false, Error: err.Error()}
		}
		return wsResponse{ID: req.ID, OK: true, Data: map[string]any{"queries": list}}
	case "saved_query_create":
		var p struct {
			Engine string `json:"engine"`
			Name   string `json:"name"`
			SQL    string `json:"sql"`
		}
		if err := json.Unmarshal(req.Payload, &p); err != nil {
			return wsResponse{ID: req.ID, OK: false, Error: "请求参数格式不对"}
		}
		if p.Engine == "" {
			p.Engine = req.Engine
		}
		q, err := app.CreateSavedQuery(p.Engine, p.Name, p.SQL)
		if err != nil {
			return wsResponse{ID: req.ID, OK: false, Error: err.Error()}
		}
		return wsResponse{ID: req.ID, OK: true, Data: q}
	case "saved_query_update":
		var p struct {
			ID     int64  `json:"id"`
			Engine string `json:"engine"`
			Name   string `json:"name"`
			SQL    string `json:"sql"`
		}
		if err := json.Unmarshal(req.Payload, &p); err != nil {
			return wsResponse{ID: req.ID, OK: false, Error: "请求参数格式不对"}
		}
		if p.Engine == "" {
			p.Engine = req.Engine
		}
		if p.Engine == app.LuaEngineKey && s.luaMgr != nil {
			// 确定版本只能在任务停止后修改，并与 Start / ApplyDraft 串行化
			unlock := s.luaMgr.LockTaskOp(p.ID)
			defer unlock()
			if err := s.luaMgr.EnsureConfirmedEditable(p.ID); err != nil {
				return wsResponse{ID: req.ID, OK: false, Error: err.Error()}
			}
		}
		q, err := app.UpdateSavedQuery(p.ID, p.Engine, p.Name, p.SQL)
		if err != nil {
			return wsResponse{ID: req.ID, OK: false, Error: err.Error()}
		}
		return wsResponse{ID: req.ID, OK: true, Data: q}
	case "saved_query_delete":
		var p struct {
			ID     int64  `json:"id"`
			Engine string `json:"engine"`
		}
		if err := json.Unmarshal(req.Payload, &p); err != nil {
			return wsResponse{ID: req.ID, OK: false, Error: "请求参数格式不对"}
		}
		if p.Engine == "" {
			p.Engine = req.Engine
		}
		if p.Engine == app.LuaEngineKey && s.luaMgr != nil {
			if err := s.luaMgr.DeleteTask(p.ID); err != nil {
				return wsResponse{ID: req.ID, OK: false, Error: err.Error()}
			}
		}
		if err := app.DeleteSavedQuery(p.ID, p.Engine); err != nil {
			return wsResponse{ID: req.ID, OK: false, Error: err.Error()}
		}
		return wsResponse{ID: req.ID, OK: true, Data: map[string]any{"ok": true}}
	default:
		return wsResponse{ID: req.ID, OK: false, Error: "不支持的操作"}
	}
}

func (s *Server) handleEngine(ctx context.Context, req *wsRequest) wsResponse {
	switch req.Action {
	case "list_engines":
		return wsResponse{ID: req.ID, OK: true, Data: s.reg.List()}
	case "health":
		eng, ok := s.reg.Get(req.Engine)
		if !ok {
			return wsResponse{ID: req.ID, OK: false, Error: "找不到对应的引擎"}
		}
		if err := eng.Health(ctx); err != nil {
			app.Logger.Warn("engine health check failed",
				zap.String("engine", req.Engine),
				zap.String("type", eng.Type()),
				zap.Error(err),
			)
			return wsResponse{ID: req.ID, OK: false, Error: err.Error()}
		}
		return wsResponse{ID: req.ID, OK: true, Data: map[string]any{"status": "ok"}}
	case "browse":
		eng, ok := s.reg.Get(req.Engine)
		if !ok {
			return wsResponse{ID: req.ID, OK: false, Error: "找不到对应的引擎"}
		}
		var path engine.BrowsePath
		if len(req.Path) > 0 {
			_ = json.Unmarshal(req.Path, &path)
		}
		res, err := eng.Browse(ctx, path)
		if err != nil {
			return wsResponse{ID: req.ID, OK: false, Error: err.Error()}
		}
		return wsResponse{ID: req.ID, OK: true, Data: res}
	case "query":
		eng, ok := s.reg.Get(req.Engine)
		if !ok {
			return wsResponse{ID: req.ID, OK: false, Error: "找不到对应的引擎"}
		}
		var q engine.QueryRequest
		if err := json.Unmarshal(req.Payload, &q); err != nil {
			return wsResponse{ID: req.ID, OK: false, Error: "请求参数格式不对"}
		}
		res, err := eng.Query(ctx, q)
		if err != nil {
			return wsResponse{ID: req.ID, OK: false, Error: err.Error()}
		}
		return wsResponse{ID: req.ID, OK: true, Data: res}
	case "mutate":
		eng, ok := s.reg.Get(req.Engine)
		if !ok {
			return wsResponse{ID: req.ID, OK: false, Error: "找不到对应的引擎"}
		}
		var m engine.MutateRequest
		if err := json.Unmarshal(req.Payload, &m); err != nil {
			return wsResponse{ID: req.ID, OK: false, Error: "请求参数格式不对"}
		}
		res, err := eng.Mutate(ctx, m)
		if err != nil {
			return wsResponse{ID: req.ID, OK: false, Error: err.Error()}
		}
		return wsResponse{ID: req.ID, OK: true, Data: res}
	case "sql_batch":
		eng, ok := s.reg.Get(req.Engine)
		if !ok {
			return wsResponse{ID: req.ID, OK: false, Error: "找不到对应的引擎"}
		}
		runner, ok := eng.(engine.SQLBatchRunner)
		if !ok {
			return wsResponse{ID: req.ID, OK: false, Error: "该引擎不支持同连接批量 SQL"}
		}
		var b engine.SQLBatchRequest
		if err := json.Unmarshal(req.Payload, &b); err != nil {
			return wsResponse{ID: req.ID, OK: false, Error: "请求参数格式不对"}
		}
		res, err := runner.ExecSQLBatch(ctx, b)
		if err != nil {
			return wsResponse{ID: req.ID, OK: false, Error: err.Error()}
		}
		return wsResponse{ID: req.ID, OK: true, Data: res}
	default:
		return wsResponse{ID: req.ID, OK: false, Error: fmt.Sprintf("不支持的操作：%s", req.Action)}
	}
}

func (s *Server) handleLuaTask(clientID uint64, req *wsRequest) wsResponse {
	if s.luaMgr == nil {
		return wsResponse{ID: req.ID, OK: false, Error: "lua 任务管理器未初始化"}
	}
	switch req.Action {
	case "lua_task_list":
		queries, err := app.ListSavedQueries(app.LuaEngineKey)
		if err != nil {
			return wsResponse{ID: req.ID, OK: false, Error: err.Error()}
		}
		ids := make([]int64, len(queries))
		for i, q := range queries {
			ids[i] = q.ID
		}
		summaries := s.luaMgr.ListSummaries(ids)
		type item struct {
			app.SavedQuery
			Task LuaTaskSummary `json:"task"`
		}
		out := make([]item, len(queries))
		for i, q := range queries {
			out[i] = item{SavedQuery: q, Task: summaries[q.ID]}
		}
		return wsResponse{ID: req.ID, OK: true, Data: map[string]any{
			"scripts":          out,
			"max_print_lines":  MaxLuaPrintLines,
			"stop_timeout_sec": int(s.luaMgr.stopTimeout.Seconds()),
		}}

	case "lua_task_start":
		var p struct {
			QueryID int64 `json:"query_id"`
		}
		if err := json.Unmarshal(req.Payload, &p); err != nil || p.QueryID <= 0 {
			return wsResponse{ID: req.ID, OK: false, Error: "缺少脚本 ID"}
		}
		if err := s.luaMgr.Start(p.QueryID); err != nil {
			return wsResponse{ID: req.ID, OK: false, Error: err.Error()}
		}
		return wsResponse{ID: req.ID, OK: true, Data: map[string]any{"ok": true}}

	case "lua_task_stop":
		var p struct {
			QueryID int64 `json:"query_id"`
		}
		if err := json.Unmarshal(req.Payload, &p); err != nil || p.QueryID <= 0 {
			return wsResponse{ID: req.ID, OK: false, Error: "缺少脚本 ID"}
		}
		if err := s.luaMgr.Stop(p.QueryID); err != nil {
			return wsResponse{ID: req.ID, OK: false, Error: err.Error()}
		}
		return wsResponse{ID: req.ID, OK: true, Data: map[string]any{"ok": true}}

	case "lua_task_subscribe":
		var p struct {
			QueryID int64  `json:"query_id"`
			Channel string `json:"channel"`
		}
		if err := json.Unmarshal(req.Payload, &p); err != nil || p.QueryID <= 0 {
			return wsResponse{ID: req.ID, OK: false, Error: "请求参数格式不对"}
		}
		data, err := s.luaMgr.Subscribe(clientID, p.QueryID, p.Channel)
		if err != nil {
			return wsResponse{ID: req.ID, OK: false, Error: err.Error()}
		}
		return wsResponse{ID: req.ID, OK: true, Data: data}

	case "lua_task_unsubscribe":
		var p struct {
			QueryID int64  `json:"query_id"`
			Channel string `json:"channel"`
		}
		if err := json.Unmarshal(req.Payload, &p); err != nil || p.QueryID <= 0 {
			return wsResponse{ID: req.ID, OK: false, Error: "请求参数格式不对"}
		}
		s.luaMgr.Unsubscribe(clientID, p.QueryID, p.Channel)
		return wsResponse{ID: req.ID, OK: true, Data: map[string]any{"ok": true}}

	case "lua_task_clear_print":
		var p struct {
			QueryID int64 `json:"query_id"`
		}
		if err := json.Unmarshal(req.Payload, &p); err != nil || p.QueryID <= 0 {
			return wsResponse{ID: req.ID, OK: false, Error: "缺少脚本 ID"}
		}
		if err := s.luaMgr.ClearPrint(p.QueryID); err != nil {
			return wsResponse{ID: req.ID, OK: false, Error: err.Error()}
		}
		return wsResponse{ID: req.ID, OK: true, Data: map[string]any{"ok": true}}

	case "lua_task_clear_report":
		var p struct {
			QueryID int64 `json:"query_id"`
		}
		if err := json.Unmarshal(req.Payload, &p); err != nil || p.QueryID <= 0 {
			return wsResponse{ID: req.ID, OK: false, Error: "缺少脚本 ID"}
		}
		if err := s.luaMgr.ClearReport(p.QueryID); err != nil {
			return wsResponse{ID: req.ID, OK: false, Error: err.Error()}
		}
		return wsResponse{ID: req.ID, OK: true, Data: map[string]any{"ok": true}}

	default:
		return wsResponse{ID: req.ID, OK: false, Error: "不支持的操作"}
	}
}

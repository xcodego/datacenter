package server

import (
	"context"
	"encoding/json"

	"datacenter/app"
	"datacenter/task"
)

func (s *Server) handleTask(ctx context.Context, req *wsRequest, sess *app.Session) wsResponse {
	switch req.Action {
	case "task_list":
		items, err := task.List(ctx)
		if err != nil {
			return wsResponse{ID: req.ID, OK: false, Error: err.Error()}
		}
		return wsResponse{ID: req.ID, OK: true, Data: map[string]any{"items": items}}

	case "task_detail":
		var p struct {
			Name string `json:"name"`
		}
		if err := json.Unmarshal(req.Payload, &p); err != nil || p.Name == "" {
			return wsResponse{ID: req.ID, OK: false, Error: "请提供任务名称"}
		}
		item, err := task.Get(ctx, p.Name)
		if err != nil {
			return wsResponse{ID: req.ID, OK: false, Error: err.Error()}
		}
		return wsResponse{ID: req.ID, OK: true, Data: item}

	case "task_create":
		if sess.Role != app.RoleAdmin {
			return wsResponse{ID: req.ID, OK: false, Error: "需要管理员权限"}
		}
		var p task.CreateRequest
		if err := json.Unmarshal(req.Payload, &p); err != nil {
			return wsResponse{ID: req.ID, OK: false, Error: "请求参数格式不对"}
		}
		if err := task.Create(ctx, p); err != nil {
			return wsResponse{ID: req.ID, OK: false, Error: err.Error()}
		}
		return wsResponse{ID: req.ID, OK: true, Data: map[string]any{"ok": true}}

	case "task_update_rate_limit":
		if sess.Role != app.RoleAdmin {
			return wsResponse{ID: req.ID, OK: false, Error: "需要管理员权限"}
		}
		var p struct {
			Name      string `json:"name"`
			RateLimit int64  `json:"rate_limit"`
		}
		if err := json.Unmarshal(req.Payload, &p); err != nil || p.Name == "" {
			return wsResponse{ID: req.ID, OK: false, Error: "请提供任务名称和限速值"}
		}
		if err := task.UpdateRateLimit(ctx, p.Name, p.RateLimit); err != nil {
			return wsResponse{ID: req.ID, OK: false, Error: err.Error()}
		}
		return wsResponse{ID: req.ID, OK: true, Data: map[string]any{"ok": true}}

	case "task_pause", "task_resume", "task_drop":
		if sess.Role != app.RoleAdmin {
			return wsResponse{ID: req.ID, OK: false, Error: "需要管理员权限"}
		}
		var p struct {
			Name string `json:"name"`
		}
		if err := json.Unmarshal(req.Payload, &p); err != nil || p.Name == "" {
			return wsResponse{ID: req.ID, OK: false, Error: "请提供任务名称"}
		}
		var err error
		switch req.Action {
		case "task_pause":
			err = task.Pause(ctx, p.Name)
		case "task_resume":
			err = task.Resume(ctx, p.Name)
		case "task_drop":
			err = task.Drop(ctx, p.Name)
		}
		if err != nil {
			return wsResponse{ID: req.ID, OK: false, Error: err.Error()}
		}
		return wsResponse{ID: req.ID, OK: true, Data: map[string]any{"ok": true}}

	default:
		return wsResponse{ID: req.ID, OK: false, Error: "不支持的操作"}
	}
}

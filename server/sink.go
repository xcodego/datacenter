package server

import (
	"context"
	"encoding/json"

	"datacenter/app"
	"datacenter/sink"
)

func (s *Server) handleSink(ctx context.Context, req *wsRequest, sess *app.Session) wsResponse {
	switch req.Action {
	case "sink_list":
		items, err := sink.List(ctx)
		if err != nil {
			return wsResponse{ID: req.ID, OK: false, Error: err.Error()}
		}
		return wsResponse{ID: req.ID, OK: true, Data: map[string]any{"items": items}}

	case "sink_create":
		if sess.Role != app.RoleAdmin {
			return wsResponse{ID: req.ID, OK: false, Error: "admin required"}
		}
		var p sink.CreateRequest
		if err := json.Unmarshal(req.Payload, &p); err != nil {
			return wsResponse{ID: req.ID, OK: false, Error: "invalid payload"}
		}
		if err := sink.Create(ctx, p); err != nil {
			return wsResponse{ID: req.ID, OK: false, Error: err.Error()}
		}
		return wsResponse{ID: req.ID, OK: true, Data: map[string]any{"ok": true}}

	case "sink_add_downstream":
		if sess.Role != app.RoleAdmin {
			return wsResponse{ID: req.ID, OK: false, Error: "admin required"}
		}
		var p sink.AddDownstreamRequest
		if err := json.Unmarshal(req.Payload, &p); err != nil {
			return wsResponse{ID: req.ID, OK: false, Error: "invalid payload"}
		}
		if err := sink.AddDownstream(ctx, p); err != nil {
			return wsResponse{ID: req.ID, OK: false, Error: err.Error()}
		}
		return wsResponse{ID: req.ID, OK: true, Data: map[string]any{"ok": true}}

	case "sink_drop_downstream":
		if sess.Role != app.RoleAdmin {
			return wsResponse{ID: req.ID, OK: false, Error: "admin required"}
		}
		var p sink.DropDownstreamRequest
		if err := json.Unmarshal(req.Payload, &p); err != nil {
			return wsResponse{ID: req.ID, OK: false, Error: "invalid payload"}
		}
		if err := sink.DropDownstream(ctx, p); err != nil {
			return wsResponse{ID: req.ID, OK: false, Error: err.Error()}
		}
		return wsResponse{ID: req.ID, OK: true, Data: map[string]any{"ok": true}}

	case "sink_pause_downstream", "sink_resume_downstream":
		if sess.Role != app.RoleAdmin {
			return wsResponse{ID: req.ID, OK: false, Error: "admin required"}
		}
		var p sink.DownstreamNameRequest
		if err := json.Unmarshal(req.Payload, &p); err != nil {
			return wsResponse{ID: req.ID, OK: false, Error: "invalid payload"}
		}
		var err error
		switch req.Action {
		case "sink_pause_downstream":
			err = sink.PauseDownstream(ctx, p)
		case "sink_resume_downstream":
			err = sink.ResumeDownstream(ctx, p)
		}
		if err != nil {
			return wsResponse{ID: req.ID, OK: false, Error: err.Error()}
		}
		return wsResponse{ID: req.ID, OK: true, Data: map[string]any{"ok": true}}

	case "sink_update_sql":
		if sess.Role != app.RoleAdmin {
			return wsResponse{ID: req.ID, OK: false, Error: "admin required"}
		}
		var p sink.UpdateSQLRequest
		if err := json.Unmarshal(req.Payload, &p); err != nil {
			return wsResponse{ID: req.ID, OK: false, Error: "invalid payload"}
		}
		if err := sink.UpdateSQL(ctx, p); err != nil {
			return wsResponse{ID: req.ID, OK: false, Error: err.Error()}
		}
		return wsResponse{ID: req.ID, OK: true, Data: map[string]any{"ok": true}}

	case "sink_pause", "sink_resume", "sink_drop":
		if sess.Role != app.RoleAdmin {
			return wsResponse{ID: req.ID, OK: false, Error: "admin required"}
		}
		var p struct {
			Name        string `json:"name"`
			Scope       string `json:"scope"`
			DeleteGroup *bool  `json:"delete_group"`
		}
		if err := json.Unmarshal(req.Payload, &p); err != nil || p.Name == "" {
			return wsResponse{ID: req.ID, OK: false, Error: "name required"}
		}
		var err error
		switch req.Action {
		case "sink_pause":
			err = sink.Pause(ctx, p.Name, p.Scope)
		case "sink_resume":
			err = sink.Resume(ctx, p.Name, p.Scope)
		case "sink_drop":
			deleteGroup := true
			if p.DeleteGroup != nil {
				deleteGroup = *p.DeleteGroup
			}
			err = sink.Drop(ctx, p.Name, deleteGroup)
		}
		if err != nil {
			return wsResponse{ID: req.ID, OK: false, Error: err.Error()}
		}
		return wsResponse{ID: req.ID, OK: true, Data: map[string]any{"ok": true}}

	case "sink_export":
		bundle, err := sink.Export(ctx)
		if err != nil {
			return wsResponse{ID: req.ID, OK: false, Error: err.Error()}
		}
		return wsResponse{ID: req.ID, OK: true, Data: bundle}

	case "sink_import":
		if sess.Role != app.RoleAdmin {
			return wsResponse{ID: req.ID, OK: false, Error: "admin required"}
		}
		var p struct {
			sink.ExportBundle
			Overwrite bool `json:"overwrite"`
		}
		if err := json.Unmarshal(req.Payload, &p); err != nil {
			return wsResponse{ID: req.ID, OK: false, Error: "invalid payload"}
		}
		results, err := sink.Import(ctx, p.ExportBundle, p.Overwrite)
		if err != nil {
			return wsResponse{ID: req.ID, OK: false, Error: err.Error()}
		}
		okN, skipN, failN := 0, 0, 0
		for _, r := range results {
			if r.OK && r.Skipped {
				skipN++
			} else if r.OK {
				okN++
			} else {
				failN++
			}
		}
		return wsResponse{ID: req.ID, OK: true, Data: map[string]any{
			"results": results,
			"created": okN,
			"skipped": skipN,
			"failed":  failN,
		}}

	default:
		return wsResponse{ID: req.ID, OK: false, Error: "unknown action"}
	}
}

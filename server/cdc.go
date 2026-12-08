package server

import (
	"context"
	"encoding/json"

	"datacenter/app"
	"datacenter/cdc"
)

func (s *Server) handleCDC(ctx context.Context, req *wsRequest, sess *app.Session) wsResponse {
	switch req.Action {
	case "cdc_list":
		items, err := cdc.List(ctx)
		if err != nil {
			return wsResponse{ID: req.ID, OK: false, Error: err.Error()}
		}
		return wsResponse{ID: req.ID, OK: true, Data: map[string]any{"items": items}}

	case "cdc_create_mysql":
		if sess.Role != app.RoleAdmin {
			return wsResponse{ID: req.ID, OK: false, Error: "admin required"}
		}
		var p cdc.CreateMySQLRequest
		if err := json.Unmarshal(req.Payload, &p); err != nil {
			return wsResponse{ID: req.ID, OK: false, Error: "invalid payload"}
		}
		if err := cdc.CreateMySQL(ctx, p); err != nil {
			return wsResponse{ID: req.ID, OK: false, Error: err.Error()}
		}
		return wsResponse{ID: req.ID, OK: true, Data: map[string]any{"ok": true}}

	case "cdc_create_tidb":
		if sess.Role != app.RoleAdmin {
			return wsResponse{ID: req.ID, OK: false, Error: "admin required"}
		}
		var p cdc.CreateTiDBRequest
		if err := json.Unmarshal(req.Payload, &p); err != nil {
			return wsResponse{ID: req.ID, OK: false, Error: "invalid payload"}
		}
		if err := cdc.CreateTiDB(ctx, p); err != nil {
			return wsResponse{ID: req.ID, OK: false, Error: err.Error()}
		}
		return wsResponse{ID: req.ID, OK: true, Data: map[string]any{"ok": true}}

	case "cdc_pause", "cdc_resume", "cdc_drop":
		if sess.Role != app.RoleAdmin {
			return wsResponse{ID: req.ID, OK: false, Error: "admin required"}
		}
		var p struct {
			Name        string `json:"name"`
			DeleteGroup *bool  `json:"delete_group"`
		}
		if err := json.Unmarshal(req.Payload, &p); err != nil || p.Name == "" {
			return wsResponse{ID: req.ID, OK: false, Error: "name required"}
		}
		var err error
		switch req.Action {
		case "cdc_pause":
			err = cdc.Pause(ctx, p.Name)
		case "cdc_resume":
			err = cdc.Resume(ctx, p.Name)
		case "cdc_drop":
			deleteGroup := true
			if p.DeleteGroup != nil {
				deleteGroup = *p.DeleteGroup
			}
			err = cdc.Drop(ctx, p.Name, deleteGroup)
		}
		if err != nil {
			return wsResponse{ID: req.ID, OK: false, Error: err.Error()}
		}
		return wsResponse{ID: req.ID, OK: true, Data: map[string]any{"ok": true}}

	case "cdc_export":
		bundle, err := cdc.Export(ctx)
		if err != nil {
			return wsResponse{ID: req.ID, OK: false, Error: err.Error()}
		}
		return wsResponse{ID: req.ID, OK: true, Data: bundle}

	case "cdc_import":
		if sess.Role != app.RoleAdmin {
			return wsResponse{ID: req.ID, OK: false, Error: "admin required"}
		}
		var p struct {
			cdc.ExportBundle
			Overwrite bool `json:"overwrite"`
		}
		if err := json.Unmarshal(req.Payload, &p); err != nil {
			return wsResponse{ID: req.ID, OK: false, Error: "invalid payload"}
		}
		results, err := cdc.Import(ctx, p.ExportBundle, p.Overwrite)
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

package app

import (
	"database/sql"
	"fmt"
	"time"
)

const LuaEngineKey = "__lua__"

// LuaTaskState persists runtime metadata, draft code and latest report for a Lua script.
type LuaTaskState struct {
	QueryID        int64
	DraftCode      sql.NullString
	DesiredRunning bool
	Status         string
	LastError      string
	HasReport      bool
	ReportJSON     sql.NullString
	StartedAt      string
	UpdatedAt      string
}

// InitLuaTaskTables creates the persistence tables for long-running Lua tasks.
func InitLuaTaskTables() error {
	if Meta == nil {
		return nil
	}
	_, err := Meta.Exec(`
CREATE TABLE IF NOT EXISTS lua_task_state (
  query_id INTEGER PRIMARY KEY,
  draft_code TEXT,
  desired_running INTEGER NOT NULL DEFAULT 0,
  status TEXT NOT NULL DEFAULT 'stopped',
  last_error TEXT NOT NULL DEFAULT '',
  has_report INTEGER NOT NULL DEFAULT 0,
  report_json TEXT,
  started_at TEXT NOT NULL DEFAULT '',
  updated_at TEXT NOT NULL DEFAULT ''
);
CREATE TABLE IF NOT EXISTS lua_task_prints (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  query_id INTEGER NOT NULL,
  line TEXT NOT NULL,
  created_at TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_lua_task_prints_qid_id ON lua_task_prints(query_id, id);
`)
	return err
}

func GetSavedQueryByID(id int64, engine string) (*SavedQuery, error) {
	if Meta == nil {
		return nil, fmt.Errorf("meta db not initialized")
	}
	var q SavedQuery
	err := Meta.QueryRow(`
SELECT id, engine, name, sql_text, updated_at
FROM saved_queries
WHERE id = ? AND engine = ?`, id, engine).Scan(&q.ID, &q.Engine, &q.Name, &q.SQL, &q.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &q, nil
}

func ListLuaTaskStates() (map[int64]*LuaTaskState, error) {
	out := map[int64]*LuaTaskState{}
	if Meta == nil {
		return out, nil
	}
	rows, err := Meta.Query(`
SELECT query_id, draft_code, desired_running, status, last_error, has_report, report_json, started_at, updated_at
FROM lua_task_state`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var st LuaTaskState
		var desired, hasRep int
		if err := rows.Scan(
			&st.QueryID,
			&st.DraftCode,
			&desired,
			&st.Status,
			&st.LastError,
			&hasRep,
			&st.ReportJSON,
			&st.StartedAt,
			&st.UpdatedAt,
		); err != nil {
			return nil, err
		}
		st.DesiredRunning = desired != 0
		st.HasReport = hasRep != 0
		out[st.QueryID] = &st
	}
	return out, rows.Err()
}

func UpsertLuaTaskStatus(queryID int64, status, lastError, startedAt string) error {
	if Meta == nil {
		return nil
	}
	now := time.Now().UTC().Format(time.RFC3339)
	_, err := Meta.Exec(`
INSERT INTO lua_task_state (query_id, status, last_error, started_at, updated_at)
VALUES (?, ?, ?, ?, ?)
ON CONFLICT(query_id) DO UPDATE SET
  status = excluded.status,
  last_error = excluded.last_error,
  started_at = excluded.started_at,
  updated_at = excluded.updated_at`,
		queryID, status, lastError, startedAt, now)
	return err
}

func SetLuaTaskDesiredRunning(queryID int64, desired bool) error {
	if Meta == nil {
		return nil
	}
	now := time.Now().UTC().Format(time.RFC3339)
	v := 0
	if desired {
		v = 1
	}
	_, err := Meta.Exec(`
INSERT INTO lua_task_state (query_id, desired_running, updated_at)
VALUES (?, ?, ?)
ON CONFLICT(query_id) DO UPDATE SET
  desired_running = excluded.desired_running,
  updated_at = excluded.updated_at`,
		queryID, v, now)
	return err
}

func SaveLuaTaskDraft(queryID int64, draft string) error {
	if Meta == nil {
		return nil
	}
	now := time.Now().UTC().Format(time.RFC3339)
	_, err := Meta.Exec(`
INSERT INTO lua_task_state (query_id, draft_code, updated_at)
VALUES (?, ?, ?)
ON CONFLICT(query_id) DO UPDATE SET
  draft_code = excluded.draft_code,
  updated_at = excluded.updated_at`,
		queryID, draft, now)
	return err
}

func ClearLuaTaskDraft(queryID int64) error {
	if Meta == nil {
		return nil
	}
	now := time.Now().UTC().Format(time.RFC3339)
	_, err := Meta.Exec(`
INSERT INTO lua_task_state (query_id, draft_code, updated_at)
VALUES (?, NULL, ?)
ON CONFLICT(query_id) DO UPDATE SET
  draft_code = NULL,
  updated_at = excluded.updated_at`,
		queryID, now)
	return err
}

func SaveLuaTaskReport(queryID int64, hasReport bool, reportJSON string) error {
	if Meta == nil {
		return nil
	}
	now := time.Now().UTC().Format(time.RFC3339)
	v := 0
	var val any
	if hasReport {
		v = 1
		val = reportJSON
	}
	_, err := Meta.Exec(`
INSERT INTO lua_task_state (query_id, has_report, report_json, updated_at)
VALUES (?, ?, ?, ?)
ON CONFLICT(query_id) DO UPDATE SET
  has_report = excluded.has_report,
  report_json = excluded.report_json,
  updated_at = excluded.updated_at`,
		queryID, v, val, now)
	return err
}

func AppendLuaTaskPrints(queryID int64, lines []string, maxLines int) error {
	if Meta == nil || len(lines) == 0 {
		return nil
	}
	tx, err := Meta.Begin()
	if err != nil {
		return err
	}
	stmt, err := tx.Prepare(`INSERT INTO lua_task_prints (query_id, line, created_at) VALUES (?, ?, ?)`)
	if err != nil {
		_ = tx.Rollback()
		return err
	}
	now := time.Now().UTC().Format(time.RFC3339)
	for _, line := range lines {
		if _, err := stmt.Exec(queryID, line, now); err != nil {
			_ = stmt.Close()
			_ = tx.Rollback()
			return err
		}
	}
	_ = stmt.Close()
	if maxLines > 0 {
		// 仅保留最新 maxLines 行
		_, err = tx.Exec(`
DELETE FROM lua_task_prints
WHERE query_id = ?
  AND id NOT IN (
    SELECT id FROM lua_task_prints
    WHERE query_id = ?
    ORDER BY id DESC
    LIMIT ?
  )`, queryID, queryID, maxLines)
		if err != nil {
			_ = tx.Rollback()
			return err
		}
	}
	return tx.Commit()
}

func LoadLuaTaskPrints(queryID int64, limit int) ([]string, error) {
	if Meta == nil {
		return nil, nil
	}
	if limit <= 0 {
		limit = 10000
	}
	rows, err := Meta.Query(`
SELECT line FROM (
  SELECT id, line FROM lua_task_prints
  WHERE query_id = ?
  ORDER BY id DESC
  LIMIT ?
) sub ORDER BY id ASC`, queryID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var line string
		if err := rows.Scan(&line); err != nil {
			return nil, err
		}
		out = append(out, line)
	}
	return out, rows.Err()
}

func ClearLuaTaskPrints(queryID int64) error {
	if Meta == nil {
		return nil
	}
	_, err := Meta.Exec(`DELETE FROM lua_task_prints WHERE query_id = ?`, queryID)
	return err
}

func DeleteLuaTaskData(queryID int64) error {
	if Meta == nil {
		return nil
	}
	_, _ = Meta.Exec(`DELETE FROM lua_task_prints WHERE query_id = ?`, queryID)
	_, err := Meta.Exec(`DELETE FROM lua_task_state WHERE query_id = ?`, queryID)
	return err
}

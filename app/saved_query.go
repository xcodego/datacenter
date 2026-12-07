package app

import (
	"fmt"
	"strings"
	"time"
)

// SavedQuery is a named SQL snippet for an engine.
type SavedQuery struct {
	ID        int64  `json:"id"`
	Engine    string `json:"engine"`
	Name      string `json:"name"`
	SQL       string `json:"sql"`
	UpdatedAt string `json:"updated_at"`
}

func ListSavedQueries(engine string) ([]SavedQuery, error) {
	rows, err := Meta.Query(`
SELECT id, engine, name, sql_text, updated_at
FROM saved_queries
WHERE engine = ?
ORDER BY name COLLATE NOCASE`, engine)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []SavedQuery
	for rows.Next() {
		var q SavedQuery
		if err := rows.Scan(&q.ID, &q.Engine, &q.Name, &q.SQL, &q.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, q)
	}
	if out == nil {
		out = []SavedQuery{}
	}
	return out, rows.Err()
}

func CreateSavedQuery(engine, name, sqlText string) (*SavedQuery, error) {
	name = strings.TrimSpace(name)
	if engine == "" {
		return nil, fmt.Errorf("engine required")
	}
	if !validQueryName(name) {
		return nil, fmt.Errorf("query name required")
	}
	now := time.Now().UTC().Format(time.RFC3339)
	res, err := Meta.Exec(`
INSERT INTO saved_queries (engine, name, sql_text, updated_at)
VALUES (?, ?, ?, ?)`, engine, name, sqlText, now)
	if err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "unique") {
			return nil, fmt.Errorf("query name already exists")
		}
		return nil, err
	}
	id, _ := res.LastInsertId()
	return &SavedQuery{ID: id, Engine: engine, Name: name, SQL: sqlText, UpdatedAt: now}, nil
}

func UpdateSavedQuery(id int64, engine, name, sqlText string) (*SavedQuery, error) {
	name = strings.TrimSpace(name)
	if id <= 0 {
		return nil, fmt.Errorf("id required")
	}
	if engine == "" {
		return nil, fmt.Errorf("engine required")
	}
	if !validQueryName(name) {
		return nil, fmt.Errorf("query name required")
	}
	now := time.Now().UTC().Format(time.RFC3339)
	res, err := Meta.Exec(`
UPDATE saved_queries
SET name = ?, sql_text = ?, updated_at = ?
WHERE id = ? AND engine = ?`, name, sqlText, now, id, engine)
	if err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "unique") {
			return nil, fmt.Errorf("query name already exists")
		}
		return nil, err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return nil, fmt.Errorf("query not found")
	}
	return &SavedQuery{ID: id, Engine: engine, Name: name, SQL: sqlText, UpdatedAt: now}, nil
}

func DeleteSavedQuery(id int64, engine string) error {
	if id <= 0 {
		return fmt.Errorf("id required")
	}
	res, err := Meta.Exec(`DELETE FROM saved_queries WHERE id = ? AND engine = ?`, id, engine)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return fmt.Errorf("query not found")
	}
	return nil
}

func validQueryName(name string) bool {
	if strings.TrimSpace(name) == "" {
		return false
	}
	name = strings.TrimSpace(name)
	// 允许任意可读名称，仅限制长度；全空格不允许
	runes := []rune(name)
	return len(runes) > 0 && len(runes) <= 128
}

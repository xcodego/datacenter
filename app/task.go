package app

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"
)

// TASK 状态。
const (
	TaskStatusRunning   = "running"
	TaskStatusPaused    = "paused"
	TaskStatusCompleted = "completed"
	TaskStatusFailed    = "failed"
	taskDBTimeout       = 10 * time.Second
)

var (
	ErrTaskExists   = errors.New("任务名称已存在")
	ErrTaskNotFound = errors.New("任务不存在")
)

// TaskConfig 是一条一次性数据重放任务：MySQL/TiDB → CDC JSON (o='c') → Kafka。
type TaskConfig struct {
	Name             string `json:"name"`
	SrcDB            string `json:"src_db"`
	SrcTable         string `json:"src_table"`
	WhereClause      string `json:"where_clause"`
	CursorCols       string `json:"cursor_cols"` // 逗号分隔的有序游标列，如 "id" 或 "a,b"
	DstDB            string `json:"dst_db"`
	Topic            string `json:"topic"`
	KeyTemplate      string `json:"key_template"`
	BatchSize        int64  `json:"batch_size"`
	RateLimit        int64  `json:"rate_limit"` // 每秒最大写入条数，0 表示不限速
	TopicPartitions  int    `json:"topic_partitions"`
	TopicReplication int    `json:"topic_replication"`
	RetentionMS      string `json:"retention_ms"`
	RetentionBytes   string `json:"retention_bytes"`
	Status           string `json:"status"`
	TotalRows        int64  `json:"total_rows"`
	WrittenRows      int64  `json:"written_rows"`
	LastCursor       string `json:"last_cursor"` // JSON 数组，如 [123] 或 ["2026-12-01", 456]
	ErrorMsg         string `json:"error_msg"`
	StartedAt        string `json:"started_at"`
	FinishedAt       string `json:"finished_at"`
	CreateTime       string `json:"create_time"`
}

func initTaskTable() error {
	_, err := Meta.Exec(`CREATE TABLE IF NOT EXISTS tasks (
		name TEXT PRIMARY KEY,
		src_db TEXT NOT NULL,
		src_table TEXT NOT NULL,
		where_clause TEXT NOT NULL DEFAULT '',
		cursor_cols TEXT NOT NULL,
		dst_db TEXT NOT NULL,
		topic TEXT NOT NULL,
		key_template TEXT NOT NULL DEFAULT '',
		batch_size INTEGER NOT NULL DEFAULT 2000,
		rate_limit INTEGER NOT NULL DEFAULT 0,
		topic_partitions INTEGER NOT NULL DEFAULT 0,
		topic_replication INTEGER NOT NULL DEFAULT 0,
		retention_ms TEXT NOT NULL DEFAULT '',
		retention_bytes TEXT NOT NULL DEFAULT '',
		status TEXT NOT NULL,
		total_rows INTEGER NOT NULL DEFAULT 0,
		written_rows INTEGER NOT NULL DEFAULT 0,
		last_cursor TEXT NOT NULL DEFAULT '',
		error_msg TEXT NOT NULL DEFAULT '',
		started_at TEXT NOT NULL DEFAULT '',
		finished_at TEXT NOT NULL DEFAULT '',
		create_time DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
	)`)
	return err
}

func normalizeTaskDefaults(c *TaskConfig) {
	c.Name = strings.ToLower(strings.TrimSpace(c.Name))
	c.SrcDB = strings.ToLower(strings.TrimSpace(c.SrcDB))
	c.DstDB = strings.ToLower(strings.TrimSpace(c.DstDB))
	if c.Status == "" {
		c.Status = TaskStatusRunning
	}
	if c.BatchSize <= 0 {
		c.BatchSize = 2000
	}
	if c.RateLimit < 0 {
		c.RateLimit = 0
	}
}

const taskSelectCols = `name, src_db, src_table, where_clause, cursor_cols, dst_db, topic, key_template,
	batch_size, rate_limit, topic_partitions, topic_replication, retention_ms, retention_bytes,
	status, total_rows, written_rows, last_cursor, error_msg, started_at, finished_at, create_time`

func scanTask(row interface {
	Scan(dest ...any) error
}) (TaskConfig, error) {
	var c TaskConfig
	err := row.Scan(
		&c.Name, &c.SrcDB, &c.SrcTable, &c.WhereClause, &c.CursorCols, &c.DstDB, &c.Topic, &c.KeyTemplate,
		&c.BatchSize, &c.RateLimit, &c.TopicPartitions, &c.TopicReplication, &c.RetentionMS, &c.RetentionBytes,
		&c.Status, &c.TotalRows, &c.WrittenRows, &c.LastCursor, &c.ErrorMsg, &c.StartedAt, &c.FinishedAt, &c.CreateTime,
	)
	if err != nil {
		return TaskConfig{}, err
	}
	return c, nil
}

// AddTask 写入一条 TASK 定义；名称已存在返回 ErrTaskExists。
func AddTask(ctx context.Context, c TaskConfig) error {
	normalizeTaskDefaults(&c)
	ctx, cancel := context.WithTimeout(ctx, taskDBTimeout)
	defer cancel()
	res, err := Meta.ExecContext(ctx, `INSERT OR IGNORE INTO tasks (
		name, src_db, src_table, where_clause, cursor_cols, dst_db, topic, key_template,
		batch_size, rate_limit, topic_partitions, topic_replication, retention_ms, retention_bytes,
		status, total_rows, written_rows, last_cursor, error_msg, started_at, finished_at
	) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		c.Name, c.SrcDB, c.SrcTable, c.WhereClause, c.CursorCols, c.DstDB, c.Topic, c.KeyTemplate,
		c.BatchSize, c.RateLimit, c.TopicPartitions, c.TopicReplication, c.RetentionMS, c.RetentionBytes,
		c.Status, c.TotalRows, c.WrittenRows, c.LastCursor, c.ErrorMsg, c.StartedAt, c.FinishedAt,
	)
	if err != nil {
		return fmt.Errorf("save task %s: %w", c.Name, err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("save task %s: %w", c.Name, err)
	}
	if n == 0 {
		return ErrTaskExists
	}
	return nil
}

// GetTask 按名称读取；不存在返回 ErrTaskNotFound。
func GetTask(ctx context.Context, name string) (TaskConfig, error) {
	name = strings.ToLower(strings.TrimSpace(name))
	ctx, cancel := context.WithTimeout(ctx, taskDBTimeout)
	defer cancel()
	c, err := scanTask(Meta.QueryRowContext(ctx, `SELECT `+taskSelectCols+` FROM tasks WHERE name = ?`, name))
	if errors.Is(err, sql.ErrNoRows) {
		return TaskConfig{}, ErrTaskNotFound
	}
	if err != nil {
		return TaskConfig{}, fmt.Errorf("get task %s: %w", name, err)
	}
	return c, nil
}

// ListTasks 返回全部 TASK，按创建时间倒序。
func ListTasks(ctx context.Context) ([]TaskConfig, error) {
	ctx, cancel := context.WithTimeout(ctx, taskDBTimeout)
	defer cancel()
	rows, err := Meta.QueryContext(ctx, `SELECT `+taskSelectCols+` FROM tasks ORDER BY create_time DESC, name ASC`)
	if err != nil {
		return nil, fmt.Errorf("list tasks: %w", err)
	}
	defer rows.Close()
	var out []TaskConfig
	for rows.Next() {
		c, err := scanTask(rows)
		if err != nil {
			return nil, fmt.Errorf("list tasks: %w", err)
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// UpdateTaskTotalRows 更新任务总行数。
func UpdateTaskTotalRows(ctx context.Context, name string, totalRows int64) error {
	name = strings.ToLower(strings.TrimSpace(name))
	ctx, cancel := context.WithTimeout(ctx, taskDBTimeout)
	defer cancel()
	_, err := Meta.ExecContext(ctx, `UPDATE tasks SET total_rows = ? WHERE name = ?`, totalRows, name)
	return err
}

// UpdateTaskProgress 更新已写入行数与最后游标位置。
func UpdateTaskProgress(ctx context.Context, name string, writtenRows int64, lastCursor string) error {
	name = strings.ToLower(strings.TrimSpace(name))
	ctx, cancel := context.WithTimeout(ctx, taskDBTimeout)
	defer cancel()
	_, err := Meta.ExecContext(ctx, `UPDATE tasks SET written_rows = ?, last_cursor = ? WHERE name = ?`,
		writtenRows, lastCursor, name)
	return err
}

// UpdateTaskRateLimit 更新任务限速与批次大小。
func UpdateTaskRateLimit(ctx context.Context, name string, rateLimit, batchSize int64) error {
	name = strings.ToLower(strings.TrimSpace(name))
	ctx, cancel := context.WithTimeout(ctx, taskDBTimeout)
	defer cancel()
	res, err := Meta.ExecContext(ctx, `UPDATE tasks SET rate_limit = ?, batch_size = ? WHERE name = ?`,
		rateLimit, batchSize, name)
	if err != nil {
		return fmt.Errorf("update task rate_limit %s: %w", name, err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("update task rate_limit %s: %w", name, err)
	}
	if n == 0 {
		return ErrTaskNotFound
	}
	return nil
}

// UpdateTaskState 更新任务状态、错误信息与起止时间。
func UpdateTaskState(ctx context.Context, name, status, errMsg, startedAt, finishedAt string) error {
	name = strings.ToLower(strings.TrimSpace(name))
	ctx, cancel := context.WithTimeout(ctx, taskDBTimeout)
	defer cancel()
	res, err := Meta.ExecContext(ctx, `UPDATE tasks SET status = ?, error_msg = ?,
		started_at = CASE WHEN ? != '' THEN ? ELSE started_at END,
		finished_at = CASE WHEN ? != '' THEN ? ELSE finished_at END
		WHERE name = ?`,
		status, errMsg, startedAt, startedAt, finishedAt, finishedAt, name)
	if err != nil {
		return fmt.Errorf("update task state %s: %w", name, err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("update task state %s: %w", name, err)
	}
	if n == 0 {
		return ErrTaskNotFound
	}
	return nil
}

// DeleteTask 删除任务记录；不存在返回 ErrTaskNotFound。
func DeleteTask(ctx context.Context, name string) error {
	name = strings.ToLower(strings.TrimSpace(name))
	ctx, cancel := context.WithTimeout(ctx, taskDBTimeout)
	defer cancel()
	res, err := Meta.ExecContext(ctx, `DELETE FROM tasks WHERE name = ?`, name)
	if err != nil {
		return fmt.Errorf("delete task %s: %w", name, err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("delete task %s: %w", name, err)
	}
	if n == 0 {
		return ErrTaskNotFound
	}
	return nil
}

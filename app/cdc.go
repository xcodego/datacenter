package app

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"
)

const (
	CDCStatusRunning = "running"
	CDCStatusPaused  = "paused"
	cdcDBTimeout     = 10 * time.Second
)

var (
	ErrCDCExists   = errors.New("cdc already exists")
	ErrCDCNotFound = errors.New("cdc not found")
)

// CDCConfig 是一条 CDC 任务定义。
// MySQL CDC：SrcTopic / Offset 为空；TiDB CDC：SrcDB/DstDB 均为 kafka，SrcTopic 为源 Canal-JSON topic。
type CDCConfig struct {
	Name             string `json:"name"`
	SrcDB            string `json:"src_db"`
	SrcTopic         string `json:"src_topic"`
	DstDB            string `json:"dst_db"`
	Topic            string `json:"topic"`
	KeyTemplate      string `json:"key_template"`
	Offset           string `json:"offset"`
	TopicPartitions  int    `json:"topic_partitions"`
	TopicReplication int    `json:"topic_replication"`
	RetentionMS      string `json:"retention_ms"`
	RetentionBytes   string `json:"retention_bytes"`
	Status           string `json:"status"`
	Checkpoint       string `json:"checkpoint"`
}

// Kind 返回任务类型：tidb（Kafka Canal-JSON）或 mysql（binlog）。
func (c CDCConfig) Kind() string {
	if strings.TrimSpace(c.SrcTopic) != "" {
		return "tidb"
	}
	return "mysql"
}

// CDCConsumerGroup 由 CDC 名派生 Kafka consumer group（仅 TiDB CDC）：cdc.<name>。
func CDCConsumerGroup(name string) string {
	return "cdc." + strings.ToLower(name)
}

func initCDCTable() error {
	_, err := Meta.Exec(`CREATE TABLE IF NOT EXISTS cdcs (
		name TEXT PRIMARY KEY,
		src_db TEXT NOT NULL,
		src_topic TEXT NOT NULL DEFAULT '',
		dst_db TEXT NOT NULL,
		topic TEXT NOT NULL,
		key_template TEXT NOT NULL DEFAULT '',
		offset_spec TEXT NOT NULL DEFAULT '',
		topic_partitions INTEGER NOT NULL DEFAULT 0,
		topic_replication INTEGER NOT NULL DEFAULT 0,
		retention_ms TEXT NOT NULL DEFAULT '',
		retention_bytes TEXT NOT NULL DEFAULT '',
		status TEXT NOT NULL,
		checkpoint TEXT NOT NULL DEFAULT '',
		create_time DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
	)`)
	if err != nil {
		return err
	}
	// 兼容旧库：补齐下游 topic 创建参数列。
	_, _ = Meta.Exec(`ALTER TABLE cdcs ADD COLUMN topic_partitions INTEGER NOT NULL DEFAULT 0`)
	_, _ = Meta.Exec(`ALTER TABLE cdcs ADD COLUMN topic_replication INTEGER NOT NULL DEFAULT 0`)
	_, _ = Meta.Exec(`ALTER TABLE cdcs ADD COLUMN retention_ms TEXT NOT NULL DEFAULT ''`)
	_, _ = Meta.Exec(`ALTER TABLE cdcs ADD COLUMN retention_bytes TEXT NOT NULL DEFAULT ''`)
	return nil
}

// AddCDC 写入一条 CDC；名称已存在返回 ErrCDCExists。
func AddCDC(ctx context.Context, c CDCConfig) error {
	c.Name = strings.ToLower(c.Name)
	c.SrcDB = strings.ToLower(c.SrcDB)
	c.DstDB = strings.ToLower(c.DstDB)
	if c.Status == "" {
		c.Status = CDCStatusRunning
	}
	ctx, cancel := context.WithTimeout(ctx, cdcDBTimeout)
	defer cancel()
	res, err := Meta.ExecContext(ctx,
		`INSERT OR IGNORE INTO cdcs (name, src_db, src_topic, dst_db, topic, key_template, offset_spec, topic_partitions, topic_replication, retention_ms, retention_bytes, status, checkpoint)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		c.Name, c.SrcDB, c.SrcTopic, c.DstDB, c.Topic, c.KeyTemplate, c.Offset, c.TopicPartitions, c.TopicReplication, c.RetentionMS, c.RetentionBytes, c.Status, c.Checkpoint)
	if err != nil {
		return fmt.Errorf("save cdc %s: %w", c.Name, err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("save cdc %s: %w", c.Name, err)
	}
	if n == 0 {
		return ErrCDCExists
	}
	return nil
}

// GetCDC 按名称读取；不存在返回 ErrCDCNotFound。
func GetCDC(ctx context.Context, name string) (CDCConfig, error) {
	name = strings.ToLower(name)
	ctx, cancel := context.WithTimeout(ctx, cdcDBTimeout)
	defer cancel()
	var c CDCConfig
	err := Meta.QueryRowContext(ctx,
		`SELECT name, src_db, src_topic, dst_db, topic, key_template, offset_spec, topic_partitions, topic_replication, retention_ms, retention_bytes, status, checkpoint
		 FROM cdcs WHERE name = ?`, name).
		Scan(&c.Name, &c.SrcDB, &c.SrcTopic, &c.DstDB, &c.Topic, &c.KeyTemplate, &c.Offset, &c.TopicPartitions, &c.TopicReplication, &c.RetentionMS, &c.RetentionBytes, &c.Status, &c.Checkpoint)
	if errors.Is(err, sql.ErrNoRows) {
		return CDCConfig{}, ErrCDCNotFound
	}
	if err != nil {
		return CDCConfig{}, fmt.Errorf("get cdc %s: %w", name, err)
	}
	return c, nil
}

// ListCDCs 返回全部 CDC 定义。
func ListCDCs(ctx context.Context) ([]CDCConfig, error) {
	ctx, cancel := context.WithTimeout(ctx, cdcDBTimeout)
	defer cancel()
	rows, err := Meta.QueryContext(ctx,
		`SELECT name, src_db, src_topic, dst_db, topic, key_template, offset_spec, topic_partitions, topic_replication, retention_ms, retention_bytes, status, checkpoint
		 FROM cdcs ORDER BY name`)
	if err != nil {
		return nil, fmt.Errorf("list cdcs: %w", err)
	}
	defer rows.Close()
	var out []CDCConfig
	for rows.Next() {
		var c CDCConfig
		if err := rows.Scan(&c.Name, &c.SrcDB, &c.SrcTopic, &c.DstDB, &c.Topic, &c.KeyTemplate, &c.Offset, &c.TopicPartitions, &c.TopicReplication, &c.RetentionMS, &c.RetentionBytes, &c.Status, &c.Checkpoint); err != nil {
			return nil, fmt.Errorf("list cdcs: %w", err)
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// UpdateCDCStatus 更新状态（running / paused）。
func UpdateCDCStatus(ctx context.Context, name, status string) error {
	name = strings.ToLower(name)
	ctx, cancel := context.WithTimeout(ctx, cdcDBTimeout)
	defer cancel()
	res, err := Meta.ExecContext(ctx, `UPDATE cdcs SET status = ? WHERE name = ?`, status, name)
	if err != nil {
		return fmt.Errorf("update cdc status %s: %w", name, err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("update cdc status %s: %w", name, err)
	}
	if n == 0 {
		return ErrCDCNotFound
	}
	return nil
}

// UpdateCDCCheckpoint 持久化位点。
func UpdateCDCCheckpoint(ctx context.Context, name, checkpoint string) error {
	name = strings.ToLower(name)
	ctx, cancel := context.WithTimeout(ctx, cdcDBTimeout)
	defer cancel()
	res, err := Meta.ExecContext(ctx, `UPDATE cdcs SET checkpoint = ? WHERE name = ?`, checkpoint, name)
	if err != nil {
		return fmt.Errorf("update cdc checkpoint %s: %w", name, err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("update cdc checkpoint %s: %w", name, err)
	}
	if n == 0 {
		return ErrCDCNotFound
	}
	return nil
}

// DeleteCDC 删除定义；不存在返回 ErrCDCNotFound。
func DeleteCDC(ctx context.Context, name string) error {
	name = strings.ToLower(name)
	ctx, cancel := context.WithTimeout(ctx, cdcDBTimeout)
	defer cancel()
	res, err := Meta.ExecContext(ctx, `DELETE FROM cdcs WHERE name = ?`, name)
	if err != nil {
		return fmt.Errorf("delete cdc %s: %w", name, err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("delete cdc %s: %w", name, err)
	}
	if n == 0 {
		return ErrCDCNotFound
	}
	return nil
}

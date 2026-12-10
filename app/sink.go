package app

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"
)

// SINK 状态。
const (
	SinkStatusRunning = "running"
	SinkStatusPaused  = "paused"
	sinkDBTimeout     = 10 * time.Second
)

var (
	ErrSinkExists             = errors.New("SINK 任务名称已存在")
	ErrSinkNotFound           = errors.New("SINK 任务不存在")
	ErrSinkDownstreamExists   = errors.New("该下游名称已存在")
	ErrSinkDownstreamNotFound = errors.New("该下游不存在")
)

// SinkConfig 是一条 SINK 投射任务：源 Kafka topic → jsonsql → sink.output.<name>。
type SinkConfig struct {
	Name             string `json:"name"`
	SrcDB            string `json:"src_db"`
	SrcTopic         string `json:"src_topic"`
	SQLText          string `json:"sql"`
	UniqueID         string `json:"unique_id"`
	Offset           string `json:"offset"` // earliest | latest | 非负整数
	BatchSize        int64  `json:"batch_size"`
	BatchMS          int64  `json:"batch_ms"`
	TopicPartitions  int    `json:"topic_partitions"`  // 创建 sink.output.<name> 用
	TopicReplication int    `json:"topic_replication"` // 创建 sink.output.<name> 用
	RetentionMS      string `json:"retention_ms"`
	RetentionBytes   string `json:"retention_bytes"`
	Status           string `json:"status"`
}

// SinkDownstream 是 SINK 的一个下游：消费 sink.output.<sink> 并写入目标引擎。
type SinkDownstream struct {
	SinkName         string `json:"sink_name"`
	Name             string `json:"name"`
	DstDB            string `json:"dst_db"`
	DstTable         string `json:"dst_table"` // 表/集合/索引/topic/exchange；redis 可为空
	Offset           string `json:"offset"`    // 消费投射 topic 的初始位点
	KeyTemplate      string `json:"key_template"`
	KeyType          string `json:"key_type"`  // 仅 redis/redis_cluster：string | hash | zset | list
	ZSetMode         string `json:"zset_mode"` // 仅 redis zset：update | nx
	ListMode         string `json:"list_mode"` // 仅 redis list：rpush | lpush
	EnableDelete     bool   `json:"enable_delete"`
	BatchSize        int64  `json:"batch_size"`
	BatchMS          int64  `json:"batch_ms"`
	TopicPartitions  int    `json:"topic_partitions"`  // 仅 kafka 下游创建 topic 用
	TopicReplication int    `json:"topic_replication"` // 仅 kafka 下游创建 topic 用
	RetentionMS      string `json:"retention_ms"`
	RetentionBytes   string `json:"retention_bytes"`
	Status           string `json:"status"`
}

// SinkOutputTopic 投射结果 topic：sink.output.<name>。
func SinkOutputTopic(name string) string {
	return "sink.output." + strings.ToLower(name)
}

// SinkConsumerGroup 投射消费组：sink.<name>（消费源 topic）。
func SinkConsumerGroup(name string) string {
	return "sink." + strings.ToLower(name)
}

// SinkDownstreamConsumerGroup 下游消费组：sink.<sink>.<downstream>（消费投射 topic）。
func SinkDownstreamConsumerGroup(sinkName, downstreamName string) string {
	return "sink." + strings.ToLower(sinkName) + "." + strings.ToLower(downstreamName)
}

// initSinkTable 创建 sinks / sink_downstreams，并把旧单下游 schema 迁到多下游。
func initSinkTable() error {
	_, err := Meta.Exec(`CREATE TABLE IF NOT EXISTS sinks (
		name TEXT PRIMARY KEY,
		src_db TEXT NOT NULL,
		src_topic TEXT NOT NULL,
		dst_db TEXT NOT NULL DEFAULT '',
		dst_table TEXT NOT NULL DEFAULT '',
		sql_text TEXT NOT NULL,
		unique_id TEXT NOT NULL,
		offset_spec TEXT NOT NULL,
		key_template TEXT NOT NULL DEFAULT '',
		enable_delete INTEGER NOT NULL DEFAULT 0,
		batch_size INTEGER NOT NULL DEFAULT 5000,
		batch_ms INTEGER NOT NULL DEFAULT 1000,
		topic_partitions INTEGER NOT NULL DEFAULT 0,
		topic_replication INTEGER NOT NULL DEFAULT 0,
		retention_ms TEXT NOT NULL DEFAULT '',
		retention_bytes TEXT NOT NULL DEFAULT '',
		status TEXT NOT NULL,
		create_time DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
	)`)
	if err != nil {
		return err
	}
	_, _ = Meta.Exec(`ALTER TABLE sinks ADD COLUMN topic_partitions INTEGER NOT NULL DEFAULT 0`)
	_, _ = Meta.Exec(`ALTER TABLE sinks ADD COLUMN topic_replication INTEGER NOT NULL DEFAULT 0`)
	_, _ = Meta.Exec(`ALTER TABLE sinks ADD COLUMN retention_ms TEXT NOT NULL DEFAULT ''`)
	_, _ = Meta.Exec(`ALTER TABLE sinks ADD COLUMN retention_bytes TEXT NOT NULL DEFAULT ''`)

	_, err = Meta.Exec(`CREATE TABLE IF NOT EXISTS sink_downstreams (
		sink_name TEXT NOT NULL,
		name TEXT NOT NULL,
		dst_db TEXT NOT NULL,
		dst_table TEXT NOT NULL DEFAULT '',
		offset_spec TEXT NOT NULL DEFAULT 'earliest',
		key_template TEXT NOT NULL DEFAULT '',
		key_type TEXT NOT NULL DEFAULT '',
		zset_mode TEXT NOT NULL DEFAULT '',
		list_mode TEXT NOT NULL DEFAULT '',
		enable_delete INTEGER NOT NULL DEFAULT 0,
		batch_size INTEGER NOT NULL DEFAULT 5000,
		batch_ms INTEGER NOT NULL DEFAULT 1000,
		topic_partitions INTEGER NOT NULL DEFAULT 0,
		topic_replication INTEGER NOT NULL DEFAULT 0,
		retention_ms TEXT NOT NULL DEFAULT '',
		retention_bytes TEXT NOT NULL DEFAULT '',
		status TEXT NOT NULL,
		create_time DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		PRIMARY KEY (sink_name, name)
	)`)
	if err != nil {
		return err
	}
	_, _ = Meta.Exec(`ALTER TABLE sink_downstreams ADD COLUMN key_type TEXT NOT NULL DEFAULT ''`)
	_, _ = Meta.Exec(`ALTER TABLE sink_downstreams ADD COLUMN zset_mode TEXT NOT NULL DEFAULT ''`)
	_, _ = Meta.Exec(`ALTER TABLE sink_downstreams ADD COLUMN list_mode TEXT NOT NULL DEFAULT ''`)
	return migrateLegacySinkDownstreams()
}

// migrateLegacySinkDownstreams 把旧 sinks.dst_* 迁成名为 default 的下游。
func migrateLegacySinkDownstreams() error {
	rows, err := Meta.Query(`SELECT name, dst_db, dst_table, offset_spec, key_template, enable_delete,
		batch_size, batch_ms, topic_partitions, topic_replication, retention_ms, retention_bytes, status
		FROM sinks WHERE TRIM(dst_db) != ''`)
	if err != nil {
		return err
	}
	defer rows.Close()
	type legacy struct {
		sink                             string
		dstDB, dstTable, offset, keyTmpl string
		enableDelete                     int
		batchSize, batchMS               int64
		parts, repl                      int
		retMS, retBytes, status          string
	}
	var list []legacy
	for rows.Next() {
		var L legacy
		if err := rows.Scan(&L.sink, &L.dstDB, &L.dstTable, &L.offset, &L.keyTmpl, &L.enableDelete,
			&L.batchSize, &L.batchMS, &L.parts, &L.repl, &L.retMS, &L.retBytes, &L.status); err != nil {
			return err
		}
		list = append(list, L)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	for _, L := range list {
		var n int
		if err := Meta.QueryRow(`SELECT COUNT(1) FROM sink_downstreams WHERE sink_name = ?`, L.sink).Scan(&n); err != nil {
			return err
		}
		if n > 0 {
			continue
		}
		if L.offset == "" {
			L.offset = "earliest"
		}
		if L.status == "" {
			L.status = SinkStatusRunning
		}
		_, err := Meta.Exec(`INSERT OR IGNORE INTO sink_downstreams (
			sink_name, name, dst_db, dst_table, offset_spec, key_template, enable_delete,
			batch_size, batch_ms, topic_partitions, topic_replication, retention_ms, retention_bytes, status
		) VALUES (?, 'default', ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			L.sink, L.dstDB, L.dstTable, L.offset, L.keyTmpl, L.enableDelete,
			L.batchSize, L.batchMS, L.parts, L.repl, L.retMS, L.retBytes, L.status)
		if err != nil {
			return err
		}
		_, _ = Meta.Exec(`UPDATE sinks SET dst_db = '', dst_table = '', key_template = '', enable_delete = 0 WHERE name = ?`, L.sink)
	}
	return nil
}

func normalizeSinkDefaults(c *SinkConfig) {
	c.Name = strings.ToLower(c.Name)
	c.SrcDB = strings.ToLower(c.SrcDB)
	if c.Status == "" {
		c.Status = SinkStatusRunning
	}
	if c.BatchSize <= 0 {
		c.BatchSize = 5000
	}
	if c.BatchMS <= 0 {
		c.BatchMS = 1000
	}
}

func normalizeDownstreamDefaults(d *SinkDownstream) {
	d.SinkName = strings.ToLower(d.SinkName)
	d.Name = strings.ToLower(d.Name)
	d.DstDB = strings.ToLower(d.DstDB)
	if d.Status == "" {
		d.Status = SinkStatusRunning
	}
	if d.Offset == "" {
		d.Offset = "earliest"
	}
	if d.BatchSize <= 0 {
		d.BatchSize = 5000
	}
	if d.BatchMS <= 0 {
		d.BatchMS = 1000
	}
}

// AddSink 写入一条 SINK 投射定义；名称已存在返回 ErrSinkExists。
func AddSink(ctx context.Context, c SinkConfig) error {
	normalizeSinkDefaults(&c)
	ctx, cancel := context.WithTimeout(ctx, sinkDBTimeout)
	defer cancel()
	res, err := Meta.ExecContext(ctx, `INSERT OR IGNORE INTO sinks (
		name, src_db, src_topic, dst_db, dst_table, sql_text, unique_id, offset_spec,
		key_template, enable_delete, batch_size, batch_ms,
		topic_partitions, topic_replication, retention_ms, retention_bytes, status
	) VALUES (?, ?, ?, '', '', ?, ?, ?, '', 0, ?, ?, ?, ?, ?, ?, ?)`,
		c.Name, c.SrcDB, c.SrcTopic, c.SQLText, c.UniqueID, c.Offset,
		c.BatchSize, c.BatchMS,
		c.TopicPartitions, c.TopicReplication, c.RetentionMS, c.RetentionBytes, c.Status)
	if err != nil {
		return fmt.Errorf("save sink %s: %w", c.Name, err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("save sink %s: %w", c.Name, err)
	}
	if n == 0 {
		return ErrSinkExists
	}
	return nil
}

func scanSink(row interface {
	Scan(dest ...any) error
}) (SinkConfig, error) {
	var c SinkConfig
	var dstDB, dstTable, keyTmpl string
	var enableDelete int
	err := row.Scan(&c.Name, &c.SrcDB, &c.SrcTopic, &dstDB, &dstTable, &c.SQLText, &c.UniqueID, &c.Offset,
		&keyTmpl, &enableDelete, &c.BatchSize, &c.BatchMS,
		&c.TopicPartitions, &c.TopicReplication, &c.RetentionMS, &c.RetentionBytes, &c.Status)
	if err != nil {
		return SinkConfig{}, err
	}
	return c, nil
}

const sinkSelectCols = `name, src_db, src_topic, dst_db, dst_table, sql_text, unique_id, offset_spec,
	key_template, enable_delete, batch_size, batch_ms,
	topic_partitions, topic_replication, retention_ms, retention_bytes, status`

// GetSink 按名称读取；不存在返回 ErrSinkNotFound。
func GetSink(ctx context.Context, name string) (SinkConfig, error) {
	name = strings.ToLower(name)
	ctx, cancel := context.WithTimeout(ctx, sinkDBTimeout)
	defer cancel()
	c, err := scanSink(Meta.QueryRowContext(ctx, `SELECT `+sinkSelectCols+` FROM sinks WHERE name = ?`, name))
	if errors.Is(err, sql.ErrNoRows) {
		return SinkConfig{}, ErrSinkNotFound
	}
	if err != nil {
		return SinkConfig{}, fmt.Errorf("get sink %s: %w", name, err)
	}
	return c, nil
}

// ListSinks 返回全部 SINK 投射定义。
func ListSinks(ctx context.Context) ([]SinkConfig, error) {
	ctx, cancel := context.WithTimeout(ctx, sinkDBTimeout)
	defer cancel()
	rows, err := Meta.QueryContext(ctx, `SELECT `+sinkSelectCols+` FROM sinks ORDER BY name`)
	if err != nil {
		return nil, fmt.Errorf("list sinks: %w", err)
	}
	defer rows.Close()
	var out []SinkConfig
	for rows.Next() {
		c, err := scanSink(rows)
		if err != nil {
			return nil, fmt.Errorf("list sinks: %w", err)
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// UpdateSinkStatus 更新投射状态（running / paused）。
func UpdateSinkStatus(ctx context.Context, name, status string) error {
	name = strings.ToLower(name)
	ctx, cancel := context.WithTimeout(ctx, sinkDBTimeout)
	defer cancel()
	res, err := Meta.ExecContext(ctx, `UPDATE sinks SET status = ? WHERE name = ?`, status, name)
	if err != nil {
		return fmt.Errorf("update sink status %s: %w", name, err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("update sink status %s: %w", name, err)
	}
	if n == 0 {
		return ErrSinkNotFound
	}
	return nil
}

// UpdateSinkSQL 更新映射 SQL 与 unique_id。
func UpdateSinkSQL(ctx context.Context, name, sqlText, uniqueID string) error {
	name = strings.ToLower(name)
	ctx, cancel := context.WithTimeout(ctx, sinkDBTimeout)
	defer cancel()
	_, err := Meta.ExecContext(ctx, `UPDATE sinks SET sql_text = ?, unique_id = ? WHERE name = ?`, sqlText, uniqueID, name)
	if err != nil {
		return fmt.Errorf("update sink sql %s: %w", name, err)
	}
	if _, err := GetSink(ctx, name); err != nil {
		return err
	}
	return nil
}

// DeleteSink 删除投射定义及其下游；不存在返回 ErrSinkNotFound。
func DeleteSink(ctx context.Context, name string) error {
	name = strings.ToLower(name)
	ctx, cancel := context.WithTimeout(ctx, sinkDBTimeout)
	defer cancel()
	_, _ = Meta.ExecContext(ctx, `DELETE FROM sink_downstreams WHERE sink_name = ?`, name)
	res, err := Meta.ExecContext(ctx, `DELETE FROM sinks WHERE name = ?`, name)
	if err != nil {
		return fmt.Errorf("delete sink %s: %w", name, err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("delete sink %s: %w", name, err)
	}
	if n == 0 {
		return ErrSinkNotFound
	}
	return nil
}

// AddSinkDownstream 写入一个下游；已存在返回 ErrSinkDownstreamExists。
func AddSinkDownstream(ctx context.Context, d SinkDownstream) error {
	normalizeDownstreamDefaults(&d)
	if _, err := GetSink(ctx, d.SinkName); err != nil {
		return err
	}
	del := 0
	if d.EnableDelete {
		del = 1
	}
	ctx, cancel := context.WithTimeout(ctx, sinkDBTimeout)
	defer cancel()
	res, err := Meta.ExecContext(ctx, `INSERT OR IGNORE INTO sink_downstreams (
		sink_name, name, dst_db, dst_table, offset_spec, key_template, key_type, zset_mode, list_mode, enable_delete,
		batch_size, batch_ms, topic_partitions, topic_replication, retention_ms, retention_bytes, status
	) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		d.SinkName, d.Name, d.DstDB, d.DstTable, d.Offset, d.KeyTemplate, d.KeyType, d.ZSetMode, d.ListMode, del,
		d.BatchSize, d.BatchMS, d.TopicPartitions, d.TopicReplication, d.RetentionMS, d.RetentionBytes, d.Status)
	if err != nil {
		return fmt.Errorf("save sink downstream %s/%s: %w", d.SinkName, d.Name, err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("save sink downstream %s/%s: %w", d.SinkName, d.Name, err)
	}
	if n == 0 {
		return ErrSinkDownstreamExists
	}
	return nil
}

func scanDownstream(row interface {
	Scan(dest ...any) error
}) (SinkDownstream, error) {
	var d SinkDownstream
	var del int
	err := row.Scan(&d.SinkName, &d.Name, &d.DstDB, &d.DstTable, &d.Offset, &d.KeyTemplate, &d.KeyType, &d.ZSetMode, &d.ListMode, &del,
		&d.BatchSize, &d.BatchMS, &d.TopicPartitions, &d.TopicReplication, &d.RetentionMS, &d.RetentionBytes, &d.Status)
	if err != nil {
		return SinkDownstream{}, err
	}
	d.EnableDelete = del != 0
	return d, nil
}

const sinkDownstreamSelectCols = `sink_name, name, dst_db, dst_table, offset_spec, key_template, key_type, zset_mode, list_mode, enable_delete,
	batch_size, batch_ms, topic_partitions, topic_replication, retention_ms, retention_bytes, status`

// GetSinkDownstream 读取一个下游。
func GetSinkDownstream(ctx context.Context, sinkName, name string) (SinkDownstream, error) {
	sinkName = strings.ToLower(sinkName)
	name = strings.ToLower(name)
	ctx, cancel := context.WithTimeout(ctx, sinkDBTimeout)
	defer cancel()
	d, err := scanDownstream(Meta.QueryRowContext(ctx,
		`SELECT `+sinkDownstreamSelectCols+` FROM sink_downstreams WHERE sink_name = ? AND name = ?`, sinkName, name))
	if errors.Is(err, sql.ErrNoRows) {
		return SinkDownstream{}, ErrSinkDownstreamNotFound
	}
	if err != nil {
		return SinkDownstream{}, fmt.Errorf("get sink downstream %s/%s: %w", sinkName, name, err)
	}
	return d, nil
}

// ListSinkDownstreams 返回某 SINK 的全部下游。
func ListSinkDownstreams(ctx context.Context, sinkName string) ([]SinkDownstream, error) {
	sinkName = strings.ToLower(sinkName)
	ctx, cancel := context.WithTimeout(ctx, sinkDBTimeout)
	defer cancel()
	rows, err := Meta.QueryContext(ctx,
		`SELECT `+sinkDownstreamSelectCols+` FROM sink_downstreams WHERE sink_name = ? ORDER BY name`, sinkName)
	if err != nil {
		return nil, fmt.Errorf("list sink downstreams %s: %w", sinkName, err)
	}
	defer rows.Close()
	var out []SinkDownstream
	for rows.Next() {
		d, err := scanDownstream(rows)
		if err != nil {
			return nil, fmt.Errorf("list sink downstreams %s: %w", sinkName, err)
		}
		out = append(out, d)
	}
	return out, rows.Err()
}

// ListAllSinkDownstreams 返回全部下游。
func ListAllSinkDownstreams(ctx context.Context) ([]SinkDownstream, error) {
	ctx, cancel := context.WithTimeout(ctx, sinkDBTimeout)
	defer cancel()
	rows, err := Meta.QueryContext(ctx,
		`SELECT `+sinkDownstreamSelectCols+` FROM sink_downstreams ORDER BY sink_name, name`)
	if err != nil {
		return nil, fmt.Errorf("list all sink downstreams: %w", err)
	}
	defer rows.Close()
	var out []SinkDownstream
	for rows.Next() {
		d, err := scanDownstream(rows)
		if err != nil {
			return nil, fmt.Errorf("list all sink downstreams: %w", err)
		}
		out = append(out, d)
	}
	return out, rows.Err()
}

// UpdateSinkDownstreamStatus 更新下游状态。
func UpdateSinkDownstreamStatus(ctx context.Context, sinkName, name, status string) error {
	sinkName = strings.ToLower(sinkName)
	name = strings.ToLower(name)
	ctx, cancel := context.WithTimeout(ctx, sinkDBTimeout)
	defer cancel()
	res, err := Meta.ExecContext(ctx,
		`UPDATE sink_downstreams SET status = ? WHERE sink_name = ? AND name = ?`, status, sinkName, name)
	if err != nil {
		return fmt.Errorf("update sink downstream status %s/%s: %w", sinkName, name, err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("update sink downstream status %s/%s: %w", sinkName, name, err)
	}
	if n == 0 {
		return ErrSinkDownstreamNotFound
	}
	return nil
}

// DeleteSinkDownstream 删除一个下游。
func DeleteSinkDownstream(ctx context.Context, sinkName, name string) error {
	sinkName = strings.ToLower(sinkName)
	name = strings.ToLower(name)
	ctx, cancel := context.WithTimeout(ctx, sinkDBTimeout)
	defer cancel()
	res, err := Meta.ExecContext(ctx,
		`DELETE FROM sink_downstreams WHERE sink_name = ? AND name = ?`, sinkName, name)
	if err != nil {
		return fmt.Errorf("delete sink downstream %s/%s: %w", sinkName, name, err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("delete sink downstream %s/%s: %w", sinkName, name, err)
	}
	if n == 0 {
		return ErrSinkDownstreamNotFound
	}
	return nil
}

// SinksUsingEngine 返回引用了该引擎（作源或下游目标）的 SINK 名称。
func SinksUsingEngine(ctx context.Context, engineName string) ([]string, error) {
	engineName = strings.ToLower(engineName)
	ctx, cancel := context.WithTimeout(ctx, sinkDBTimeout)
	defer cancel()
	rows, err := Meta.QueryContext(ctx, `
		SELECT name FROM sinks WHERE src_db = ?
		UNION
		SELECT sink_name FROM sink_downstreams WHERE dst_db = ?
		ORDER BY 1`, engineName, engineName)
	if err != nil {
		return nil, fmt.Errorf("sinks using engine %s: %w", engineName, err)
	}
	defer rows.Close()
	var names []string
	for rows.Next() {
		var n string
		if err := rows.Scan(&n); err != nil {
			return nil, fmt.Errorf("sinks using engine %s: %w", engineName, err)
		}
		names = append(names, n)
	}
	return names, rows.Err()
}

package cdc

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"

	"datacenter/app"
	"datacenter/engine"

	"go.uber.org/zap"
)

var (
	mysqlSrcTypes = map[string]struct{}{
		"mysql": {},
		"tidb":  {},
	}
	// createMu serializes all CDC management mutations (create/import/pause/resume/drop).
	createMu sync.Mutex
)

// Item is one CDC row for the management UI.
type Item struct {
	Name             string `json:"name"`
	Kind             string `json:"kind"`
	Source           string `json:"source"`
	Destination      string `json:"destination"`
	Topic            string `json:"topic"`
	Key              string `json:"key"`
	Offset           string `json:"offset"`
	TopicPartitions  int    `json:"topic_partitions"`
	TopicReplication int    `json:"topic_replication"`
	RetentionMS      string `json:"retention_ms"`
	RetentionBytes   string `json:"retention_bytes"`
	Status           string `json:"status"`
	Active           bool   `json:"active"`
	Checkpoint       string `json:"checkpoint"`
}

// List returns CDC tasks for the UI.
func List(ctx context.Context) ([]Item, error) {
	cfgs, err := app.ListCDCs(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]Item, 0, len(cfgs))
	for _, c := range cfgs {
		src := c.SrcDB
		if c.SrcTopic != "" {
			src = c.SrcDB + "." + c.SrcTopic
		}
		dst := c.DstDB
		if c.Topic != "" {
			dst = c.DstDB + "." + c.Topic
		}
		parts, repl := normalizeTopicCreate(c.TopicPartitions, c.TopicReplication)
		out = append(out, Item{
			Name:             c.Name,
			Kind:             c.Kind(),
			Source:           src,
			Destination:      dst,
			Topic:            c.Topic,
			Key:              c.KeyTemplate,
			Offset:           c.Offset,
			TopicPartitions:  parts,
			TopicReplication: repl,
			RetentionMS:      c.RetentionMS,
			RetentionBytes:   c.RetentionBytes,
			Status:           c.Status,
			Active:           WorkerRunning(c.Name),
			Checkpoint:       c.Checkpoint,
		})
	}
	return out, nil
}

// CreateMySQLRequest creates CREATE CDC ... FROM mysql TO kafka topic.
type CreateMySQLRequest struct {
	Name             string `json:"name"`
	SrcEngine        string `json:"src_engine"`
	DstEngine        string `json:"dst_engine"`
	Topic            string `json:"topic"`
	KeyTemplate      string `json:"key_template"`
	TopicPartitions  int    `json:"topic_partitions"`
	TopicReplication int    `json:"topic_replication"`
	RetentionMS      string `json:"retention_ms"`
	RetentionBytes   string `json:"retention_bytes"`
}

// CreateTiDBRequest creates CREATE TIDB CDC ... FROM kafka src_topic TO kafka dst_topic.
type CreateTiDBRequest struct {
	Name             string `json:"name"`
	SrcEngine        string `json:"src_engine"`
	SrcTopic         string `json:"src_topic"`
	DstEngine        string `json:"dst_engine"`
	DstTopic         string `json:"dst_topic"`
	KeyTemplate      string `json:"key_template"`
	Offset           string `json:"offset"`
	TopicPartitions  int    `json:"topic_partitions"`
	TopicReplication int    `json:"topic_replication"`
	RetentionMS      string `json:"retention_ms"`
	RetentionBytes   string `json:"retention_bytes"`
}

func normalizeTopicCreate(partitions, replication int) (int, int) {
	if partitions < 1 {
		partitions = 3
	}
	if replication < 1 {
		replication = 1
	}
	return partitions, replication
}

func normalizeRetention(retentionMS, retentionBytes string) (string, string, error) {
	ms := strings.TrimSpace(retentionMS)
	bs := strings.TrimSpace(retentionBytes)
	if ms != "" {
		if _, err := engine.ParseRetentionMS(ms); err != nil {
			return "", "", err
		}
	}
	if bs != "" {
		if _, err := engine.ParseRetentionBytes(bs); err != nil {
			return "", "", err
		}
	}
	return ms, bs, nil
}

func requireRegistry() (*engine.Registry, error) {
	mu.Lock()
	defer mu.Unlock()
	if reg == nil {
		return nil, fmt.Errorf("cdc registry not ready")
	}
	return reg, nil
}

// CreateMySQL creates a MySQL/TiDB binlog CDC task.
func CreateMySQL(ctx context.Context, req CreateMySQLRequest) error {
	createMu.Lock()
	defer createMu.Unlock()
	return createMySQL(ctx, req)
}

func createMySQL(ctx context.Context, req CreateMySQLRequest) error {
	r, err := requireRegistry()
	if err != nil {
		return err
	}
	name := strings.ToLower(strings.TrimSpace(req.Name))
	srcName := strings.ToLower(strings.TrimSpace(req.SrcEngine))
	dstName := strings.ToLower(strings.TrimSpace(req.DstEngine))
	topic := strings.TrimSpace(req.Topic)
	if name == "" || srcName == "" || dstName == "" || topic == "" {
		return fmt.Errorf("name, src_engine, dst_engine, topic required")
	}
	if strings.HasPrefix(topic, "__") {
		return fmt.Errorf("internal kafka topic is not allowed")
	}

	srcEng, ok := r.Get(srcName)
	if !ok {
		return fmt.Errorf("source engine %q not found", srcName)
	}
	if _, ok := mysqlSrcTypes[srcEng.Type()]; !ok {
		return fmt.Errorf("cdc source %q type %q not supported, want mysql/tidb", srcName, srcEng.Type())
	}
	if _, ok := engine.AsSQLAccess(srcEng); !ok {
		return fmt.Errorf("source engine %q unavailable", srcName)
	}
	ds := mustSQLDS(srcEng)
	if strings.TrimSpace(ds.Database) == "" {
		return fmt.Errorf("source engine %q must set database (schema to replicate)", srcName)
	}

	dstEng, ok := r.Get(dstName)
	if !ok {
		return fmt.Errorf("destination engine %q not found", dstName)
	}
	if _, ok := engine.AsKafkaAccess(dstEng); !ok || dstEng.Type() != "kafka" {
		return fmt.Errorf("cdc destination %q type %q not supported, want kafka", dstName, dstEng.Type())
	}
	parts, repl := normalizeTopicCreate(req.TopicPartitions, req.TopicReplication)
	retMS, retBytes, err := normalizeRetention(req.RetentionMS, req.RetentionBytes)
	if err != nil {
		return err
	}

	cfg := app.CDCConfig{
		Name:             name,
		SrcDB:            srcName,
		DstDB:            dstName,
		Topic:            topic,
		KeyTemplate:      strings.TrimSpace(req.KeyTemplate),
		TopicPartitions:  parts,
		TopicReplication: repl,
		RetentionMS:      retMS,
		RetentionBytes:   retBytes,
		Status:           app.CDCStatusRunning,
	}
	if err := app.AddCDC(ctx, cfg); err != nil {
		if errors.Is(err, app.ErrCDCExists) {
			return fmt.Errorf("cdc %q already exists", name)
		}
		return err
	}
	if err := StartWorker(cfg); err != nil {
		_ = app.DeleteCDC(ctx, name)
		return fmt.Errorf("start cdc %q: %w", name, err)
	}
	app.Logger.Info("cdc created",
		zap.String("name", name), zap.String("kind", "mysql"),
		zap.String("src", srcName), zap.String("dst", dstName), zap.String("topic", topic),
		zap.String("key_template", cfg.KeyTemplate),
		zap.Int("topic_partitions", parts), zap.Int("topic_replication", repl),
		zap.String("retention_ms", retMS), zap.String("retention_bytes", retBytes))
	return nil
}

// CreateTiDB creates a TiDB Canal-JSON normalization CDC task.
func CreateTiDB(ctx context.Context, req CreateTiDBRequest) error {
	createMu.Lock()
	defer createMu.Unlock()
	return createTiDB(ctx, req)
}

func createTiDB(ctx context.Context, req CreateTiDBRequest) error {
	r, err := requireRegistry()
	if err != nil {
		return err
	}
	name := strings.ToLower(strings.TrimSpace(req.Name))
	srcName := strings.ToLower(strings.TrimSpace(req.SrcEngine))
	dstName := strings.ToLower(strings.TrimSpace(req.DstEngine))
	srcTopic := strings.TrimSpace(req.SrcTopic)
	dstTopic := strings.TrimSpace(req.DstTopic)
	offsetSpec := strings.TrimSpace(req.Offset)
	if offsetSpec == "" {
		offsetSpec = "earliest"
	}
	if name == "" || srcName == "" || dstName == "" || srcTopic == "" || dstTopic == "" {
		return fmt.Errorf("name, src_engine, src_topic, dst_engine, dst_topic required")
	}
	if strings.HasPrefix(srcTopic, "__") || strings.HasPrefix(dstTopic, "__") {
		return fmt.Errorf("internal kafka topic is not allowed")
	}
	mode, abs, err := engine.ParseOffsetSpec(offsetSpec)
	if err != nil {
		return err
	}

	srcEng, ok := r.Get(srcName)
	if !ok {
		return fmt.Errorf("source engine %q not found", srcName)
	}
	srcKafka, ok := engine.AsKafkaAccess(srcEng)
	if !ok || srcEng.Type() != "kafka" {
		return fmt.Errorf("tidb cdc source %q type %q not supported, want kafka", srcName, srcEng.Type())
	}
	dstEng, ok := r.Get(dstName)
	if !ok {
		return fmt.Errorf("destination engine %q not found", dstName)
	}
	if _, ok := engine.AsKafkaAccess(dstEng); !ok || dstEng.Type() != "kafka" {
		return fmt.Errorf("tidb cdc destination %q type %q not supported, want kafka", dstName, dstEng.Type())
	}

	if _, err := srcKafka.TopicPartitions(ctx, srcTopic); err != nil {
		return fmt.Errorf("source topic %q: %w", srcTopic, err)
	}
	topicParts, topicRepl := normalizeTopicCreate(req.TopicPartitions, req.TopicReplication)
	retMS, retBytes, err := normalizeRetention(req.RetentionMS, req.RetentionBytes)
	if err != nil {
		return err
	}

	cfg := app.CDCConfig{
		Name:             name,
		SrcDB:            srcName,
		SrcTopic:         srcTopic,
		DstDB:            dstName,
		Topic:            dstTopic,
		KeyTemplate:      strings.TrimSpace(req.KeyTemplate),
		Offset:           offsetSpec,
		TopicPartitions:  topicParts,
		TopicReplication: topicRepl,
		RetentionMS:      retMS,
		RetentionBytes:   retBytes,
		Status:           app.CDCStatusRunning,
	}
	if err := app.AddCDC(ctx, cfg); err != nil {
		if errors.Is(err, app.ErrCDCExists) {
			return fmt.Errorf("cdc %q already exists", name)
		}
		return err
	}

	group := app.CDCConsumerGroup(name)
	parts, err := srcKafka.TopicPartitions(ctx, srcTopic)
	if err == nil {
		err = srcKafka.CommitGroupOffsets(ctx, group, srcTopic, parts, mode, abs)
	}
	if err != nil {
		_ = app.DeleteCDC(ctx, name)
		return fmt.Errorf("init tidb cdc consumer offset: %w", err)
	}

	if err := StartWorker(cfg); err != nil {
		_ = app.DeleteCDC(ctx, name)
		return fmt.Errorf("start cdc %q: %w", name, err)
	}
	app.Logger.Info("tidb cdc created",
		zap.String("name", name), zap.String("src", srcName), zap.String("src_topic", srcTopic),
		zap.String("dst", dstName), zap.String("topic", dstTopic),
		zap.String("key_template", cfg.KeyTemplate),
		zap.String("offset", offsetSpec), zap.String("group", group),
		zap.Int("topic_partitions", topicParts), zap.Int("topic_replication", topicRepl),
		zap.String("retention_ms", retMS), zap.String("retention_bytes", retBytes))
	return nil
}

// Pause 拆掉 CDC worker（任务退出），仅把元数据标为 paused。
func Pause(ctx context.Context, name string) error {
	createMu.Lock()
	defer createMu.Unlock()
	return pause(ctx, name)
}

func pause(ctx context.Context, name string) error {
	name = strings.ToLower(strings.TrimSpace(name))
	cfg, err := app.GetCDC(ctx, name)
	if errors.Is(err, app.ErrCDCNotFound) {
		return fmt.Errorf("cdc %q not found", name)
	}
	if err != nil {
		return err
	}
	if cfg.Status == app.CDCStatusPaused {
		return nil
	}
	StopWorker(name)
	return app.UpdateCDCStatus(ctx, name, app.CDCStatusPaused)
}

// Resume marks a CDC running and starts its worker.
func Resume(ctx context.Context, name string) error {
	createMu.Lock()
	defer createMu.Unlock()
	return resume(ctx, name)
}

func resume(ctx context.Context, name string) error {
	name = strings.ToLower(strings.TrimSpace(name))
	cfg, err := app.GetCDC(ctx, name)
	if errors.Is(err, app.ErrCDCNotFound) {
		return fmt.Errorf("cdc %q not found", name)
	}
	if err != nil {
		return err
	}
	if cfg.Status == app.CDCStatusRunning {
		if WorkerRunning(name) {
			return nil
		}
		return StartWorker(cfg)
	}
	if err := app.UpdateCDCStatus(ctx, name, app.CDCStatusRunning); err != nil {
		return err
	}
	cfg.Status = app.CDCStatusRunning
	if err := StartWorker(cfg); err != nil {
		_ = app.UpdateCDCStatus(ctx, name, app.CDCStatusPaused)
		return fmt.Errorf("start cdc %q: %w", name, err)
	}
	return nil
}

// Drop stops and deletes a CDC task.
// deleteGroup 仅对 TiDB CDC 有效：true 时同时删除源 Kafka 消费组 cdc.<name>。
func Drop(ctx context.Context, name string, deleteGroup bool) error {
	createMu.Lock()
	defer createMu.Unlock()
	return drop(ctx, name, deleteGroup)
}

func drop(ctx context.Context, name string, deleteGroup bool) error {
	name = strings.ToLower(strings.TrimSpace(name))
	cfg, err := app.GetCDC(ctx, name)
	if errors.Is(err, app.ErrCDCNotFound) {
		return fmt.Errorf("cdc %q not found", name)
	}
	if err != nil {
		return err
	}
	StopWorker(name)
	if cfg.SrcTopic != "" && deleteGroup {
		if err := deleteTiDBGroup(ctx, cfg); err != nil {
			app.Logger.Warn("tidb cdc drop delete consumer group", zap.String("name", name), zap.Error(err))
			return fmt.Errorf("delete consumer group: %w", err)
		}
	}
	return app.DeleteCDC(ctx, name)
}

func deleteTiDBGroup(ctx context.Context, cfg app.CDCConfig) error {
	r, err := requireRegistry()
	if err != nil {
		return err
	}
	srcEng, ok := r.Get(cfg.SrcDB)
	if !ok {
		return fmt.Errorf("source kafka %s not found", cfg.SrcDB)
	}
	srcKafka, ok := engine.AsKafkaAccess(srcEng)
	if !ok {
		return fmt.Errorf("source kafka %s unavailable", cfg.SrcDB)
	}
	return srcKafka.DeleteConsumerGroupID(ctx, app.CDCConsumerGroup(cfg.Name))
}

func mustSQLDS(e engine.Engine) app.DataSource {
	if a, ok := engine.AsSQLAccess(e); ok {
		return a.DataSource()
	}
	return app.DataSource{}
}

// ExportItem is one CDC definition for import/export JSON.
type ExportItem struct {
	Kind             string `json:"kind"`
	Name             string `json:"name"`
	SrcEngine        string `json:"src_engine"`
	SrcTopic         string `json:"src_topic,omitempty"`
	DstEngine        string `json:"dst_engine"`
	Topic            string `json:"topic,omitempty"`
	DstTopic         string `json:"dst_topic,omitempty"`
	KeyTemplate      string `json:"key_template,omitempty"`
	Offset           string `json:"offset,omitempty"`
	TopicPartitions  int    `json:"topic_partitions,omitempty"`
	TopicReplication int    `json:"topic_replication,omitempty"`
	RetentionMS      string `json:"retention_ms,omitempty"`
	RetentionBytes   string `json:"retention_bytes,omitempty"`
	Status           string `json:"status,omitempty"`
}

// ExportBundle is the JSON document for CDC import/export.
type ExportBundle struct {
	Version int          `json:"version"`
	CDCs    []ExportItem `json:"cdcs"`
}

// ImportResult summarizes one import attempt.
type ImportResult struct {
	Name    string `json:"name"`
	OK      bool   `json:"ok"`
	Skipped bool   `json:"skipped,omitempty"`
	Error   string `json:"error,omitempty"`
}

// Export returns all CDC definitions (no runtime checkpoint).
func Export(ctx context.Context) (ExportBundle, error) {
	cfgs, err := app.ListCDCs(ctx)
	if err != nil {
		return ExportBundle{}, err
	}
	out := ExportBundle{Version: 1, CDCs: make([]ExportItem, 0, len(cfgs))}
	for _, c := range cfgs {
		item := ExportItem{
			Kind:      c.Kind(),
			Name:      c.Name,
			SrcEngine: c.SrcDB,
			DstEngine: c.DstDB,
			Status:    c.Status,
		}
		parts, repl := normalizeTopicCreate(c.TopicPartitions, c.TopicReplication)
		item.TopicPartitions = parts
		item.TopicReplication = repl
		item.RetentionMS = c.RetentionMS
		item.RetentionBytes = c.RetentionBytes
		if c.Kind() == "tidb" {
			item.SrcTopic = c.SrcTopic
			item.DstTopic = c.Topic
			item.Offset = c.Offset
			item.KeyTemplate = c.KeyTemplate
		} else {
			item.Topic = c.Topic
			item.KeyTemplate = c.KeyTemplate
		}
		out.CDCs = append(out.CDCs, item)
	}
	return out, nil
}

// Import creates CDC tasks from an export bundle.
// Same names are not allowed: any conflict (existing or duplicates in the bundle)
// aborts the whole import before creating anything.
func Import(ctx context.Context, bundle ExportBundle) ([]ImportResult, error) {
	createMu.Lock()
	defer createMu.Unlock()

	if bundle.Version != 0 && bundle.Version != 1 {
		return nil, fmt.Errorf("unsupported export version %d", bundle.Version)
	}
	if len(bundle.CDCs) == 0 {
		return nil, fmt.Errorf("cdcs empty")
	}

	names := make([]string, 0, len(bundle.CDCs))
	seen := make(map[string]struct{}, len(bundle.CDCs))
	var dupInBundle []string
	for _, item := range bundle.CDCs {
		name := strings.ToLower(strings.TrimSpace(item.Name))
		if name == "" {
			return nil, fmt.Errorf("name required")
		}
		if _, ok := seen[name]; ok {
			dupInBundle = appendUnique(dupInBundle, name)
			continue
		}
		seen[name] = struct{}{}
		names = append(names, name)
	}
	if len(dupInBundle) > 0 {
		return nil, fmt.Errorf("导入内容中有重复名称：%s", strings.Join(dupInBundle, ", "))
	}

	var conflicts []string
	for _, name := range names {
		_, err := app.GetCDC(ctx, name)
		if err == nil {
			conflicts = append(conflicts, name)
			continue
		}
		if !errors.Is(err, app.ErrCDCNotFound) {
			return nil, err
		}
	}
	if len(conflicts) > 0 {
		return nil, fmt.Errorf("存在同名任务，已取消导入：%s", strings.Join(conflicts, ", "))
	}

	results := make([]ImportResult, 0, len(bundle.CDCs))
	for _, item := range bundle.CDCs {
		name := strings.ToLower(strings.TrimSpace(item.Name))
		res := ImportResult{Name: name}

		kind := strings.ToLower(strings.TrimSpace(item.Kind))
		if kind == "" {
			if strings.TrimSpace(item.SrcTopic) != "" {
				kind = "tidb"
			} else {
				kind = "mysql"
			}
		}
		var createErr error
		switch kind {
		case "mysql":
			createErr = createMySQL(ctx, CreateMySQLRequest{
				Name:             name,
				SrcEngine:        item.SrcEngine,
				DstEngine:        item.DstEngine,
				Topic:            firstNonEmpty(item.Topic, item.DstTopic),
				KeyTemplate:      item.KeyTemplate,
				TopicPartitions:  item.TopicPartitions,
				TopicReplication: item.TopicReplication,
				RetentionMS:      item.RetentionMS,
				RetentionBytes:   item.RetentionBytes,
			})
		case "tidb":
			createErr = createTiDB(ctx, CreateTiDBRequest{
				Name:             name,
				SrcEngine:        item.SrcEngine,
				SrcTopic:         item.SrcTopic,
				DstEngine:        item.DstEngine,
				DstTopic:         firstNonEmpty(item.DstTopic, item.Topic),
				KeyTemplate:      item.KeyTemplate,
				Offset:           item.Offset,
				TopicPartitions:  item.TopicPartitions,
				TopicReplication: item.TopicReplication,
				RetentionMS:      item.RetentionMS,
				RetentionBytes:   item.RetentionBytes,
			})
		default:
			createErr = fmt.Errorf("unknown kind %q", kind)
		}
		if createErr != nil {
			res.Error = createErr.Error()
			results = append(results, res)
			continue
		}
		wantPaused := strings.EqualFold(strings.TrimSpace(item.Status), app.CDCStatusPaused)
		if wantPaused {
			if err := pause(ctx, name); err != nil {
				res.Error = "created but pause failed: " + err.Error()
				results = append(results, res)
				continue
			}
		}
		res.OK = true
		results = append(results, res)
	}
	return results, nil
}

func appendUnique(list []string, v string) []string {
	for _, x := range list {
		if x == v {
			return list
		}
	}
	return append(list, v)
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if strings.TrimSpace(v) != "" {
			return strings.TrimSpace(v)
		}
	}
	return ""
}

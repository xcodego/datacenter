package sink

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"datacenter/app"
	"datacenter/engine"

	"go.uber.org/zap"
)

const kafkaOpTimeout = 15 * time.Second

// manageMu 串行化所有 SINK / 下游管理变更（create、update_sql、pause/resume、
// add/drop/pause/resume downstream、import）。内部 unlocked 辅助函数要求调用方已持锁。
var manageMu sync.Mutex

// DownstreamItem is one downstream row for the management UI.
type DownstreamItem struct {
	Name             string `json:"name"`
	Destination      string `json:"destination"`
	Table            string `json:"table"`
	Status           string `json:"status"`
	Active           bool   `json:"active"`
	Consumer         string `json:"consumer"`
	Offset           string `json:"offset"`
	Key              string `json:"key"`
	KeyType          string `json:"key_type,omitempty"`
	ZSetMode         string `json:"zset_mode,omitempty"`
	ListMode         string `json:"list_mode,omitempty"`
	EnableDelete     bool   `json:"enable_delete"`
	TopicPartitions  int    `json:"topic_partitions"`
	TopicReplication int    `json:"topic_replication"`
	RetentionMS      string `json:"retention_ms"`
	RetentionBytes   string `json:"retention_bytes"`
}

// Item is one SINK row for the management UI.
type Item struct {
	Name             string           `json:"name"`
	Source           string           `json:"source"`
	Topic            string           `json:"topic"`
	OutputTopic      string           `json:"output_topic"`
	Status           string           `json:"status"`
	Active           bool             `json:"active"`
	Consumer         string           `json:"consumer"`
	Offset           string           `json:"offset"`
	BatchSize        int64            `json:"batch_size"`
	BatchMS          int64            `json:"batch_ms"`
	TopicPartitions  int              `json:"topic_partitions"`
	TopicReplication int              `json:"topic_replication"`
	RetentionMS      string           `json:"retention_ms"`
	RetentionBytes   string           `json:"retention_bytes"`
	SQL              string           `json:"sql"`
	UniqueID         string           `json:"unique_id"`
	Downstreams      []DownstreamItem `json:"downstreams"`
}

// List returns SINK tasks for the UI.
func List(ctx context.Context) ([]Item, error) {
	cfgs, err := app.ListSinks(ctx)
	if err != nil {
		return nil, err
	}
	allDowns, err := app.ListAllSinkDownstreams(ctx)
	if err != nil {
		return nil, err
	}
	bySink := map[string][]app.SinkDownstream{}
	for _, d := range allDowns {
		bySink[d.SinkName] = append(bySink[d.SinkName], d)
	}
	out := make([]Item, 0, len(cfgs))
	for _, c := range cfgs {
		parts, repl := normalizeTopicCreate(c.TopicPartitions, c.TopicReplication)
		downs := bySink[c.Name]
		items := make([]DownstreamItem, 0, len(downs))
		for _, d := range downs {
			dp, dr := normalizeTopicCreate(d.TopicPartitions, d.TopicReplication)
			items = append(items, DownstreamItem{
				Name:             d.Name,
				Destination:      d.DstDB,
				Table:            d.DstTable,
				Status:           d.Status,
				Active:           DownstreamWorkerRunning(c.Name, d.Name),
				Consumer:         app.SinkDownstreamConsumerGroup(c.Name, d.Name),
				Offset:           d.Offset,
				Key:              d.KeyTemplate,
				KeyType:          d.KeyType,
				ZSetMode:         d.ZSetMode,
				ListMode:         d.ListMode,
				EnableDelete:     d.EnableDelete,
				TopicPartitions:  dp,
				TopicReplication: dr,
				RetentionMS:      d.RetentionMS,
				RetentionBytes:   d.RetentionBytes,
			})
		}
		out = append(out, Item{
			Name:             c.Name,
			Source:           c.SrcDB,
			Topic:            c.SrcTopic,
			OutputTopic:      app.SinkOutputTopic(c.Name),
			Status:           c.Status,
			Active:           ProjectWorkerRunning(c.Name),
			Consumer:         app.SinkConsumerGroup(c.Name),
			Offset:           c.Offset,
			BatchSize:        c.BatchSize,
			BatchMS:          c.BatchMS,
			TopicPartitions:  parts,
			TopicReplication: repl,
			RetentionMS:      c.RetentionMS,
			RetentionBytes:   c.RetentionBytes,
			SQL:              c.SQLText,
			UniqueID:         c.UniqueID,
			Downstreams:      items,
		})
	}
	return out, nil
}

// DownstreamRequest describes one downstream destination.
// batch_size / batch_ms 使用所属 SINK 的配置，不在下游单独设置。
type DownstreamRequest struct {
	Name             string `json:"name"`
	DstEngine        string `json:"dst_engine"`
	DstTable         string `json:"dst_table"`
	Offset           string `json:"offset"`
	KeyTemplate      string `json:"key_template"`
	KeyType          string `json:"key_type,omitempty"`
	ZSetMode         string `json:"zset_mode,omitempty"`
	ListMode         string `json:"list_mode,omitempty"`
	EnableDelete     bool   `json:"enable_delete"`
	TopicPartitions  int    `json:"topic_partitions"`
	TopicReplication int    `json:"topic_replication"`
	RetentionMS      string `json:"retention_ms"`
	RetentionBytes   string `json:"retention_bytes"`
}

// CreateRequest creates a Kafka topic → sink.output.<name> projection, with optional initial downstreams.
type CreateRequest struct {
	Name             string              `json:"name"`
	SrcEngine        string              `json:"src_engine"`
	SrcTopic         string              `json:"src_topic"`
	SQL              string              `json:"sql"`
	UniqueID         string              `json:"unique_id"`
	Offset           string              `json:"offset"`
	BatchSize        int64               `json:"batch_size"`
	BatchMS          int64               `json:"batch_ms"`
	TopicPartitions  int                 `json:"topic_partitions"`
	TopicReplication int                 `json:"topic_replication"`
	RetentionMS      string              `json:"retention_ms"`
	RetentionBytes   string              `json:"retention_bytes"`
	Downstreams      []DownstreamRequest `json:"downstreams"`
	// 兼容旧单下游字段（导入 v1）。
	DstEngine    string `json:"dst_engine,omitempty"`
	DstTable     string `json:"dst_table,omitempty"`
	KeyTemplate  string `json:"key_template,omitempty"`
	EnableDelete bool   `json:"enable_delete,omitempty"`
}

func normalizeTopicCreate(partitions, replication int) (int, int) {
	if partitions < 1 {
		partitions = 1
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
		return nil, fmt.Errorf("SINK 服务还没准备好，请稍后再试")
	}
	return reg, nil
}

// Create validates and creates a SINK projection (+ optional downstreams).
func Create(ctx context.Context, req CreateRequest) error {
	manageMu.Lock()
	defer manageMu.Unlock()
	return create(ctx, req, app.SinkStatusRunning)
}

func legacyDownstreams(req CreateRequest) []DownstreamRequest {
	if len(req.Downstreams) > 0 {
		return req.Downstreams
	}
	if strings.TrimSpace(req.DstEngine) == "" {
		return nil
	}
	return []DownstreamRequest{{
		Name:             "default",
		DstEngine:        req.DstEngine,
		DstTable:         req.DstTable,
		Offset:           "earliest",
		KeyTemplate:      req.KeyTemplate,
		EnableDelete:     req.EnableDelete,
		TopicPartitions:  req.TopicPartitions,
		TopicReplication: req.TopicReplication,
		RetentionMS:      req.RetentionMS,
		RetentionBytes:   req.RetentionBytes,
	}}
}

// create 在 status=paused 时只落库与初始化位点，不启动 worker。
func create(ctx context.Context, req CreateRequest, status string) error {
	r, err := requireRegistry()
	if err != nil {
		return err
	}
	name := strings.ToLower(strings.TrimSpace(req.Name))
	srcName := strings.ToLower(strings.TrimSpace(req.SrcEngine))
	srcTopic := strings.TrimSpace(req.SrcTopic)
	sqlText := strings.TrimSpace(req.SQL)
	uniqueID := strings.TrimSpace(req.UniqueID)
	offsetSpec := strings.TrimSpace(req.Offset)
	if offsetSpec == "" {
		offsetSpec = "earliest"
	}
	if name == "" || srcName == "" || srcTopic == "" {
		return fmt.Errorf("任务名称、源引擎和源 Topic 都必须填写")
	}
	if sqlText == "" || uniqueID == "" {
		return fmt.Errorf("SQL 和唯一键（unique_id）都必须填写")
	}
	if strings.HasPrefix(srcTopic, "__") {
		return fmt.Errorf("不能使用 Kafka 内置 Topic（__ 开头）")
	}
	if req.BatchSize < 0 || req.BatchMS < 0 {
		return fmt.Errorf("批次大小（batch_size）和批次时间（batch_ms）必须大于 0")
	}

	srcEng, ok := r.Get(srcName)
	if !ok {
		return fmt.Errorf("找不到源引擎 %q", srcName)
	}
	srcKafka, ok := engine.AsKafkaAccess(srcEng)
	if !ok || srcEng.Type() != "kafka" {
		return fmt.Errorf("SINK 源引擎 %q 类型是 %q，必须是 kafka", srcName, srcEng.Type())
	}

	_, cols, err := compileSQL(sqlText)
	if err != nil {
		return err
	}
	if err := checkRequiredCols(cols, uniqueID); err != nil {
		return err
	}
	mode, abs, err := engine.ParseOffsetSpec(offsetSpec)
	if err != nil {
		return err
	}

	topicParts, topicRepl := normalizeTopicCreate(req.TopicPartitions, req.TopicReplication)
	retMS, retBytes, err := normalizeRetention(req.RetentionMS, req.RetentionBytes)
	if err != nil {
		return err
	}

	qctx, cancel := context.WithTimeout(ctx, kafkaOpTimeout)
	_, err = srcKafka.TopicPartitions(qctx, srcTopic)
	cancel()
	if err != nil {
		return fmt.Errorf("源 Topic %q 不可用：%w", srcTopic, err)
	}

	outTopic := app.SinkOutputTopic(name)
	qctx, cancel = context.WithTimeout(ctx, kafkaOpTimeout)
	err = srcKafka.EnsureTopic(qctx, outTopic, topicParts, topicRepl, retMS, retBytes)
	cancel()
	if err != nil {
		return fmt.Errorf("准备投射输出 Topic %q 失败：%w", outTopic, err)
	}

	downs := legacyDownstreams(req)
	seenDown := map[string]struct{}{}
	for i := range downs {
		dn := strings.ToLower(strings.TrimSpace(downs[i].Name))
		if dn == "" {
			dn = fmt.Sprintf("dst%d", i+1)
			downs[i].Name = dn
		}
		if _, ok := seenDown[dn]; ok {
			return fmt.Errorf("下游名称重复：%q", dn)
		}
		seenDown[dn] = struct{}{}
		if err := validateDownstreamRequest(ctx, r, cols, downs[i]); err != nil {
			return err
		}
	}

	cfg := app.SinkConfig{
		Name:             name,
		SrcDB:            srcName,
		SrcTopic:         srcTopic,
		SQLText:          sqlText,
		UniqueID:         uniqueID,
		Offset:           offsetSpec,
		BatchSize:        req.BatchSize,
		BatchMS:          req.BatchMS,
		TopicPartitions:  topicParts,
		TopicReplication: topicRepl,
		RetentionMS:      retMS,
		RetentionBytes:   retBytes,
		Status:           status,
	}
	if err := app.AddSink(ctx, cfg); err != nil {
		if errors.Is(err, app.ErrSinkExists) {
			return fmt.Errorf("SINK 任务 %q 已存在", name)
		}
		return err
	}
	if saved, err := app.GetSink(ctx, name); err == nil {
		cfg = saved
	}

	group := app.SinkConsumerGroup(name)
	qctx, cancel = context.WithTimeout(ctx, kafkaOpTimeout)
	parts, err := srcKafka.TopicPartitions(qctx, srcTopic)
	if err == nil {
		err = srcKafka.CommitGroupOffsets(qctx, group, srcTopic, parts, mode, abs)
	}
	cancel()
	if err != nil {
		_ = app.DeleteSink(ctx, name)
		return fmt.Errorf("初始化 SINK 消费位点失败：%w", err)
	}

	createdDowns := make([]app.SinkDownstream, 0, len(downs))
	for _, dreq := range downs {
		ds, err := addDownstreamLocked(ctx, r, cfg, dreq, status)
		if err != nil {
			_ = app.DeleteSink(ctx, name)
			return err
		}
		createdDowns = append(createdDowns, ds)
	}

	if cfg.Status == app.SinkStatusRunning {
		if err := StartProjectWorker(cfg); err != nil {
			_ = app.DeleteSink(ctx, name)
			return fmt.Errorf("start sink %q: %w", name, err)
		}
		for _, ds := range createdDowns {
			if ds.Status != app.SinkStatusRunning {
				continue
			}
			if err := StartDownstreamWorker(cfg, ds); err != nil {
				StopWorker(name)
				_ = app.DeleteSink(ctx, name)
				return fmt.Errorf("start sink downstream %q/%q: %w", name, ds.Name, err)
			}
		}
	}
	app.Logger.Info("sink created",
		zap.String("name", name), zap.String("status", cfg.Status), zap.String("src", srcName),
		zap.String("topic", srcTopic), zap.String("output", outTopic),
		zap.Int("downstreams", len(createdDowns)), zap.String("group", group),
		zap.String("offset", offsetSpec), zap.Int64("batch_size", cfg.BatchSize), zap.Int64("batch_ms", cfg.BatchMS))
	return nil
}

func validateDownstreamRequest(ctx context.Context, r *engine.Registry, cols []string, req DownstreamRequest) error {
	dstName := strings.ToLower(strings.TrimSpace(req.DstEngine))
	dstTable := strings.TrimSpace(req.DstTable)
	keyTmpl := strings.TrimSpace(req.KeyTemplate)
	if dstName == "" {
		return fmt.Errorf("请选择目标引擎")
	}
	dstEng, ok := r.Get(dstName)
	if !ok {
		return fmt.Errorf("找不到目标引擎 %q", dstName)
	}
	dstType := dstEng.Type()
	if !supportedDst(dstType) {
		return fmt.Errorf("不支持的 SINK 目标引擎 %q（类型：%q）", dstName, dstType)
	}
	t, err := resolveTarget(dstEng)
	if err != nil {
		return err
	}
	if needsTable(dstType) && dstTable == "" {
		return fmt.Errorf("目标类型 %q 必须填写目标表（表名/集合/索引/Topic/Exchange）", dstType)
	}
	if keyRequired(dstType) && keyTmpl == "" {
		return fmt.Errorf("目标类型 %q 必须填写 Key 模板", dstType)
	}
	if keyTmpl != "" && !keyAllowed(dstType) {
		return fmt.Errorf("目标类型 %q 不支持填写 Key 模板", dstType)
	}
	keyType, err := normalizeRedisKeyType(dstType, req.KeyType)
	if err != nil {
		return err
	}
	if _, err := normalizeRedisZSetMode(dstType, keyType, req.ZSetMode); err != nil {
		return err
	}
	if _, err := normalizeRedisListMode(dstType, keyType, req.ListMode); err != nil {
		return err
	}
	if req.EnableDelete && strings.EqualFold(keyType, "list") {
		return fmt.Errorf("redis list 下游不支持删除模式（Enable Delete）")
	}
	if t.kafka != nil && strings.HasPrefix(dstTable, "__") {
		return fmt.Errorf("不能使用 Kafka 内置 Topic（__ 开头）")
	}
	if t.kafka != nil {
		if _, _, err := normalizeRetention(req.RetentionMS, req.RetentionBytes); err != nil {
			return err
		}
	}
	offsetSpec := strings.TrimSpace(req.Offset)
	if offsetSpec == "" {
		offsetSpec = "earliest"
	}
	if _, _, err := engine.ParseOffsetSpec(offsetSpec); err != nil {
		return err
	}
	return validateTarget(ctx, t, dstTable, cols, keyTmpl, keyType)
}

func addDownstreamLocked(ctx context.Context, r *engine.Registry, sink app.SinkConfig, req DownstreamRequest, status string) (app.SinkDownstream, error) {
	name := strings.ToLower(strings.TrimSpace(req.Name))
	dstName := strings.ToLower(strings.TrimSpace(req.DstEngine))
	dstTable := strings.TrimSpace(req.DstTable)
	keyTmpl := strings.TrimSpace(req.KeyTemplate)
	offsetSpec := strings.TrimSpace(req.Offset)
	if offsetSpec == "" {
		offsetSpec = "earliest"
	}
	dstEng, ok := r.Get(dstName)
	if !ok {
		return app.SinkDownstream{}, fmt.Errorf("找不到目标引擎 %q", dstName)
	}
	dstType := dstEng.Type()
	t, err := resolveTarget(dstEng)
	if err != nil {
		return app.SinkDownstream{}, err
	}
	if !needsTable(dstType) {
		dstTable = ""
	}
	keyType, err := normalizeRedisKeyType(dstType, req.KeyType)
	if err != nil {
		return app.SinkDownstream{}, err
	}
	zsetMode, err := normalizeRedisZSetMode(dstType, keyType, req.ZSetMode)
	if err != nil {
		return app.SinkDownstream{}, err
	}
	listMode, err := normalizeRedisListMode(dstType, keyType, req.ListMode)
	if err != nil {
		return app.SinkDownstream{}, err
	}

	topicParts, topicRepl := 0, 0
	retMS, retBytes := "", ""
	if t.kafka != nil {
		topicParts, topicRepl = normalizeTopicCreate(req.TopicPartitions, req.TopicReplication)
		var errRet error
		retMS, retBytes, errRet = normalizeRetention(req.RetentionMS, req.RetentionBytes)
		if errRet != nil {
			return app.SinkDownstream{}, errRet
		}
		qctx, cancel := context.WithTimeout(ctx, kafkaOpTimeout)
		err = t.kafka.EnsureTopic(qctx, dstTable, topicParts, topicRepl, retMS, retBytes)
		cancel()
		if err != nil {
			return app.SinkDownstream{}, fmt.Errorf("准备目标 Topic %q 失败：%w", dstTable, err)
		}
	}

	mode, abs, err := engine.ParseOffsetSpec(offsetSpec)
	if err != nil {
		return app.SinkDownstream{}, err
	}
	srcEng, ok := r.Get(sink.SrcDB)
	if !ok {
		return app.SinkDownstream{}, fmt.Errorf("找不到源引擎 %q", sink.SrcDB)
	}
	srcKafka, ok := engine.AsKafkaAccess(srcEng)
	if !ok {
		return app.SinkDownstream{}, fmt.Errorf("源 Kafka %q 不可用", sink.SrcDB)
	}
	outTopic := app.SinkOutputTopic(sink.Name)
	group := app.SinkDownstreamConsumerGroup(sink.Name, name)
	qctx, cancel := context.WithTimeout(ctx, kafkaOpTimeout)
	parts, err := srcKafka.TopicPartitions(qctx, outTopic)
	if err == nil {
		err = srcKafka.CommitGroupOffsets(qctx, group, outTopic, parts, mode, abs)
	}
	cancel()
	if err != nil {
		return app.SinkDownstream{}, fmt.Errorf("初始化下游消费位点失败：%w", err)
	}

	ds := app.SinkDownstream{
		SinkName:         sink.Name,
		Name:             name,
		DstDB:            dstName,
		DstTable:         dstTable,
		Offset:           offsetSpec,
		KeyTemplate:      keyTmpl,
		KeyType:          keyType,
		ZSetMode:         zsetMode,
		ListMode:         listMode,
		EnableDelete:     req.EnableDelete,
		BatchSize:        sink.BatchSize, // 与投射共用 sink 级批次参数
		BatchMS:          sink.BatchMS,
		TopicPartitions:  topicParts,
		TopicReplication: topicRepl,
		RetentionMS:      retMS,
		RetentionBytes:   retBytes,
		Status:           status,
	}
	if err := app.AddSinkDownstream(ctx, ds); err != nil {
		if errors.Is(err, app.ErrSinkDownstreamExists) {
			return app.SinkDownstream{}, fmt.Errorf("下游 %q/%q 已存在", sink.Name, name)
		}
		return app.SinkDownstream{}, err
	}
	if saved, err := app.GetSinkDownstream(ctx, sink.Name, name); err == nil {
		ds = saved
	}
	return ds, nil
}

// AddDownstreamRequest adds a downstream to an existing SINK.
type AddDownstreamRequest struct {
	SinkName string `json:"sink_name"`
	DownstreamRequest
}

// AddDownstream hot-adds a downstream; if the sink is running, starts its writer immediately.
func AddDownstream(ctx context.Context, req AddDownstreamRequest) error {
	manageMu.Lock()
	defer manageMu.Unlock()

	sinkName := strings.ToLower(strings.TrimSpace(req.SinkName))
	if sinkName == "" {
		return fmt.Errorf("请填写 SINK 名称")
	}
	sink, err := app.GetSink(ctx, sinkName)
	if errors.Is(err, app.ErrSinkNotFound) {
		return fmt.Errorf("SINK 任务 %q 不存在", sinkName)
	}
	if err != nil {
		return err
	}
	r, err := requireRegistry()
	if err != nil {
		return err
	}
	_, cols, err := compileSQL(sink.SQLText)
	if err != nil {
		return err
	}
	if err := checkRequiredCols(cols, sink.UniqueID); err != nil {
		return err
	}
	dreq := req.DownstreamRequest
	if strings.TrimSpace(dreq.Name) == "" {
		return fmt.Errorf("请填写下游名称")
	}
	if err := validateDownstreamRequest(ctx, r, cols, dreq); err != nil {
		return err
	}
	// 下游与投射独立；自身默认 running 并立刻启动 worker。
	ds, err := addDownstreamLocked(ctx, r, sink, dreq, app.SinkStatusRunning)
	if err != nil {
		return err
	}
	if err := StartDownstreamWorker(sink, ds); err != nil {
		_ = app.DeleteSinkDownstream(ctx, sink.Name, ds.Name)
		return fmt.Errorf("start sink downstream %q/%q: %w", sink.Name, ds.Name, err)
	}
	app.Logger.Info("sink downstream added",
		zap.String("sink", sink.Name), zap.String("downstream", ds.Name),
		zap.String("dst", ds.DstDB), zap.String("table", ds.DstTable))
	return nil
}

// DropDownstreamRequest removes one downstream.
type DropDownstreamRequest struct {
	SinkName    string `json:"sink_name"`
	Name        string `json:"name"`
	DeleteGroup *bool  `json:"delete_group"`
}

// DropDownstream stops and deletes one downstream without touching the projection.
func DropDownstream(ctx context.Context, req DropDownstreamRequest) error {
	manageMu.Lock()
	defer manageMu.Unlock()

	sinkName := strings.ToLower(strings.TrimSpace(req.SinkName))
	name := strings.ToLower(strings.TrimSpace(req.Name))
	if sinkName == "" || name == "" {
		return fmt.Errorf("请填写 SINK 名称和下游名称")
	}
	if _, err := app.GetSinkDownstream(ctx, sinkName, name); errors.Is(err, app.ErrSinkDownstreamNotFound) {
		return fmt.Errorf("下游 %q/%q 不存在", sinkName, name)
	} else if err != nil {
		return err
	}
	StopDownstreamWorker(sinkName, name)
	deleteGroup := true
	if req.DeleteGroup != nil {
		deleteGroup = *req.DeleteGroup
	}
	if deleteGroup {
		sink, err := app.GetSink(ctx, sinkName)
		if err != nil {
			app.Logger.Warn("sink drop downstream resolve source",
				zap.String("sink", sinkName), zap.String("downstream", name), zap.Error(err))
		} else if err := deleteConsumerGroupOn(ctx, sink.SrcDB, app.SinkDownstreamConsumerGroup(sinkName, name)); err != nil {
			app.Logger.Warn("sink drop downstream delete consumer group",
				zap.String("sink", sinkName), zap.String("downstream", name), zap.Error(err))
		}
	}
	if err := app.DeleteSinkDownstream(ctx, sinkName, name); err != nil {
		return err
	}
	app.Logger.Info("sink downstream dropped", zap.String("sink", sinkName), zap.String("downstream", name))
	return nil
}

// DownstreamNameRequest identifies one downstream under a SINK.
type DownstreamNameRequest struct {
	SinkName string `json:"sink_name"`
	Name     string `json:"name"`
}

// PauseDownstream stops one downstream writer; projector and other downstreams are untouched.
func PauseDownstream(ctx context.Context, req DownstreamNameRequest) error {
	manageMu.Lock()
	defer manageMu.Unlock()

	sinkName := strings.ToLower(strings.TrimSpace(req.SinkName))
	name := strings.ToLower(strings.TrimSpace(req.Name))
	if sinkName == "" || name == "" {
		return fmt.Errorf("请填写 SINK 名称和下游名称")
	}
	ds, err := app.GetSinkDownstream(ctx, sinkName, name)
	if errors.Is(err, app.ErrSinkDownstreamNotFound) {
		return fmt.Errorf("下游 %q/%q 不存在", sinkName, name)
	}
	if err != nil {
		return err
	}
	if ds.Status == app.SinkStatusPaused && !DownstreamWorkerRunning(sinkName, name) {
		return nil
	}
	StopDownstreamWorker(sinkName, name)
	if err := app.UpdateSinkDownstreamStatus(ctx, sinkName, name, app.SinkStatusPaused); err != nil {
		return err
	}
	app.Logger.Info("sink downstream paused", zap.String("sink", sinkName), zap.String("downstream", name))
	return nil
}

// ResumeDownstream marks one downstream running and starts its writer (independent of projection).
func ResumeDownstream(ctx context.Context, req DownstreamNameRequest) error {
	manageMu.Lock()
	defer manageMu.Unlock()

	sinkName := strings.ToLower(strings.TrimSpace(req.SinkName))
	name := strings.ToLower(strings.TrimSpace(req.Name))
	if sinkName == "" || name == "" {
		return fmt.Errorf("请填写 SINK 名称和下游名称")
	}
	sink, err := app.GetSink(ctx, sinkName)
	if errors.Is(err, app.ErrSinkNotFound) {
		return fmt.Errorf("SINK 任务 %q 不存在", sinkName)
	}
	if err != nil {
		return err
	}
	ds, err := app.GetSinkDownstream(ctx, sinkName, name)
	if errors.Is(err, app.ErrSinkDownstreamNotFound) {
		return fmt.Errorf("下游 %q/%q 不存在", sinkName, name)
	}
	if err != nil {
		return err
	}
	if ds.Status != app.SinkStatusRunning {
		if err := app.UpdateSinkDownstreamStatus(ctx, sinkName, name, app.SinkStatusRunning); err != nil {
			return err
		}
		ds.Status = app.SinkStatusRunning
	}
	if DownstreamWorkerRunning(sinkName, name) {
		return nil
	}
	if err := StartDownstreamWorker(sink, ds); err != nil {
		_ = app.UpdateSinkDownstreamStatus(ctx, sinkName, name, app.SinkStatusPaused)
		return fmt.Errorf("start sink downstream %q/%q: %w", sinkName, name, err)
	}
	app.Logger.Info("sink downstream resumed", zap.String("sink", sinkName), zap.String("downstream", name))
	return nil
}

// UpdateSQLRequest updates a SINK mapping SQL (and optional unique_id).
type UpdateSQLRequest struct {
	Name     string `json:"name"`
	SQL      string `json:"sql"`
	UniqueID string `json:"unique_id"`
}

// UpdateSQL pauses workers, validates and persists the new SQL, then resumes if previously running.
func UpdateSQL(ctx context.Context, req UpdateSQLRequest) error {
	manageMu.Lock()
	defer manageMu.Unlock()

	name := strings.ToLower(strings.TrimSpace(req.Name))
	sqlText := strings.TrimSpace(req.SQL)
	if name == "" || sqlText == "" {
		return fmt.Errorf("请填写任务名称和 SQL")
	}

	cfg, err := app.GetSink(ctx, name)
	if errors.Is(err, app.ErrSinkNotFound) {
		return fmt.Errorf("SINK 任务 %q 不存在", name)
	}
	if err != nil {
		return err
	}

	uniqueID := strings.TrimSpace(req.UniqueID)
	if uniqueID == "" {
		uniqueID = cfg.UniqueID
	}

	r, err := requireRegistry()
	if err != nil {
		return err
	}
	_, cols, err := compileSQL(sqlText)
	if err != nil {
		return err
	}
	if err := checkRequiredCols(cols, uniqueID); err != nil {
		return err
	}
	downs, err := app.ListSinkDownstreams(ctx, name)
	if err != nil {
		return err
	}
	for _, ds := range downs {
		dstEng, ok := r.Get(ds.DstDB)
		if !ok {
			return fmt.Errorf("找不到目标引擎 %q", ds.DstDB)
		}
		t, err := resolveTarget(dstEng)
		if err != nil {
			return err
		}
		if err := validateTarget(ctx, t, ds.DstTable, cols, ds.KeyTemplate, ds.KeyType); err != nil {
			return fmt.Errorf("下游 %q 校验失败：%w", ds.Name, err)
		}
	}

	// 以元数据 status 为准：本已 paused 的只改 SQL，绝不自动 resume 投射。
	wasProjectRunning := cfg.Status == app.SinkStatusRunning
	// 同一把 manageMu 下停投射 + 全部下游 worker，避免新旧 SQL 列并发；
	// 下游 status 不改，写完后再按原 running 下游拉起。
	StopProjectWorker(name)
	stopAllDownstreamWorkers(name)
	if wasProjectRunning {
		if err := app.UpdateSinkStatus(ctx, name, app.SinkStatusPaused); err != nil {
			return err
		}
	}
	if err := app.UpdateSinkSQL(ctx, name, sqlText, uniqueID); err != nil {
		if wasProjectRunning {
			_ = resume(ctx, name, ResumeScopeProject)
		}
		_ = restartRunningDownstreams(ctx, name)
		return err
	}
	app.Logger.Info("sink sql updated",
		zap.String("name", name), zap.String("unique_id", uniqueID), zap.Bool("resume_project", wasProjectRunning))
	if wasProjectRunning {
		if err := resume(ctx, name, ResumeScopeProject); err != nil {
			_ = restartRunningDownstreams(ctx, name)
			return err
		}
	}
	return restartRunningDownstreams(ctx, name)
}

// stopAllDownstreamWorkers 停掉某 SINK 下全部下游 worker（不改 status）。调用方须持 manageMu。
func stopAllDownstreamWorkers(sinkName string) {
	sinkName = strings.ToLower(sinkName)
	mu.Lock()
	var keys []string
	prefix := "d:" + sinkName + "/"
	for k := range workers {
		if strings.HasPrefix(k, prefix) {
			keys = append(keys, k)
		}
	}
	mu.Unlock()
	for _, k := range keys {
		stopWorkerByKey(k)
	}
}

// restartRunningDownstreams 按元数据 status=running 重新拉起下游。调用方须持 manageMu。
func restartRunningDownstreams(ctx context.Context, sinkName string) error {
	cfg, err := app.GetSink(ctx, sinkName)
	if err != nil {
		return err
	}
	downs, err := app.ListSinkDownstreams(ctx, sinkName)
	if err != nil {
		return err
	}
	for _, d := range downs {
		if d.Status != app.SinkStatusRunning {
			continue
		}
		if DownstreamWorkerRunning(sinkName, d.Name) {
			continue
		}
		if err := StartDownstreamWorker(cfg, d); err != nil {
			return fmt.Errorf("restart sink downstream %q/%q: %w", sinkName, d.Name, err)
		}
	}
	return nil
}

// Pause / Resume 范围。
const (
	PauseScopeProject      = "project"     // 仅暂停投射
	PauseScopeAll          = "all"         // 暂停投射 + 全部下游
	ResumeScopeProject     = "project"     // 仅恢复投射
	ResumeScopeDownstreams = "downstreams" // 恢复全部下游（强制 running）
)

// Pause 按 scope 拆掉投射/下游 worker（任务退出），仅把元数据标为 paused。
func Pause(ctx context.Context, name, scope string) error {
	manageMu.Lock()
	defer manageMu.Unlock()
	return pause(ctx, name, scope)
}

func pause(ctx context.Context, name, scope string) error {
	name = strings.ToLower(strings.TrimSpace(name))
	scope = strings.ToLower(strings.TrimSpace(scope))
	if scope == "" {
		scope = PauseScopeProject
	}
	switch scope {
	case PauseScopeProject, PauseScopeAll:
	default:
		return fmt.Errorf("pause scope must be %q or %q", PauseScopeProject, PauseScopeAll)
	}
	cfg, err := app.GetSink(ctx, name)
	if errors.Is(err, app.ErrSinkNotFound) {
		return fmt.Errorf("SINK 任务 %q 不存在", name)
	}
	if err != nil {
		return err
	}
	if scope == PauseScopeProject {
		if cfg.Status == app.SinkStatusPaused && !ProjectWorkerRunning(name) {
			return nil
		}
		StopProjectWorker(name)
		return app.UpdateSinkStatus(ctx, name, app.SinkStatusPaused)
	}
	// all: 投射 + 下游
	StopWorker(name)
	downs, err := app.ListSinkDownstreams(ctx, name)
	if err != nil {
		return err
	}
	for _, d := range downs {
		_ = app.UpdateSinkDownstreamStatus(ctx, name, d.Name, app.SinkStatusPaused)
	}
	return app.UpdateSinkStatus(ctx, name, app.SinkStatusPaused)
}

// Resume 按 scope 恢复投射，或强制恢复全部下游。
func Resume(ctx context.Context, name, scope string) error {
	manageMu.Lock()
	defer manageMu.Unlock()
	return resume(ctx, name, scope)
}

func resume(ctx context.Context, name, scope string) error {
	name = strings.ToLower(strings.TrimSpace(name))
	scope = strings.ToLower(strings.TrimSpace(scope))
	if scope == "" {
		scope = ResumeScopeProject
	}
	switch scope {
	case ResumeScopeProject, ResumeScopeDownstreams:
	default:
		return fmt.Errorf("resume scope must be %q or %q", ResumeScopeProject, ResumeScopeDownstreams)
	}
	cfg, err := app.GetSink(ctx, name)
	if errors.Is(err, app.ErrSinkNotFound) {
		return fmt.Errorf("SINK 任务 %q 不存在", name)
	}
	if err != nil {
		return err
	}
	if scope == ResumeScopeProject {
		if cfg.Status != app.SinkStatusRunning {
			if err := app.UpdateSinkStatus(ctx, name, app.SinkStatusRunning); err != nil {
				return err
			}
			cfg.Status = app.SinkStatusRunning
		}
		if ProjectWorkerRunning(name) {
			return nil
		}
		if err := StartProjectWorker(cfg); err != nil {
			_ = app.UpdateSinkStatus(ctx, name, app.SinkStatusPaused)
			return fmt.Errorf("start sink %q: %w", name, err)
		}
		return nil
	}
	// downstreams: 强制全部下游 running 并启动（不改投射状态）
	downs, err := app.ListSinkDownstreams(ctx, name)
	if err != nil {
		return err
	}
	for _, d := range downs {
		if d.Status != app.SinkStatusRunning {
			if err := app.UpdateSinkDownstreamStatus(ctx, name, d.Name, app.SinkStatusRunning); err != nil {
				return err
			}
			d.Status = app.SinkStatusRunning
		}
		if DownstreamWorkerRunning(name, d.Name) {
			continue
		}
		if err := StartDownstreamWorker(cfg, d); err != nil {
			return fmt.Errorf("start sink downstream %q/%q: %w", name, d.Name, err)
		}
	}
	return nil
}

// Drop stops and deletes a SINK and all downstreams.
func Drop(ctx context.Context, name string, deleteGroup bool) error {
	manageMu.Lock()
	defer manageMu.Unlock()
	return drop(ctx, name, deleteGroup)
}

func drop(ctx context.Context, name string, deleteGroup bool) error {
	name = strings.ToLower(strings.TrimSpace(name))
	cfg, err := app.GetSink(ctx, name)
	if errors.Is(err, app.ErrSinkNotFound) {
		return fmt.Errorf("SINK 任务 %q 不存在", name)
	}
	if err != nil {
		return err
	}
	downs, err := app.ListSinkDownstreams(ctx, name)
	if err != nil {
		return err
	}
	// 先停投射 + 全部下游 worker，再清元数据（下游行随 DeleteSink 一起删）。
	StopWorker(name)
	if deleteGroup {
		if err := deleteConsumerGroupOn(ctx, cfg.SrcDB, app.SinkConsumerGroup(cfg.Name)); err != nil {
			app.Logger.Warn("sink drop delete project consumer group", zap.String("name", name), zap.Error(err))
		}
		for _, d := range downs {
			gid := app.SinkDownstreamConsumerGroup(d.SinkName, d.Name)
			if err := deleteConsumerGroupOn(ctx, cfg.SrcDB, gid); err != nil {
				app.Logger.Warn("sink drop delete downstream consumer group",
					zap.String("sink", name), zap.String("downstream", d.Name), zap.Error(err))
			}
		}
	}
	outTopic := app.SinkOutputTopic(cfg.Name)
	if err := deleteTopicOn(ctx, cfg.SrcDB, outTopic); err != nil {
		app.Logger.Warn("sink drop delete output topic",
			zap.String("name", name), zap.String("topic", outTopic), zap.Error(err))
	}
	if err := app.DeleteSink(ctx, name); err != nil {
		return err
	}
	app.Logger.Info("sink dropped",
		zap.String("name", name),
		zap.String("output_topic", outTopic),
		zap.Int("downstreams", len(downs)),
		zap.Bool("delete_group", deleteGroup))
	return nil
}

func deleteConsumerGroupOn(ctx context.Context, srcDB, groupID string) error {
	r, err := requireRegistry()
	if err != nil {
		return err
	}
	srcEng, ok := r.Get(srcDB)
	if !ok {
		return fmt.Errorf("source kafka %s not found", srcDB)
	}
	srcKafka, ok := engine.AsKafkaAccess(srcEng)
	if !ok {
		return fmt.Errorf("source kafka %s unavailable", srcDB)
	}
	var last error
	for attempt := 0; attempt < 8; attempt++ {
		qctx, cancel := context.WithTimeout(ctx, kafkaOpTimeout)
		last = srcKafka.DeleteConsumerGroupID(qctx, groupID)
		cancel()
		if last == nil {
			return nil
		}
		msg := strings.ToLower(last.Error())
		// 成员尚未完全离开时重试。
		if !strings.Contains(msg, "non empty") && !strings.Contains(msg, "not empty") {
			return last
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(time.Duration(attempt+1) * 500 * time.Millisecond):
		}
	}
	return last
}

func deleteTopicOn(ctx context.Context, srcDB, topic string) error {
	r, err := requireRegistry()
	if err != nil {
		return err
	}
	srcEng, ok := r.Get(srcDB)
	if !ok {
		return fmt.Errorf("source kafka %s not found", srcDB)
	}
	srcKafka, ok := engine.AsKafkaAccess(srcEng)
	if !ok {
		return fmt.Errorf("source kafka %s unavailable", srcDB)
	}
	qctx, cancel := context.WithTimeout(ctx, kafkaOpTimeout)
	defer cancel()
	return srcKafka.DeleteTopic(qctx, topic)
}

// ExportItem is one SINK definition for import/export JSON.
type ExportItem struct {
	CreateRequest
	Status string `json:"status,omitempty"`
}

// ExportBundle is the JSON document for SINK import/export.
type ExportBundle struct {
	Version int          `json:"version"`
	Sinks   []ExportItem `json:"sinks"`
}

// ImportResult summarizes one import attempt.
type ImportResult struct {
	Name    string `json:"name"`
	OK      bool   `json:"ok"`
	Skipped bool   `json:"skipped,omitempty"`
	Error   string `json:"error,omitempty"`
}

// Export returns all SINK definitions (version 2 with downstreams).
func Export(ctx context.Context) (ExportBundle, error) {
	cfgs, err := app.ListSinks(ctx)
	if err != nil {
		return ExportBundle{}, err
	}
	out := ExportBundle{Version: 2, Sinks: make([]ExportItem, 0, len(cfgs))}
	for _, c := range cfgs {
		parts, repl := normalizeTopicCreate(c.TopicPartitions, c.TopicReplication)
		downs, err := app.ListSinkDownstreams(ctx, c.Name)
		if err != nil {
			return ExportBundle{}, err
		}
		dreqs := make([]DownstreamRequest, 0, len(downs))
		for _, d := range downs {
			dp, dr := normalizeTopicCreate(d.TopicPartitions, d.TopicReplication)
			dreqs = append(dreqs, DownstreamRequest{
				Name:             d.Name,
				DstEngine:        d.DstDB,
				DstTable:         d.DstTable,
				Offset:           d.Offset,
				KeyTemplate:      d.KeyTemplate,
				KeyType:          d.KeyType,
				ZSetMode:         d.ZSetMode,
				ListMode:         d.ListMode,
				EnableDelete:     d.EnableDelete,
				TopicPartitions:  dp,
				TopicReplication: dr,
				RetentionMS:      d.RetentionMS,
				RetentionBytes:   d.RetentionBytes,
			})
		}
		out.Sinks = append(out.Sinks, ExportItem{
			CreateRequest: CreateRequest{
				Name:             c.Name,
				SrcEngine:        c.SrcDB,
				SrcTopic:         c.SrcTopic,
				SQL:              c.SQLText,
				UniqueID:         c.UniqueID,
				Offset:           c.Offset,
				BatchSize:        c.BatchSize,
				BatchMS:          c.BatchMS,
				TopicPartitions:  parts,
				TopicReplication: repl,
				RetentionMS:      c.RetentionMS,
				RetentionBytes:   c.RetentionBytes,
				Downstreams:      dreqs,
			},
			Status: c.Status,
		})
	}
	return out, nil
}

// Import creates SINKs from an export bundle (version 1 or 2).
func Import(ctx context.Context, bundle ExportBundle, overwrite bool) ([]ImportResult, error) {
	manageMu.Lock()
	defer manageMu.Unlock()

	if bundle.Version != 0 && bundle.Version != 1 && bundle.Version != 2 {
		return nil, fmt.Errorf("不支持的导出文件版本：%d", bundle.Version)
	}
	if len(bundle.Sinks) == 0 {
		return nil, fmt.Errorf("导入内容里没有任何 SINK 任务")
	}
	results := make([]ImportResult, 0, len(bundle.Sinks))
	for _, item := range bundle.Sinks {
		name := strings.ToLower(strings.TrimSpace(item.Name))
		res := ImportResult{Name: name}
		if name == "" {
			res.Error = "name required"
			results = append(results, res)
			continue
		}
		_, err := app.GetSink(ctx, name)
		exists := err == nil
		if err != nil && !errors.Is(err, app.ErrSinkNotFound) {
			res.Error = err.Error()
			results = append(results, res)
			continue
		}
		if exists {
			if !overwrite {
				res.OK = true
				res.Skipped = true
				results = append(results, res)
				continue
			}
			if err := drop(ctx, name, true); err != nil {
				res.Error = "overwrite drop: " + err.Error()
				results = append(results, res)
				continue
			}
		}
		req := item.CreateRequest
		req.Name = name
		status := app.SinkStatusRunning
		if strings.EqualFold(strings.TrimSpace(item.Status), app.SinkStatusPaused) {
			status = app.SinkStatusPaused
		}
		if err := create(ctx, req, status); err != nil {
			res.Error = err.Error()
			results = append(results, res)
			continue
		}
		res.OK = true
		results = append(results, res)
	}
	return results, nil
}

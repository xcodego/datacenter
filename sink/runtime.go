package sink

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"time"

	"datacenter/app"
	"datacenter/engine"

	"github.com/segmentio/kafka-go"
	"go.uber.org/zap"
)

const (
	maxFailStreak = 8
	// 单次运行超过该时长视为健康，重置失败计数与退避。
	healthyRun = time.Minute
)

type worker struct {
	key      string
	cancel   context.CancelFunc
	stopping chan struct{}
	stopOnce sync.Once
	done     chan struct{}
}

func (w *worker) requestStop() {
	w.stopOnce.Do(func() { close(w.stopping) })
}

func projectKey(name string) string {
	return "p:" + strings.ToLower(name)
}

func downstreamKey(sinkName, name string) string {
	return "d:" + strings.ToLower(sinkName) + "/" + strings.ToLower(name)
}

var (
	mu         sync.Mutex
	workers    = map[string]*worker{}
	rootCtx    context.Context
	rootCancel context.CancelFunc
	reg        *engine.Registry
)

// StartRuntime loads running SINKs / downstreams and starts workers.
// Worker 挂在 signal ctx 上；进程退出仅靠 ctx 取消 + main 的 app.WaitWorkers。
func StartRuntime(ctx context.Context, registry *engine.Registry) {
	mu.Lock()
	if rootCancel != nil {
		rootCancel()
		rootCancel = nil
	}
	rootCtx = ctx
	reg = registry
	mu.Unlock()

	list, err := app.ListSinks(ctx)
	if err != nil {
		app.Logger.Error("list sinks on start", zap.Error(err))
		return
	}
	for _, cfg := range list {
		if cfg.Status != app.SinkStatusRunning {
			continue
		}
		if err := StartProjectWorker(cfg); err != nil {
			app.Logger.Error("start sink project worker", zap.String("name", cfg.Name), zap.Error(err))
		}
	}
	downs, err := app.ListAllSinkDownstreams(ctx)
	if err != nil {
		app.Logger.Error("list sink downstreams on start", zap.Error(err))
		return
	}
	sinkByName := map[string]app.SinkConfig{}
	for _, cfg := range list {
		sinkByName[cfg.Name] = cfg
	}
	for _, ds := range downs {
		if ds.Status != app.SinkStatusRunning {
			continue
		}
		sink, ok := sinkByName[ds.SinkName]
		if !ok {
			continue
		}
		// 下游与投射独立：只要下游自身 running 就启动。
		if err := StartDownstreamWorker(sink, ds); err != nil {
			app.Logger.Error("start sink downstream worker",
				zap.String("sink", ds.SinkName), zap.String("downstream", ds.Name), zap.Error(err))
		}
	}
}

// ProjectWorkerRunning reports whether the projection worker is registered.
func ProjectWorkerRunning(name string) bool {
	mu.Lock()
	defer mu.Unlock()
	_, ok := workers[projectKey(name)]
	return ok
}

// DownstreamWorkerRunning reports whether a downstream writer worker is registered.
func DownstreamWorkerRunning(sinkName, name string) bool {
	mu.Lock()
	defer mu.Unlock()
	_, ok := workers[downstreamKey(sinkName, name)]
	return ok
}

// WorkerRunning reports whether the projection worker is registered (兼容旧调用).
func WorkerRunning(name string) bool {
	return ProjectWorkerRunning(name)
}

func ensureRootCtx() {
	if rootCtx == nil {
		rootCtx, rootCancel = context.WithCancel(context.Background())
	}
}

func startWorkerLocked(key string, run func(context.Context, *worker)) {
	ensureRootCtx()
	if old, ok := workers[key]; ok {
		delete(workers, key)
		mu.Unlock()
		stopWorkerLocked(old)
		mu.Lock()
	}
	ctx, cancel := context.WithCancel(rootCtx)
	w := &worker{
		key:      key,
		cancel:   cancel,
		stopping: make(chan struct{}),
		done:     make(chan struct{}),
	}
	workers[key] = w
	app.AddWorker()
	go func() {
		defer app.DoneWorker()
		run(ctx, w)
	}()
}

// StartProjectWorker starts or replaces the projection worker for a SINK.
func StartProjectWorker(cfg app.SinkConfig) error {
	cfg.Name = strings.ToLower(cfg.Name)
	mu.Lock()
	defer mu.Unlock()
	startWorkerLocked(projectKey(cfg.Name), func(ctx context.Context, w *worker) {
		runProjectWorker(ctx, w, cfg.Name)
	})
	return nil
}

// StartDownstreamWorker starts or replaces one downstream writer worker.
func StartDownstreamWorker(sink app.SinkConfig, ds app.SinkDownstream) error {
	sink.Name = strings.ToLower(sink.Name)
	ds.SinkName = strings.ToLower(ds.SinkName)
	ds.Name = strings.ToLower(ds.Name)
	mu.Lock()
	defer mu.Unlock()
	startWorkerLocked(downstreamKey(sink.Name, ds.Name), func(ctx context.Context, w *worker) {
		runDownstreamWorker(ctx, w, sink.Name, ds.Name)
	})
	return nil
}

// StopProjectWorker stops the projection worker.
func StopProjectWorker(name string) {
	stopWorkerByKey(projectKey(name))
}

// StopDownstreamWorker stops one downstream writer.
func StopDownstreamWorker(sinkName, name string) {
	stopWorkerByKey(downstreamKey(sinkName, name))
}

// StopWorker stops projection + all downstream workers for a SINK.
func StopWorker(name string) {
	name = strings.ToLower(name)
	mu.Lock()
	keys := make([]string, 0)
	prefix := "d:" + name + "/"
	for k := range workers {
		if k == projectKey(name) || strings.HasPrefix(k, prefix) {
			keys = append(keys, k)
		}
	}
	mu.Unlock()
	for _, k := range keys {
		stopWorkerByKey(k)
	}
}

func stopWorkerByKey(key string) {
	mu.Lock()
	w, ok := workers[key]
	if ok {
		delete(workers, key)
	}
	mu.Unlock()
	if !ok {
		return
	}
	stopWorkerLocked(w)
}

// stopWorkerLocked 立刻拆掉 worker（Pause/Drop：删任务、留元数据），不等软排空。
func stopWorkerLocked(w *worker) {
	w.requestStop()
	w.cancel()
	<-w.done
}

func runProjectWorker(ctx context.Context, w *worker, name string) {
	defer close(w.done)
	defer w.cancel()
	backoff := time.Second
	fails := 0
	for {
		if shouldStop(ctx, w.stopping) {
			return
		}
		cfg, err := app.GetSink(context.WithoutCancel(ctx), name)
		if err != nil {
			if shouldStop(ctx, w.stopping) {
				return
			}
			app.Logger.Warn("sink reload config", zap.String("name", name), zap.Error(err))
			if !sleep(ctx, w.stopping, backoff) {
				return
			}
			backoff = nextBackoff(backoff)
			continue
		}
		if cfg.Status != app.SinkStatusRunning {
			return
		}
		started := time.Now()
		err = runProjectOnce(ctx, w.stopping, cfg)
		if shouldStop(ctx, w.stopping) {
			return
		}
		if time.Since(started) >= healthyRun {
			fails = 0
			backoff = time.Second
		}
		fails++
		app.Logger.Warn("sink project worker stopped, will retry", zap.String("name", cfg.Name), zap.Error(err), zap.Int("fails", fails))
		if fails >= maxFailStreak {
			app.Logger.Error("sink auto pause after repeated failures", zap.String("name", cfg.Name), zap.Error(err))
			_ = app.UpdateSinkStatus(context.WithoutCancel(ctx), cfg.Name, app.SinkStatusPaused)
			// 只停投射；下游可继续消费 sink.output。不能 StopWorker(自己) 以免等自己 done 死锁。
			mu.Lock()
			if workers[w.key] == w {
				delete(workers, w.key)
			}
			mu.Unlock()
			return
		}
		if !sleep(ctx, w.stopping, backoff) {
			return
		}
		backoff = nextBackoff(backoff)
	}
}

func runDownstreamWorker(ctx context.Context, w *worker, sinkName, dsName string) {
	defer close(w.done)
	defer w.cancel()
	backoff := time.Second
	fails := 0
	for {
		if shouldStop(ctx, w.stopping) {
			return
		}
		sink, err := app.GetSink(context.WithoutCancel(ctx), sinkName)
		if err != nil {
			if shouldStop(ctx, w.stopping) {
				return
			}
			app.Logger.Warn("sink downstream reload sink", zap.String("sink", sinkName), zap.String("downstream", dsName), zap.Error(err))
			if !sleep(ctx, w.stopping, backoff) {
				return
			}
			backoff = nextBackoff(backoff)
			continue
		}
		ds, err := app.GetSinkDownstream(context.WithoutCancel(ctx), sinkName, dsName)
		if err != nil {
			if shouldStop(ctx, w.stopping) {
				return
			}
			app.Logger.Warn("sink downstream reload config", zap.String("sink", sinkName), zap.String("downstream", dsName), zap.Error(err))
			if !sleep(ctx, w.stopping, backoff) {
				return
			}
			backoff = nextBackoff(backoff)
			continue
		}
		if ds.Status != app.SinkStatusRunning {
			return
		}
		started := time.Now()
		err = runDownstreamOnce(ctx, w.stopping, sink, ds)
		if shouldStop(ctx, w.stopping) {
			return
		}
		if time.Since(started) >= healthyRun {
			fails = 0
			backoff = time.Second
		}
		fails++
		app.Logger.Warn("sink downstream worker stopped, will retry",
			zap.String("sink", sinkName), zap.String("downstream", dsName), zap.Error(err), zap.Int("fails", fails))
		if fails >= maxFailStreak {
			app.Logger.Error("sink downstream auto pause after repeated failures",
				zap.String("sink", sinkName), zap.String("downstream", dsName), zap.Error(err))
			_ = app.UpdateSinkDownstreamStatus(context.WithoutCancel(ctx), sinkName, dsName, app.SinkStatusPaused)
			mu.Lock()
			if workers[w.key] == w {
				delete(workers, w.key)
			}
			mu.Unlock()
			return
		}
		if !sleep(ctx, w.stopping, backoff) {
			return
		}
		backoff = nextBackoff(backoff)
	}
}

// runProjectOnce 消费源 topic，jsonsql 投射后写入 sink.output.<name>。
func runProjectOnce(ctx context.Context, stopping <-chan struct{}, cfg app.SinkConfig) error {
	mu.Lock()
	r := reg
	mu.Unlock()
	if r == nil {
		return fmt.Errorf("sink registry not ready")
	}
	srcEng, ok := r.Get(cfg.SrcDB)
	if !ok {
		return fmt.Errorf("source engine %s not found", cfg.SrcDB)
	}
	src, ok := engine.AsKafkaAccess(srcEng)
	if !ok {
		return fmt.Errorf("source engine %s is not kafka", cfg.SrcDB)
	}
	plan, _, err := compileSQL(cfg.SQLText)
	if err != nil {
		return err
	}

	outTopic := app.SinkOutputTopic(cfg.Name)
	parts, repl := normalizeTopicCreate(cfg.TopicPartitions, cfg.TopicReplication)
	if err := src.EnsureTopic(ctx, outTopic, parts, repl, cfg.RetentionMS, cfg.RetentionBytes); err != nil {
		return fmt.Errorf("ensure output topic %q: %w", outTopic, err)
	}
	kw := newKafkaWriter(src, outTopic)

	reader := kafka.NewReader(kafka.ReaderConfig{
		Brokers:           src.KafkaBrokers(),
		GroupID:           app.SinkConsumerGroup(cfg.Name),
		Topic:             cfg.SrcTopic,
		Dialer:            src.KafkaDialer(),
		MinBytes:          1,
		MaxBytes:          32e6,
		MaxWait:           200 * time.Millisecond,
		QueueCapacity:     8192,
		CommitInterval:    time.Second,
		StartOffset:       kafka.FirstOffset,
		HeartbeatInterval: 3 * time.Second,
		SessionTimeout:    10 * time.Second,
		RebalanceTimeout:  10 * time.Second,
	})
	defer func() {
		if err := kw.Close(); err != nil {
			app.Logger.Warn("sink project kafka writer close", zap.String("name", cfg.Name), zap.Error(err))
		}
		// 必须等 reader 真正离开消费组，否则随后 DeleteGroups 会报 Non Empty Group。
		if err := reader.Close(); err != nil {
			app.Logger.Warn("sink project kafka reader close", zap.String("name", cfg.Name), zap.Error(err))
		}
	}()

	batchSize := cfg.BatchSize
	if batchSize < 1 {
		batchSize = 5000
	}
	batchWait := time.Duration(cfg.BatchMS) * time.Millisecond
	if batchWait < time.Millisecond {
		batchWait = 1000 * time.Millisecond
	}
	uniqueIDs := parseUniqueIDs(cfg.UniqueID)

	projectSlice := func(msgs []kafka.Message) ([]kafka.Message, error) {
		out := make([]kafka.Message, 0, len(msgs))
		for _, m := range msgs {
			in, err := buildInput(m)
			if err != nil {
				return nil, fmt.Errorf("build input (partition %d offset %d): %w", m.Partition, m.Offset, err)
			}
			res, err := plan.Run(in)
			if err != nil {
				return nil, fmt.Errorf("jsonsql (partition %d offset %d): %w", m.Partition, m.Offset, err)
			}
			parsed, err := parseJSONRows(res)
			if err != nil {
				return nil, err
			}
			for _, r := range parsed {
				val, err := json.Marshal(r)
				if err != nil {
					return nil, err
				}
				msg := kafka.Message{Value: val}
				if k := uniqueKey(r, uniqueIDs); k != "" {
					msg.Key = []byte(k)
				}
				out = append(out, msg)
			}
		}
		return out, nil
	}

	var (
		buf      []kafka.Message
		deadline time.Time
		failWait time.Duration
	)
	flush := func() error {
		if len(buf) == 0 {
			return nil
		}
		var (
			outMsgs []kafka.Message
			err     error
		)
		const projWorkers = 4
		if len(buf) < 64 {
			outMsgs, err = projectSlice(buf)
			if err != nil {
				return err
			}
		} else {
			segs := make([][]kafka.Message, projWorkers)
			errs := make([]error, projWorkers)
			chunk := (len(buf) + projWorkers - 1) / projWorkers
			var wg sync.WaitGroup
			for w := 0; w < projWorkers; w++ {
				start := w * chunk
				if start >= len(buf) {
					break
				}
				end := start + chunk
				if end > len(buf) {
					end = len(buf)
				}
				wg.Add(1)
				go func(idx, s, e int) {
					defer wg.Done()
					segs[idx], errs[idx] = projectSlice(buf[s:e])
				}(w, start, end)
			}
			wg.Wait()
			total := 0
			for i := range segs {
				if errs[i] != nil {
					return errs[i]
				}
				total += len(segs[i])
			}
			outMsgs = make([]kafka.Message, 0, total)
			for _, seg := range segs {
				outMsgs = append(outMsgs, seg...)
			}
		}
		if len(outMsgs) > 0 {
			if err := writeRetry(ctx, stopping, cfg.Name, "kafka", "project", outTopic, func(actx context.Context) error {
				return kw.WriteMessages(actx, outMsgs...)
			}); err != nil {
				return err
			}
		}
		commitMsgs := latestPerPartition(buf)
		cctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), time.Second)
		err = reader.CommitMessages(cctx, commitMsgs...)
		cancel()
		if err != nil {
			return fmt.Errorf("commit: %w", err)
		}
		buf = buf[:0]
		failWait = 0
		return nil
	}

	return consumeLoop(ctx, stopping, reader, cfg.Name, batchSize, batchWait, &buf, &deadline, &failWait, flush)
}

// runDownstreamOnce 消费 sink.output.<sink>，写入目标引擎。
func runDownstreamOnce(ctx context.Context, stopping <-chan struct{}, sink app.SinkConfig, ds app.SinkDownstream) error {
	mu.Lock()
	r := reg
	mu.Unlock()
	if r == nil {
		return fmt.Errorf("sink registry not ready")
	}
	srcEng, ok := r.Get(sink.SrcDB)
	if !ok {
		return fmt.Errorf("source engine %s not found", sink.SrcDB)
	}
	src, ok := engine.AsKafkaAccess(srcEng)
	if !ok {
		return fmt.Errorf("source engine %s is not kafka", sink.SrcDB)
	}
	dstEng, ok := r.Get(ds.DstDB)
	if !ok {
		return fmt.Errorf("destination engine %s not found", ds.DstDB)
	}
	t, err := resolveTarget(dstEng)
	if err != nil {
		return err
	}
	_, cols, err := compileSQL(sink.SQLText)
	if err != nil {
		return err
	}
	wcfg := writerCfgFrom(sink, ds)
	if t.sql != nil && strings.TrimSpace(ds.DstTable) != "" {
		colTypes, errCT := sqlTableColumnTypes(ctx, t, ds.DstTable)
		if errCT != nil {
			return fmt.Errorf("load sql column types: %w", errCT)
		}
		wcfg.ColTypes = colTypes
		arCols, errAR := loadTiDBAutoRandomCols(ctx, t, ds.DstTable)
		if errAR != nil {
			return fmt.Errorf("load tidb auto_random columns: %w", errAR)
		}
		wcfg.AutoRandomCols = arCols
	}

	var kw *kafka.Writer
	if t.kafka != nil {
		parts, repl := normalizeTopicCreate(ds.TopicPartitions, ds.TopicReplication)
		if err := t.kafka.EnsureTopic(ctx, ds.DstTable, parts, repl, ds.RetentionMS, ds.RetentionBytes); err != nil {
			return fmt.Errorf("ensure destination topic %q: %w", ds.DstTable, err)
		}
		kw = newKafkaWriter(t.kafka, ds.DstTable)
	}
	var rp *rabbitPublisher
	if t.rabbit != nil {
		rp = newRabbitPublisher(t.rabbit)
	}

	outTopic := app.SinkOutputTopic(sink.Name)
	reader := kafka.NewReader(kafka.ReaderConfig{
		Brokers:           src.KafkaBrokers(),
		GroupID:           app.SinkDownstreamConsumerGroup(sink.Name, ds.Name),
		Topic:             outTopic,
		Dialer:            src.KafkaDialer(),
		MinBytes:          1,
		MaxBytes:          32e6,
		MaxWait:           200 * time.Millisecond,
		QueueCapacity:     8192,
		CommitInterval:    time.Second,
		StartOffset:       kafka.FirstOffset,
		HeartbeatInterval: 3 * time.Second,
		SessionTimeout:    10 * time.Second,
		RebalanceTimeout:  10 * time.Second,
	})
	defer func() {
		if kw != nil {
			if err := kw.Close(); err != nil {
				app.Logger.Warn("sink downstream kafka writer close",
					zap.String("sink", sink.Name), zap.String("downstream", ds.Name), zap.Error(err))
			}
		}
		if rp != nil {
			rp.Close()
		}
		// 必须等 reader 真正离开消费组，否则随后 DeleteGroups 会报 Non Empty Group。
		if err := reader.Close(); err != nil {
			app.Logger.Warn("sink downstream kafka reader close",
				zap.String("sink", sink.Name), zap.String("downstream", ds.Name), zap.Error(err))
		}
	}()

	// 下游与投射共用 sink 级 batch_size / batch_ms。
	batchSize := sink.BatchSize
	if batchSize < 1 {
		batchSize = 5000
	}
	batchWait := time.Duration(sink.BatchMS) * time.Millisecond
	if batchWait < time.Millisecond {
		batchWait = 1000 * time.Millisecond
	}

	var (
		buf      []kafka.Message
		deadline time.Time
		failWait time.Duration
	)
	flush := func() error {
		if len(buf) == 0 {
			return nil
		}
		rows := make([]row, 0, len(buf))
		for _, m := range buf {
			parsed, err := parseProjectedMessage(m)
			if err != nil {
				return fmt.Errorf("parse projected (partition %d offset %d): %w", m.Partition, m.Offset, err)
			}
			rows = append(rows, parsed...)
		}
		if err := writeBatch(ctx, stopping, wcfg, t, cols, rows, kw, rp); err != nil {
			return err
		}
		commitMsgs := latestPerPartition(buf)
		cctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), time.Second)
		err := reader.CommitMessages(cctx, commitMsgs...)
		cancel()
		if err != nil {
			return fmt.Errorf("commit: %w", err)
		}
		buf = buf[:0]
		failWait = 0
		return nil
	}

	return consumeLoop(ctx, stopping, reader, wcfg.Name, batchSize, batchWait, &buf, &deadline, &failWait, flush)
}

func consumeLoop(
	ctx context.Context,
	stopping <-chan struct{},
	reader *kafka.Reader,
	name string,
	batchSize int64,
	batchWait time.Duration,
	buf *[]kafka.Message,
	deadline *time.Time,
	failWait *time.Duration,
	flush func() error,
) error {
	for {
		if shouldStop(ctx, stopping) {
			// 已读未写缓冲直接丢弃，重启靠重放；在途 write 由 writeRetry 自行等完。
			return nil
		}
		readCtx, cancel := eventWait(ctx, stopping)
		if len(*buf) > 0 {
			var dcancel context.CancelFunc
			readCtx, dcancel = context.WithDeadline(readCtx, *deadline)
			prev := cancel
			cancel = func() { dcancel(); prev() }
		}
		msg, err := reader.FetchMessage(readCtx)
		cancel()
		if err != nil {
			if shouldStop(ctx, stopping) {
				return nil
			}
			if len(*buf) > 0 && errors.Is(err, context.DeadlineExceeded) {
				if err := flush(); err != nil {
					return err
				}
				continue
			}
			if *failWait == 0 {
				*failWait = time.Second
			}
			app.Logger.Warn("sink fetch failed", zap.String("name", name), zap.Error(err))
			if !sleep(ctx, stopping, *failWait) {
				return nil
			}
			*failWait = nextBackoff(*failWait)
			continue
		}
		*failWait = 0
		if len(*buf) == 0 {
			*deadline = time.Now().Add(batchWait)
		}
		*buf = append(*buf, msg)
		if int64(len(*buf)) >= batchSize || !time.Now().Before(*deadline) {
			if err := flush(); err != nil {
				return err
			}
		}
	}
}

// parseProjectedMessage 解析投射 topic 中的整行 JSON（object 或 array）。
func parseProjectedMessage(msg kafka.Message) ([]row, error) {
	return parseJSONRows(msg.Value)
}

// latestPerPartition 从批次消息中提取每个 partition offset 最大的消息，减少 CommitMessages 开销。
func latestPerPartition(msgs []kafka.Message) []kafka.Message {
	if len(msgs) <= 1 {
		return msgs
	}
	latest := make(map[int]kafka.Message, 4)
	for _, m := range msgs {
		if cur, ok := latest[m.Partition]; !ok || m.Offset > cur.Offset {
			latest[m.Partition] = m
		}
	}
	out := make([]kafka.Message, 0, len(latest))
	for _, m := range latest {
		out = append(out, m)
	}
	return out
}

// buildInput 构造 jsonsql 输入：value 为 object 时直接尾部拼接 _key/_partition/_offset/_topic，
// 避免每条消息反序列化再序列化 map；否则原文放在 _value。
func buildInput(msg kafka.Message) ([]byte, error) {
	val := bytes.TrimSpace(msg.Value)
	if len(val) >= 2 && val[0] == '{' && val[len(val)-1] == '}' {
		inner := bytes.TrimSpace(val[1 : len(val)-1])
		keyJSON, err := json.Marshal(string(msg.Key))
		if err != nil {
			return nil, err
		}
		topicJSON, err := json.Marshal(msg.Topic)
		if err != nil {
			return nil, err
		}
		var b bytes.Buffer
		b.Grow(len(val) + len(keyJSON) + len(topicJSON) + 64)
		b.WriteByte('{')
		if len(inner) > 0 {
			b.Write(inner)
			b.WriteByte(',')
		}
		b.WriteString(`"_key":`)
		b.Write(keyJSON)
		b.WriteString(`,"_partition":`)
		b.WriteString(strconv.Itoa(msg.Partition))
		b.WriteString(`,"_offset":`)
		b.WriteString(strconv.FormatInt(msg.Offset, 10))
		b.WriteString(`,"_topic":`)
		b.Write(topicJSON)
		b.WriteByte('}')
		return b.Bytes(), nil
	}
	meta := map[string]any{
		"_key":       string(msg.Key),
		"_partition": msg.Partition,
		"_offset":    msg.Offset,
		"_topic":     msg.Topic,
		"_value":     string(msg.Value),
	}
	return json.Marshal(meta)
}

func newKafkaWriter(dst engine.KafkaAccess, topic string) *kafka.Writer {
	return &kafka.Writer{
		Addr:         kafka.TCP(dst.KafkaBrokers()...),
		Topic:        topic,
		Transport:    dst.KafkaTransport(),
		Balancer:     &kafka.Hash{},
		RequiredAcks: kafka.RequireOne,
		Compression:  kafka.Snappy,
		BatchSize:    5000,
		BatchBytes:   8 << 20,
		BatchTimeout: 20 * time.Millisecond,
		Async:        false,
	}
}

// renderKey 渲染 key 模板：{.field} / {.a.b} 取行字段，其它字符（含外层 {} 如 user:{{.id}}）原样保留。
func renderKey(tmpl string, r row) string {
	if tmpl == "" {
		return ""
	}
	var b strings.Builder
	b.Grow(len(tmpl) + 16)
	for i := 0; i < len(tmpl); {
		if tmpl[i] != '{' || i+1 >= len(tmpl) || tmpl[i+1] != '.' {
			b.WriteByte(tmpl[i])
			i++
			continue
		}
		j := strings.IndexByte(tmpl[i+2:], '}')
		if j < 0 {
			b.WriteString(tmpl[i:])
			break
		}
		j += i + 2
		if v := rowField(r, tmpl[i+2:j]); v != nil {
			b.WriteString(scalarString(v))
		}
		i = j + 1
	}
	return b.String()
}

// rowField 先按完整列名取值（列别名可能含点），再按路径逐级取。
func rowField(r row, path string) any {
	if r == nil || path == "" {
		return nil
	}
	if v, ok := r[path]; ok {
		return v
	}
	cur := any(map[string]any(r))
	for _, p := range strings.Split(path, ".") {
		m, ok := cur.(map[string]any)
		if !ok {
			return nil
		}
		cur, ok = m[p]
		if !ok {
			return nil
		}
	}
	return cur
}

func shouldStop(ctx context.Context, stopping <-chan struct{}) bool {
	select {
	case <-stopping:
		return true
	default:
	}
	return ctx.Err() != nil
}

func sleep(ctx context.Context, stopping <-chan struct{}, d time.Duration) bool {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-stopping:
		return false
	case <-ctx.Done():
		return false
	case <-t.C:
		return true
	}
}

func nextBackoff(d time.Duration) time.Duration {
	d *= 2
	if d > 30*time.Second {
		return 30 * time.Second
	}
	return d
}

func eventWait(ctx context.Context, stopping <-chan struct{}) (context.Context, context.CancelFunc) {
	evCtx, cancel := context.WithCancel(ctx)
	if stopping == nil {
		return evCtx, cancel
	}
	select {
	case <-stopping:
		cancel()
		return evCtx, cancel
	default:
	}
	go func() {
		select {
		case <-stopping:
			cancel()
		case <-evCtx.Done():
		}
	}()
	return evCtx, cancel
}

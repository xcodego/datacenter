package cdc

import (
	"context"
	"encoding/json"
	"fmt"
	"hash/fnv"
	"strings"
	"sync"
	"time"

	"datacenter/app"
	"datacenter/engine"

	"github.com/segmentio/kafka-go"
	"go.uber.org/zap"
)

const drainTimeout = 30 * time.Second

type worker struct {
	cfg      app.CDCConfig
	cancel   context.CancelFunc
	stopping chan struct{}
	stopOnce sync.Once
	done     chan struct{}
}

func (w *worker) requestStop() {
	w.stopOnce.Do(func() { close(w.stopping) })
}

var (
	mu         sync.Mutex
	workers    = map[string]*worker{}
	rootCtx    context.Context
	rootCancel context.CancelFunc
	reg        *engine.Registry
)

// StartRuntime loads running CDCs and starts workers.
func StartRuntime(ctx context.Context, registry *engine.Registry) {
	mu.Lock()
	if rootCancel != nil {
		rootCancel()
		rootCancel = nil
	}
	rootCtx = ctx
	reg = registry
	mu.Unlock()

	list, err := app.ListCDCs(ctx)
	if err != nil {
		app.Logger.Error("list cdcs on start", zap.Error(err))
		return
	}
	for _, cfg := range list {
		if cfg.Status != app.CDCStatusRunning {
			continue
		}
		if err := StartWorker(cfg); err != nil {
			app.Logger.Error("start cdc worker", zap.String("name", cfg.Name), zap.Error(err))
		}
	}
}

// StopRuntime gracefully stops all CDC workers.
func StopRuntime() {
	mu.Lock()
	names := make([]string, 0, len(workers))
	for name := range workers {
		names = append(names, name)
	}
	cancel := rootCancel
	rootCancel = nil
	mu.Unlock()
	for _, name := range names {
		StopWorker(name)
	}
	if cancel != nil {
		cancel()
	}
}

// WorkerRunning reports whether a worker goroutine is registered.
func WorkerRunning(name string) bool {
	mu.Lock()
	defer mu.Unlock()
	_, ok := workers[strings.ToLower(name)]
	return ok
}

// StartWorker starts or replaces a CDC worker. Meta status should already be running.
func StartWorker(cfg app.CDCConfig) error {
	cfg.Name = strings.ToLower(cfg.Name)
	mu.Lock()
	defer mu.Unlock()
	if rootCtx == nil {
		rootCtx, rootCancel = context.WithCancel(context.Background())
	}
	if old, ok := workers[cfg.Name]; ok {
		delete(workers, cfg.Name)
		mu.Unlock()
		stopWorkerLocked(old)
		mu.Lock()
	}
	ctx, cancel := context.WithCancel(rootCtx)
	w := &worker{
		cfg:      cfg,
		cancel:   cancel,
		stopping: make(chan struct{}),
		done:     make(chan struct{}),
	}
	workers[cfg.Name] = w
	go runWorker(ctx, w)
	return nil
}

// StopWorker stops one CDC worker.
func StopWorker(name string) {
	name = strings.ToLower(name)
	mu.Lock()
	w, ok := workers[name]
	if ok {
		delete(workers, name)
	}
	mu.Unlock()
	if !ok {
		return
	}
	stopWorkerLocked(w)
}

func stopWorkerLocked(w *worker) {
	w.requestStop()
	timer := time.NewTimer(drainTimeout)
	defer timer.Stop()
	select {
	case <-w.done:
		return
	case <-timer.C:
		app.Logger.Warn("cdc drain timeout, force cancel", zap.String("name", w.cfg.Name))
		w.cancel()
		<-w.done
	}
}

func runWorker(ctx context.Context, w *worker) {
	defer close(w.done)
	backoff := time.Second
	for {
		if shouldStop(ctx, w.stopping) {
			return
		}
		cfg, err := app.GetCDC(context.WithoutCancel(ctx), w.cfg.Name)
		if err != nil {
			if shouldStop(ctx, w.stopping) {
				return
			}
			app.Logger.Warn("cdc reload config", zap.String("name", w.cfg.Name), zap.Error(err))
			if !sleep(ctx, w.stopping, backoff) {
				return
			}
			backoff = nextBackoff(backoff)
			continue
		}
		if cfg.Status != app.CDCStatusRunning {
			return
		}
		w.cfg = cfg
		err = runOnce(ctx, w.stopping, cfg)
		if shouldStop(ctx, w.stopping) {
			return
		}
		app.Logger.Warn("cdc worker stopped, will retry", zap.String("name", cfg.Name), zap.Error(err))
		if !sleep(ctx, w.stopping, backoff) {
			return
		}
		backoff = nextBackoff(backoff)
	}
}

func runOnce(ctx context.Context, stopping <-chan struct{}, cfg app.CDCConfig) error {
	mu.Lock()
	r := reg
	mu.Unlock()
	if r == nil {
		return fmt.Errorf("cdc registry not ready")
	}

	srcEng, ok := r.Get(cfg.SrcDB)
	if !ok {
		return fmt.Errorf("source engine %s not found", cfg.SrcDB)
	}
	dstEng, ok := r.Get(cfg.DstDB)
	if !ok {
		return fmt.Errorf("destination engine %s not found", cfg.DstDB)
	}
	dstKafka, ok := engine.AsKafkaAccess(dstEng)
	if !ok {
		return fmt.Errorf("destination engine %s is not kafka", cfg.DstDB)
	}
	parts, repl := normalizeTopicCreate(cfg.TopicPartitions, cfg.TopicReplication)
	if err := dstKafka.EnsureTopic(ctx, cfg.Topic, parts, repl, cfg.RetentionMS, cfg.RetentionBytes); err != nil {
		return fmt.Errorf("ensure destination topic %q: %w", cfg.Topic, err)
	}

	var (
		checkpoint string
		runErr     error
		closeErr   error
	)

	switch {
	case strings.TrimSpace(cfg.SrcTopic) != "":
		srcKafka, ok := engine.AsKafkaAccess(srcEng)
		if !ok {
			return fmt.Errorf("tidb cdc source %s is not kafka", cfg.SrcDB)
		}
		checkpoint, runErr = runTiDBCDC(ctx, stopping, cfg, srcKafka, dstKafka)
	default:
		srcSQL, ok := engine.AsSQLAccess(srcEng)
		if !ok {
			return fmt.Errorf("mysql cdc source %s is not mysql/tidb", cfg.SrcDB)
		}
		writer := newKafkaWriter(dstKafka, cfg.Topic)
		checkpoint, runErr = runMySQLCDC(ctx, stopping, cfg, srcSQL, writer)
		closeErr = writer.Close()
	}

	if checkpoint != "" {
		saveCheckpoint(cfg.Name, checkpoint)
	}
	if runErr != nil {
		return runErr
	}
	return closeErr
}

type event struct {
	Op     string         `json:"o"`
	Table  string         `json:"t"`
	TS     int64          `json:"s"`
	Before map[string]any `json:"b"`
	After  map[string]any `json:"a"`
}

const (
	kafkaWriteChunk = 500
	kafkaWriteWait  = 30 * time.Second
)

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

func publishEvent(ctx context.Context, w *kafka.Writer, key string, ev event) error {
	msg, err := encodeKafkaMessage(key, ev)
	if err != nil {
		return err
	}
	return publishMessages(ctx, w, []kafka.Message{msg})
}

func publishEvents(ctx context.Context, w *kafka.Writer, keyTmpl string, evs []event) error {
	if len(evs) == 0 {
		return nil
	}
	msgs := make([]kafka.Message, 0, len(evs))
	for _, ev := range evs {
		key := renderKey(keyTmpl, ev.Table, ev.Before, ev.After)
		msg, err := encodeKafkaMessage(key, ev)
		if err != nil {
			return err
		}
		msgs = append(msgs, msg)
	}
	return publishMessages(ctx, w, msgs)
}

func encodeKafkaMessage(key string, ev event) (kafka.Message, error) {
	val, err := json.Marshal(ev)
	if err != nil {
		return kafka.Message{}, err
	}
	msg := kafka.Message{Value: val}
	if key != "" {
		msg.Key = []byte(key)
	}
	return msg, nil
}

func publishMessages(ctx context.Context, w *kafka.Writer, msgs []kafka.Message) error {
	if len(msgs) == 0 {
		return nil
	}
	for start := 0; start < len(msgs); start += kafkaWriteChunk {
		end := start + kafkaWriteChunk
		if end > len(msgs) {
			end = len(msgs)
		}
		chunk := msgs[start:end]
		for {
			if err := ctx.Err(); err != nil {
				return err
			}
			writeCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), kafkaWriteWait)
			err := w.WriteMessages(writeCtx, chunk...)
			cancel()
			if err == nil {
				break
			}
			if ctx.Err() != nil {
				return ctx.Err()
			}
			app.Logger.Error("cdc write kafka failed, retry in 1s",
				zap.Int("messages", len(chunk)), zap.Error(err))
			if !sleep(ctx, nil, time.Second) {
				if ctx.Err() != nil {
					return ctx.Err()
				}
				return err
			}
		}
	}
	return nil
}

func renderKey(tmpl, table string, before, after map[string]any) string {
	if tmpl == "" {
		return ""
	}
	row := after
	if row == nil {
		row = before
	}
	var b strings.Builder
	b.Grow(len(tmpl) + 16)
	for i := 0; i < len(tmpl); {
		if tmpl[i] != '{' {
			b.WriteByte(tmpl[i])
			i++
			continue
		}
		j := strings.IndexByte(tmpl[i:], '}')
		if j < 0 {
			b.WriteString(tmpl[i:])
			break
		}
		j += i
		ph := tmpl[i+1 : j]
		switch {
		case ph == "table":
			b.WriteString(table)
		case strings.HasPrefix(ph, "."):
			if v := rowField(row, ph[1:]); v != nil {
				b.WriteString(fmt.Sprint(v))
			}
		default:
			b.WriteByte('{')
			b.WriteString(ph)
			b.WriteByte('}')
		}
		i = j + 1
	}
	return b.String()
}

func rowField(row map[string]any, path string) any {
	if row == nil || path == "" {
		return nil
	}
	cur := any(row)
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

func saveCheckpoint(name, cp string) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := app.UpdateCDCCheckpoint(ctx, name, cp); err != nil {
		app.Logger.Warn("flush cdc checkpoint", zap.String("name", name), zap.Error(err))
	}
}

func serverID(name string) uint32 {
	h := fnv.New32a()
	_, _ = h.Write([]byte("datacenter-cdc:" + name))
	id := h.Sum32()
	if id < 1000 {
		id += 1000
	}
	return id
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

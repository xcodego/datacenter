package cdc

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

type canalEvent struct {
	IsDDL     bool              `json:"isDdl"`
	Type      string            `json:"type"`
	Table     string            `json:"table"`
	ES        int64             `json:"es"`
	MySQLType map[string]string `json:"mysqlType"`
	Data      []map[string]any  `json:"data"`
	Old       []map[string]any  `json:"old"`
}

var canalRowPool = sync.Pool{New: func() any {
	return make(map[string]any, 16)
}}

func getCanalRow() map[string]any {
	m := canalRowPool.Get().(map[string]any)
	for k := range m {
		delete(m, k)
	}
	return m
}

func putCanalRow(m map[string]any) {
	if m == nil {
		return
	}
	for k := range m {
		delete(m, k)
	}
	canalRowPool.Put(m)
}

func tidbStartOffset(offsetSpec string) int64 {
	mode, _, err := engine.ParseOffsetSpec(strings.TrimSpace(offsetSpec))
	if err != nil {
		return kafka.FirstOffset
	}
	if mode == "latest" {
		return kafka.LastOffset
	}
	return kafka.FirstOffset
}

func runTiDBCDC(ctx context.Context, stopping <-chan struct{}, cfg app.CDCConfig, src, dst engine.KafkaAccess) (string, error) {
	parts, err := src.TopicPartitions(ctx, cfg.SrcTopic)
	if err != nil {
		return "", fmt.Errorf("list source partitions %q: %w", cfg.SrcTopic, err)
	}
	n := len(parts)
	if n < 1 {
		n = 1
	}

	group := app.CDCConsumerGroup(cfg.Name)
	w := newKafkaWriter(dst, cfg.Topic)
	startOffset := tidbStartOffset(cfg.Offset)

	readers := make([]*kafka.Reader, n)
	for i := 0; i < n; i++ {
		readers[i] = kafka.NewReader(kafka.ReaderConfig{
			Brokers:           src.KafkaBrokers(),
			GroupID:           group,
			Topic:             cfg.SrcTopic,
			Dialer:            src.KafkaDialer(),
			MinBytes:          1,
			MaxBytes:          32e6,
			MaxWait:           200 * time.Millisecond,
			QueueCapacity:     4096,
			CommitInterval:    time.Second,
			StartOffset:       startOffset,
			HeartbeatInterval: 3 * time.Second,
			SessionTimeout:    10 * time.Second,
			RebalanceTimeout:  10 * time.Second,
		})
	}

	loopCtx, loopCancel := context.WithCancel(ctx)
	defer loopCancel()
	if stopping != nil {
		go func() {
			select {
			case <-stopping:
				loopCancel()
			case <-loopCtx.Done():
			}
		}()
	}

	var (
		cpMu     sync.Mutex
		lastCP   string
		lastSave time.Time
		errOnce  sync.Once
		runErr   error
	)
	updateCP := func(cp string) {
		if cp == "" {
			return
		}
		cpMu.Lock()
		defer cpMu.Unlock()
		lastCP = cp
		if lastSave.IsZero() || time.Since(lastSave) >= 2*time.Second {
			saveCheckpoint(cfg.Name, lastCP)
			lastSave = time.Now()
		}
	}
	failAll := func(err error) {
		if err == nil {
			return
		}
		errOnce.Do(func() {
			runErr = err
			loopCancel()
		})
	}

	defer func() {
		if err := w.Close(); err != nil {
			app.Logger.Warn("tidb cdc writer close", zap.String("name", cfg.Name), zap.Error(err))
		}
		var closeWG sync.WaitGroup
		for i, reader := range readers {
			if reader == nil {
				continue
			}
			closeWG.Add(1)
			go func(idx int, r *kafka.Reader) {
				defer closeWG.Done()
				done := make(chan struct{})
				go func() {
					defer close(done)
					if err := r.Close(); err != nil {
						app.Logger.Warn("tidb cdc reader close",
							zap.String("name", cfg.Name), zap.Int("consumer", idx), zap.Error(err))
					}
				}()
				timer := time.NewTimer(time.Second)
				defer timer.Stop()
				select {
				case <-done:
				case <-timer.C:
					app.Logger.Warn("tidb cdc reader close slow, skip wait",
						zap.String("name", cfg.Name), zap.Int("consumer", idx))
				}
			}(i, reader)
		}
		closeWG.Wait()
	}()

	app.Logger.Info("tidb cdc started",
		zap.String("name", cfg.Name), zap.String("src", cfg.SrcDB), zap.String("src_topic", cfg.SrcTopic),
		zap.String("dst", cfg.DstDB), zap.String("topic", cfg.Topic), zap.String("group", group),
		zap.String("key_template", cfg.KeyTemplate), zap.String("offset", cfg.Offset),
		zap.Int64("start_offset", startOffset), zap.Int("partitions", len(parts)), zap.Int("consumers", n))

	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(idx int, reader *kafka.Reader) {
			defer wg.Done()
			if err := tidbConsumeLoop(loopCtx, stopping, cfg, reader, w, updateCP); err != nil {
				failAll(fmt.Errorf("consumer %d: %w", idx, err))
			}
		}(i, readers[i])
	}
	wg.Wait()

	cpMu.Lock()
	cp := lastCP
	cpMu.Unlock()
	return cp, runErr
}

func tidbConsumeLoop(
	ctx context.Context,
	stopping <-chan struct{},
	cfg app.CDCConfig,
	reader *kafka.Reader,
	w *kafka.Writer,
	updateCP func(string),
) error {
	const (
		flushEveryN = 2000
		flushEveryD = 50 * time.Millisecond
	)
	var (
		failWait     time.Duration
		outMsgs      []kafka.Message
		srcMsgs      []kafka.Message
		pendingSince time.Time
	)
	releaseEvents := func(events []event) {
		for _, ev := range events {
			putCanalRow(ev.Before)
			putCanalRow(ev.After)
		}
	}
	latestPerPartition := func(msgs []kafka.Message) []kafka.Message {
		if len(msgs) <= 1 {
			return msgs
		}
		latest := make(map[int]kafka.Message, 4)
		for _, m := range msgs {
			if cur, ok := latest[m.Partition]; !ok || m.Offset > cur.Offset {
				latest[m.Partition] = m
			}
		}
		res := make([]kafka.Message, 0, len(latest))
		for _, m := range latest {
			res = append(res, m)
		}
		return res
	}
	flush := func(force bool) error {
		if len(outMsgs) == 0 {
			return nil
		}
		if !force && len(outMsgs) < flushEveryN && time.Since(pendingSince) < flushEveryD {
			return nil
		}
		if err := publishMessages(ctx, stopping, w, outMsgs); err != nil {
			return err
		}
		commitMsgs := latestPerPartition(srcMsgs)
		cctx, ccancel := context.WithTimeout(context.WithoutCancel(ctx), 3*time.Second)
		err := reader.CommitMessages(cctx, commitMsgs...)
		ccancel()
		if err != nil {
			return fmt.Errorf("commit: %w", err)
		}
		last := srcMsgs[len(srcMsgs)-1]
		updateCP(fmt.Sprintf("%s:%d:%d", last.Topic, last.Partition, last.Offset+1))
		outMsgs = outMsgs[:0]
		srcMsgs = srcMsgs[:0]
		pendingSince = time.Time{}
		return nil
	}
	for {
		if shouldStop(ctx, stopping) {
			// 已读未写缓冲直接丢弃，重启靠重放；在途 write 由 publishMessages 自行等完。
			return nil
		}
		// Fill up to flushEveryN until pendingSince+flushEveryD; else wait for the next message.
		var (
			msg kafka.Message
			err error
		)
		readCtx, cancel := eventWait(ctx, stopping)
		if len(outMsgs) > 0 {
			var dcancel context.CancelFunc
			readCtx, dcancel = context.WithDeadline(readCtx, pendingSince.Add(flushEveryD))
			prev := cancel
			cancel = func() { dcancel(); prev() }
		}
		msg, err = reader.FetchMessage(readCtx)
		cancel()
		if err != nil {
			if shouldStop(ctx, stopping) {
				return nil
			}
			if len(outMsgs) > 0 && errors.Is(err, context.DeadlineExceeded) {
				if err := flush(true); err != nil {
					return err
				}
				continue
			}
			if err := flush(true); err != nil {
				return err
			}
			if failWait == 0 {
				failWait = time.Second
			}
			if !sleep(ctx, stopping, failWait) {
				return nil
			}
			failWait = nextBackoff(failWait)
			continue
		}
		failWait = 0

		events, err := convertCanalJSON(msg.Value)
		if err != nil {
			return fmt.Errorf("parse canal-json at %s@%d: %w", msg.Topic, msg.Offset, err)
		}
		for _, ev := range events {
			key := renderKey(cfg.KeyTemplate, ev.Table, ev.Before, ev.After)
			km, err := encodeKafkaMessage(key, ev)
			if err != nil {
				releaseEvents(events)
				return err
			}
			outMsgs = append(outMsgs, km)
		}
		releaseEvents(events)
		srcMsgs = append(srcMsgs, msg)
		if pendingSince.IsZero() {
			pendingSince = time.Now()
		}
		if err := flush(false); err != nil {
			return err
		}
	}
}

func convertCanalJSON(raw []byte) ([]event, error) {
	raw = bytes.TrimSpace(raw)
	if len(raw) == 0 {
		return nil, nil
	}
	var in canalEvent
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	if err := dec.Decode(&in); err != nil {
		return nil, err
	}
	if in.IsDDL {
		return nil, nil
	}
	op := canalOp(in.Type)
	if op == "" {
		return nil, nil
	}
	ts := in.ES
	if ts == 0 {
		ts = time.Now().UnixMilli()
	}
	table := in.Table
	n := len(in.Data)
	if op == "u" && len(in.Old) > n {
		n = len(in.Old)
	}
	if n == 0 && op == "d" && len(in.Old) > 0 {
		n = len(in.Old)
	}
	if n == 0 {
		return nil, nil
	}
	out := make([]event, 0, n)
	for i := 0; i < n; i++ {
		var before, after map[string]any
		switch op {
		case "c":
			after = convertCanalRow(rowAt(in.Data, i), in.MySQLType)
		case "u":
			before = convertCanalRow(rowAt(in.Old, i), in.MySQLType)
			after = convertCanalRow(rowAt(in.Data, i), in.MySQLType)
		case "d":
			before = convertCanalRow(rowAt(in.Data, i), in.MySQLType)
			if before == nil {
				before = convertCanalRow(rowAt(in.Old, i), in.MySQLType)
			}
		}
		out = append(out, event{Op: op, Table: table, TS: ts, Before: before, After: after})
	}
	return out, nil
}

func canalOp(typ string) string {
	switch strings.ToUpper(strings.TrimSpace(typ)) {
	case "INSERT":
		return "c"
	case "UPDATE":
		return "u"
	case "DELETE":
		return "d"
	default:
		return ""
	}
}

func rowAt(rows []map[string]any, i int) map[string]any {
	if i < 0 || i >= len(rows) {
		return nil
	}
	return rows[i]
}

func convertCanalRow(row map[string]any, mysqlType map[string]string) map[string]any {
	if row == nil {
		return nil
	}
	out := getCanalRow()
	for k, v := range row {
		out[k] = convertCanalValue(v, mysqlType[k])
	}
	return out
}

func convertCanalValue(v any, mysqlType string) any {
	if v == nil {
		return nil
	}
	s, ok := v.(string)
	if !ok {
		switch x := v.(type) {
		case json.Number:
			return convertCanalValue(x.String(), mysqlType)
		case float64, bool, int64, int, uint64:
			return x
		default:
			return v
		}
	}
	base := canalBaseType(mysqlType)
	switch base {
	case "tinyint", "smallint", "mediumint", "int", "integer", "bigint", "year":
		if n, err := strconv.ParseInt(s, 10, 64); err == nil {
			return n
		}
		if u, err := strconv.ParseUint(s, 10, 64); err == nil {
			return u
		}
		return s
	case "float", "double", "real":
		if f, err := strconv.ParseFloat(s, 64); err == nil {
			return f
		}
		return s
	case "decimal", "numeric":
		return s
	case "bit":
		if n, err := strconv.ParseUint(s, 10, 64); err == nil {
			return n
		}
		return s
	default:
		return s
	}
}

func canalBaseType(t string) string {
	t = strings.ToLower(strings.TrimSpace(t))
	t = strings.TrimSuffix(t, " unsigned")
	t = strings.TrimSpace(t)
	if i := strings.IndexByte(t, '('); i > 0 {
		t = t[:i]
	}
	return strings.TrimSpace(t)
}

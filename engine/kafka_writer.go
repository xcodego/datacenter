package engine

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/segmentio/kafka-go"
)

// Kafka produce Writer 默认攒批（mutate 引擎 Writer / kafka_writer 未传 opts）。
const (
	KafkaWriterDefaultBatchSize   = 5000
	KafkaWriterDefaultBatchMS     = 1000
	KafkaWriterDefaultBatchBytes  = 10 << 20 // 10MiB
	KafkaWriterDefaultReconnectMS = 1000
)

// KafkaWriterOpts 控制 Writer 内部攒批与断线重连间隔。
type KafkaWriterOpts struct {
	BatchSize   int
	BatchMS     int
	BatchBytes  int64
	ReconnectMS int
}

// Normalize 填充默认值。
func (o *KafkaWriterOpts) Normalize() {
	if o.BatchSize <= 0 {
		o.BatchSize = KafkaWriterDefaultBatchSize
	}
	if o.BatchMS <= 0 {
		o.BatchMS = KafkaWriterDefaultBatchMS
	}
	if o.BatchBytes <= 0 {
		o.BatchBytes = KafkaWriterDefaultBatchBytes
	}
	if o.ReconnectMS <= 0 {
		o.ReconnectMS = KafkaWriterDefaultReconnectMS
	}
}

func newKafkaProduceWriter(brokers []string, tr *kafka.Transport, opts KafkaWriterOpts, async bool, completion func([]kafka.Message, error)) *kafka.Writer {
	opts.Normalize()
	return &kafka.Writer{
		Addr:         kafka.TCP(brokers...),
		// Topic 留空：由 Message.Topic 决定，单 Writer 可写多 topic
		Transport:    tr,
		Balancer:     &kafka.Hash{},
		RequiredAcks: kafka.RequireOne,
		Compression:  kafka.Snappy,
		BatchSize:    opts.BatchSize,
		BatchBytes:   opts.BatchBytes,
		BatchTimeout: time.Duration(opts.BatchMS) * time.Millisecond,
		// 失败快返回；重连由外层固定 1s 重试，不走库内退避
		MaxAttempts: 1,
		Async:       async,
		Completion:  completion,
	}
}

func sleepReconnect(ctx context.Context, reconnectMS int, stop <-chan struct{}) error {
	if reconnectMS <= 0 {
		reconnectMS = KafkaWriterDefaultReconnectMS
	}
	timer := time.NewTimer(time.Duration(reconnectMS) * time.Millisecond)
	defer timer.Stop()
	if stop != nil {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-stop:
			return fmt.Errorf("writer stopped")
		case <-timer.C:
			return nil
		}
	}
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

func (e *kafkaEngine) getProduceWriter() *kafka.Writer {
	e.writerMu.Lock()
	defer e.writerMu.Unlock()
	if e.writer != nil {
		return e.writer
	}
	e.writer = newKafkaProduceWriter(e.brokers, e.sharedTransport(), KafkaWriterOpts{}, false, nil)
	return e.writer
}

func (e *kafkaEngine) invalidateProduceWriter() {
	e.writerMu.Lock()
	defer e.writerMu.Unlock()
	if e.writer != nil {
		_ = e.writer.Close() // Close 会 flush pending
		e.writer = nil
	}
}

// buildProduceMessages 从 MutateRequest 组装消息（单条 body + 可选 document 数组）。
func buildProduceMessages(req MutateRequest) ([]kafka.Message, error) {
	var msgs []kafka.Message
	topTopic := strings.TrimSpace(req.Topic)

	if len(req.Document) > 0 {
		var arr []map[string]any
		if err := json.Unmarshal(req.Document, &arr); err != nil {
			var one map[string]any
			if err2 := json.Unmarshal(req.Document, &one); err2 != nil {
				return nil, fmt.Errorf("document must be message object or array: %w", err)
			}
			arr = []map[string]any{one}
		}
		for i, it := range arr {
			topic := mapString(it, "topic")
			if topic == "" {
				topic = topTopic
			}
			if topic == "" {
				return nil, fmt.Errorf("document[%d]: topic required", i)
			}
			msg := kafka.Message{Topic: topic, Value: []byte(produceBodyFromMap(it))}
			if k := mapString(it, "key"); k != "" {
				msg.Key = []byte(k)
			}
			msgs = append(msgs, msg)
		}
	}

	if req.Body != "" || len(msgs) == 0 {
		if topTopic == "" {
			return nil, fmt.Errorf("topic required")
		}
		if req.Body != "" || len(msgs) == 0 {
			msg := kafka.Message{Topic: topTopic, Value: []byte(req.Body)}
			if req.Key != "" {
				msg.Key = []byte(req.Key)
			}
			msgs = append(msgs, msg)
		}
	}

	if len(msgs) == 0 {
		return nil, fmt.Errorf("topic and body (or document messages) required")
	}
	return msgs, nil
}

func mapString(m map[string]any, key string) string {
	v, ok := m[key]
	if !ok || v == nil {
		return ""
	}
	switch t := v.(type) {
	case string:
		return strings.TrimSpace(t)
	default:
		s := strings.TrimSpace(fmt.Sprint(t))
		if s == "<nil>" {
			return ""
		}
		return s
	}
}

func produceBodyFromMap(it map[string]any) string {
	if v, ok := it["body"]; ok && v != nil {
		if s, ok := v.(string); ok {
			return s
		}
		return fmt.Sprint(v)
	}
	if v, ok := it["value"]; ok && v != nil {
		switch t := v.(type) {
		case string:
			return t
		default:
			b, err := json.Marshal(t)
			if err != nil {
				return fmt.Sprint(t)
			}
			return string(b)
		}
	}
	return ""
}

// ScriptKafkaWriter 绑定 Lua 脚本生命周期的异步 Writer。
type ScriptKafkaWriter struct {
	brokers   []string
	transport *kafka.Transport
	opts      KafkaWriterOpts

	mu     sync.Mutex
	w      *kafka.Writer
	closed bool
	done   chan struct{}

	errMu    sync.Mutex
	asyncErr error
}

// NewScriptKafkaWriter 从 Kafka 引擎创建脚本级 Writer（Async）。
func NewScriptKafkaWriter(ka KafkaAccess, opts KafkaWriterOpts) (*ScriptKafkaWriter, error) {
	if ka == nil {
		return nil, fmt.Errorf("kafka engine required")
	}
	opts.Normalize()
	sw := &ScriptKafkaWriter{
		brokers:   append([]string(nil), ka.KafkaBrokers()...),
		transport: ka.KafkaTransport(),
		opts:      opts,
		done:      make(chan struct{}),
	}
	if len(sw.brokers) == 0 {
		return nil, fmt.Errorf("no brokers")
	}
	sw.w = sw.newWriter()
	return sw, nil
}

func (s *ScriptKafkaWriter) newWriter() *kafka.Writer {
	return newKafkaProduceWriter(s.brokers, s.transport, s.opts, true, func(_ []kafka.Message, err error) {
		if err == nil {
			return
		}
		s.errMu.Lock()
		if s.asyncErr == nil {
			s.asyncErr = err
		}
		s.errMu.Unlock()
	})
}

func (s *ScriptKafkaWriter) takeAsyncErr() error {
	s.errMu.Lock()
	defer s.errMu.Unlock()
	err := s.asyncErr
	s.asyncErr = nil
	return err
}

func (s *ScriptKafkaWriter) stopped() bool {
	select {
	case <-s.done:
		return true
	default:
		return false
	}
}

// Write 写入一条或多条消息；失败则固定 reconnect_ms 后重建再试，直到成功或关闭。
func (s *ScriptKafkaWriter) Write(ctx context.Context, msgs []kafka.Message) error {
	if len(msgs) == 0 {
		return nil
	}
	var last error
	for {
		if s.stopped() {
			if last != nil {
				return fmt.Errorf("writer stopped (last write: %v)", last)
			}
			return fmt.Errorf("writer closed")
		}
		s.mu.Lock()
		if s.closed || s.w == nil {
			s.mu.Unlock()
			return fmt.Errorf("writer closed")
		}
		w := s.w
		s.mu.Unlock()

		err := w.WriteMessages(ctx, msgs...)
		if err == nil {
			return nil
		}
		last = err
		s.mu.Lock()
		same := s.w == w
		if same {
			s.w = nil
		}
		s.mu.Unlock()
		if same {
			_ = w.Close()
		}
		s.mu.Lock()
		if !s.closed && s.w == nil {
			s.w = s.newWriter()
		}
		s.mu.Unlock()
		if err := sleepReconnect(ctx, s.opts.ReconnectMS, s.done); err != nil {
			return fmt.Errorf("%w (last write: %v)", err, last)
		}
	}
}

// Flush 强制刷出 pending（Close 底层 Writer 后重建，仍可继续 Write）。只试一次。
func (s *ScriptKafkaWriter) Flush() error {
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return fmt.Errorf("writer closed")
	}
	w := s.w
	s.w = nil
	s.mu.Unlock()

	var closeErr error
	if w != nil {
		closeErr = w.Close()
	}
	asyncErr := s.takeAsyncErr()

	s.mu.Lock()
	if !s.closed {
		s.w = s.newWriter()
	}
	s.mu.Unlock()

	if asyncErr != nil {
		return asyncErr
	}
	return closeErr
}

// Close 尽量 flush 一次；发不出也退出（不重试），之后不可再 Write。
func (s *ScriptKafkaWriter) Close() error {
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return nil
	}
	s.closed = true
	w := s.w
	s.w = nil
	s.mu.Unlock()

	select {
	case <-s.done:
	default:
		close(s.done)
	}

	// 只试一次；失败也关闭退出，不阻塞
	var closeErr error
	if w != nil {
		closeErr = w.Close()
	}
	if asyncErr := s.takeAsyncErr(); asyncErr != nil {
		return asyncErr
	}
	return closeErr
}

// ParseProduceMessages 从 map 列表解析消息。
func ParseProduceMessages(items []map[string]any, defaultTopic string) ([]kafka.Message, error) {
	if len(items) == 0 {
		return nil, fmt.Errorf("messages required")
	}
	msgs := make([]kafka.Message, 0, len(items))
	for i, it := range items {
		topic := mapString(it, "topic")
		if topic == "" {
			topic = strings.TrimSpace(defaultTopic)
		}
		if topic == "" {
			return nil, fmt.Errorf("message[%d]: topic required", i)
		}
		msg := kafka.Message{Topic: topic, Value: []byte(produceBodyFromMap(it))}
		if k := mapString(it, "key"); k != "" {
			msg.Key = []byte(k)
		}
		msgs = append(msgs, msg)
	}
	return msgs, nil
}

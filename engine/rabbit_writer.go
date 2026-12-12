package engine

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

// Rabbit produce Writer 默认本地攒批（script rabbit_writer）。
const (
	RabbitWriterDefaultBatchSize   = 5000
	RabbitWriterDefaultBatchMS     = 1000
	RabbitWriterDefaultReconnectMS = 1000
)

// RabbitWriterOpts 控制脚本 Writer 本地攒批与断线重连。
type RabbitWriterOpts struct {
	BatchSize   int
	BatchMS     int
	ReconnectMS int
	VHost       string
}

// Normalize 填充默认值。
func (o *RabbitWriterOpts) Normalize() {
	if o.BatchSize <= 0 {
		o.BatchSize = RabbitWriterDefaultBatchSize
	}
	if o.BatchMS <= 0 {
		o.BatchMS = RabbitWriterDefaultBatchMS
	}
	if o.ReconnectMS <= 0 {
		o.ReconnectMS = RabbitWriterDefaultReconnectMS
	}
}

// RabbitPubMessage 一条待发布消息。
type RabbitPubMessage struct {
	Exchange    string
	RoutingKey  string
	Body        string
	ContentType string
}

// rabbitAMQPPublisher 长寿命 AMQP 连接 + Confirm channel。
type rabbitAMQPPublisher struct {
	engine *rabbitEngine
	vhost  string

	mu   sync.Mutex
	conn *amqp.Connection
	ch   *amqp.Channel
}

func newRabbitAMQPPublisher(e *rabbitEngine, vhost string) *rabbitAMQPPublisher {
	vhost = strings.TrimSpace(vhost)
	if vhost == "" {
		vhost = e.VHost()
	}
	return &rabbitAMQPPublisher{engine: e, vhost: vhost}
}

func (p *rabbitAMQPPublisher) ensureChannelLocked() (*amqp.Channel, error) {
	if p.conn != nil && !p.conn.IsClosed() && p.ch != nil && !p.ch.IsClosed() {
		return p.ch, nil
	}
	p.resetLocked()
	conn, err := p.engine.connectVHost(p.vhost)
	if err != nil {
		return nil, err
	}
	ch, err := conn.Channel()
	if err != nil {
		_ = conn.Close()
		return nil, err
	}
	if err := ch.Confirm(false); err != nil {
		_ = ch.Close()
		_ = conn.Close()
		return nil, err
	}
	p.conn = conn
	p.ch = ch
	return ch, nil
}

func (p *rabbitAMQPPublisher) resetLocked() {
	if p.ch != nil {
		_ = p.ch.Close()
		p.ch = nil
	}
	if p.conn != nil {
		_ = p.conn.Close()
		p.conn = nil
	}
}

func (p *rabbitAMQPPublisher) Close() {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.resetLocked()
}

func (p *rabbitAMQPPublisher) PublishBatch(ctx context.Context, msgs []RabbitPubMessage) error {
	if len(msgs) == 0 {
		return nil
	}
	p.mu.Lock()
	defer p.mu.Unlock()

	ch, err := p.ensureChannelLocked()
	if err != nil {
		return err
	}
	now := time.Now()
	confirms := make([]*amqp.DeferredConfirmation, 0, len(msgs))
	for _, m := range msgs {
		ct := m.ContentType
		if ct == "" {
			ct = "text/plain"
		}
		dc, err := ch.PublishWithDeferredConfirmWithContext(ctx, m.Exchange, m.RoutingKey, false, false, amqp.Publishing{
			ContentType:  ct,
			DeliveryMode: amqp.Persistent,
			Timestamp:    now,
			Body:         []byte(m.Body),
		})
		if err != nil {
			p.resetLocked()
			return err
		}
		confirms = append(confirms, dc)
	}
	for _, dc := range confirms {
		ok, err := dc.WaitContext(ctx)
		if err != nil {
			p.resetLocked()
			return err
		}
		if !ok {
			p.resetLocked()
			return fmt.Errorf("broker nacked message")
		}
	}
	return nil
}

// PublishBatchRetry 写失败（含 broker 重启）时 reset 并按 reconnectMS 退避重试，直到成功、ctx 取消或 stop。
func (p *rabbitAMQPPublisher) PublishBatchRetry(ctx context.Context, msgs []RabbitPubMessage, reconnectMS int, stop <-chan struct{}) error {
	if len(msgs) == 0 {
		return nil
	}
	if reconnectMS <= 0 {
		reconnectMS = RabbitWriterDefaultReconnectMS
	}
	var last error
	for {
		if err := ctx.Err(); err != nil {
			if last != nil {
				return fmt.Errorf("%w (last publish: %v)", err, last)
			}
			return err
		}
		if stop != nil {
			select {
			case <-stop:
				if last != nil {
					return fmt.Errorf("writer stopped (last publish: %v)", last)
				}
				return fmt.Errorf("writer stopped")
			default:
			}
		}
		err := p.PublishBatch(ctx, msgs)
		if err == nil {
			return nil
		}
		last = err
		// PublishBatch 已 reset；等待后 ensureChannel 会重建
		timer := time.NewTimer(time.Duration(reconnectMS) * time.Millisecond)
		if stop != nil {
			select {
			case <-ctx.Done():
				timer.Stop()
				return fmt.Errorf("%w (last publish: %v)", ctx.Err(), last)
			case <-stop:
				timer.Stop()
				return fmt.Errorf("writer stopped (last publish: %v)", last)
			case <-timer.C:
			}
		} else {
			select {
			case <-ctx.Done():
				timer.Stop()
				return fmt.Errorf("%w (last publish: %v)", ctx.Err(), last)
			case <-timer.C:
			}
		}
	}
}

func (e *rabbitEngine) getPublisher(vhost string) *rabbitAMQPPublisher {
	vhost = strings.TrimSpace(vhost)
	if vhost == "" {
		vhost = e.VHost()
	}
	e.pubMu.Lock()
	defer e.pubMu.Unlock()
	if e.publishers == nil {
		e.publishers = map[string]*rabbitAMQPPublisher{}
	}
	if p, ok := e.publishers[vhost]; ok {
		return p
	}
	p := newRabbitAMQPPublisher(e, vhost)
	e.publishers[vhost] = p
	return p
}

func (e *rabbitEngine) closePublishers() {
	e.pubMu.Lock()
	defer e.pubMu.Unlock()
	for k, p := range e.publishers {
		p.Close()
		delete(e.publishers, k)
	}
}

// buildRabbitPubMessages 从 MutateRequest 组装消息。
func buildRabbitPubMessages(req MutateRequest) ([]RabbitPubMessage, error) {
	topEx := strings.TrimSpace(req.Exchange)
	if topEx == "" {
		topEx = strings.TrimSpace(req.Topic)
	}
	topKey := req.Key
	if topKey == "" {
		topKey = req.Queue
	}
	topCT := req.ContentType
	if topCT == "" {
		topCT = "text/plain"
	}

	var msgs []RabbitPubMessage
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
			ex := mapString(it, "exchange")
			if ex == "" {
				ex = mapString(it, "topic")
			}
			if ex == "" {
				ex = topEx
			}
			rk := mapString(it, "routing_key")
			if rk == "" {
				rk = mapString(it, "key")
			}
			if rk == "" {
				rk = mapString(it, "queue")
			}
			if rk == "" {
				rk = topKey
			}
			// 仅 queue：经 default exchange 路由到队列
			if ex == "" && rk == "" {
				if q := mapString(it, "queue"); q != "" {
					rk = q
				} else if req.Queue != "" {
					rk = req.Queue
				}
			}
			if ex == "" && rk == "" {
				return nil, fmt.Errorf("document[%d]: exchange/routing_key or queue required", i)
			}
			body := rabbitBodyFromMap(it)
			ct := mapString(it, "content_type")
			if ct == "" {
				ct = topCT
			}
			msgs = append(msgs, RabbitPubMessage{
				Exchange: ex, RoutingKey: rk, Body: body, ContentType: ct,
			})
		}
	}

	if req.Body != "" || len(msgs) == 0 {
		ex, rk := topEx, topKey
		if ex == "" && req.Queue != "" && rk == "" {
			rk = req.Queue
		}
		if ex == "" && rk == "" {
			return nil, fmt.Errorf("exchange/routing_key or queue required")
		}
		if req.Body != "" || len(msgs) == 0 {
			msgs = append(msgs, RabbitPubMessage{
				Exchange: ex, RoutingKey: rk, Body: req.Body, ContentType: topCT,
			})
		}
	}
	if len(msgs) == 0 {
		return nil, fmt.Errorf("body (or document messages) required")
	}
	return msgs, nil
}

func rabbitBodyFromMap(it map[string]any) string {
	if v, ok := it["body"]; ok && v != nil {
		if s, ok := v.(string); ok {
			return s
		}
		return fmt.Sprint(v)
	}
	if v, ok := it["payload"]; ok && v != nil {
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

// ParseRabbitPubMessages 从 map 列表解析消息。
func ParseRabbitPubMessages(items []map[string]any, defaults RabbitPubMessage) ([]RabbitPubMessage, error) {
	if len(items) == 0 {
		return nil, fmt.Errorf("messages required")
	}
	if defaults.ContentType == "" {
		defaults.ContentType = "text/plain"
	}
	msgs := make([]RabbitPubMessage, 0, len(items))
	for i, it := range items {
		ex := mapString(it, "exchange")
		if ex == "" {
			ex = mapString(it, "topic")
		}
		if ex == "" {
			ex = defaults.Exchange
		}
		rk := mapString(it, "routing_key")
		if rk == "" {
			rk = mapString(it, "key")
		}
		if rk == "" {
			rk = mapString(it, "queue")
		}
		if rk == "" {
			rk = defaults.RoutingKey
		}
		if ex == "" && rk == "" {
			return nil, fmt.Errorf("message[%d]: exchange/routing_key or queue required", i)
		}
		ct := mapString(it, "content_type")
		if ct == "" {
			ct = defaults.ContentType
		}
		msgs = append(msgs, RabbitPubMessage{
			Exchange: ex, RoutingKey: rk, Body: rabbitBodyFromMap(it), ContentType: ct,
		})
	}
	return msgs, nil
}

// ScriptRabbitWriter 绑定 Lua 脚本生命周期的本地攒批 Writer。
type ScriptRabbitWriter struct {
	pub  *rabbitAMQPPublisher
	opts RabbitWriterOpts

	mu     sync.Mutex
	buf    []RabbitPubMessage
	since  time.Time
	closed bool
	done   chan struct{}
	wg     sync.WaitGroup
}

// NewScriptRabbitWriter 创建脚本级 Rabbit Writer。
func NewScriptRabbitWriter(ra RabbitAccess, opts RabbitWriterOpts) (*ScriptRabbitWriter, error) {
	if ra == nil {
		return nil, fmt.Errorf("rabbitmq engine required")
	}
	e, ok := ra.(*rabbitEngine)
	if !ok {
		return nil, fmt.Errorf("rabbitmq engine type mismatch")
	}
	opts.Normalize()
	vhost := strings.TrimSpace(opts.VHost)
	if vhost == "" {
		vhost = e.VHost()
	}
	sw := &ScriptRabbitWriter{
		pub:  newRabbitAMQPPublisher(e, vhost),
		opts: opts,
		done: make(chan struct{}),
	}
	sw.wg.Add(1)
	go func() {
		defer sw.wg.Done()
		sw.timerLoop()
	}()
	return sw, nil
}

func (s *ScriptRabbitWriter) timerLoop() {
	ticker := time.NewTicker(50 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case <-s.done:
			return
		case <-ticker.C:
			_ = s.flushIfDue()
		}
	}
}

func (s *ScriptRabbitWriter) flushIfDue() error {
	s.mu.Lock()
	if s.closed || len(s.buf) == 0 || s.since.IsZero() ||
		time.Since(s.since) < time.Duration(s.opts.BatchMS)*time.Millisecond {
		s.mu.Unlock()
		return nil
	}
	batch := s.buf
	s.buf = nil
	s.since = time.Time{}
	s.mu.Unlock()
	return s.publishReliable(batch, true)
}

func (s *ScriptRabbitWriter) requeue(batch []RabbitPubMessage) {
	if len(batch) == 0 {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return
	}
	s.buf = append(batch, s.buf...)
	if s.since.IsZero() {
		s.since = time.Now()
	}
}

// publishReliable 带重连重试；失败且仍可写时把 batch 放回缓冲，避免 broker 重启丢消息。
func (s *ScriptRabbitWriter) publishReliable(batch []RabbitPubMessage, requeueOnFail bool) error {
	if len(batch) == 0 {
		return nil
	}
	err := s.pub.PublishBatchRetry(context.Background(), batch, s.opts.ReconnectMS, s.done)
	if err != nil && requeueOnFail {
		s.requeue(batch)
	}
	return err
}

// Write 写入缓冲；满 batch_size 立即刷，否则等 batch_ms 或显式 flush。
func (s *ScriptRabbitWriter) Write(ctx context.Context, msgs []RabbitPubMessage) error {
	if len(msgs) == 0 {
		return nil
	}
	_ = ctx
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return fmt.Errorf("writer closed")
	}
	if len(s.buf) == 0 {
		s.since = time.Now()
	}
	s.buf = append(s.buf, msgs...)
	var batch []RabbitPubMessage
	if len(s.buf) >= s.opts.BatchSize {
		batch = s.buf
		s.buf = nil
		s.since = time.Time{}
	}
	s.mu.Unlock()
	if len(batch) == 0 {
		return nil
	}
	return s.publishReliable(batch, true)
}

// Flush 刷出本地缓冲并等 Confirm（broker 重启会按 reconnect_ms 重试）。
func (s *ScriptRabbitWriter) Flush() error {
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return fmt.Errorf("writer closed")
	}
	batch := s.buf
	s.buf = nil
	s.since = time.Time{}
	s.mu.Unlock()
	if len(batch) == 0 {
		return nil
	}
	return s.publishReliable(batch, true)
}

// Close 停 timer；尽量 flush 一次，失败则丢弃未发缓冲并退出（不重试、不阻塞关闭）。
func (s *ScriptRabbitWriter) Close() error {
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return nil
	}
	s.closed = true
	batch := s.buf
	s.buf = nil
	s.since = time.Time{}
	s.mu.Unlock()

	select {
	case <-s.done:
	default:
		close(s.done)
	}
	s.wg.Wait()

	var err error
	if len(batch) > 0 {
		// 关闭路径：只尝试一次；发不出去就丢弃，保证能退出
		err = s.pub.PublishBatch(context.Background(), batch)
	}
	s.pub.Close()
	return err
}

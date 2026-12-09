package sink

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"datacenter/engine"

	amqp "github.com/rabbitmq/amqp091-go"
)

// rabbitPublisher 复用于单个下游 worker 的长寿命 AMQP 连接和 Confirm Channel，避免每批重建 TCP 连接。
type rabbitPublisher struct {
	mu     sync.Mutex
	rabbit engine.RabbitAccess
	conn   *amqp.Connection
	ch     *amqp.Channel
}

func newRabbitPublisher(r engine.RabbitAccess) *rabbitPublisher {
	return &rabbitPublisher{rabbit: r}
}

func (p *rabbitPublisher) ensureChannel() (*amqp.Channel, error) {
	if p.conn != nil && !p.conn.IsClosed() && p.ch != nil && !p.ch.IsClosed() {
		return p.ch, nil
	}
	p.resetLocked()
	conn, ch, err := p.rabbit.OpenChannel()
	if err != nil {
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

func (p *rabbitPublisher) resetLocked() {
	if p.ch != nil {
		_ = p.ch.Close()
		p.ch = nil
	}
	if p.conn != nil {
		_ = p.conn.Close()
		p.conn = nil
	}
}

func (p *rabbitPublisher) Close() {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.resetLocked()
}

// writeRabbit 逐行 Publish 到目标 exchange；body 为整行 JSON（含 _op）。
// DstTable 是 exchange；key 模板渲染结果作 routing_key（可空）。
func writeRabbit(ctx context.Context, cfg writerCfg, t *target, rp *rabbitPublisher, rows []row) error {
	if len(rows) == 0 {
		return nil
	}
	// 预先序列化消息体，减少持锁时间。
	type pubItem struct {
		routing string
		body    []byte
	}
	items := make([]pubItem, 0, len(rows))
	for _, r := range rows {
		body, err := json.Marshal(r)
		if err != nil {
			return err
		}
		items = append(items, pubItem{
			routing: renderKey(cfg.KeyTemplate, r),
			body:    body,
		})
	}

	if rp == nil {
		rp = newRabbitPublisher(t.rabbit)
		defer rp.Close()
	}

	rp.mu.Lock()
	defer rp.mu.Unlock()

	ch, err := rp.ensureChannel()
	if err != nil {
		return fmt.Errorf("sink rabbitmq channel on %s: %w", t.name, err)
	}
	exchange := cfg.DstTable
	now := time.Now()
	confirms := make([]*amqp.DeferredConfirmation, 0, len(items))
	for _, it := range items {
		dc, err := ch.PublishWithDeferredConfirmWithContext(ctx, exchange, it.routing, false, false, amqp.Publishing{
			ContentType:  "application/json",
			DeliveryMode: amqp.Persistent,
			Timestamp:    now,
			Body:         it.body,
		})
		if err != nil {
			rp.resetLocked()
			return fmt.Errorf("sink rabbitmq on %s: %w", t.name, err)
		}
		confirms = append(confirms, dc)
	}
	for _, dc := range confirms {
		ok, err := dc.WaitContext(ctx)
		if err != nil {
			rp.resetLocked()
			return fmt.Errorf("sink rabbitmq confirm on %s: %w", t.name, err)
		}
		if !ok {
			rp.resetLocked()
			return fmt.Errorf("sink rabbitmq on %s: broker nacked message", t.name)
		}
	}
	return nil
}

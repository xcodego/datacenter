package sink

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

// writeRabbit 逐行 Publish 到目标 exchange；body 为整行 JSON（含 _op）。
// DstTable 是 exchange；key 模板渲染结果作 routing_key（可空）。
func writeRabbit(ctx context.Context, cfg writerCfg, t *target, rows []row) error {
	if len(rows) == 0 {
		return nil
	}
	conn, ch, err := t.rabbit.OpenChannel()
	if err != nil {
		return fmt.Errorf("sink rabbitmq channel on %s: %w", t.name, err)
	}
	defer conn.Close()
	defer ch.Close()
	if err := ch.Confirm(false); err != nil {
		return fmt.Errorf("sink rabbitmq confirm on %s: %w", t.name, err)
	}
	exchange := cfg.DstTable
	confirms := make([]*amqp.DeferredConfirmation, 0, len(rows))
	for _, r := range rows {
		body, err := json.Marshal(r)
		if err != nil {
			return err
		}
		routing := renderKey(cfg.KeyTemplate, r)
		dc, err := ch.PublishWithDeferredConfirmWithContext(ctx, exchange, routing, false, false, amqp.Publishing{
			ContentType:  "application/json",
			DeliveryMode: amqp.Persistent,
			Timestamp:    time.Now(),
			Body:         body,
		})
		if err != nil {
			return fmt.Errorf("sink rabbitmq on %s: %w", t.name, err)
		}
		confirms = append(confirms, dc)
	}
	for _, dc := range confirms {
		ok, err := dc.WaitContext(ctx)
		if err != nil {
			return fmt.Errorf("sink rabbitmq confirm on %s: %w", t.name, err)
		}
		if !ok {
			return fmt.Errorf("sink rabbitmq on %s: broker nacked message", t.name)
		}
	}
	return nil
}

package sink

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/segmentio/kafka-go"
)

// writeKafka 用下游 worker 持有的长寿命 Writer 写出整行 JSON（含 _op）。
func writeKafka(ctx context.Context, cfg writerCfg, w *kafka.Writer, rows []row) error {
	if w == nil {
		return fmt.Errorf("kafka writer is nil")
	}
	if len(rows) == 0 {
		return nil
	}
	msgs := make([]kafka.Message, 0, len(rows))
	for _, r := range rows {
		val, err := json.Marshal(r)
		if err != nil {
			return err
		}
		msg := kafka.Message{Value: val}
		if key := renderKey(cfg.KeyTemplate, r); key != "" {
			msg.Key = []byte(key)
		}
		msgs = append(msgs, msg)
	}
	return w.WriteMessages(ctx, msgs...)
}

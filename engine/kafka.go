package engine

import (
	"context"
	"crypto/tls"
	"fmt"
	"strings"
	"time"

	"datacenter/app"

	"github.com/segmentio/kafka-go"
)

type kafkaEngine struct {
	name    string
	ds      app.DataSource
	brokers []string
	dialer  *kafka.Dialer
	tls     *tls.Config
	info    map[string]any
}

func newKafka(name string, ds app.DataSource) (*kafkaEngine, error) {
	brokers := splitHosts(ds.Host)
	tlsCfg, err := ds.BuildTLSConfig()
	if err != nil {
		return nil, err
	}
	dialer := &kafka.Dialer{
		Timeout:   10 * time.Second,
		DualStack: true,
		TLS:       tlsCfg,
	}
	_ = name
	return &kafkaEngine{
		name: name, ds: ds, brokers: brokers, dialer: dialer, tls: tlsCfg, info: ds.MaskedInfo(),
	}, nil
}

func (e *kafkaEngine) Name() string         { return e.name }
func (e *kafkaEngine) Type() string         { return e.ds.Type }
func (e *kafkaEngine) Info() map[string]any { return e.info }
func (e *kafkaEngine) Close() error         { return nil }

func (e *kafkaEngine) dial(ctx context.Context) (*kafka.Conn, error) {
	if len(e.brokers) == 0 {
		return nil, fmt.Errorf("no brokers")
	}
	return e.dialer.DialContext(ctx, "tcp", e.brokers[0])
}

func (e *kafkaEngine) Health(ctx context.Context) error {
	conn, err := e.dial(ctx)
	if err != nil {
		return err
	}
	defer conn.Close()
	_, err = conn.Brokers()
	return err
}

func (e *kafkaEngine) Browse(ctx context.Context, path BrowsePath) (*BrowseResult, error) {
	conn, err := e.dial(ctx)
	if err != nil {
		return nil, err
	}
	defer conn.Close()
	partitions, err := conn.ReadPartitions()
	if err != nil {
		return nil, err
	}
	topics := map[string]int{}
	for _, p := range partitions {
		topics[p.Topic]++
	}
	if path.Topic == "" {
		nodes := make([]BrowseNode, 0, len(topics))
		for t, n := range topics {
			nodes = append(nodes, BrowseNode{ID: t, Name: t, Kind: "topic", Leaf: false, Meta: map[string]any{"partitions": n}})
		}
		return &BrowseResult{Nodes: nodes}, nil
	}
	var nodes []BrowseNode
	for _, p := range partitions {
		if p.Topic != path.Topic {
			continue
		}
		nodes = append(nodes, BrowseNode{
			ID: fmt.Sprintf("%s-%d", p.Topic, p.ID), Name: fmt.Sprintf("partition-%d", p.ID),
			Kind: "partition", Leaf: true, Meta: map[string]any{"leader": p.Leader.Host},
		})
	}
	return &BrowseResult{Nodes: nodes}, nil
}

func (e *kafkaEngine) Query(ctx context.Context, req QueryRequest) (*QueryResult, error) {
	topic := req.Topic
	if topic == "" {
		return nil, fmt.Errorf("topic required")
	}
	limit := defaultLimit(req.Limit)
	r := kafka.NewReader(kafka.ReaderConfig{
		Brokers:   e.brokers,
		Topic:     topic,
		Partition: 0,
		MinBytes:  1,
		MaxBytes:  10e6,
		MaxWait:   500 * time.Millisecond,
		Dialer:    e.dialer,
	})
	defer r.Close()
	_ = r.SetOffset(kafka.FirstOffset)
	var rows [][]any
	deadline := time.Now().Add(3 * time.Second)
	for len(rows) < limit && time.Now().Before(deadline) {
		cctx, cancel := context.WithTimeout(ctx, 800*time.Millisecond)
		msg, err := r.ReadMessage(cctx)
		cancel()
		if err != nil {
			break
		}
		rows = append(rows, []any{msg.Partition, msg.Offset, string(msg.Key), string(msg.Value), msg.Time.Format(time.RFC3339)})
	}
	return &QueryResult{
		Columns: []string{"partition", "offset", "key", "value", "time"},
		Rows:    rows,
		Limit:   limit,
	}, nil
}

func (e *kafkaEngine) Mutate(ctx context.Context, req MutateRequest) (*MutateResult, error) {
	topic := req.Topic
	if topic == "" {
		return nil, fmt.Errorf("topic required")
	}
	w := &kafka.Writer{
		Addr:      kafka.TCP(e.brokers...),
		Topic:     topic,
		Balancer:  &kafka.LeastBytes{},
		Transport: &kafka.Transport{TLS: e.tls},
	}
	defer w.Close()
	msg := kafka.Message{Value: []byte(req.Body)}
	if req.Key != "" {
		msg.Key = []byte(req.Key)
	}
	if err := w.WriteMessages(ctx, msg); err != nil {
		return nil, err
	}
	return &MutateResult{Affected: 1, Message: "produced"}, nil
}

func splitHosts(host string) []string {
	parts := strings.Split(host, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

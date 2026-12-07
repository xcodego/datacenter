package engine

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"datacenter/app"

	amqp "github.com/rabbitmq/amqp091-go"
)

type rabbitEngine struct {
	name string
	ds   app.DataSource
	urls []string
	info map[string]any
}

func newRabbitMQ(name string, ds app.DataSource) (*rabbitEngine, error) {
	hosts := splitHosts(ds.Host)
	scheme := "amqp"
	if ds.TLSEnabled() {
		scheme = "amqps"
	}
	urls := make([]string, 0, len(hosts))
	for _, h := range hosts {
		if !strings.Contains(h, "://") {
			u := &url.URL{
				Scheme: scheme,
				User:   url.UserPassword(ds.User, ds.Password),
				Host:   h,
				Path:   "/",
			}
			h = u.String()
		} else if ds.TLSEnabled() && strings.HasPrefix(h, "amqp://") {
			h = "amqps://" + strings.TrimPrefix(h, "amqp://")
		}
		urls = append(urls, h)
	}
	_ = name
	return &rabbitEngine{name: name, ds: ds, urls: urls, info: ds.MaskedInfo()}, nil
}

func (e *rabbitEngine) Name() string         { return e.name }
func (e *rabbitEngine) Type() string         { return e.ds.Type }
func (e *rabbitEngine) Info() map[string]any { return e.info }
func (e *rabbitEngine) Close() error         { return nil }

func (e *rabbitEngine) connect() (*amqp.Connection, error) {
	tlsCfg, err := e.ds.BuildTLSConfig()
	if err != nil {
		return nil, err
	}
	var last error
	for _, u := range e.urls {
		var conn *amqp.Connection
		var dialErr error
		if tlsCfg != nil {
			conn, dialErr = amqp.DialTLS(u, tlsCfg)
		} else {
			conn, dialErr = amqp.Dial(u)
		}
		if dialErr == nil {
			return conn, nil
		}
		last = dialErr
	}
	if last == nil {
		last = fmt.Errorf("no rabbitmq urls")
	}
	return nil, last
}

func (e *rabbitEngine) Health(ctx context.Context) error {
	conn, err := e.connect()
	if err != nil {
		return err
	}
	defer conn.Close()
	ch, err := conn.Channel()
	if err != nil {
		return err
	}
	return ch.Close()
}

func (e *rabbitEngine) Browse(ctx context.Context, path BrowsePath) (*BrowseResult, error) {
	// Prefer management API on 15672 derived from first host when available; fallback to default exchange declare probe.
	host := splitHosts(e.ds.Host)[0]
	hostOnly := host
	if i := strings.LastIndex(host, ":"); i > 0 {
		hostOnly = host[:i]
	}
	mgmtScheme := "http"
	mgmtPort := 15672
	if e.ds.TLSEnabled() {
		mgmtScheme = "https"
		mgmtPort = 15671
	}
	mgmt := fmt.Sprintf("%s://%s:%d/api/queues", mgmtScheme, hostOnly, mgmtPort)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, mgmt, nil)
	if err != nil {
		return nil, err
	}
	req.SetBasicAuth(e.ds.User, e.ds.Password)
	httpClient := http.DefaultClient
	if tlsCfg, err := e.ds.BuildTLSConfig(); err == nil && tlsCfg != nil {
		httpClient = &http.Client{Transport: &http.Transport{TLSClientConfig: tlsCfg}}
	}
	resp, err := httpClient.Do(req)
	if err != nil {
		return &BrowseResult{Nodes: []BrowseNode{{ID: "/", Name: "/", Kind: "vhost", Leaf: false}}}, nil
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 300 {
		return &BrowseResult{Nodes: []BrowseNode{{ID: "/", Name: "/", Kind: "vhost", Leaf: false}}}, nil
	}
	var items []map[string]any
	if err := json.Unmarshal(body, &items); err != nil {
		return nil, err
	}
	nodes := make([]BrowseNode, 0, len(items))
	for _, it := range items {
		name := fmt.Sprint(it["name"])
		vhost := fmt.Sprint(it["vhost"])
		nodes = append(nodes, BrowseNode{
			ID: vhost + "/" + name, Name: name, Kind: "queue", Leaf: true,
			Meta: map[string]any{"vhost": vhost, "messages": it["messages"]},
		})
	}
	return &BrowseResult{Nodes: nodes}, nil
}

func (e *rabbitEngine) Query(ctx context.Context, req QueryRequest) (*QueryResult, error) {
	if req.Queue == "" {
		return nil, fmt.Errorf("queue required")
	}
	conn, err := e.connect()
	if err != nil {
		return nil, err
	}
	defer conn.Close()
	ch, err := conn.Channel()
	if err != nil {
		return nil, err
	}
	defer ch.Close()
	limit := defaultLimit(req.Limit)
	var rows [][]any
	for i := 0; i < limit; i++ {
		msg, ok, err := ch.Get(req.Queue, false)
		if err != nil {
			return nil, err
		}
		if !ok {
			break
		}
		rows = append(rows, []any{msg.Exchange, msg.RoutingKey, string(msg.Body), msg.ContentType})
		_ = msg.Nack(false, true) // requeue so preview is non-destructive
	}
	return &QueryResult{Columns: []string{"exchange", "routing_key", "body", "content_type"}, Rows: rows, Limit: limit}, nil
}

func (e *rabbitEngine) Mutate(ctx context.Context, req MutateRequest) (*MutateResult, error) {
	if req.Queue == "" && req.Key == "" {
		return nil, fmt.Errorf("queue or routing key required")
	}
	conn, err := e.connect()
	if err != nil {
		return nil, err
	}
	defer conn.Close()
	ch, err := conn.Channel()
	if err != nil {
		return nil, err
	}
	defer ch.Close()
	pub := amqp.Publishing{
		ContentType: req.ContentType,
		Body:        []byte(req.Body),
		Timestamp:   time.Now(),
	}
	if pub.ContentType == "" {
		pub.ContentType = "text/plain"
	}
	routingKey := req.Key
	if routingKey == "" {
		routingKey = req.Queue
	}
	if err := ch.PublishWithContext(ctx, "", routingKey, false, false, pub); err != nil {
		return nil, err
	}
	return &MutateResult{Affected: 1, Message: "published"}, nil
}

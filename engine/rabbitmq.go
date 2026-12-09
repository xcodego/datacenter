package engine

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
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
	hosts := ds.Addrs()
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

func (e *rabbitEngine) vhost(path BrowsePath) string {
	if strings.TrimSpace(path.VHost) != "" {
		return path.VHost
	}
	if strings.TrimSpace(e.ds.Database) != "" {
		return e.ds.Database
	}
	return "/"
}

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

func (e *rabbitEngine) mgmtBase() (string, error) {
	host := e.ds.Addr()
	if host == "" {
		return "", fmt.Errorf("no rabbitmq host")
	}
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
	return fmt.Sprintf("%s://%s:%d", mgmtScheme, hostOnly, mgmtPort), nil
}

func (e *rabbitEngine) mgmtClient() *http.Client {
	httpClient := &http.Client{Timeout: 15 * time.Second}
	if tlsCfg, err := e.ds.BuildTLSConfig(); err == nil && tlsCfg != nil {
		httpClient.Transport = &http.Transport{TLSClientConfig: tlsCfg}
	}
	return httpClient
}

func (e *rabbitEngine) mgmtDo(ctx context.Context, method, apiPath string, body any) ([]byte, int, error) {
	base, err := e.mgmtBase()
	if err != nil {
		return nil, 0, err
	}
	var reader io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return nil, 0, err
		}
		reader = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, base+apiPath, reader)
	if err != nil {
		return nil, 0, err
	}
	req.SetBasicAuth(e.ds.User, e.ds.Password)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := e.mgmtClient().Do(req)
	if err != nil {
		return nil, 0, fmt.Errorf("management API unreachable (%s): %w", base, err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	return raw, resp.StatusCode, nil
}

func mgmtPathEscape(s string) string {
	return url.PathEscape(s)
}

func (e *rabbitEngine) Browse(ctx context.Context, path BrowsePath) (*BrowseResult, error) {
	kind := strings.ToLower(strings.TrimSpace(path.Kind))
	vhost := e.vhost(path)
	switch {
	case kind == "exchange" || kind == "exchanges" || path.Exchange != "":
		if path.Exchange != "" {
			return e.browseExchange(ctx, vhost, path.Exchange)
		}
		return e.browseExchanges(ctx, vhost)
	case path.Queue != "" || kind == "queue" || kind == "queues":
		if path.Queue != "" {
			return e.browseQueue(ctx, vhost, path.Queue)
		}
		return e.browseQueues(ctx, vhost)
	default:
		return e.browseQueues(ctx, vhost)
	}
}

func rmqQueueStatsMeta(it map[string]any) map[string]any {
	stats, _ := it["message_stats"].(map[string]any)
	if stats == nil {
		stats = map[string]any{}
	}
	publishRate := rmqRateFromDetails(stats["publish_details"])
	deliverRate := rmqRateFromDetails(stats["deliver_details"])
	deliverGetRate := rmqRateFromDetails(stats["deliver_get_details"])
	ackRate := rmqRateFromDetails(stats["ack_details"])
	getRate := rmqRateFromDetails(stats["get_details"])
	msgRate := rmqRateFromDetails(it["messages_details"])
	readyRate := rmqRateFromDetails(it["messages_ready_details"])
	unackedRate := rmqRateFromDetails(it["messages_unacknowledged_details"])
	// 导航主速率：优先消息数变化速率，否则发布/投递
	messageRate := msgRate
	if messageRate <= 0 {
		messageRate = publishRate
	}
	if messageRate <= 0 {
		messageRate = deliverGetRate
	}
	if messageRate <= 0 {
		messageRate = deliverRate
	}
	return map[string]any{
		"messages":              rmqNum(it["messages"]),
		"messages_ready":        rmqNum(it["messages_ready"]),
		"messages_unacked":      rmqNum(it["messages_unacknowledged"]),
		"consumers":             rmqNum(it["consumers"]),
		"messages_rate":         msgRate,
		"messages_ready_rate":   readyRate,
		"messages_unacked_rate": unackedRate,
		"publish":               rmqNum(stats["publish"]),
		"publish_rate":          publishRate,
		"deliver":               rmqNum(stats["deliver"]),
		"deliver_rate":          deliverRate,
		"deliver_get":           rmqNum(stats["deliver_get"]),
		"deliver_get_rate":      deliverGetRate,
		"ack":                   rmqNum(stats["ack"]),
		"ack_rate":              ackRate,
		"get":                   rmqNum(stats["get"]),
		"get_rate":              getRate,
		"message_rate":          messageRate,
	}
}

func (e *rabbitEngine) browseQueues(ctx context.Context, vhost string) (*BrowseResult, error) {
	api := "/api/queues/" + mgmtPathEscape(vhost) + rmqMsgRatesQuery
	raw, code, err := e.mgmtDo(ctx, http.MethodGet, api, nil)
	if err != nil {
		return nil, err
	}
	if code >= 300 {
		return nil, fmt.Errorf("list queues failed: HTTP %d: %s", code, strings.TrimSpace(string(raw)))
	}
	var items []map[string]any
	if err := json.Unmarshal(raw, &items); err != nil {
		return nil, err
	}
	nodes := make([]BrowseNode, 0, len(items))
	for _, it := range items {
		name := fmt.Sprint(it["name"])
		vh := fmt.Sprint(it["vhost"])
		if vh == "" {
			vh = vhost
		}
		meta := map[string]any{
			"vhost":       vh,
			"name":        name,
			"durable":     it["durable"],
			"auto_delete": it["auto_delete"],
			"exclusive":   it["exclusive"],
			"state":       it["state"],
			"type":        it["type"],
		}
		for k, v := range rmqQueueStatsMeta(it) {
			meta[k] = v
		}
		nodes = append(nodes, BrowseNode{
			ID:   vh + "/" + name,
			Name: name,
			Kind: "queue",
			Leaf: true,
			Meta: meta,
		})
	}
	sort.Slice(nodes, func(i, j int) bool { return nodes[i].Name < nodes[j].Name })
	return &BrowseResult{Nodes: nodes}, nil
}

func (e *rabbitEngine) browseQueue(ctx context.Context, vhost, queue string) (*BrowseResult, error) {
	api := "/api/queues/" + mgmtPathEscape(vhost) + "/" + mgmtPathEscape(queue) + rmqMsgRatesQuery
	raw, code, err := e.mgmtDo(ctx, http.MethodGet, api, nil)
	if err != nil {
		return nil, err
	}
	if code >= 300 {
		return nil, fmt.Errorf("queue detail failed: HTTP %d: %s", code, strings.TrimSpace(string(raw)))
	}
	var it map[string]any
	if err := json.Unmarshal(raw, &it); err != nil {
		return nil, err
	}
	infoMeta := map[string]any{
		"vhost":       vhost,
		"name":        queue,
		"durable":     it["durable"],
		"auto_delete": it["auto_delete"],
		"exclusive":   it["exclusive"],
		"arguments":   it["arguments"],
		"state":       it["state"],
		"memory":      it["memory"],
		"node":        it["node"],
		"type":        it["type"],
	}
	for k, v := range rmqQueueStatsMeta(it) {
		infoMeta[k] = v
	}
	nodes := []BrowseNode{{
		ID:   vhost + "/" + queue,
		Name: queue,
		Kind: "queue_info",
		Leaf: true,
		Meta: infoMeta,
	}}

	// 不能基于带 query 的 api 拼接路径，否则会变成 ...?msg_rates.../bindings
	bindAPI := "/api/queues/" + mgmtPathEscape(vhost) + "/" + mgmtPathEscape(queue) + "/bindings"
	bindRaw, bindCode, bindErr := e.mgmtDo(ctx, http.MethodGet, bindAPI, nil)
	if bindErr == nil && bindCode < 300 {
		var binds []map[string]any
		if err := json.Unmarshal(bindRaw, &binds); err == nil {
			for i, b := range binds {
				src := fmt.Sprint(b["source"])
				rk := fmt.Sprint(b["routing_key"])
				dst := fmt.Sprint(b["destination"])
				nodes = append(nodes, BrowseNode{
					ID:   fmt.Sprintf("%s/%s/binding/%d", vhost, queue, i),
					Name: src + " → " + dst,
					Kind: "binding",
					Leaf: true,
					Meta: map[string]any{
						"source":           src,
						"destination":      dst,
						"destination_type": b["destination_type"],
						"routing_key":      rk,
						"arguments":        b["arguments"],
						"properties_key":   b["properties_key"],
						"vhost":            vhost,
					},
				})
			}
		}
	}
	return &BrowseResult{Nodes: nodes}, nil
}

const rmqMsgRatesQuery = "?msg_rates_age=60&msg_rates_incr=5"

func rmqRateFromDetails(v any) float64 {
	m, ok := v.(map[string]any)
	if !ok || m == nil {
		return 0
	}
	switch n := m["rate"].(type) {
	case float64:
		return n
	case json.Number:
		f, _ := n.Float64()
		return f
	case int:
		return float64(n)
	case int64:
		return float64(n)
	default:
		return 0
	}
}

func rmqNum(v any) float64 {
	switch n := v.(type) {
	case float64:
		return n
	case json.Number:
		f, _ := n.Float64()
		return f
	case int:
		return float64(n)
	case int64:
		return float64(n)
	default:
		return 0
	}
}

func rmqExchangeStatsMeta(it map[string]any) map[string]any {
	stats, _ := it["message_stats"].(map[string]any)
	if stats == nil {
		stats = map[string]any{}
	}
	inRate := rmqRateFromDetails(stats["publish_in_details"])
	outRate := rmqRateFromDetails(stats["publish_out_details"])
	return map[string]any{
		"publish_in":       rmqNum(stats["publish_in"]),
		"publish_out":      rmqNum(stats["publish_out"]),
		"publish_in_rate":  inRate,
		"publish_out_rate": outRate,
		// message_rate: 展示用主速率（入站优先，否则出站）
		"message_rate": inRate,
	}
}

func (e *rabbitEngine) browseExchanges(ctx context.Context, vhost string) (*BrowseResult, error) {
	api := "/api/exchanges/" + mgmtPathEscape(vhost) + rmqMsgRatesQuery
	raw, code, err := e.mgmtDo(ctx, http.MethodGet, api, nil)
	if err != nil {
		return nil, err
	}
	if code >= 300 {
		return nil, fmt.Errorf("list exchanges failed: HTTP %d: %s", code, strings.TrimSpace(string(raw)))
	}
	var items []map[string]any
	if err := json.Unmarshal(raw, &items); err != nil {
		return nil, err
	}
	nodes := make([]BrowseNode, 0, len(items))
	for _, it := range items {
		name := fmt.Sprint(it["name"])
		display := name
		if display == "" {
			display = "(default)"
		}
		vh := fmt.Sprint(it["vhost"])
		if vh == "" {
			vh = vhost
		}
		meta := map[string]any{
			"vhost":       vh,
			"name":        name,
			"type":        it["type"],
			"durable":     it["durable"],
			"auto_delete": it["auto_delete"],
			"internal":    it["internal"],
		}
		for k, v := range rmqExchangeStatsMeta(it) {
			meta[k] = v
		}
		nodes = append(nodes, BrowseNode{
			ID:   vh + "/" + name,
			Name: display,
			Kind: "exchange",
			Leaf: true,
			Meta: meta,
		})
	}
	sort.Slice(nodes, func(i, j int) bool { return nodes[i].Name < nodes[j].Name })
	return &BrowseResult{Nodes: nodes}, nil
}

func (e *rabbitEngine) browseExchange(ctx context.Context, vhost, exchange string) (*BrowseResult, error) {
	api := "/api/exchanges/" + mgmtPathEscape(vhost) + "/" + mgmtPathEscape(exchange) + rmqMsgRatesQuery
	raw, code, err := e.mgmtDo(ctx, http.MethodGet, api, nil)
	if err != nil {
		return nil, err
	}
	if code >= 300 {
		return nil, fmt.Errorf("exchange detail failed: HTTP %d: %s", code, strings.TrimSpace(string(raw)))
	}
	var it map[string]any
	if err := json.Unmarshal(raw, &it); err != nil {
		return nil, err
	}
	display := exchange
	if display == "" {
		display = "(default)"
	}
	infoMeta := map[string]any{
		"vhost":       vhost,
		"name":        exchange,
		"type":        it["type"],
		"durable":     it["durable"],
		"auto_delete": it["auto_delete"],
		"internal":    it["internal"],
		"arguments":   it["arguments"],
	}
	for k, v := range rmqExchangeStatsMeta(it) {
		infoMeta[k] = v
	}
	nodes := []BrowseNode{{
		ID:   vhost + "/" + exchange,
		Name: display,
		Kind: "exchange_info",
		Leaf: true,
		Meta: infoMeta,
	}}

	// 不能基于带 query 的 api 拼接路径，否则会变成 ...?msg_rates.../bindings/source
	bindAPI := "/api/exchanges/" + mgmtPathEscape(vhost) + "/" + mgmtPathEscape(exchange) + "/bindings/source"
	bindRaw, bindCode, bindErr := e.mgmtDo(ctx, http.MethodGet, bindAPI, nil)
	if bindErr == nil && bindCode < 300 {
		var binds []map[string]any
		if err := json.Unmarshal(bindRaw, &binds); err == nil {
			for i, b := range binds {
				dst := fmt.Sprint(b["destination"])
				rk := fmt.Sprint(b["routing_key"])
				nodes = append(nodes, BrowseNode{
					ID:   fmt.Sprintf("%s/%s/binding/%d", vhost, exchange, i),
					Name: exchange + " → " + dst,
					Kind: "binding",
					Leaf: true,
					Meta: map[string]any{
						"source":           exchange,
						"destination":      dst,
						"destination_type": b["destination_type"],
						"routing_key":      rk,
						"arguments":        b["arguments"],
						"properties_key":   b["properties_key"],
						"vhost":            vhost,
					},
				})
			}
		}
	}
	return &BrowseResult{Nodes: nodes}, nil
}

const rmqPullBatchMax = 1000

func (e *rabbitEngine) Query(ctx context.Context, req QueryRequest) (*QueryResult, error) {
	queue := strings.TrimSpace(req.Queue)
	if queue == "" {
		return nil, fmt.Errorf("queue required")
	}
	vhost := strings.TrimSpace(req.Database)
	if vhost == "" {
		vhost = strings.TrimSpace(e.ds.Database)
	}
	if vhost == "" {
		vhost = "/"
	}
	cmd := strings.ToLower(strings.TrimSpace(req.Command))
	destructive := cmd == "ack" || cmd == "consume"
	if destructive {
		target := req.Limit
		if target <= 0 {
			target = 50
		}
		return e.consumeAckLoop(ctx, vhost, queue, target)
	}
	limit := defaultLimit(req.Limit)
	if limit <= 0 {
		limit = 50
	}
	rows, err := e.pullQueueBatch(ctx, vhost, queue, limit, false)
	if err != nil {
		return nil, err
	}
	return &QueryResult{
		Columns: []string{"exchange", "routing_key", "body", "content_type", "message_count", "redelivered"},
		Rows:    rows,
		Limit:   limit,
		HasMore: len(rows) >= limit,
	}, nil
}

// consumeAckLoop 拉模式循环：每批最多 1000，ACK 后再拉，直到达到 target 或队列空。
func (e *rabbitEngine) consumeAckLoop(ctx context.Context, vhost, queue string, target int) (*QueryResult, error) {
	total := 0
	var lastRows [][]any
	for total < target {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		batch := rmqPullBatchMax
		if rem := target - total; rem < batch {
			batch = rem
		}
		rows, err := e.pullQueueBatch(ctx, vhost, queue, batch, true)
		if err != nil {
			return nil, err
		}
		if len(rows) == 0 {
			break
		}
		total += len(rows)
		lastRows = rows
		if len(rows) < batch {
			break
		}
	}
	// UI 只保留最后一批样本（最多 50），避免大结果撑爆前端
	sample := lastRows
	if len(sample) > 50 {
		sample = sample[len(sample)-50:]
	}
	return &QueryResult{
		Columns: []string{"exchange", "routing_key", "body", "content_type", "message_count", "redelivered"},
		Rows:    sample,
		Limit:   target,
		HasMore: false,
		Message: fmt.Sprintf("consumed and acked %d message(s)", total),
		Raw: map[string]any{
			"acked":       total,
			"requested":   target,
			"batch_max":   rmqPullBatchMax,
			"sample_rows": len(sample),
		},
	}, nil
}

func rmqRowsFromMgmtMsgs(msgs []map[string]any) [][]any {
	rows := make([][]any, 0, len(msgs))
	for _, m := range msgs {
		payload := m["payload"]
		props, _ := m["properties"].(map[string]any)
		ct := ""
		if props != nil {
			ct = fmt.Sprint(props["content_type"])
		}
		rows = append(rows, []any{
			m["exchange"],
			m["routing_key"],
			payload,
			ct,
			m["message_count"],
			m["redelivered"],
		})
	}
	return rows
}

// pullQueueBatch 一次拉取 count 条；ack=true 时破坏性 ACK，否则 requeue 预览。
func (e *rabbitEngine) pullQueueBatch(ctx context.Context, vhost, queue string, count int, ack bool) ([][]any, error) {
	if count <= 0 {
		return nil, nil
	}
	ackmode := "ack_requeue_true"
	if ack {
		ackmode = "ack_requeue_false"
	}
	api := "/api/queues/" + mgmtPathEscape(vhost) + "/" + mgmtPathEscape(queue) + "/get"
	body := map[string]any{
		"count":    count,
		"ackmode":  ackmode,
		"encoding": "auto",
	}
	raw, code, err := e.mgmtDo(ctx, http.MethodPost, api, body)
	if err == nil && code < 300 {
		var msgs []map[string]any
		if err := json.Unmarshal(raw, &msgs); err == nil {
			return rmqRowsFromMgmtMsgs(msgs), nil
		}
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
	rows := make([][]any, 0, count)
	for i := 0; i < count; i++ {
		if err := ctx.Err(); err != nil {
			return rows, err
		}
		msg, ok, err := ch.Get(queue, false)
		if err != nil {
			return nil, err
		}
		if !ok {
			break
		}
		rows = append(rows, []any{msg.Exchange, msg.RoutingKey, string(msg.Body), msg.ContentType, nil, msg.Redelivered})
		if ack {
			_ = msg.Ack(false)
		} else {
			_ = msg.Nack(false, true)
		}
	}
	return rows, nil
}

func (e *rabbitEngine) Mutate(ctx context.Context, req MutateRequest) (*MutateResult, error) {
	op := strings.TrimSpace(strings.ToLower(req.Op))
	switch op {
	case "", "publish":
		return e.publishMessage(ctx, req)
	case "create_queue":
		return e.createQueue(ctx, req)
	case "delete_queue":
		return e.deleteQueue(ctx, req)
	case "purge_queue":
		return e.purgeQueue(ctx, req)
	case "create_exchange":
		return e.createExchange(ctx, req)
	case "delete_exchange":
		return e.deleteExchange(ctx, req)
	case "bind":
		return e.bind(ctx, req)
	case "unbind":
		return e.unbind(ctx, req)
	default:
		return nil, fmt.Errorf("unsupported rabbitmq op: %s", req.Op)
	}
}

func (e *rabbitEngine) resolveVHost(req MutateRequest) string {
	if strings.TrimSpace(req.Database) != "" {
		return req.Database
	}
	if strings.TrimSpace(e.ds.Database) != "" {
		return e.ds.Database
	}
	return "/"
}

func (e *rabbitEngine) createQueue(ctx context.Context, req MutateRequest) (*MutateResult, error) {
	queue := strings.TrimSpace(req.Queue)
	if queue == "" {
		return nil, fmt.Errorf("queue required")
	}
	vhost := e.resolveVHost(req)
	durable, autoDelete, exclusive := true, false, false
	args := map[string]any{}
	if len(req.Document) > 0 {
		var wrap struct {
			Durable    *bool          `json:"durable"`
			AutoDelete *bool          `json:"auto_delete"`
			Exclusive  *bool          `json:"exclusive"`
			Arguments  map[string]any `json:"arguments"`
		}
		if err := json.Unmarshal(req.Document, &wrap); err != nil {
			return nil, fmt.Errorf("document must be {durable,auto_delete,exclusive,arguments}: %w", err)
		}
		if wrap.Durable != nil {
			durable = *wrap.Durable
		}
		if wrap.AutoDelete != nil {
			autoDelete = *wrap.AutoDelete
		}
		if wrap.Exclusive != nil {
			exclusive = *wrap.Exclusive
		}
		if wrap.Arguments != nil {
			args = wrap.Arguments
		}
	}
	api := "/api/queues/" + mgmtPathEscape(vhost) + "/" + mgmtPathEscape(queue)
	raw, code, err := e.mgmtDo(ctx, http.MethodPut, api, map[string]any{
		"durable":     durable,
		"auto_delete": autoDelete,
		"exclusive":   exclusive,
		"arguments":   args,
	})
	if err != nil {
		return nil, err
	}
	if code >= 300 {
		return nil, fmt.Errorf("create queue failed: HTTP %d: %s", code, strings.TrimSpace(string(raw)))
	}
	return &MutateResult{Affected: 1, Message: "queue created"}, nil
}

func (e *rabbitEngine) deleteQueue(ctx context.Context, req MutateRequest) (*MutateResult, error) {
	queue := strings.TrimSpace(req.Queue)
	if queue == "" {
		return nil, fmt.Errorf("queue required")
	}
	vhost := e.resolveVHost(req)
	// 删 queue 不得顺带删掉 exchange：auto_delete exchange 在失去最后一个 binding 时会被 broker 自动删，
	// 先把这类 exchange 重建为 auto_delete=false 再删 queue。
	if err := e.preserveAutoDeleteExchangesBeforeQueueDelete(ctx, vhost, queue); err != nil {
		return nil, err
	}
	api := "/api/queues/" + mgmtPathEscape(vhost) + "/" + mgmtPathEscape(queue)
	raw, code, err := e.mgmtDo(ctx, http.MethodDelete, api, nil)
	if err != nil {
		return nil, err
	}
	if code >= 300 {
		return nil, fmt.Errorf("delete queue failed: HTTP %d: %s", code, strings.TrimSpace(string(raw)))
	}
	return &MutateResult{Affected: 1, Message: "queue deleted"}, nil
}

// preserveAutoDeleteExchangesBeforeQueueDelete 避免删 queue 触发 auto_delete exchange 被 broker 清掉。
func (e *rabbitEngine) preserveAutoDeleteExchangesBeforeQueueDelete(ctx context.Context, vhost, queue string) error {
	bindAPI := "/api/queues/" + mgmtPathEscape(vhost) + "/" + mgmtPathEscape(queue) + "/bindings"
	raw, code, err := e.mgmtDo(ctx, http.MethodGet, bindAPI, nil)
	if err != nil || code >= 300 {
		return nil
	}
	var binds []map[string]any
	if err := json.Unmarshal(raw, &binds); err != nil {
		return nil
	}
	seen := map[string]struct{}{}
	for _, b := range binds {
		src := strings.TrimSpace(fmt.Sprint(b["source"]))
		if src == "" || strings.HasPrefix(src, "amq.") {
			continue
		}
		if _, ok := seen[src]; ok {
			continue
		}
		seen[src] = struct{}{}
		if err := e.ensureExchangeSurvivesQueueDelete(ctx, vhost, src, queue); err != nil {
			return err
		}
	}
	return nil
}

func (e *rabbitEngine) ensureExchangeSurvivesQueueDelete(ctx context.Context, vhost, exchange, dyingQueue string) error {
	exAPI := "/api/exchanges/" + mgmtPathEscape(vhost) + "/" + mgmtPathEscape(exchange)
	raw, code, err := e.mgmtDo(ctx, http.MethodGet, exAPI, nil)
	if err != nil || code >= 300 {
		return nil
	}
	var it map[string]any
	if err := json.Unmarshal(raw, &it); err != nil {
		return nil
	}
	autoDel, _ := it["auto_delete"].(bool)
	if !autoDel {
		return nil
	}

	bindAPI := exAPI + "/bindings/source"
	bindRaw, bindCode, bindErr := e.mgmtDo(ctx, http.MethodGet, bindAPI, nil)
	if bindErr != nil || bindCode >= 300 {
		return nil
	}
	var binds []map[string]any
	_ = json.Unmarshal(bindRaw, &binds)

	others := make([]map[string]any, 0, len(binds))
	for _, b := range binds {
		dst := fmt.Sprint(b["destination"])
		dstType := fmt.Sprint(b["destination_type"])
		if dstType == "queue" && dst == dyingQueue {
			continue
		}
		others = append(others, b)
	}
	if len(others) > 0 {
		// 还有其它 binding，删本 queue 不会触发 exchange auto_delete
		return nil
	}

	exType := strings.TrimSpace(fmt.Sprint(it["type"]))
	if exType == "" {
		exType = "direct"
	}
	durable, _ := it["durable"].(bool)
	internal, _ := it["internal"].(bool)
	args, _ := it["arguments"].(map[string]any)
	if args == nil {
		args = map[string]any{}
	}

	// 删 exchange 不会删 queue；再以 auto_delete=false 重建，保留 exchange 本体。
	if _, delCode, delErr := e.mgmtDo(ctx, http.MethodDelete, exAPI, nil); delErr != nil {
		return delErr
	} else if delCode >= 300 && delCode != http.StatusNotFound {
		return fmt.Errorf("preserve exchange %s: delete failed: HTTP %d", exchange, delCode)
	}
	putRaw, putCode, putErr := e.mgmtDo(ctx, http.MethodPut, exAPI, map[string]any{
		"type":        exType,
		"durable":     durable,
		"auto_delete": false,
		"internal":    internal,
		"arguments":   args,
	})
	if putErr != nil {
		return putErr
	}
	if putCode >= 300 {
		return fmt.Errorf("preserve exchange %s: recreate failed: HTTP %d: %s", exchange, putCode, strings.TrimSpace(string(putRaw)))
	}
	for _, b := range others {
		dst := fmt.Sprint(b["destination"])
		dstType := fmt.Sprint(b["destination_type"])
		rk := fmt.Sprint(b["routing_key"])
		bargs, _ := b["arguments"].(map[string]any)
		if bargs == nil {
			bargs = map[string]any{}
		}
		destKind := "q"
		if dstType == "exchange" {
			destKind = "e"
		}
		api := fmt.Sprintf("/api/bindings/%s/e/%s/%s/%s",
			mgmtPathEscape(vhost), mgmtPathEscape(exchange), destKind, mgmtPathEscape(dst))
		_, _, _ = e.mgmtDo(ctx, http.MethodPost, api, map[string]any{
			"routing_key": rk,
			"arguments":   bargs,
		})
	}
	return nil
}

func (e *rabbitEngine) purgeQueue(ctx context.Context, req MutateRequest) (*MutateResult, error) {
	queue := strings.TrimSpace(req.Queue)
	if queue == "" {
		return nil, fmt.Errorf("queue required")
	}
	vhost := e.resolveVHost(req)
	api := "/api/queues/" + mgmtPathEscape(vhost) + "/" + mgmtPathEscape(queue) + "/contents"
	raw, code, err := e.mgmtDo(ctx, http.MethodDelete, api, nil)
	if err != nil {
		return nil, err
	}
	if code >= 300 {
		return nil, fmt.Errorf("purge queue failed: HTTP %d: %s", code, strings.TrimSpace(string(raw)))
	}
	return &MutateResult{Affected: 1, Message: "queue purged"}, nil
}

func (e *rabbitEngine) createExchange(ctx context.Context, req MutateRequest) (*MutateResult, error) {
	exchange := strings.TrimSpace(req.Exchange)
	if exchange == "" {
		exchange = strings.TrimSpace(req.Topic)
	}
	if len(req.Document) > 0 {
		var wrap struct {
			Name string `json:"name"`
		}
		_ = json.Unmarshal(req.Document, &wrap)
		if strings.TrimSpace(wrap.Name) != "" {
			exchange = strings.TrimSpace(wrap.Name)
		}
	}
	if exchange == "" {
		return nil, fmt.Errorf("exchange name required")
	}
	vhost := e.resolveVHost(req)
	exType := "direct"
	durable, autoDelete, internal := true, false, false
	args := map[string]any{}
	if len(req.Document) > 0 {
		var wrap struct {
			Type       string         `json:"type"`
			Durable    *bool          `json:"durable"`
			AutoDelete *bool          `json:"auto_delete"`
			Internal   *bool          `json:"internal"`
			Arguments  map[string]any `json:"arguments"`
		}
		if err := json.Unmarshal(req.Document, &wrap); err != nil {
			return nil, fmt.Errorf("document must be {type,durable,auto_delete,internal,arguments}: %w", err)
		}
		if strings.TrimSpace(wrap.Type) != "" {
			exType = strings.TrimSpace(wrap.Type)
		}
		if wrap.Durable != nil {
			durable = *wrap.Durable
		}
		if wrap.AutoDelete != nil {
			autoDelete = *wrap.AutoDelete
		}
		if wrap.Internal != nil {
			internal = *wrap.Internal
		}
		if wrap.Arguments != nil {
			args = wrap.Arguments
		}
	}
	api := "/api/exchanges/" + mgmtPathEscape(vhost) + "/" + mgmtPathEscape(exchange)
	raw, code, err := e.mgmtDo(ctx, http.MethodPut, api, map[string]any{
		"type":        exType,
		"durable":     durable,
		"auto_delete": autoDelete,
		"internal":    internal,
		"arguments":   args,
	})
	if err != nil {
		return nil, err
	}
	if code >= 300 {
		return nil, fmt.Errorf("create exchange failed: HTTP %d: %s", code, strings.TrimSpace(string(raw)))
	}
	return &MutateResult{Affected: 1, Message: fmt.Sprintf("exchange created (type=%s)", exType)}, nil
}

func (e *rabbitEngine) deleteExchange(ctx context.Context, req MutateRequest) (*MutateResult, error) {
	exchange := strings.TrimSpace(req.Exchange)
	if exchange == "" {
		exchange = strings.TrimSpace(req.Topic)
	}
	if exchange == "" && len(req.Document) > 0 {
		var wrap struct {
			Name string `json:"name"`
		}
		_ = json.Unmarshal(req.Document, &wrap)
		exchange = strings.TrimSpace(wrap.Name)
	}
	if exchange == "" {
		return nil, fmt.Errorf("exchange name required")
	}
	// 只删 exchange（及其 binding），绝不删除同名或已绑定的 queue。
	vhost := e.resolveVHost(req)
	api := "/api/exchanges/" + mgmtPathEscape(vhost) + "/" + mgmtPathEscape(exchange)
	raw, code, err := e.mgmtDo(ctx, http.MethodDelete, api, nil)
	if err != nil {
		return nil, err
	}
	if code >= 300 {
		return nil, fmt.Errorf("delete exchange failed: HTTP %d: %s", code, strings.TrimSpace(string(raw)))
	}
	return &MutateResult{Affected: 1, Message: "exchange deleted"}, nil
}

func (e *rabbitEngine) bind(ctx context.Context, req MutateRequest) (*MutateResult, error) {
	vhost := e.resolveVHost(req)
	source, destination, destType, routingKey := "", "", "queue", ""
	args := map[string]any{}
	if len(req.Document) > 0 {
		var wrap struct {
			Source          string         `json:"source"`
			Destination     string         `json:"destination"`
			DestinationType string         `json:"destination_type"`
			RoutingKey      string         `json:"routing_key"`
			Arguments       map[string]any `json:"arguments"`
		}
		if err := json.Unmarshal(req.Document, &wrap); err != nil {
			return nil, fmt.Errorf("document must contain source/destination: %w", err)
		}
		source = strings.TrimSpace(wrap.Source)
		destination = strings.TrimSpace(wrap.Destination)
		if strings.TrimSpace(wrap.DestinationType) != "" {
			destType = strings.TrimSpace(wrap.DestinationType)
		}
		routingKey = wrap.RoutingKey
		if wrap.Arguments != nil {
			args = wrap.Arguments
		}
	}
	if source == "" {
		source = strings.TrimSpace(req.Exchange)
	}
	if source == "" {
		source = strings.TrimSpace(req.Topic)
	}
	if destination == "" {
		destination = strings.TrimSpace(req.Queue)
	}
	if source == "" || destination == "" {
		return nil, fmt.Errorf("source and destination required")
	}
	if req.Key != "" && routingKey == "" {
		routingKey = req.Key
	}
	destKind := "q"
	if destType == "exchange" {
		destKind = "e"
	}
	api := fmt.Sprintf("/api/bindings/%s/e/%s/%s/%s",
		mgmtPathEscape(vhost), mgmtPathEscape(source), destKind,
		mgmtPathEscape(destination),
	)
	raw, code, err := e.mgmtDo(ctx, http.MethodPost, api, map[string]any{
		"routing_key": routingKey,
		"arguments":   args,
	})
	if err != nil {
		return nil, err
	}
	if code >= 300 {
		return nil, fmt.Errorf("bind failed: HTTP %d: %s", code, strings.TrimSpace(string(raw)))
	}
	return &MutateResult{Affected: 1, Message: "bound"}, nil
}

func (e *rabbitEngine) unbind(ctx context.Context, req MutateRequest) (*MutateResult, error) {
	vhost := e.resolveVHost(req)
	source, destination, destType, propsKey := "", "", "queue", ""
	if len(req.Document) > 0 {
		var wrap struct {
			Source          string `json:"source"`
			Destination     string `json:"destination"`
			DestinationType string `json:"destination_type"`
			PropertiesKey   string `json:"properties_key"`
			RoutingKey      string `json:"routing_key"`
		}
		if err := json.Unmarshal(req.Document, &wrap); err != nil {
			return nil, fmt.Errorf("document must contain source/destination/properties_key: %w", err)
		}
		source = strings.TrimSpace(wrap.Source)
		destination = strings.TrimSpace(wrap.Destination)
		if strings.TrimSpace(wrap.DestinationType) != "" {
			destType = strings.TrimSpace(wrap.DestinationType)
		}
		propsKey = wrap.PropertiesKey
		if propsKey == "" {
			propsKey = wrap.RoutingKey
		}
	}
	if source == "" {
		source = strings.TrimSpace(req.Exchange)
	}
	if source == "" {
		source = strings.TrimSpace(req.Topic)
	}
	if destination == "" {
		destination = strings.TrimSpace(req.Queue)
	}
	if propsKey == "" {
		propsKey = req.Key
	}
	if source == "" || destination == "" {
		return nil, fmt.Errorf("source and destination required")
	}
	if propsKey == "" {
		propsKey = "~"
	}
	kind := "q"
	if destType == "exchange" {
		kind = "e"
	}
	api := fmt.Sprintf("/api/bindings/%s/e/%s/%s/%s/%s",
		mgmtPathEscape(vhost), mgmtPathEscape(source), kind,
		mgmtPathEscape(destination), mgmtPathEscape(propsKey),
	)
	raw, code, err := e.mgmtDo(ctx, http.MethodDelete, api, nil)
	if err != nil {
		return nil, err
	}
	if code >= 300 {
		return nil, fmt.Errorf("unbind failed: HTTP %d: %s", code, strings.TrimSpace(string(raw)))
	}
	return &MutateResult{Affected: 1, Message: "unbound"}, nil
}

func (e *rabbitEngine) publishMessage(ctx context.Context, req MutateRequest) (*MutateResult, error) {
	vhost := e.resolveVHost(req)
	exchange := strings.TrimSpace(req.Exchange)
	if exchange == "" {
		exchange = strings.TrimSpace(req.Topic)
	}
	routingKey := req.Key
	if routingKey == "" {
		routingKey = req.Queue
	}
	payload := req.Body
	props := map[string]any{}
	if req.ContentType != "" {
		props["content_type"] = req.ContentType
	}
	if len(req.Document) > 0 {
		var wrap struct {
			Exchange        string         `json:"exchange"`
			RoutingKey      string         `json:"routing_key"`
			Payload         string         `json:"payload"`
			PayloadEncoding string         `json:"payload_encoding"`
			Properties      map[string]any `json:"properties"`
			ContentType     string         `json:"content_type"`
		}
		if err := json.Unmarshal(req.Document, &wrap); err == nil {
			if wrap.Exchange != "" {
				exchange = wrap.Exchange
			}
			if wrap.RoutingKey != "" {
				routingKey = wrap.RoutingKey
			}
			if wrap.Payload != "" {
				payload = wrap.Payload
			}
			if wrap.Properties != nil {
				props = wrap.Properties
			}
			if wrap.ContentType != "" {
				props["content_type"] = wrap.ContentType
			}
		}
	}
	// Publish via default exchange to queue when only queue given
	if exchange == "" && req.Queue != "" && routingKey == "" {
		routingKey = req.Queue
	}
	if exchange == "" && routingKey == "" {
		return nil, fmt.Errorf("exchange/routing_key or queue required")
	}
	if _, ok := props["content_type"]; !ok {
		props["content_type"] = "text/plain"
	}

	api := "/api/exchanges/" + mgmtPathEscape(vhost) + "/" + mgmtPathEscape(exchange) + "/publish"
	raw, code, err := e.mgmtDo(ctx, http.MethodPost, api, map[string]any{
		"properties":       props,
		"routing_key":      routingKey,
		"payload":          payload,
		"payload_encoding": "string",
	})
	if err != nil {
		// Fallback AMQP
		return e.publishAMQP(ctx, exchange, routingKey, payload, fmt.Sprint(props["content_type"]))
	}
	if code >= 300 {
		return nil, fmt.Errorf("publish failed: HTTP %d: %s", code, strings.TrimSpace(string(raw)))
	}
	var resp map[string]any
	_ = json.Unmarshal(raw, &resp)
	routed := true
	if v, ok := resp["routed"].(bool); ok {
		routed = v
	}
	msg := "published"
	if !routed {
		msg = "published (unrouted)"
	}
	return &MutateResult{Affected: 1, Message: msg, Raw: resp}, nil
}

func (e *rabbitEngine) publishAMQP(ctx context.Context, exchange, routingKey, body, contentType string) (*MutateResult, error) {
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
	if contentType == "" {
		contentType = "text/plain"
	}
	pub := amqp.Publishing{
		ContentType: contentType,
		Body:        []byte(body),
		Timestamp:   time.Now(),
	}
	if err := ch.PublishWithContext(ctx, exchange, routingKey, false, false, pub); err != nil {
		return nil, err
	}
	return &MutateResult{Affected: 1, Message: "published"}, nil
}

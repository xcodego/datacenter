package engine

import (
	"context"
	"crypto/tls"
	"fmt"
	"net"
	"strings"
	"sync"
	"time"

	"datacenter/app"

	"github.com/redis/go-redis/v9"
)

type redisEngine struct {
	name    string
	ds      app.DataSource
	client  redis.UniversalClient
	cluster bool
	info    map[string]any
}

func newRedis(name string, ds app.DataSource, cluster bool) (*redisEngine, error) {
	addrs := ds.Addrs()
	tlsCfg, err := ds.BuildTLSConfig()
	if err != nil {
		return nil, err
	}
	var client redis.UniversalClient
	if cluster {
		client, err = newRedisClusterClient(addrs, ds.User, ds.Password, tlsCfg)
		if err != nil {
			return nil, err
		}
	} else {
		addr := ""
		if len(addrs) > 0 {
			addr = addrs[0]
		}
		client = redis.NewClient(&redis.Options{
			Addr:      addr,
			Username:  ds.User,
			Password:  ds.Password,
			TLSConfig: tlsCfg,
		})
	}
	_ = name
	return &redisEngine{name: name, ds: ds, client: client, cluster: cluster, info: ds.MaskedInfo()}, nil
}

// newRedisClusterClient builds a cluster client that remaps advertised node
// addresses (Docker hostname / internal IP / :0 noaddr) back to the configured
// seed host:ports. Redis-in-Docker often announces unreachable endpoints.
func newRedisClusterClient(seeds []string, user, password string, tlsCfg *tls.Config) (*redis.ClusterClient, error) {
	if len(seeds) == 0 {
		return nil, fmt.Errorf("no redis cluster addrs")
	}
	mapper := &redisClusterAddrMap{seeds: append([]string(nil), seeds...)}
	if err := mapper.refresh(user, password, tlsCfg); err != nil {
		return nil, err
	}
	opt := &redis.ClusterOptions{
		Addrs:     seeds,
		Username:  user,
		Password:  password,
		TLSConfig: tlsCfg,
		Dialer: func(ctx context.Context, network, addr string) (net.Conn, error) {
			mapped := mapper.mapAddr(addr)
			var d net.Dialer
			d.Timeout = 5 * time.Second
			return d.DialContext(ctx, network, mapped)
		},
		ClusterSlots: func(ctx context.Context) ([]redis.ClusterSlot, error) {
			if err := mapper.refresh(user, password, tlsCfg); err != nil {
				return nil, err
			}
			return mapper.slots(ctx, user, password, tlsCfg)
		},
	}
	return redis.NewClusterClient(opt), nil
}

type redisClusterAddrMap struct {
	mu       sync.RWMutex
	seeds    []string
	byID     map[string]string // node id -> seed addr
	byAdvert map[string]string // advertised addr/host -> seed addr
}

func (m *redisClusterAddrMap) refresh(user, password string, tlsCfg *tls.Config) error {
	byID := map[string]string{}
	byAdvert := map[string]string{}
	var last error
	ok := 0
	for _, seed := range m.seeds {
		cli := redis.NewClient(&redis.Options{
			Addr:      seed,
			Username:  user,
			Password:  password,
			TLSConfig: tlsCfg,
		})
		nodes, err := cli.ClusterNodes(context.Background()).Result()
		_ = cli.Close()
		if err != nil {
			last = err
			continue
		}
		for _, line := range strings.Split(nodes, "\n") {
			line = strings.TrimSpace(line)
			if line == "" {
				continue
			}
			parts := strings.Fields(line)
			if len(parts) < 3 {
				continue
			}
			id, endpoint, flags := parts[0], parts[1], parts[2]
			if !strings.Contains(flags, "myself") {
				continue
			}
			byID[id] = seed
			// endpoint: ip:port@busport[,hostname[,...]]  or  :0@0,hostname
			hostPart := endpoint
			if i := strings.IndexByte(hostPart, '@'); i >= 0 {
				hostPart = hostPart[:i]
			}
			hostname := ""
			if i := strings.IndexByte(endpoint, ','); i >= 0 {
				rest := endpoint[i+1:]
				hostname = strings.Split(rest, ",")[0]
			}
			if hostname != "" {
				byAdvert[hostname] = seed
				byAdvert[hostname+":0"] = seed
				if hp := hostPortOnly(hostPart); hp != "" && !strings.HasPrefix(hp, ":") {
					// also map hostname with announced port
					if _, p, err := net.SplitHostPort(hp); err == nil {
						byAdvert[net.JoinHostPort(hostname, p)] = seed
					}
				}
			}
			if hp := hostPortOnly(hostPart); hp != "" {
				byAdvert[hp] = seed
				if h, _, err := net.SplitHostPort(hp); err == nil && h != "" {
					byAdvert[h] = seed
					byAdvert[net.JoinHostPort(h, "0")] = seed
				}
			}
			ok++
		}
	}
	if ok == 0 {
		if last != nil {
			return fmt.Errorf("redis cluster topology discover failed: %w", last)
		}
		return fmt.Errorf("redis cluster topology discover failed: no myself nodes")
	}
	m.mu.Lock()
	m.byID = byID
	m.byAdvert = byAdvert
	m.mu.Unlock()
	return nil
}

func hostPortOnly(s string) string {
	s = strings.TrimSpace(s)
	if s == "" || s == ":0" {
		return s
	}
	return s
}

func (m *redisClusterAddrMap) mapAddr(addr string) string {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if mapped, ok := m.byAdvert[addr]; ok {
		return mapped
	}
	host, port, err := net.SplitHostPort(addr)
	if err == nil {
		if mapped, ok := m.byAdvert[net.JoinHostPort(host, port)]; ok {
			return mapped
		}
		if mapped, ok := m.byAdvert[host]; ok {
			return mapped
		}
		if port == "0" || port == "" {
			if mapped, ok := m.byAdvert[host]; ok {
				return mapped
			}
			if mapped, ok := m.byAdvert[host+":0"]; ok {
				return mapped
			}
		}
	} else if mapped, ok := m.byAdvert[addr]; ok {
		return mapped
	}
	return addr
}

func (m *redisClusterAddrMap) slots(ctx context.Context, user, password string, tlsCfg *tls.Config) ([]redis.ClusterSlot, error) {
	m.mu.RLock()
	byID := make(map[string]string, len(m.byID))
	for k, v := range m.byID {
		byID[k] = v
	}
	seeds := append([]string(nil), m.seeds...)
	m.mu.RUnlock()

	var last error
	for _, seed := range seeds {
		cli := redis.NewClient(&redis.Options{
			Addr:      seed,
			Username:  user,
			Password:  password,
			TLSConfig: tlsCfg,
		})
		raw, err := cli.ClusterSlots(ctx).Result()
		_ = cli.Close()
		if err != nil {
			last = err
			continue
		}
		out := make([]redis.ClusterSlot, 0, len(raw))
		for _, slot := range raw {
			nodes := make([]redis.ClusterNode, 0, len(slot.Nodes))
			for _, n := range slot.Nodes {
				addr := n.Addr
				if mapped, ok := byID[n.ID]; ok && mapped != "" {
					addr = mapped
				} else {
					addr = m.mapAddr(n.Addr)
				}
				nodes = append(nodes, redis.ClusterNode{ID: n.ID, Addr: addr})
			}
			out = append(out, redis.ClusterSlot{Start: slot.Start, End: slot.End, Nodes: nodes})
		}
		return out, nil
	}
	if last != nil {
		return nil, last
	}
	return nil, fmt.Errorf("cluster slots unavailable")
}

func (e *redisEngine) Name() string         { return e.name }
func (e *redisEngine) Type() string         { return e.ds.Type }
func (e *redisEngine) Info() map[string]any { return e.info }
func (e *redisEngine) Close() error         { return e.client.Close() }

func (e *redisEngine) Health(ctx context.Context) error {
	return e.client.Ping(ctx).Err()
}

func (e *redisEngine) Browse(ctx context.Context, path BrowsePath) (*BrowseResult, error) {
	prefix := path.Prefix
	if prefix == "" {
		prefix = "*"
	} else if !strings.HasSuffix(prefix, "*") {
		prefix = prefix + "*"
	}
	var keys []string
	var cursor uint64
	limit := 100
	for {
		ks, next, err := e.client.Scan(ctx, cursor, prefix, 50).Result()
		if err != nil {
			return nil, err
		}
		keys = append(keys, ks...)
		cursor = next
		if cursor == 0 || len(keys) >= limit {
			break
		}
	}
	if len(keys) > limit {
		keys = keys[:limit]
	}
	nodes := make([]BrowseNode, 0, len(keys))
	for _, k := range keys {
		typ, _ := e.client.Type(ctx, k).Result()
		nodes = append(nodes, BrowseNode{ID: k, Name: k, Kind: "key", Leaf: true, Meta: map[string]any{"type": typ}})
	}
	return &BrowseResult{Nodes: nodes}, nil
}

func (e *redisEngine) Query(ctx context.Context, req QueryRequest) (*QueryResult, error) {
	cmd := strings.TrimSpace(req.Command)
	if cmd == "" && req.Key != "" {
		val, err := e.client.Get(ctx, req.Key).Result()
		if err != nil {
			return nil, err
		}
		return &QueryResult{Columns: []string{"key", "value"}, Rows: [][]any{{req.Key, val}}}, nil
	}
	if cmd == "" {
		return nil, fmt.Errorf("command or key required")
	}
	parts := splitRedisCmd(cmd)
	if len(parts) == 0 {
		return nil, fmt.Errorf("empty command")
	}
	if err := checkRedisCommandAllowed(parts); err != nil {
		return nil, err
	}
	args := make([]any, len(parts))
	for i, p := range parts {
		args[i] = p
	}
	res, err := e.client.Do(ctx, args...).Result()
	if err != nil {
		return nil, err
	}
	return normalizeRedisResult(parts[0], res), nil
}

func normalizeRedisResult(cmd string, res any) *QueryResult {
	switch v := res.(type) {
	case nil:
		return &QueryResult{Message: "(nil)"}
	case string:
		return &QueryResult{Columns: []string{"value"}, Rows: [][]any{{v}}, Message: v}
	case []byte:
		s := string(v)
		return &QueryResult{Columns: []string{"value"}, Rows: [][]any{{s}}, Message: s}
	case int64:
		return &QueryResult{Columns: []string{"value"}, Rows: [][]any{{v}}, Message: fmt.Sprint(v)}
	case bool:
		return &QueryResult{Columns: []string{"value"}, Rows: [][]any{{v}}, Message: fmt.Sprint(v)}
	case map[string]string:
		rows := make([][]any, 0, len(v))
		for k, val := range v {
			rows = append(rows, []any{k, val})
		}
		return &QueryResult{Columns: []string{"field", "value"}, Rows: rows, Raw: res, Message: fmt.Sprint(res)}
	case []any:
		upper := strings.ToUpper(cmd)
		if (upper == "HGETALL" || upper == "XINFO") && len(v) >= 2 && len(v)%2 == 0 {
			rows := make([][]any, 0, len(v)/2)
			for i := 0; i < len(v); i += 2 {
				rows = append(rows, []any{fmt.Sprint(v[i]), fmt.Sprint(v[i+1])})
			}
			return &QueryResult{Columns: []string{"field", "value"}, Rows: rows, Raw: res, Message: fmt.Sprint(res)}
		}
		rows := make([][]any, 0, len(v))
		for i, item := range v {
			rows = append(rows, []any{i, fmt.Sprint(item)})
		}
		return &QueryResult{Columns: []string{"index", "value"}, Rows: rows, Raw: res, Message: fmt.Sprint(res)}
	default:
		return &QueryResult{Raw: res, Message: fmt.Sprint(res)}
	}
}

func (e *redisEngine) Mutate(ctx context.Context, req MutateRequest) (*MutateResult, error) {
	op := strings.ToLower(req.Op)
	switch op {
	case "set":
		if req.Key == "" {
			return nil, fmt.Errorf("key required")
		}
		if err := e.client.Set(ctx, req.Key, fmt.Sprint(req.Value), 0).Err(); err != nil {
			return nil, err
		}
		return &MutateResult{Affected: 1, Message: "OK"}, nil
	case "del", "delete":
		if req.Key == "" {
			return nil, fmt.Errorf("key required")
		}
		n, err := e.client.Del(ctx, req.Key).Result()
		if err != nil {
			return nil, err
		}
		return &MutateResult{Affected: n, Message: "deleted"}, nil
	default:
		if req.SQL != "" || req.Body != "" {
			cmd := req.Body
			if cmd == "" {
				cmd = req.SQL
			}
			parts := splitRedisCmd(cmd)
			if err := checkRedisCommandAllowed(parts); err != nil {
				return nil, err
			}
			args := make([]any, len(parts))
			for i, p := range parts {
				args[i] = p
			}
			res, err := e.client.Do(ctx, args...).Result()
			if err != nil {
				return nil, err
			}
			return &MutateResult{Affected: 1, Raw: res, Message: fmt.Sprint(res)}, nil
		}
		return nil, fmt.Errorf("unsupported op: %s", req.Op)
	}
}

// redisDeniedCommands：KEYS 与管理类命令一律拒绝。
var redisDeniedCommands = map[string]struct{}{
	"KEYS": {},
	// 数据破坏 / 持久化 / 复制
	"FLUSHDB": {}, "FLUSHALL": {}, "SWAPDB": {},
	"SAVE": {}, "BGSAVE": {}, "BGREWRITEAOF": {},
	"SHUTDOWN": {}, "DEBUG": {},
	"SLAVEOF": {}, "REPLICAOF": {}, "REPLCONF": {},
	"FAILOVER": {}, "MIGRATE": {},
	"SYNC": {}, "PSYNC": {},
	// 配置 / ACL / 模块 / 脚本 / 集群管理
	"CONFIG": {}, "ACL": {}, "MODULE": {},
	"SCRIPT": {}, "EVAL": {}, "EVALSHA": {},
	"FUNCTION": {}, "FCALL": {}, "FCALL_RO": {},
	"CLUSTER": {}, "SENTINEL": {},
	// 运维诊断
	"MONITOR": {}, "CLIENT": {}, "COMMAND": {},
	"SLOWLOG": {}, "LATENCY": {}, "ROLE": {},
	"LASTSAVE": {}, "INFO": {}, "MEMORY": {},
	"OBJECT": {}, "PFDEBUG": {}, "PFSELFTEST": {},
}

func checkRedisCommandAllowed(parts []string) error {
	if len(parts) == 0 {
		return fmt.Errorf("empty command")
	}
	cmd := strings.ToUpper(parts[0])
	if _, denied := redisDeniedCommands[cmd]; denied {
		return fmt.Errorf("禁止执行命令：%s（KEYS 与管理类命令不可用，请用 SCAN 等替代）", cmd)
	}
	return nil
}

func splitRedisCmd(s string) []string {
	var parts []string
	var cur strings.Builder
	inQuote := false
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case c == '"':
			inQuote = !inQuote
		case c == ' ' && !inQuote:
			if cur.Len() > 0 {
				parts = append(parts, cur.String())
				cur.Reset()
			}
		default:
			cur.WriteByte(c)
		}
	}
	if cur.Len() > 0 {
		parts = append(parts, cur.String())
	}
	return parts
}


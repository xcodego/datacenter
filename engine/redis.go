package engine

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"net"
	"sort"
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
		client, err = newRedisClusterClient(addrs, ds.User, ds.Password, tlsCfg, ds.HostFrom, ds.HostTo)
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
// addresses (Docker hostname / internal IP / :0 noaddr) back to reachable
// host:ports. Supports explicit host_from -> host_to rewriting as well as
// automatic seed-host mapping while preserving each node's port.
func newRedisClusterClient(seeds []string, user, password string, tlsCfg *tls.Config, hostFrom, hostTo string) (*redis.ClusterClient, error) {
	if len(seeds) == 0 {
		return nil, fmt.Errorf("no redis cluster addrs")
	}
	mapper := &redisClusterAddrMap{
		seeds:    append([]string(nil), seeds...),
		hostFrom: strings.TrimSpace(hostFrom),
		hostTo:   strings.TrimSpace(hostTo),
	}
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
	hostFrom string
	hostTo   string
	byID     map[string]string // node id -> seed addr
	byAdvert map[string]string // exact advertised host:port (or host:0) -> seed addr
	byHost   map[string]string // advertised host -> seed host (port preserved)
}

func (m *redisClusterAddrMap) refresh(user, password string, tlsCfg *tls.Config) error {
	byID := map[string]string{}
	byAdvert := map[string]string{}
	byHost := map[string]string{}
	var last error
	ok := 0
	for _, seed := range m.seeds {
		seedHost, _, _ := net.SplitHostPort(seed)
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
				byAdvert[hostname+":0"] = seed
				if seedHost != "" {
					byHost[hostname] = seedHost
				}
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
					byAdvert[net.JoinHostPort(h, "0")] = seed
					if seedHost != "" {
						byHost[h] = seedHost
					}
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
	m.byHost = byHost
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
		if port == "0" || port == "" {
			if mapped, ok := m.byAdvert[host+":0"]; ok {
				return mapped
			}
			return addr
		}
		if m.hostFrom != "" && m.hostTo != "" && host == m.hostFrom {
			return net.JoinHostPort(m.hostTo, port)
		}
		if mappedHost, ok := m.byHost[host]; ok && mappedHost != "" {
			return net.JoinHostPort(mappedHost, port)
		}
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
	return normalizeRedisResult(parts, res), nil
}

func normalizeRedisResult(parts []string, res any) *QueryResult {
	cmd := ""
	if len(parts) > 0 {
		cmd = parts[0]
	}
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
		keys := make([]string, 0, len(v))
		for k := range v {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		rows := make([][]any, 0, len(keys))
		for _, k := range keys {
			rows = append(rows, []any{k, v[k]})
		}
		return &QueryResult{Columns: []string{"field", "value"}, Rows: rows, Raw: res, Message: fmt.Sprint(res)}
	case map[any]any:
		type kv struct {
			k string
			v any
		}
		items := make([]kv, 0, len(v))
		for k, val := range v {
			items = append(items, kv{k: fmt.Sprint(k), v: val})
		}
		sort.Slice(items, func(i, j int) bool { return items[i].k < items[j].k })
		rows := make([][]any, 0, len(items))
		rawMap := make(map[string]any, len(items))
		for _, it := range items {
			val := fmt.Sprint(it.v)
			if it.v == nil {
				val = "(nil)"
			}
			rows = append(rows, []any{it.k, val})
			rawMap[it.k] = it.v
		}
		return &QueryResult{Columns: []string{"field", "value"}, Rows: rows, Raw: rawMap, Message: fmt.Sprint(rawMap)}
	case []any:
		upper := strings.ToUpper(cmd)
		if (upper == "SCAN" || upper == "HSCAN" || upper == "SSCAN" || upper == "ZSCAN") && len(v) == 2 {
			return normalizeRedisScanResult(upper, v[0], v[1])
		}
		if res := normalizeRedisSliceResult(upper, parts, v); res != nil {
			return res
		}
		rows := make([][]any, 0, len(v))
		for i, item := range v {
			rows = append(rows, []any{i, formatRedisScalar(item)})
		}
		return &QueryResult{Columns: []string{"index", "value"}, Rows: rows, Raw: res, Message: fmt.Sprint(res)}
	default:
		return &QueryResult{Raw: res, Message: fmt.Sprint(res)}
	}
}

func formatRedisScalar(v any) string {
	if v == nil {
		return "(nil)"
	}
	return fmt.Sprint(v)
}

func redisHasArg(parts []string, target string) bool {
	for _, p := range parts[1:] {
		if strings.EqualFold(p, target) {
			return true
		}
	}
	return false
}

func normalizeRedisPairs(v []any, col1, col2 string) *QueryResult {
	if len(v) == 0 {
		return &QueryResult{Columns: []string{col1, col2}, Rows: [][]any{}, Raw: v, Message: "[]"}
	}
	// RESP3 may return nested pairs: [[k1, v1], [k2, v2], ...]
	if first, ok := v[0].([]any); ok && len(first) == 2 {
		rows := make([][]any, 0, len(v))
		for _, item := range v {
			if pair, ok := item.([]any); ok && len(pair) >= 2 {
				rows = append(rows, []any{formatRedisScalar(pair[0]), formatRedisScalar(pair[1])})
			} else {
				rows = append(rows, []any{formatRedisScalar(item), ""})
			}
		}
		return &QueryResult{Columns: []string{col1, col2}, Rows: rows, Raw: v, Message: fmt.Sprint(v)}
	}
	// RESP2 flat pairs: [k1, v1, k2, v2, ...]
	if len(v)%2 == 0 {
		rows := make([][]any, 0, len(v)/2)
		for i := 0; i < len(v); i += 2 {
			rows = append(rows, []any{formatRedisScalar(v[i]), formatRedisScalar(v[i+1])})
		}
		return &QueryResult{Columns: []string{col1, col2}, Rows: rows, Raw: v, Message: fmt.Sprint(v)}
	}
	return nil
}

func normalizeRedisMappedArgs(keys []string, vals []any, col1, col2 string) *QueryResult {
	rows := make([][]any, 0, len(vals))
	for i, item := range vals {
		k := fmt.Sprint(i)
		if i < len(keys) {
			k = keys[i]
		}
		rows = append(rows, []any{k, formatRedisScalar(item)})
	}
	return &QueryResult{Columns: []string{col1, col2}, Rows: rows, Raw: vals, Message: fmt.Sprint(vals)}
}

func normalizeRedisSliceResult(upper string, parts []string, v []any) *QueryResult {
	switch upper {
	case "MGET":
		if len(parts) > 1 {
			return normalizeRedisMappedArgs(parts[1:], v, "key", "value")
		}
	case "HMGET":
		if len(parts) > 2 {
			return normalizeRedisMappedArgs(parts[2:], v, "field", "value")
		}
	case "ZMSCORE":
		if len(parts) > 2 {
			return normalizeRedisMappedArgs(parts[2:], v, "member", "score")
		}
	case "SMISMEMBER":
		if len(parts) > 2 {
			return normalizeRedisMappedArgs(parts[2:], v, "member", "exists")
		}
	case "GEOHASH":
		if len(parts) > 2 {
			return normalizeRedisMappedArgs(parts[2:], v, "member", "geohash")
		}
	case "GEOPOS":
		if len(parts) > 2 {
			members := parts[2:]
			rows := make([][]any, 0, len(v))
			for i, item := range v {
				m := fmt.Sprint(i)
				if i < len(members) {
					m = members[i]
				}
				if coords, ok := item.([]any); ok && len(coords) >= 2 {
					rows = append(rows, []any{m, formatRedisScalar(coords[0]), formatRedisScalar(coords[1])})
				} else {
					rows = append(rows, []any{m, "(nil)", "(nil)"})
				}
			}
			return &QueryResult{Columns: []string{"member", "longitude", "latitude"}, Rows: rows, Raw: v, Message: fmt.Sprint(v)}
		}
	case "HGETALL", "XINFO":
		return normalizeRedisPairs(v, "field", "value")
	case "HRANDFIELD":
		if redisHasArg(parts, "WITHVALUES") {
			return normalizeRedisPairs(v, "field", "value")
		}
	case "ZPOPMIN", "ZPOPMAX":
		return normalizeRedisPairs(v, "member", "score")
	case "ZRANGE", "ZREVRANGE", "ZRANGEBYSCORE", "ZREVRANGEBYSCORE",
		"ZRANGEBYLEX", "ZREVRANGEBYLEX", "ZRANDMEMBER", "ZDIFF", "ZINTER", "ZUNION":
		if redisHasArg(parts, "WITHSCORES") {
			return normalizeRedisPairs(v, "member", "score")
		}
	case "XRANGE", "XREVRANGE":
		rows := make([][]any, 0, len(v))
		for _, item := range v {
			entry, ok := item.([]any)
			if !ok || len(entry) < 2 {
				continue
			}
			id := formatRedisScalar(entry[0])
			fields := map[string]any{}
			switch f := entry[1].(type) {
			case []any:
				for i := 0; i+1 < len(f); i += 2 {
					fields[formatRedisScalar(f[i])] = f[i+1]
				}
			case map[any]any:
				for k, val := range f {
					fields[formatRedisScalar(k)] = val
				}
			case map[string]any:
				fields = f
			}
			b, _ := json.Marshal(fields)
			rows = append(rows, []any{id, string(b)})
		}
		return &QueryResult{Columns: []string{"id", "fields"}, Rows: rows, Raw: v, Message: fmt.Sprint(v)}
	}
	return nil
}

func normalizeRedisScanResult(upper string, cursorVal, listVal any) *QueryResult {
	cursor := fmt.Sprint(cursorVal)
	var items []any
	if s, ok := listVal.([]any); ok {
		items = s
	}
	raw := map[string]any{
		"cursor": cursor,
		"items":  items,
	}
	msg := fmt.Sprintf("cursor: %s", cursor)
	switch upper {
	case "HSCAN":
		rows := make([][]any, 0, (len(items)+1)/2)
		for i := 0; i < len(items); i += 2 {
			val := ""
			if i+1 < len(items) {
				val = fmt.Sprint(items[i+1])
			}
			rows = append(rows, []any{fmt.Sprint(items[i]), val})
		}
		return &QueryResult{Columns: []string{"field", "value"}, Rows: rows, Raw: raw, Message: msg}
	case "ZSCAN":
		rows := make([][]any, 0, (len(items)+1)/2)
		for i := 0; i < len(items); i += 2 {
			score := ""
			if i+1 < len(items) {
				score = fmt.Sprint(items[i+1])
			}
			rows = append(rows, []any{fmt.Sprint(items[i]), score})
		}
		return &QueryResult{Columns: []string{"member", "score"}, Rows: rows, Raw: raw, Message: msg}
	case "SSCAN":
		rows := make([][]any, 0, len(items))
		for i, item := range items {
			rows = append(rows, []any{i, fmt.Sprint(item)})
		}
		return &QueryResult{Columns: []string{"index", "member"}, Rows: rows, Raw: raw, Message: msg}
	default: // SCAN
		rows := make([][]any, 0, len(items))
		for i, item := range items {
			rows = append(rows, []any{i, fmt.Sprint(item)})
		}
		return &QueryResult{Columns: []string{"index", "key"}, Rows: rows, Raw: raw, Message: msg}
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

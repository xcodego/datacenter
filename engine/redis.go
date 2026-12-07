package engine

import (
	"context"
	"fmt"
	"strings"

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
	addr := ds.Host
	if ds.Port > 0 && !strings.Contains(addr, ":") {
		addr = fmt.Sprintf("%s:%d", ds.Host, ds.Port)
	}
	tlsCfg, err := ds.BuildTLSConfig()
	if err != nil {
		return nil, err
	}
	var client redis.UniversalClient
	if cluster {
		client = redis.NewClusterClient(&redis.ClusterOptions{
			Addrs:     []string{addr},
			Username:  ds.User,
			Password:  ds.Password,
			TLSConfig: tlsCfg,
		})
	} else {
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
	args := make([]any, len(parts))
	for i, p := range parts {
		args[i] = p
	}
	res, err := e.client.Do(ctx, args...).Result()
	if err != nil {
		return nil, err
	}
	return &QueryResult{Raw: res, Message: fmt.Sprint(res)}, nil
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


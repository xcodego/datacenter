package sink

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
)

// normalizeRedisKeyType 校验并规范化 redis 下游的 key_type（仅 string / hash，默认 string）；非 redis 返回 ""。
func normalizeRedisKeyType(dstType, raw string) (string, error) {
	if dstType != "redis" && dstType != "redis_cluster" {
		return "", nil
	}
	kt := strings.ToLower(strings.TrimSpace(raw))
	switch kt {
	case "", "string":
		return "string", nil
	case "hash":
		return "hash", nil
	default:
		return "", fmt.Errorf("unsupported redis key_type %q (allowed: string, hash)", raw)
	}
}

// writeRedis 按 key 逐条执行；失败只重试当前 key，已成功的不再重做。
func writeRedis(ctx context.Context, stopping <-chan struct{}, cfg writerCfg, t *target, cols []string, inserts, updates, deletes []row) error {
	client := t.redis.RedisClient()
	isHash := strings.EqualFold(strings.TrimSpace(cfg.KeyType), "hash")
	for _, r := range deletes {
		key := renderKey(cfg.KeyTemplate, r)
		if key == "" {
			return fmt.Errorf("redis key template %q rendered empty key", cfg.KeyTemplate)
		}
		if err := writeRetry(ctx, stopping, cfg.Name, t.typ, "del", key, func(actx context.Context) error {
			return client.Del(actx, key).Err()
		}); err != nil {
			return err
		}
	}
	writeRow := func(r row) error {
		key := renderKey(cfg.KeyTemplate, r)
		if key == "" {
			return fmt.Errorf("redis key template %q rendered empty key", cfg.KeyTemplate)
		}
		if isHash {
			fields, err := redisHashFields(r, cols)
			if err != nil {
				return err
			}
			return writeRetry(ctx, stopping, cfg.Name, t.typ, "hset", key, func(actx context.Context) error {
				return client.HSet(actx, key, fields).Err()
			})
		}
		val, err := redisValue(r, cols)
		if err != nil {
			return err
		}
		return writeRetry(ctx, stopping, cfg.Name, t.typ, "set", key, func(actx context.Context) error {
			return client.Set(actx, key, val, 0).Err()
		})
	}
	for _, r := range updates {
		if err := writeRow(r); err != nil {
			return err
		}
	}
	for _, r := range inserts {
		if err := writeRow(r); err != nil {
			return err
		}
	}
	return nil
}

// redisValue string 类型：单业务列存标量字符串，多列存 JSON 对象。
func redisValue(r row, cols []string) (string, error) {
	switch len(cols) {
	case 0:
		return "", fmt.Errorf("no business columns for redis value")
	case 1:
		return scalarString(r[cols[0]]), nil
	default:
		m := make(map[string]any, len(cols))
		for _, c := range cols {
			m[c] = r[c]
		}
		b, err := json.Marshal(m)
		if err != nil {
			return "", err
		}
		return string(b), nil
	}
}

// redisHashFields hash 类型：无论单列还是多列，均按 field -> value 写入 HSET。
func redisHashFields(r row, cols []string) (map[string]any, error) {
	if len(cols) == 0 {
		return nil, fmt.Errorf("no business columns for redis hash")
	}
	m := make(map[string]any, len(cols))
	for _, c := range cols {
		m[c] = scalarString(r[c])
	}
	return m, nil
}

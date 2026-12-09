package sink

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/redis/go-redis/v9"
)

const redisPipelineBatch = 500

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

// writeRedis 优先使用 Pipeline 分批执行（单机与 ClusterClient 均支持）；
// 某批中若有部分命令失败，仅对失败的 key 走逐条 writeRetry，避免重做已成功 key。
func writeRedis(ctx context.Context, stopping <-chan struct{}, cfg writerCfg, t *target, cols []string, inserts, updates, deletes []row) error {
	client := t.redis.RedisClient()
	isHash := strings.EqualFold(strings.TrimSpace(cfg.KeyType), "hash")

	// 1. Deletes
	if len(deletes) > 0 {
		delKeys := make([]string, len(deletes))
		for i, r := range deletes {
			key := renderKey(cfg.KeyTemplate, r)
			if key == "" {
				return fmt.Errorf("redis key template %q rendered empty key", cfg.KeyTemplate)
			}
			delKeys[i] = key
		}
		for start := 0; start < len(delKeys); start += redisPipelineBatch {
			if shouldStop(ctx, stopping) {
				return fmt.Errorf("sink %s stopped: refuse redis del", cfg.Name)
			}
			end := start + redisPipelineBatch
			if end > len(delKeys) {
				end = len(delKeys)
			}
			chunk := delKeys[start:end]
			actx, cancel := context.WithTimeout(context.WithoutCancel(ctx), writeTimeout)
			pipe := client.Pipeline()
			cmds := make([]*redis.IntCmd, len(chunk))
			for i, k := range chunk {
				cmds[i] = pipe.Del(actx, k)
			}
			_, err := pipe.Exec(actx)
			cancel()
			if err != nil {
				for i, cmd := range cmds {
					if cmd.Err() == nil {
						continue
					}
					k := chunk[i]
					if rerr := writeRetry(ctx, stopping, cfg.Name, t.typ, "del", k, func(rctx context.Context) error {
						return client.Del(rctx, k).Err()
					}); rerr != nil {
						return rerr
					}
				}
			}
		}
	}

	// 2. Updates + Inserts（prepareBatch 已保证同 key 至多出现一次）
	type writeEntry struct {
		key    string
		fields map[string]any
		val    string
	}
	writeRows := func(rows []row) error {
		if len(rows) == 0 {
			return nil
		}
		entries := make([]writeEntry, len(rows))
		for i, r := range rows {
			key := renderKey(cfg.KeyTemplate, r)
			if key == "" {
				return fmt.Errorf("redis key template %q rendered empty key", cfg.KeyTemplate)
			}
			if isHash {
				fields, err := redisHashFields(r, cols)
				if err != nil {
					return err
				}
				entries[i] = writeEntry{key: key, fields: fields}
			} else {
				val, err := redisValue(r, cols)
				if err != nil {
					return err
				}
				entries[i] = writeEntry{key: key, val: val}
			}
		}

		for start := 0; start < len(entries); start += redisPipelineBatch {
			if shouldStop(ctx, stopping) {
				return fmt.Errorf("sink %s stopped: refuse redis write", cfg.Name)
			}
			end := start + redisPipelineBatch
			if end > len(entries) {
				end = len(entries)
			}
			chunk := entries[start:end]
			actx, cancel := context.WithTimeout(context.WithoutCancel(ctx), writeTimeout)
			pipe := client.Pipeline()
			if isHash {
				cmds := make([]*redis.IntCmd, len(chunk))
				for i, e := range chunk {
					cmds[i] = pipe.HSet(actx, e.key, e.fields)
				}
				_, err := pipe.Exec(actx)
				cancel()
				if err != nil {
					for i, cmd := range cmds {
						if cmd.Err() == nil {
							continue
						}
						e := chunk[i]
						if rerr := writeRetry(ctx, stopping, cfg.Name, t.typ, "hset", e.key, func(rctx context.Context) error {
							return client.HSet(rctx, e.key, e.fields).Err()
						}); rerr != nil {
							return rerr
						}
					}
				}
			} else {
				cmds := make([]*redis.StatusCmd, len(chunk))
				for i, e := range chunk {
					cmds[i] = pipe.Set(actx, e.key, e.val, 0)
				}
				_, err := pipe.Exec(actx)
				cancel()
				if err != nil {
					for i, cmd := range cmds {
						if cmd.Err() == nil {
							continue
						}
						e := chunk[i]
						if rerr := writeRetry(ctx, stopping, cfg.Name, t.typ, "set", e.key, func(rctx context.Context) error {
							return client.Set(rctx, e.key, e.val, 0).Err()
						}); rerr != nil {
							return rerr
						}
					}
				}
			}
		}
		return nil
	}

	if err := writeRows(updates); err != nil {
		return err
	}
	return writeRows(inserts)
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

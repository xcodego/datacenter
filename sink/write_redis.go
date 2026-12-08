package sink

import (
	"context"
	"encoding/json"
	"fmt"
)

// writeRedis 按 key 逐条执行；失败只重试当前 key，已成功的不再重做。
func writeRedis(ctx context.Context, stopping <-chan struct{}, cfg writerCfg, t *target, cols []string, inserts, updates, deletes []row) error {
	client := t.redis.RedisClient()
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
	writeSet := func(r row) error {
		key := renderKey(cfg.KeyTemplate, r)
		if key == "" {
			return fmt.Errorf("redis key template %q rendered empty key", cfg.KeyTemplate)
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
		if err := writeSet(r); err != nil {
			return err
		}
	}
	for _, r := range inserts {
		if err := writeSet(r); err != nil {
			return err
		}
	}
	return nil
}

// redisValue 单业务列存标量字符串，多列存 JSON 对象。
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

package sink

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/redis/go-redis/v9"
)

const redisPipelineBatch = 500

// normalizeRedisKeyType 校验并规范化 redis 下游的 key_type（string / hash / zset / list / set，默认 string）；非 redis 返回 ""。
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
	case "zset":
		return "zset", nil
	case "list":
		return "list", nil
	case "set":
		return "set", nil
	default:
		return "", fmt.Errorf("unsupported redis key_type %q (allowed: string, hash, zset, list, set)", raw)
	}
}

// normalizeRedisZSetMode 校验并规范化 redis zset 的写入模式（update / nx，默认 update）；非 redis zset 返回 ""。
func normalizeRedisZSetMode(dstType, keyType, raw string) (string, error) {
	if (dstType != "redis" && dstType != "redis_cluster") || !strings.EqualFold(strings.TrimSpace(keyType), "zset") {
		return "", nil
	}
	m := strings.ToLower(strings.TrimSpace(raw))
	switch m {
	case "", "update":
		return "update", nil
	case "nx":
		return "nx", nil
	default:
		return "", fmt.Errorf("unsupported redis zset_mode %q (allowed: update, nx)", raw)
	}
}

// normalizeRedisListMode 校验并规范化 redis list 的写入模式（rpush / lpush，默认 rpush）；非 redis list 返回 ""。
func normalizeRedisListMode(dstType, keyType, raw string) (string, error) {
	if (dstType != "redis" && dstType != "redis_cluster") || !strings.EqualFold(strings.TrimSpace(keyType), "list") {
		return "", nil
	}
	m := strings.ToLower(strings.TrimSpace(raw))
	switch m {
	case "", "rpush":
		return "rpush", nil
	case "lpush":
		return "lpush", nil
	default:
		return "", fmt.Errorf("unsupported redis list_mode %q (allowed: rpush, lpush)", raw)
	}
}

// validateRedisZSetCols 要求 zset 下游的输出业务列必须包含 member 与 score。
func validateRedisZSetCols(cols []string) error {
	var hasMember, hasScore bool
	for _, c := range cols {
		switch c {
		case "member":
			hasMember = true
		case "score":
			hasScore = true
		}
	}
	if !hasMember || !hasScore {
		return fmt.Errorf("Redis zset 下游的输出列必须包含 member 和 score")
	}
	return nil
}

// writeRedis 优先使用 Pipeline 分批执行（单机与 ClusterClient 均支持）；
// 某批中若有部分命令失败，仅对失败的 key 走逐条 writeRetry，避免重做已成功 key。
func writeRedis(ctx context.Context, stopping <-chan struct{}, cfg writerCfg, t *target, cols []string, inserts, updates, deletes []row) error {
	client := t.redis.RedisClient()
	kt := strings.ToLower(strings.TrimSpace(cfg.KeyType))
	if kt == "zset" {
		return writeRedisZSet(ctx, stopping, cfg, t, client, inserts, updates, deletes)
	}
	if kt == "list" {
		return writeRedisList(ctx, stopping, cfg, t, client, cols, inserts, updates, deletes)
	}
	if kt == "set" {
		return writeRedisSet(ctx, stopping, cfg, t, client, cols, inserts, updates, deletes)
	}
	isHash := kt == "hash"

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

type zsetWriteEntry struct {
	key     string
	members []redis.Z
}

type zsetDeleteEntry struct {
	key     string
	members []any
}

// mergeRedisZSetWrites 将同一 key 下的 (member, score) 合并后再写出。
// 同 key 同 member：nx=true 取第一条（存在即忽略）；nx=false 取最后一条（更新 score）。
func mergeRedisZSetWrites(keyTmpl string, rows []row, nx bool) ([]zsetWriteEntry, error) {
	if len(rows) == 0 {
		return nil, nil
	}
	type acc struct {
		members []redis.Z
		idx     map[string]int
	}
	byKey := make(map[string]*acc)
	var keyOrder []string
	for _, r := range rows {
		key := renderKey(keyTmpl, r)
		if key == "" {
			return nil, fmt.Errorf("redis key template %q rendered empty key", keyTmpl)
		}
		member := scalarString(r["member"])
		score, err := redisZSetScore(r["score"])
		if err != nil {
			return nil, err
		}
		a := byKey[key]
		if a == nil {
			a = &acc{idx: make(map[string]int)}
			byKey[key] = a
			keyOrder = append(keyOrder, key)
		}
		if pos, ok := a.idx[member]; ok {
			if !nx {
				a.members[pos].Score = score
			}
			continue
		}
		a.idx[member] = len(a.members)
		a.members = append(a.members, redis.Z{Score: score, Member: member})
	}
	out := make([]zsetWriteEntry, 0, len(keyOrder))
	for _, k := range keyOrder {
		members := byKey[k].members
		for start := 0; start < len(members); start += redisPipelineBatch {
			end := start + redisPipelineBatch
			if end > len(members) {
				end = len(members)
			}
			out = append(out, zsetWriteEntry{key: k, members: members[start:end]})
		}
	}
	return out, nil
}

// mergeRedisZSetDeletes 按 key 合并需要 ZREM 的 member。
func mergeRedisZSetDeletes(keyTmpl string, rows []row) ([]zsetDeleteEntry, error) {
	if len(rows) == 0 {
		return nil, nil
	}
	type acc struct {
		members []any
		seen    map[string]struct{}
	}
	byKey := make(map[string]*acc)
	var keyOrder []string
	for _, r := range rows {
		key := renderKey(keyTmpl, r)
		if key == "" {
			return nil, fmt.Errorf("redis key template %q rendered empty key", keyTmpl)
		}
		member := scalarString(r["member"])
		a := byKey[key]
		if a == nil {
			a = &acc{seen: make(map[string]struct{})}
			byKey[key] = a
			keyOrder = append(keyOrder, key)
		}
		if _, ok := a.seen[member]; ok {
			continue
		}
		a.seen[member] = struct{}{}
		a.members = append(a.members, member)
	}
	out := make([]zsetDeleteEntry, 0, len(keyOrder))
	for _, k := range keyOrder {
		members := byKey[k].members
		for start := 0; start < len(members); start += redisPipelineBatch {
			end := start + redisPipelineBatch
			if end > len(members) {
				end = len(members)
			}
			out = append(out, zsetDeleteEntry{key: k, members: members[start:end]})
		}
	}
	return out, nil
}

func writeRedisZSet(ctx context.Context, stopping <-chan struct{}, cfg writerCfg, t *target, client redis.UniversalClient, inserts, updates, deletes []row) error {
	nx := strings.EqualFold(strings.TrimSpace(cfg.ZSetMode), "nx")

	// 1. Deletes -> 按 key 合并 ZREM
	if len(deletes) > 0 {
		delEntries, err := mergeRedisZSetDeletes(cfg.KeyTemplate, deletes)
		if err != nil {
			return err
		}
		for start := 0; start < len(delEntries); start += redisPipelineBatch {
			if shouldStop(ctx, stopping) {
				return fmt.Errorf("sink %s stopped: refuse redis zrem", cfg.Name)
			}
			end := start + redisPipelineBatch
			if end > len(delEntries) {
				end = len(delEntries)
			}
			chunk := delEntries[start:end]
			actx, cancel := context.WithTimeout(context.WithoutCancel(ctx), writeTimeout)
			pipe := client.Pipeline()
			cmds := make([]*redis.IntCmd, len(chunk))
			for i, e := range chunk {
				cmds[i] = pipe.ZRem(actx, e.key, e.members...)
			}
			_, err := pipe.Exec(actx)
			cancel()
			if err != nil {
				for i, cmd := range cmds {
					if cmd.Err() == nil {
						continue
					}
					e := chunk[i]
					if rerr := writeRetry(ctx, stopping, cfg.Name, t.typ, "zrem", e.key, func(rctx context.Context) error {
						return client.ZRem(rctx, e.key, e.members...).Err()
					}); rerr != nil {
						return rerr
					}
				}
			}
		}
	}

	// 2. Updates + Inserts -> 合并后按 key 批量 ZADD / ZADD NX
	mergedRows := make([]row, 0, len(updates)+len(inserts))
	mergedRows = append(mergedRows, updates...)
	mergedRows = append(mergedRows, inserts...)
	if len(mergedRows) == 0 {
		return nil
	}
	entries, err := mergeRedisZSetWrites(cfg.KeyTemplate, mergedRows, nx)
	if err != nil {
		return err
	}
	op := "zadd"
	if nx {
		op = "zadd_nx"
	}
	for start := 0; start < len(entries); start += redisPipelineBatch {
		if shouldStop(ctx, stopping) {
			return fmt.Errorf("sink %s stopped: refuse redis %s", cfg.Name, op)
		}
		end := start + redisPipelineBatch
		if end > len(entries) {
			end = len(entries)
		}
		chunk := entries[start:end]
		actx, cancel := context.WithTimeout(context.WithoutCancel(ctx), writeTimeout)
		pipe := client.Pipeline()
		cmds := make([]*redis.IntCmd, len(chunk))
		for i, e := range chunk {
			if nx {
				cmds[i] = pipe.ZAddNX(actx, e.key, e.members...)
			} else {
				cmds[i] = pipe.ZAdd(actx, e.key, e.members...)
			}
		}
		_, err := pipe.Exec(actx)
		cancel()
		if err != nil {
			for i, cmd := range cmds {
				if cmd.Err() == nil {
					continue
				}
				e := chunk[i]
				if rerr := writeRetry(ctx, stopping, cfg.Name, t.typ, op, e.key, func(rctx context.Context) error {
					if nx {
						return client.ZAddNX(rctx, e.key, e.members...).Err()
					}
					return client.ZAdd(rctx, e.key, e.members...).Err()
				}); rerr != nil {
					return rerr
				}
			}
		}
	}
	return nil
}

type listWriteEntry struct {
	key    string
	values []any
}

// mergeRedisListWrites 将同一 key 下的列表元素按顺序合并后再写出。
func mergeRedisListWrites(keyTmpl string, cols []string, rows []row) ([]listWriteEntry, error) {
	if len(rows) == 0 {
		return nil, nil
	}
	byKey := make(map[string][]any)
	var keyOrder []string
	for _, r := range rows {
		key := renderKey(keyTmpl, r)
		if key == "" {
			return nil, fmt.Errorf("redis key template %q rendered empty key", keyTmpl)
		}
		val, err := redisValue(r, cols)
		if err != nil {
			return nil, err
		}
		if _, ok := byKey[key]; !ok {
			keyOrder = append(keyOrder, key)
		}
		byKey[key] = append(byKey[key], val)
	}
	out := make([]listWriteEntry, 0, len(keyOrder))
	for _, k := range keyOrder {
		vals := byKey[k]
		for start := 0; start < len(vals); start += redisPipelineBatch {
			end := start + redisPipelineBatch
			if end > len(vals) {
				end = len(vals)
			}
			out = append(out, listWriteEntry{key: k, values: vals[start:end]})
		}
	}
	return out, nil
}

func writeRedisList(ctx context.Context, stopping <-chan struct{}, cfg writerCfg, t *target, client redis.UniversalClient, cols []string, inserts, updates, deletes []row) error {
	isLPush := strings.EqualFold(strings.TrimSpace(cfg.ListMode), "lpush")

	// list 类型不支持删除模式：校验阶段已拒绝 enable_delete，这里兜底防止误写。
	if len(deletes) > 0 {
		return fmt.Errorf("sink %s: redis list 下游不支持删除模式", cfg.Name)
	}

	// Updates + Inserts -> 按 key 合并后批量 RPUSH / LPUSH
	mergedRows := make([]row, 0, len(updates)+len(inserts))
	mergedRows = append(mergedRows, updates...)
	mergedRows = append(mergedRows, inserts...)
	if len(mergedRows) == 0 {
		return nil
	}
	entries, err := mergeRedisListWrites(cfg.KeyTemplate, cols, mergedRows)
	if err != nil {
		return err
	}
	op := "rpush"
	if isLPush {
		op = "lpush"
	}
	for start := 0; start < len(entries); start += redisPipelineBatch {
		if shouldStop(ctx, stopping) {
			return fmt.Errorf("sink %s stopped: refuse redis %s", cfg.Name, op)
		}
		end := start + redisPipelineBatch
		if end > len(entries) {
			end = len(entries)
		}
		chunk := entries[start:end]
		actx, cancel := context.WithTimeout(context.WithoutCancel(ctx), writeTimeout)
		pipe := client.Pipeline()
		cmds := make([]*redis.IntCmd, len(chunk))
		for i, e := range chunk {
			if isLPush {
				cmds[i] = pipe.LPush(actx, e.key, e.values...)
			} else {
				cmds[i] = pipe.RPush(actx, e.key, e.values...)
			}
		}
		_, err := pipe.Exec(actx)
		cancel()
		if err != nil {
			for i, cmd := range cmds {
				if cmd.Err() == nil {
					continue
				}
				e := chunk[i]
				if rerr := writeRetry(ctx, stopping, cfg.Name, t.typ, op, e.key, func(rctx context.Context) error {
					if isLPush {
						return client.LPush(rctx, e.key, e.values...).Err()
					}
					return client.RPush(rctx, e.key, e.values...).Err()
				}); rerr != nil {
					return rerr
				}
			}
		}
	}
	return nil
}

type setEntry struct {
	key     string
	members []any
}

// mergeRedisSetMembers 按 key 合并去重 set 成员（单列标量字符串，多列 JSON 对象）。
func mergeRedisSetMembers(keyTmpl string, cols []string, rows []row) ([]setEntry, error) {
	if len(rows) == 0 {
		return nil, nil
	}
	type acc struct {
		members []any
		seen    map[string]struct{}
	}
	byKey := make(map[string]*acc)
	var keyOrder []string
	for _, r := range rows {
		key := renderKey(keyTmpl, r)
		if key == "" {
			return nil, fmt.Errorf("redis key template %q rendered empty key", keyTmpl)
		}
		member, err := redisValue(r, cols)
		if err != nil {
			return nil, err
		}
		a := byKey[key]
		if a == nil {
			a = &acc{seen: make(map[string]struct{})}
			byKey[key] = a
			keyOrder = append(keyOrder, key)
		}
		if _, ok := a.seen[member]; ok {
			continue
		}
		a.seen[member] = struct{}{}
		a.members = append(a.members, member)
	}
	out := make([]setEntry, 0, len(keyOrder))
	for _, k := range keyOrder {
		members := byKey[k].members
		for start := 0; start < len(members); start += redisPipelineBatch {
			end := start + redisPipelineBatch
			if end > len(members) {
				end = len(members)
			}
			out = append(out, setEntry{key: k, members: members[start:end]})
		}
	}
	return out, nil
}

func writeRedisSet(ctx context.Context, stopping <-chan struct{}, cfg writerCfg, t *target, client redis.UniversalClient, cols []string, inserts, updates, deletes []row) error {
	// 1. Deletes -> 按 key 合并 SREM
	if len(deletes) > 0 {
		delEntries, err := mergeRedisSetMembers(cfg.KeyTemplate, cols, deletes)
		if err != nil {
			return err
		}
		for start := 0; start < len(delEntries); start += redisPipelineBatch {
			if shouldStop(ctx, stopping) {
				return fmt.Errorf("sink %s stopped: refuse redis srem", cfg.Name)
			}
			end := start + redisPipelineBatch
			if end > len(delEntries) {
				end = len(delEntries)
			}
			chunk := delEntries[start:end]
			actx, cancel := context.WithTimeout(context.WithoutCancel(ctx), writeTimeout)
			pipe := client.Pipeline()
			cmds := make([]*redis.IntCmd, len(chunk))
			for i, e := range chunk {
				cmds[i] = pipe.SRem(actx, e.key, e.members...)
			}
			_, err := pipe.Exec(actx)
			cancel()
			if err != nil {
				for i, cmd := range cmds {
					if cmd.Err() == nil {
						continue
					}
					e := chunk[i]
					if rerr := writeRetry(ctx, stopping, cfg.Name, t.typ, "srem", e.key, func(rctx context.Context) error {
						return client.SRem(rctx, e.key, e.members...).Err()
					}); rerr != nil {
						return rerr
					}
				}
			}
		}
	}

	// 2. Updates + Inserts -> 按 key 合并后批量 SADD
	mergedRows := make([]row, 0, len(updates)+len(inserts))
	mergedRows = append(mergedRows, updates...)
	mergedRows = append(mergedRows, inserts...)
	if len(mergedRows) == 0 {
		return nil
	}
	entries, err := mergeRedisSetMembers(cfg.KeyTemplate, cols, mergedRows)
	if err != nil {
		return err
	}
	for start := 0; start < len(entries); start += redisPipelineBatch {
		if shouldStop(ctx, stopping) {
			return fmt.Errorf("sink %s stopped: refuse redis sadd", cfg.Name)
		}
		end := start + redisPipelineBatch
		if end > len(entries) {
			end = len(entries)
		}
		chunk := entries[start:end]
		actx, cancel := context.WithTimeout(context.WithoutCancel(ctx), writeTimeout)
		pipe := client.Pipeline()
		cmds := make([]*redis.IntCmd, len(chunk))
		for i, e := range chunk {
			cmds[i] = pipe.SAdd(actx, e.key, e.members...)
		}
		_, err := pipe.Exec(actx)
		cancel()
		if err != nil {
			for i, cmd := range cmds {
				if cmd.Err() == nil {
					continue
				}
				e := chunk[i]
				if rerr := writeRetry(ctx, stopping, cfg.Name, t.typ, "sadd", e.key, func(rctx context.Context) error {
					return client.SAdd(rctx, e.key, e.members...).Err()
				}); rerr != nil {
					return rerr
				}
			}
		}
	}
	return nil
}

// redisZSetScore 将 score 列解析为有限 float64。
func redisZSetScore(v any) (float64, error) {
	if v == nil {
		return 0, fmt.Errorf("redis zset score is nil")
	}
	var f float64
	switch x := v.(type) {
	case float64:
		f = x
	case float32:
		f = float64(x)
	case int:
		f = float64(x)
	case int64:
		f = float64(x)
	case int32:
		f = float64(x)
	case uint:
		f = float64(x)
	case uint64:
		f = float64(x)
	case uint32:
		f = float64(x)
	case json.Number:
		var err error
		f, err = x.Float64()
		if err != nil {
			return 0, fmt.Errorf("invalid redis zset score %q: %w", x.String(), err)
		}
	case string:
		var err error
		f, err = strconv.ParseFloat(strings.TrimSpace(x), 64)
		if err != nil {
			return 0, fmt.Errorf("invalid redis zset score %q: %w", x, err)
		}
	default:
		return 0, fmt.Errorf("unsupported redis zset score type %T", v)
	}
	if math.IsNaN(f) || math.IsInf(f, 0) {
		return 0, fmt.Errorf("invalid redis zset score: %v", f)
	}
	return f, nil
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

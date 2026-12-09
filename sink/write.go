package sink

import (
	"context"
	"fmt"
	"sync"
	"time"

	"datacenter/app"

	"github.com/segmentio/kafka-go"
	"go.uber.org/zap"
)

const (
	writeTimeout        = 30 * time.Second
	writeChunkConc      = 4
	rabbitWriteChunkMax = 2500
)

// writeBatch 按目标类型批量写入。
// SQL：d → upsert(c/u)；Mongo / ES：d → u → c；redis 批量 pipeline（失败回退逐 key）。
// kafka / rabbitmq：只对 u 去重后整行转发（含 _op，含 d），不走 enable_delete 分桶。
// kw / rp 仅目标为 kafka / rabbitmq 时由下游 worker 传入长寿命资源；其它目标传 nil。
// 单次提交下游最多 maxWriteRows 行，超出按块切分；每块失败只重试该块。
// 已收到退出信号时拒绝新写；已读未写缓冲不排空（重启可重放）。
func writeBatch(ctx context.Context, stopping <-chan struct{}, cfg writerCfg, t *target, cols []string, rows []row, kw *kafka.Writer, rp *rabbitPublisher) error {
	if shouldStop(ctx, stopping) {
		return fmt.Errorf("sink %s stopped: refuse write", cfg.Name)
	}
	switch {
	case t.kafka != nil:
		return writeRowChunks(ctx, stopping, cfg.Name, t.typ, "write", dedupeUpdates(rows, cfg.UniqueID), func(actx context.Context, chunk []row) error {
			return writeKafka(actx, cfg, kw, chunk)
		})
	case t.rabbit != nil:
		return writeRowChunksSized(ctx, stopping, cfg.Name, t.typ, "publish", dedupeUpdates(rows, cfg.UniqueID), rabbitWriteChunkMax, func(actx context.Context, chunk []row) error {
			return writeRabbit(actx, cfg, t, rp, chunk)
		})
	}

	inserts, updates, deletes, err := prepareBatch(rows, cfg.UniqueID, cfg.EnableDelete)
	if err != nil {
		return err
	}
	biz := businessCols(cols)
	switch {
	case t.sql != nil:
		sqlConc := writeChunkConc
		if t.typ == "risingwave" {
			// RisingWave 前端解析超大并发 multi-value INSERT 易 OOM/重启，串行分块更稳更快。
			sqlConc = 1
		}
		if err := writeRowChunksParallel(ctx, stopping, cfg.Name, t.typ, "delete", deletes, sqlConc, func(actx context.Context, chunk []row) error {
			return writeSQLDeletes(actx, cfg, t, chunk)
		}); err != nil {
			return err
		}
		// prepareBatch 已按 unique_id 去重，upsert 各块主键互不冲突，可并发写出。
		return writeRowChunksParallel(ctx, stopping, cfg.Name, t.typ, "upsert", mergeUpsertRows(updates, inserts), sqlConc, func(actx context.Context, chunk []row) error {
			return writeSQLUpsert(actx, cfg, t, biz, chunk)
		})
	case t.mongo != nil:
		if err := writeRowChunks(ctx, stopping, cfg.Name, t.typ, "delete", deletes, func(actx context.Context, chunk []row) error {
			return writeMongoDeletes(actx, cfg, t, chunk)
		}); err != nil {
			return err
		}
		if err := writeRowChunks(ctx, stopping, cfg.Name, t.typ, "update", updates, func(actx context.Context, chunk []row) error {
			return writeMongoUpdates(actx, cfg, t, biz, chunk)
		}); err != nil {
			return err
		}
		return writeRowChunks(ctx, stopping, cfg.Name, t.typ, "insert", inserts, func(actx context.Context, chunk []row) error {
			return writeMongoInserts(actx, cfg, t, biz, chunk)
		})
	case t.es != nil:
		if err := writeRowChunksParallel(ctx, stopping, cfg.Name, t.typ, "bulk_delete", deletes, writeChunkConc, func(actx context.Context, chunk []row) error {
			return writeES(actx, cfg, t, biz, nil, nil, chunk)
		}); err != nil {
			return err
		}
		if err := writeRowChunksParallel(ctx, stopping, cfg.Name, t.typ, "bulk_update", updates, writeChunkConc, func(actx context.Context, chunk []row) error {
			return writeES(actx, cfg, t, biz, nil, chunk, nil)
		}); err != nil {
			return err
		}
		return writeRowChunksParallel(ctx, stopping, cfg.Name, t.typ, "bulk_insert", inserts, writeChunkConc, func(actx context.Context, chunk []row) error {
			return writeES(actx, cfg, t, biz, chunk, nil, nil)
		})
	case t.redis != nil:
		return writeRedis(ctx, stopping, cfg, t, biz, inserts, updates, deletes)
	default:
		return fmt.Errorf("unsupported sink destination type %s", t.typ)
	}
}

// writeRowChunks 按 maxWriteRows 切块顺序写出；每块独立 writeRetry。
func writeRowChunks(ctx context.Context, stopping <-chan struct{}, name, dstType, op string, rows []row, fn func(context.Context, []row) error) error {
	return writeRowChunksSized(ctx, stopping, name, dstType, op, rows, maxWriteRows, fn)
}

func writeRowChunksSized(ctx context.Context, stopping <-chan struct{}, name, dstType, op string, rows []row, chunkSize int, fn func(context.Context, []row) error) error {
	for _, chunk := range chunkRows(rows, chunkSize) {
		chunk := chunk
		if err := writeRetry(ctx, stopping, name, dstType, op, "", func(actx context.Context) error {
			return fn(actx, chunk)
		}); err != nil {
			return err
		}
	}
	return nil
}

// writeRowChunksParallel 按 maxWriteRows 切块并限制最多 conc 路并发写出；每块独立 writeRetry。
func writeRowChunksParallel(ctx context.Context, stopping <-chan struct{}, name, dstType, op string, rows []row, conc int, fn func(context.Context, []row) error) error {
	chunks := chunkRows(rows, maxWriteRows)
	if len(chunks) == 0 {
		return nil
	}
	if len(chunks) == 1 || conc <= 1 {
		return writeRowChunks(ctx, stopping, name, dstType, op, rows, fn)
	}
	if conc > len(chunks) {
		conc = len(chunks)
	}
	pctx, cancel := context.WithCancel(ctx)
	defer cancel()

	jobs := make(chan []row, len(chunks))
	for _, c := range chunks {
		jobs <- c
	}
	close(jobs)

	var (
		wg       sync.WaitGroup
		errOnce  sync.Once
		firstErr error
	)
	for i := 0; i < conc; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for chunk := range jobs {
				if pctx.Err() != nil {
					return
				}
				if err := writeRetry(pctx, stopping, name, dstType, op, "", func(actx context.Context) error {
					return fn(actx, chunk)
				}); err != nil {
					errOnce.Do(func() {
						firstErr = err
						cancel()
					})
					return
				}
			}
		}()
	}
	wg.Wait()
	return firstErr
}

// writeRetry 下游写出失败时打 Error（统一 msg=sink_write_retry）并隔 1s 重试，直到成功或停机。
// 退出信号已到：拒绝新写；若已进入当次写出则用 WithoutCancel 等写完，不再重试。
// detail 可选补充信息（如 redis key）。
func writeRetry(ctx context.Context, stopping <-chan struct{}, name, dstType, op, detail string, fn func(context.Context) error) error {
	if shouldStop(ctx, stopping) {
		return fmt.Errorf("sink %s stopped: refuse %s write", name, dstType)
	}
	for {
		actx, cancel := context.WithTimeout(context.WithoutCancel(ctx), writeTimeout)
		err := fn(actx)
		cancel()
		if err == nil {
			return nil
		}
		if shouldStop(ctx, stopping) {
			app.Logger.Error("sink exit write failed",
				zap.String("name", name), zap.String("dst_type", dstType), zap.String("op", op), zap.Error(err))
			return fmt.Errorf("sink %s stopped during %s write", name, dstType)
		}
		fields := []zap.Field{
			zap.String("name", name),
			zap.String("dst_type", dstType),
			zap.String("op", op),
			zap.Error(err),
		}
		if detail != "" {
			fields = append(fields, zap.String("detail", detail))
		}
		app.Logger.Error("sink_write_retry", fields...)
		if !sleep(ctx, stopping, time.Second) {
			return fmt.Errorf("sink %s stopped: refuse %s write retry", name, dstType)
		}
	}
}

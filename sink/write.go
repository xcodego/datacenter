package sink

import (
	"context"
	"fmt"
	"time"

	"datacenter/app"

	"github.com/segmentio/kafka-go"
	"go.uber.org/zap"
)

const writeTimeout = 30 * time.Second

// writeBatch 按目标类型批量写入。
// SQL：d → upsert(c/u)；Mongo / ES：d → u → c；redis 逐 key。
// kafka / rabbitmq：只对 u 去重后整行转发（含 _op，含 d），不走 enable_delete 分桶。
// kw 仅目标为 kafka 时由下游 worker 传入长寿命 Writer；其它目标传 nil。
// 单次提交下游最多 maxWriteRows 行，超出按块切分；每块失败只重试该块。
// 已收到退出信号时拒绝新写；已读未写缓冲不排空（重启可重放）。
func writeBatch(ctx context.Context, stopping <-chan struct{}, cfg writerCfg, t *target, cols []string, rows []row, kw *kafka.Writer) error {
	if shouldStop(ctx, stopping) {
		return fmt.Errorf("sink %s stopped: refuse write", cfg.Name)
	}
	switch {
	case t.kafka != nil:
		return writeRowChunks(ctx, stopping, cfg.Name, t.typ, "write", dedupeUpdates(rows, cfg.UniqueID), func(actx context.Context, chunk []row) error {
			return writeKafka(actx, cfg, kw, chunk)
		})
	case t.rabbit != nil:
		return writeRowChunks(ctx, stopping, cfg.Name, t.typ, "publish", dedupeUpdates(rows, cfg.UniqueID), func(actx context.Context, chunk []row) error {
			return writeRabbit(actx, cfg, t, chunk)
		})
	}

	inserts, updates, deletes, err := prepareBatch(rows, cfg.UniqueID, cfg.EnableDelete)
	if err != nil {
		return err
	}
	biz := businessCols(cols)
	switch {
	case t.sql != nil:
		if err := writeRowChunks(ctx, stopping, cfg.Name, t.typ, "delete", deletes, func(actx context.Context, chunk []row) error {
			return writeSQLDeletes(actx, cfg, t, chunk)
		}); err != nil {
			return err
		}
		return writeRowChunks(ctx, stopping, cfg.Name, t.typ, "upsert", mergeUpsertRows(updates, inserts), func(actx context.Context, chunk []row) error {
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
		if err := writeRowChunks(ctx, stopping, cfg.Name, t.typ, "bulk_delete", deletes, func(actx context.Context, chunk []row) error {
			return writeES(actx, cfg, t, biz, nil, nil, chunk)
		}); err != nil {
			return err
		}
		if err := writeRowChunks(ctx, stopping, cfg.Name, t.typ, "bulk_update", updates, func(actx context.Context, chunk []row) error {
			return writeES(actx, cfg, t, biz, nil, chunk, nil)
		}); err != nil {
			return err
		}
		return writeRowChunks(ctx, stopping, cfg.Name, t.typ, "bulk_insert", inserts, func(actx context.Context, chunk []row) error {
			return writeES(actx, cfg, t, biz, chunk, nil, nil)
		})
	case t.redis != nil:
		return writeRedis(ctx, stopping, cfg, t, biz, inserts, updates, deletes)
	default:
		return fmt.Errorf("unsupported sink destination type %s", t.typ)
	}
}

// writeRowChunks 按 maxWriteRows 切块写出；每块独立 writeRetry。
func writeRowChunks(ctx context.Context, stopping <-chan struct{}, name, dstType, op string, rows []row, fn func(context.Context, []row) error) error {
	for _, chunk := range chunkRows(rows, maxWriteRows) {
		chunk := chunk
		if err := writeRetry(ctx, stopping, name, dstType, op, "", func(actx context.Context) error {
			return fn(actx, chunk)
		}); err != nil {
			return err
		}
	}
	return nil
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

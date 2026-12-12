package engine

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/segmentio/kafka-go"
)

// ErrKafkaConsumeStopped 表示消费循环被优雅停止（非错误）。
var ErrKafkaConsumeStopped = errors.New("kafka consume stopped")

const kafkaConsumeMaxReaders = 64

// KafkaConsumeMessage 是 engine.consume 回调收到的单条消息。
type KafkaConsumeMessage struct {
	Partition int
	Offset    int64
	Key       string
	Value     string
	Time      time.Time
}

// KafkaConsumeOpts 为 ConsumeGroup / engine.consume 的配置。
// 数值类字段 <=0 时使用默认值（commit_interval_ms 除外：0 表示关闭按时间合批）。
type KafkaConsumeOpts struct {
	Topic   string
	GroupID string
	// StartOffset 仅在该消费组对应分区尚无已提交位点时生效（FirstOffset / LastOffset）。
	StartOffset int64

	RetryMS   int // 回调 false 后重试间隔，默认 1000
	IdleMS    int // 暂无消息时空闲等待，默认 500
	MinBytes  int // Fetch MinBytes，默认 1
	MaxBytes  int // Fetch MaxBytes，默认 10_000_000
	MaxWaitMS int // Fetch MaxWait，默认 500

	// CommitBatchSize：回调 true 后攒够多少条再 CommitMessages，默认 1（每条立即提交）。
	CommitBatchSize int
	// CommitIntervalMS：有未提交 pending 时，距首条 pending 超过该毫秒则刷出；0=不按时间合批。
	CommitIntervalMS int

	// Readers：同消费组内并行 Reader 数量，默认 1，最大 64。
	// 多 Reader 时 Kafka 会在组内再均衡分区；Lua 回调经互斥串行调用（LState 非并发安全）。
	// consume_batch 下每个 Reader 各自独立攒批（不会跨 Reader 拼批）。
	Readers int

	// BatchMax / BatchMS：仅 ConsumeGroupBatch / engine.consume_batch 使用。
	BatchMax int // 一批最多条数，默认 100，上限 10000
	BatchMS  int // 距本批首条最多等待毫秒，默认 1000
}

const kafkaConsumeBatchMaxCap = 10000

// Normalize 填充默认值（可重复调用）。
func (o *KafkaConsumeOpts) Normalize() {
	if o.RetryMS <= 0 {
		o.RetryMS = 1000
	}
	if o.IdleMS <= 0 {
		o.IdleMS = 500
	}
	if o.MinBytes <= 0 {
		o.MinBytes = 1
	}
	if o.MaxBytes <= 0 {
		o.MaxBytes = 10_000_000
	}
	if o.MaxWaitMS <= 0 {
		o.MaxWaitMS = 500
	}
	if o.CommitBatchSize <= 0 {
		o.CommitBatchSize = 1
	}
	if o.CommitIntervalMS < 0 {
		o.CommitIntervalMS = 0
	}
	if o.Readers <= 0 {
		o.Readers = 1
	}
	if o.Readers > kafkaConsumeMaxReaders {
		o.Readers = kafkaConsumeMaxReaders
	}
	if o.BatchMax <= 0 {
		o.BatchMax = 100
	}
	if o.BatchMax > kafkaConsumeBatchMaxCap {
		o.BatchMax = kafkaConsumeBatchMaxCap
	}
	if o.BatchMS <= 0 {
		o.BatchMS = 1000
	}
	if o.StartOffset != kafka.LastOffset {
		o.StartOffset = kafka.FirstOffset
	}
}

// ConsumeGroup 按消费组持续拉取消息：
// - onMsg 返回 true：纳入提交合批（或立即提交），然后拉下一条
// - onMsg 返回 false：不纳入合批，waitRetry 后重试同一条
// - waitRetry / waitIdle 返回 ErrKafkaConsumeStopped：优雅退出前 flush 已确认 pending
// - ctx 取消：尽量 flush 后返回 ctx.Err()
// - opts.Readers > 1：启动多个 Reader（同 group），回调加锁串行
func (e *kafkaEngine) ConsumeGroup(
	ctx context.Context,
	opts KafkaConsumeOpts,
	onMsg func(msg KafkaConsumeMessage, idx int64) (commit bool, err error),
	waitRetry func() error,
	waitIdle func() error,
	stopped func() bool,
) (committed int64, err error) {
	opts.Normalize()
	topic := strings.TrimSpace(opts.Topic)
	groupID := strings.TrimSpace(opts.GroupID)
	if topic == "" {
		return 0, fmt.Errorf("topic required")
	}
	if groupID == "" {
		return 0, fmt.Errorf("group_id required")
	}
	if onMsg == nil {
		return 0, fmt.Errorf("onMsg required")
	}
	if waitRetry == nil {
		waitRetry = func() error { return sleepCtx(ctx, time.Duration(opts.RetryMS)*time.Millisecond) }
	}
	if waitIdle == nil {
		waitIdle = func() error { return sleepCtx(ctx, time.Duration(opts.IdleMS)*time.Millisecond) }
	}
	if stopped == nil {
		stopped = func() bool { return ctx.Err() != nil }
	}

	if opts.Readers == 1 {
		return e.consumeGroupOne(ctx, opts, onMsg, waitRetry, waitIdle, stopped, nil)
	}

	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	var (
		cbMu       sync.Mutex
		idxSeq     atomic.Int64
		committedN atomic.Int64
		wg         sync.WaitGroup
		errMu      sync.Mutex
		firstErr   error
	)
	setErr := func(err error) {
		if err == nil || errors.Is(err, ErrKafkaConsumeStopped) {
			return
		}
		if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
			return
		}
		errMu.Lock()
		if firstErr == nil {
			firstErr = err
			cancel() // 打断其它 reader
		}
		errMu.Unlock()
	}
	stoppedAll := func() bool {
		return stopped() || runCtx.Err() != nil
	}
	safeOnMsg := func(msg KafkaConsumeMessage, idx int64) (bool, error) {
		cbMu.Lock()
		defer cbMu.Unlock()
		return onMsg(msg, idx)
	}

	for i := 0; i < opts.Readers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			n, err := e.consumeGroupOne(runCtx, opts, safeOnMsg, waitRetry, waitIdle, stoppedAll, &idxSeq)
			committedN.Add(n)
			if err != nil {
				setErr(err)
			}
		}()
	}
	wg.Wait()

	errMu.Lock()
	err = firstErr
	errMu.Unlock()
	if err != nil {
		return committedN.Load(), err
	}
	if ctx.Err() != nil && !stopped() {
		return committedN.Load(), ctx.Err()
	}
	return committedN.Load(), nil
}

// consumeGroupOne 单个 Reader 消费循环。
// idxSeq 非 nil 时由调用方分配 idx（多 Reader）；为 nil 时本函数自增。
func (e *kafkaEngine) consumeGroupOne(
	ctx context.Context,
	opts KafkaConsumeOpts,
	onMsg func(msg KafkaConsumeMessage, idx int64) (commit bool, err error),
	waitRetry func() error,
	waitIdle func() error,
	stopped func() bool,
	idxSeq *atomic.Int64,
) (committed int64, err error) {
	r := kafka.NewReader(kafka.ReaderConfig{
		Brokers:        e.brokers,
		GroupID:        opts.GroupID,
		Topic:          opts.Topic,
		StartOffset:    opts.StartOffset,
		MinBytes:       opts.MinBytes,
		MaxBytes:       opts.MaxBytes,
		MaxWait:        time.Duration(opts.MaxWaitMS) * time.Millisecond,
		CommitInterval: 0,
		Dialer:         e.dialer,
	})
	defer func() { _ = r.Close() }()

	var (
		pending      []kafka.Message
		pendingSince time.Time
		localIdx     int64
	)

	nextIdx := func() int64 {
		if idxSeq != nil {
			return idxSeq.Add(1)
		}
		localIdx++
		return localIdx
	}

	flush := func() error {
		if len(pending) == 0 {
			return nil
		}
		if err := r.CommitMessages(ctx, pending...); err != nil {
			return err
		}
		committed += int64(len(pending))
		pending = pending[:0]
		pendingSince = time.Time{}
		return nil
	}

	flushIfDue := func(force bool) error {
		if len(pending) == 0 {
			return nil
		}
		if force || len(pending) >= opts.CommitBatchSize {
			return flush()
		}
		if opts.CommitIntervalMS > 0 && !pendingSince.IsZero() &&
			time.Since(pendingSince) >= time.Duration(opts.CommitIntervalMS)*time.Millisecond {
			return flush()
		}
		return nil
	}

	finishOK := func() (int64, error) {
		if err := flush(); err != nil {
			if ctx.Err() != nil {
				return committed, ctx.Err()
			}
			return committed, err
		}
		return committed, nil
	}

	for {
		if err := ctx.Err(); err != nil {
			_ = flush()
			return committed, err
		}
		if stopped() {
			return finishOK()
		}
		if err := flushIfDue(false); err != nil {
			if ctx.Err() != nil {
				return committed, ctx.Err()
			}
			return committed, err
		}

		fetchTimeout := time.Duration(opts.MaxWaitMS)*time.Millisecond + time.Second
		if fetchTimeout < 1500*time.Millisecond {
			fetchTimeout = 1500 * time.Millisecond
		}
		cctx, cancel := context.WithTimeout(ctx, fetchTimeout)
		kmsg, ferr := r.FetchMessage(cctx)
		cancel()
		if ferr != nil {
			if ctx.Err() != nil {
				_ = flush()
				return committed, ctx.Err()
			}
			if stopped() {
				return finishOK()
			}
			if err := flushIfDue(false); err != nil {
				return committed, err
			}
			if werr := waitIdle(); werr != nil {
				if errors.Is(werr, ErrKafkaConsumeStopped) || stopped() {
					return finishOK()
				}
				_ = flush()
				return committed, werr
			}
			continue
		}

		msg := KafkaConsumeMessage{
			Partition: kmsg.Partition,
			Offset:    kmsg.Offset,
			Key:       string(kmsg.Key),
			Value:     string(kmsg.Value),
			Time:      kmsg.Time,
		}
		idx := nextIdx()

		for {
			commit, herr := onMsg(msg, idx)
			if herr != nil {
				_ = flush()
				return committed, herr
			}
			if commit {
				if len(pending) == 0 {
					pendingSince = time.Now()
				}
				pending = append(pending, kmsg)
				if err := flushIfDue(false); err != nil {
					if ctx.Err() != nil {
						return committed, ctx.Err()
					}
					return committed, err
				}
				if stopped() || ctx.Err() != nil {
					n, ferr := finishOK()
					if ctx.Err() != nil && !stopped() {
						return n, ctx.Err()
					}
					return n, ferr
				}
				break
			}
			if stopped() {
				return finishOK()
			}
			if err := flushIfDue(false); err != nil {
				return committed, err
			}
			if werr := waitRetry(); werr != nil {
				if errors.Is(werr, ErrKafkaConsumeStopped) || stopped() {
					return finishOK()
				}
				_ = flush()
				return committed, werr
			}
		}
	}
}

// ConsumeGroupBatch 按消费组攒批消费：
// - 每个 Reader 各自攒批（batch_max / batch_ms），互不拼批
// - onBatch 返回 true：整批 CommitMessages；false：整批不提交，waitRetry 后重试同一批
// - 攒批中停止：未交付回调的消息不提交（可再投递）
func (e *kafkaEngine) ConsumeGroupBatch(
	ctx context.Context,
	opts KafkaConsumeOpts,
	onBatch func(msgs []KafkaConsumeMessage, batchIdx int64) (commit bool, err error),
	waitRetry func() error,
	waitIdle func() error,
	stopped func() bool,
) (committed int64, err error) {
	opts.Normalize()
	topic := strings.TrimSpace(opts.Topic)
	groupID := strings.TrimSpace(opts.GroupID)
	if topic == "" {
		return 0, fmt.Errorf("topic required")
	}
	if groupID == "" {
		return 0, fmt.Errorf("group_id required")
	}
	if onBatch == nil {
		return 0, fmt.Errorf("onBatch required")
	}
	if waitRetry == nil {
		waitRetry = func() error { return sleepCtx(ctx, time.Duration(opts.RetryMS)*time.Millisecond) }
	}
	if waitIdle == nil {
		waitIdle = func() error { return sleepCtx(ctx, time.Duration(opts.IdleMS)*time.Millisecond) }
	}
	if stopped == nil {
		stopped = func() bool { return ctx.Err() != nil }
	}

	if opts.Readers == 1 {
		return e.consumeGroupBatchOne(ctx, opts, onBatch, waitRetry, waitIdle, stopped, nil)
	}

	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	var (
		cbMu       sync.Mutex
		idxSeq     atomic.Int64
		committedN atomic.Int64
		wg         sync.WaitGroup
		errMu      sync.Mutex
		firstErr   error
	)
	setErr := func(err error) {
		if err == nil || errors.Is(err, ErrKafkaConsumeStopped) {
			return
		}
		if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
			return
		}
		errMu.Lock()
		if firstErr == nil {
			firstErr = err
			cancel()
		}
		errMu.Unlock()
	}
	stoppedAll := func() bool {
		return stopped() || runCtx.Err() != nil
	}
	safeOnBatch := func(msgs []KafkaConsumeMessage, batchIdx int64) (bool, error) {
		cbMu.Lock()
		defer cbMu.Unlock()
		return onBatch(msgs, batchIdx)
	}

	for i := 0; i < opts.Readers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			n, err := e.consumeGroupBatchOne(runCtx, opts, safeOnBatch, waitRetry, waitIdle, stoppedAll, &idxSeq)
			committedN.Add(n)
			if err != nil {
				setErr(err)
			}
		}()
	}
	wg.Wait()

	errMu.Lock()
	err = firstErr
	errMu.Unlock()
	if err != nil {
		return committedN.Load(), err
	}
	if ctx.Err() != nil && !stopped() {
		return committedN.Load(), ctx.Err()
	}
	return committedN.Load(), nil
}

func (e *kafkaEngine) consumeGroupBatchOne(
	ctx context.Context,
	opts KafkaConsumeOpts,
	onBatch func(msgs []KafkaConsumeMessage, batchIdx int64) (commit bool, err error),
	waitRetry func() error,
	waitIdle func() error,
	stopped func() bool,
	idxSeq *atomic.Int64,
) (committed int64, err error) {
	r := kafka.NewReader(kafka.ReaderConfig{
		Brokers:        e.brokers,
		GroupID:        opts.GroupID,
		Topic:          opts.Topic,
		StartOffset:    opts.StartOffset,
		MinBytes:       opts.MinBytes,
		MaxBytes:       opts.MaxBytes,
		MaxWait:        time.Duration(opts.MaxWaitMS) * time.Millisecond,
		CommitInterval: 0,
		Dialer:         e.dialer,
	})
	defer func() { _ = r.Close() }()

	var (
		batch     []kafka.Message
		batchMsgs []KafkaConsumeMessage
		batchAt   time.Time
		localIdx  int64
	)

	nextBatchIdx := func() int64 {
		if idxSeq != nil {
			return idxSeq.Add(1)
		}
		localIdx++
		return localIdx
	}

	clearBatch := func() {
		batch = batch[:0]
		batchMsgs = batchMsgs[:0]
		batchAt = time.Time{}
	}

	toMsgs := func() []KafkaConsumeMessage {
		out := make([]KafkaConsumeMessage, len(batchMsgs))
		copy(out, batchMsgs)
		return out
	}

	commitBatch := func() error {
		if len(batch) == 0 {
			return nil
		}
		if err := r.CommitMessages(ctx, batch...); err != nil {
			return err
		}
		committed += int64(len(batch))
		clearBatch()
		return nil
	}

	deliver := func(batchIdx int64) error {
		msgs := toMsgs()
		for {
			commit, herr := onBatch(msgs, batchIdx)
			if herr != nil {
				return herr
			}
			if commit {
				if err := commitBatch(); err != nil {
					return err
				}
				return nil
			}
			// false：整批不提交；若已 stop 则不重试
			if stopped() || ctx.Err() != nil {
				if ctx.Err() != nil && !stopped() {
					return ctx.Err()
				}
				return nil
			}
			if werr := waitRetry(); werr != nil {
				if errors.Is(werr, ErrKafkaConsumeStopped) || stopped() {
					return nil
				}
				return werr
			}
		}
	}

	for {
		if err := ctx.Err(); err != nil {
			return committed, err
		}
		if stopped() {
			// 攒批中未交付：不回调、不提交
			return committed, nil
		}

		// 本批已满 → 交付
		if len(batch) >= opts.BatchMax {
			idx := nextBatchIdx()
			if err := deliver(idx); err != nil {
				if ctx.Err() != nil {
					return committed, ctx.Err()
				}
				return committed, err
			}
			if stopped() || ctx.Err() != nil {
				if ctx.Err() != nil && !stopped() {
					return committed, ctx.Err()
				}
				return committed, nil
			}
			continue
		}

		// 计算本次 Fetch 超时：空批用常规；有消息用剩余 batch_ms
		fetchTimeout := time.Duration(opts.MaxWaitMS)*time.Millisecond + time.Second
		if fetchTimeout < 1500*time.Millisecond {
			fetchTimeout = 1500 * time.Millisecond
		}
		if len(batch) > 0 && !batchAt.IsZero() {
			remain := time.Duration(opts.BatchMS)*time.Millisecond - time.Since(batchAt)
			if remain <= 0 {
				idx := nextBatchIdx()
				if err := deliver(idx); err != nil {
					if ctx.Err() != nil {
						return committed, ctx.Err()
					}
					return committed, err
				}
				if stopped() || ctx.Err() != nil {
					if ctx.Err() != nil && !stopped() {
						return committed, ctx.Err()
					}
					return committed, nil
				}
				continue
			}
			if remain < fetchTimeout {
				fetchTimeout = remain
			}
		}

		cctx, cancel := context.WithTimeout(ctx, fetchTimeout)
		kmsg, ferr := r.FetchMessage(cctx)
		cancel()
		if ferr != nil {
			if ctx.Err() != nil {
				return committed, ctx.Err()
			}
			if stopped() {
				return committed, nil
			}
			// 本批已有消息且时间到 → 交付
			if len(batch) > 0 && !batchAt.IsZero() &&
				time.Since(batchAt) >= time.Duration(opts.BatchMS)*time.Millisecond {
				idx := nextBatchIdx()
				if err := deliver(idx); err != nil {
					if ctx.Err() != nil {
						return committed, ctx.Err()
					}
					return committed, err
				}
				if stopped() || ctx.Err() != nil {
					if ctx.Err() != nil && !stopped() {
						return committed, ctx.Err()
					}
					return committed, nil
				}
				continue
			}
			// 空批：idle 等待
			if len(batch) == 0 {
				if werr := waitIdle(); werr != nil {
					if errors.Is(werr, ErrKafkaConsumeStopped) || stopped() {
						return committed, nil
					}
					return committed, werr
				}
			}
			continue
		}

		if len(batch) == 0 {
			batchAt = time.Now()
		}
		batch = append(batch, kmsg)
		batchMsgs = append(batchMsgs, KafkaConsumeMessage{
			Partition: kmsg.Partition,
			Offset:    kmsg.Offset,
			Key:       string(kmsg.Key),
			Value:     string(kmsg.Value),
			Time:      kmsg.Time,
		})
	}
}

func sleepCtx(ctx context.Context, d time.Duration) error {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}

package engine

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

const rabbitConsumeMaxReaders = 64

// RabbitConsumeMessage 是 RabbitMQ consume / consume_batch 回调消息。
type RabbitConsumeMessage struct {
	Exchange    string
	RoutingKey  string
	Body        string
	ContentType string
	Redelivered bool
	Time        time.Time
}

// RabbitConsumeOpts 为 ConsumeQueue / ConsumeQueueBatch 配置。
type RabbitConsumeOpts struct {
	Queue      string
	Exchange   string
	RoutingKey string
	VHost      string

	Prefetch    int
	RetryMS     int
	IdleMS      int
	Readers     int
	BatchMax    int
	BatchMS     int
	ReconnectMS int

	// BatchMode 由 ConsumeQueueBatch 置 true，影响 prefetch 默认值。
	BatchMode bool
}

// Normalize 填充默认值。
func (o *RabbitConsumeOpts) Normalize() {
	if o.RetryMS <= 0 {
		o.RetryMS = 1000
	}
	if o.IdleMS <= 0 {
		o.IdleMS = 500
	}
	if o.Readers <= 0 {
		o.Readers = 1
	}
	if o.Readers > rabbitConsumeMaxReaders {
		o.Readers = rabbitConsumeMaxReaders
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
	if o.ReconnectMS <= 0 {
		o.ReconnectMS = 1000
	}
	if o.Prefetch <= 0 {
		if o.BatchMode {
			o.Prefetch = o.BatchMax
		} else {
			o.Prefetch = 10
		}
	}
	if strings.TrimSpace(o.VHost) == "" {
		o.VHost = "/"
	}
}

func (e *rabbitEngine) openChannelVHost(vhost string) (*amqp.Connection, *amqp.Channel, error) {
	conn, err := e.connectVHost(vhost)
	if err != nil {
		return nil, nil, err
	}
	ch, err := conn.Channel()
	if err != nil {
		_ = conn.Close()
		return nil, nil, err
	}
	return conn, ch, nil
}

// ensureTopology：缺则按固定默认建 exchange/queue，再 Bind（幂等）。
func ensureRabbitTopology(ch *amqp.Channel, exchange, queue, routingKey string) error {
	if err := ch.ExchangeDeclare(exchange, "topic", true, false, false, false, nil); err != nil {
		return fmt.Errorf("declare exchange %q: %w", exchange, err)
	}
	if _, err := ch.QueueDeclare(queue, true, false, false, false, nil); err != nil {
		return fmt.Errorf("declare queue %q: %w", queue, err)
	}
	if err := ch.QueueBind(queue, routingKey, exchange, false, nil); err != nil {
		return fmt.Errorf("bind queue %q to exchange %q: %w", queue, exchange, err)
	}
	return nil
}

func rabbitDeliveryToMsg(d amqp.Delivery) RabbitConsumeMessage {
	t := d.Timestamp
	return RabbitConsumeMessage{
		Exchange:    d.Exchange,
		RoutingKey:  d.RoutingKey,
		Body:        string(d.Body),
		ContentType: d.ContentType,
		Redelivered: d.Redelivered,
		Time:        t,
	}
}

// ConsumeQueue 持续消费：true=ACK，false=不 ACK 并重试；断线固定间隔重连。
func (e *rabbitEngine) ConsumeQueue(
	ctx context.Context,
	opts RabbitConsumeOpts,
	onMsg func(msg RabbitConsumeMessage, idx int64) (ack bool, err error),
	waitRetry func() error,
	waitIdle func() error,
	stopped func() bool,
) (acked int64, err error) {
	opts.BatchMode = false
	return e.consumeQueueMain(ctx, opts, onMsg, nil, waitRetry, waitIdle, stopped)
}

// ConsumeQueueBatch 攒批消费：整批 ACK / 整批重试；各 reader 各攒各的。
func (e *rabbitEngine) ConsumeQueueBatch(
	ctx context.Context,
	opts RabbitConsumeOpts,
	onBatch func(msgs []RabbitConsumeMessage, batchIdx int64) (ack bool, err error),
	waitRetry func() error,
	waitIdle func() error,
	stopped func() bool,
) (acked int64, err error) {
	opts.BatchMode = true
	return e.consumeQueueMain(ctx, opts, nil, onBatch, waitRetry, waitIdle, stopped)
}

func (e *rabbitEngine) consumeQueueMain(
	ctx context.Context,
	opts RabbitConsumeOpts,
	onMsg func(msg RabbitConsumeMessage, idx int64) (ack bool, err error),
	onBatch func(msgs []RabbitConsumeMessage, batchIdx int64) (ack bool, err error),
	waitRetry func() error,
	waitIdle func() error,
	stopped func() bool,
) (acked int64, err error) {
	opts.Normalize()
	queue := strings.TrimSpace(opts.Queue)
	exchange := strings.TrimSpace(opts.Exchange)
	if queue == "" {
		return 0, fmt.Errorf("queue required")
	}
	if exchange == "" {
		return 0, fmt.Errorf("exchange required")
	}
	if onMsg == nil && onBatch == nil {
		return 0, fmt.Errorf("callback required")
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
		return e.consumeQueueOne(ctx, opts, onMsg, onBatch, waitRetry, waitIdle, stopped, nil)
	}

	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	var (
		cbMu       sync.Mutex
		idxSeq     atomic.Int64
		ackedN     atomic.Int64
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
	safeOnMsg := onMsg
	safeOnBatch := onBatch
	if onMsg != nil {
		safeOnMsg = func(msg RabbitConsumeMessage, idx int64) (bool, error) {
			cbMu.Lock()
			defer cbMu.Unlock()
			return onMsg(msg, idx)
		}
	}
	if onBatch != nil {
		safeOnBatch = func(msgs []RabbitConsumeMessage, batchIdx int64) (bool, error) {
			cbMu.Lock()
			defer cbMu.Unlock()
			return onBatch(msgs, batchIdx)
		}
	}

	for i := 0; i < opts.Readers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			n, err := e.consumeQueueOne(runCtx, opts, safeOnMsg, safeOnBatch, waitRetry, waitIdle, stoppedAll, &idxSeq)
			ackedN.Add(n)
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
		return ackedN.Load(), err
	}
	if ctx.Err() != nil && !stopped() {
		return ackedN.Load(), ctx.Err()
	}
	return ackedN.Load(), nil
}

func (e *rabbitEngine) consumeQueueOne(
	ctx context.Context,
	opts RabbitConsumeOpts,
	onMsg func(msg RabbitConsumeMessage, idx int64) (ack bool, err error),
	onBatch func(msgs []RabbitConsumeMessage, batchIdx int64) (ack bool, err error),
	waitRetry func() error,
	waitIdle func() error,
	stopped func() bool,
	idxSeq *atomic.Int64,
) (acked int64, err error) {
	var localIdx int64
	nextIdx := func() int64 {
		if idxSeq != nil {
			return idxSeq.Add(1)
		}
		localIdx++
		return localIdx
	}

	for {
		if stopped() || ctx.Err() != nil {
			if ctx.Err() != nil && !stopped() {
				return acked, ctx.Err()
			}
			return acked, nil
		}
		n, sessErr := e.runRabbitSession(ctx, opts, onMsg, onBatch, waitRetry, waitIdle, stopped, nextIdx)
		acked += n
		if sessErr == nil || errors.Is(sessErr, ErrKafkaConsumeStopped) || stopped() {
			if ctx.Err() != nil && !stopped() {
				return acked, ctx.Err()
			}
			return acked, nil
		}
		if errors.Is(sessErr, context.Canceled) || errors.Is(sessErr, context.DeadlineExceeded) {
			if stopped() {
				return acked, nil
			}
			return acked, sessErr
		}
		// 断线 / 会话错误：固定间隔重连（不退避）
		if werr := sleepCtxStoppable(ctx, time.Duration(opts.ReconnectMS)*time.Millisecond, stopped); werr != nil {
			if errors.Is(werr, ErrKafkaConsumeStopped) || stopped() {
				return acked, nil
			}
			return acked, werr
		}
	}
}

func sleepCtxStoppable(ctx context.Context, d time.Duration, stopped func() bool) error {
	if stopped != nil && stopped() {
		return ErrKafkaConsumeStopped
	}
	t := time.NewTimer(d)
	defer t.Stop()
	ticker := time.NewTicker(50 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-t.C:
			return nil
		case <-ticker.C:
			if stopped != nil && stopped() {
				return ErrKafkaConsumeStopped
			}
		}
	}
}

func (e *rabbitEngine) runRabbitSession(
	ctx context.Context,
	opts RabbitConsumeOpts,
	onMsg func(msg RabbitConsumeMessage, idx int64) (ack bool, err error),
	onBatch func(msgs []RabbitConsumeMessage, batchIdx int64) (ack bool, err error),
	waitRetry func() error,
	waitIdle func() error,
	stopped func() bool,
	nextIdx func() int64,
) (acked int64, err error) {
	conn, ch, err := e.openChannelVHost(opts.VHost)
	if err != nil {
		return 0, err
	}
	defer func() {
		_ = ch.Close()
		_ = conn.Close()
	}()

	if err := ensureRabbitTopology(ch, opts.Exchange, opts.Queue, opts.RoutingKey); err != nil {
		return 0, err
	}
	if err := ch.Qos(opts.Prefetch, 0, false); err != nil {
		return 0, err
	}

	connClose := conn.NotifyClose(make(chan *amqp.Error, 1))
	chClose := ch.NotifyClose(make(chan *amqp.Error, 1))

	tag := fmt.Sprintf("dc-%d", time.Now().UnixNano())
	deliveries, err := ch.Consume(opts.Queue, tag, false, false, false, false, nil)
	if err != nil {
		return 0, err
	}

	nackAll := func(list []amqp.Delivery) {
		for i := range list {
			_ = list[i].Nack(false, true)
		}
	}

	if onBatch != nil {
		return runRabbitBatchLoop(ctx, ch, deliveries, connClose, chClose, opts, onBatch, waitRetry, waitIdle, stopped, nextIdx, nackAll)
	}
	return runRabbitSingleLoop(ctx, deliveries, connClose, chClose, opts, onMsg, waitRetry, waitIdle, stopped, nextIdx, nackAll)
}

func runRabbitSingleLoop(
	ctx context.Context,
	deliveries <-chan amqp.Delivery,
	connClose, chClose <-chan *amqp.Error,
	opts RabbitConsumeOpts,
	onMsg func(msg RabbitConsumeMessage, idx int64) (ack bool, err error),
	waitRetry, waitIdle func() error,
	stopped func() bool,
	nextIdx func() int64,
	nackAll func([]amqp.Delivery),
) (acked int64, err error) {
	idle := time.NewTimer(time.Duration(opts.IdleMS) * time.Millisecond)
	defer idle.Stop()

	for {
		if stopped() || ctx.Err() != nil {
			return acked, nil
		}
		if !idle.Stop() {
			select {
			case <-idle.C:
			default:
			}
		}
		idle.Reset(time.Duration(opts.IdleMS) * time.Millisecond)

		select {
		case <-ctx.Done():
			return acked, ctx.Err()
		case <-connClose:
			return acked, fmt.Errorf("rabbitmq connection closed")
		case <-chClose:
			return acked, fmt.Errorf("rabbitmq channel closed")
		case d, ok := <-deliveries:
			if !ok {
				return acked, fmt.Errorf("rabbitmq deliveries closed")
			}
			msg := rabbitDeliveryToMsg(d)
			idx := nextIdx()
			for {
				ack, herr := onMsg(msg, idx)
				if herr != nil {
					_ = d.Nack(false, true)
					return acked, herr
				}
				if ack {
					if err := d.Ack(false); err != nil {
						// 连接可能已死；交由重连，broker 会 requeue
						return acked, err
					}
					acked++
					if stopped() || ctx.Err() != nil {
						return acked, nil
					}
					break
				}
				if stopped() || ctx.Err() != nil {
					_ = d.Nack(false, true)
					return acked, nil
				}
				if werr := waitRetry(); werr != nil {
					if errors.Is(werr, ErrKafkaConsumeStopped) || stopped() {
						_ = d.Nack(false, true)
						return acked, nil
					}
					_ = d.Nack(false, true)
					return acked, werr
				}
			}
		case <-idle.C:
			if stopped() {
				return acked, nil
			}
			if werr := waitIdle(); werr != nil {
				if errors.Is(werr, ErrKafkaConsumeStopped) || stopped() {
					return acked, nil
				}
				return acked, werr
			}
		}
	}
}

func runRabbitBatchLoop(
	ctx context.Context,
	ch *amqp.Channel,
	deliveries <-chan amqp.Delivery,
	connClose, chClose <-chan *amqp.Error,
	opts RabbitConsumeOpts,
	onBatch func(msgs []RabbitConsumeMessage, batchIdx int64) (ack bool, err error),
	waitRetry, waitIdle func() error,
	stopped func() bool,
	nextIdx func() int64,
	nackAll func([]amqp.Delivery),
) (acked int64, err error) {
	_ = ch
	var (
		batch    []amqp.Delivery
		batchMsg []RabbitConsumeMessage
		batchAt  time.Time
	)
	clearBatch := func() {
		batch = batch[:0]
		batchMsg = batchMsg[:0]
		batchAt = time.Time{}
	}
	deliver := func() error {
		if len(batch) == 0 {
			return nil
		}
		idx := nextIdx()
		msgs := make([]RabbitConsumeMessage, len(batchMsg))
		copy(msgs, batchMsg)
		hold := append([]amqp.Delivery(nil), batch...)
		for {
			ack, herr := onBatch(msgs, idx)
			if herr != nil {
				nackAll(hold)
				clearBatch()
				return herr
			}
			if ack {
				for i := range hold {
					if err := hold[i].Ack(false); err != nil {
						clearBatch()
						return err
					}
				}
				acked += int64(len(hold))
				clearBatch()
				return nil
			}
			if stopped() || ctx.Err() != nil {
				nackAll(hold)
				clearBatch()
				return nil
			}
			if werr := waitRetry(); werr != nil {
				if errors.Is(werr, ErrKafkaConsumeStopped) || stopped() {
					nackAll(hold)
					clearBatch()
					return nil
				}
				nackAll(hold)
				clearBatch()
				return werr
			}
			// false 重试：继续用同一批 msgs/hold
		}
	}

	for {
		if stopped() || ctx.Err() != nil {
			nackAll(batch)
			clearBatch()
			return acked, nil
		}
		if len(batch) >= opts.BatchMax {
			if err := deliver(); err != nil {
				return acked, err
			}
			if stopped() || ctx.Err() != nil {
				return acked, nil
			}
			continue
		}
		if len(batch) > 0 && !batchAt.IsZero() &&
			time.Since(batchAt) >= time.Duration(opts.BatchMS)*time.Millisecond {
			if err := deliver(); err != nil {
				return acked, err
			}
			if stopped() || ctx.Err() != nil {
				return acked, nil
			}
			continue
		}

		wait := time.Duration(opts.IdleMS) * time.Millisecond
		if len(batch) > 0 && !batchAt.IsZero() {
			remain := time.Duration(opts.BatchMS)*time.Millisecond - time.Since(batchAt)
			if remain <= 0 {
				if err := deliver(); err != nil {
					return acked, err
				}
				continue
			}
			wait = remain
		}
		timer := time.NewTimer(wait)

		select {
		case <-ctx.Done():
			timer.Stop()
			nackAll(batch)
			clearBatch()
			return acked, ctx.Err()
		case <-connClose:
			timer.Stop()
			clearBatch() // 连接已死，无法 Nack；broker 自动 requeue
			return acked, fmt.Errorf("rabbitmq connection closed")
		case <-chClose:
			timer.Stop()
			clearBatch()
			return acked, fmt.Errorf("rabbitmq channel closed")
		case d, ok := <-deliveries:
			timer.Stop()
			if !ok {
				clearBatch()
				return acked, fmt.Errorf("rabbitmq deliveries closed")
			}
			if len(batch) == 0 {
				batchAt = time.Now()
			}
			batch = append(batch, d)
			batchMsg = append(batchMsg, rabbitDeliveryToMsg(d))
		case <-timer.C:
			if len(batch) > 0 {
				if err := deliver(); err != nil {
					return acked, err
				}
				if stopped() || ctx.Err() != nil {
					return acked, nil
				}
				continue
			}
			if stopped() {
				return acked, nil
			}
			if werr := waitIdle(); werr != nil {
				if errors.Is(werr, ErrKafkaConsumeStopped) || stopped() {
					return acked, nil
				}
				return acked, werr
			}
		}
	}
}

package engine

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"datacenter/app"

	"github.com/elastic/go-elasticsearch/v8"
	amqp "github.com/rabbitmq/amqp091-go"
	"github.com/redis/go-redis/v9"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

// MongoAccess exposes Mongo engine internals for SINK.
type MongoAccess interface {
	Engine
	MongoClient() *mongo.Client
	DataSource() app.DataSource
}

// RedisAccess exposes Redis engine internals for SINK.
type RedisAccess interface {
	Engine
	RedisClient() redis.UniversalClient
	DataSource() app.DataSource
}

// ESAccess exposes Elasticsearch engine internals for SINK.
type ESAccess interface {
	Engine
	ESClient() *elasticsearch.Client
	DataSource() app.DataSource
}

// RabbitAccess exposes RabbitMQ engine internals for SINK / Lua consume.
type RabbitAccess interface {
	Engine
	DataSource() app.DataSource
	VHost() string
	QueueExists(ctx context.Context, queue string) (bool, error)
	ExchangeExists(ctx context.Context, exchange string) (bool, error)
	// OpenChannel 连接配置的 vhost 并打开 channel；调用方负责关闭 conn。
	OpenChannel() (*amqp.Connection, *amqp.Channel, error)
	ConsumeQueue(
		ctx context.Context,
		opts RabbitConsumeOpts,
		onMsg func(msg RabbitConsumeMessage, idx int64) (ack bool, err error),
		waitRetry func() error,
		waitIdle func() error,
		stopped func() bool,
	) (acked int64, err error)
	ConsumeQueueBatch(
		ctx context.Context,
		opts RabbitConsumeOpts,
		onBatch func(msgs []RabbitConsumeMessage, batchIdx int64) (ack bool, err error),
		waitRetry func() error,
		waitIdle func() error,
		stopped func() bool,
	) (acked int64, err error)
}

func AsMongoAccess(e Engine) (MongoAccess, bool) {
	a, ok := e.(MongoAccess)
	return a, ok
}

func AsRedisAccess(e Engine) (RedisAccess, bool) {
	a, ok := e.(RedisAccess)
	return a, ok
}

func AsESAccess(e Engine) (ESAccess, bool) {
	a, ok := e.(ESAccess)
	return a, ok
}

func AsRabbitAccess(e Engine) (RabbitAccess, bool) {
	a, ok := e.(RabbitAccess)
	return a, ok
}

func (e *clickhouseEngine) SQLDB() *sql.DB             { return e.db }
func (e *clickhouseEngine) DataSource() app.DataSource { return e.ds }

func (e *risingwaveEngine) SQLDB() *sql.DB             { return e.db }
func (e *risingwaveEngine) DataSource() app.DataSource { return e.ds }

func (e *mongoEngine) MongoClient() *mongo.Client { return e.client }
func (e *mongoEngine) DataSource() app.DataSource { return e.ds }

func (e *redisEngine) RedisClient() redis.UniversalClient { return e.client }
func (e *redisEngine) DataSource() app.DataSource         { return e.ds }

func (e *esEngine) ESClient() *elasticsearch.Client { return e.client }
func (e *esEngine) DataSource() app.DataSource      { return e.ds }

func (e *rabbitEngine) DataSource() app.DataSource { return e.ds }
func (e *rabbitEngine) VHost() string              { return e.vhost(BrowsePath{}) }

// QueueExists 优先走 management API；不可达时退回 AMQP 被动声明。
func (e *rabbitEngine) QueueExists(ctx context.Context, queue string) (bool, error) {
	queue = strings.TrimSpace(queue)
	if queue == "" {
		return false, fmt.Errorf("queue required")
	}
	api := "/api/queues/" + mgmtPathEscape(e.VHost()) + "/" + mgmtPathEscape(queue)
	raw, code, err := e.mgmtDo(ctx, http.MethodGet, api, nil)
	if err == nil {
		switch {
		case code == http.StatusNotFound:
			return false, nil
		case code < 300:
			return true, nil
		case code != http.StatusUnauthorized && code != http.StatusForbidden:
			return false, fmt.Errorf("queue detail failed: HTTP %d: %s", code, strings.TrimSpace(string(raw)))
		}
	}
	conn, ch, err := e.OpenChannel()
	if err != nil {
		return false, err
	}
	defer conn.Close()
	defer ch.Close()
	if _, err := ch.QueueDeclarePassive(queue, false, false, false, false, nil); err != nil {
		var aerr *amqp.Error
		if errors.As(err, &aerr) && aerr.Code == amqp.NotFound {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

// ExchangeExists 优先走 management API；不可达时退回 AMQP 被动声明。
func (e *rabbitEngine) ExchangeExists(ctx context.Context, exchange string) (bool, error) {
	exchange = strings.TrimSpace(exchange)
	if exchange == "" {
		return false, fmt.Errorf("exchange required")
	}
	api := "/api/exchanges/" + mgmtPathEscape(e.VHost()) + "/" + mgmtPathEscape(exchange)
	raw, code, err := e.mgmtDo(ctx, http.MethodGet, api, nil)
	if err == nil {
		switch {
		case code == http.StatusNotFound:
			return false, nil
		case code < 300:
			return true, nil
		case code != http.StatusUnauthorized && code != http.StatusForbidden:
			return false, fmt.Errorf("exchange detail failed: HTTP %d: %s", code, strings.TrimSpace(string(raw)))
		}
	}
	conn, ch, err := e.OpenChannel()
	if err != nil {
		return false, err
	}
	defer conn.Close()
	defer ch.Close()
	if err := ch.ExchangeDeclarePassive(exchange, "topic", false, false, false, false, nil); err != nil {
		var aerr *amqp.Error
		if errors.As(err, &aerr) && aerr.Code == amqp.NotFound {
			return false, nil
		}
		// 类型不匹配时仍说明交换机存在
		if errors.As(err, &aerr) && aerr.Code == amqp.PreconditionFailed {
			return true, nil
		}
		return false, err
	}
	return true, nil
}

func (e *rabbitEngine) OpenChannel() (*amqp.Connection, *amqp.Channel, error) {
	conn, err := e.connectVHost(e.VHost())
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

// connectVHost 与 connect 相同，但把 URL 的 vhost 换成指定值（"/" 时直接复用 connect）。
func (e *rabbitEngine) connectVHost(vhost string) (*amqp.Connection, error) {
	if vhost == "" || vhost == "/" {
		return e.connect()
	}
	tlsCfg, err := e.ds.BuildTLSConfig()
	if err != nil {
		return nil, err
	}
	var last error
	for _, raw := range e.urls {
		u, err := url.Parse(raw)
		if err != nil {
			last = err
			continue
		}
		u.Path = "/" + vhost
		u.RawPath = "/" + url.PathEscape(vhost)
		var conn *amqp.Connection
		if tlsCfg != nil {
			conn, err = amqp.DialTLS(u.String(), tlsCfg)
		} else {
			conn, err = amqp.Dial(u.String())
		}
		if err == nil {
			return conn, nil
		}
		last = err
	}
	if last == nil {
		last = fmt.Errorf("no rabbitmq urls")
	}
	return nil, last
}

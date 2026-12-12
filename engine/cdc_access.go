package engine

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"datacenter/app"

	"github.com/segmentio/kafka-go"
	"go.uber.org/zap"
)

var (
	reRetentionMS    = regexp.MustCompile(`(?i)^(\d+(?:\.\d+)?)(ms|s|m|h|d|w)$`)
	reRetentionBytes = regexp.MustCompile(`(?i)^(\d+(?:\.\d+)?)(b|kb|mb|gb|tb)$`)
)

// SQLAccess exposes SQL engine internals for CDC.
type SQLAccess interface {
	Engine
	SQLDB() *sql.DB
	DataSource() app.DataSource
}

// KafkaAccess exposes Kafka engine internals for CDC.
type KafkaAccess interface {
	Engine
	KafkaBrokers() []string
	KafkaDialer() *kafka.Dialer
	KafkaTransport() *kafka.Transport
	KafkaClient() *kafka.Client
	TopicPartitions(ctx context.Context, topic string) ([]int, error)
	EnsureTopic(ctx context.Context, topic string, partitions, replication int, retentionMS, retentionBytes string) error
	DeleteTopic(ctx context.Context, topic string) error
	CommitGroupOffsets(ctx context.Context, group, topic string, parts []int, mode string, absolute *int64) error
	DeleteConsumerGroupID(ctx context.Context, group string) error
	ConsumeGroup(
		ctx context.Context,
		opts KafkaConsumeOpts,
		onMsg func(msg KafkaConsumeMessage, idx int64) (commit bool, err error),
		waitRetry func() error,
		waitIdle func() error,
		stopped func() bool,
	) (committed int64, err error)
	ConsumeGroupBatch(
		ctx context.Context,
		opts KafkaConsumeOpts,
		onBatch func(msgs []KafkaConsumeMessage, batchIdx int64) (commit bool, err error),
		waitRetry func() error,
		waitIdle func() error,
		stopped func() bool,
	) (committed int64, err error)
}

func AsSQLAccess(e Engine) (SQLAccess, bool) {
	a, ok := e.(SQLAccess)
	return a, ok
}

func AsKafkaAccess(e Engine) (KafkaAccess, bool) {
	a, ok := e.(KafkaAccess)
	return a, ok
}

func (e *mysqlFamily) SQLDB() *sql.DB             { return e.db }
func (e *mysqlFamily) DataSource() app.DataSource { return e.ds }

func (e *kafkaEngine) KafkaBrokers() []string           { return e.brokers }
func (e *kafkaEngine) KafkaDialer() *kafka.Dialer       { return e.dialer }
func (e *kafkaEngine) KafkaTransport() *kafka.Transport { return e.sharedTransport() }
func (e *kafkaEngine) KafkaClient() *kafka.Client       { return e.client() }

func (e *kafkaEngine) TopicPartitions(ctx context.Context, topic string) ([]int, error) {
	topic = strings.TrimSpace(topic)
	if topic == "" {
		return nil, fmt.Errorf("请填写 Topic 名称")
	}
	meta, err := e.client().Metadata(ctx, &kafka.MetadataRequest{
		Addr:   e.addr(),
		Topics: []string{topic},
	})
	if err != nil {
		return nil, err
	}
	for _, t := range meta.Topics {
		if t.Name != topic {
			continue
		}
		if t.Error != nil {
			return nil, t.Error
		}
		parts := make([]int, len(t.Partitions))
		for i, p := range t.Partitions {
			parts[i] = p.ID
		}
		return parts, nil
	}
	return nil, kafka.UnknownTopicOrPartition
}

// EnsureTopic creates topic when missing; if it already exists, does nothing.
// retentionMS / retentionBytes accept human forms like 3d / 5gb / 不限.
func (e *kafkaEngine) EnsureTopic(ctx context.Context, topic string, partitions, replication int, retentionMS, retentionBytes string) error {
	topic = strings.TrimSpace(topic)
	if topic == "" {
		return fmt.Errorf("请填写 Topic 名称")
	}
	if strings.HasPrefix(topic, "__") {
		return fmt.Errorf("Topic 名称不能以 __ 开头")
	}
	if _, err := e.TopicPartitions(ctx, topic); err == nil {
		return nil
	} else if !errors.Is(err, kafka.UnknownTopicOrPartition) {
		return err
	}
	if partitions < 1 {
		partitions = 3
	}
	if replication < 1 {
		replication = 1
	}
	configs, err := kafkaRetentionConfigs(retentionMS, retentionBytes)
	if err != nil {
		return err
	}
	resp, err := e.client().CreateTopics(ctx, &kafka.CreateTopicsRequest{
		Addr: e.addr(),
		Topics: []kafka.TopicConfig{{
			Topic:             topic,
			NumPartitions:     partitions,
			ReplicationFactor: replication,
			ConfigEntries:     configs,
		}},
	})
	if err != nil {
		return err
	}
	if terr, ok := resp.Errors[topic]; ok && terr != nil {
		if errors.Is(terr, kafka.TopicAlreadyExists) {
			return nil
		}
		return terr
	}
	app.Logger.Info("cdc ensured kafka topic",
		zap.String("topic", topic),
		zap.Int("partitions", partitions),
		zap.Int("replication", replication),
		zap.String("retention.ms", strings.TrimSpace(retentionMS)),
		zap.String("retention.bytes", strings.TrimSpace(retentionBytes)))
	return nil
}

func kafkaRetentionConfigs(retentionMS, retentionBytes string) ([]kafka.ConfigEntry, error) {
	var out []kafka.ConfigEntry
	if v := strings.TrimSpace(retentionMS); v != "" {
		raw, err := ParseRetentionMS(v)
		if err != nil {
			return nil, fmt.Errorf("retention.ms: %w", err)
		}
		out = append(out, kafka.ConfigEntry{ConfigName: "retention.ms", ConfigValue: raw})
	}
	if v := strings.TrimSpace(retentionBytes); v != "" {
		raw, err := ParseRetentionBytes(v)
		if err != nil {
			return nil, fmt.Errorf("retention.bytes: %w", err)
		}
		out = append(out, kafka.ConfigEntry{ConfigName: "retention.bytes", ConfigValue: raw})
	}
	return out, nil
}

// ParseRetentionMS parses 7d / 1h / 30m / 10s / 1w / 不限 / -1 into kafka retention.ms.
func ParseRetentionMS(input string) (string, error) {
	raw := strings.TrimSpace(input)
	if raw == "" {
		return "", fmt.Errorf("empty")
	}
	if isKafkaUnlimitedToken(raw) {
		return "-1", nil
	}
	if isKafkaFollowToken(raw) {
		return "-2", nil
	}
	s := strings.ToLower(raw)
	if _, err := strconv.ParseInt(s, 10, 64); err == nil {
		return s, nil
	}
	m := reRetentionMS.FindStringSubmatch(s)
	if m == nil {
		return "", fmt.Errorf("保留时间 %q 格式不对（示例：3d / 1h / 不限）", input)
	}
	num, err := strconv.ParseFloat(m[1], 64)
	if err != nil || num < 0 {
		return "", fmt.Errorf("保留时间 %q 格式不对（示例：3d / 1h / 不限）", input)
	}
	mult := map[string]float64{
		"ms": 1,
		"s":  1000,
		"m":  60 * 1000,
		"h":  60 * 60 * 1000,
		"d":  24 * 60 * 60 * 1000,
		"w":  7 * 24 * 60 * 60 * 1000,
	}
	return strconv.FormatInt(int64(num*mult[m[2]]+0.5), 10), nil
}

// ParseRetentionBytes parses 5gb / 1mb / 500kb / 不限 / -1 into kafka retention.bytes.
func ParseRetentionBytes(input string) (string, error) {
	raw := strings.TrimSpace(input)
	if raw == "" {
		return "", fmt.Errorf("empty")
	}
	if isKafkaUnlimitedToken(raw) {
		return "-1", nil
	}
	if isKafkaFollowToken(raw) {
		return "-2", nil
	}
	s := strings.ToLower(raw)
	if _, err := strconv.ParseInt(s, 10, 64); err == nil {
		return s, nil
	}
	m := reRetentionBytes.FindStringSubmatch(s)
	if m == nil {
		return "", fmt.Errorf("保留大小 %q 格式不对（示例：5gb / 1mb / 不限）", input)
	}
	num, err := strconv.ParseFloat(m[1], 64)
	if err != nil || num < 0 {
		return "", fmt.Errorf("保留大小 %q 格式不对（示例：5gb / 1mb / 不限）", input)
	}
	mult := map[string]float64{
		"b":  1,
		"kb": 1024,
		"mb": 1024 * 1024,
		"gb": 1024 * 1024 * 1024,
		"tb": 1024 * 1024 * 1024 * 1024,
	}
	return strconv.FormatInt(int64(num*mult[m[2]]+0.5), 10), nil
}

func isKafkaUnlimitedToken(input string) bool {
	s := strings.ToLower(strings.TrimSpace(input))
	switch s {
	case "-1", "不限", "无限", "unlimited", "inf", "infinity":
		return true
	default:
		return false
	}
}

func isKafkaFollowToken(input string) bool {
	s := strings.ToLower(strings.TrimSpace(input))
	switch s {
	case "-2", "沿用", "follow", "inherit":
		return true
	default:
		return false
	}
}

func (e *kafkaEngine) CommitGroupOffsets(ctx context.Context, group, topic string, parts []int, mode string, absolute *int64) error {
	group = strings.TrimSpace(group)
	topic = strings.TrimSpace(topic)
	if group == "" || topic == "" {
		return fmt.Errorf("消费组和 Topic 不能为空")
	}
	if len(parts) == 0 {
		return fmt.Errorf("Topic 没有任何分区")
	}
	mode = strings.ToLower(strings.TrimSpace(mode))
	need := make([]kafka.OffsetRequest, 0, len(parts)*2)
	for _, p := range parts {
		need = append(need, kafka.FirstOffsetOf(p), kafka.LastOffsetOf(p))
	}
	loff, err := e.client().ListOffsets(ctx, &kafka.ListOffsetsRequest{
		Addr:   e.addr(),
		Topics: map[string][]kafka.OffsetRequest{topic: need},
	})
	if err != nil {
		return err
	}
	bounds := map[int]kafka.PartitionOffsets{}
	for _, po := range loff.Topics[topic] {
		bounds[po.Partition] = po
	}
	commits := make([]kafka.OffsetCommit, 0, len(parts))
	for _, p := range parts {
		b := bounds[p]
		var off int64
		switch {
		case absolute != nil:
			off = *absolute
		case mode == "latest" || mode == "end" || mode == "last":
			off = b.LastOffset
		default:
			off = b.FirstOffset
		}
		commits = append(commits, kafka.OffsetCommit{
			Partition: p,
			Offset:    off,
			Metadata:  "datacenter-cdc",
		})
	}
	res, err := e.client().OffsetCommit(ctx, &kafka.OffsetCommitRequest{
		Addr:         e.addr(),
		GroupID:      group,
		GenerationID: -1,
		Topics:       map[string][]kafka.OffsetCommit{topic: commits},
	})
	if err != nil {
		return err
	}
	for _, p := range res.Topics[topic] {
		if p.Error != nil {
			return p.Error
		}
	}
	return nil
}

func (e *kafkaEngine) DeleteTopic(ctx context.Context, topic string) error {
	topic = strings.TrimSpace(topic)
	if topic == "" {
		return fmt.Errorf("请填写 Topic 名称")
	}
	if strings.HasPrefix(topic, "__") {
		return fmt.Errorf("Topic 名称不能以 __ 开头")
	}
	resp, err := e.client().DeleteTopics(ctx, &kafka.DeleteTopicsRequest{
		Addr:   e.addr(),
		Topics: []string{topic},
	})
	if err != nil {
		return err
	}
	if terr, ok := resp.Errors[topic]; ok && terr != nil {
		msg := strings.ToLower(terr.Error())
		if errors.Is(terr, kafka.UnknownTopicOrPartition) ||
			strings.Contains(msg, "unknown topic") ||
			strings.Contains(msg, "does not exist") {
			return nil
		}
		return terr
	}
	return nil
}

func (e *kafkaEngine) DeleteConsumerGroupID(ctx context.Context, group string) error {
	group = strings.TrimSpace(group)
	if group == "" {
		return fmt.Errorf("请填写消费组名称")
	}
	resp, err := e.client().DeleteGroups(ctx, &kafka.DeleteGroupsRequest{
		Addr:     e.addr(),
		GroupIDs: []string{group},
	})
	if err != nil {
		return err
	}
	if terr, ok := resp.Errors[group]; ok && terr != nil {
		msg := terr.Error()
		if strings.Contains(strings.ToLower(msg), "not found") ||
			strings.Contains(strings.ToLower(msg), "unknown") {
			return nil
		}
		return terr
	}
	return nil
}

// ParseOffsetSpec parses earliest|latest|<non-negative-int>.
func ParseOffsetSpec(v string) (mode string, absolute *int64, err error) {
	v = strings.TrimSpace(v)
	if v == "" {
		return "earliest", nil, nil
	}
	switch strings.ToLower(v) {
	case "earliest", "beginning", "first":
		return "earliest", nil, nil
	case "latest", "end", "last":
		return "latest", nil, nil
	}
	n, e := strconv.ParseInt(v, 10, 64)
	if e != nil || n < 0 {
		return "", nil, fmt.Errorf("起始位点必须是 earliest、latest 或大于等于 0 的整数")
	}
	return "", &n, nil
}

package engine

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"net"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"datacenter/app"

	"github.com/segmentio/kafka-go"
	"github.com/segmentio/kafka-go/sasl"
	"github.com/segmentio/kafka-go/sasl/plain"
	"github.com/segmentio/kafka-go/sasl/scram"
)

type kafkaOffsetSample struct {
	at     time.Time
	offset int64
	rate   float64
}

type kafkaEngine struct {
	name    string
	ds      app.DataSource
	brokers []string
	dialer  *kafka.Dialer
	tls     *tls.Config
	sasl    sasl.Mechanism
	info    map[string]any

	rateMu   sync.Mutex
	ratePrev map[string]kafkaOffsetSample

	trOnce   sync.Once
	tr       *kafka.Transport
	writerMu sync.Mutex
	writer   *kafka.Writer
}

func newKafka(name string, ds app.DataSource) (*kafkaEngine, error) {
	brokers := ds.Addrs()
	tlsCfg, err := ds.BuildTLSConfig()
	if err != nil {
		return nil, err
	}
	var mech sasl.Mechanism
	if ds.User != "" || ds.Password != "" {
		switch strings.ToUpper(strings.TrimSpace(ds.SASLMechanism)) {
		case "PLAIN":
			mech = plain.Mechanism{Username: ds.User, Password: ds.Password}
		case "SCRAM-SHA-256", "SCRAM_SHA_256":
			m, err := scram.Mechanism(scram.SHA256, ds.User, ds.Password)
			if err != nil {
				return nil, fmt.Errorf("kafka scram-sha-256: %w", err)
			}
			mech = m
		case "", "SCRAM-SHA-512", "SCRAM_SHA_512":
			m, err := scram.Mechanism(scram.SHA512, ds.User, ds.Password)
			if err != nil {
				return nil, fmt.Errorf("kafka scram-sha-512: %w", err)
			}
			mech = m
		default:
			return nil, fmt.Errorf("unsupported kafka sasl_mechanism %q (supported: PLAIN, SCRAM-SHA-256, SCRAM-SHA-512)", ds.SASLMechanism)
		}
	}
	dialer := &kafka.Dialer{
		Timeout:       10 * time.Second,
		DualStack:     true,
		TLS:           tlsCfg,
		SASLMechanism: mech,
	}
	_ = name
	return &kafkaEngine{
		name: name, ds: ds, brokers: brokers, dialer: dialer, tls: tlsCfg, sasl: mech, info: ds.MaskedInfo(),
		ratePrev: map[string]kafkaOffsetSample{},
	}, nil
}

func (e *kafkaEngine) Name() string         { return e.name }
func (e *kafkaEngine) Type() string         { return e.ds.Type }
func (e *kafkaEngine) Info() map[string]any { return e.info }
func (e *kafkaEngine) Close() error {
	e.invalidateProduceWriter()
	return nil
}

func (e *kafkaEngine) dial(ctx context.Context) (*kafka.Conn, error) {
	if len(e.brokers) == 0 {
		return nil, fmt.Errorf("no brokers")
	}
	return e.dialer.DialContext(ctx, "tcp", e.brokers[0])
}

func (e *kafkaEngine) sharedTransport() *kafka.Transport {
	e.trOnce.Do(func() {
		// Transport 自己做 SASL；Dial 只建原始连接，避免与 Dialer.SASLMechanism 重复握手
		raw := &net.Dialer{Timeout: 10 * time.Second, DualStack: true}
		e.tr = &kafka.Transport{
			TLS:  e.tls,
			SASL: e.sasl,
			Dial: func(ctx context.Context, network, address string) (net.Conn, error) {
				conn, err := raw.DialContext(ctx, network, address)
				if err != nil {
					return nil, err
				}
				if e.tls == nil {
					return conn, nil
				}
				cfg := e.tls.Clone()
				if cfg.ServerName == "" {
					host, _, splitErr := net.SplitHostPort(address)
					if splitErr == nil {
						cfg.ServerName = host
					}
				}
				tlsConn := tls.Client(conn, cfg)
				if err := tlsConn.HandshakeContext(ctx); err != nil {
					_ = conn.Close()
					return nil, err
				}
				return tlsConn, nil
			},
		}
	})
	return e.tr
}

// transport 兼容旧调用；统一走共享 Transport。
func (e *kafkaEngine) transport() *kafka.Transport { return e.sharedTransport() }

func (e *kafkaEngine) client() *kafka.Client {
	return &kafka.Client{
		Addr:      kafka.TCP(e.brokers...),
		Timeout:   15 * time.Second,
		Transport: e.sharedTransport(),
	}
}

func (e *kafkaEngine) addr() net.Addr {
	return kafka.TCP(e.brokers...)
}

func (e *kafkaEngine) Health(ctx context.Context) error {
	meta, err := e.client().Metadata(ctx, &kafka.MetadataRequest{Addr: e.addr()})
	if err != nil {
		return err
	}
	if meta == nil || len(meta.Brokers) == 0 {
		return fmt.Errorf("kafka: no brokers in metadata")
	}
	return nil
}

func (e *kafkaEngine) Browse(ctx context.Context, path BrowsePath) (*BrowseResult, error) {
	kind := strings.TrimSpace(path.Kind)
	switch {
	case kind == "consumer_group" || kind == "consumer_groups":
		if path.GroupID != "" {
			return e.browseConsumerGroup(ctx, path.GroupID, path.Topic)
		}
		return e.browseConsumerGroups(ctx, path.Topic)
	case path.Topic != "":
		return e.browseTopic(ctx, path.Topic)
	default:
		return e.browseTopics(ctx)
	}
}

func (e *kafkaEngine) browseTopics(ctx context.Context) (*BrowseResult, error) {
	cli := e.client()
	meta, err := cli.Metadata(ctx, &kafka.MetadataRequest{Addr: e.addr()})
	if err != nil {
		return nil, err
	}
	topics := make([]kafka.Topic, 0, len(meta.Topics))
	for _, t := range meta.Topics {
		if t.Error != nil {
			continue
		}
		// 隐藏内部 / 系统 topic（如 __consumer_offsets）
		if strings.HasPrefix(t.Name, "__") || t.Internal {
			continue
		}
		topics = append(topics, t)
	}

	offsetTopics := make(map[string][]kafka.OffsetRequest, len(topics))
	for _, t := range topics {
		reqs := make([]kafka.OffsetRequest, 0, len(t.Partitions))
		for _, p := range t.Partitions {
			reqs = append(reqs, kafka.LastOffsetOf(p.ID))
		}
		if len(reqs) > 0 {
			offsetTopics[t.Name] = reqs
		}
	}

	endOffsets := make(map[string]int64, len(topics))
	for _, t := range topics {
		endOffsets[t.Name] = 0
	}
	if len(offsetTopics) > 0 {
		loff, err := cli.ListOffsets(ctx, &kafka.ListOffsetsRequest{
			Addr:   e.addr(),
			Topics: offsetTopics,
		})
		if err == nil {
			for topic, pos := range loff.Topics {
				var sum int64
				for _, po := range pos {
					if po.LastOffset > 0 {
						sum += po.LastOffset
					}
				}
				endOffsets[topic] = sum
			}
		}
	}
	rates := e.updateTopicWriteRates(time.Now(), endOffsets, true)

	nodes := make([]BrowseNode, 0, len(topics))
	for _, t := range topics {
		nodes = append(nodes, BrowseNode{
			ID:   t.Name,
			Name: t.Name,
			Kind: "topic",
			Leaf: false,
			Meta: map[string]any{
				"partitions": len(t.Partitions),
				"internal":   t.Internal,
				"end_offset": endOffsets[t.Name],
				"write_rate": rates[t.Name],
			},
		})
	}
	sort.Slice(nodes, func(i, j int) bool { return nodes[i].Name < nodes[j].Name })
	return &BrowseResult{Nodes: nodes}, nil
}

// updateTopicWriteRates 用相邻两次 end_offset 采样估算写入速度（msg/s）。
// pruneMissing 仅在全量 topic 列表时开启，避免单 topic 详情刷新清掉其它采样。
func (e *kafkaEngine) updateTopicWriteRates(now time.Time, endOffsets map[string]int64, pruneMissing bool) map[string]float64 {
	e.rateMu.Lock()
	defer e.rateMu.Unlock()
	if e.ratePrev == nil {
		e.ratePrev = map[string]kafkaOffsetSample{}
	}
	rates := make(map[string]float64, len(endOffsets))
	for topic, off := range endOffsets {
		rate := 0.0
		if prev, ok := e.ratePrev[topic]; ok {
			dt := now.Sub(prev.at).Seconds()
			if dt < 0.5 {
				// 间隔过短（列表/详情并发刷新）：沿用上次速率，不推进采样点
				rates[topic] = prev.rate
				continue
			}
			delta := float64(off - prev.offset)
			if delta > 0 {
				rate = delta / dt
			}
		}
		rates[topic] = rate
		e.ratePrev[topic] = kafkaOffsetSample{at: now, offset: off, rate: rate}
	}
	if pruneMissing {
		for topic := range e.ratePrev {
			if _, ok := endOffsets[topic]; !ok {
				delete(e.ratePrev, topic)
			}
		}
	}
	return rates
}

func (e *kafkaEngine) browseTopic(ctx context.Context, topic string) (*BrowseResult, error) {
	cli := e.client()
	meta, err := cli.Metadata(ctx, &kafka.MetadataRequest{
		Addr:   e.addr(),
		Topics: []string{topic},
	})
	if err != nil {
		return nil, err
	}
	var t kafka.Topic
	found := false
	for _, item := range meta.Topics {
		if item.Name == topic {
			t = item
			found = true
			break
		}
	}
	if !found {
		return nil, fmt.Errorf("topic not found: %s", topic)
	}
	if t.Error != nil {
		return nil, t.Error
	}

	offsetReqs := make([]kafka.OffsetRequest, 0, len(t.Partitions)*2)
	for _, p := range t.Partitions {
		offsetReqs = append(offsetReqs, kafka.FirstOffsetOf(p.ID), kafka.LastOffsetOf(p.ID))
	}
	firstLast := map[int]kafka.PartitionOffsets{}
	if len(offsetReqs) > 0 {
		loff, err := cli.ListOffsets(ctx, &kafka.ListOffsetsRequest{
			Addr:   e.addr(),
			Topics: map[string][]kafka.OffsetRequest{topic: offsetReqs},
		})
		if err == nil {
			for _, po := range loff.Topics[topic] {
				firstLast[po.Partition] = po
			}
		}
	}

	parts := make([]map[string]any, 0, len(t.Partitions))
	partNodes := make([]BrowseNode, 0, len(t.Partitions))
	sortedParts := append([]kafka.Partition(nil), t.Partitions...)
	sort.Slice(sortedParts, func(i, j int) bool { return sortedParts[i].ID < sortedParts[j].ID })
	for _, p := range sortedParts {
		replicas := make([]int, 0, len(p.Replicas))
		for _, b := range p.Replicas {
			replicas = append(replicas, b.ID)
		}
		isr := make([]int, 0, len(p.Isr))
		for _, b := range p.Isr {
			isr = append(isr, b.ID)
		}
		fo, lo := int64(-1), int64(-1)
		if po, ok := firstLast[p.ID]; ok {
			fo, lo = po.FirstOffset, po.LastOffset
		}
		meta := map[string]any{
			"partition":    p.ID,
			"leader":       p.Leader.ID,
			"leader_host":  fmt.Sprintf("%s:%d", p.Leader.Host, p.Leader.Port),
			"replicas":     replicas,
			"isr":          isr,
			"first_offset": fo,
			"last_offset":  lo,
		}
		parts = append(parts, meta)
		partNodes = append(partNodes, BrowseNode{
			ID:   fmt.Sprintf("%s-%d", topic, p.ID),
			Name: fmt.Sprintf("partition-%d", p.ID),
			Kind: "partition",
			Leaf: true,
			Meta: meta,
		})
	}

	var endOffset int64
	for _, p := range parts {
		if lo, ok := p["last_offset"].(int64); ok && lo > 0 {
			endOffset += lo
		}
	}
	writeRate := e.updateTopicWriteRates(time.Now(), map[string]int64{topic: endOffset}, false)[topic]

	configNodes := []BrowseNode{}
	cfgResp, err := cli.DescribeConfigs(ctx, &kafka.DescribeConfigsRequest{
		Addr: e.addr(),
		Resources: []kafka.DescribeConfigRequestResource{{
			ResourceType: kafka.ResourceTypeTopic,
			ResourceName: topic,
		}},
	})
	if err == nil && len(cfgResp.Resources) > 0 {
		res := cfgResp.Resources[0]
		if res.Error != nil {
			return nil, res.Error
		}
		entries := append([]kafka.DescribeConfigResponseConfigEntry(nil), res.ConfigEntries...)
		sort.Slice(entries, func(i, j int) bool {
			return entries[i].ConfigName < entries[j].ConfigName
		})
		for _, c := range entries {
			configNodes = append(configNodes, BrowseNode{
				ID:   topic + "/config/" + c.ConfigName,
				Name: c.ConfigName,
				Kind: "topic_config",
				Leaf: true,
				Meta: map[string]any{
					"name":        c.ConfigName,
					"value":       c.ConfigValue,
					"read_only":   c.ReadOnly,
					"sensitive":   c.IsSensitive,
					"default":     c.IsDefault,
					"source":      c.ConfigSource,
					"source_name": configSourceName(c.ConfigSource),
				},
			})
		}
	}

	info := BrowseNode{
		ID:   topic,
		Name: topic,
		Kind: "topic_info",
		Leaf: true,
		Meta: map[string]any{
			"topic":             topic,
			"partitions":        len(t.Partitions),
			"internal":          t.Internal,
			"partition_details": parts,
			"end_offset":        endOffset,
			"write_rate":        writeRate,
		},
	}
	nodes := make([]BrowseNode, 0, 1+len(partNodes)+len(configNodes))
	nodes = append(nodes, info)
	nodes = append(nodes, partNodes...)
	nodes = append(nodes, configNodes...)
	return &BrowseResult{Nodes: nodes}, nil
}

func (e *kafkaEngine) browseConsumerGroups(ctx context.Context, topicFilter string) (*BrowseResult, error) {
	cli := e.client()
	meta, err := cli.Metadata(ctx, &kafka.MetadataRequest{Addr: e.addr()})
	if err != nil {
		return nil, err
	}
	seen := map[string]kafka.ListGroupsResponseGroup{}
	brokers := meta.Brokers
	if len(brokers) == 0 {
		brokers = []kafka.Broker{{Host: e.brokers[0]}}
	}
	for _, b := range brokers {
		addr := kafka.TCP(fmt.Sprintf("%s:%d", b.Host, b.Port))
		if b.Host == "" {
			addr = e.addr()
		}
		resp, err := cli.ListGroups(ctx, &kafka.ListGroupsRequest{Addr: addr})
		if err != nil {
			continue
		}
		if resp.Error != nil {
			continue
		}
		for _, g := range resp.Groups {
			seen[g.GroupID] = g
		}
	}
	ids := make([]string, 0, len(seen))
	for id := range seen {
		ids = append(ids, id)
	}
	sort.Strings(ids)

	topicFilter = strings.TrimSpace(topicFilter)
	nodes := make([]BrowseNode, 0, len(ids))
	for _, id := range ids {
		g := seen[id]
		metaMap := map[string]any{
			"protocol_type": g.ProtocolType,
			"coordinator":   g.Coordinator,
		}
		if topicFilter != "" {
			related := false
			committedByPart := map[int]kafka.OffsetFetchPartition{}
			off, err := cli.OffsetFetch(ctx, &kafka.OffsetFetchRequest{
				Addr:    e.addr(),
				GroupID: id,
			})
			if err == nil && off.Error == nil {
				if parts, ok := off.Topics[topicFilter]; ok && len(parts) > 0 {
					related = true
					committed := 0
					for _, p := range parts {
						committedByPart[p.Partition] = p
						if p.Error == nil && p.CommittedOffset >= 0 {
							committed++
						}
					}
					metaMap["partitions"] = len(parts)
					metaMap["committed_partitions"] = committed
				}
			}
			desc, derr := cli.DescribeGroups(ctx, &kafka.DescribeGroupsRequest{
				Addr:     e.addr(),
				GroupIDs: []string{id},
			})
			if derr == nil && len(desc.Groups) > 0 && desc.Groups[0].Error == nil {
				metaMap["state"] = desc.Groups[0].GroupState
				metaMap["member_count"] = len(desc.Groups[0].Members)
				for _, m := range desc.Groups[0].Members {
					for _, t := range m.MemberMetadata.Topics {
						if t == topicFilter {
							related = true
						}
					}
					for _, t := range m.MemberAssignments.Topics {
						if t.Topic == topicFilter {
							related = true
						}
					}
				}
			}
			if !related {
				continue
			}
			// 列表直接带当前 topic 的位点 / lag
			partIDs := map[int]struct{}{}
			for p := range committedByPart {
				partIDs[p] = struct{}{}
			}
			if tmeta, merr := cli.Metadata(ctx, &kafka.MetadataRequest{
				Addr:   e.addr(),
				Topics: []string{topicFilter},
			}); merr == nil {
				for _, t := range tmeta.Topics {
					if t.Name != topicFilter || t.Error != nil {
						continue
					}
					for _, p := range t.Partitions {
						partIDs[p.ID] = struct{}{}
					}
				}
			}
			idsSorted := make([]int, 0, len(partIDs))
			for p := range partIDs {
				idsSorted = append(idsSorted, p)
			}
			sort.Ints(idsSorted)
			listReqs := make([]kafka.OffsetRequest, 0, len(idsSorted)*2)
			for _, p := range idsSorted {
				listReqs = append(listReqs, kafka.FirstOffsetOf(p), kafka.LastOffsetOf(p))
			}
			logEnds := map[int]kafka.PartitionOffsets{}
			if len(listReqs) > 0 {
				if loff, lerr := cli.ListOffsets(ctx, &kafka.ListOffsetsRequest{
					Addr:   e.addr(),
					Topics: map[string][]kafka.OffsetRequest{topicFilter: listReqs},
				}); lerr == nil {
					for _, po := range loff.Topics[topicFilter] {
						logEnds[po.Partition] = po
					}
				}
			}
			offsetRows := make([]map[string]any, 0, len(idsSorted))
			var totalLag int64
			for _, p := range idsSorted {
				var committedOffset any
				committedStr := "未提交"
				if cp, ok := committedByPart[p]; ok && cp.Error == nil && cp.CommittedOffset >= 0 {
					committedOffset = cp.CommittedOffset
					committedStr = strconv.FormatInt(cp.CommittedOffset, 10)
				}
				first, last := int64(-1), int64(-1)
				if po, ok := logEnds[p]; ok {
					first, last = po.FirstOffset, po.LastOffset
				}
				var lag any
				if committedOffset != nil && last >= 0 {
					l := last - committedOffset.(int64)
					if l < 0 {
						l = 0
					}
					lag = l
					totalLag += l
				}
				offsetRows = append(offsetRows, map[string]any{
					"topic":             topicFilter,
					"partition":         p,
					"committed_offset":  committedOffset,
					"committed_display": committedStr,
					"first_offset":      first,
					"last_offset":       last,
					"lag":               lag,
				})
			}
			metaMap["offsets"] = offsetRows
			metaMap["total_lag"] = totalLag
			metaMap["partitions"] = len(offsetRows)
		}
		nodes = append(nodes, BrowseNode{
			ID:   id,
			Name: id,
			Kind: "consumer_group",
			Leaf: true,
			Meta: metaMap,
		})
	}
	return &BrowseResult{Nodes: nodes}, nil
}

func (e *kafkaEngine) browseConsumerGroup(ctx context.Context, groupID string, topicFilter string) (*BrowseResult, error) {
	cli := e.client()
	desc, err := cli.DescribeGroups(ctx, &kafka.DescribeGroupsRequest{
		Addr:     e.addr(),
		GroupIDs: []string{groupID},
	})
	if err != nil {
		return nil, err
	}
	if len(desc.Groups) == 0 {
		return nil, fmt.Errorf("consumer group not found: %s", groupID)
	}
	g := desc.Groups[0]
	if g.Error != nil {
		return nil, g.Error
	}

	members := make([]map[string]any, 0, len(g.Members))
	assignedTopics := map[string]map[int]struct{}{}
	for _, m := range g.Members {
		assigns := make([]map[string]any, 0)
		for _, t := range m.MemberAssignments.Topics {
			parts := append([]int(nil), t.Partitions...)
			sort.Ints(parts)
			assigns = append(assigns, map[string]any{"topic": t.Topic, "partitions": parts})
			pm := assignedTopics[t.Topic]
			if pm == nil {
				pm = map[int]struct{}{}
				assignedTopics[t.Topic] = pm
			}
			for _, p := range parts {
				pm[p] = struct{}{}
			}
		}
		members = append(members, map[string]any{
			"member_id":   m.MemberID,
			"client_id":   m.ClientID,
			"client_host": m.ClientHost,
			"topics":      m.MemberMetadata.Topics,
			"assignments": assigns,
		})
	}

	offsetResp, err := cli.OffsetFetch(ctx, &kafka.OffsetFetchRequest{
		Addr:    e.addr(),
		GroupID: groupID,
	})
	if err != nil {
		return nil, err
	}
	if offsetResp.Error != nil {
		return nil, offsetResp.Error
	}

	topicSet := map[string]map[int]struct{}{}
	for topic, parts := range offsetResp.Topics {
		pm := topicSet[topic]
		if pm == nil {
			pm = map[int]struct{}{}
			topicSet[topic] = pm
		}
		for _, p := range parts {
			pm[p.Partition] = struct{}{}
		}
	}
	for topic, parts := range assignedTopics {
		pm := topicSet[topic]
		if pm == nil {
			pm = map[int]struct{}{}
			topicSet[topic] = pm
		}
		for p := range parts {
			pm[p] = struct{}{}
		}
	}

	topicFilter = strings.TrimSpace(topicFilter)
	if topicFilter != "" {
		filtered := map[string]map[int]struct{}{}
		if pm, ok := topicSet[topicFilter]; ok {
			filtered[topicFilter] = pm
		} else {
			filtered[topicFilter] = map[int]struct{}{}
		}
		topicSet = filtered
	}

	// Fill missing partitions from metadata for known topics
	metaTopics := make([]string, 0, len(topicSet))
	for t := range topicSet {
		metaTopics = append(metaTopics, t)
	}
	sort.Strings(metaTopics)
	if len(metaTopics) > 0 {
		meta, err := cli.Metadata(ctx, &kafka.MetadataRequest{Addr: e.addr(), Topics: metaTopics})
		if err == nil {
			for _, t := range meta.Topics {
				pm := topicSet[t.Name]
				if pm == nil {
					pm = map[int]struct{}{}
					topicSet[t.Name] = pm
				}
				for _, p := range t.Partitions {
					pm[p.ID] = struct{}{}
				}
			}
		}
	}

	listReq := map[string][]kafka.OffsetRequest{}
	for topic, parts := range topicSet {
		reqs := make([]kafka.OffsetRequest, 0, len(parts)*2)
		for p := range parts {
			reqs = append(reqs, kafka.FirstOffsetOf(p), kafka.LastOffsetOf(p))
		}
		listReq[topic] = reqs
	}
	logEnds := map[string]map[int]kafka.PartitionOffsets{}
	if len(listReq) > 0 {
		loff, err := cli.ListOffsets(ctx, &kafka.ListOffsetsRequest{Addr: e.addr(), Topics: listReq})
		if err == nil {
			for topic, pos := range loff.Topics {
				m := map[int]kafka.PartitionOffsets{}
				for _, po := range pos {
					m[po.Partition] = po
				}
				logEnds[topic] = m
			}
		}
	}

	committed := map[string]map[int]kafka.OffsetFetchPartition{}
	for topic, parts := range offsetResp.Topics {
		m := map[int]kafka.OffsetFetchPartition{}
		for _, p := range parts {
			m[p.Partition] = p
		}
		committed[topic] = m
	}

	offsetNodes := []BrowseNode{}
	offsetRows := []map[string]any{}
	topics := make([]string, 0, len(topicSet))
	for t := range topicSet {
		topics = append(topics, t)
	}
	sort.Strings(topics)
	var totalLag int64
	for _, topic := range topics {
		parts := make([]int, 0, len(topicSet[topic]))
		for p := range topicSet[topic] {
			parts = append(parts, p)
		}
		sort.Ints(parts)
		for _, p := range parts {
			var committedOffset any = nil
			committedStr := "未提交"
			metaStr := ""
			if cp, ok := committed[topic][p]; ok && cp.Error == nil && cp.CommittedOffset >= 0 {
				committedOffset = cp.CommittedOffset
				committedStr = strconv.FormatInt(cp.CommittedOffset, 10)
				metaStr = cp.Metadata
			}
			first, last := int64(-1), int64(-1)
			if po, ok := logEnds[topic][p]; ok {
				first, last = po.FirstOffset, po.LastOffset
			}
			var lag any = nil
			if committedOffset != nil && last >= 0 {
				l := last - committedOffset.(int64)
				if l < 0 {
					l = 0
				}
				lag = l
				totalLag += l
			}
			row := map[string]any{
				"topic":             topic,
				"partition":         p,
				"committed_offset":  committedOffset,
				"committed_display": committedStr,
				"metadata":          metaStr,
				"first_offset":      first,
				"last_offset":       last,
				"lag":               lag,
			}
			offsetRows = append(offsetRows, row)
			offsetNodes = append(offsetNodes, BrowseNode{
				ID:   fmt.Sprintf("%s/%s/%d", groupID, topic, p),
				Name: fmt.Sprintf("%s-%d", topic, p),
				Kind: "group_offset",
				Leaf: true,
				Meta: row,
			})
		}
	}

	info := BrowseNode{
		ID:   groupID,
		Name: groupID,
		Kind: "consumer_group_info",
		Leaf: true,
		Meta: map[string]any{
			"group_id":     groupID,
			"state":        g.GroupState,
			"members":      members,
			"member_count": len(members),
			"offsets":      offsetRows,
			"total_lag":    totalLag,
		},
	}
	nodes := make([]BrowseNode, 0, 1+len(offsetNodes))
	nodes = append(nodes, info)
	nodes = append(nodes, offsetNodes...)
	return &BrowseResult{Nodes: nodes}, nil
}

func (e *kafkaEngine) Query(ctx context.Context, req QueryRequest) (*QueryResult, error) {
	topic := strings.TrimSpace(req.Topic)
	if topic == "" {
		return nil, fmt.Errorf("topic required")
	}
	limit := defaultLimit(req.Limit)
	if limit <= 0 {
		limit = 100
	}
	groupID := strings.TrimSpace(req.GroupID)
	if groupID != "" {
		start := kafka.FirstOffset
		if req.Offset < 0 {
			start = kafka.LastOffset
		}
		r := kafka.NewReader(kafka.ReaderConfig{
			Brokers:     e.brokers,
			GroupID:     groupID,
			Topic:       topic,
			StartOffset: start,
			MinBytes:    1,
			MaxBytes:    10e6,
			MaxWait:     500 * time.Millisecond,
			Dialer:      e.dialer,
		})
		defer r.Close()

		var rows [][]any
		deadline := time.Now().Add(8 * time.Second)
		for len(rows) < limit && time.Now().Before(deadline) {
			if ctx.Err() != nil {
				return nil, ctx.Err()
			}
			cctx, cancel := context.WithTimeout(ctx, 1500*time.Millisecond)
			msg, err := r.FetchMessage(cctx)
			cancel()
			if err != nil {
				if ctx.Err() != nil {
					return nil, ctx.Err()
				}
				break
			}
			if err := r.CommitMessages(ctx, msg); err != nil {
				return nil, err
			}
			rows = append(rows, []any{
				msg.Partition,
				msg.Offset,
				string(msg.Key),
				string(msg.Value),
				msg.Time.Format(time.RFC3339),
			})
		}
		return &QueryResult{
			Columns: []string{"partition", "offset", "key", "value", "time"},
			Rows:    rows,
			Limit:   limit,
			HasMore: len(rows) >= limit,
		}, nil
	}

	partition := req.Partition
	if partition < 0 {
		partition = 0
	}
	r := kafka.NewReader(kafka.ReaderConfig{
		Brokers:   e.brokers,
		Topic:     topic,
		Partition: partition,
		MinBytes:  1,
		MaxBytes:  10e6,
		MaxWait:   500 * time.Millisecond,
		Dialer:    e.dialer,
	})
	defer r.Close()

	// Offset: 0=earliest, <0=latest, >0=绝对 offset（含从 1 起；绝对 0 用 earliest）
	start := kafka.FirstOffset
	startOffset := int64(0)
	if req.Offset > 0 {
		start = int64(req.Offset)
		startOffset = start
	} else if req.Offset < 0 {
		start = kafka.LastOffset
	}
	if err := r.SetOffset(start); err != nil {
		return nil, err
	}

	var rows [][]any
	deadline := time.Now().Add(8 * time.Second)
	for len(rows) < limit && time.Now().Before(deadline) {
		cctx, cancel := context.WithTimeout(ctx, 800*time.Millisecond)
		msg, err := r.ReadMessage(cctx)
		cancel()
		if err != nil {
			break
		}
		rows = append(rows, []any{
			msg.Partition,
			msg.Offset,
			string(msg.Key),
			string(msg.Value),
			msg.Time.Format(time.RFC3339),
		})
	}
	return &QueryResult{
		Columns: []string{"partition", "offset", "key", "value", "time"},
		Rows:    rows,
		Limit:   limit,
		Offset:  int(startOffset),
		HasMore: len(rows) >= limit,
	}, nil
}

func (e *kafkaEngine) Mutate(ctx context.Context, req MutateRequest) (*MutateResult, error) {
	op := strings.TrimSpace(strings.ToLower(req.Op))
	switch op {
	case "", "produce":
		return e.produceMessage(ctx, req)
	case "create_topic":
		return e.createTopic(ctx, req)
	case "delete_topic":
		return e.deleteTopic(ctx, req)
	case "alter_topic_config":
		return e.alterTopicConfig(ctx, req)
	case "create_partitions":
		return e.createPartitions(ctx, req)
	case "delete_consumer_group":
		return e.deleteConsumerGroup(ctx, req)
	case "set_offsets", "create_consumer_group":
		return e.setGroupOffsets(ctx, req, op)
	default:
		return nil, fmt.Errorf("unsupported kafka op: %s", req.Op)
	}
}

func (e *kafkaEngine) createTopic(ctx context.Context, req MutateRequest) (*MutateResult, error) {
	topic := strings.TrimSpace(req.Topic)
	if topic == "" {
		return nil, fmt.Errorf("topic required")
	}
	if strings.HasPrefix(topic, "__") {
		return nil, fmt.Errorf("topic name must not start with __")
	}
	partitions := 3
	replication := 1
	var configs []kafka.ConfigEntry
	if len(req.Document) > 0 {
		var wrap struct {
			Partitions        int                 `json:"partitions"`
			ReplicationFactor int                 `json:"replication_factor"`
			Configs           []kafkaConfigChange `json:"configs"`
		}
		if err := json.Unmarshal(req.Document, &wrap); err != nil {
			return nil, fmt.Errorf("document must be {partitions,replication_factor,configs}: %w", err)
		}
		if wrap.Partitions > 0 {
			partitions = wrap.Partitions
		}
		if wrap.ReplicationFactor > 0 {
			replication = wrap.ReplicationFactor
		}
		for _, c := range wrap.Configs {
			name := strings.TrimSpace(c.Name)
			if name == "" {
				continue
			}
			configs = append(configs, kafka.ConfigEntry{
				ConfigName:  name,
				ConfigValue: c.Value,
			})
		}
	}
	cli := e.client()
	resp, err := cli.CreateTopics(ctx, &kafka.CreateTopicsRequest{
		Addr: e.addr(),
		Topics: []kafka.TopicConfig{{
			Topic:             topic,
			NumPartitions:     partitions,
			ReplicationFactor: replication,
			ConfigEntries:     configs,
		}},
	})
	if err != nil {
		return nil, err
	}
	if err, ok := resp.Errors[topic]; ok && err != nil {
		return nil, err
	}
	return &MutateResult{
		Affected: 1,
		Message:  fmt.Sprintf("topic created (partitions=%d, replication=%d)", partitions, replication),
	}, nil
}

func (e *kafkaEngine) deleteTopic(ctx context.Context, req MutateRequest) (*MutateResult, error) {
	topic := strings.TrimSpace(req.Topic)
	if topic == "" {
		return nil, fmt.Errorf("topic required")
	}
	cli := e.client()
	resp, err := cli.DeleteTopics(ctx, &kafka.DeleteTopicsRequest{
		Addr:   e.addr(),
		Topics: []string{topic},
	})
	if err != nil {
		return nil, err
	}
	if err, ok := resp.Errors[topic]; ok && err != nil {
		return nil, err
	}
	return &MutateResult{Affected: 1, Message: "topic deleted"}, nil
}

func (e *kafkaEngine) produceMessage(ctx context.Context, req MutateRequest) (*MutateResult, error) {
	msgs, err := buildProduceMessages(req)
	if err != nil {
		return nil, err
	}
	var last error
	for {
		if err := ctx.Err(); err != nil {
			if last != nil {
				return nil, fmt.Errorf("%w (last produce: %v)", err, last)
			}
			return nil, err
		}
		w := e.getProduceWriter()
		err := w.WriteMessages(ctx, msgs...)
		if err == nil {
			return &MutateResult{Affected: int64(len(msgs)), Message: "produced"}, nil
		}
		last = err
		e.invalidateProduceWriter()
		if err := sleepReconnect(ctx, KafkaWriterDefaultReconnectMS, nil); err != nil {
			return nil, fmt.Errorf("%w (last produce: %v)", err, last)
		}
	}
}

type kafkaConfigChange struct {
	Name  string `json:"name"`
	Value string `json:"value"`
	Op    string `json:"op"` // set | delete
}

func (e *kafkaEngine) alterTopicConfig(ctx context.Context, req MutateRequest) (*MutateResult, error) {
	topic := strings.TrimSpace(req.Topic)
	if topic == "" {
		return nil, fmt.Errorf("topic required")
	}
	var changes []kafkaConfigChange
	if len(req.Document) > 0 {
		var wrap struct {
			Configs []kafkaConfigChange `json:"configs"`
		}
		if err := json.Unmarshal(req.Document, &wrap); err == nil && len(wrap.Configs) > 0 {
			changes = wrap.Configs
		} else if err := json.Unmarshal(req.Document, &changes); err != nil {
			return nil, fmt.Errorf("document must be {configs:[...]} or config array: %w", err)
		}
	}
	if len(changes) == 0 {
		return nil, fmt.Errorf("no config changes")
	}
	cfgs := make([]kafka.IncrementalAlterConfigsRequestConfig, 0, len(changes))
	for _, c := range changes {
		name := strings.TrimSpace(c.Name)
		if name == "" {
			return nil, fmt.Errorf("config name required")
		}
		op := strings.ToLower(strings.TrimSpace(c.Op))
		switch op {
		case "", "set":
			cfgs = append(cfgs, kafka.IncrementalAlterConfigsRequestConfig{
				Name:            name,
				Value:           c.Value,
				ConfigOperation: kafka.ConfigOperationSet,
			})
		case "delete", "reset":
			cfgs = append(cfgs, kafka.IncrementalAlterConfigsRequestConfig{
				Name:            name,
				ConfigOperation: kafka.ConfigOperationDelete,
			})
		default:
			return nil, fmt.Errorf("unsupported config op: %s", c.Op)
		}
	}
	cli := e.client()
	resp, err := cli.IncrementalAlterConfigs(ctx, &kafka.IncrementalAlterConfigsRequest{
		Addr: e.addr(),
		Resources: []kafka.IncrementalAlterConfigsRequestResource{{
			ResourceType: kafka.ResourceTypeTopic,
			ResourceName: topic,
			Configs:      cfgs,
		}},
	})
	if err != nil {
		return nil, err
	}
	for _, r := range resp.Resources {
		if r.Error != nil {
			return nil, r.Error
		}
	}
	return &MutateResult{Affected: int64(len(cfgs)), Message: "topic config updated"}, nil
}

func (e *kafkaEngine) createPartitions(ctx context.Context, req MutateRequest) (*MutateResult, error) {
	topic := strings.TrimSpace(req.Topic)
	if topic == "" {
		return nil, fmt.Errorf("topic required")
	}
	count := 0
	if len(req.Document) > 0 {
		var wrap struct {
			Count int `json:"count"`
		}
		if err := json.Unmarshal(req.Document, &wrap); err != nil {
			return nil, fmt.Errorf("document must be {count:N}: %w", err)
		}
		count = wrap.Count
	}
	if count <= 0 {
		return nil, fmt.Errorf("count must be > 0")
	}
	cli := e.client()
	resp, err := cli.CreatePartitions(ctx, &kafka.CreatePartitionsRequest{
		Addr: e.addr(),
		Topics: []kafka.TopicPartitionsConfig{{
			Name:  topic,
			Count: int32(count),
		}},
	})
	if err != nil {
		return nil, err
	}
	if err, ok := resp.Errors[topic]; ok && err != nil {
		return nil, err
	}
	return &MutateResult{Affected: 1, Message: fmt.Sprintf("partitions set to %d", count)}, nil
}

func (e *kafkaEngine) deleteConsumerGroup(ctx context.Context, req MutateRequest) (*MutateResult, error) {
	groupID := strings.TrimSpace(req.GroupID)
	if groupID == "" {
		return nil, fmt.Errorf("group_id required")
	}
	cli := e.client()
	resp, err := cli.DeleteGroups(ctx, &kafka.DeleteGroupsRequest{
		Addr:     e.addr(),
		GroupIDs: []string{groupID},
	})
	if err != nil {
		return nil, err
	}
	if err, ok := resp.Errors[groupID]; ok && err != nil {
		return nil, err
	}
	return &MutateResult{Affected: 1, Message: "consumer group deleted"}, nil
}

type kafkaOffsetSpec struct {
	Topic     string `json:"topic"`
	Partition int    `json:"partition"`
	Offset    string `json:"offset"` // decimal string, or earliest/latest
}

func (e *kafkaEngine) setGroupOffsets(ctx context.Context, req MutateRequest, op string) (*MutateResult, error) {
	groupID := strings.TrimSpace(req.GroupID)
	if groupID == "" {
		return nil, fmt.Errorf("group_id required")
	}
	var specs []kafkaOffsetSpec
	if len(req.Document) > 0 {
		var wrap struct {
			Offsets []kafkaOffsetSpec `json:"offsets"`
			Topic   string            `json:"topic"`
			Offset  string            `json:"offset"`
		}
		if err := json.Unmarshal(req.Document, &wrap); err != nil {
			return nil, fmt.Errorf("document must contain offsets: %w", err)
		}
		specs = wrap.Offsets
		// Convenience: create_consumer_group with topic + offset for all partitions
		if len(specs) == 0 && wrap.Topic != "" {
			cli := e.client()
			meta, err := cli.Metadata(ctx, &kafka.MetadataRequest{
				Addr:   e.addr(),
				Topics: []string{wrap.Topic},
			})
			if err != nil {
				return nil, err
			}
			off := wrap.Offset
			if off == "" {
				off = "earliest"
			}
			for _, t := range meta.Topics {
				if t.Name != wrap.Topic {
					continue
				}
				if t.Error != nil {
					return nil, t.Error
				}
				for _, p := range t.Partitions {
					specs = append(specs, kafkaOffsetSpec{
						Topic:     wrap.Topic,
						Partition: p.ID,
						Offset:    off,
					})
				}
			}
		}
	}
	if len(specs) == 0 && req.Topic != "" {
		off := ""
		if s, ok := req.Value.(string); ok {
			off = s
		} else if n, ok := asInt64(req.Value); ok {
			off = strconv.FormatInt(n, 10)
		} else if req.Body != "" {
			off = req.Body
		}
		if off == "" {
			return nil, fmt.Errorf("offsets required")
		}
		specs = []kafkaOffsetSpec{{
			Topic:     req.Topic,
			Partition: req.Partition,
			Offset:    off,
		}}
	}
	if len(specs) == 0 {
		return nil, fmt.Errorf("offsets required")
	}

	cli := e.client()
	// Resolve earliest/latest
	needList := map[string][]kafka.OffsetRequest{}
	for _, s := range specs {
		o := strings.ToLower(strings.TrimSpace(s.Offset))
		if o == "earliest" || o == "latest" || o == "first" || o == "last" {
			needList[s.Topic] = append(needList[s.Topic], kafka.FirstOffsetOf(s.Partition), kafka.LastOffsetOf(s.Partition))
		}
	}
	resolved := map[string]map[int]kafka.PartitionOffsets{}
	if len(needList) > 0 {
		loff, err := cli.ListOffsets(ctx, &kafka.ListOffsetsRequest{Addr: e.addr(), Topics: needList})
		if err != nil {
			return nil, err
		}
		for topic, pos := range loff.Topics {
			m := map[int]kafka.PartitionOffsets{}
			for _, po := range pos {
				m[po.Partition] = po
			}
			resolved[topic] = m
		}
	}

	topics := map[string][]kafka.OffsetCommit{}
	for _, s := range specs {
		topic := strings.TrimSpace(s.Topic)
		if topic == "" {
			return nil, fmt.Errorf("topic required in offset spec")
		}
		off, err := resolveOffsetValue(s.Offset, resolved[topic][s.Partition])
		if err != nil {
			return nil, fmt.Errorf("%s[%d]: %w", topic, s.Partition, err)
		}
		topics[topic] = append(topics[topic], kafka.OffsetCommit{
			Partition: s.Partition,
			Offset:    off,
			Metadata:  "datacenter",
		})
	}

	// 管理端改 offset：必须用 GenerationID=-1 + 空 MemberID。
	// 默认 GenerationID=0 会被 broker 当成无效成员，报 Unknown Member ID。
	// 且仅当消费组无活跃成员（Empty/Dead）时允许提交。
	if desc, derr := cli.DescribeGroups(ctx, &kafka.DescribeGroupsRequest{
		Addr:     e.addr(),
		GroupIDs: []string{groupID},
	}); derr == nil && len(desc.Groups) > 0 && desc.Groups[0].Error == nil {
		g := desc.Groups[0]
		state := strings.ToLower(strings.TrimSpace(g.GroupState))
		if len(g.Members) > 0 || state == "stable" || state == "preparingrebalance" || state == "completingrebalance" {
			return nil, fmt.Errorf(
				"消费组 %s 当前有活跃成员（state=%s, members=%d），无法直接设置 offset；请先停止消费者后再试",
				groupID, g.GroupState, len(g.Members),
			)
		}
	}

	resp, err := cli.OffsetCommit(ctx, &kafka.OffsetCommitRequest{
		Addr:         e.addr(),
		GroupID:      groupID,
		GenerationID: -1,
		MemberID:     "",
		Topics:       topics,
	})
	if err != nil {
		return nil, formatOffsetCommitErr(err)
	}
	var errs []string
	affected := int64(0)
	for topic, parts := range resp.Topics {
		for _, p := range parts {
			if p.Error != nil {
				errs = append(errs, fmt.Sprintf("%s[%d]: %v", topic, p.Partition, p.Error))
				continue
			}
			affected++
		}
	}
	if len(errs) > 0 {
		return nil, formatOffsetCommitErr(fmt.Errorf("%s", strings.Join(errs, "; ")))
	}
	msg := "offsets committed"
	if op == "create_consumer_group" {
		msg = "consumer group created (offsets committed)"
	}
	return &MutateResult{Affected: affected, Message: msg}, nil
}

func formatOffsetCommitErr(err error) error {
	if err == nil {
		return nil
	}
	msg := err.Error()
	lower := strings.ToLower(msg)
	if strings.Contains(lower, "unknown member") ||
		strings.Contains(lower, "member id") ||
		strings.Contains(lower, "generation") ||
		strings.Contains(lower, "rebalance") ||
		strings.Contains(lower, "not empty") {
		return fmt.Errorf("设置 offset 失败：%s（若消费组有活跃成员，请先停止消费者后再设置）", msg)
	}
	return fmt.Errorf("设置 offset 失败：%s", msg)
}

func resolveOffsetValue(raw string, po kafka.PartitionOffsets) (int64, error) {
	s := strings.ToLower(strings.TrimSpace(raw))
	switch s {
	case "earliest", "first":
		if po.FirstOffset < 0 {
			return 0, fmt.Errorf("unable to resolve earliest offset")
		}
		return po.FirstOffset, nil
	case "latest", "last":
		if po.LastOffset < 0 {
			return 0, fmt.Errorf("unable to resolve latest offset")
		}
		return po.LastOffset, nil
	}
	n, err := strconv.ParseInt(strings.TrimSpace(raw), 10, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid offset %q", raw)
	}
	if n < 0 {
		return 0, fmt.Errorf("offset must be >= 0")
	}
	return n, nil
}

func asInt64(v any) (int64, bool) {
	switch n := v.(type) {
	case int:
		return int64(n), true
	case int64:
		return n, true
	case float64:
		return int64(n), true
	case json.Number:
		i, err := n.Int64()
		return i, err == nil
	default:
		return 0, false
	}
}

func configSourceName(src int8) string {
	switch src {
	case 0:
		return "unknown"
	case 1:
		return "topic"
	case 2:
		return "dynamic_broker"
	case 3:
		return "dynamic_default_broker"
	case 4:
		return "static_broker"
	case 5:
		return "default"
	case 6:
		return "dynamic_broker_logger"
	case 7:
		return "broker_logger"
	default:
		return strconv.Itoa(int(src))
	}
}

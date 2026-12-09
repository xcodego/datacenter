package engine

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	"datacenter/app"

	"github.com/elastic/go-elasticsearch/v8"
	"github.com/elastic/go-elasticsearch/v8/esapi"
)

type esEngine struct {
	name   string
	ds     app.DataSource
	client *elasticsearch.Client
	info   map[string]any
}

func newElasticsearch(name string, ds app.DataSource) (*esEngine, error) {
	addr := ds.Addr()
	scheme := "http"
	if ds.TLSEnabled() {
		scheme = "https"
	}
	if !strings.Contains(addr, "://") {
		addr = fmt.Sprintf("%s://%s", scheme, addr)
	} else if ds.TLSEnabled() && strings.HasPrefix(addr, "http://") {
		addr = "https://" + strings.TrimPrefix(addr, "http://")
	}
	tlsCfg, err := ds.BuildTLSConfig()
	if err != nil {
		return nil, err
	}
	cfg := elasticsearch.Config{
		Addresses: []string{addr},
		Username:  ds.User,
		Password:  ds.Password,
	}
	if tlsCfg != nil {
		cfg.Transport = &http.Transport{TLSClientConfig: tlsCfg}
	}
	client, err := elasticsearch.NewClient(cfg)
	if err != nil {
		return nil, err
	}
	_ = name
	return &esEngine{name: name, ds: ds, client: client, info: ds.MaskedInfo()}, nil
}

func (e *esEngine) Name() string         { return e.name }
func (e *esEngine) Type() string         { return e.ds.Type }
func (e *esEngine) Info() map[string]any { return e.info }
func (e *esEngine) Close() error         { return nil }

func (e *esEngine) Health(ctx context.Context) error {
	res, err := e.client.Ping(e.client.Ping.WithContext(ctx))
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.IsError() {
		return fmt.Errorf("%s", res.String())
	}
	return nil
}

func (e *esEngine) Browse(ctx context.Context, path BrowsePath) (*BrowseResult, error) {
	if path.Index == "" {
		res, err := e.client.Cat.Indices(e.client.Cat.Indices.WithContext(ctx), e.client.Cat.Indices.WithFormat("json"))
		if err != nil {
			return nil, err
		}
		defer res.Body.Close()
		body, _ := io.ReadAll(res.Body)
		if res.IsError() {
			return nil, fmt.Errorf("%s", string(body))
		}
		var items []map[string]any
		if err := json.Unmarshal(body, &items); err != nil {
			return nil, err
		}
		nodes := make([]BrowseNode, 0, len(items))
		for _, it := range items {
			name := fmt.Sprint(it["index"])
			if strings.HasPrefix(name, ".") {
				continue
			}
			nodes = append(nodes, BrowseNode{ID: name, Name: name, Kind: "index", Leaf: false, Meta: it})
		}
		return &BrowseResult{Nodes: nodes}, nil
	}
	res, err := e.client.Indices.GetMapping(
		e.client.Indices.GetMapping.WithContext(ctx),
		e.client.Indices.GetMapping.WithIndex(path.Index),
	)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	body, _ := io.ReadAll(res.Body)
	if res.IsError() {
		return nil, fmt.Errorf("%s", string(body))
	}
	var raw map[string]any
	if err := json.Unmarshal(body, &raw); err != nil {
		return nil, err
	}
	return &BrowseResult{Nodes: []BrowseNode{{
		ID: path.Index + "/_mapping", Name: "mapping", Kind: "mapping", Leaf: true, Meta: raw,
	}}}, nil
}

func (e *esEngine) Query(ctx context.Context, req QueryRequest) (*QueryResult, error) {
	if req.Index == "" {
		return nil, fmt.Errorf("index required")
	}
	limit := defaultLimit(req.Limit)
	var body io.Reader
	if len(req.DSL) > 0 {
		body = bytes.NewReader(req.DSL)
	} else {
		q := map[string]any{"query": map[string]any{"match_all": map[string]any{}}, "size": limit, "from": req.Offset}
		b, _ := json.Marshal(q)
		body = bytes.NewReader(b)
	}
	res, err := e.client.Search(
		e.client.Search.WithContext(ctx),
		e.client.Search.WithIndex(req.Index),
		e.client.Search.WithBody(body),
	)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	raw, _ := io.ReadAll(res.Body)
	if res.IsError() {
		return nil, fmt.Errorf("%s", string(raw))
	}
	var parsed map[string]any
	_ = json.Unmarshal(raw, &parsed)
	docs, total := esHitsToDocs(parsed)
	offset := req.Offset
	hasMore := offset+len(docs) < total
	return &QueryResult{
		Docs:    docs,
		Raw:     parsed,
		Limit:   limit,
		Offset:  offset,
		HasMore: hasMore,
	}, nil
}

func esHitsToDocs(parsed map[string]any) ([]map[string]any, int) {
	hitsWrap, _ := parsed["hits"].(map[string]any)
	if hitsWrap == nil {
		return nil, 0
	}
	total := esHitTotal(hitsWrap["total"])
	rawHits, _ := hitsWrap["hits"].([]any)
	docs := make([]map[string]any, 0, len(rawHits))
	for _, h := range rawHits {
		hit, _ := h.(map[string]any)
		if hit == nil {
			continue
		}
		doc := map[string]any{}
		if id, ok := hit["_id"]; ok {
			doc["_id"] = id
		}
		if score, ok := hit["_score"]; ok {
			doc["_score"] = score
		}
		if src, ok := hit["_source"].(map[string]any); ok {
			for k, v := range src {
				doc[k] = v
			}
		} else if src, ok := hit["_source"]; ok {
			doc["_source"] = src
		}
		docs = append(docs, doc)
	}
	return docs, total
}

func esHitTotal(v any) int {
	switch t := v.(type) {
	case float64:
		return int(t)
	case int:
		return t
	case map[string]any:
		switch n := t["value"].(type) {
		case float64:
			return int(n)
		case int:
			return n
		}
	}
	return 0
}

func (e *esEngine) Mutate(ctx context.Context, req MutateRequest) (*MutateResult, error) {
	if req.Index == "" {
		return nil, fmt.Errorf("index required")
	}
	switch strings.ToLower(req.Op) {
	case "create_index":
		body := bytes.NewReader(req.Document)
		if len(req.Document) == 0 {
			body = bytes.NewReader([]byte(`{}`))
		}
		res, err := e.client.Indices.Create(
			req.Index,
			e.client.Indices.Create.WithContext(ctx),
			e.client.Indices.Create.WithBody(body),
		)
		if err != nil {
			return nil, err
		}
		defer res.Body.Close()
		b, _ := io.ReadAll(res.Body)
		if res.IsError() {
			return nil, fmt.Errorf("%s", string(b))
		}
		return &MutateResult{Affected: 1, Message: string(b)}, nil
	case "put_mapping":
		if len(req.Document) == 0 {
			return nil, fmt.Errorf("document (mapping) required")
		}
		payload := req.Document
		// Accept either {"properties":{...}} or full {"mappings":{"properties":{...}}}
		var probe map[string]any
		if err := json.Unmarshal(payload, &probe); err == nil {
			if _, hasProps := probe["properties"]; !hasProps {
				if m, ok := probe["mappings"].(map[string]any); ok {
					if props, ok := m["properties"]; ok {
						wrapped, _ := json.Marshal(map[string]any{"properties": props})
						payload = wrapped
					}
				}
			}
		}
		res, err := e.client.Indices.PutMapping(
			[]string{req.Index},
			bytes.NewReader(payload),
			e.client.Indices.PutMapping.WithContext(ctx),
		)
		if err != nil {
			return nil, err
		}
		defer res.Body.Close()
		b, _ := io.ReadAll(res.Body)
		if res.IsError() {
			return nil, fmt.Errorf("%s", string(b))
		}
		return &MutateResult{Affected: 1, Message: string(b)}, nil
	case "delete_index":
		res, err := e.client.Indices.Delete(
			[]string{req.Index},
			e.client.Indices.Delete.WithContext(ctx),
		)
		if err != nil {
			return nil, err
		}
		defer res.Body.Close()
		b, _ := io.ReadAll(res.Body)
		if res.IsError() {
			return nil, fmt.Errorf("%s", string(b))
		}
		return &MutateResult{Affected: 1, Message: string(b)}, nil
	case "index", "insert":
		body := bytes.NewReader(req.Document)
		var (
			res *esapi.Response
			err error
		)
		if req.DocID != "" {
			res, err = e.client.Index(req.Index, body, e.client.Index.WithDocumentID(req.DocID), e.client.Index.WithContext(ctx))
		} else {
			res, err = e.client.Index(req.Index, body, e.client.Index.WithContext(ctx))
		}
		if err != nil {
			return nil, err
		}
		defer res.Body.Close()
		b, _ := io.ReadAll(res.Body)
		if res.IsError() {
			return nil, fmt.Errorf("%s", string(b))
		}
		return &MutateResult{Affected: 1, Message: string(b)}, nil
	case "delete":
		if req.DocID == "" {
			return nil, fmt.Errorf("doc_id required")
		}
		res, err := e.client.Delete(req.Index, req.DocID, e.client.Delete.WithContext(ctx))
		if err != nil {
			return nil, err
		}
		defer res.Body.Close()
		b, _ := io.ReadAll(res.Body)
		if res.IsError() {
			return nil, fmt.Errorf("%s", string(b))
		}
		return &MutateResult{Affected: 1, Message: string(b)}, nil
	case "update":
		if req.DocID == "" {
			return nil, fmt.Errorf("doc_id required")
		}
		payload := req.Document
		if !bytes.Contains(payload, []byte(`"doc"`)) {
			wrapped, _ := json.Marshal(map[string]json.RawMessage{"doc": payload})
			payload = wrapped
		}
		res, err := e.client.Update(req.Index, req.DocID, bytes.NewReader(payload), e.client.Update.WithContext(ctx))
		if err != nil {
			return nil, err
		}
		defer res.Body.Close()
		b, _ := io.ReadAll(res.Body)
		if res.IsError() {
			return nil, fmt.Errorf("%s", string(b))
		}
		return &MutateResult{Affected: 1, Message: string(b)}, nil
	default:
		return nil, fmt.Errorf("unsupported op: %s", req.Op)
	}
}

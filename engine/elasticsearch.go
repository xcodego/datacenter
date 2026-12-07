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
	addr := ds.Host
	scheme := "http"
	if ds.TLSEnabled() {
		scheme = "https"
	}
	if ds.Port > 0 && !strings.Contains(addr, "://") {
		addr = fmt.Sprintf("%s://%s:%d", scheme, ds.Host, ds.Port)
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
	var body io.Reader
	if len(req.DSL) > 0 {
		body = bytes.NewReader(req.DSL)
	} else {
		limit := defaultLimit(req.Limit)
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
	return &QueryResult{Raw: parsed, Limit: defaultLimit(req.Limit), Offset: req.Offset}, nil
}

func (e *esEngine) Mutate(ctx context.Context, req MutateRequest) (*MutateResult, error) {
	if req.Index == "" {
		return nil, fmt.Errorf("index required")
	}
	switch strings.ToLower(req.Op) {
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

package engine

import (
	"context"
	"fmt"
	"sync"

	"datacenter/app"

	"go.uber.org/zap"
)

// Registry holds all configured engines.
type Registry struct {
	mu      sync.RWMutex
	engines map[string]Engine
	errors  map[string]string
}

func NewRegistry(cfg *app.Config) *Registry {
	r := &Registry{
		engines: map[string]Engine{},
		errors:  map[string]string{},
	}
	for _, entry := range cfg.EngineList() {
		eng, err := openEngine(entry.Name, entry.DS)
		if err != nil {
			r.errors[entry.Name] = err.Error()
			app.Logger.Warn("engine open failed", zap.String("name", entry.Name), zap.Error(err))
			// still register a stub so it appears in list
			r.engines[entry.Name] = &stubEngine{name: entry.Name, typ: entry.DS.Type, info: entry.DS.MaskedInfo(), err: err}
			continue
		}
		r.engines[entry.Name] = eng
		app.Logger.Info("engine ready", zap.String("name", entry.Name), zap.String("type", entry.DS.Type))
	}
	return r
}

func openEngine(name string, ds app.DataSource) (Engine, error) {
	switch ds.Type {
	case "mysql", "tidb", "doris":
		return newMySQLFamily(name, ds)
	case "risingwave":
		return newRisingWave(name, ds)
	case "clickhouse":
		return newClickHouse(name, ds)
	case "redis":
		return newRedis(name, ds, false)
	case "redis_cluster":
		return newRedis(name, ds, true)
	case "mongo", "mongo_shared":
		return newMongo(name, ds)
	case "elasticsearch":
		return newElasticsearch(name, ds)
	case "kafka":
		return newKafka(name, ds)
	case "rabbitmq":
		return newRabbitMQ(name, ds)
	case "s3":
		return newS3(name, ds)
	default:
		return nil, fmt.Errorf("unsupported engine type: %s", ds.Type)
	}
}

func (r *Registry) Get(name string) (Engine, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	e, ok := r.engines[name]
	return e, ok
}

func (r *Registry) List() []map[string]any {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]map[string]any, 0, len(r.engines))
	for _, entry := range app.Cfg.EngineList() {
		e, ok := r.engines[entry.Name]
		if !ok {
			continue
		}
		item := map[string]any{
			"name": e.Name(),
			"type": e.Type(),
			"info": e.Info(),
		}
		if errMsg, bad := r.errors[entry.Name]; bad {
			item["error"] = errMsg
		}
		out = append(out, item)
	}
	return out
}

func (r *Registry) Close() {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, e := range r.engines {
		_ = e.Close()
	}
}

type stubEngine struct {
	name string
	typ  string
	info map[string]any
	err  error
}

func (s *stubEngine) Name() string         { return s.name }
func (s *stubEngine) Type() string         { return s.typ }
func (s *stubEngine) Info() map[string]any { return s.info }
func (s *stubEngine) Close() error         { return nil }
func (s *stubEngine) Health(ctx context.Context) error {
	return fmt.Errorf("engine unavailable: %v", s.err)
}
func (s *stubEngine) Browse(ctx context.Context, path BrowsePath) (*BrowseResult, error) {
	return nil, fmt.Errorf("engine unavailable: %v", s.err)
}
func (s *stubEngine) Query(ctx context.Context, req QueryRequest) (*QueryResult, error) {
	return nil, fmt.Errorf("engine unavailable: %v", s.err)
}
func (s *stubEngine) Mutate(ctx context.Context, req MutateRequest) (*MutateResult, error) {
	return nil, fmt.Errorf("engine unavailable: %v", s.err)
}

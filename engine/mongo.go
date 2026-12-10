package engine

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	"datacenter/app"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type mongoEngine struct {
	name   string
	ds     app.DataSource
	client *mongo.Client
	info   map[string]any
}

func newMongo(name string, ds app.DataSource) (*mongoEngine, error) {
	host := ds.Host
	uri := fmt.Sprintf("mongodb://%s:%s@%s", ds.User, ds.Password, host)
	if ds.Database != "" {
		uri += "/?authSource=admin"
	}
	tlsCfg, err := ds.BuildTLSConfig()
	if err != nil {
		return nil, err
	}
	opts := options.Client().ApplyURI(uri)
	if tlsCfg != nil {
		opts.SetTLSConfig(tlsCfg)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	client, err := mongo.Connect(opts)
	if err != nil {
		return nil, err
	}
	_ = ctx
	_ = name
	return &mongoEngine{name: name, ds: ds, client: client, info: ds.MaskedInfo()}, nil
}

func (e *mongoEngine) Name() string         { return e.name }
func (e *mongoEngine) Type() string         { return e.ds.Type }
func (e *mongoEngine) Info() map[string]any { return e.info }
func (e *mongoEngine) Close() error         { return e.client.Disconnect(context.Background()) }

func (e *mongoEngine) Health(ctx context.Context) error {
	return e.client.Ping(ctx, nil)
}

func (e *mongoEngine) Browse(ctx context.Context, path BrowsePath) (*BrowseResult, error) {
	// TiDB-like: prefer configured database, list collections as top-level objects.
	dbName := path.Database
	if dbName == "" {
		dbName = e.ds.Database
	}
	if dbName == "" {
		names, err := e.client.ListDatabaseNames(ctx, bson.D{})
		if err != nil {
			return nil, err
		}
		nodes := make([]BrowseNode, 0, len(names))
		for _, n := range names {
			nodes = append(nodes, BrowseNode{ID: n, Name: n, Kind: "database", Leaf: false})
		}
		return &BrowseResult{Nodes: nodes}, nil
	}
	if path.Collection != "" {
		return e.browseIndexes(ctx, dbName, path.Collection)
	}
	cols, err := e.client.Database(dbName).ListCollectionNames(ctx, bson.D{})
	if err != nil {
		return nil, err
	}
	nodes := make([]BrowseNode, 0, len(cols))
	for _, c := range cols {
		nodes = append(nodes, BrowseNode{
			ID: dbName + "." + c, Name: c, Kind: "collection", Leaf: true,
			Meta: map[string]any{"database": dbName},
		})
	}
	return &BrowseResult{Nodes: nodes}, nil
}

// browseIndexes lists the indexes of a collection (key order preserved).
func (e *mongoEngine) browseIndexes(ctx context.Context, dbName, collection string) (*BrowseResult, error) {
	specs, err := e.client.Database(dbName).Collection(collection).Indexes().ListSpecifications(ctx)
	if err != nil {
		return nil, err
	}
	nodes := make([]BrowseNode, 0, len(specs))
	for _, s := range specs {
		keys := []map[string]any{}
		if elems, err := s.KeysDocument.Elements(); err == nil {
			for _, el := range elems {
				v := el.Value()
				var dir any
				switch v.Type {
				case bson.TypeString:
					dir = v.StringValue()
				case bson.TypeInt32:
					dir = int64(v.Int32())
				case bson.TypeInt64:
					dir = v.Int64()
				case bson.TypeDouble:
					dir = int64(v.Double())
				default:
					dir = v.String()
				}
				keys = append(keys, map[string]any{"field": el.Key(), "dir": dir})
			}
		}
		meta := map[string]any{
			"keys":   keys,
			"unique": s.Unique != nil && *s.Unique,
			"sparse": s.Sparse != nil && *s.Sparse,
		}
		if s.ExpireAfterSeconds != nil {
			meta["ttl"] = *s.ExpireAfterSeconds
		}
		nodes = append(nodes, BrowseNode{
			ID: dbName + "." + collection + "." + s.Name, Name: s.Name, Kind: "index", Leaf: true, Meta: meta,
		})
	}
	return &BrowseResult{Nodes: nodes}, nil
}

type mongoIndexSpec struct {
	Name string `json:"name"`
	Keys []struct {
		Field string `json:"field"`
		Dir   any    `json:"dir"`
	} `json:"keys"`
	Unique bool   `json:"unique"`
	Sparse bool   `json:"sparse"`
	TTL    *int32 `json:"ttl"`
}

func (e *mongoEngine) createIndex(ctx context.Context, col *mongo.Collection, raw json.RawMessage) (*MutateResult, error) {
	var spec mongoIndexSpec
	if err := json.Unmarshal(raw, &spec); err != nil {
		return nil, err
	}
	if len(spec.Keys) == 0 {
		return nil, fmt.Errorf("索引至少需要一个字段")
	}
	keys := bson.D{}
	for _, k := range spec.Keys {
		if strings.TrimSpace(k.Field) == "" {
			return nil, fmt.Errorf("索引字段名不能为空")
		}
		switch d := k.Dir.(type) {
		case float64:
			keys = append(keys, bson.E{Key: k.Field, Value: int32(d)})
		case string:
			keys = append(keys, bson.E{Key: k.Field, Value: d})
		default:
			return nil, fmt.Errorf("字段 %s 的索引类型无效", k.Field)
		}
	}
	opts := options.Index()
	if spec.Name != "" {
		opts.SetName(spec.Name)
	}
	if spec.Unique {
		opts.SetUnique(true)
	}
	if spec.Sparse {
		opts.SetSparse(true)
	}
	if spec.TTL != nil {
		opts.SetExpireAfterSeconds(*spec.TTL)
	}
	name, err := col.Indexes().CreateOne(ctx, mongo.IndexModel{Keys: keys, Options: opts})
	if err != nil {
		if ctx.Err() != nil && spec.Name != "" {
			// 被手动取消：服务端的索引构建不会随客户端断开而停止，
			// 删除同名索引可中止仍在构建中的任务（尽力而为）
			dctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
			defer cancel()
			if derr := col.Indexes().DropOne(dctx, spec.Name); derr == nil {
				return nil, fmt.Errorf("已取消（已中止并清理索引 %s）", spec.Name)
			}
			return nil, fmt.Errorf("已取消（索引 %s 可能仍在服务端构建，请刷新确认）", spec.Name)
		}
		return nil, err
	}
	return &MutateResult{Affected: 1, Message: name, Raw: name}, nil
}

func decodeMongoJSON(raw json.RawMessage, dest any) error {
	if len(raw) == 0 {
		return nil
	}
	if err := bson.UnmarshalExtJSON(raw, true, dest); err == nil {
		return nil
	}
	return json.Unmarshal(raw, dest)
}

func (e *mongoEngine) Query(ctx context.Context, req QueryRequest) (*QueryResult, error) {
	dbName := req.Database
	if dbName == "" {
		dbName = e.ds.Database
	}
	if dbName == "" || req.Collection == "" {
		return nil, fmt.Errorf("database and collection required")
	}
	limit := int64(defaultLimit(req.Limit))
	col := e.client.Database(dbName).Collection(req.Collection)
	op := strings.ToLower(strings.TrimSpace(req.Command))

	if op == "count" || op == "countdocuments" {
		var filter any = bson.D{}
		if len(req.Filter) > 0 {
			if err := decodeMongoJSON(req.Filter, &filter); err != nil {
				return nil, err
			}
		}
		n, err := col.CountDocuments(ctx, filter)
		if err != nil {
			return nil, err
		}
		return &QueryResult{
			Columns: []string{"count"},
			Rows:    [][]any{{n}},
			Limit:   int(limit),
			Offset:  req.Offset,
			Message: fmt.Sprintf("%d", n),
		}, nil
	}

	if op == "distinct" {
		if req.Field == "" {
			return nil, fmt.Errorf("field required for distinct")
		}
		var filter any = bson.D{}
		if len(req.Filter) > 0 {
			if err := decodeMongoJSON(req.Filter, &filter); err != nil {
				return nil, err
			}
		}
		dr := col.Distinct(ctx, req.Field, filter)
		var vals []any
		if err := dr.Decode(&vals); err != nil {
			return nil, err
		}
		docs := make([]map[string]any, 0, len(vals))
		for _, v := range vals {
			docs = append(docs, map[string]any{"value": sanitizeValue(v)})
		}
		return &QueryResult{Docs: docs, Limit: int(limit), Offset: req.Offset}, nil
	}

	if len(req.Pipeline) > 0 || op == "aggregate" {
		var pipeline any
		if len(req.Pipeline) > 0 {
			if err := decodeMongoJSON(req.Pipeline, &pipeline); err != nil {
				return nil, err
			}
		} else {
			pipeline = []any{}
		}
		cur, err := col.Aggregate(ctx, pipeline)
		if err != nil {
			return nil, err
		}
		defer cur.Close(ctx)
		return readMongoCursor(ctx, cur, int(limit), req.Offset)
	}

	var filter any = bson.D{}
	if len(req.Filter) > 0 {
		if err := decodeMongoJSON(req.Filter, &filter); err != nil {
			return nil, err
		}
	}
	opts := options.Find().SetLimit(limit).SetSkip(int64(req.Offset))
	if len(req.Projection) > 0 {
		var proj any
		if err := decodeMongoJSON(req.Projection, &proj); err != nil {
			return nil, err
		}
		opts.SetProjection(proj)
	}
	if len(req.Sort) > 0 {
		var sort any
		if err := decodeMongoJSON(req.Sort, &sort); err != nil {
			return nil, err
		}
		opts.SetSort(sort)
	}
	cur, err := col.Find(ctx, filter, opts)
	if err != nil {
		return nil, err
	}
	defer cur.Close(ctx)
	return readMongoCursor(ctx, cur, int(limit), req.Offset)
}

func readMongoCursor(ctx context.Context, cur *mongo.Cursor, limit, offset int) (*QueryResult, error) {
	var docs []map[string]any
	for cur.Next(ctx) {
		var doc bson.M
		if err := cur.Decode(&doc); err != nil {
			return nil, err
		}
		docs = append(docs, sanitizeBSON(doc))
		if len(docs) >= limit {
			break
		}
	}
	hasMore := cur.Next(ctx)
	return &QueryResult{Docs: docs, Limit: limit, Offset: offset, HasMore: hasMore}, cur.Err()
}

func sanitizeBSON(m bson.M) map[string]any {
	out := map[string]any{}
	for k, v := range m {
		out[k] = sanitizeValue(v)
	}
	return out
}

func sanitizeValue(v any) any {
	switch t := v.(type) {
	case bson.ObjectID:
		return t.Hex()
	case bson.A:
		arr := make([]any, len(t))
		for i, x := range t {
			arr[i] = sanitizeValue(x)
		}
		return arr
	case bson.M:
		return sanitizeBSON(t)
	case bson.D:
		m := bson.M{}
		for _, e := range t {
			m[e.Key] = e.Value
		}
		return sanitizeBSON(m)
	case int64:
		if t > jsMaxSafeInteger || t < -jsMaxSafeInteger {
			return strconv.FormatInt(t, 10)
		}
		return t
	case int32:
		return int64(t)
	case int:
		return sanitizeValue(int64(t))
	case uint64:
		if t > uint64(jsMaxSafeInteger) {
			return strconv.FormatUint(t, 10)
		}
		return t
	case uint32:
		return uint64(t)
	default:
		return t
	}
}

func (e *mongoEngine) Mutate(ctx context.Context, req MutateRequest) (*MutateResult, error) {
	dbName := req.Database
	if dbName == "" {
		dbName = e.ds.Database
	}
	if dbName == "" || req.Collection == "" {
		return nil, fmt.Errorf("database and collection required")
	}
	col := e.client.Database(dbName).Collection(req.Collection)
	op := strings.ToLower(req.Op)
	switch op {
	case "createindex":
		return e.createIndex(ctx, col, req.Document)
	case "dropindex":
		if req.Index == "" {
			return nil, fmt.Errorf("index name required")
		}
		if err := col.Indexes().DropOne(ctx, req.Index); err != nil {
			return nil, err
		}
		return &MutateResult{Affected: 1, Message: req.Index}, nil
	case "insert", "insertone":
		var doc any
		if err := decodeMongoJSON(req.Document, &doc); err != nil {
			return nil, err
		}
		res, err := col.InsertOne(ctx, doc)
		if err != nil {
			return nil, err
		}
		return &MutateResult{Affected: 1, Raw: sanitizeValue(res.InsertedID)}, nil
	case "insertmany":
		var docs any
		if err := decodeMongoJSON(req.Document, &docs); err != nil {
			return nil, err
		}
		arr, ok := docs.(bson.A)
		if !ok {
			if slice, ok2 := docs.([]any); ok2 {
				arr = bson.A(slice)
			} else {
				return nil, fmt.Errorf("insertMany document must be array")
			}
		}
		res, err := col.InsertMany(ctx, arr)
		if err != nil {
			return nil, err
		}
		return &MutateResult{Affected: int64(len(res.InsertedIDs)), Raw: sanitizeValue(res.InsertedIDs)}, nil
	case "update", "updatemany":
		var filter, update any
		if err := decodeMongoJSON(req.Filter, &filter); err != nil {
			return nil, err
		}
		if err := decodeMongoJSON(req.Document, &update); err != nil {
			return nil, err
		}
		res, err := col.UpdateMany(ctx, filter, update)
		if err != nil {
			return nil, err
		}
		return &MutateResult{Affected: res.ModifiedCount}, nil
	case "updateone":
		var filter, update any
		if err := decodeMongoJSON(req.Filter, &filter); err != nil {
			return nil, err
		}
		if err := decodeMongoJSON(req.Document, &update); err != nil {
			return nil, err
		}
		res, err := col.UpdateOne(ctx, filter, update)
		if err != nil {
			return nil, err
		}
		return &MutateResult{Affected: res.ModifiedCount}, nil
	case "replaceone":
		var filter, replacement any
		if err := decodeMongoJSON(req.Filter, &filter); err != nil {
			return nil, err
		}
		if err := decodeMongoJSON(req.Document, &replacement); err != nil {
			return nil, err
		}
		res, err := col.ReplaceOne(ctx, filter, replacement)
		if err != nil {
			return nil, err
		}
		return &MutateResult{Affected: res.ModifiedCount}, nil
	case "delete", "deletemany":
		var filter any
		if err := decodeMongoJSON(req.Filter, &filter); err != nil {
			return nil, err
		}
		res, err := col.DeleteMany(ctx, filter)
		if err != nil {
			return nil, err
		}
		return &MutateResult{Affected: res.DeletedCount}, nil
	case "deleteone":
		var filter any
		if err := decodeMongoJSON(req.Filter, &filter); err != nil {
			return nil, err
		}
		res, err := col.DeleteOne(ctx, filter)
		if err != nil {
			return nil, err
		}
		return &MutateResult{Affected: res.DeletedCount}, nil
	default:
		return nil, fmt.Errorf("unsupported op: %s", req.Op)
	}
}

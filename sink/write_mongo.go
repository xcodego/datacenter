package sink

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

func mongoCollection(cfg writerCfg, t *target) (*mongo.Collection, error) {
	db, coll, err := mongoTarget(t, cfg.DstTable)
	if err != nil {
		return nil, err
	}
	return t.mongo.MongoClient().Database(db).Collection(coll), nil
}

// mongoValue 把 json.Number 转为 int64/uint64/float64，递归处理对象与数组。
// 优先整型，避免大整数走 float64 丢精度。
func mongoValue(v any) any {
	switch x := v.(type) {
	case json.Number:
		if n, err := x.Int64(); err == nil {
			return n
		}
		if u, err := strconv.ParseUint(x.String(), 10, 64); err == nil {
			return u
		}
		if f, err := x.Float64(); err == nil {
			return f
		}
		return x.String()
	case map[string]any:
		m := make(bson.M, len(x))
		for k, vv := range x {
			m[k] = mongoValue(vv)
		}
		return m
	case []any:
		out := make(bson.A, len(x))
		for i, vv := range x {
			out[i] = mongoValue(vv)
		}
		return out
	default:
		return v
	}
}

func mongoUniqueFilter(uids []string, r row) bson.M {
	f := bson.M{}
	for _, id := range uids {
		f[id] = mongoValue(r[id])
	}
	return f
}

// writeMongoInserts 按 unique_id 做 replace upsert，Kafka 重放时幂等。
func writeMongoInserts(ctx context.Context, cfg writerCfg, t *target, cols []string, rows []row) error {
	if len(rows) == 0 {
		return nil
	}
	coll, err := mongoCollection(cfg, t)
	if err != nil {
		return err
	}
	uids := parseUniqueIDs(cfg.UniqueID)
	models := make([]mongo.WriteModel, 0, len(rows))
	for _, r := range rows {
		doc := bson.M{}
		for _, c := range cols {
			doc[c] = mongoValue(r[c])
		}
		if uniqueKey(r, uids) == "" {
			models = append(models, mongo.NewInsertOneModel().SetDocument(doc))
			continue
		}
		models = append(models, mongo.NewReplaceOneModel().
			SetFilter(mongoUniqueFilter(uids, r)).
			SetReplacement(doc).
			SetUpsert(true))
	}
	if _, err := coll.BulkWrite(ctx, models, options.BulkWrite().SetOrdered(true)); err != nil {
		return fmt.Errorf("sink mongo insert on %s: %w", t.name, err)
	}
	return nil
}

// writeMongoUpdates 按 unique_id $set 非唯一列；upsert=true 以兼容批内 c 被后续 u 合并的情况。
func writeMongoUpdates(ctx context.Context, cfg writerCfg, t *target, cols []string, rows []row) error {
	if len(rows) == 0 {
		return nil
	}
	coll, err := mongoCollection(cfg, t)
	if err != nil {
		return err
	}
	uids := parseUniqueIDs(cfg.UniqueID)
	models := make([]mongo.WriteModel, 0, len(rows))
	for _, r := range rows {
		set := bson.M{}
		for _, c := range cols {
			if !isUniqueCol(c, uids) {
				set[c] = mongoValue(r[c])
			}
		}
		m := mongo.NewUpdateOneModel().SetFilter(mongoUniqueFilter(uids, r)).SetUpsert(true)
		if len(set) == 0 {
			m.SetUpdate(bson.D{{Key: "$setOnInsert", Value: mongoUniqueFilter(uids, r)}})
		} else {
			m.SetUpdate(bson.D{{Key: "$set", Value: set}})
		}
		models = append(models, m)
	}
	if _, err := coll.BulkWrite(ctx, models); err != nil {
		return fmt.Errorf("sink mongo update on %s: %w", t.name, err)
	}
	return nil
}

func writeMongoDeletes(ctx context.Context, cfg writerCfg, t *target, rows []row) error {
	if len(rows) == 0 {
		return nil
	}
	coll, err := mongoCollection(cfg, t)
	if err != nil {
		return err
	}
	uids := parseUniqueIDs(cfg.UniqueID)
	var filter bson.M
	if len(uids) == 1 {
		ids := make(bson.A, 0, len(rows))
		for _, r := range rows {
			ids = append(ids, mongoValue(r[uids[0]]))
		}
		filter = bson.M{uids[0]: bson.M{"$in": ids}}
	} else {
		ors := make(bson.A, 0, len(rows))
		for _, r := range rows {
			ors = append(ors, mongoUniqueFilter(uids, r))
		}
		filter = bson.M{"$or": ors}
	}
	if _, err := coll.DeleteMany(ctx, filter); err != nil {
		return fmt.Errorf("sink mongo delete on %s: %w", t.name, err)
	}
	return nil
}

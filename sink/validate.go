package sink

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"datacenter/app"
	"datacenter/engine"
	"datacenter/jsonsql"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.uber.org/zap"
)

const validateTimeout = 15 * time.Second

// sqlTypes 是走 SQL upsert/delete 的目标类型。
var sqlTypes = map[string]struct{}{
	"mysql":      {},
	"tidb":       {},
	"doris":      {},
	"clickhouse": {},
	"risingwave": {},
}

func isSQLType(typ string) bool {
	_, ok := sqlTypes[typ]
	return ok
}

// supportedDst 判断目标类型是否支持。
func supportedDst(typ string) bool {
	if isSQLType(typ) {
		return true
	}
	switch typ {
	case "mongo", "mongo_shared", "elasticsearch", "redis", "redis_cluster", "kafka", "rabbitmq":
		return true
	}
	return false
}

// needsTable 判断目标类型是否需要表/集合/索引/topic/队列名。
func needsTable(typ string) bool {
	switch typ {
	case "redis", "redis_cluster":
		return false
	default:
		return true
	}
}

// keyRequired 判断目标类型是否必须提供 key 模板。
func keyRequired(typ string) bool {
	switch typ {
	case "redis", "redis_cluster":
		return true
	default:
		return false
	}
}

// keyAllowed 判断目标类型是否接受 key 模板。
func keyAllowed(typ string) bool {
	switch typ {
	case "kafka", "redis", "redis_cluster", "rabbitmq":
		return true
	default:
		return false
	}
}

// target 是解析后的下游引擎，按类型只填一种访问接口。
type target struct {
	name   string
	typ    string
	sql    engine.SQLAccess
	mongo  engine.MongoAccess
	redis  engine.RedisAccess
	es     engine.ESAccess
	kafka  engine.KafkaAccess
	rabbit engine.RabbitAccess
}

func resolveTarget(e engine.Engine) (*target, error) {
	t := &target{name: e.Name(), typ: e.Type()}
	ok := false
	switch {
	case isSQLType(t.typ):
		t.sql, ok = engine.AsSQLAccess(e)
	case t.typ == "mongo" || t.typ == "mongo_shared":
		t.mongo, ok = engine.AsMongoAccess(e)
	case t.typ == "redis" || t.typ == "redis_cluster":
		t.redis, ok = engine.AsRedisAccess(e)
	case t.typ == "elasticsearch":
		t.es, ok = engine.AsESAccess(e)
	case t.typ == "kafka":
		t.kafka, ok = engine.AsKafkaAccess(e)
	case t.typ == "rabbitmq":
		t.rabbit, ok = engine.AsRabbitAccess(e)
	default:
		return nil, fmt.Errorf("不支持的 SINK 目标类型：%q", t.typ)
	}
	if !ok {
		return nil, fmt.Errorf("目标引擎 %q 不可用", t.name)
	}
	return t, nil
}

func compileSQL(sqlText string) (jsonsql.Plan, []string, error) {
	plan, err := jsonsql.New().Compile(sqlText)
	if err != nil {
		return nil, nil, fmt.Errorf("SINK SQL 语法有误：%w", err)
	}
	if plan.HasStar() {
		return nil, nil, fmt.Errorf("SINK SQL 不能使用 SELECT *，请明确写出每个输出字段")
	}
	cols := plan.Columns()
	if len(cols) == 0 {
		return nil, nil, fmt.Errorf("SINK SQL 必须明确写出输出字段")
	}
	if cols[0] != "_op" {
		return nil, nil, fmt.Errorf("SINK SQL 的第一个输出字段必须是 _op")
	}
	return plan, cols, nil
}

func checkRequiredCols(cols []string, uniqueID string) error {
	uids := parseUniqueIDs(uniqueID)
	if len(uids) == 0 {
		return fmt.Errorf("唯一键（unique_id）必须至少指定一个业务输出字段")
	}
	seenUID := map[string]struct{}{}
	for _, id := range uids {
		if id == "_op" {
			return fmt.Errorf("唯一键（unique_id）不能填 _op，必须填业务字段")
		}
		if _, ok := seenUID[id]; ok {
			return fmt.Errorf("唯一键（unique_id）里有重复字段：%q", id)
		}
		seenUID[id] = struct{}{}
	}
	seen := map[string]struct{}{}
	for _, c := range cols {
		if _, ok := seen[c]; ok {
			return fmt.Errorf("SINK SQL 里有重复的输出字段：%q", c)
		}
		seen[c] = struct{}{}
	}
	for _, id := range uids {
		if _, ok := seen[id]; !ok {
			return fmt.Errorf("唯一键字段 %q 必须出现在 SINK SQL 的输出字段里", id)
		}
	}
	return nil
}

// keyTemplateFields 提取 {.field} 占位符中的字段路径（支持外层字面量 {} 如 user:{{.id}}）。
func keyTemplateFields(tmpl string) []string {
	var out []string
	for i := 0; i < len(tmpl); {
		if tmpl[i] != '{' || i+1 >= len(tmpl) || tmpl[i+1] != '.' {
			i++
			continue
		}
		j := strings.IndexByte(tmpl[i+2:], '}')
		if j < 0 {
			break
		}
		j += i + 2
		if path := tmpl[i+2 : j]; path != "" {
			out = append(out, path)
		}
		i = j + 1
	}
	return out
}

// validateKeyTemplate 要求 {.field} 的完整路径或首段是输出列。
func validateKeyTemplate(tmpl string, cols []string) error {
	if tmpl == "" {
		return nil
	}
	set := map[string]struct{}{}
	for _, c := range cols {
		set[c] = struct{}{}
	}
	for _, f := range keyTemplateFields(tmpl) {
		if _, ok := set[f]; ok {
			continue
		}
		if head, _, _ := strings.Cut(f, "."); head != f {
			if _, ok := set[head]; ok {
				continue
			}
		}
		return fmt.Errorf("Key 模板里引用了 SQL 中不存在的字段：%q", f)
	}
	return nil
}

// validateTarget 在创建时校验目标对象存在与输出列覆盖。
func validateTarget(ctx context.Context, t *target, table string, cols []string, keyTmpl, keyType string) error {
	qctx, cancel := context.WithTimeout(ctx, validateTimeout)
	defer cancel()
	biz := businessCols(cols)
	switch {
	case t.sql != nil:
		have, err := sqlTableColumns(qctx, t, table)
		if err != nil {
			return err
		}
		for _, c := range biz {
			if _, ok := have[strings.ToLower(c)]; !ok {
				return fmt.Errorf("目标表 %s.%s 里没有字段 %q", t.name, table, c)
			}
		}
		// TiDB：创建下游时查出 AUTO_RANDOM 列（upsert 时忽略；unique_id 列除外）。
		if ar, err := sqlTiDBAutoRandomColumns(qctx, t, table); err != nil {
			return err
		} else if len(ar) > 0 {
			app.Logger.Info("sink validate tidb auto_random columns",
				zap.String("engine", t.name),
				zap.String("table", table),
				zap.Strings("columns", ar))
		}
	case t.es != nil:
		have, err := esIndexFields(qctx, t, table)
		if err != nil {
			return err
		}
		have["_id"] = struct{}{}
		for _, c := range biz {
			if _, ok := have[c]; !ok {
				return fmt.Errorf("目标表 %s.%s 里没有字段 %q", t.name, table, c)
			}
		}
	case t.mongo != nil:
		if err := mongoCheckCollection(qctx, t, table); err != nil {
			return err
		}
	case t.kafka != nil:
		// kafka 下游 topic 由 EnsureTopic 按需创建；此处只校验 key 模板
		return validateKeyTemplate(keyTmpl, cols)
	case t.redis != nil:
		if err := validateKeyTemplate(keyTmpl, cols); err != nil {
			return err
		}
		if strings.EqualFold(strings.TrimSpace(keyType), "zset") {
			return validateRedisZSetCols(biz)
		}
		return nil
	case t.rabbit != nil:
		ok, err := t.rabbit.ExchangeExists(qctx, table)
		if err != nil {
			return fmt.Errorf("check exchange on %s: %w", t.name, err)
		}
		if !ok {
			return fmt.Errorf("Exchange %s.%s 不存在", t.name, table)
		}
		return validateKeyTemplate(keyTmpl, cols)
	default:
		return fmt.Errorf("不支持的 SINK 目标类型：%q", t.typ)
	}
	return nil
}

// splitQualified 拆分 schema.table；无点时 schema 为空。
func splitQualified(name string) (schema, table string) {
	if i := strings.IndexByte(name, '.'); i > 0 && i < len(name)-1 {
		return name[:i], name[i+1:]
	}
	return "", name
}

func sqlTableColumns(ctx context.Context, t *target, table string) (map[string]struct{}, error) {
	colTypes, err := sqlTableColumnTypes(ctx, t, table)
	if err != nil {
		return nil, err
	}
	have := make(map[string]struct{}, len(colTypes))
	for k := range colTypes {
		have[k] = struct{}{}
	}
	return have, nil
}

// sqlTableColumnTypes 查询 SQL 目标表的列类型映射（小写列名 → 小写类型名）。
func sqlTableColumnTypes(ctx context.Context, t *target, table string) (map[string]string, error) {
	schema, tbl := splitQualified(table)
	if schema == "" && t.typ != "risingwave" {
		schema = t.sql.DataSource().Database
	}
	var q string
	var args []any
	switch t.typ {
	case "risingwave":
		q = `SELECT column_name, data_type FROM information_schema.columns WHERE table_schema = current_schema() AND table_name = $1`
		args = []any{tbl}
		if schema != "" {
			q = `SELECT column_name, data_type FROM information_schema.columns WHERE table_schema = $1 AND table_name = $2`
			args = []any{schema, tbl}
		}
	case "clickhouse":
		q = `SELECT name, type FROM system.columns WHERE database = currentDatabase() AND table = ?`
		args = []any{tbl}
		if schema != "" {
			q = `SELECT name, type FROM system.columns WHERE database = ? AND table = ?`
			args = []any{schema, tbl}
		}
	default: // mysql / tidb / doris
		q = `SELECT COLUMN_NAME, DATA_TYPE FROM INFORMATION_SCHEMA.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = ?`
		args = []any{tbl}
		if schema != "" {
			q = `SELECT COLUMN_NAME, DATA_TYPE FROM INFORMATION_SCHEMA.COLUMNS WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ?`
			args = []any{schema, tbl}
		}
	}
	rows, err := t.sql.SQLDB().QueryContext(ctx, q, args...)
	if err != nil {
		return nil, fmt.Errorf("read columns on %s: %w", t.name, err)
	}
	defer rows.Close()
	have := map[string]string{}
	for rows.Next() {
		var name, dataType string
		if err := rows.Scan(&name, &dataType); err != nil {
			return nil, fmt.Errorf("read columns on %s: %w", t.name, err)
		}
		have[strings.ToLower(name)] = strings.ToLower(strings.TrimSpace(dataType))
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read columns on %s: %w", t.name, err)
	}
	if len(have) == 0 {
		return nil, fmt.Errorf("目标表 %s.%s 不存在", t.name, table)
	}
	return have, nil
}

type esField struct {
	Properties map[string]esField `json:"properties"`
}

// esIndexFields 读取 index mapping，返回字段路径集合（对象字段展开为 a.b，同时保留 a）。
func esIndexFields(ctx context.Context, t *target, index string) (map[string]struct{}, error) {
	if index == "" || strings.ContainsAny(index, "*,") {
		return nil, fmt.Errorf("目标索引 %s.%s 不存在", t.name, index)
	}
	c := t.es.ESClient()
	res, err := c.Indices.GetMapping(c.Indices.GetMapping.WithContext(ctx), c.Indices.GetMapping.WithIndex(index))
	if err != nil {
		return nil, fmt.Errorf("read mapping on %s: %w", t.name, err)
	}
	defer res.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(res.Body, 64<<20))
	if res.StatusCode == http.StatusNotFound {
		return nil, fmt.Errorf("目标索引 %s.%s 不存在", t.name, index)
	}
	if res.IsError() {
		return nil, fmt.Errorf("read mapping on %s: %s %s", t.name, res.Status(), strings.TrimSpace(string(body)))
	}
	var m map[string]struct {
		Mappings struct {
			Properties map[string]esField `json:"properties"`
		} `json:"mappings"`
	}
	if err := json.Unmarshal(body, &m); err != nil {
		return nil, fmt.Errorf("read mapping on %s: %w", t.name, err)
	}
	if len(m) != 1 {
		return nil, fmt.Errorf("read mapping on %s: %q matches %d indices", t.name, index, len(m))
	}
	have := map[string]struct{}{}
	var walk func(prefix string, props map[string]esField)
	walk = func(prefix string, props map[string]esField) {
		for name, f := range props {
			have[prefix+name] = struct{}{}
			if len(f.Properties) > 0 {
				walk(prefix+name+".", f.Properties)
			}
		}
	}
	for _, v := range m {
		walk("", v.Mappings.Properties)
	}
	return have, nil
}

// mongoTarget 返回库名与集合名：引擎配置了 database 时用之，否则要求 db.collection。
func mongoTarget(t *target, table string) (string, string, error) {
	if db := strings.TrimSpace(t.mongo.DataSource().Database); db != "" {
		return db, table, nil
	}
	db, coll := splitQualified(table)
	if db == "" {
		return "", "", fmt.Errorf("Mongo 引擎 %q 没有配置默认库，目标表请写成 库名.集合名", t.name)
	}
	return db, coll, nil
}

func mongoCheckCollection(ctx context.Context, t *target, table string) error {
	db, coll, err := mongoTarget(t, table)
	if err != nil {
		return err
	}
	names, err := t.mongo.MongoClient().Database(db).ListCollectionNames(ctx, bson.D{{Key: "name", Value: coll}})
	if err != nil {
		return fmt.Errorf("check collection on %s: %w", t.name, err)
	}
	if len(names) == 0 {
		return fmt.Errorf("目标集合 %s.%s 不存在", t.name, table)
	}
	return nil
}

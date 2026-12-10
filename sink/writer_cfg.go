package sink

import "datacenter/app"

// writerCfg 下游写出所需字段（投射结果行 → 目标引擎）。
type writerCfg struct {
	Name           string // 日志用：sink/downstream
	DstTable       string
	UniqueID       string
	KeyTemplate    string
	KeyType        string // 仅 redis/redis_cluster：string | hash | zset | list
	ZSetMode       string // 仅 redis zset：update | nx
	ListMode       string // 仅 redis list：rpush | lpush
	EnableDelete   bool
	AutoRandomCols []string          // TiDB AUTO_RANDOM 列；upsert 时忽略（unique_id 列除外）
	ColTypes       map[string]string // SQL 下游表列类型（小写列名 → 小写 data_type），用于写出值类型转换
}

func writerCfgFrom(sink app.SinkConfig, ds app.SinkDownstream) writerCfg {
	return writerCfg{
		Name:         sink.Name + "/" + ds.Name,
		DstTable:     ds.DstTable,
		UniqueID:     sink.UniqueID,
		KeyTemplate:  ds.KeyTemplate,
		KeyType:      ds.KeyType,
		ZSetMode:     ds.ZSetMode,
		ListMode:     ds.ListMode,
		EnableDelete: ds.EnableDelete,
	}
}

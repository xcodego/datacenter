package sink

import "datacenter/app"

// writerCfg 下游写出所需字段（投射结果行 → 目标引擎）。
type writerCfg struct {
	Name           string // 日志用：sink/downstream
	DstTable       string
	UniqueID       string
	KeyTemplate    string
	EnableDelete   bool
	AutoRandomCols []string // TiDB AUTO_RANDOM 列；upsert 时忽略（unique_id 列除外）
}

func writerCfgFrom(sink app.SinkConfig, ds app.SinkDownstream) writerCfg {
	return writerCfg{
		Name:         sink.Name + "/" + ds.Name,
		DstTable:     ds.DstTable,
		UniqueID:     sink.UniqueID,
		KeyTemplate:  ds.KeyTemplate,
		EnableDelete: ds.EnableDelete,
	}
}

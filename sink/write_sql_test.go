package sink

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestSQLValueForCol(t *testing.T) {
	// 无时区字符串写 RisingWave timestamptz：应补全时区偏移
	got := sqlValueForCol("2026-12-09 14:22:54", "risingwave", "timestamp with time zone")
	s, ok := got.(string)
	if !ok || !strings.HasPrefix(s, "2026-12-09 14:22:54") || len(s) <= len("2026-12-09 14:22:54") {
		t.Fatalf("timestamptz got %v, want offset suffix", got)
	}

	// RFC3339 写 MySQL/RW timestamp（无时区）：应去掉 T 和时区
	got2 := sqlValueForCol("2026-12-09T14:22:54+08:00", "mysql", "timestamp")
	if s2, ok := got2.(string); !ok || strings.Contains(s2, "T") || strings.Contains(s2, "Z") {
		t.Fatalf("timestamp got %v, want plain YYYY-MM-DD HH:MM:SS", got2)
	}

	// 日期类型
	gotDate := sqlValueForCol("2026-12-09 14:22:54", "risingwave", "date")
	if gotDate != "2026-12-09" {
		t.Fatalf("date got %v, want 2026-12-09", gotDate)
	}

	// 布尔类型：MySQL tinyint 0/1 -> PG/RW boolean
	if sqlValueForCol(json.Number("1"), "risingwave", "boolean") != true {
		t.Fatalf("boolean 1 -> want true")
	}
	if sqlValueForCol(json.Number("0"), "risingwave", "boolean") != false {
		t.Fatalf("boolean 0 -> want false")
	}

	// ClickHouse Nullable 包装
	if sqlValueForCol("1", "clickhouse", "Nullable(Bool)") != true {
		t.Fatalf("Nullable(Bool) '1' -> want true")
	}

	// RisingWave numeric 保留 json.Number 精度
	if gotNum := sqlValueForCol(json.Number("666.88"), "risingwave", "numeric"); gotNum != "666.88" {
		t.Fatalf("numeric got %#v, want \"666.88\"", gotNum)
	}

	// 字符串整数 -> bigint
	if gotInt := sqlValueForCol("3458764513820540969", "risingwave", "bigint"); gotInt != int64(3458764513820540969) {
		t.Fatalf("bigint got %#v, want int64", gotInt)
	}
}

package sink

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
)

// row 是 jsonsql 映射后的一行（含 _op 与业务列）。
type row map[string]any

func rowOp(r row) string {
	v, ok := r["_op"]
	if !ok || v == nil {
		return "c" // 创建时已要求首列为 _op；缺省仍按 insert 兜底
	}
	s := strings.ToLower(scalarString(v))
	if s == "" {
		return "c"
	}
	return s
}

// parseUniqueIDs 解析 unique_id 配置：单列 `id` 或多列 `a,b,c`（逗号分隔，忽略空白）。
func parseUniqueIDs(spec string) []string {
	var out []string
	for _, p := range strings.Split(spec, ",") {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

// uniqueKey 用 unique 列拼出去重/定位键；任一列缺失或空则返回 ""。
func uniqueKey(r row, ids []string) string {
	if len(ids) == 0 {
		return ""
	}
	parts := make([]string, len(ids))
	for i, id := range ids {
		v, ok := r[id]
		if !ok || v == nil {
			return ""
		}
		s := fmt.Sprint(v)
		if s == "" {
			return ""
		}
		parts[i] = s
	}
	return strings.Join(parts, "\x1e")
}

func isUniqueCol(col string, ids []string) bool {
	for _, id := range ids {
		if col == id {
			return true
		}
	}
	return false
}

// dedupeUpdates 对 _op=u 按 unique_id（可多列）批内去重，只保留最后一条；c/d 保持相对顺序。
func dedupeUpdates(rows []row, uniqueID string) []row {
	if len(rows) == 0 {
		return rows
	}
	ids := parseUniqueIDs(uniqueID)
	lastU := map[string]int{}
	for i, r := range rows {
		if rowOp(r) != "u" {
			continue
		}
		if id := uniqueKey(r, ids); id != "" {
			lastU[id] = i
		}
	}
	out := make([]row, 0, len(rows))
	for i, r := range rows {
		if rowOp(r) == "u" {
			id := uniqueKey(r, ids)
			if id != "" && lastU[id] != i {
				continue
			}
		}
		out = append(out, r)
	}
	return out
}

// prepareBatch 按 op 分桶，写出顺序 d → u → c 由调用方决定。
// 同一 unique 键批内只保留最后一次 c/u；其后若还有 d 则只删不写，保证 d 先执行时终态正确。
// enableDelete=false 时丢弃 d；u/d 必须带齐 unique_id。
func prepareBatch(rows []row, uniqueID string, enableDelete bool) (inserts, updates, deletes []row, err error) {
	ids := parseUniqueIDs(uniqueID)
	last := map[string]int{}
	for i, r := range rows {
		op := rowOp(r)
		switch op {
		case "c", "u", "d":
		default:
			return nil, nil, nil, fmt.Errorf("invalid _op %q", op)
		}
		if op == "d" && !enableDelete {
			continue
		}
		k := uniqueKey(r, ids)
		if k == "" {
			switch op {
			case "u":
				return nil, nil, nil, fmt.Errorf("update row missing unique_id %q", uniqueID)
			case "d":
				return nil, nil, nil, fmt.Errorf("delete row missing unique_id %q", uniqueID)
			}
			continue
		}
		last[k] = i
	}
	for i, r := range rows {
		op := rowOp(r)
		if op == "d" {
			if enableDelete {
				deletes = append(deletes, r)
			}
			continue
		}
		if k := uniqueKey(r, ids); k != "" && last[k] != i {
			continue
		}
		if op == "u" {
			updates = append(updates, r)
		} else {
			inserts = append(inserts, r)
		}
	}
	return inserts, updates, deletes, nil
}

// businessCols 返回除 _op 外的输出列。
func businessCols(cols []string) []string {
	out := make([]string, 0, len(cols))
	for _, c := range cols {
		if c != "_op" {
			out = append(out, c)
		}
	}
	return out
}

func scalarString(v any) string {
	if v == nil {
		return ""
	}
	switch x := v.(type) {
	case string:
		return x
	case json.Number:
		return x.String()
	default:
		b, err := json.Marshal(x)
		if err != nil {
			return fmt.Sprint(x)
		}
		s := string(b)
		if len(s) >= 2 && s[0] == '"' && s[len(s)-1] == '"' {
			return s[1 : len(s)-1]
		}
		return s
	}
}

// parseJSONRows 把 jsonsql 输出解析为行列表；数字保留为 json.Number，避免大整数丢精度。
func parseJSONRows(out []byte) ([]row, error) {
	out = bytes.TrimSpace(out)
	if len(out) == 0 || string(out) == "null" {
		return nil, nil
	}
	dec := json.NewDecoder(bytes.NewReader(out))
	dec.UseNumber()
	switch out[0] {
	case '{':
		var r row
		if err := dec.Decode(&r); err != nil {
			return nil, err
		}
		return []row{r}, nil
	case '[':
		var rows []row
		if err := dec.Decode(&rows); err != nil {
			return nil, err
		}
		return rows, nil
	}
	return nil, fmt.Errorf("jsonsql output must be object or array")
}

// maxWriteRows 单次提交下游的最大行数；batch_size 可更大，写出层按此切分。
const maxWriteRows = 1000

func chunkRows(rows []row, max int) [][]row {
	if len(rows) == 0 {
		return nil
	}
	if max <= 0 || len(rows) <= max {
		return [][]row{rows}
	}
	out := make([][]row, 0, (len(rows)+max-1)/max)
	for i := 0; i < len(rows); i += max {
		j := i + max
		if j > len(rows) {
			j = len(rows)
		}
		out = append(out, rows[i:j])
	}
	return out
}

// mergeUpsertRows 合并 u/c 行供 SQL upsert 一次写出（prepareBatch 已保证每个键至多一行）。
func mergeUpsertRows(updates, inserts []row) []row {
	all := make([]row, 0, len(updates)+len(inserts))
	all = append(all, updates...)
	return append(all, inserts...)
}

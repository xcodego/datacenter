package sink

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

// writeES 用 _bulk 写出：delete / update(doc_as_upsert) / index（有 _id 时幂等覆盖，否则自动 id）。
// date 字段按 index mapping 的 format 转成 ES 可解析的值再写。
func writeES(ctx context.Context, cfg writerCfg, t *target, cols []string, inserts, updates, deletes []row) error {
	uids := parseUniqueIDs(cfg.UniqueID)
	index := cfg.DstTable
	dateFmt, err := esDateFormatsCached(ctx, t, index)
	if err != nil {
		return err
	}
	var buf bytes.Buffer
	buf.Grow(len(inserts)*160 + len(updates)*192 + len(deletes)*96)
	encLine := func(meta, doc map[string]any) error {
		mb, err := json.Marshal(meta)
		if err != nil {
			return err
		}
		buf.Write(mb)
		buf.WriteByte('\n')
		if doc != nil {
			db, err := json.Marshal(doc)
			if err != nil {
				return err
			}
			buf.Write(db)
			buf.WriteByte('\n')
		}
		return nil
	}
	// _id 是 ES 元数据字段，不能出现在文档 body 中。
	bodyOf := func(r row, skipUnique bool) map[string]any {
		doc := map[string]any{}
		for _, c := range cols {
			if c == "_id" || (skipUnique && isUniqueCol(c, uids)) {
				continue
			}
			v := r[c]
			if fmtStr, ok := dateFmt[c]; ok {
				v = formatESDateValue(v, fmtStr)
			}
			doc[c] = v
		}
		return doc
	}
	for _, r := range deletes {
		id := esDocID(r, uids)
		if err := encLine(map[string]any{"delete": map[string]any{"_index": index, "_id": id}}, nil); err != nil {
			return err
		}
	}
	for _, r := range updates {
		id := esDocID(r, uids)
		if err := encLine(map[string]any{"update": map[string]any{"_index": index, "_id": id}},
			map[string]any{"doc": bodyOf(r, false), "doc_as_upsert": true}); err != nil {
			return err
		}
	}
	for _, r := range inserts {
		meta := map[string]any{"_index": index}
		if id := esDocID(r, uids); id != "" {
			meta["_id"] = id
		}
		if err := encLine(map[string]any{"index": meta}, bodyOf(r, false)); err != nil {
			return err
		}
	}
	if buf.Len() == 0 {
		return nil
	}
	c := t.es.ESClient()
	res, err := c.Bulk(bytes.NewReader(buf.Bytes()), c.Bulk.WithContext(ctx))
	if err != nil {
		return fmt.Errorf("sink es bulk on %s: %w", t.name, err)
	}
	defer res.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(res.Body, 16<<20))
	if res.IsError() {
		return fmt.Errorf("sink es bulk on %s: %s %s", t.name, res.Status(), bytes.TrimSpace(body))
	}
	var out struct {
		Errors bool `json:"errors"`
		Items  []map[string]struct {
			Status int             `json:"status"`
			Error  json.RawMessage `json:"error"`
		} `json:"items"`
	}
	_ = json.Unmarshal(body, &out)
	if !out.Errors {
		return nil
	}
	// delete 404 视为成功（文档本就不存在）；其余条目错误整块重试。
	for _, item := range out.Items {
		for op, r := range item {
			if len(r.Error) == 0 || (op == "delete" && r.Status == 404) {
				continue
			}
			return fmt.Errorf("sink es bulk on %s: %s item error: %s", t.name, op, truncate(string(r.Error), 512))
		}
	}
	return nil
}

// esDocID 单列用该列值；多列用 ':' 拼接。
func esDocID(r row, uids []string) string {
	if len(uids) == 0 {
		return ""
	}
	parts := make([]string, 0, len(uids))
	for _, id := range uids {
		v, ok := r[id]
		if !ok || v == nil {
			return ""
		}
		parts = append(parts, scalarString(v))
	}
	return strings.Join(parts, ":")
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "..."
}

type esDateFmtCacheEntry struct {
	formats map[string]string
	at      time.Time
}

var (
	esDateFmtMu    sync.Mutex
	esDateFmtCache = map[string]esDateFmtCacheEntry{}
)

const esDateFmtTTL = 30 * time.Second

func esDateFormatsCached(ctx context.Context, t *target, index string) (map[string]string, error) {
	key := t.name + "\x00" + index
	esDateFmtMu.Lock()
	if e, ok := esDateFmtCache[key]; ok && time.Since(e.at) < esDateFmtTTL {
		out := e.formats
		esDateFmtMu.Unlock()
		return out, nil
	}
	esDateFmtMu.Unlock()

	formats, err := esIndexDateFormats(ctx, t, index)
	if err != nil {
		return nil, err
	}
	esDateFmtMu.Lock()
	esDateFmtCache[key] = esDateFmtCacheEntry{formats: formats, at: time.Now()}
	esDateFmtMu.Unlock()
	return formats, nil
}

type esMappingField struct {
	Type       string                    `json:"type"`
	Format     string                    `json:"format"`
	Properties map[string]esMappingField `json:"properties"`
}

// esIndexDateFormats 返回 index 中 date 字段路径 -> format（空表示 ES 默认）。
func esIndexDateFormats(ctx context.Context, t *target, index string) (map[string]string, error) {
	if index == "" || strings.ContainsAny(index, "*,") {
		return nil, fmt.Errorf("index %s.%s doesn't exist", t.name, index)
	}
	c := t.es.ESClient()
	res, err := c.Indices.GetMapping(c.Indices.GetMapping.WithContext(ctx), c.Indices.GetMapping.WithIndex(index))
	if err != nil {
		return nil, fmt.Errorf("read mapping on %s: %w", t.name, err)
	}
	defer res.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(res.Body, 64<<20))
	if res.StatusCode == http.StatusNotFound {
		return nil, fmt.Errorf("index %s.%s doesn't exist", t.name, index)
	}
	if res.IsError() {
		return nil, fmt.Errorf("read mapping on %s: %s %s", t.name, res.Status(), strings.TrimSpace(string(body)))
	}
	var m map[string]struct {
		Mappings struct {
			Properties map[string]esMappingField `json:"properties"`
		} `json:"mappings"`
	}
	if err := json.Unmarshal(body, &m); err != nil {
		return nil, fmt.Errorf("read mapping on %s: %w", t.name, err)
	}
	if len(m) != 1 {
		return nil, fmt.Errorf("read mapping on %s: %q matches %d indices", t.name, index, len(m))
	}
	out := map[string]string{}
	var walk func(prefix string, props map[string]esMappingField)
	walk = func(prefix string, props map[string]esMappingField) {
		for name, f := range props {
			path := prefix + name
			if strings.EqualFold(f.Type, "date") {
				out[path] = strings.TrimSpace(f.Format)
			}
			if len(f.Properties) > 0 {
				walk(path+".", f.Properties)
			}
		}
	}
	for _, v := range m {
		walk("", v.Mappings.Properties)
	}
	return out, nil
}

// formatESDateValue 按 mapping format 把值转成 ES 可解析形式；非 date 字段原样返回。
func formatESDateValue(v any, format string) any {
	if v == nil {
		return nil
	}
	// format=="" 且能解析为时间时，仍按默认 strict_date_optional_time 写出，兼容未声明 format 的 date。
	// 调用方仅对 date 字段传入 format（可能为空）。
	tm, ok := parseFlexibleTime(v)
	if !ok {
		return v
	}
	patterns := splitESDateFormats(format)
	if len(patterns) == 0 {
		patterns = []string{"strict_date_optional_time"}
	}
	for _, p := range patterns {
		switch {
		case p == "epoch_millis":
			return tm.UnixMilli()
		case p == "epoch_second":
			return tm.Unix()
		case isStrictDateOptionalTime(p):
			return tm.UTC().Format("2006-01-02T15:04:05.000Z07:00")
		default:
			if layout, ok := esFormatToGoLayout(p); ok {
				return tm.Format(layout)
			}
		}
	}
	// 未识别的 format：退回 ISO，避免继续用 MySQL 空格格式踩坑。
	return tm.UTC().Format("2006-01-02T15:04:05")
}

func splitESDateFormats(format string) []string {
	format = strings.TrimSpace(format)
	if format == "" {
		return nil
	}
	parts := strings.Split(format, "||")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

func isStrictDateOptionalTime(p string) bool {
	p = strings.ToLower(p)
	return p == "strict_date_optional_time" ||
		p == "strict_date_optional_time_nanos" ||
		p == "date_optional_time"
}

// esFormatToGoLayout 把常见 ES Java 时间格式转成 Go layout；不支持则 ok=false。
func esFormatToGoLayout(p string) (string, bool) {
	p = strings.TrimSpace(p)
	if p == "" {
		return "", false
	}
	// 常见字面量 / 模式替换。顺序重要：先长 token。
	repl := []struct{ from, to string }{
		{"yyyy", "2006"},
		{"YYYY", "2006"},
		{"MM", "01"},
		{"dd", "02"},
		{"HH", "15"},
		{"mm", "04"},
		{"ss", "05"},
		{"SSS", "000"},
		{"XXX", "Z07:00"},
		{"XX", "Z0700"},
		{"ZZ", "Z0700"},
		{"'T'", "T"},
		{"'Z'", "Z"},
	}
	out := p
	for _, r := range repl {
		out = strings.ReplaceAll(out, r.from, r.to)
	}
	// 仍含未转换的字母则视为不支持（避免瞎 format）。
	for _, ch := range out {
		if (ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Y') {
			// Z 已用于时区
			if ch == 'Z' || ch == 'T' {
				continue
			}
			return "", false
		}
	}
	return out, true
}

func parseFlexibleTime(v any) (time.Time, bool) {
	switch x := v.(type) {
	case time.Time:
		return x, true
	case *time.Time:
		if x == nil {
			return time.Time{}, false
		}
		return *x, true
	case json.Number:
		s := x.String()
		if i, err := strconv.ParseInt(s, 10, 64); err == nil {
			return epochToTime(i), true
		}
		if f, err := strconv.ParseFloat(s, 64); err == nil {
			return epochToTime(int64(f)), true
		}
		return parseTimeString(s)
	case float64:
		return epochToTime(int64(x)), true
	case int64:
		return epochToTime(x), true
	case int:
		return epochToTime(int64(x)), true
	case string:
		return parseTimeString(x)
	default:
		return parseTimeString(scalarString(v))
	}
}

func epochToTime(n int64) time.Time {
	// 粗略区分秒 / 毫秒 / 微秒
	switch {
	case n >= 1e16 || n <= -1e16:
		return time.UnixMicro(n)
	case n >= 1e14 || n <= -1e14:
		return time.UnixMilli(n)
	default:
		return time.Unix(n, 0)
	}
}

func parseTimeString(s string) (time.Time, bool) {
	s = strings.TrimSpace(s)
	if s == "" || s == "null" {
		return time.Time{}, false
	}
	layouts := []string{
		"2006-01-02 15:04:05",
		"2006-01-02 15:04:05.000",
		"2006-01-02 15:04:05.000000",
		"2006-01-02 15:04:05Z07:00",
		"2006-01-02 15:04:05.000Z07:00",
		"2006-01-02 15:04:05.000000Z07:00",
		"2006-01-02T15:04:05",
		"2006-01-02T15:04:05Z07:00",
		"2006-01-02T15:04:05.000Z07:00",
		"2006-01-02T15:04:05.000000Z07:00",
		time.RFC3339,
		time.RFC3339Nano,
		"2006-01-02",
	}
	for _, layout := range layouts {
		if tm, err := time.ParseInLocation(layout, s, time.Local); err == nil {
			return tm, true
		}
	}
	// 纯数字当 epoch
	if i, err := strconv.ParseInt(s, 10, 64); err == nil {
		return epochToTime(i), true
	}
	return time.Time{}, false
}

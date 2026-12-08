package sink

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"strings"
)

// writeES 用 _bulk 写出：delete / update(doc_as_upsert) / index（有 _id 时幂等覆盖，否则自动 id）。
func writeES(ctx context.Context, cfg writerCfg, t *target, cols []string, inserts, updates, deletes []row) error {
	uids := parseUniqueIDs(cfg.UniqueID)
	index := cfg.DstTable
	var buf bytes.Buffer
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
			doc[c] = r[c]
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
	res, err := c.Bulk(bytes.NewReader(buf.Bytes()), c.Bulk.WithContext(ctx), c.Bulk.WithRefresh("true"))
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

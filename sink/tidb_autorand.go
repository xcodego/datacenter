package sink

import (
	"context"
	"database/sql"
	"fmt"
	"regexp"
	"strings"
)

// TiDB SHOW CREATE TABLE 列定义里的 AUTO_RANDOM（含 /*T![auto_rand] AUTO_RANDOM(n) */）。
var reTiDBAutoRandomCol = regexp.MustCompile("(?is)`([^`]+)`[^,]*?AUTO_RANDOM")

// isTiDBTarget 判断 SQL 目标是否为 TiDB（type=tidb，或 VERSION() 含 TiDB）。
func isTiDBTarget(ctx context.Context, t *target) bool {
	if t == nil || t.sql == nil {
		return false
	}
	if strings.EqualFold(t.typ, "tidb") {
		return true
	}
	if t.typ != "mysql" && t.typ != "tidb" {
		return false
	}
	var ver string
	if err := t.sql.SQLDB().QueryRowContext(ctx, "SELECT VERSION()").Scan(&ver); err != nil {
		return false
	}
	return strings.Contains(strings.ToUpper(ver), "TIDB")
}

// sqlTiDBAutoRandomColumns 返回表上 AUTO_RANDOM 列名（原样大小写，按 SHOW CREATE 出现顺序）。
// 非 TiDB 返回 nil, nil。
func sqlTiDBAutoRandomColumns(ctx context.Context, t *target, table string) ([]string, error) {
	if t == nil || t.sql == nil {
		return nil, nil
	}
	if !isTiDBTarget(ctx, t) {
		return nil, nil
	}
	q := "SHOW CREATE TABLE " + quoteTable(t.typ, table)
	var tblName, createSQL string
	if err := t.sql.SQLDB().QueryRowContext(ctx, q).Scan(&tblName, &createSQL); err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("table %s.%s doesn't exist", t.name, table)
		}
		return nil, fmt.Errorf("show create table on %s: %w", t.name, err)
	}
	return parseTiDBAutoRandomColumns(createSQL), nil
}

// parseTiDBAutoRandomColumns 从 SHOW CREATE TABLE 文本解析 AUTO_RANDOM 列。
func parseTiDBAutoRandomColumns(createSQL string) []string {
	start := strings.Index(createSQL, "(")
	end := strings.LastIndex(createSQL, ")")
	if start < 0 || end <= start {
		return nil
	}
	body := createSQL[start+1 : end]
	seen := map[string]struct{}{}
	var out []string
	for _, m := range reTiDBAutoRandomCol.FindAllStringSubmatch(body, -1) {
		name := m[1]
		key := strings.ToLower(name)
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		out = append(out, name)
	}
	return out
}

// filterUpsertColsSkipAutoRandom 从 upsert 列中去掉 AUTO_RANDOM 列。
// unique_id 中的 AUTO_RANDOM 列必须保留（否则无法按主键幂等），由调用方另行 SET allow_auto_random_explicit_insert。
func filterUpsertColsSkipAutoRandom(cols, autoRandom, uniqueIDs []string) (out []string, keepAutoRandomUnique bool) {
	auto := map[string]struct{}{}
	for _, c := range autoRandom {
		auto[strings.ToLower(c)] = struct{}{}
	}
	if len(auto) == 0 {
		return cols, false
	}
	uid := map[string]struct{}{}
	for _, c := range uniqueIDs {
		uid[strings.ToLower(c)] = struct{}{}
	}
	out = make([]string, 0, len(cols))
	for _, c := range cols {
		lc := strings.ToLower(c)
		if _, isAR := auto[lc]; isAR {
			if _, keep := uid[lc]; keep {
				out = append(out, c)
				keepAutoRandomUnique = true
			}
			continue
		}
		out = append(out, c)
	}
	return out, keepAutoRandomUnique
}

package engine

import "testing"

func TestIsReadSQLStmtWithTiDBAutoRandomComment(t *testing.T) {
	create := "CREATE TABLE `t` (\n" +
		"  `auto_id` bigint NOT NULL /*T![auto_rand] AUTO_RANDOM(5) */,\n" +
		"  PRIMARY KEY (`auto_id`)\n" +
		")"
	if isReadSQLStmt(create) {
		t.Fatal("CREATE with TiDB comment must be mutate")
	}
	sel := "/* leading */ SELECT 1"
	if !isReadSQLStmt(sel) {
		t.Fatal("SELECT after comment must be query")
	}
}

func TestStripSQLCommentsForClassKeepsString(t *testing.T) {
	got := stripSQLCommentsForClass(`SELECT '/* not comment */' -- x`)
	if !containsAll(got, "SELECT", "'/* not comment */'") {
		t.Fatalf("got %q", got)
	}
}

func containsAll(s string, parts ...string) bool {
	for _, p := range parts {
		if !containsStr(s, p) {
			return false
		}
	}
	return true
}

func containsStr(s, sub string) bool {
	return len(s) >= len(sub) && (s == sub || len(sub) == 0 || indexOf(s, sub) >= 0)
}

func indexOf(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}

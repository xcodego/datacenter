package sink

import (
	"encoding/json"
	"testing"
)

func TestPrepareBatchLastOpWins(t *testing.T) {
	rows := []row{
		{"_op": "c", "id": json.Number("1"), "v": "a"},
		{"_op": "u", "id": json.Number("1"), "v": "b"},
		{"_op": "c", "id": json.Number("2"), "v": "x"},
		{"_op": "d", "id": json.Number("2")},
		{"_op": "d", "id": json.Number("3")},
		{"_op": "c", "id": json.Number("3"), "v": "y"},
	}
	ins, upd, del, err := prepareBatch(rows, "id", true)
	if err != nil {
		t.Fatal(err)
	}
	if len(upd) != 1 || upd[0]["v"] != "b" {
		t.Fatalf("updates = %v", upd)
	}
	if len(ins) != 1 || ins[0]["v"] != "y" {
		t.Fatalf("inserts = %v", ins)
	}
	if len(del) != 2 {
		t.Fatalf("deletes = %v", del)
	}

	ins, _, del, err = prepareBatch(rows, "id", false)
	if err != nil {
		t.Fatal(err)
	}
	if len(del) != 0 || len(ins) != 2 {
		t.Fatalf("enable_delete=false: inserts=%v deletes=%v", ins, del)
	}

	if _, _, _, err := prepareBatch([]row{{"_op": "u"}}, "id", false); err == nil {
		t.Fatal("want error for update without unique_id")
	}
	if _, _, _, err := prepareBatch([]row{{"_op": "x", "id": 1}}, "id", false); err == nil {
		t.Fatal("want error for invalid _op")
	}
}

func TestParseJSONRowsKeepsBigInt(t *testing.T) {
	rows, err := parseJSONRows([]byte(`{"_op":"c","id":1234567890123456789}`))
	if err != nil {
		t.Fatal(err)
	}
	if got := sqlValue(rows[0]["id"]); got != int64(1234567890123456789) {
		t.Fatalf("id = %#v", got)
	}
}

func TestRenderKey(t *testing.T) {
	r := row{"id": json.Number("7"), "user": map[string]any{"name": "kent"}, "a.b": "dot"}
	if got := renderKey("u:{.id}:{.user.name}:{.a.b}:{table}", r); got != "u:7:kent:dot:{table}" {
		t.Fatalf("renderKey = %q", got)
	}
}

func TestCompileSQLRequiresOp(t *testing.T) {
	if _, _, err := compileSQL("SELECT id FROM t"); err == nil {
		t.Fatal("want error when first column is not _op")
	}
	if _, _, err := compileSQL("SELECT * FROM t"); err == nil {
		t.Fatal("want error for SELECT *")
	}
}

package sink

import (
	"reflect"
	"testing"
)

func TestParseTiDBAutoRandomColumns(t *testing.T) {
	create := "CREATE TABLE `cdc_test_user` (\n" +
		"  `id` bigint(20) NOT NULL /*T![auto_rand] AUTO_RANDOM(5) */,\n" +
		"  `name` varchar(64) NOT NULL,\n" +
		"  `balance` decimal(18,2) NOT NULL DEFAULT '0',\n" +
		"  PRIMARY KEY (`id`)\n" +
		") ENGINE=InnoDB /*T![auto_rand_base] AUTO_RANDOM_BASE=30001 */"
	got := parseTiDBAutoRandomColumns(create)
	want := []string{"id"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v want %v", got, want)
	}
}

func TestFilterUpsertColsSkipAutoRandom(t *testing.T) {
	cols := []string{"id", "name", "balance", "shard_id"}
	auto := []string{"id", "shard_id"}
	out, keep := filterUpsertColsSkipAutoRandom(cols, auto, []string{"id"})
	want := []string{"id", "name", "balance"}
	if !reflect.DeepEqual(out, want) {
		t.Fatalf("cols got %v want %v", out, want)
	}
	if !keep {
		t.Fatal("want keepAutoRandomUnique")
	}

	out, keep = filterUpsertColsSkipAutoRandom(cols, auto, []string{"name"})
	want = []string{"name", "balance"}
	if !reflect.DeepEqual(out, want) {
		t.Fatalf("cols got %v want %v", out, want)
	}
	if keep {
		t.Fatal("unique_id not auto_random")
	}
}

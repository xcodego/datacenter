package sink

import (
	"encoding/json"
	"testing"
	"time"
)

func TestFormatESDateValueMySQLSpace(t *testing.T) {
	v := formatESDateValue("2026-12-08 22:09:54", "yyyy-MM-dd HH:mm:ss||strict_date_optional_time||epoch_millis")
	if s, ok := v.(string); !ok || s != "2026-12-08 22:09:54" {
		t.Fatalf("want mysql space format, got %#v", v)
	}
}

func TestFormatESDateValueDefaultISO(t *testing.T) {
	v := formatESDateValue("2026-12-08 22:09:54", "")
	s, ok := v.(string)
	if !ok {
		t.Fatalf("want string, got %#v", v)
	}
	if _, err := time.Parse("2006-01-02T15:04:05.000Z07:00", s); err != nil {
		t.Fatalf("want ISO output, got %q err=%v", s, err)
	}
}

func TestFormatESDateValueEpochMillis(t *testing.T) {
	v := formatESDateValue("2026-12-08 22:09:54", "epoch_millis")
	n, ok := v.(int64)
	if !ok || n <= 0 {
		t.Fatalf("want epoch millis, got %#v", v)
	}
}

func TestFormatESDateValuePassthroughNonTime(t *testing.T) {
	v := formatESDateValue("alice", "yyyy-MM-dd HH:mm:ss")
	if v != "alice" {
		t.Fatalf("want passthrough, got %#v", v)
	}
}

func TestParseFlexibleTimeJSONNumber(t *testing.T) {
	tm, ok := parseFlexibleTime(json.Number("1733671794000"))
	if !ok {
		t.Fatal("parse failed")
	}
	if tm.Year() < 2020 {
		t.Fatalf("unexpected time %v", tm)
	}
}

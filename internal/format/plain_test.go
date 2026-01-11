package format

import (
	"testing"

	"pkt.systems/centaurx/schema"
)

func TestMarkLinesPreservesTruncateMarker(t *testing.T) {
	lines := []string{schema.TruncateMarker + "output truncated", "ok"}
	got := markLines(schema.CommandMarker, lines)
	if got[0] != schema.TruncateMarker+"output truncated" {
		t.Fatalf("expected truncate marker line preserved, got %q", got[0])
	}
	if got[1] != schema.CommandMarker+"ok" {
		t.Fatalf("expected command marker line, got %q", got[1])
	}
}

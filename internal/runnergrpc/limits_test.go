package runnergrpc

import (
	"strings"
	"testing"

	"pkt.systems/centaurx/schema"
)

func TestTruncateTextInline(t *testing.T) {
	payload := strings.Repeat("a", defaultMaxTextFieldSize+32)
	got := truncateTextInline("payload", payload, defaultMaxTextFieldSize)
	if len(got) > defaultMaxTextFieldSize {
		t.Fatalf("truncateTextInline length=%d, want <= %d", len(got), defaultMaxTextFieldSize)
	}
	if !strings.Contains(got, "truncated") {
		t.Fatalf("expected truncation notice, got %q", got[:64])
	}
}

func TestTruncateTextWithNotice(t *testing.T) {
	payload := strings.Repeat("b", defaultMaxTextFieldSize+16)
	text, notice, truncated := truncateTextWithNotice("item text", payload, defaultMaxTextFieldSize)
	if !truncated {
		t.Fatalf("expected truncation")
	}
	if notice == "" {
		t.Fatalf("expected notice")
	}
	if len(text) > defaultMaxTextFieldSize {
		t.Fatalf("truncated text length=%d, want <= %d", len(text), defaultMaxTextFieldSize)
	}
	combined := appendTruncationNotice(text, notice)
	if !strings.Contains(combined, schema.TruncateMarker) {
		t.Fatalf("expected truncate marker line")
	}
}

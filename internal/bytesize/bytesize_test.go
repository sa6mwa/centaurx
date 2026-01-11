package bytesize

import "testing"

func TestParseBytes(t *testing.T) {
	cases := []struct {
		input string
		want  int
	}{
		{"", 0},
		{"0", 0},
		{"1_000_000", 1000000},
		{"1MB", 1000000},
		{"1 MiB", 1024 * 1024},
		{"1MiB", 1024 * 1024},
		{"2.5GiB", 2*1024*1024*1024 + 512*1024*1024},
	}
	for _, tc := range cases {
		got, err := Parse(tc.input)
		if err != nil {
			t.Fatalf("Parse(%q) error: %v", tc.input, err)
		}
		if got != tc.want {
			t.Fatalf("Parse(%q)=%d, want %d", tc.input, got, tc.want)
		}
	}
}

func TestParseRejectsInvalid(t *testing.T) {
	if _, err := Parse("nope"); err == nil {
		t.Fatalf("expected error for invalid input")
	}
}

func TestFormatIEC(t *testing.T) {
	got := FormatIEC(32 * 1024 * 1024)
	if got == "" {
		t.Fatalf("expected formatted size")
	}
}

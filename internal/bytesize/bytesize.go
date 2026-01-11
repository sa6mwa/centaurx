package bytesize

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/dustin/go-humanize"
)

const (
	// DefaultGRPCMaxMessageSize is the default gRPC max message size in bytes.
	DefaultGRPCMaxMessageSize = 32 * 1024 * 1024
	// DefaultGRPCMaxTextFieldSize is the default max text field size in bytes.
	DefaultGRPCMaxTextFieldSize = 1 * 1024 * 1024
)

var numberUnitRe = regexp.MustCompile(`^([0-9]+(?:\.[0-9]+)?)([a-zA-Z]+)$`)

// FormatIEC renders a byte count using IEC units (KiB, MiB, GiB).
func FormatIEC(value int) string {
	if value <= 0 {
		return "0 B"
	}
	out := humanize.IBytes(uint64(value))
	return strings.Replace(out, ".0 ", " ", 1)
}

// Parse converts a human-readable byte size into a byte count.
//
// Supported inputs include:
//   - plain integers (e.g. 1000000 or 1_000_000)
//   - decimal or IEC units with or without a space (e.g. 1MB, 1 MiB, 1.5GiB)
func Parse(raw string) (int, error) {
	value := normalize(raw)
	if value == "" {
		return 0, nil
	}
	if isInteger(value) {
		parsed, err := strconv.ParseInt(value, 10, 64)
		if err != nil {
			return 0, fmt.Errorf("parse bytes %q: %w", raw, err)
		}
		if parsed < 0 {
			return 0, fmt.Errorf("parse bytes %q: negative values are not allowed", raw)
		}
		if parsed > int64(maxInt()) {
			return 0, fmt.Errorf("parse bytes %q: value too large", raw)
		}
		return int(parsed), nil
	}
	parsed, err := humanize.ParseBytes(value)
	if err != nil {
		return 0, fmt.Errorf("parse bytes %q: %w", raw, err)
	}
	if parsed > uint64(maxInt()) {
		return 0, fmt.Errorf("parse bytes %q: value too large", raw)
	}
	return int(parsed), nil
}

func normalize(raw string) string {
	value := strings.TrimSpace(raw)
	if value == "" {
		return ""
	}
	value = strings.ReplaceAll(value, "_", "")
	if matches := numberUnitRe.FindStringSubmatch(value); matches != nil {
		return matches[1] + " " + matches[2]
	}
	return value
}

func isInteger(value string) bool {
	for i := 0; i < len(value); i++ {
		if value[i] < '0' || value[i] > '9' {
			return false
		}
	}
	return value != ""
}

func maxInt() int {
	return int(^uint(0) >> 1)
}

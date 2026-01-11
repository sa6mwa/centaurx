package runnergrpc

import (
	"fmt"
	"unicode/utf8"

	"pkt.systems/centaurx/internal/bytesize"
	"pkt.systems/centaurx/schema"
)

const (
	defaultMaxGRPCMessageSize = bytesize.DefaultGRPCMaxMessageSize
	defaultMaxTextFieldSize   = bytesize.DefaultGRPCMaxTextFieldSize
)

func normalizeLimits(limits Limits) Limits {
	if limits.MaxMessageSize <= 0 {
		limits.MaxMessageSize = defaultMaxGRPCMessageSize
	}
	if limits.MaxTextFieldSize <= 0 {
		limits.MaxTextFieldSize = defaultMaxTextFieldSize
	}
	return limits
}

func normalizeClientConfig(cfg ClientConfig) ClientConfig {
	if cfg.MaxMessageSize <= 0 {
		cfg.MaxMessageSize = defaultMaxGRPCMessageSize
	}
	return cfg
}

func truncateTextInline(label, value string, limit int) string {
	limit = effectiveTextLimit(limit)
	if len(value) <= limit {
		return value
	}
	suffix := fmt.Sprintf(" [truncated: original=%d bytes, limit=%d bytes]", len(value), limit)
	limit -= len(suffix)
	if limit < 0 {
		limit = 0
	}
	ellipsis := ""
	if limit > 3 {
		limit -= 3
		ellipsis = "..."
	}
	truncated := truncateString(value, limit)
	return truncated + ellipsis + suffix
}

func truncateTextWithNotice(label, value string, limit int) (string, string, bool) {
	limit = effectiveTextLimit(limit)
	if len(value) <= limit {
		return value, "", false
	}
	ellipsis := ""
	if limit > 3 {
		limit -= 3
		ellipsis = "..."
	}
	truncated := truncateString(value, limit) + ellipsis
	notice := fmt.Sprintf("%s truncated: original=%d bytes, limit=%d bytes", label, len(value), limit)
	return truncated, notice, true
}

func truncateBytes(value []byte, limit int) []byte {
	limit = effectiveTextLimit(limit)
	if len(value) <= limit {
		return value
	}
	return value[:limit]
}

func appendTruncationNotice(value, notice string) string {
	if notice == "" {
		return value
	}
	line := schema.TruncateMarker + notice
	if value == "" {
		return line
	}
	return value + "\n" + line
}

func truncateString(value string, limit int) string {
	if limit <= 0 {
		return ""
	}
	if len(value) <= limit {
		return value
	}
	truncated := value[:limit]
	for len(truncated) > 0 && !utf8.ValidString(truncated) {
		truncated = truncated[:len(truncated)-1]
	}
	return truncated
}

func effectiveTextLimit(limit int) int {
	if limit <= 0 {
		return defaultMaxTextFieldSize
	}
	return limit
}

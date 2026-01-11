package main

import (
	"fmt"
	"strings"

	"pkt.systems/centaurx/internal/bytesize"
)

type grpcLimits struct {
	maxMessageSize   int
	maxTextFieldSize int
}

func resolveGRPCLimits(prefix, maxMessageRaw, maxTextRaw string) (grpcLimits, error) {
	name := strings.TrimSuffix(prefix, ".")
	if name != "" {
		name += "."
	}
	maxMessage, err := parseSizeField(name+"max_message_size", maxMessageRaw, bytesize.DefaultGRPCMaxMessageSize)
	if err != nil {
		return grpcLimits{}, err
	}
	maxText, err := parseSizeField(name+"max_text_field_size", maxTextRaw, bytesize.DefaultGRPCMaxTextFieldSize)
	if err != nil {
		return grpcLimits{}, err
	}
	return grpcLimits{maxMessageSize: maxMessage, maxTextFieldSize: maxText}, nil
}

func parseSizeField(name, raw string, defaultValue int) (int, error) {
	if strings.TrimSpace(raw) == "" {
		return defaultValue, nil
	}
	parsed, err := bytesize.Parse(raw)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", name, err)
	}
	if parsed <= 0 {
		return 0, fmt.Errorf("%s must be greater than zero", name)
	}
	return parsed, nil
}

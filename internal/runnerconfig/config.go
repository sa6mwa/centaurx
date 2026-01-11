package runnerconfig

import (
	"fmt"
	"os"
	"strings"

	"gopkg.in/yaml.v3"

	"pkt.systems/centaurx/internal/bytesize"
)

// Config defines the runner-only configuration file.
type Config struct {
	SocketPath               string            `yaml:"socket_path"`
	Binary                   string            `yaml:"binary"`
	Args                     []string          `yaml:"args"`
	Env                      map[string]string `yaml:"env"`
	ExecNice                 int               `yaml:"exec_nice"`
	CommandNice              int               `yaml:"command_nice"`
	KeepaliveIntervalSeconds int               `yaml:"keepalive_interval_seconds"`
	KeepaliveMisses          int               `yaml:"keepalive_misses"`
	GRPCLimits               GRPCLimits        `yaml:"grpc_limits"`
}

// GRPCLimits configures gRPC payload and field size limits.
type GRPCLimits struct {
	MaxMessageSize   string `yaml:"max_message_size"`
	MaxTextFieldSize string `yaml:"max_text_field_size"`
}

// Load parses a runner-only config file.
func Load(path string) (Config, error) {
	if strings.TrimSpace(path) == "" {
		return Config{}, fmt.Errorf("config path is required")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return Config{}, err
	}
	cfg := Config{}
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return Config{}, err
	}
	cfg.SocketPath = expandEnv(cfg.SocketPath)
	cfg.Binary = expandEnv(cfg.Binary)
	if strings.TrimSpace(cfg.SocketPath) == "" {
		return Config{}, fmt.Errorf("socket_path is required")
	}
	if strings.TrimSpace(cfg.Binary) == "" {
		cfg.Binary = "codex"
	}
	if cfg.KeepaliveIntervalSeconds == 0 {
		cfg.KeepaliveIntervalSeconds = 10
	}
	if cfg.KeepaliveMisses == 0 {
		cfg.KeepaliveMisses = 3
	}
	if cfg.ExecNice == 0 {
		cfg.ExecNice = 10
	}
	if cfg.CommandNice == 0 {
		cfg.CommandNice = 5
	}
	if strings.TrimSpace(cfg.GRPCLimits.MaxMessageSize) == "" {
		cfg.GRPCLimits.MaxMessageSize = bytesize.FormatIEC(bytesize.DefaultGRPCMaxMessageSize)
	}
	if strings.TrimSpace(cfg.GRPCLimits.MaxTextFieldSize) == "" {
		cfg.GRPCLimits.MaxTextFieldSize = bytesize.FormatIEC(bytesize.DefaultGRPCMaxTextFieldSize)
	}
	return cfg, nil
}

func expandEnv(value string) string {
	if value == "" {
		return value
	}
	return os.Expand(value, func(key string) string {
		if key == "" {
			return ""
		}
		if val, ok := os.LookupEnv(key); ok {
			return val
		}
		switch key {
		case "UID":
			return fmt.Sprintf("%d", os.Getuid())
		case "GID":
			return fmt.Sprintf("%d", os.Getgid())
		}
		return "$" + key
	})
}

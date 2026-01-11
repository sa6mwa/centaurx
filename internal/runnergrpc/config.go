package runnergrpc

import "time"

// Limits configures gRPC payload and field size limits.
type Limits struct {
	MaxMessageSize   int
	MaxTextFieldSize int
}

// ClientConfig controls gRPC client setup.
type ClientConfig struct {
	MaxMessageSize int
}

// Config controls the runner gRPC server/client setup.
type Config struct {
	SocketPath        string
	KeepaliveInterval time.Duration
	KeepaliveMisses   int
	CommandNice       int
	Limits            Limits
}

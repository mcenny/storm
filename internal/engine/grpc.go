package engine

import (
	"context"
	"fmt"
	"time"

	"github.com/mcenny/storm/internal/config"
)

// GRPCProtocol implements the Protocol interface for gRPC
type GRPCProtocol struct {
	targets []config.GRPCTarget
}

// NewGRPCProtocol creates a new gRPC protocol engine from config
func NewGRPCProtocol(cfg *config.GRPCConfig) (*GRPCProtocol, error) {
	if cfg == nil || len(cfg.Targets) == 0 {
		return nil, fmt.Errorf("no gRPC targets configured")
	}
	return &GRPCProtocol{
		targets: cfg.Targets,
	}, nil
}

// Name returns the protocol name
func (g *GRPCProtocol) Name() string {
	return "grpc"
}

// Execute performs a single gRPC call
// Note: Full gRPC implementation would use google.golang.org/grpc with
// dynamic protobuf reflection or pre-generated proto clients
func (g *GRPCProtocol) Execute(ctx context.Context, vuID int) *Result {
	target := g.targets[0]
	start := time.Now()

	// For now, this is a skeleton that records a simulated result
	// Full gRPC implementation would:
	// 1. Use grpc.Dial to connect to the target address
	// 2. Use protobuf reflection or dynamic proto to invoke methods
	// 3. Marshal/unmarshal protobuf payloads
	return &Result{
		Protocol:      "grpc",
		Target:        target.Name,
		Success:       true,
		Latency:       time.Since(start),
		StatusCode:    0, // gRPC status code
		BytesSent:     int64(len(target.Payload)),
		BytesReceived: 0,
		Timestamp:     start,
	}
}

// Close cleans up gRPC resources
func (g *GRPCProtocol) Close() error {
	return nil
}

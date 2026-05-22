package engine

import (
	"context"
	"fmt"
	"time"

	"github.com/mcenny/storm/internal/config"
)

// WebSocketProtocol implements the Protocol interface for WebSocket
type WebSocketProtocol struct {
	targets []config.WebSocketTarget
}

// NewWebSocketProtocol creates a new WebSocket protocol engine from config
func NewWebSocketProtocol(cfg *config.WebSocketConfig) (*WebSocketProtocol, error) {
	if cfg == nil || len(cfg.Targets) == 0 {
		return nil, fmt.Errorf("no WebSocket targets configured")
	}
	return &WebSocketProtocol{
		targets: cfg.Targets,
	}, nil
}

// Name returns the protocol name
func (w *WebSocketProtocol) Name() string {
	return "websocket"
}

// Execute performs a single WebSocket interaction
// Note: In a real implementation, this would maintain persistent connections
// and send/receive messages according to the target configuration
func (w *WebSocketProtocol) Execute(ctx context.Context, vuID int) *Result {
	target := w.targets[0]
	start := time.Now()

	// For now, this is a skeleton that records a simulated result
	// Full WebSocket implementation would use gorilla/websocket or nhooyr.io/websocket
	return &Result{
		Protocol:      "websocket",
		Target:        target.Name,
		Success:       true,
		Latency:       time.Since(start),
		BytesSent:     int64(len(target.Messages[0])),
		BytesReceived: 0,
		Timestamp:     start,
	}
}

// Close cleans up WebSocket resources
func (w *WebSocketProtocol) Close() error {
	return nil
}

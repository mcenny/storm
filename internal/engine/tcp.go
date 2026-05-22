package engine

import (
	"context"
	"fmt"
	"net"
	"time"

	"github.com/mcenny/storm/internal/config"
)

// TCPProtocol implements the Protocol interface for raw TCP
type TCPProtocol struct {
	targets []config.TCPTarget
}

// NewTCPProtocol creates a new TCP protocol engine from config
func NewTCPProtocol(cfg *config.TCPConfig) (*TCPProtocol, error) {
	if cfg == nil || len(cfg.Targets) == 0 {
		return nil, fmt.Errorf("no TCP targets configured")
	}
	return &TCPProtocol{
		targets: cfg.Targets,
	}, nil
}

// Name returns the protocol name
func (t *TCPProtocol) Name() string {
	return "tcp"
}

// Execute performs a single TCP request
func (t *TCPProtocol) Execute(ctx context.Context, vuID int) *Result {
	target := t.targets[0]
	start := time.Now()

	timeout := target.Timeout.Duration
	if timeout == 0 {
		timeout = 10 * time.Second
	}

	dialer := net.Dialer{Timeout: timeout}
	conn, err := dialer.DialContext(ctx, "tcp", target.Address)
	if err != nil {
		return &Result{
			Protocol:  "tcp",
			Target:    target.Name,
			Success:   false,
			Latency:   time.Since(start),
			Error:     fmt.Sprintf("dial failed: %v", err),
			Timestamp: start,
		}
	}
	defer conn.Close()

	// Send data
	data := target.Data
	bytesSent, err := conn.Write([]byte(data))
	if err != nil {
		return &Result{
			Protocol:  "tcp",
			Target:    target.Name,
			Success:   false,
			Latency:   time.Since(start),
			BytesSent: int64(bytesSent),
			Error:     fmt.Sprintf("write failed: %v", err),
			Timestamp: start,
		}
	}

	// Read response (up to 64KB)
	buf := make([]byte, 65536)
	conn.SetReadDeadline(time.Now().Add(timeout))
	bytesRead, err := conn.Read(buf)
	if err != nil {
		return &Result{
			Protocol:      "tcp",
			Target:        target.Name,
			Success:       false,
			Latency:       time.Since(start),
			BytesSent:     int64(bytesSent),
			BytesReceived: int64(bytesRead),
			Error:         fmt.Sprintf("read failed: %v", err),
			Timestamp:     start,
		}
	}

	return &Result{
		Protocol:      "tcp",
		Target:        target.Name,
		Success:       true,
		Latency:       time.Since(start),
		BytesSent:     int64(bytesSent),
		BytesReceived: int64(bytesRead),
		Timestamp:     start,
	}
}

// Close cleans up TCP resources
func (t *TCPProtocol) Close() error {
	return nil
}

package engine

import (
	"context"
	"time"
)

// Protocol defines the interface for executing requests against a target
type Protocol interface {
	// Name returns the protocol name
	Name() string

	// Execute performs a single request and returns the result
	Execute(ctx context.Context, vuID int) *Result

	// Close cleans up any resources
	Close() error
}

// Result holds the outcome of a single request
type Result struct {
	// Protocol type
	Protocol string `json:"protocol"`

	// Target name
	Target string `json:"target"`

	// Success indicates whether the request completed without errors
	Success bool `json:"success"`

	// Latency is the duration of the request
	Latency time.Duration `json:"latency_ms"`

	// StatusCode for HTTP/gRPC responses
	StatusCode int `json:"status_code,omitempty"`

	// BytesSent is the number of bytes sent
	BytesSent int64 `json:"bytes_sent,omitempty"`

	// BytesReceived is the number of bytes received
	BytesReceived int64 `json:"bytes_received,omitempty"`

	// Error contains the error message if the request failed
	Error string `json:"error,omitempty"`

	// Timestamp when the request was made
	Timestamp time.Time `json:"timestamp"`
}

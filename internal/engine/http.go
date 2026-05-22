package engine

import (
	"context"
	"crypto/tls"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/mcenny/storm/internal/config"
)

// HTTPProtocol implements the Protocol interface for HTTP/HTTPS
type HTTPProtocol struct {
	targets []config.HTTPTarget
	client  *http.Client
}

// NewHTTPProtocol creates a new HTTP protocol engine from config
func NewHTTPProtocol(cfg *config.HTTPConfig, global *config.GlobalConfig) (*HTTPProtocol, error) {
	if cfg == nil || len(cfg.Targets) == 0 {
		return nil, fmt.Errorf("no HTTP targets configured")
	}

	transport := &http.Transport{
		TLSClientConfig: &tls.Config{
			InsecureSkipVerify: false,
		},
		MaxIdleConns:        1000,
		MaxIdleConnsPerHost: 100,
		IdleConnTimeout:     90 * time.Second,
		DisableCompression:  false,
	}

	// Configure proxy if set
	if global.ProxyURL != "" {
		proxyURL, err := url.Parse(global.ProxyURL)
		if err != nil {
			return nil, fmt.Errorf("invalid proxy URL: %w", err)
		}
		transport.Proxy = http.ProxyURL(proxyURL)
	}

	timeout := global.RequestTimeout.Duration
	if timeout == 0 {
		timeout = 30 * time.Second
	}

	return &HTTPProtocol{
		targets: cfg.Targets,
		client: &http.Client{
			Transport: transport,
			Timeout:   timeout,
			CheckRedirect: func(req *http.Request, via []*http.Request) error {
				if len(via) >= 10 {
					return fmt.Errorf("too many redirects")
				}
				return nil
			},
		},
	}, nil
}

// Name returns the protocol name
func (h *HTTPProtocol) Name() string {
	return "http"
}

// Execute performs a single HTTP request
func (h *HTTPProtocol) Execute(ctx context.Context, vuID int) *Result {
	target := selectWeightedTarget(h.targets)

	start := time.Now()

	body := target.Body
	var bodyReader io.Reader
	if body != "" {
		bodyReader = strings.NewReader(body)
	}

	req, err := http.NewRequestWithContext(ctx, target.Method, target.URL, bodyReader)
	if err != nil {
		return &Result{
			Protocol:  "http",
			Target:    target.Name,
			Success:   false,
			Latency:   time.Since(start),
			Error:     fmt.Sprintf("creating request: %v", err),
			Timestamp: start,
		}
	}

	// Set headers
	for k, v := range target.Headers {
		req.Header.Set(k, v)
	}
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}

	// Set user agent
	if req.Header.Get("User-Agent") == "" {
		req.Header.Set("User-Agent", "storm/1.0")
	}

	var bytesSent int64
	if req.Body != nil {
		bytesSent = int64(len(body))
	}

	resp, err := h.client.Do(req)
	if err != nil {
		return &Result{
			Protocol:  "http",
			Target:    target.Name,
			Success:   false,
			Latency:   time.Since(start),
			BytesSent: bytesSent,
			Error:     fmt.Sprintf("request failed: %v", err),
			Timestamp: start,
		}
	}
	defer resp.Body.Close()

	// Read response body (up to 1MB)
	bodyBytes, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	bytesReceived := int64(len(bodyBytes))

	success := resp.StatusCode >= 200 && resp.StatusCode < 500

	return &Result{
		Protocol:      "http",
		Target:        target.Name,
		Success:       success,
		Latency:       time.Since(start),
		StatusCode:    resp.StatusCode,
		BytesSent:     bytesSent,
		BytesReceived: bytesReceived,
		Timestamp:     start,
	}
}

// Close cleans up HTTP client resources
func (h *HTTPProtocol) Close() error {
	h.client.CloseIdleConnections()
	return nil
}

// selectWeightedTarget picks a target based on weighted random selection
func selectWeightedTarget[T any](targets []T) T {
	// For now, just round-robin / sequential selection
	// In a full implementation, this would use weighted random selection
	return targets[0]
}

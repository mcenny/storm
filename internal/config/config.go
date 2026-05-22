package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

// DefaultConfig returns a Config with sensible defaults
func DefaultConfig() *Config {
	return &Config{
		Name: "load-test",
		Global: GlobalConfig{
			RequestTimeout:     Duration{Duration: 30 * 1000}, // 30s
			RetryCount:         0,
			LatencyPercentiles: []float64{50, 75, 90, 95, 99},
			Phases: []Phase{
				{
					Duration:  Duration{Duration: 30 * 1000}, // 30s
					TargetVUs: 10,
				},
			},
		},
	}
}

// LoadConfig reads and parses a YAML or JSON config file
func LoadConfig(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading config file: %w", err)
	}

	cfg := DefaultConfig()
	ext := filepath.Ext(path)

	switch ext {
	case ".yaml", ".yml":
		if err := yaml.Unmarshal(data, cfg); err != nil {
			return nil, fmt.Errorf("parsing YAML config: %w", err)
		}
	case ".json":
		if err := json.Unmarshal(data, cfg); err != nil {
			return nil, fmt.Errorf("parsing JSON config: %w", err)
		}
	default:
		return nil, fmt.Errorf("unsupported config format: %s (use .yaml, .yml, or .json)", ext)
	}

	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("invalid config: %w", err)
	}

	return cfg, nil
}

// Validate checks the configuration for common errors
func (c *Config) Validate() error {
	if len(c.Global.Phases) == 0 {
		return fmt.Errorf("at least one phase is required")
	}

	for i, p := range c.Global.Phases {
		if p.Duration.Duration <= 0 {
			return fmt.Errorf("phase %d: duration must be positive", i)
		}
		switch p.Type() {
		case PhaseTypeVUs:
			if p.TargetVUs <= 0 {
				return fmt.Errorf("phase %d: target_vus must be positive", i)
			}
		case PhaseTypeRPS:
			if p.TargetRPS <= 0 {
				return fmt.Errorf("phase %d: target_rps must be positive", i)
			}
		}
	}

	// Check that at least one protocol target is configured
	hasTarget := false
	if c.HTTP != nil && len(c.HTTP.Targets) > 0 {
		hasTarget = true
		for _, t := range c.HTTP.Targets {
			if t.URL == "" {
				return fmt.Errorf("HTTP target %q: URL is required", t.Name)
			}
		}
	}
	if c.WebSocket != nil && len(c.WebSocket.Targets) > 0 {
		hasTarget = true
		for _, t := range c.WebSocket.Targets {
			if t.URL == "" {
				return fmt.Errorf("WebSocket target %q: URL is required", t.Name)
			}
		}
	}
	if c.TCP != nil && len(c.TCP.Targets) > 0 {
		hasTarget = true
		for _, t := range c.TCP.Targets {
			if t.Address == "" {
				return fmt.Errorf("TCP target %q: address is required", t.Name)
			}
		}
	}
	if c.GRPC != nil && len(c.GRPC.Targets) > 0 {
		hasTarget = true
		for _, t := range c.GRPC.Targets {
			if t.Address == "" {
				return fmt.Errorf("gRPC target %q: address is required", t.Name)
			}
		}
	}

	if !hasTarget {
		return fmt.Errorf("at least one protocol target (HTTP, WebSocket, TCP, or gRPC) must be configured")
	}

	return nil
}

package config

import (
	"encoding/json"
	"time"
)

// Config represents the full load test configuration
type Config struct {
	// Test metadata
	Name        string            `yaml:"name" json:"name"`
	Description string            `yaml:"description,omitempty" json:"description,omitempty"`
	Tags        map[string]string `yaml:"tags,omitempty" json:"tags,omitempty"`

	// Global settings
	Global GlobalConfig `yaml:"global" json:"global"`

	// Protocol-specific configurations
	HTTP       *HTTPConfig       `yaml:"http,omitempty" json:"http,omitempty"`
	WebSocket  *WebSocketConfig  `yaml:"websocket,omitempty" json:"websocket,omitempty"`
	TCP        *TCPConfig        `yaml:"tcp,omitempty" json:"tcp,omitempty"`
	GRPC       *GRPCConfig       `yaml:"grpc,omitempty" json:"grpc,omitempty"`
}

// GlobalConfig holds settings common to all protocols
type GlobalConfig struct {
	// Virtual users and phases
	Phases []Phase `yaml:"phases" json:"phases"`

	// Timeouts
	RequestTimeout Duration `yaml:"request_timeout,omitempty" json:"request_timeout,omitempty"`

	// Retry configuration
	RetryCount   int      `yaml:"retry_count,omitempty" json:"retry_count,omitempty"`
	RetryDelay   Duration `yaml:"retry_delay,omitempty" json:"retry_delay,omitempty"`

	// Proxy settings
	ProxyURL string `yaml:"proxy_url,omitempty" json:"proxy_url,omitempty"`

	// Metrics
	LatencyPercentiles []float64 `yaml:"latency_percentiles,omitempty" json:"latency_percentiles,omitempty"`
}

// PhaseType indicates the load model for a phase
type PhaseType string

const (
	PhaseTypeVUs PhaseType = "vu"   // Concurrent virtual users
	PhaseTypeRPS PhaseType = "rps"  // Requests per second
)

// Phase defines a stage of the load test
type Phase struct {
	// Duration of this phase
	Duration Duration `yaml:"duration" json:"duration"`

	// VU-based mode: target number of concurrent virtual users
	TargetVUs int `yaml:"target_vus,omitempty" json:"target_vus,omitempty"`
	RampUpSeconds int `yaml:"ramp_up_seconds,omitempty" json:"ramp_up_seconds,omitempty"`

	// RPS-based mode: target requests per second
	TargetRPS int `yaml:"target_rps,omitempty" json:"target_rps,omitempty"`
	RPSRampUpSeconds int `yaml:"rps_ramp_up_seconds,omitempty" json:"rps_ramp_up_seconds,omitempty"`

	// Max workers limits the goroutine pool for RPS mode (default: same as target RPS)
	MaxWorkers int `yaml:"max_workers,omitempty" json:"max_workers,omitempty"`
}

// Type returns whether this phase is VU-based or RPS-based
func (p Phase) Type() PhaseType {
	if p.TargetRPS > 0 {
		return PhaseTypeRPS
	}
	return PhaseTypeVUs
}

// HTTPConfig configures HTTP load testing
type HTTPConfig struct {
	Targets []HTTPTarget `yaml:"targets" json:"targets"`
}

// HTTPTarget defines an HTTP endpoint to test
type HTTPTarget struct {
	Name           string            `yaml:"name" json:"name"`
	Method         string            `yaml:"method" json:"method"`
	URL            string            `yaml:"url" json:"url"`
	Headers        map[string]string `yaml:"headers,omitempty" json:"headers,omitempty"`
	Body           string            `yaml:"body,omitempty" json:"body,omitempty"`
	BodyFromFile   string            `yaml:"body_from_file,omitempty" json:"body_from_file,omitempty"`
	Weight         int               `yaml:"weight,omitempty" json:"weight,omitempty"`
	Timeout        Duration          `yaml:"timeout,omitempty" json:"timeout,omitempty"`
	KeepAlive      bool              `yaml:"keep_alive,omitempty" json:"keep_alive,omitempty"`
	FollowRedirects bool             `yaml:"follow_redirects,omitempty" json:"follow_redirects,omitempty"`
}

// WebSocketConfig configures WebSocket load testing
type WebSocketConfig struct {
	Targets []WebSocketTarget `yaml:"targets" json:"targets"`
}

// WebSocketTarget defines a WebSocket endpoint to test
type WebSocketTarget struct {
	Name       string            `yaml:"name" json:"name"`
	URL        string            `yaml:"url" json:"url"`
	Headers    map[string]string `yaml:"headers,omitempty" json:"headers,omitempty"`
	Messages   []string          `yaml:"messages" json:"messages"`
	Weight     int               `yaml:"weight,omitempty" json:"weight,omitempty"`
	Timeout    Duration          `yaml:"timeout,omitempty" json:"timeout,omitempty"`
}

// TCPConfig configures TCP load testing
type TCPConfig struct {
	Targets []TCPTarget `yaml:"targets" json:"targets"`
}

// TCPTarget defines a TCP endpoint to test
type TCPTarget struct {
	Name      string `yaml:"name" json:"name"`
	Address   string `yaml:"address" json:"address"`
	Data      string `yaml:"data" json:"data"`
	DataFromFile string `yaml:"data_from_file,omitempty" json:"data_from_file,omitempty"`
	Weight    int    `yaml:"weight,omitempty" json:"weight,omitempty"`
	Timeout   Duration `yaml:"timeout,omitempty" json:"timeout,omitempty"`
}

// GRPCConfig configures gRPC load testing
type GRPCConfig struct {
	Targets []GRPCTarget `yaml:"targets" json:"targets"`
}

// GRPCTarget defines a gRPC endpoint to test
type GRPCTarget struct {
	Name       string            `yaml:"name" json:"name"`
	Address    string            `yaml:"address" json:"address"`
	Service    string            `yaml:"service" json:"service"`
	Method     string            `yaml:"method" json:"method"`
	ProtoFile  string            `yaml:"proto_file,omitempty" json:"proto_file,omitempty"`
	ProtoData  string            `yaml:"proto_data,omitempty" json:"proto_data,omitempty"`
	Metadata   map[string]string `yaml:"metadata,omitempty" json:"metadata,omitempty"`
	Payload    string            `yaml:"payload" json:"payload"`
	Weight     int               `yaml:"weight,omitempty" json:"weight,omitempty"`
	Timeout    Duration          `yaml:"timeout,omitempty" json:"timeout,omitempty"`
}

// Duration is a wrapper for time.Duration that supports YAML/JSON parsing
type Duration struct {
	time.Duration
}

func (d *Duration) UnmarshalYAML(unmarshal func(interface{}) error) error {
	var s string
	if err := unmarshal(&s); err != nil {
		return err
	}
	parsed, err := time.ParseDuration(s)
	if err != nil {
		return err
	}
	d.Duration = parsed
	return nil
}

func (d *Duration) UnmarshalJSON(data []byte) error {
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		// Try raw number (seconds)
		var secs float64
		if err2 := json.Unmarshal(data, &secs); err2 != nil {
			return err
		}
		d.Duration = time.Duration(secs * float64(time.Second))
		return nil
	}
	parsed, err := time.ParseDuration(s)
	if err != nil {
		return err
	}
	d.Duration = parsed
	return nil
}

func (d Duration) MarshalYAML() (interface{}, error) {
	return d.String(), nil
}

func (d Duration) MarshalJSON() ([]byte, error) {
	return json.Marshal(d.String())
}

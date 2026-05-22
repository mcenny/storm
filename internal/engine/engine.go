package engine

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/mcenny/storm/internal/config"
)

// Engine is the main orchestrator for load tests
type Engine struct {
	cfg     *config.Config
	metrics *MetricsStore
}

// New creates a new engine from a configuration
func New(cfg *config.Config) *Engine {
	return &Engine{
		cfg:     cfg,
		metrics: NewMetricsStore(cfg.Global.LatencyPercentiles),
	}
}

// Run executes the load test and returns aggregated metrics
func (e *Engine) Run(ctx context.Context) (*AggregatedMetrics, error) {
	// Create a cancellable context
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	// Handle OS signals for graceful shutdown
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		sig := <-sigCh
		log.Printf("Received signal %v, shutting down gracefully...", sig)
		cancel()
	}()

	// Initialize protocols
	protocols, err := e.initProtocols()
	if err != nil {
		return nil, fmt.Errorf("initializing protocols: %w", err)
	}

	// Clean up protocols on exit
	defer func() {
		for name, proto := range protocols {
			if err := proto.Close(); err != nil {
				log.Printf("Error closing protocol %s: %v", name, err)
			}
		}
	}()

	// Create and configure the scheduler
	scheduler := NewScheduler(e.cfg, e.metrics)
	scheduler.SetProtocols(protocols)

	// Start a progress reporter goroutine
	go e.reportProgress(ctx, scheduler)

	// Run the test
	startTime := time.Now()
	if err := scheduler.Run(ctx); err != nil && err != context.Canceled {
		return nil, err
	}
	elapsed := time.Since(startTime)

	log.Printf("\n=== Load test completed in %v ===", elapsed.Round(time.Millisecond))

	// Aggregate and return metrics
	metrics := e.metrics.Aggregate()
	return metrics, nil
}

// initProtocols initializes all configured protocol implementations
func (e *Engine) initProtocols() (map[string]Protocol, error) {
	protocols := make(map[string]Protocol)

	if e.cfg.HTTP != nil {
		httpProto, err := NewHTTPProtocol(e.cfg.HTTP, &e.cfg.Global)
		if err != nil {
			return nil, err
		}
		protocols["http"] = httpProto
	}

	if e.cfg.WebSocket != nil {
		wsProto, err := NewWebSocketProtocol(e.cfg.WebSocket)
		if err != nil {
			return nil, err
		}
		protocols["websocket"] = wsProto
	}

	if e.cfg.TCP != nil {
		tcpProto, err := NewTCPProtocol(e.cfg.TCP)
		if err != nil {
			return nil, err
		}
		protocols["tcp"] = tcpProto
	}

	if e.cfg.GRPC != nil {
		grpcProto, err := NewGRPCProtocol(e.cfg.GRPC)
		if err != nil {
			return nil, err
		}
		protocols["grpc"] = grpcProto
	}

	return protocols, nil
}

// reportProgress prints periodic progress updates to the console
func (e *Engine) reportProgress(ctx context.Context, scheduler *Scheduler) {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	startTime := time.Now()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			elapsed := time.Since(startTime)
			progress := scheduler.progress(elapsed)
			rps := scheduler.currentRPS()
			activeVUs := e.metrics.activeVUs

			// Quick snapshot of recent results
			e.metrics.mu.RLock()
			totalResults := len(e.metrics.results)
			e.metrics.mu.RUnlock()

			log.Printf("[%s] %.1f%% complete | %d active VUs | %.0f RPS | %d total requests",
				elapsed.Round(time.Second), progress, activeVUs, rps, totalResults)
		}
	}
}

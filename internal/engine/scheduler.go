package engine

import (
	"context"
	"log"
	"math"
	"sync"
	"sync/atomic"
	"time"

	"github.com/mcenny/storm/internal/config"
	"golang.org/x/time/rate"
)

// Scheduler manages virtual user ramp-up and execution across phases
type Scheduler struct {
	cfg       *config.Config
	metrics   *MetricsStore
	protocols map[string]Protocol

	activeVUs   atomic.Int32
	totalVUsRan atomic.Int32

	wg          sync.WaitGroup
}

// NewScheduler creates a new virtual user scheduler
func NewScheduler(cfg *config.Config, metrics *MetricsStore) *Scheduler {
	return &Scheduler{
		cfg:     cfg,
		metrics: metrics,
	}
}

// SetProtocols registers the protocol implementations to use
func (s *Scheduler) SetProtocols(protocols map[string]Protocol) {
	s.protocols = protocols
}

// Run executes all phases of the load test
func (s *Scheduler) Run(ctx context.Context) error {
	if len(s.protocols) == 0 {
		return nil
	}

	log.Printf("Starting load test: %s (%d phases)", s.cfg.Name, len(s.cfg.Global.Phases))

	for _, phase := range s.cfg.Global.Phases {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		if err := s.runPhase(ctx, phase); err != nil {
			return err
		}
	}

	s.wg.Wait()
	return nil
}

// runPhase dispatches to the correct scheduler based on phase type
func (s *Scheduler) runPhase(ctx context.Context, phase config.Phase) error {
	switch phase.Type() {
	case config.PhaseTypeRPS:
		return s.runRPSPhase(ctx, phase)
	default:
		return s.runVUPhase(ctx, phase)
	}
}

// runVUPhase executes a VU-based phase with concurrent virtual users
func (s *Scheduler) runVUPhase(ctx context.Context, phase config.Phase) error {
	log.Printf("Phase [VU]: %d concurrent users for %s (ramp-up: %ds)",
		phase.TargetVUs, phase.Duration, phase.RampUpSeconds)

	phaseCtx, cancel := context.WithTimeout(ctx, phase.Duration.Duration)
	defer cancel()

	if phase.RampUpSeconds > 0 {
		// Ramp-up: gradually start VUs
		for i := 0; i < phase.TargetVUs; i++ {
			select {
			case <-phaseCtx.Done():
				return nil
			default:
			}

			s.startVU(phaseCtx)
			s.metrics.SetActiveVUs(s.activeVUs.Load())

			if i < phase.TargetVUs-1 {
				rampDuration := time.Duration(float64(phase.RampUpSeconds) * float64(time.Second) / float64(phase.TargetVUs))
				time.Sleep(rampDuration)
			}
		}
	} else {
		// Start all VUs immediately
		for i := 0; i < phase.TargetVUs; i++ {
			s.startVU(phaseCtx)
		}
	}

	s.metrics.SetActiveVUs(s.activeVUs.Load())
	<-phaseCtx.Done()
	return nil
}

// runRPSPhase executes an RPS-based phase with a target throughput
func (s *Scheduler) runRPSPhase(ctx context.Context, phase config.Phase) error {
	rps := phase.TargetRPS
	rampUp := phase.RPSRampUpSeconds
	if rampUp == 0 {
		rampUp = phase.RampUpSeconds
	}

	log.Printf("Phase [RPS]: %d requests/sec for %s (ramp-up: %ds)",
		rps, phase.Duration, rampUp)

	phaseCtx, cancel := context.WithTimeout(ctx, phase.Duration.Duration)
	defer cancel()

	// Determine worker pool size
	workers := phase.MaxWorkers
	if workers <= 0 {
		workers = rps
		if workers < 10 {
			workers = 10
		}
	}

	// Create rate limiter.
	// Start at 1 RPS so ramp-up has a real effect (prevents initial burst).
	startRate := 1
	if rps < 1 {
		startRate = rps
	}
	limiter := rate.NewLimiter(rate.Limit(startRate), workers)

	// If ramp-up is configured, start a goroutine that gradually increases the rate
	if rampUp > 0 {
		go func() {
			ticker := time.NewTicker(100 * time.Millisecond)
			defer ticker.Stop()
			steps := rampUp * 10 // 100ms intervals
			ratePerStep := float64(rps-startRate) / float64(steps)
			for i := 0; i < steps; i++ {
				select {
				case <-phaseCtx.Done():
					return
				case <-ticker.C:
					newRate := startRate + int(float64(i+1)*ratePerStep)
					if newRate > rps {
						newRate = rps
					}
					limiter.SetLimit(rate.Limit(newRate))
				}
			}
			// Ensure final rate is exactly target
			limiter.SetLimit(rate.Limit(rps))
		}()
	}

	// Start worker pool
	for i := 0; i < workers; i++ {
		select {
		case <-phaseCtx.Done():
			return nil
		default:
		}

		s.wg.Add(1)
		go func(workerID int) {
			defer s.wg.Done()

			for {
				select {
				case <-phaseCtx.Done():
					return
				default:
				}

				// Wait for rate limiter token
				if err := limiter.Wait(phaseCtx); err != nil {
					return
				}

				// Execute across all configured protocols
				for _, proto := range s.protocols {
					select {
					case <-phaseCtx.Done():
						return
					default:
						result := proto.Execute(phaseCtx, workerID)
						s.metrics.Record(result)

						if !result.Success && result.Error != "" {
							log.Printf("[Worker %d] %s/%s error: %s",
								workerID, result.Protocol, result.Target, result.Error)
						}
					}
				}
			}
		}(i)
	}

	<-phaseCtx.Done()
	return nil
}

// startVU launches a single virtual user goroutine
func (s *Scheduler) startVU(ctx context.Context) {
	s.activeVUs.Add(1)
	s.totalVUsRan.Add(1)
	s.wg.Add(1)

	vuID := int(s.totalVUsRan.Load())

	go func() {
		defer s.wg.Done()
		defer s.activeVUs.Add(-1)

		ticker := time.NewTicker(time.Second)
		defer ticker.Stop()

		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				for _, proto := range s.protocols {
					select {
					case <-ctx.Done():
						return
					default:
						result := proto.Execute(ctx, vuID)
						s.metrics.Record(result)

						if !result.Success && result.Error != "" {
							log.Printf("[VU %d] %s/%s error: %s",
								vuID, result.Protocol, result.Target, result.Error)
						}
					}
				}
			}
		}
	}()
}

// currentRPS returns the approximate requests per second being executed
func (s *Scheduler) currentRPS() float64 {
	vus := s.activeVUs.Load()
	protocolCount := len(s.protocols)
	if protocolCount == 0 {
		return 0
	}
	return float64(vus) * float64(protocolCount)
}

// progress returns the completion percentage of the test
func (s *Scheduler) progress(elapsed time.Duration) float64 {
	var totalPhaseDuration time.Duration
	for _, p := range s.cfg.Global.Phases {
		totalPhaseDuration += p.Duration.Duration
	}
	if totalPhaseDuration == 0 {
		return 0
	}
	progress := float64(elapsed) / float64(totalPhaseDuration) * 100
	return math.Min(progress, 100)
}

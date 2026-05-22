package engine

import (
	"math"
	"sort"
	"sync"
	"time"
)

// MetricsStore collects and aggregates load test results
type MetricsStore struct {
	mu                 sync.RWMutex
	results            []*Result
	startTime          time.Time
	activeVUs          int32
	peakVUs            int32
	percentiles        []float64
}

// NewMetricsStore creates a new metrics store
func NewMetricsStore(percentiles []float64) *MetricsStore {
	if len(percentiles) == 0 {
		percentiles = []float64{50, 75, 90, 95, 99}
	}
	return &MetricsStore{
		results:     make([]*Result, 0),
		startTime:   time.Now(),
		percentiles: percentiles,
	}
}

// Record adds a result to the metrics store
func (ms *MetricsStore) Record(r *Result) {
	ms.mu.Lock()
	defer ms.mu.Unlock()
	ms.results = append(ms.results, r)
}

// SetActiveVUs updates the current active VU count
func (ms *MetricsStore) SetActiveVUs(count int32) {
	ms.mu.Lock()
	defer ms.mu.Unlock()
	ms.activeVUs = count
	if count > ms.peakVUs {
		ms.peakVUs = count
	}
}

// Aggregate computes final statistics from all recorded results
func (ms *MetricsStore) Aggregate() *AggregatedMetrics {
	ms.mu.RLock()
	defer ms.mu.RUnlock()

	if len(ms.results) == 0 {
		return &AggregatedMetrics{}
	}

	elapsed := time.Since(ms.startTime)
	if elapsed.Seconds() < 0.001 {
		elapsed = time.Millisecond
	}

	// Separate results by protocol and target
	byTarget := make(map[string][]*Result)
	byProtocol := make(map[string][]*Result)

	for _, r := range ms.results {
		key := r.Protocol + "/" + r.Target
		byTarget[key] = append(byTarget[key], r)
		byProtocol[r.Protocol] = append(byProtocol[r.Protocol], r)
	}

	// Compute per-target stats
	targetStats := make(map[string]*TargetMetrics)
	for key, results := range byTarget {
		targetStats[key] = computeStats(results, ms.percentiles)
	}

	// Compute per-protocol stats
	protocolStats := make(map[string]*TargetMetrics)
	for proto, results := range byProtocol {
		protocolStats[proto] = computeStats(results, ms.percentiles)
	}

	// Compute overall stats
	overall := computeStats(ms.results, ms.percentiles)

	return &AggregatedMetrics{
		TotalRequests:  len(ms.results),
		Elapsed:        elapsed,
		StartTime:      ms.startTime,
		EndTime:        time.Now(),
		PeakVUs:        ms.peakVUs,
		RPS:            float64(len(ms.results)) / elapsed.Seconds(),
		Overall:        overall,
		ByTarget:       targetStats,
		ByProtocol:     protocolStats,
		Percentiles:    ms.percentiles,
	}
}

func computeStats(results []*Result, percentiles []float64) *TargetMetrics {
	if len(results) == 0 {
		return &TargetMetrics{}
	}

	var totalLatency time.Duration
	var successCount, failCount int
	var totalSent, totalReceived int64

	latencies := make([]time.Duration, len(results))

	for i, r := range results {
		latencies[i] = r.Latency
		totalLatency += r.Latency
		totalSent += r.BytesSent
		totalReceived += r.BytesReceived
		if r.Success {
			successCount++
		} else {
			failCount++
		}
	}

	sort.Slice(latencies, func(i, j int) bool {
		return latencies[i] < latencies[j]
	})

	// Compute min, max, mean, median
	minLat := latencies[0]
	maxLat := latencies[len(latencies)-1]
	meanLat := totalLatency / time.Duration(len(latencies))
	medianLat := latencies[len(latencies)/2]

	// Compute percentiles
	percValues := make(map[float64]time.Duration)
	for _, p := range percentiles {
		if p < 0 || p > 100 {
			continue
		}
		idx := int(math.Ceil(float64(len(latencies))*p/100.0)) - 1
		if idx < 0 {
			idx = 0
		}
		if idx >= len(latencies) {
			idx = len(latencies) - 1
		}
		percValues[p] = latencies[idx]
	}

	// Compute standard deviation
	var varianceSum float64
	meanNs := float64(meanLat.Nanoseconds())
	for _, l := range latencies {
		diff := float64(l.Nanoseconds()) - meanNs
		varianceSum += diff * diff
	}
	stdDev := time.Duration(math.Sqrt(varianceSum / float64(len(latencies))))

	errorRate := float64(failCount) / float64(len(results)) * 100

	return &TargetMetrics{
		Count:             len(results),
		SuccessCount:      successCount,
		FailCount:         failCount,
		ErrorRate:         errorRate,
		TotalBytesSent:    totalSent,
		TotalBytesReceived: totalReceived,
		MinLatency:        minLat,
		MaxLatency:        maxLat,
		MeanLatency:       meanLat,
		MedianLatency:     medianLat,
		StdDevLatency:     stdDev,
		PercentileLatencies: percValues,
	}
}

// AggregatedMetrics holds the complete test statistics
type AggregatedMetrics struct {
	TotalRequests int                        `json:"total_requests"`
	Elapsed       time.Duration              `json:"elapsed_ms"`
	StartTime     time.Time                  `json:"start_time"`
	EndTime       time.Time                  `json:"end_time"`
	PeakVUs       int32                      `json:"peak_vus"`
	RPS           float64                    `json:"rps"`
	Overall       *TargetMetrics             `json:"overall"`
	ByTarget      map[string]*TargetMetrics  `json:"by_target"`
	ByProtocol    map[string]*TargetMetrics  `json:"by_protocol"`
	Percentiles   []float64                  `json:"percentiles"`
}

// TargetMetrics holds statistics for a specific target or protocol
type TargetMetrics struct {
	Count              int                    `json:"count"`
	SuccessCount       int                    `json:"success_count"`
	FailCount          int                    `json:"fail_count"`
	ErrorRate          float64                `json:"error_rate_percent"`
	TotalBytesSent     int64                  `json:"total_bytes_sent"`
	TotalBytesReceived int64                  `json:"total_bytes_received"`
	MinLatency         time.Duration          `json:"min_latency_ms"`
	MaxLatency         time.Duration          `json:"max_latency_ms"`
	MeanLatency        time.Duration          `json:"mean_latency_ms"`
	MedianLatency      time.Duration          `json:"median_latency_ms"`
	StdDevLatency      time.Duration          `json:"std_dev_latency_ms"`
	PercentileLatencies map[float64]time.Duration `json:"percentile_latencies_ms"`
}

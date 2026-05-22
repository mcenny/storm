package reporter

import (
	"github.com/mcenny/storm/internal/engine"
)

// Reporter defines the interface for report output formats
type Reporter interface {
	// WriteReport writes the metrics to the specified output path
	WriteReport(metrics *engine.AggregatedMetrics, outputPath string) error
}

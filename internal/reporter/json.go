package reporter

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/mcenny/storm/internal/engine"
)

// JSONReporter writes test results in JSON format
type JSONReporter struct {
	Pretty bool
}

// NewJSONReporter creates a new JSON reporter
func NewJSONReporter(pretty bool) *JSONReporter {
	return &JSONReporter{Pretty: pretty}
}

// WriteReport writes the metrics as a JSON file
func (r *JSONReporter) WriteReport(metrics *engine.AggregatedMetrics, outputPath string) error {
	var data []byte
	var err error

	if r.Pretty {
		data, err = json.MarshalIndent(metrics, "", "  ")
	} else {
		data, err = json.Marshal(metrics)
	}
	if err != nil {
		return fmt.Errorf("marshaling report: %w", err)
	}

	if err := os.WriteFile(outputPath, data, 0644); err != nil {
		return fmt.Errorf("writing report file: %w", err)
	}

	return nil
}

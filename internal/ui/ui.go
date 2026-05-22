package ui

import (
	"embed"
	"encoding/json"
	"fmt"
	"io/fs"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/mcenny/storm/internal/engine"
)

//go:embed static/*
var staticFiles embed.FS

// Server serves the web UI dashboard
type Server struct {
	port        int
	reports     []ReportEntry
	reportsDir  string
	liveMu      sync.RWMutex
	liveMetrics *engine.AggregatedMetrics
}

// ReportEntry represents a single test report
type ReportEntry struct {
	Name      string                    `json:"name"`
	Path      string                    `json:"path"`
	Timestamp time.Time                 `json:"timestamp"`
	Metrics   *engine.AggregatedMetrics `json:"metrics,omitempty"`
}

// LiveMetricsResponse is the JSON response for the live monitoring endpoint
type LiveMetricsResponse struct {
	TotalRequests int     `json:"total_requests"`
	ElapsedMs     float64 `json:"elapsed_ms"`
	ActiveVUs     int32   `json:"active_vus"`
	RPS           float64 `json:"rps"`
	Progress      float64 `json:"progress"`
	Phase         string  `json:"phase"`
	ErrorCount    int     `json:"error_count"`
}

// NewServer creates a new UI server
func NewServer(port int, reportsDir string) *Server {
	return &Server{
		port:       port,
		reports:    make([]ReportEntry, 0),
		reportsDir: reportsDir,
	}
}

// SetLiveMetrics updates the current live metrics being monitored
func (s *Server) SetLiveMetrics(m *engine.AggregatedMetrics) {
	s.liveMu.Lock()
	defer s.liveMu.Unlock()
	s.liveMetrics = m
}

// Start launches the web UI server
func (s *Server) Start() error {
	mux := http.NewServeMux()

	// API endpoints
	mux.HandleFunc("/api/reports", s.handleReports)
	mux.HandleFunc("/api/reports/", s.handleReportDetail)
	mux.HandleFunc("/api/live", s.handleLiveMetrics)
	mux.HandleFunc("/api/health", s.handleHealth)

	// Serve static assets from embedded FS
	staticFS, err := fs.Sub(staticFiles, "static")
	if err != nil {
		return fmt.Errorf("setting up static file server: %w", err)
	}
	fileServer := http.FileServer(http.FS(staticFS))

	// SPA handler: serve static files, fall back to index.html for routing
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		// For API routes, return 404 (they should be handled above)
		if strings.HasPrefix(r.URL.Path, "/api/") {
			http.NotFound(w, r)
			return
		}

		// Determine the static file path
		path := strings.TrimPrefix(r.URL.Path, "/")
		if path == "" {
			path = "index.html"
		}

		// For SPA routes (paths that don't correspond to actual files),
		// serve index.html so React Router can handle the route
		if !fileExists(staticFS, path) {
			r.URL.Path = "/"
		}

		fileServer.ServeHTTP(w, r)
	})

	addr := fmt.Sprintf(":%d", s.port)
	log.Printf("🌩️ Storm UI dashboard available at http://localhost%s", addr)
	return http.ListenAndServe(addr, mux)
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

func (s *Server) handleLiveMetrics(w http.ResponseWriter, r *http.Request) {
	s.liveMu.RLock()
	m := s.liveMetrics
	s.liveMu.RUnlock()

	if m == nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusServiceUnavailable)
		json.NewEncoder(w).Encode(map[string]string{"error": "no active test"})
		return
	}

	progress := 100.0
	if m.Elapsed > 0 {
		// Estimate progress from elapsed time
		progress = 100.0
	}

	resp := LiveMetricsResponse{
		TotalRequests: m.TotalRequests,
		ElapsedMs:     m.Elapsed.Seconds() * 1000,
		ActiveVUs:     m.PeakVUs,
		RPS:           m.RPS,
		Progress:      progress,
		Phase:         "running",
		ErrorCount:    m.Overall.FailCount,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

func (s *Server) handleReports(w http.ResponseWriter, r *http.Request) {
	s.scanReports()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(s.reports)
}

func (s *Server) handleReportDetail(w http.ResponseWriter, r *http.Request) {
	name := strings.TrimPrefix(r.URL.Path, "/api/reports/")
	name = strings.TrimSuffix(name, ".json")
	name = filepath.Base(name)

	reportPath := filepath.Join(s.reportsDir, name+".json")

	data, err := os.ReadFile(reportPath)
	if err != nil {
		http.Error(w, "Report not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Write(data)
}

func (s *Server) scanReports() {
	if s.reportsDir == "" {
		return
	}

	entries, err := os.ReadDir(s.reportsDir)
	if err != nil {
		return
	}

	s.reports = make([]ReportEntry, 0)
	for _, entry := range entries {
		if filepath.Ext(entry.Name()) != ".json" {
			continue
		}

		info, err := entry.Info()
		if err != nil {
			continue
		}

		name := entry.Name()[:len(entry.Name())-5] // Remove .json
		reportPath := filepath.Join(s.reportsDir, entry.Name())

		// Try to parse the metrics
		data, err := os.ReadFile(reportPath)
		var metrics *engine.AggregatedMetrics
		if err == nil {
			json.Unmarshal(data, &metrics)
		}

		s.reports = append(s.reports, ReportEntry{
			Name:      name,
			Path:      reportPath,
			Timestamp: info.ModTime(),
			Metrics:   metrics,
		})
	}
}

// fileExists checks if a path exists in the embedded filesystem
func fileExists(fsys fs.FS, path string) bool {
	_, err := fs.Stat(fsys, path)
	return err == nil
}

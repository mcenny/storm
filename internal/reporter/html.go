package reporter

import (
	"bytes"
	"encoding/json"
	"fmt"
	"html/template"
	"os"
	"time"

	"github.com/mcenny/storm/internal/engine"
)

// HTMLReporter writes test results as a self-contained HTML dashboard
type HTMLReporter struct{}

// NewHTMLReporter creates a new HTML reporter
func NewHTMLReporter() *HTMLReporter {
	return &HTMLReporter{}
}

// WriteReport writes the metrics as an HTML file
func (r *HTMLReporter) WriteReport(metrics *engine.AggregatedMetrics, outputPath string) error {
	metricsJSON, err := json.Marshal(metrics)
	if err != nil {
		return fmt.Errorf("marshaling metrics: %w", err)
	}

	tmpl, err := template.New("report").Funcs(template.FuncMap{
		"duration": func(d time.Duration) string {
			if d < time.Microsecond {
				return fmt.Sprintf("%dns", d.Nanoseconds())
			}
			if d < time.Millisecond {
				return fmt.Sprintf("%.2fµs", float64(d.Nanoseconds())/1000)
			}
			if d < time.Second {
				return fmt.Sprintf("%.2fms", float64(d.Nanoseconds())/1e6)
			}
			return fmt.Sprintf("%.2fs", d.Seconds())
		},
		"truncate": func(s string, n int) string {
			runes := []rune(s)
			if len(runes) > n {
				return string(runes[:n]) + "..."
			}
			return s
		},
		"round": func(f float64, n int) string {
			format := fmt.Sprintf("%%.%df", n)
			return fmt.Sprintf(format, f)
		},
	}).Parse(htmlTemplate)
	if err != nil {
		return fmt.Errorf("parsing template: %w", err)
	}

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, map[string]interface{}{
		"MetricsJSON": string(metricsJSON),
		"GeneratedAt": time.Now().Format(time.RFC3339),
	}); err != nil {
		return fmt.Errorf("rendering template: %w", err)
	}

	if err := os.WriteFile(outputPath, buf.Bytes(), 0644); err != nil {
		return fmt.Errorf("writing report file: %w", err)
	}

	return nil
}

const htmlTemplate = `<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Storm Load Test Report</title>
    <style>
        * { margin: 0; padding: 0; box-sizing: border-box; }
        body {
            font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif;
            background: #0f172a;
            color: #e2e8f0;
            padding: 2rem;
            line-height: 1.6;
        }
        .container { max-width: 1400px; margin: 0 auto; }
        h1 { font-size: 2rem; margin-bottom: 0.5rem; color: #38bdf8; }
        h2 { font-size: 1.5rem; margin: 2rem 0 1rem; color: #94a3b8; }
        h3 { font-size: 1.1rem; margin-bottom: 0.5rem; color: #cbd5e1; }
        .subtitle { color: #64748b; margin-bottom: 2rem; }
        .grid { display: grid; grid-template-columns: repeat(auto-fit, minmax(200px, 1fr)); gap: 1rem; margin-bottom: 2rem; }
        .card {
            background: #1e293b;
            border-radius: 12px;
            padding: 1.5rem;
            border: 1px solid #334155;
        }
        .card .label { font-size: 0.875rem; color: #64748b; margin-bottom: 0.25rem; }
        .card .value { font-size: 1.75rem; font-weight: 700; color: #f1f5f9; }
        .card .value.good { color: #22c55e; }
        .card .value.warn { color: #f59e0b; }
        .card .value.bad { color: #ef4444; }
        table {
            width: 100%;
            border-collapse: collapse;
            background: #1e293b;
            border-radius: 12px;
            overflow: hidden;
            border: 1px solid #334155;
        }
        th, td { padding: 0.75rem 1rem; text-align: left; border-bottom: 1px solid #334155; }
        th { background: #1e3a5f; color: #93c5fd; font-weight: 600; }
        tr:hover { background: #1e293b; }
        .section { margin: 2rem 0; }
        .percentile-grid { display: grid; grid-template-columns: repeat(auto-fit, minmax(100px, 1fr)); gap: 0.5rem; }
        .percentile-card { background: #1e293b; border: 1px solid #334155; border-radius: 8px; padding: 0.75rem; text-align: center; }
        .percentile-card .pct { font-size: 0.75rem; color: #64748b; }
        .percentile-card .pval { font-size: 1.1rem; font-weight: 600; color: #38bdf8; }
        .status-dot { display: inline-block; width: 8px; height: 8px; border-radius: 50%; margin-right: 0.5rem; }
        .status-dot.good { background: #22c55e; }
        .status-dot.bad { background: #ef4444; }
        footer { margin-top: 3rem; text-align: center; color: #475569; font-size: 0.875rem; }
    </style>
</head>
<body>
    <div class="container">
        <h1>🌩️ Storm Load Test Report</h1>
        <p class="subtitle">Generated at {{.GeneratedAt}}</p>

        <div id="app">
            <div class="grid" id="summary-cards">
                <div class="card">
                    <div class="label">Total Requests</div>
                    <div class="value" id="total-requests">--</div>
                </div>
                <div class="card">
                    <div class="label">Requests/sec</div>
                    <div class="value good" id="rps">--</div>
                </div>
                <div class="card">
                    <div class="label">Peak VUs</div>
                    <div class="value" id="peak-vus">--</div>
                </div>
                <div class="card">
                    <div class="label">Error Rate</div>
                    <div class="value" id="error-rate">--</div>
                </div>
                <div class="card">
                    <div class="label">Mean Latency</div>
                    <div class="value" id="mean-latency">--</div>
                </div>
                <div class="card">
                    <div class="label">Duration</div>
                    <div class="value" id="duration">--</div>
                </div>
            </div>

            <h2>Latency Distribution</h2>
            <div class="grid percentile-grid" id="percentiles"></div>

            <h2>By Protocol</h2>
            <table id="protocol-table">
                <thead>
                    <tr>
                        <th>Protocol</th>
                        <th>Requests</th>
                        <th>Success</th>
                        <th>Errors</th>
                        <th>Error Rate</th>
                        <th>Mean Latency</th>
                        <th>P95 Latency</th>
                        <th>Bytes Sent</th>
                        <th>Bytes Received</th>
                    </tr>
                </thead>
                <tbody id="protocol-body"></tbody>
            </table>

            <h2>By Target</h2>
            <table id="target-table">
                <thead>
                    <tr>
                        <th>Target</th>
                        <th>Requests</th>
                        <th>Success</th>
                        <th>Errors</th>
                        <th>Error Rate</th>
                        <th>Mean Latency</th>
                        <th>P95 Latency</th>
                        <th>Bytes Sent</th>
                        <th>Bytes Received</th>
                    </tr>
                </thead>
                <tbody id="target-body"></tbody>
            </table>
        </div>

        <footer>Storm Load Tester — Open Source</footer>
    </div>

    <script>
        const metrics = {{.MetricsJSON}};

        function render() {
            const overall = metrics.overall || {};
            const elapsedMs = metrics.elapsed_ms || 0;
            document.getElementById('total-requests').textContent = metrics.total_requests || 0;
            document.getElementById('rps').textContent = (metrics.rps || 0).toFixed(1);
            document.getElementById('peak-vus').textContent = metrics.peak_vus || 0;
            document.getElementById('mean-latency').textContent = formatDuration(overall.mean_latency_ms || 0);
            document.getElementById('duration').textContent = formatDuration(elapsedMs);

            const errRate = overall.error_rate_percent || 0;
            const errEl = document.getElementById('error-rate');
            errEl.textContent = errRate.toFixed(2) + '%';
            if (errRate < 1) errEl.className = 'value good';
            else if (errRate < 5) errEl.className = 'value warn';
            else errEl.className = 'value bad';

            // Percentiles
            const percEl = document.getElementById('percentiles');
            const pct = metrics.percentiles || [];
            const pctLats = overall.percentile_latencies_ms || {};
            pct.forEach(p => {
                const val = pctLats[p] || pctLats[String(p)] || 0;
                const card = document.createElement('div');
                card.className = 'percentile-card';
                card.innerHTML = '<div class="pct">P' + p + '</div><div class="pval">' + formatDuration(val) + '</div>';
                percEl.appendChild(card);
            });

            // By protocol
            const protoBody = document.getElementById('protocol-body');
            const byProto = metrics.by_protocol || {};
            Object.keys(byProto).forEach(proto => {
                const t = byProto[proto];
                protoBody.innerHTML += '<tr><td><span class="status-dot ' + (t.error_rate_percent < 5 ? 'good' : 'bad') + '"></span>' + proto + '</td><td>' + t.count + '</td><td>' + t.success_count + '</td><td>' + t.fail_count + '</td><td>' + t.error_rate_percent.toFixed(2) + '%</td><td>' + formatDuration(t.mean_latency_ms) + '</td><td>' + formatDuration((t.percentile_latencies_ms && t.percentile_latencies_ms['95']) || t.mean_latency_ms) + '</td><td>' + formatBytes(t.total_bytes_sent) + '</td><td>' + formatBytes(t.total_bytes_received) + '</td></tr>';
            });

            // By target
            const targetBody = document.getElementById('target-body');
            const byTarget = metrics.by_target || {};
            Object.keys(byTarget).forEach(key => {
                const t = byTarget[key];
                targetBody.innerHTML += '<tr><td><span class="status-dot ' + (t.error_rate_percent < 5 ? 'good' : 'bad') + '"></span>' + key + '</td><td>' + t.count + '</td><td>' + t.success_count + '</td><td>' + t.fail_count + '</td><td>' + t.error_rate_percent.toFixed(2) + '%</td><td>' + formatDuration(t.mean_latency_ms) + '</td><td>' + formatDuration((t.percentile_latencies_ms && t.percentile_latencies_ms['95']) || t.mean_latency_ms) + '</td><td>' + formatBytes(t.total_bytes_sent) + '</td><td>' + formatBytes(t.total_bytes_received) + '</td></tr>';
            });
        }

        function formatDuration(ms) {
            if (!ms) return '0ms';
            if (ms < 1) return (ms * 1000).toFixed(0) + 'µs';
            if (ms < 1000) return ms.toFixed(2) + 'ms';
            return (ms / 1000).toFixed(2) + 's';
        }

        function formatBytes(bytes) {
            if (!bytes) return '0 B';
            const units = ['B', 'KB', 'MB', 'GB'];
            let i = 0;
            let val = bytes;
            while (val >= 1024 && i < units.length - 1) { val /= 1024; i++; }
            return val.toFixed(1) + ' ' + units[i];
        }

        render();
    </script>
</body>
</html>`

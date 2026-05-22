import { useParams, useNavigate } from 'react-router-dom'
import { useReport, formatDuration, formatBytes, formatNumber, formatPercent } from '../hooks/useApi'
import MetricCard from './MetricCard'
import PercentileGrid from './PercentileGrid'
import MetricsTable from './MetricsTable'

export default function ReportDetail() {
  const { name } = useParams<{ name: string }>()
  const navigate = useNavigate()
  const { report, loading, error } = useReport(name)

  if (loading) {
    return (
      <div>
        <div className="skeleton" style={{ height: '32px', width: '300px', marginBottom: '1.5rem' }} />
        <div className="grid grid-6">
          {[1,2,3,4,5,6].map(i => (
            <div key={i} className="card skeleton" style={{ height: '100px' }} />
          ))}
        </div>
      </div>
    )
  }

  if (error) {
    return (
      <div className="empty-state">
        <h2>⚠️ Report Not Found</h2>
        <p>{error}</p>
        <br />
        <button className="btn btn-primary" onClick={() => navigate('/')}>
          ← Back to Reports
        </button>
      </div>
    )
  }

  if (!report || !report.overall) {
    return (
      <div className="empty-state">
        <h2>📄 No Data</h2>
        <p>This report has no metrics data.</p>
        <br />
        <button className="btn btn-primary" onClick={() => navigate('/')}>
          ← Back to Reports
        </button>
      </div>
    )
  }

  const overall = report.overall

  function getErrorVariant(rate: number): 'success' | 'warning' | 'danger' {
    if (rate < 1) return 'success'
    if (rate < 5) return 'warning'
    return 'danger'
  }

  function getRpsVariant(rps: number): 'default' | 'success' | 'accent' {
    if (rps > 100) return 'success'
    if (rps > 10) return 'accent'
    return 'default'
  }

  return (
    <div>
      <div style={{ display: 'flex', alignItems: 'center', gap: '1rem', marginBottom: '2rem' }}>
        <button className="btn" onClick={() => navigate('/')}>
          ← Back
        </button>
        <div>
          <h2 style={{ fontSize: '1.5rem', color: 'var(--text-primary)' }}>{name}</h2>
          <div style={{ color: 'var(--text-muted)', fontSize: '0.875rem' }}>
            {new Date(report.start_time).toLocaleString()} — {new Date(report.end_time).toLocaleString()}
          </div>
        </div>
      </div>

      {/* Summary Cards */}
      <div className="grid grid-6" style={{ marginBottom: '2rem' }}>
        <MetricCard
          label="Total Requests"
          value={formatNumber(report.total_requests)}
          variant="accent"
        />
        <MetricCard
          label="Requests/sec"
          value={report.rps.toFixed(1)}
          variant={getRpsVariant(report.rps)}
        />
        <MetricCard
          label="Peak VUs"
          value={String(report.peak_vus)}
          variant="accent"
        />
        <MetricCard
          label="Error Rate"
          value={formatPercent(overall.error_rate_percent)}
          variant={getErrorVariant(overall.error_rate_percent)}
        />
        <MetricCard
          label="Mean Latency"
          value={formatDuration(overall.mean_latency_ms)}
          variant="accent"
        />
        <MetricCard
          label="Duration"
          value={formatDuration(report.elapsed_ms)}
          variant="default"
        />
      </div>

      {/* Latency Distribution */}
      <div className="section">
        <h3 className="section-title">📈 Latency Distribution</h3>
        <div className="grid grid-2">
          <div className="card">
            <div className="label" style={{ fontSize: '0.8rem', color: 'var(--text-muted)', marginBottom: '0.75rem', textTransform: 'uppercase', letterSpacing: '0.05em' }}>
              Percentiles
            </div>
            <PercentileGrid
              percentiles={report.percentiles}
              percentileLatencies={overall.percentile_latencies_ms}
            />
          </div>
          <div className="card">
            <div className="label" style={{ fontSize: '0.8rem', color: 'var(--text-muted)', marginBottom: '0.75rem', textTransform: 'uppercase', letterSpacing: '0.05em' }}>
              Summary Statistics
            </div>
            <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: '0.75rem' }}>
              {[
                { label: 'Min Latency', value: formatDuration(overall.min_latency_ms) },
                { label: 'Max Latency', value: formatDuration(overall.max_latency_ms) },
                { label: 'Mean Latency', value: formatDuration(overall.mean_latency_ms) },
                { label: 'Median Latency', value: formatDuration(overall.median_latency_ms) },
                { label: 'Std Dev', value: formatDuration(overall.std_dev_latency_ms) },
                { label: 'Total Sent', value: formatBytes(overall.total_bytes_sent) },
                { label: 'Total Received', value: formatBytes(overall.total_bytes_received) },
                { label: 'Success Rate', value: formatPercent(100 - overall.error_rate_percent) },
              ].map(stat => (
                <div key={stat.label}>
                  <div style={{ fontSize: '0.75rem', color: 'var(--text-muted)' }}>{stat.label}</div>
                  <div style={{ fontSize: '1rem', fontWeight: 600, color: 'var(--text-primary)' }}>{stat.value}</div>
                </div>
              ))}
            </div>
          </div>
        </div>
      </div>

      {/* By Protocol */}
      {report.by_protocol && Object.keys(report.by_protocol).length > 0 && (
        <div className="section">
          <h3 className="section-title">🔌 By Protocol</h3>
          <MetricsTable data={report.by_protocol} type="protocol" />
        </div>
      )}

      {/* By Target */}
      {report.by_target && Object.keys(report.by_target).length > 0 && (
        <div className="section">
          <h3 className="section-title">🎯 By Target</h3>
          <MetricsTable data={report.by_target} type="target" />
        </div>
      )}
    </div>
  )
}

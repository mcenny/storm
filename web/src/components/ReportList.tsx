import { useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { useReports, formatNumber } from '../hooks/useApi'
import type { ReportEntry } from '../types'

export default function ReportList() {
  const { reports, loading, error } = useReports()
  const [search, setSearch] = useState('')
  const navigate = useNavigate()

  const filtered = reports.filter(r => {
    if (!search) return true
    const q = search.toLowerCase()
    return r.name.toLowerCase().includes(q)
  })

  function getErrorClass(rate: number): string {
    if (rate < 1) return 'success'
    if (rate < 5) return 'warning'
    return 'danger'
  }

  return (
    <div>
      <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: '1.5rem' }}>
        <h2 className="section-title" style={{ margin: 0 }}>
          📊 Test Reports
          {!loading && <span style={{ color: 'var(--text-muted)', fontSize: '0.9rem', fontWeight: 400 }}>({filtered.length})</span>}
        </h2>
        <button className="btn btn-primary" onClick={() => navigate('/live')}>
          🟢 Live Monitor
        </button>
      </div>

      <input
        type="text"
        className="search-input"
        placeholder="Search reports..."
        value={search}
        onChange={e => setSearch(e.target.value)}
        style={{ marginBottom: '1.5rem' }}
      />

      {loading && (
        <div className="grid grid-auto">
          {[1, 2, 3].map(i => (
            <div key={i} className="card" style={{ height: '160px' }}>
              <div className="skeleton" style={{ height: '20px', width: '60%', marginBottom: '1rem' }} />
              <div className="skeleton" style={{ height: '14px', width: '40%', marginBottom: '1.5rem' }} />
              <div style={{ display: 'flex', gap: '1rem' }}>
                <div className="skeleton" style={{ height: '40px', flex: 1 }} />
                <div className="skeleton" style={{ height: '40px', flex: 1 }} />
                <div className="skeleton" style={{ height: '40px', flex: 1 }} />
              </div>
            </div>
          ))}
        </div>
      )}

      {error && (
        <div className="empty-state">
          <h2>⚠️ Connection Error</h2>
          <p>Could not connect to the Storm API. Make sure the server is running with <code>storm ui</code>.</p>
          <br />
          <p style={{ color: 'var(--danger)', fontSize: '0.875rem' }}>{error}</p>
        </div>
      )}

      {!loading && !error && filtered.length === 0 && (
        <div className="empty-state">
          <h2>📊 No Reports Yet</h2>
          <p>Run a load test to see your reports here:</p>
          <br />
          <p><code>storm run examples/http-test.yaml</code></p>
          <br />
          <p>Reports are saved to the <code>./reports</code> directory by default.</p>
          <br />
          <p style={{ fontSize: '0.875rem', color: 'var(--text-muted)' }}>
            Then start the UI: <code>storm ui --reports ./reports</code>
          </p>
        </div>
      )}

      {!loading && !error && filtered.length > 0 && (
        <div className="grid grid-auto">
          {filtered.map((report: ReportEntry) => {
            const m = report.metrics
            const overall = m?.overall
            const errRate = overall?.error_rate_percent ?? 0

            return (
              <div
                key={report.name}
                className="card card-clickable"
                onClick={() => navigate(`/report/${report.name}`)}
              >
                <h3 style={{ marginBottom: '0.5rem', fontSize: '1rem' }}>{report.name}</h3>
                <div style={{ color: 'var(--text-muted)', fontSize: '0.85rem', marginBottom: '1rem' }}>
                  {new Date(report.timestamp).toLocaleString()}
                </div>
                {m && (
                  <div style={{ display: 'flex', gap: '0.75rem' }}>
                    <div style={{ flex: 1 }}>
                      <div style={{ fontSize: '0.75rem', color: 'var(--text-muted)' }}>Requests</div>
                      <div style={{ fontSize: '1.1rem', fontWeight: 600, color: 'var(--accent)' }}>
                        {formatNumber(m.total_requests)}
                      </div>
                    </div>
                    <div style={{ flex: 1 }}>
                      <div style={{ fontSize: '0.75rem', color: 'var(--text-muted)' }}>RPS</div>
                      <div style={{ fontSize: '1.1rem', fontWeight: 600, color: 'var(--accent)' }}>
                        {m.rps.toFixed(1)}
                      </div>
                    </div>
                    <div style={{ flex: 1 }}>
                      <div style={{ fontSize: '0.75rem', color: 'var(--text-muted)' }}>Errors</div>
                      <div style={{ fontSize: '1.1rem', fontWeight: 600, color: `var(--${getErrorClass(errRate)})` }}>
                        {errRate.toFixed(1)}%
                      </div>
                    </div>
                  </div>
                )}
                {!m && (
                  <div style={{ color: 'var(--text-muted)', fontSize: '0.85rem' }}>
                    Report data available — click to view
                  </div>
                )}
              </div>
            )
          })}
        </div>
      )}
    </div>
  )
}

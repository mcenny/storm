import { useState, useEffect } from 'react'
import type { LiveMetrics } from '../types'
import { formatDuration, formatNumber } from '../hooks/useApi'

export default function LiveMonitor() {
  const [metrics, setMetrics] = useState<LiveMetrics | null>(null)
  const [connected, setConnected] = useState(false)
  const [history, setHistory] = useState<{ time: number; rps: number }[]>([])

  useEffect(() => {
    let cancelled = false

    async function poll() {
      try {
        const res = await fetch('/api/live')
        if (res.ok) {
          const data: LiveMetrics = await res.json()
          if (!cancelled) {
            setMetrics(data)
            setConnected(true)
            setHistory(prev => {
              const next = [...prev, { time: Date.now(), rps: data.rps }]
              if (next.length > 60) return next.slice(-60)
              return next
            })
          }
        } else {
          if (!cancelled) setConnected(false)
        }
      } catch {
        if (!cancelled) setConnected(false)
      }
    }

    poll()
    const interval = setInterval(poll, 1000)
    return () => { cancelled = true; clearInterval(interval) }
  }, [])

  return (
    <div>
      <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: '1.5rem' }}>
        <h2 className="section-title" style={{ margin: 0 }}>
          🟢 Live Monitor
        </h2>
        <div style={{ display: 'flex', alignItems: 'center', gap: '0.5rem' }}>
          <span style={{
            width: 10,
            height: 10,
            borderRadius: '50%',
            background: connected ? 'var(--success)' : 'var(--danger)',
            display: 'inline-block',
          }} />
          <span style={{ color: 'var(--text-muted)', fontSize: '0.875rem' }}>
            {connected ? 'Connected' : 'Disconnected'}
          </span>
        </div>
      </div>

      {!connected && !metrics && (
        <div className="empty-state">
          <h2>⏳ Waiting for a Test...</h2>
          <p>Run a load test with <code>storm run examples/http-test.yaml</code> to see live metrics here.</p>
          <br />
          <p style={{ fontSize: '0.875rem', color: 'var(--text-muted)' }}>
            Make sure the UI server is running alongside your test.
          </p>
        </div>
      )}

      {connected && metrics && (
        <>
          {/* Live Summary Cards */}
          <div className="grid grid-6" style={{ marginBottom: '2rem' }}>
            <div className="card metric-card">
              <div className="label">Requests</div>
              <div className="value accent">{formatNumber(metrics.total_requests)}</div>
            </div>
            <div className="card metric-card">
              <div className="label">RPS (current)</div>
              <div className="value success">{metrics.rps.toFixed(1)}</div>
            </div>
            <div className="card metric-card">
              <div className="label">Active VUs</div>
              <div className="value accent">{metrics.active_vus}</div>
            </div>
            <div className="card metric-card">
              <div className="label">Progress</div>
              <div className="value">{metrics.progress.toFixed(1)}%</div>
            </div>
            <div className="card metric-card">
              <div className="label">Elapsed</div>
              <div className="value">{formatDuration(metrics.elapsed_ms)}</div>
            </div>
            <div className="card metric-card">
              <div className="label">Errors</div>
              <div className="value danger">{formatNumber(metrics.error_count)}</div>
            </div>
          </div>

          {/* Progress Bar */}
          <div className="card" style={{ marginBottom: '1.5rem' }}>
            <div style={{ display: 'flex', justifyContent: 'space-between', marginBottom: '0.5rem' }}>
              <span style={{ color: 'var(--text-muted)', fontSize: '0.875rem' }}>Test Progress</span>
              <span style={{ color: 'var(--accent)', fontSize: '0.875rem', fontWeight: 600 }}>
                {metrics.progress.toFixed(1)}%
              </span>
            </div>
            <div className="progress-bar">
              <div
                className="progress-fill"
                style={{ width: `${Math.min(metrics.progress, 100)}%` }}
              />
            </div>
            {metrics.phase && (
              <div style={{ marginTop: '0.5rem', color: 'var(--text-muted)', fontSize: '0.85rem' }}>
                Current Phase: {metrics.phase}
              </div>
            )}
          </div>

          {/* RPS Sparkline */}
          <div className="card">
            <div style={{ fontSize: '0.8rem', color: 'var(--text-muted)', marginBottom: '0.75rem', textTransform: 'uppercase', letterSpacing: '0.05em' }}>
              RPS Over Time (last 60s)
            </div>
            <div style={{ display: 'flex', alignItems: 'flex-end', gap: '2px', height: '80px' }}>
              {history.map((h, i) => {
                const maxRps = Math.max(...history.map(x => x.rps), 1)
                const height = (h.rps / maxRps) * 100
                return (
                  <div
                    key={i}
                    title={`${h.rps.toFixed(0)} RPS`}
                    style={{
                      flex: 1,
                      height: `${Math.max(height, 2)}%`,
                      background: 'var(--accent)',
                      borderRadius: '2px 2px 0 0',
                      opacity: 0.3 + (i / history.length) * 0.7,
                      transition: 'height 0.3s ease',
                    }}
                  />
                )
              })}
            </div>
          </div>
        </>
      )}
    </div>
  )
}

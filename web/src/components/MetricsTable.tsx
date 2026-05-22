import type { TargetMetrics } from '../types'
import { formatDuration, formatBytes, formatNumber, formatPercent } from '../hooks/useApi'

interface MetricsTableProps {
  data: Record<string, TargetMetrics>
  type: 'protocol' | 'target'
}

export default function MetricsTable({ data, type }: MetricsTableProps) {
  if (!data || Object.keys(data).length === 0) return null

  const rows = Object.entries(data)

  function getErrorVariant(rate: number): string {
    if (rate < 1) return 'success'
    if (rate < 5) return 'warning'
    return 'danger'
  }

  return (
    <div className="table-container">
      <table>
        <thead>
          <tr>
            <th>{type === 'protocol' ? 'Protocol' : 'Target'}</th>
            <th>Requests</th>
            <th>✅ Success</th>
            <th>❌ Errors</th>
            <th>Error Rate</th>
            <th>Mean Latency</th>
            <th>P95 Latency</th>
            <th>Sent</th>
            <th>Received</th>
          </tr>
        </thead>
        <tbody>
          {rows.map(([key, t]) => {
            const p95 = t.percentile_latencies_ms?.[95] || t.mean_latency_ms
            const errVariant = getErrorVariant(t.error_rate_percent)

            return (
              <tr key={key}>
                <td>
                  <span className={`status-dot ${errVariant}`}></span>
                  {key}
                </td>
                <td>{formatNumber(t.count)}</td>
                <td>{formatNumber(t.success_count)}</td>
                <td>{formatNumber(t.fail_count)}</td>
                <td>{formatPercent(t.error_rate_percent)}</td>
                <td>{formatDuration(t.mean_latency_ms)}</td>
                <td>{formatDuration(p95)}</td>
                <td>{formatBytes(t.total_bytes_sent)}</td>
                <td>{formatBytes(t.total_bytes_received)}</td>
              </tr>
            )
          })}
        </tbody>
      </table>
    </div>
  )
}

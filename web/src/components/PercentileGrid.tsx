import { formatDuration } from '../hooks/useApi'

interface PercentileGridProps {
  percentiles: number[]
  percentileLatencies: Record<number, number>
}

export default function PercentileGrid({ percentiles, percentileLatencies }: PercentileGridProps) {
  if (!percentiles || percentiles.length === 0) return null

  return (
    <div className="percentile-grid">
      {percentiles.map(p => {
        const lat = percentileLatencies?.[p]
        return (
          <div key={p} className="percentile-card">
            <div className="pct">P{p}</div>
            <div className="pval">{lat ? formatDuration(lat) : '--'}</div>
          </div>
        )
      })}
    </div>
  )
}

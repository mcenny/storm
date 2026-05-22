interface MetricCardProps {
  label: string
  value: string
  variant?: 'default' | 'success' | 'warning' | 'danger' | 'accent'
  onClick?: () => void
}

export default function MetricCard({ label, value, variant = 'default', onClick }: MetricCardProps) {
  const valueClass = variant === 'default' ? '' : variant

  return (
    <div className={`card metric-card ${onClick ? 'card-clickable' : ''}`} onClick={onClick}>
      <div className="label">{label}</div>
      <div className={`value ${valueClass}`}>{value}</div>
    </div>
  )
}

export interface TargetMetrics {
  count: number
  success_count: number
  fail_count: number
  error_rate_percent: number
  total_bytes_sent: number
  total_bytes_received: number
  min_latency_ms: number
  max_latency_ms: number
  mean_latency_ms: number
  median_latency_ms: number
  std_dev_latency_ms: number
  percentile_latencies_ms: Record<number, number>
}

export interface AggregatedMetrics {
  total_requests: number
  elapsed_ms: number
  start_time: string
  end_time: string
  peak_vus: number
  rps: number
  overall: TargetMetrics
  by_target: Record<string, TargetMetrics>
  by_protocol: Record<string, TargetMetrics>
  percentiles: number[]
}

export interface ReportEntry {
  name: string
  path: string
  timestamp: string
  metrics?: AggregatedMetrics
}

export interface LiveMetrics {
  total_requests: number
  elapsed_ms: number
  active_vus: number
  rps: number
  progress: number
  phase: string
  error_count: number
}

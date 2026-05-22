import { useState, useEffect, useCallback } from 'react'
import type { ReportEntry, AggregatedMetrics, LiveMetrics } from '../types'

const API_BASE = '/api'

async function fetchJSON<T>(url: string): Promise<T> {
  const res = await fetch(url)
  if (!res.ok) {
    throw new Error(`API error: ${res.status} ${res.statusText}`)
  }
  return res.json()
}

export function useReports() {
  const [reports, setReports] = useState<ReportEntry[]>([])
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<string | null>(null)

  const load = useCallback(async () => {
    try {
      setLoading(true)
      const data = await fetchJSON<ReportEntry[]>(`${API_BASE}/reports`)
      setReports(data)
      setError(null)
    } catch (e) {
      setError(e instanceof Error ? e.message : 'Failed to load reports')
    } finally {
      setLoading(false)
    }
  }, [])

  useEffect(() => {
    load()
    const interval = setInterval(load, 5000)
    return () => clearInterval(interval)
  }, [load])

  return { reports, loading, error, reload: load }
}

export function useReport(name: string | undefined) {
  const [report, setReport] = useState<AggregatedMetrics | null>(null)
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<string | null>(null)

  useEffect(() => {
    if (!name) {
      setLoading(false)
      return
    }

    let cancelled = false

    async function load() {
      try {
        setLoading(true)
        const data = await fetchJSON<AggregatedMetrics>(`${API_BASE}/reports/${name}`)
        if (!cancelled) {
          setReport(data)
          setError(null)
        }
      } catch (e) {
        if (!cancelled) {
          setError(e instanceof Error ? e.message : 'Failed to load report')
        }
      } finally {
        if (!cancelled) {
          setLoading(false)
        }
      }
    }

    load()
    return () => { cancelled = true }
  }, [name])

  return { report, loading, error }
}

export function useLiveMetrics() {
  const [metrics, setMetrics] = useState<LiveMetrics | null>(null)
  const [connected, setConnected] = useState(false)

  useEffect(() => {
    // Poll for live metrics during a running test
    const interval = setInterval(async () => {
      try {
        const data = await fetchJSON<LiveMetrics>(`${API_BASE}/live`)
        setMetrics(data)
        setConnected(true)
      } catch {
        setConnected(false)
      }
    }, 1000)

    return () => clearInterval(interval)
  }, [])

  return { metrics, connected }
}

// Format helpers
export function formatDuration(ms: number): string {
  if (!ms || ms < 0) return '0ms'
  if (ms < 0.001) return (ms * 1_000_000).toFixed(0) + 'ns'
  if (ms < 1) return (ms * 1000).toFixed(0) + 'µs'
  if (ms < 1000) return ms.toFixed(2) + 'ms'
  return (ms / 1000).toFixed(2) + 's'
}

export function formatBytes(bytes: number): string {
  if (!bytes) return '0 B'
  const units = ['B', 'KB', 'MB', 'GB', 'TB']
  let i = 0
  let val = bytes
  while (val >= 1024 && i < units.length - 1) {
    val /= 1024
    i++
  }
  return val.toFixed(1) + ' ' + units[i]
}

export function formatNumber(n: number): string {
  return n.toLocaleString()
}

export function formatPercent(p: number): string {
  return p.toFixed(2) + '%'
}

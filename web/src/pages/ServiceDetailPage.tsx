import { useEffect, useState } from 'react'
import { useParams, Link } from 'react-router-dom'
import { api } from '../api/client'
import { StatusBadge } from '../components/StatusBadge'
import { HealthTimeline } from '../components/HealthTimeline'
import type { Service, HealthCheck } from '../types'

function formatTimeRange(since: string, until: string): string {
  const s = new Date(since)
  const u = new Date(until)
  const diffMin = Math.round((u.getTime() - s.getTime()) / 60000)
  const time = (d: Date) => d.toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' })
  return `${time(s)} — ${time(u)}, ${diffMin}m`
}

export function ServiceDetailPage() {
  const { id } = useParams<{ id: string }>()
  const [service, setService] = useState<Service | null>(null)
  const [latest, setLatest] = useState<HealthCheck | null>(null)
  const [checks, setChecks] = useState<HealthCheck[]>([])
  const [loading, setLoading] = useState(true)

  useEffect(() => {
    if (!id) return
    setLoading(true)
    Promise.all([
      api.get<{ service: Service; latest_health_check: HealthCheck | null }>(`/services/${id}`),
      api.get<HealthCheck[]>(`/services/${id}/health-checks`),
    ]).then(([detail, hcList]) => {
      setService(detail.service)
      setLatest(detail.latest_health_check)
      setChecks(hcList ?? [])
    }).catch(console.error).finally(() => setLoading(false))
  }, [id])

  if (loading) return <p className="text-text-secondary">Loading...</p>
  if (!service) return <p className="text-text-secondary">Service not found.</p>

  const deepResponse = latest?.RawResponse ? (typeof latest.RawResponse === 'string' ? JSON.parse(latest.RawResponse) : latest.RawResponse) : null

  return (
    <div>
      <Link to="/" className="text-sm text-accent hover:underline mb-4 inline-block">&larr; Back to services</Link>

      <div className="bg-bg-card rounded-lg border border-border-default p-6 mb-6">
        <div className="flex items-center justify-between mb-4">
          <h1 className="text-2xl font-semibold">{service.Name}</h1>
          {latest && <StatusBadge status={latest.EffectiveStatus} />}
        </div>

        <div className="grid grid-cols-2 gap-4 text-sm mb-4">
          <div><span className="text-text-secondary">Category:</span> <span className="ml-2">{service.Category || '—'}</span></div>
          <div><span className="text-text-secondary">Domain:</span> <span className="ml-2">{service.Domain}</span></div>
          <div><span className="text-text-secondary">Poll interval:</span> <span className="ml-2">{service.PollIntervalMinutes} min</span></div>
          <div><span className="text-text-secondary">Last checked:</span> <span className="ml-2">{latest ? new Date(latest.CheckedAt).toLocaleString() : '—'}</span></div>
        </div>

        {latest?.NeedVerify && (
          <div className="bg-status-need-verify/10 border border-status-need-verify/20 rounded px-4 py-2 text-sm mb-4">
            <span className="font-medium text-yellow-700">⚠ Need Verify</span>
            <span className="text-text-primary ml-2">{latest.NeedVerifyReason}</span>
          </div>
        )}

        <div className="mb-4">
          <h3 className="text-sm font-medium text-text-secondary mb-2">Health check history ({checks.length} checks)</h3>
          <HealthTimeline checks={checks} />
        </div>
      </div>

      {/* Dependencies */}
      {deepResponse?.dependencies && deepResponse.dependencies.length > 0 && (
        <div className="bg-bg-card rounded-lg border border-border-default p-6 mb-6">
          <h2 className="text-lg font-semibold mb-4">Dependencies</h2>
          <div className="divide-y divide-border-subtle">
            {deepResponse.dependencies.map((dep: any) => (
              <div key={dep.name} className="flex items-center justify-between py-2">
                <div>
                  <span className="font-medium">{dep.name}</span>
                  <span className="text-text-muted text-sm ml-2">({dep.type})</span>
                </div>
                <StatusBadge status={dep.status} />
              </div>
            ))}
          </div>
        </div>
      )}

      {/* API Metrics */}
      {deepResponse?.api_metrics?.endpoints && deepResponse.api_metrics.endpoints.length > 0 && (
        <div className="bg-bg-card rounded-lg border border-border-default p-6">
          <h2 className="text-lg font-semibold mb-4">API Metrics
            {deepResponse.api_metrics.since && deepResponse.api_metrics.until && (
              <span className="text-sm font-normal text-text-muted ml-2">
                ({formatTimeRange(deepResponse.api_metrics.since, deepResponse.api_metrics.until)})
              </span>
            )}
          </h2>
          <table className="w-full text-sm">
            <thead>
              <tr className="text-text-secondary border-b border-border-default">
                <th className="text-left py-2">Endpoint</th>
                <th className="text-right py-2">Total</th>
                <th className="text-right py-2">2xx</th>
                <th className="text-right py-2">4xx*</th>
                <th className="text-right py-2">5xx</th>
                <th className="text-right py-2">Success Rate</th>
              </tr>
            </thead>
            <tbody>
              {deepResponse.api_metrics.endpoints.map((ep: any) => {
                const successRate = ep.total > 0 ? (((ep.total - ep.status_5xx) / ep.total) * 100).toFixed(1) : '—'
                return (
                  <tr key={ep.path} className="border-b border-border-subtle">
                    <td className="py-2 font-mono text-xs">{ep.path}</td>
                    <td className="py-2 text-right">{ep.total}</td>
                    <td className="py-2 text-right text-green-600">{ep.status_2xx}</td>
                    <td className="py-2 text-right text-yellow-600">{ep.status_4xx}</td>
                    <td className="py-2 text-right text-red-600">{ep.status_5xx}</td>
                    <td className="py-2 text-right font-medium">{successRate}%</td>
                  </tr>
                )
              })}
            </tbody>
          </table>
          <p className="text-xs text-text-muted mt-2">*4xx not counted as failures in success rate</p>
        </div>
      )}
    </div>
  )
}

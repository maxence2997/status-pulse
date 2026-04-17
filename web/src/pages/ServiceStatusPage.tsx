import { useEffect, useState } from 'react'
import { Link } from 'react-router-dom'
import { api } from '../api/client'
import { StatusBadge } from '../components/StatusBadge'
import { HealthTimeline } from '../components/HealthTimeline'
import { Pagination } from '../components/Pagination'
import type { Service, HealthCheck, Incident, PaginatedResponse, ServiceStatus } from '../types'

interface ServiceWithHealth extends Service {
  latestStatus?: ServiceStatus
  checks: HealthCheck[]
}

export function ServiceStatusPage() {
  const [services, setServices] = useState<ServiceWithHealth[]>([])
  const [incidents, setIncidents] = useState<Incident[]>([])
  const [total, setTotal] = useState(0)
  const [limit, setLimit] = useState(10)
  const [offset, setOffset] = useState(0)
  const [loading, setLoading] = useState(true)

  useEffect(() => {
    setLoading(true)
    Promise.all([
      api.get<PaginatedResponse<Service>>(`/services?limit=${limit}&offset=${offset}`),
      api.get<Incident[]>('/incidents'),
    ]).then(async ([svcRes, incRes]) => {
      setTotal(svcRes.total)
      setIncidents(incRes ?? [])

      const withHealth = await Promise.all(
        (svcRes.data ?? []).map(async (svc) => {
          try {
            const checks = await api.get<HealthCheck[]>(`/services/${svc.ID}/health-checks`)
            return {
              ...svc,
              checks: checks ?? [],
              latestStatus: checks?.[0]?.EffectiveStatus,
            }
          } catch {
            return { ...svc, checks: [] }
          }
        })
      )
      setServices(withHealth)
    }).catch(console.error).finally(() => setLoading(false))
  }, [limit, offset])

  // Group by category.
  const grouped = services.reduce<Record<string, ServiceWithHealth[]>>((acc, svc) => {
    const cat = svc.Category || 'Uncategorized'
    ;(acc[cat] ??= []).push(svc)
    return acc
  }, {})

  const activeIncidents = incidents.filter((i) => i.Status !== 'resolved')

  return (
    <div>
      <h1 className="text-2xl font-semibold mb-6">Service Status</h1>

      {activeIncidents.length > 0 && (
        <div className="mb-6 space-y-2">
          {activeIncidents.map((incident) => (
            <div key={incident.ID} className="bg-status-unhealthy/10 border border-status-unhealthy/20 rounded-lg px-4 py-3">
              <div className="flex items-center gap-2 text-sm">
                <span className="font-medium text-red-700">{incident.Status.toUpperCase()}</span>
                <span className="text-text-primary">{incident.Title}</span>
                <span className="text-text-muted ml-auto">{new Date(incident.CreatedAt).toLocaleString()}</span>
              </div>
            </div>
          ))}
        </div>
      )}

      {loading ? (
        <p className="text-text-secondary">Loading...</p>
      ) : services.length === 0 ? (
        <p className="text-text-secondary">No services registered yet.</p>
      ) : (
        Object.entries(grouped).map(([category, svcs]) => (
          <div key={category} className="mb-8">
            <h2 className="text-sm font-medium text-text-secondary uppercase tracking-wide mb-3">{category}</h2>
            <div className="bg-bg-card rounded-lg border border-border-default divide-y divide-border-subtle">
              {svcs.map((svc) => (
                <Link
                  key={svc.ID}
                  to={`/services/${svc.ID}`}
                  className="flex items-center justify-between px-4 py-3 hover:bg-bg-secondary transition-colors first:rounded-t-lg last:rounded-b-lg"
                >
                  <div className="flex items-center gap-3">
                    <span className="font-medium text-text-primary">{svc.Name}</span>
                    {svc.latestStatus && <StatusBadge status={svc.latestStatus} />}
                  </div>
                  <HealthTimeline checks={svc.checks} />
                </Link>
              ))}
            </div>
          </div>
        ))
      )}

      <Pagination
        total={total}
        limit={limit}
        offset={offset}
        onPageChange={setOffset}
        onLimitChange={(l) => { setLimit(l); setOffset(0) }}
      />
    </div>
  )
}

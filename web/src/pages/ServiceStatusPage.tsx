import { useEffect, useRef, useState } from 'react'
import { api } from '../api/client'
import { useAuth } from '../hooks/useAuth'
import { StatusBadge } from '../components/StatusBadge'
import { HealthTimeline } from '../components/HealthTimeline'
import { Pagination } from '../components/Pagination'
import type { Service, HealthCheck, Incident, PaginatedResponse, ServiceStatus, NotificationSubscription } from '../types'

function formatTimeRange(since: string, until: string): string {
  const s = new Date(since)
  const u = new Date(until)
  const diffMin = Math.round((u.getTime() - s.getTime()) / 60000)
  const time = (d: Date) => d.toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' })
  return `${time(s)} — ${time(u)}, ${diffMin}m`
}

interface ServiceWithHealth extends Service {
  latestStatus?: ServiceStatus
  checks: HealthCheck[]
  latest?: HealthCheck | null
}

export function ServiceStatusPage() {
  const { email } = useAuth()
  const [services, setServices] = useState<ServiceWithHealth[]>([])
  const [incidents, setIncidents] = useState<Incident[]>([])
  const [subscriptions, setSubscriptions] = useState<NotificationSubscription[]>([])
  const [total, setTotal] = useState(0)
  const [limit, setLimit] = useState(10)
  const [offset, setOffset] = useState(0)
  const [loading, setLoading] = useState(true)
  const [expandedId, setExpandedId] = useState<string | null>(null)

  const loadSubscriptions = () => {
    if (!email) return
    api.get<NotificationSubscription[]>('/subscriptions')
      .then((res) => setSubscriptions(res ?? []))
      .catch(() => setSubscriptions([]))
  }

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
            const [checks, detail] = await Promise.all([
              api.get<HealthCheck[]>(`/services/${svc.ID}/health-checks`),
              api.get<{ service: Service; latest_health_check: HealthCheck | null }>(`/services/${svc.ID}`),
            ])
            return {
              ...svc,
              checks: checks ?? [],
              latestStatus: detail.latest_health_check?.EffectiveStatus,
              latest: detail.latest_health_check,
            }
          } catch {
            return { ...svc, checks: [], latest: null }
          }
        })
      )
      setServices(withHealth)
    }).catch(console.error).finally(() => setLoading(false))
  }, [limit, offset])

  useEffect(() => {
    loadSubscriptions()
  }, [email])

  const grouped = services.reduce<Record<string, ServiceWithHealth[]>>((acc, svc) => {
    const cat = svc.Category || 'Uncategorized'
    ;(acc[cat] ??= []).push(svc)
    return acc
  }, {})

  const activeIncidents = incidents.filter((i) => i.Status !== 'resolved')

  const toggle = (id: string) => {
    setExpandedId((prev) => (prev === id ? null : id))
  }

  const getSubscription = (serviceId: string) =>
    subscriptions.find((s) => s.EntityType === 'service' && s.EntityID === serviceId)

  const handleSubscribe = async (serviceId: string) => {
    try {
      await api.post('/subscriptions', { entity_type: 'service', entity_id: serviceId, channel: 'email' })
      loadSubscriptions()
    } catch (err: any) {
      alert(err.message)
    }
  }

  const handleUnsubscribe = async (subId: string) => {
    try {
      await api.del(`/subscriptions/${subId}`)
      loadSubscriptions()
    } catch (err: any) {
      alert(err.message)
    }
  }

  return (
    <div>
      <h1 className="text-2xl font-semibold mb-6">Service Status</h1>

      {activeIncidents.length > 0 && (
        <div className="mb-6 space-y-2">
          {activeIncidents.map((incident) => (
            <div key={incident.ID} className="bg-status-unhealthy/10 border border-status-unhealthy/20 rounded-lg px-4 py-3">
              <div className="flex items-center gap-2 text-sm">
                <span className="font-medium text-red-700 dark:text-red-400">{incident.Status.toUpperCase()}</span>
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
            <div className="bg-bg-card rounded-lg border border-border-default">
              {svcs.map((svc, i) => (
                <ServiceRow
                  key={svc.ID}
                  svc={svc}
                  expanded={expandedId === svc.ID}
                  onToggle={() => toggle(svc.ID)}
                  isLast={i === svcs.length - 1}
                  loggedIn={!!email}
                  subscription={getSubscription(svc.ID)}
                  onSubscribe={() => handleSubscribe(svc.ID)}
                  onUnsubscribe={(subId) => handleUnsubscribe(subId)}
                />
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

function ServiceRow({ svc, expanded, onToggle, isLast, loggedIn, subscription, onSubscribe, onUnsubscribe }: {
  svc: ServiceWithHealth
  expanded: boolean
  onToggle: () => void
  isLast: boolean
  loggedIn: boolean
  subscription?: NotificationSubscription
  onSubscribe: () => void
  onUnsubscribe: (subId: string) => void
}) {
  const contentRef = useRef<HTMLDivElement>(null)
  const [height, setHeight] = useState(0)

  useEffect(() => {
    if (contentRef.current) {
      setHeight(contentRef.current.scrollHeight)
    }
  }, [expanded, svc, subscription])

  const latest = svc.latest ?? svc.checks[svc.checks.length - 1] ?? null
  const latestResponseTime = latest?.ResponseTimeMs
  const deepResponse = latest?.RawResponse
    ? (typeof latest.RawResponse === 'string' ? JSON.parse(latest.RawResponse) : latest.RawResponse)
    : null

  return (
    <div className={!isLast && !expanded ? 'border-b border-border-subtle' : ''}>
      {/* Clickable header — two-line layout */}
      <button
        onClick={onToggle}
        className={`w-full px-4 py-3 hover:bg-bg-secondary/60 transition-colors text-left cursor-pointer
          ${expanded ? 'bg-bg-secondary/60' : ''}`}
      >
        {/* Line 1: name ... response time + status badge */}
        <div className="flex items-center gap-3 mb-2">
          <svg
            className={`w-3.5 h-3.5 text-text-muted flex-shrink-0 transition-transform duration-200 ${expanded ? 'rotate-90' : ''}`}
            fill="none" viewBox="0 0 24 24" stroke="currentColor" strokeWidth={2}
          >
            <path strokeLinecap="round" strokeLinejoin="round" d="M9 5l7 7-7 7" />
          </svg>
          <span className="font-medium text-text-primary">{svc.Name}</span>
          <span className="flex-1" />
          {latestResponseTime > 0 && (
            <span className={`text-xs font-mono ${latestResponseTime > 1000 ? 'text-red-500' : latestResponseTime > 500 ? 'text-yellow-600' : 'text-text-muted'}`}>
              {latestResponseTime}ms
            </span>
          )}
          {svc.latestStatus && <StatusBadge status={svc.latestStatus} />}
        </div>
        {/* Line 2: health timeline bar (full width) */}
        <div className="pl-6.5">
          <HealthTimeline checks={svc.checks} showTimeLabels />
        </div>
      </button>

      {/* Expandable detail panel */}
      <div
        style={{ height: expanded ? height : 0 }}
        className="overflow-hidden transition-[height] duration-300 ease-in-out"
      >
        <div ref={contentRef} className={`border-t border-border-subtle ${!isLast ? 'border-b border-border-subtle' : ''}`}>
          <div className="px-5 py-4 bg-bg-secondary/50 border-l-3 border-accent/40 shadow-inner">
            {/* Info grid */}
            <div className="grid grid-cols-4 gap-4 text-sm mb-4">
              <div>
                <span className="text-text-muted text-xs block">Domain</span>
                <span className="font-mono text-xs">{svc.Domain}</span>
              </div>
              <div>
                <span className="text-text-muted text-xs block">Poll Interval</span>
                <span>{svc.PollIntervalMinutes} min</span>
              </div>
              <div>
                <span className="text-text-muted text-xs block">Last Checked</span>
                <span className="text-xs">{latest ? new Date(latest.CheckedAt).toLocaleString() : '—'}</span>
              </div>
              <div>
                <span className="text-text-muted text-xs block">Category</span>
                <span>{svc.Category || '—'}</span>
              </div>
            </div>

            {/* Contradiction alert */}
            {latest?.NeedVerify && (
              <AttentionBanner reason={latest.NeedVerifyReason} />
            )}

            {/* Dependencies + API Metrics side by side */}
            <div className="grid grid-cols-2 gap-4">
              {/* Dependencies */}
              {deepResponse?.dependencies && deepResponse.dependencies.length > 0 && (
                <div>
                  <span className="text-text-muted text-xs block mb-2">Dependencies</span>
                  <div className="space-y-1">
                    {deepResponse.dependencies.map((dep: any) => (
                      <div key={dep.name} className="flex items-center justify-between text-sm bg-bg-card rounded px-3 py-1.5 border border-border-subtle">
                        <span>
                          <span className="font-medium">{dep.name}</span>
                          <span className="text-text-muted text-xs ml-1.5">{dep.type}</span>
                        </span>
                        <StatusBadge status={dep.status} />
                      </div>
                    ))}
                  </div>
                </div>
              )}

              {/* API Metrics */}
              {deepResponse?.api_metrics?.endpoints && deepResponse.api_metrics.endpoints.length > 0 && (
                <div>
                  <span className="text-text-muted text-xs block mb-2">
                    API Metrics
                    {deepResponse.api_metrics.since && deepResponse.api_metrics.until && (
                      <span className="ml-1">({formatTimeRange(deepResponse.api_metrics.since, deepResponse.api_metrics.until)})</span>
                    )}
                  </span>
                  <table className="w-full text-xs">
                    <thead>
                      <tr className="text-text-muted">
                        <th className="text-left py-1 font-normal">Endpoint</th>
                        <th className="text-right py-1 font-normal">2xx</th>
                        <th className="text-right py-1 font-normal">4xx*</th>
                        <th className="text-right py-1 font-normal">5xx</th>
                        <th className="text-right py-1 font-normal">Rate</th>
                      </tr>
                    </thead>
                    <tbody>
                      {deepResponse.api_metrics.endpoints.map((ep: any) => {
                        const rate = ep.total > 0 ? (((ep.total - ep.status_5xx) / ep.total) * 100).toFixed(1) : '—'
                        return (
                          <tr key={ep.path} className="border-t border-border-subtle">
                            <td className="py-1 font-mono">{ep.path}</td>
                            <td className="py-1 text-right text-green-600">{ep.status_2xx}</td>
                            <td className="py-1 text-right text-yellow-600">{ep.status_4xx}</td>
                            <td className="py-1 text-right text-red-600">{ep.status_5xx}</td>
                            <td className="py-1 text-right font-medium">{rate}%</td>
                          </tr>
                        )
                      })}
                    </tbody>
                  </table>
                  <p className="text-[10px] text-text-muted mt-1">*4xx not counted as failures in success rate</p>
                </div>
              )}
            </div>

            {/* Subscribe / Unsubscribe button */}
            {loggedIn && (
              <div className="mt-4 pt-3 border-t border-border-subtle">
                <SubscribeButton
                  subscribed={!!subscription}
                  onSubscribe={onSubscribe}
                  onUnsubscribe={() => subscription && onUnsubscribe(subscription.ID)}
                />
              </div>
            )}
          </div>
        </div>
      </div>
    </div>
  )
}

function SubscribeButton({ subscribed, onSubscribe, onUnsubscribe }: {
  subscribed: boolean
  onSubscribe: () => void
  onUnsubscribe: () => void
}) {
  const [hovering, setHovering] = useState(false)
  const [animating, setAnimating] = useState(false)

  const handleClick = () => {
    setAnimating(true)
    setTimeout(() => setAnimating(false), 300)
    if (subscribed) {
      onUnsubscribe()
    } else {
      onSubscribe()
    }
  }

  if (subscribed) {
    return (
      <button
        onClick={handleClick}
        onMouseEnter={() => setHovering(true)}
        onMouseLeave={() => setHovering(false)}
        className={`inline-flex items-center gap-1.5 px-3.5 py-1.5 text-xs font-medium rounded-full border transition-all duration-200 ${
          animating ? 'scale-95' : ''
        } ${
          hovering
            ? 'border-red-300 dark:border-red-700 bg-red-50 dark:bg-red-950/50 text-red-600 dark:text-red-400'
            : 'border-accent/30 bg-accent/5 text-accent'
        }`}
      >
        {hovering ? (
          <>
            <svg className="w-3 h-3" fill="none" viewBox="0 0 24 24" stroke="currentColor" strokeWidth={2.5}>
              <path strokeLinecap="round" strokeLinejoin="round" d="M6 18L18 6M6 6l12 12" />
            </svg>
            Unsubscribe
          </>
        ) : (
          <>
            <svg className="w-3 h-3" fill="none" viewBox="0 0 24 24" stroke="currentColor" strokeWidth={2.5}>
              <path strokeLinecap="round" strokeLinejoin="round" d="M5 13l4 4L19 7" />
            </svg>
            Subscribed
          </>
        )}
      </button>
    )
  }

  return (
    <button
      onClick={handleClick}
      className={`inline-flex items-center gap-1.5 px-3.5 py-1.5 text-xs font-medium rounded-full bg-accent text-white hover:bg-accent-hover transition-all duration-200 ${
        animating ? 'scale-95' : ''
      }`}
    >
      <svg className="w-3 h-3" fill="none" viewBox="0 0 24 24" stroke="currentColor" strokeWidth={2.5}>
        <path strokeLinecap="round" strokeLinejoin="round" d="M15 17h5l-1.405-1.405A2.032 2.032 0 0118 14.158V11a6.002 6.002 0 00-4-5.659V5a2 2 0 10-4 0v.341C7.67 6.165 6 8.388 6 11v3.159c0 .538-.214 1.055-.595 1.436L4 17h5m6 0v1a3 3 0 11-6 0v-1m6 0H9" />
      </svg>
      Subscribe
    </button>
  )
}

function AttentionBanner({ reason }: { reason: string }) {
  // Parse: 'service reports "X", but reason1; reason2'
  const butIndex = reason.indexOf(', but ')
  let summary: string
  let details: string[] = []

  if (butIndex !== -1) {
    summary = reason.slice(0, butIndex)
    details = reason.slice(butIndex + 6).split(';').map((s) => s.trim()).filter(Boolean)
  } else {
    summary = reason
  }

  // Capitalize first letter.
  summary = summary.charAt(0).toUpperCase() + summary.slice(1)

  return (
    <div className="bg-amber-50 dark:bg-amber-950/50 border-l-4 border-status-need-verify rounded-r-lg px-4 py-3 mb-4">
      <div className="flex items-center gap-2 mb-1.5">
        <span className="text-base font-bold text-amber-800 dark:text-amber-300 tracking-wide">ATTENTION</span>
      </div>
      <p className="text-sm font-medium text-amber-900 dark:text-amber-200 mb-1">{summary}</p>
      {details.length > 0 && (
        <ul className="space-y-0.5 ml-1">
          {details.map((d, i) => (
            <li key={i} className="text-sm text-amber-800 dark:text-amber-300 flex items-center gap-2">
              <span className="text-[6px] text-amber-400 flex-shrink-0">&#9679;</span>
              <span>{d.charAt(0).toUpperCase() + d.slice(1)}</span>
            </li>
          ))}
        </ul>
      )}
    </div>
  )
}

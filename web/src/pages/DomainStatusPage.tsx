import { useEffect, useRef, useState } from 'react'
import { api } from '../api/client'
import { useAuth } from '../hooks/useAuth'
import { CertStatusBadge } from '../components/StatusBadge'
import { Pagination } from '../components/Pagination'
import type { Domain, DomainCertCheck, PaginatedResponse, NotificationSubscription } from '../types'
import type { CertDetail, CertChainItem } from '../types/cert'

function formatDate(iso: string): string {
  const d = new Date(iso)
  return `${d.getFullYear()}/${String(d.getMonth() + 1).padStart(2, '0')}/${String(d.getDate()).padStart(2, '0')}`
}

interface DomainWithCert extends Domain {
  latestCheck?: DomainCertCheck
}

export function DomainStatusPage() {
  const { email } = useAuth()
  const [domains, setDomains] = useState<DomainWithCert[]>([])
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
    api.get<PaginatedResponse<Domain>>(`/domains?limit=${limit}&offset=${offset}`)
      .then(async (res) => {
        setTotal(res.total)
        const withCerts = await Promise.all(
          (res.data ?? []).map(async (d) => {
            try {
              const checks = await api.get<DomainCertCheck[]>(`/domains/${d.ID}/cert-checks`)
              return { ...d, latestCheck: checks?.[0] }
            } catch {
              return d
            }
          })
        )
        setDomains(withCerts)
      })
      .catch(console.error)
      .finally(() => setLoading(false))
  }, [limit, offset])

  useEffect(() => {
    loadSubscriptions()
  }, [email])

  const toggle = (id: string) => {
    setExpandedId((prev) => (prev === id ? null : id))
  }

  const getSubscription = (domainId: string) =>
    subscriptions.find((s) => s.EntityType === 'domain' && s.EntityID === domainId)

  const handleSubscribe = async (domainId: string) => {
    try {
      await api.post('/subscriptions', { entity_type: 'domain', entity_id: domainId, channel: 'email' })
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
      <h1 className="text-2xl font-semibold mb-6">Domain Certificate Status</h1>

      {loading ? (
        <p className="text-text-secondary">Loading...</p>
      ) : domains.length === 0 ? (
        <p className="text-text-secondary">No domains monitored yet.</p>
      ) : (
        <div className="bg-bg-card rounded-lg border border-border-default">
          {domains.map((d, i) => (
            <DomainRow
              key={d.ID}
              domain={d}
              expanded={expandedId === d.ID}
              onToggle={() => toggle(d.ID)}
              isLast={i === domains.length - 1}
              loggedIn={!!email}
              subscription={getSubscription(d.ID)}
              onSubscribe={() => handleSubscribe(d.ID)}
              onUnsubscribe={(subId) => handleUnsubscribe(subId)}
            />
          ))}
        </div>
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

function DomainRow({ domain, expanded, onToggle, isLast, loggedIn, subscription, onSubscribe, onUnsubscribe }: {
  domain: DomainWithCert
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
  const [certDetail, setCertDetail] = useState<CertDetail | null>(null)
  const [detailLoading, setDetailLoading] = useState(false)
  const [detailError, setDetailError] = useState<string | null>(null)
  const fetchedRef = useRef(false)

  // Fetch cert detail on first expand.
  useEffect(() => {
    if (expanded && !fetchedRef.current) {
      fetchedRef.current = true
      setDetailLoading(true)
      api.get<CertDetail>(`/domains/${domain.ID}/cert-detail`)
        .then(setCertDetail)
        .catch((err) => setDetailError(err.message))
        .finally(() => setDetailLoading(false))
    }
  }, [expanded, domain.ID])

  // Recalculate height when content changes.
  useEffect(() => {
    if (contentRef.current) {
      setHeight(contentRef.current.scrollHeight)
    }
  }, [expanded, certDetail, detailLoading, detailError])

  const check = domain.latestCheck
  const daysRemaining = check?.ExpiresAt
    ? Math.ceil((new Date(check.ExpiresAt).getTime() - Date.now()) / 86400000)
    : null

  return (
    <div className={!isLast && !expanded ? 'border-b border-border-subtle' : ''}>
      <button
        onClick={onToggle}
        className={`w-full flex items-center justify-between px-4 py-3 hover:bg-bg-secondary/60 transition-colors text-left cursor-pointer
          ${expanded ? 'bg-bg-secondary/60' : ''}`}
      >
        <div className="flex items-center gap-3">
          <svg
            className={`w-3.5 h-3.5 text-text-muted transition-transform duration-200 ${expanded ? 'rotate-90' : ''}`}
            fill="none" viewBox="0 0 24 24" stroke="currentColor" strokeWidth={2}
          >
            <path strokeLinecap="round" strokeLinejoin="round" d="M9 5l7 7-7 7" />
          </svg>
          <span className="font-medium text-text-primary">{domain.Domain}</span>
          {check && (
            <span className="text-sm text-text-muted">
              {check.ExpiresAt
                ? daysRemaining !== null && daysRemaining < 0
                  ? `Expired ${formatDate(check.ExpiresAt)}`
                  : `Expires ${formatDate(check.ExpiresAt)}`
                : check.ErrorMsg || 'Unknown'}
            </span>
          )}
        </div>
        <div className="flex items-center gap-3">
          {daysRemaining !== null && (
            <span className={`text-sm font-medium ${daysRemaining <= 0 ? 'text-red-700' : daysRemaining <= 7 ? 'text-red-600' : daysRemaining <= 30 ? 'text-yellow-600' : 'text-green-600'}`}>
              {daysRemaining <= 0 ? `${Math.abs(daysRemaining)}d ago` : `${daysRemaining}d`}
            </span>
          )}
          {check && <CertStatusBadge status={check.Status} />}
        </div>
      </button>

      <div
        style={{ height: expanded ? height : 0 }}
        className="overflow-hidden transition-[height] duration-300 ease-in-out"
      >
        <div ref={contentRef} className={`border-t border-border-subtle ${!isLast ? 'border-b border-border-subtle' : ''}`}>
          <div className="px-5 py-4 bg-bg-secondary/50 border-l-3 border-accent/40 shadow-inner">
            {/* Cert status alerts */}
            {check?.Status === 'error' && check.ErrorMsg && (
              <div className="bg-red-50 dark:bg-red-950/50 border-l-4 border-red-500 rounded-r-lg px-4 py-3 mb-4">
                <div className="flex items-center gap-2 mb-1">
                  <span className="text-base font-bold text-red-800 dark:text-red-300 tracking-wide">ERROR</span>
                </div>
                <p className="text-sm text-red-900 dark:text-red-200">{check.ErrorMsg}</p>
              </div>
            )}
            {check?.Status === 'expired' && (
              <div className="bg-red-50 dark:bg-red-950/50 border-l-4 border-red-500 rounded-r-lg px-4 py-3 mb-4">
                <div className="flex items-center gap-2 mb-1">
                  <span className="text-base font-bold text-red-800 dark:text-red-300 tracking-wide">EXPIRED</span>
                </div>
                <p className="text-sm text-red-900 dark:text-red-200">
                  Certificate expired {check.ExpiresAt ? `on ${formatDate(check.ExpiresAt)}` : ''}
                  {daysRemaining !== null && daysRemaining < 0 ? ` (${Math.abs(daysRemaining)} days ago)` : ''}.
                  Renew immediately to avoid service disruption.
                </p>
              </div>
            )}
            {check?.Status === 'critical' && (
              <div className="bg-amber-50 dark:bg-amber-950/50 border-l-4 border-status-need-verify rounded-r-lg px-4 py-3 mb-4">
                <div className="flex items-center gap-2 mb-1">
                  <span className="text-base font-bold text-amber-800 dark:text-amber-300 tracking-wide">ATTENTION</span>
                </div>
                <p className="text-sm text-amber-900 dark:text-amber-200">
                  Certificate expires {check.ExpiresAt ? `on ${formatDate(check.ExpiresAt)}` : ''} — only {daysRemaining} days remaining. Plan renewal soon.
                </p>
              </div>
            )}

            {/* Loading */}
            {detailLoading && (
              <div className="flex items-center gap-3 py-4">
                <div className="w-4 h-4 border-2 border-accent border-t-transparent rounded-full animate-spin" />
                <span className="text-text-secondary text-sm">Checking TLS certificate...</span>
              </div>
            )}

            {/* Live check error */}
            {detailError && (
              <div className="bg-red-50 dark:bg-red-950/50 border-l-4 border-red-500 rounded-r-lg px-4 py-3 mb-4">
                <div className="flex items-center gap-2 mb-1">
                  <span className="text-base font-bold text-red-800 dark:text-red-300 tracking-wide">CONNECTION FAILED</span>
                </div>
                <p className="text-sm text-red-900 dark:text-red-200">{detailError}</p>
              </div>
            )}

            {certDetail && (
              <>
                {/* Connection info */}
                <div className="grid grid-cols-5 gap-3 text-sm mb-4">
                  <InfoCell label="IP" value={certDetail.ip} mono />
                  <InfoCell label="Protocol" value={certDetail.protocol} mono />
                  <InfoCell label="Cipher" value={certDetail.cipher_suite} mono className="col-span-2" />
                  <InfoCell label="Chain" value={certDetail.chain_valid ? 'Valid' : 'Invalid'} />
                </div>

                {certDetail.chain_error && (
                  <p className="text-sm text-red-600 dark:text-red-400 bg-red-50 dark:bg-red-950/50 rounded px-3 py-2 mb-4">{certDetail.chain_error}</p>
                )}

                {/* Certificate chain — compact */}
                <div className="space-y-2 mb-4">
                  <span className="text-text-muted text-xs block">Certificate Chain ({certDetail.chain.length})</span>
                  {certDetail.chain.map((cert, i) => (
                    <CompactCertCard key={i} cert={cert} index={i} total={certDetail.chain.length} />
                  ))}
                </div>
              </>
            )}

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

function InfoCell({ label, value, mono, className }: { label: string; value: string; mono?: boolean; className?: string }) {
  return (
    <div className={className}>
      <span className="text-text-muted text-xs block">{label}</span>
      <span className={`text-xs ${mono ? 'font-mono' : ''}`}>{value}</span>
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

function CompactCertCard({ cert, index, total }: { cert: CertChainItem; index: number; total: number }) {
  const label = index === 0 ? 'Leaf' : index === total - 1 ? 'Root' : 'Intermediate'
  const now = Date.now()
  const notAfter = new Date(cert.not_after).getTime()
  const isExpired = now > notAfter
  const daysRemaining = Math.ceil((notAfter - now) / 86400000)

  return (
    <div className="bg-bg-card rounded border border-border-subtle px-3 py-2">
      <div className="flex items-center justify-between mb-1">
        <div className="flex items-center gap-2">
          <span className="text-[10px] font-medium text-text-muted bg-bg-secondary border border-border-default rounded-full px-1.5 py-0.5">
            {label}
          </span>
          {cert.is_ca && <span className="text-[10px] bg-accent/10 text-accent rounded px-1 py-0.5">CA</span>}
          <span className="font-mono text-xs text-text-primary break-all">{cert.subject}</span>
        </div>
        {index === 0 && (
          <span className={`text-[10px] font-medium whitespace-nowrap ml-2 ${isExpired ? 'text-red-600' : 'text-green-600'}`}>
            {isExpired ? 'EXPIRED' : `${daysRemaining}d`}
          </span>
        )}
      </div>
      <div className="flex items-center gap-4 text-[11px] text-text-muted">
        <span>{cert.signature_algorithm}</span>
        <span>{cert.public_key_algorithm} {cert.public_key_bits}b</span>
        <span>Valid: {formatDate(cert.not_before)} — {formatDate(cert.not_after)}</span>
        {cert.dns_names && cert.dns_names.length > 0 && (
          <span className="font-mono">{cert.dns_names.join(', ')}</span>
        )}
      </div>
    </div>
  )
}

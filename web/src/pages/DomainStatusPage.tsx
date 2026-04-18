import { useEffect, useState } from 'react'
import { Link } from 'react-router-dom'
import { api } from '../api/client'
import { CertStatusBadge } from '../components/StatusBadge'
import { Pagination } from '../components/Pagination'
import type { Domain, DomainCertCheck, PaginatedResponse } from '../types'

interface DomainWithCert extends Domain {
  latestCheck?: DomainCertCheck
}

export function DomainStatusPage() {
  const [domains, setDomains] = useState<DomainWithCert[]>([])
  const [total, setTotal] = useState(0)
  const [limit, setLimit] = useState(10)
  const [offset, setOffset] = useState(0)
  const [loading, setLoading] = useState(true)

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

  return (
    <div>
      <h1 className="text-2xl font-semibold mb-6">Domain Certificate Status</h1>

      {loading ? (
        <p className="text-text-secondary">Loading...</p>
      ) : domains.length === 0 ? (
        <p className="text-text-secondary">No domains monitored yet.</p>
      ) : (
        <div className="bg-bg-card rounded-lg border border-border-default divide-y divide-border-subtle">
          {domains.map((d) => {
            const check = d.latestCheck
            const daysRemaining = check?.ExpiresAt
              ? Math.ceil((new Date(check.ExpiresAt).getTime() - Date.now()) / (1000 * 60 * 60 * 24))
              : null

            return (
              <Link key={d.ID} to={`/domains/${d.ID}`} className="px-4 py-3 flex items-center justify-between hover:bg-bg-secondary transition-colors block">
                <div>
                  <span className="font-medium text-text-primary">{d.Domain}</span>
                  {check && (
                    <span className="text-sm text-text-muted ml-3">
                      {check.ExpiresAt
                        ? `Expires ${new Date(check.ExpiresAt).toLocaleDateString()}`
                        : check.ErrorMsg || 'Unknown'}
                    </span>
                  )}
                </div>
                <div className="flex items-center gap-3">
                  {daysRemaining !== null && (
                    <span className={`text-sm font-medium ${daysRemaining <= 7 ? 'text-red-600' : daysRemaining <= 30 ? 'text-yellow-600' : 'text-green-600'}`}>
                      {daysRemaining}d
                    </span>
                  )}
                  {check && <CertStatusBadge status={check.Status} />}
                </div>
              </Link>
            )
          })}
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

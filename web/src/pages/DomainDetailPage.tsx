import { useEffect, useState } from 'react'
import { useParams, Link } from 'react-router-dom'
import { api } from '../api/client'
import { CertStatusBadge } from '../components/StatusBadge'
import type { Domain, DomainCertCheck } from '../types'
import type { CertDetail, CertChainItem } from '../types/cert'

export function DomainDetailPage() {
  const { id } = useParams<{ id: string }>()
  const [domain, setDomain] = useState<Domain | null>(null)
  const [certChecks, setCertChecks] = useState<DomainCertCheck[]>([])
  const [certDetail, setCertDetail] = useState<CertDetail | null>(null)
  const [loading, setLoading] = useState(true)
  const [detailLoading, setDetailLoading] = useState(false)
  const [detailError, setDetailError] = useState<string | null>(null)

  useEffect(() => {
    if (!id) return
    setLoading(true)
    Promise.all([
      api.get<Domain>(`/domains/${id}`),
      api.get<DomainCertCheck[]>(`/domains/${id}/cert-checks`),
    ]).then(([d, checks]) => {
      setDomain(d)
      setCertChecks(checks ?? [])
    }).catch(console.error).finally(() => setLoading(false))
  }, [id])

  const fetchDetail = () => {
    if (!id) return
    setDetailLoading(true)
    setDetailError(null)
    api.get<CertDetail>(`/domains/${id}/cert-detail`)
      .then(setCertDetail)
      .catch((err) => setDetailError(err.message))
      .finally(() => setDetailLoading(false))
  }

  // Auto-fetch detail on load.
  useEffect(() => {
    if (domain) fetchDetail()
  }, [domain])

  if (loading) return <p className="text-text-secondary">Loading...</p>
  if (!domain) return <p className="text-text-secondary">Domain not found.</p>

  const latestCheck = certChecks[0]
  const daysRemaining = latestCheck?.ExpiresAt
    ? Math.ceil((new Date(latestCheck.ExpiresAt).getTime() - Date.now()) / 86400000)
    : null

  return (
    <div>
      <Link to="/domains" className="text-sm text-accent hover:underline mb-4 inline-block">&larr; Back to domains</Link>

      {/* Domain header */}
      <div className="bg-bg-card rounded-lg border border-border-default p-6 mb-6">
        <div className="flex items-center justify-between mb-2">
          <h1 className="text-2xl font-semibold font-mono">{domain.Domain}</h1>
          {latestCheck && <CertStatusBadge status={latestCheck.Status} />}
        </div>
        {daysRemaining !== null && (
          <p className="text-sm text-text-secondary">
            Certificate expires in{' '}
            <span className={`font-semibold ${daysRemaining <= 7 ? 'text-red-600' : daysRemaining <= 30 ? 'text-yellow-600' : 'text-green-600'}`}>
              {daysRemaining} days
            </span>
            {latestCheck?.ExpiresAt && <span className="ml-1">({new Date(latestCheck.ExpiresAt).toLocaleDateString()})</span>}
          </p>
        )}
      </div>

      {/* Connection info */}
      {detailLoading && (
        <div className="bg-bg-card rounded-lg border border-border-default p-6 mb-6">
          <div className="flex items-center gap-3">
            <div className="w-4 h-4 border-2 border-accent border-t-transparent rounded-full animate-spin" />
            <span className="text-text-secondary">Checking TLS certificate...</span>
          </div>
        </div>
      )}

      {detailError && (
        <div className="bg-status-unhealthy/10 border border-status-unhealthy/20 rounded-lg p-4 mb-6">
          <span className="font-medium text-red-700">Connection failed:</span>
          <span className="text-text-primary ml-2">{detailError}</span>
        </div>
      )}

      {certDetail && (
        <>
          {/* Server info */}
          <div className="bg-bg-card rounded-lg border border-border-default p-6 mb-6">
            <h2 className="text-lg font-semibold mb-4">Connection</h2>
            <dl className="grid grid-cols-2 gap-x-8 gap-y-2 text-sm">
              <Row label="Server" value={certDetail.server_hostname} />
              <Row label="IP Address" value={certDetail.ip} />
              <Row label="Port" value={certDetail.port} />
              <Row label="Protocol" value={certDetail.protocol} mono />
              <Row label="Cipher Suite" value={certDetail.cipher_suite} mono />
              <Row label="Chain Valid" value={certDetail.chain_valid ? 'Yes' : 'No'} />
            </dl>
            {certDetail.chain_error && (
              <p className="mt-3 text-sm text-red-600 bg-red-50 rounded px-3 py-2">{certDetail.chain_error}</p>
            )}
          </div>

          {/* Certificate chain */}
          <div className="space-y-4 mb-6">
            <h2 className="text-lg font-semibold">Certificate Chain ({certDetail.chain.length})</h2>
            {certDetail.chain.map((cert, i) => (
              <CertCard key={i} cert={cert} index={i} total={certDetail.chain.length} />
            ))}
          </div>
        </>
      )}

      {/* Check history */}
      {certChecks.length > 0 && (
        <div className="bg-bg-card rounded-lg border border-border-default p-6">
          <h2 className="text-lg font-semibold mb-4">Check History</h2>
          <table className="w-full text-sm">
            <thead>
              <tr className="text-text-secondary border-b border-border-default">
                <th className="text-left py-2">Checked At</th>
                <th className="text-left py-2">Status</th>
                <th className="text-left py-2">Expires At</th>
                <th className="text-left py-2">Error</th>
              </tr>
            </thead>
            <tbody>
              {certChecks.slice(0, 20).map((c) => (
                <tr key={c.ID} className="border-b border-border-subtle">
                  <td className="py-2">{new Date(c.CheckedAt).toLocaleString()}</td>
                  <td className="py-2"><CertStatusBadge status={c.Status} /></td>
                  <td className="py-2">{c.ExpiresAt ? new Date(c.ExpiresAt).toLocaleDateString() : '—'}</td>
                  <td className="py-2 text-red-600 text-xs">{c.ErrorMsg || '—'}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
    </div>
  )
}

function Row({ label, value, mono }: { label: string; value: string; mono?: boolean }) {
  return (
    <>
      <dt className="text-text-secondary">{label}</dt>
      <dd className={mono ? 'font-mono text-xs' : ''}>{value}</dd>
    </>
  )
}

function CertCard({ cert, index, total }: { cert: CertChainItem; index: number; total: number }) {
  const label = index === 0 ? 'Leaf (Server)' : index === total - 1 ? 'Root CA' : 'Intermediate'
  const now = Date.now()
  const notAfter = new Date(cert.not_after).getTime()
  const notBefore = new Date(cert.not_before).getTime()
  const isExpired = now > notAfter
  const isNotYetValid = now < notBefore
  const daysRemaining = Math.ceil((notAfter - now) / 86400000)

  return (
    <div className="bg-bg-card rounded-lg border border-border-default overflow-hidden">
      {/* Header with chain connector */}
      <div className="px-4 py-3 bg-bg-secondary border-b border-border-default flex items-center justify-between">
        <div className="flex items-center gap-3">
          <span className="text-xs font-medium text-text-muted bg-bg-card border border-border-default rounded-full px-2 py-0.5">
            {index + 1}
          </span>
          <span className="font-medium text-sm">{label}</span>
          {cert.is_ca && <span className="text-xs bg-accent/10 text-accent rounded px-1.5 py-0.5">CA</span>}
        </div>
        {index === 0 && (
          <span className={`text-xs font-medium ${isExpired ? 'text-red-600' : isNotYetValid ? 'text-yellow-600' : 'text-green-600'}`}>
            {isExpired ? 'EXPIRED' : isNotYetValid ? 'NOT YET VALID' : `${daysRemaining}d remaining`}
          </span>
        )}
      </div>

      <div className="p-4">
        <dl className="grid grid-cols-[140px_1fr] gap-x-4 gap-y-2 text-sm">
          <dt className="text-text-secondary">Subject</dt>
          <dd className="font-mono text-xs break-all">{cert.subject}</dd>

          <dt className="text-text-secondary">Issuer</dt>
          <dd className="font-mono text-xs break-all">{cert.issuer}</dd>

          <dt className="text-text-secondary">Serial Number</dt>
          <dd className="font-mono text-xs break-all">{cert.serial_number}</dd>

          <dt className="text-text-secondary">Valid From</dt>
          <dd>{new Date(cert.not_before).toUTCString()}</dd>

          <dt className="text-text-secondary">Valid Until</dt>
          <dd className={isExpired ? 'text-red-600 font-medium' : ''}>
            {new Date(cert.not_after).toUTCString()}
          </dd>

          <dt className="text-text-secondary">Signature</dt>
          <dd className="font-mono text-xs">{cert.signature_algorithm}</dd>

          <dt className="text-text-secondary">Public Key</dt>
          <dd className="font-mono text-xs">{cert.public_key_algorithm} {cert.public_key_bits} bits</dd>

          {cert.dns_names && cert.dns_names.length > 0 && (
            <>
              <dt className="text-text-secondary">SANs</dt>
              <dd>
                <div className="flex flex-wrap gap-1">
                  {cert.dns_names.map((name) => (
                    <span key={name} className="font-mono text-xs bg-bg-secondary border border-border-default rounded px-1.5 py-0.5">
                      {name}
                    </span>
                  ))}
                </div>
              </dd>
            </>
          )}
        </dl>
      </div>
    </div>
  )
}

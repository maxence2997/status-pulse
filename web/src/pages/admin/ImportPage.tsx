import { useState } from 'react'
import { api } from '../../api/client'
import type { ImportResult } from '../../types'

export function ImportPage() {
  const [result, setResult] = useState<ImportResult | null>(null)
  const [loading, setLoading] = useState(false)

  const handleUpload = async (type: 'services' | 'domains', file: File) => {
    setLoading(true)
    setResult(null)
    try {
      const res = await api.upload<ImportResult>(`/import/${type}`, file)
      setResult(res)
    } catch (err: any) {
      alert(err.message)
    } finally {
      setLoading(false)
    }
  }

  return (
    <div>
      <h1 className="text-2xl font-semibold mb-6">Bulk Import</h1>

      <div className="grid grid-cols-2 gap-6 mb-6">
        <ImportCard title="Import Services" description="CSV: name, category, domain, poll_interval_minutes, notify_emails (;-separated)" onUpload={(f) => handleUpload('services', f)} loading={loading} />
        <ImportCard title="Import Domains" description="CSV: domain, notify_emails (;-separated)" onUpload={(f) => handleUpload('domains', f)} loading={loading} />
      </div>

      {result && (
        <div className="bg-bg-card border border-border-default rounded-lg p-6">
          <h2 className="text-lg font-semibold mb-3">Import Result</h2>
          <div className="grid grid-cols-3 gap-4 text-center mb-4">
            <div className="bg-status-healthy/10 rounded-lg p-3">
              <div className="text-2xl font-bold text-green-700">{result.success}</div>
              <div className="text-sm text-text-secondary">Success</div>
            </div>
            <div className="bg-status-unhealthy/10 rounded-lg p-3">
              <div className="text-2xl font-bold text-red-700">{result.failed}</div>
              <div className="text-sm text-text-secondary">Failed</div>
            </div>
            <div className="bg-gray-100 rounded-lg p-3">
              <div className="text-2xl font-bold text-gray-700">{result.skipped}</div>
              <div className="text-sm text-text-secondary">Skipped</div>
            </div>
          </div>
          {result.errors && result.errors.length > 0 && (
            <div className="text-sm">
              <h3 className="font-medium mb-2">Errors:</h3>
              {result.errors.map((e, i) => (
                <div key={i} className="text-red-600">Row {e.row}: {e.reason}</div>
              ))}
            </div>
          )}
        </div>
      )}
    </div>
  )
}

function ImportCard({ title, description, onUpload, loading }: { title: string; description: string; onUpload: (file: File) => void; loading: boolean }) {
  return (
    <div className="bg-bg-card border border-border-default rounded-lg p-4">
      <h3 className="font-medium mb-2">{title}</h3>
      <p className="text-sm text-text-muted mb-3">{description}</p>
      <input
        type="file"
        accept=".csv,.json"
        disabled={loading}
        onChange={(e) => { if (e.target.files?.[0]) onUpload(e.target.files[0]) }}
        className="text-sm"
      />
    </div>
  )
}

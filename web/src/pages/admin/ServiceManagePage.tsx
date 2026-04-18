import { useEffect, useState } from 'react'
import { api } from '../../api/client'
import { Pagination } from '../../components/Pagination'
import type { Service, PaginatedResponse } from '../../types'

const PREDEFINED_CATEGORIES = ['backend', 'frontend']

type CheckState = { status: 'idle' } | { status: 'checking' } | { status: 'ok'; info: string } | { status: 'error'; message: string }

export function ServiceManagePage() {
  const [services, setServices] = useState<Service[]>([])
  const [total, setTotal] = useState(0)
  const [limit, setLimit] = useState(10)
  const [offset, setOffset] = useState(0)
  const [showForm, setShowForm] = useState(false)
  const [editing, setEditing] = useState<Service | null>(null)
  const [form, setForm] = useState({ name: '', category: '', customCategory: '', domain: '', pollInterval: '5' })
  const [checkState, setCheckState] = useState<CheckState>({ status: 'idle' })

  const isCustomCategory = form.category === '__other'
  const effectiveCategory = isCustomCategory ? form.customCategory : form.category

  const load = () => {
    api.get<PaginatedResponse<Service>>(`/services?limit=${limit}&offset=${offset}`)
      .then((res) => { setServices(res.data ?? []); setTotal(res.total) })
      .catch(console.error)
  }

  useEffect(load, [limit, offset])

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault()
    const data = {
      name: form.name,
      category: effectiveCategory,
      domain: form.domain,
      poll_interval_minutes: parseInt(form.pollInterval),
    }
    try {
      if (editing) {
        await api.put(`/services/${editing.ID}`, data)
      } else {
        await api.post('/services', data)
      }
      resetForm()
      load()
    } catch (err: any) {
      alert(err.message)
    }
  }

  const handleDelete = async (id: string) => {
    if (!confirm('Delete this service?')) return
    try {
      await api.del(`/services/${id}`)
      load()
    } catch (err: any) {
      alert(err.message)
    }
  }

  const resetForm = () => {
    setShowForm(false)
    setEditing(null)
    setForm({ name: '', category: '', customCategory: '', domain: '', pollInterval: '5' })
    setCheckState({ status: 'idle' })
  }

  const runCheck = async () => {
    if (!form.domain) return
    setCheckState({ status: 'checking' })
    try {
      const res = await api.post<{ ok: boolean; error?: string; health_response?: { service: string; version: string; status: string } }>('/services/check', { hostname: form.domain })
      if (res.ok && res.health_response) {
        setCheckState({ status: 'ok', info: `Connected \u2014 ${res.health_response.service} v${res.health_response.version}, ${res.health_response.status}` })
      } else {
        setCheckState({ status: 'error', message: res.error || 'Check failed' })
      }
    } catch (err: any) {
      setCheckState({ status: 'error', message: err.message || 'Check failed' })
    }
  }

  const handleHostnameChange = (value: string) => {
    setForm({ ...form, domain: value })
    if (checkState.status !== 'idle') setCheckState({ status: 'idle' })
  }

  const startEdit = (s: Service) => {
    const isPredefined = PREDEFINED_CATEGORIES.includes(s.Category)
    setEditing(s)
    setForm({
      name: s.Name,
      category: isPredefined ? s.Category : '__other',
      customCategory: isPredefined ? '' : s.Category,
      domain: s.Domain,
      pollInterval: String(s.PollIntervalMinutes),
    })
    setShowForm(true)
  }

  return (
    <div>
      <div className="flex items-center justify-between mb-6">
        <h1 className="text-2xl font-semibold">Manage Services</h1>
        <button
          onClick={() => { setShowForm(true); setEditing(null); setForm({ name: '', category: '', customCategory: '', domain: '', pollInterval: '5' }) }}
          className="px-4 py-2 bg-accent text-white rounded-lg text-sm hover:bg-accent-hover transition-colors"
        >
          Add Service
        </button>
      </div>

      {showForm && (
        <form onSubmit={handleSubmit} className="bg-bg-card border border-border-default rounded-lg p-4 mb-6 space-y-3">
          <div className="grid grid-cols-2 gap-3">
            <div>
              <label className="block text-sm text-text-secondary mb-1">Name</label>
              <input type="text" value={form.name} onChange={(e) => setForm({ ...form, name: e.target.value })}
                className="w-full border border-border-default rounded px-3 py-2 text-sm bg-bg-primary" required />
            </div>
            <div>
              <label className="block text-sm text-text-secondary mb-1">Category</label>
              <select value={form.category} onChange={(e) => setForm({ ...form, category: e.target.value, customCategory: '' })}
                className="w-full border border-border-default rounded px-3 py-2 text-sm bg-bg-primary" required>
                <option value="">Select...</option>
                {PREDEFINED_CATEGORIES.map((c) => (
                  <option key={c} value={c}>{c}</option>
                ))}
                <option value="__other">Other (custom)</option>
              </select>
              {isCustomCategory && (
                <input type="text" value={form.customCategory}
                  onChange={(e) => setForm({ ...form, customCategory: e.target.value })}
                  className="w-full border border-border-default rounded px-3 py-2 text-sm bg-bg-primary mt-2"
                  placeholder="Enter custom category" required />
              )}
            </div>
            <div>
              <label className="block text-sm text-text-secondary mb-1">Hostname</label>
              <div className="flex gap-2">
                <input type="text" value={form.domain} onChange={(e) => handleHostnameChange(e.target.value)}
                  className="flex-1 border border-border-default rounded px-3 py-2 text-sm bg-bg-primary"
                  placeholder="example.com or 10.0.0.1:8080" required />
                {!editing && (
                  <button type="button" onClick={runCheck} disabled={!form.domain || checkState.status === 'checking'}
                    className="px-3 py-2 border border-border-default rounded text-sm hover:bg-bg-card disabled:opacity-50">
                    {checkState.status === 'checking' ? 'Checking...' : 'Check'}
                  </button>
                )}
              </div>
              {checkState.status === 'ok' && (
                <p className="text-xs text-green-600 mt-1">{'\u2705'} {checkState.info}</p>
              )}
              {checkState.status === 'error' && (
                <p className="text-xs text-red-600 mt-1">{'\u274C'} {checkState.message}</p>
              )}
            </div>
            <div>
              <label className="block text-sm text-text-secondary mb-1">Poll Interval (min)</label>
              <select value={form.pollInterval} onChange={(e) => setForm({ ...form, pollInterval: e.target.value })}
                className="w-full border border-border-default rounded px-3 py-2 text-sm bg-bg-primary">
                {[1,2,3,5,10,15].map((n) => <option key={n} value={n}>{n}</option>)}
              </select>
            </div>
          </div>
          <div className="flex gap-2">
            <button type="submit" disabled={!editing && checkState.status !== 'ok'}
              className="px-4 py-2 bg-accent text-white rounded text-sm hover:bg-accent-hover disabled:opacity-50">
              {editing ? 'Update' : 'Create'}
            </button>
            <button type="button" onClick={resetForm} className="px-4 py-2 border border-border-default rounded text-sm">Cancel</button>
          </div>
          {!editing && (
            <p className="text-xs text-text-muted">Creating a service will auto-link domain monitoring.</p>
          )}
        </form>
      )}

      <div className="bg-bg-card rounded-lg border border-border-default divide-y divide-border-subtle">
        {services.map((s) => (
          <div key={s.ID} className="px-4 py-3 flex items-center justify-between">
            <div>
              <span className="font-medium">{s.Name}</span>
              <span className="text-sm text-text-muted ml-2">{s.Category} — {s.Domain} — {s.PollIntervalMinutes}m</span>
            </div>
            <div className="flex gap-2">
              <button onClick={() => startEdit(s)} className="text-sm text-accent hover:underline">Edit</button>
              <button onClick={() => handleDelete(s.ID)} className="text-sm text-red-600 hover:underline">Delete</button>
            </div>
          </div>
        ))}
        {services.length === 0 && <p className="px-4 py-6 text-text-muted text-center">No services</p>}
      </div>

      <Pagination total={total} limit={limit} offset={offset} onPageChange={setOffset} onLimitChange={(l) => { setLimit(l); setOffset(0) }} />
    </div>
  )
}

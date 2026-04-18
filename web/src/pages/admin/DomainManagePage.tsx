import { useEffect, useState } from 'react'
import { api } from '../../api/client'
import { Pagination } from '../../components/Pagination'
import type { Domain, PaginatedResponse } from '../../types'

export function DomainManagePage() {
  const [domains, setDomains] = useState<Domain[]>([])
  const [total, setTotal] = useState(0)
  const [limit, setLimit] = useState(10)
  const [offset, setOffset] = useState(0)
  const [showForm, setShowForm] = useState(false)
  const [editing, setEditing] = useState<Domain | null>(null)
  const [form, setForm] = useState({ domain: '' })

  const load = () => {
    api.get<PaginatedResponse<Domain>>(`/domains?limit=${limit}&offset=${offset}`)
      .then((res) => { setDomains(res.data ?? []); setTotal(res.total) })
      .catch(console.error)
  }

  useEffect(load, [limit, offset])

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault()
    const data = {
      domain: form.domain,
    }
    try {
      if (editing) {
        await api.put(`/domains/${editing.ID}`, data)
      } else {
        await api.post('/domains', data)
      }
      setShowForm(false)
      setEditing(null)
      setForm({ domain: '' })
      load()
    } catch (err: any) {
      alert(err.message)
    }
  }

  const handleDelete = async (id: string) => {
    if (!confirm('Delete this domain?')) return
    try {
      await api.del(`/domains/${id}`)
      load()
    } catch (err: any) {
      alert(err.message)
    }
  }

  const startEdit = (d: Domain) => {
    setEditing(d)
    setForm({ domain: d.Domain })
    setShowForm(true)
  }

  return (
    <div>
      <div className="flex items-center justify-between mb-6">
        <h1 className="text-2xl font-semibold">Manage Domains</h1>
        <button
          onClick={() => { setShowForm(true); setEditing(null); setForm({ domain: '' }) }}
          className="px-4 py-2 bg-accent text-white rounded-lg text-sm hover:bg-accent-hover transition-colors"
        >
          Add Domain
        </button>
      </div>

      {showForm && (
        <form onSubmit={handleSubmit} className="bg-bg-card border border-border-default rounded-lg p-4 mb-6 space-y-3">
          <div>
            <label className="block text-sm text-text-secondary mb-1">Domain</label>
            <input
              type="text" value={form.domain} onChange={(e) => setForm({ ...form, domain: e.target.value })}
              className="w-full border border-border-default rounded px-3 py-2 text-sm bg-bg-primary"
              placeholder="example.com" required
            />
          </div>
          <div className="flex gap-2">
            <button type="submit" className="px-4 py-2 bg-accent text-white rounded text-sm hover:bg-accent-hover">
              {editing ? 'Update' : 'Create'}
            </button>
            <button type="button" onClick={() => { setShowForm(false); setEditing(null) }} className="px-4 py-2 border border-border-default rounded text-sm">
              Cancel
            </button>
          </div>
        </form>
      )}

      <div className="bg-bg-card rounded-lg border border-border-default divide-y divide-border-subtle">
        {domains.map((d) => (
          <div key={d.ID} className="px-4 py-3 flex items-center justify-between">
            <div>
              <span className="font-medium">{d.Domain}</span>
            </div>
            <div className="flex gap-2">
              <button onClick={() => startEdit(d)} className="text-sm text-accent hover:underline">Edit</button>
              <button onClick={() => handleDelete(d.ID)} className="text-sm text-red-600 hover:underline">Delete</button>
            </div>
          </div>
        ))}
        {domains.length === 0 && <p className="px-4 py-6 text-text-muted text-center">No domains</p>}
      </div>

      <Pagination total={total} limit={limit} offset={offset} onPageChange={setOffset} onLimitChange={(l) => { setLimit(l); setOffset(0) }} />
    </div>
  )
}

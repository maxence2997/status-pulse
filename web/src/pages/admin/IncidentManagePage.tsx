import { useEffect, useState } from 'react'
import { api } from '../../api/client'
import type { Incident, IncidentUpdate, Service, PaginatedResponse } from '../../types'

export function IncidentManagePage() {
  const [incidents, setIncidents] = useState<Incident[]>([])
  const [services, setServices] = useState<Service[]>([])
  const [showCreate, setShowCreate] = useState(false)
  const [selectedIncident, setSelectedIncident] = useState<{ incident: Incident; updates: IncidentUpdate[] } | null>(null)
  const [form, setForm] = useState({ title: '', description: '', serviceIds: [] as string[] })
  const [updateForm, setUpdateForm] = useState({ status: '', message: '' })

  const load = () => {
    api.get<Incident[]>('/incidents').then((res) => setIncidents(res ?? [])).catch(console.error)
    api.get<PaginatedResponse<Service>>('/services?limit=100').then((res) => setServices(res.data ?? [])).catch(console.error)
  }

  useEffect(load, [])

  const handleCreate = async (e: React.FormEvent) => {
    e.preventDefault()
    try {
      await api.post('/incidents', { title: form.title, description: form.description, service_ids: form.serviceIds })
      setShowCreate(false)
      setForm({ title: '', description: '', serviceIds: [] })
      load()
    } catch (err: any) { alert(err.message) }
  }

  const viewDetail = async (id: string) => {
    try {
      const res = await api.get<{ incident: Incident; updates: IncidentUpdate[] }>(`/incidents/${id}`)
      setSelectedIncident(res)
    } catch (err: any) { alert(err.message) }
  }

  const handleAddUpdate = async (e: React.FormEvent) => {
    e.preventDefault()
    if (!selectedIncident) return
    try {
      await api.post(`/incidents/${selectedIncident.incident.ID}/updates`, updateForm)
      setUpdateForm({ status: '', message: '' })
      viewDetail(selectedIncident.incident.ID)
      load()
    } catch (err: any) { alert(err.message) }
  }

  const nextStatuses: Record<string, string[]> = {
    investigating: ['identified', 'monitoring', 'resolved'],
    identified: ['monitoring', 'resolved'],
    monitoring: ['resolved'],
  }

  return (
    <div>
      <div className="flex items-center justify-between mb-6">
        <h1 className="text-2xl font-semibold">Incidents</h1>
        <button onClick={() => setShowCreate(true)} className="px-4 py-2 bg-accent text-white rounded-lg text-sm hover:bg-accent-hover">
          Create Incident
        </button>
      </div>

      {showCreate && (
        <form onSubmit={handleCreate} className="bg-bg-card border border-border-default rounded-lg p-4 mb-6 space-y-3">
          <div>
            <label className="block text-sm text-text-secondary mb-1">Title</label>
            <input type="text" value={form.title} onChange={(e) => setForm({ ...form, title: e.target.value })}
              className="w-full border border-border-default rounded px-3 py-2 text-sm bg-bg-primary" required />
          </div>
          <div>
            <label className="block text-sm text-text-secondary mb-1">Description</label>
            <textarea value={form.description} onChange={(e) => setForm({ ...form, description: e.target.value })}
              className="w-full border border-border-default rounded px-3 py-2 text-sm bg-bg-primary" rows={3} />
          </div>
          <div>
            <label className="block text-sm text-text-secondary mb-1">Affected Services</label>
            <select multiple value={form.serviceIds} onChange={(e) => setForm({ ...form, serviceIds: Array.from(e.target.selectedOptions, (o) => o.value) })}
              className="w-full border border-border-default rounded px-3 py-2 text-sm bg-bg-primary" size={4}>
              {services.map((s) => <option key={s.ID} value={s.ID}>{s.Name}</option>)}
            </select>
          </div>
          <div className="flex gap-2">
            <button type="submit" className="px-4 py-2 bg-accent text-white rounded text-sm">Create</button>
            <button type="button" onClick={() => setShowCreate(false)} className="px-4 py-2 border border-border-default rounded text-sm">Cancel</button>
          </div>
        </form>
      )}

      <div className="bg-bg-card rounded-lg border border-border-default divide-y divide-border-subtle">
        {incidents.map((i) => (
          <div key={i.ID} className="px-4 py-3 flex items-center justify-between cursor-pointer hover:bg-bg-secondary" onClick={() => viewDetail(i.ID)}>
            <div>
              <span className="font-medium">{i.Title}</span>
              <span className="text-sm text-text-muted ml-2">{i.Status}</span>
            </div>
            <span className="text-sm text-text-muted">{new Date(i.CreatedAt).toLocaleString()}</span>
          </div>
        ))}
        {incidents.length === 0 && <p className="px-4 py-6 text-text-muted text-center">No active incidents</p>}
      </div>

      {selectedIncident && (
        <div className="mt-6 bg-bg-card border border-border-default rounded-lg p-6">
          <h2 className="text-lg font-semibold mb-4">{selectedIncident.incident.Title}</h2>
          <p className="text-sm text-text-secondary mb-4">{selectedIncident.incident.Description}</p>

          <div className="space-y-3 mb-6">
            {selectedIncident.updates.map((u) => (
              <div key={u.ID} className="border-l-2 border-accent pl-3 py-1">
                <div className="text-sm font-medium">{u.Status}</div>
                <div className="text-sm text-text-secondary">{u.Message}</div>
                <div className="text-xs text-text-muted">{u.CreatedBy} — {new Date(u.CreatedAt).toLocaleString()}</div>
              </div>
            ))}
          </div>

          {selectedIncident.incident.Status !== 'resolved' && (
            <form onSubmit={handleAddUpdate} className="space-y-3 border-t border-border-default pt-4">
              <div>
                <label className="block text-sm text-text-secondary mb-1">Status</label>
                <select value={updateForm.status} onChange={(e) => setUpdateForm({ ...updateForm, status: e.target.value })}
                  className="border border-border-default rounded px-3 py-2 text-sm bg-bg-primary" required>
                  <option value="">Select...</option>
                  {(nextStatuses[selectedIncident.incident.Status] ?? []).map((s) => (
                    <option key={s} value={s}>{s}</option>
                  ))}
                </select>
              </div>
              <div>
                <label className="block text-sm text-text-secondary mb-1">Message</label>
                <textarea value={updateForm.message} onChange={(e) => setUpdateForm({ ...updateForm, message: e.target.value })}
                  className="w-full border border-border-default rounded px-3 py-2 text-sm bg-bg-primary" rows={2} />
              </div>
              <button type="submit" className="px-4 py-2 bg-accent text-white rounded text-sm">Add Update</button>
            </form>
          )}
        </div>
      )}
    </div>
  )
}

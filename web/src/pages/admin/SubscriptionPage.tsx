import { useEffect, useState } from 'react'
import { api } from '../../api/client'
import type { NotificationSubscription, Service, PaginatedResponse } from '../../types'

export function SubscriptionPage() {
  const [subs, setSubs] = useState<NotificationSubscription[]>([])
  const [services, setServices] = useState<Service[]>([])
  const [showForm, setShowForm] = useState(false)
  const [form, setForm] = useState({ serviceId: '', channel: 'email' })

  const load = () => {
    api.get<NotificationSubscription[]>('/subscriptions').then((res) => setSubs(res ?? [])).catch(console.error)
    api.get<PaginatedResponse<Service>>('/services?limit=100').then((res) => setServices(res.data ?? [])).catch(console.error)
  }

  useEffect(load, [])

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault()
    try {
      await api.post('/subscriptions', { service_id: form.serviceId, channel: form.channel })
      setShowForm(false)
      setForm({ serviceId: '', channel: 'email' })
      load()
    } catch (err: any) { alert(err.message) }
  }

  const handleDelete = async (id: string) => {
    try {
      await api.del(`/subscriptions/${id}`)
      load()
    } catch (err: any) { alert(err.message) }
  }

  const serviceName = (id: string) => services.find((s) => s.ID === id)?.Name ?? id

  return (
    <div>
      <div className="flex items-center justify-between mb-6">
        <h1 className="text-2xl font-semibold">Notification Subscriptions</h1>
        <button onClick={() => setShowForm(true)} className="px-4 py-2 bg-accent text-white rounded-lg text-sm hover:bg-accent-hover">
          Subscribe
        </button>
      </div>

      {showForm && (
        <form onSubmit={handleSubmit} className="bg-bg-card border border-border-default rounded-lg p-4 mb-6 space-y-3">
          <div className="grid grid-cols-2 gap-3">
            <div>
              <label className="block text-sm text-text-secondary mb-1">Service</label>
              <select value={form.serviceId} onChange={(e) => setForm({ ...form, serviceId: e.target.value })}
                className="w-full border border-border-default rounded px-3 py-2 text-sm bg-bg-primary" required>
                <option value="">Select...</option>
                {services.map((s) => <option key={s.ID} value={s.ID}>{s.Name}</option>)}
              </select>
            </div>
            <div>
              <label className="block text-sm text-text-secondary mb-1">Channel</label>
              <select value={form.channel} onChange={(e) => setForm({ ...form, channel: e.target.value })}
                className="w-full border border-border-default rounded px-3 py-2 text-sm bg-bg-primary">
                <option value="email">Email</option>
                <option value="google_chat">Google Chat</option>
                <option value="telegram">Telegram</option>
              </select>
            </div>
          </div>
          <div className="flex gap-2">
            <button type="submit" className="px-4 py-2 bg-accent text-white rounded text-sm">Subscribe</button>
            <button type="button" onClick={() => setShowForm(false)} className="px-4 py-2 border border-border-default rounded text-sm">Cancel</button>
          </div>
        </form>
      )}

      <div className="bg-bg-card rounded-lg border border-border-default divide-y divide-border-subtle">
        {subs.map((sub) => (
          <div key={sub.ID} className="px-4 py-3 flex items-center justify-between">
            <div>
              <span className="font-medium">{serviceName(sub.ServiceID)}</span>
              <span className="text-sm text-text-muted ml-2">via {sub.Channel.replace('_', ' ')}</span>
            </div>
            <button onClick={() => handleDelete(sub.ID)} className="text-sm text-red-600 hover:underline">Unsubscribe</button>
          </div>
        ))}
        {subs.length === 0 && <p className="px-4 py-6 text-text-muted text-center">No subscriptions</p>}
      </div>
    </div>
  )
}

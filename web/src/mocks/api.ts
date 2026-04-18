/**
 * Mock API that returns fixture data without a backend.
 * Activated by VITE_MOCK=true environment variable.
 */

import { mockServices, mockHealthChecks, mockDomains, mockCertChecks, mockCertDetail, mockIncidents, mockIncidentUpdates, mockSubscriptions } from './data'
import type { PaginatedResponse } from '../types'

// Simulate network delay.
const delay = (ms = 150) => new Promise((r) => setTimeout(r, ms))

function paginate<T>(items: T[], limit: number, offset: number): PaginatedResponse<T> {
  return { data: items.slice(offset, offset + limit), total: items.length, limit, offset }
}

function parseQuery(path: string): { base: string; params: URLSearchParams } {
  const [base, qs] = path.split('?')
  return { base, params: new URLSearchParams(qs || '') }
}

export const mockApi = {
  async get<T>(path: string): Promise<T> {
    await delay()
    const { base, params } = parseQuery(path)

    // GET /services/categories
    if (base === '/services/categories') {
      return ['backend', 'frontend'] as T
    }

    // GET /services
    if (base === '/services') {
      const limit = parseInt(params.get('limit') || '10')
      const offset = parseInt(params.get('offset') || '0')
      const category = params.get('category')
      const filtered = category ? mockServices.filter((s) => s.Category === category) : mockServices
      return paginate(filtered, limit, offset) as T
    }

    // GET /services/:id
    const svcMatch = base.match(/^\/services\/([^/]+)$/)
    if (svcMatch) {
      const svc = mockServices.find((s) => s.ID === svcMatch[1])
      const checks = mockHealthChecks[svcMatch[1]] ?? []
      return { service: svc, latest_health_check: checks[checks.length - 1] ?? null } as T
    }

    // GET /services/:id/health-checks
    const hcMatch = base.match(/^\/services\/([^/]+)\/health-checks$/)
    if (hcMatch) {
      return (mockHealthChecks[hcMatch[1]] ?? []) as T
    }

    // GET /domains
    if (base === '/domains') {
      const limit = parseInt(params.get('limit') || '10')
      const offset = parseInt(params.get('offset') || '0')
      return paginate(mockDomains, limit, offset) as T
    }

    // GET /domains/:id
    const domMatch = base.match(/^\/domains\/([^/]+)$/)
    if (domMatch) {
      return mockDomains.find((d) => d.ID === domMatch[1]) as T
    }

    // GET /domains/:id/cert-checks
    const certMatch = base.match(/^\/domains\/([^/]+)\/cert-checks$/)
    if (certMatch) {
      return (mockCertChecks[certMatch[1]] ?? []) as T
    }

    // GET /domains/:id/cert-detail
    const certDetailMatch = base.match(/^\/domains\/([^/]+)\/cert-detail$/)
    if (certDetailMatch) {
      await delay(800) // Simulate TLS handshake delay.
      const dom = mockDomains.find((d) => d.ID === certDetailMatch[1])
      return { ...mockCertDetail, server_hostname: dom?.Domain ?? 'unknown' } as T
    }

    // GET /incidents
    if (base === '/incidents') {
      return mockIncidents as T
    }

    // GET /incidents/:id
    const incMatch = base.match(/^\/incidents\/([^/]+)$/)
    if (incMatch) {
      const incident = mockIncidents.find((i) => i.ID === incMatch[1])
      return { incident, updates: mockIncidentUpdates[incMatch[1]] ?? [] } as T
    }

    // GET /subscriptions
    if (base === '/subscriptions') {
      return mockSubscriptions as T
    }

    // GET /auth/me
    if (base === '/auth/me') {
      return { email: 'admin@example.com', is_admin: true } as T
    }

    console.warn(`[mock] unhandled GET ${path}`)
    return [] as T
  },

  async post<T>(path: string, _data: unknown): Promise<T> {
    await delay()
    console.log(`[mock] POST ${path}`, _data)

    if (path === '/services/check') {
      return {
        ok: true,
        health_response: {
          service: 'mock',
          version: '1.0.0',
          status: 'healthy',
          dependencies: [{ name: 'db', status: 'healthy' }],
        },
      } as T
    }

    if (path === '/domains/check') {
      return {
        ok: true,
        expires_at: '2027-01-01T00:00:00Z',
        subject: 'CN=*.example.com',
      } as T
    }

    return { status: 'ok (mock)' } as T
  },

  async put<T>(path: string, _data: unknown): Promise<T> {
    await delay()
    console.log(`[mock] PUT ${path}`, _data)
    return { status: 'ok (mock)' } as T
  },

  async del<T>(path: string): Promise<T> {
    await delay()
    console.log(`[mock] DELETE ${path}`)
    return { status: 'deleted (mock)' } as T
  },

  async upload<T>(path: string, _file: File): Promise<T> {
    await delay(500)
    console.log(`[mock] UPLOAD ${path}`, _file.name)
    return { success: 5, failed: 1, skipped: 2, errors: [{ row: 3, reason: 'invalid domain format (mock)' }] } as T
  },
}

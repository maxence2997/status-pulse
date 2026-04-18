/**
 * Frontend mock data for UI development without a backend.
 *
 * Usage: set VITE_MOCK=true in .env or run `VITE_MOCK=true npm run dev`
 * to use mock data instead of real API calls.
 */

import type { Service, HealthCheck, Domain, DomainCertCheck, Incident, IncidentUpdate, NotificationSubscription, ServiceStatus } from '../types'
import type { CertDetail } from '../types/cert'

// ─── Helpers ─────────────────────────────────────────────────────────────────

let idCounter = 0
const id = () => `mock-${++idCounter}-${Math.random().toString(36).slice(2, 8)}`
const ago = (minutes: number) => new Date(Date.now() - minutes * 60000).toISOString()
const future = (days: number) => new Date(Date.now() + days * 86400000).toISOString()

function generateChecks(serviceId: string, count: number, profile: ServiceStatus[], intervalMin: number): HealthCheck[] {
  return Array.from({ length: count }, (_, i) => {
    const status = profile[Math.floor(Math.random() * profile.length)]
    return {
      ID: id(),
      ServiceID: serviceId,
      BasicStatus: status === 'unhealthy' ? 503 : 200,
      DeepStatus: status,
      ReportedStatus: status,
      EffectiveStatus: status,
      NeedVerify: status === 'need_verify',
      NeedVerifyReason: status === 'need_verify' ? '5XX ratio 12% on POST /api/orders exceeds 10% threshold' : '',
      RawResponse: {
        service: 'mock',
        version: '1.0.0',
        status,
        dependencies: [
          { name: 'postgresql', type: 'database', status: 'healthy' },
          { name: 'redis', type: 'cache', status: status === 'degraded' ? 'degraded' : 'healthy', message: status === 'degraded' ? 'high latency' : '' },
        ],
        ...(i === 0 ? {
          api_metrics: {
            period: '5m',
            endpoints: [
              { path: 'POST /api/orders', total: 1200, status_2xx: 1150, status_4xx: 40, status_5xx: 10 },
              { path: 'GET /api/orders/:id', total: 3400, status_2xx: 3380, status_4xx: 20, status_5xx: 0 },
            ],
          },
        } : {}),
      },
      CheckedAt: ago((count - i) * intervalMin),
    }
  })
}

// ─── Health profiles ─────────────────────────────────────────────────────────

const MOSTLY_HEALTHY: ServiceStatus[] = ['healthy', 'healthy', 'healthy', 'healthy', 'healthy', 'healthy', 'healthy', 'healthy', 'degraded', 'need_verify']
const UNSTABLE: ServiceStatus[] = ['healthy', 'healthy', 'healthy', 'healthy', 'degraded', 'degraded', 'unhealthy', 'need_verify', 'need_verify', 'need_verify']
const ALL_HEALTHY: ServiceStatus[] = ['healthy', 'healthy', 'healthy', 'healthy', 'healthy', 'healthy', 'healthy', 'healthy', 'healthy', 'healthy']

// ─── Services ────────────────────────────────────────────────────────────────

export const mockServices: Service[] = [
  { ID: 'svc-1', Name: 'Order Service', Category: 'backend', Domain: 'order.example.com', PollIntervalMinutes: 5, NotifyEmails: ['team@example.com'], CreatedAt: ago(10000), UpdatedAt: ago(10000) },
  { ID: 'svc-2', Name: 'Payment Service', Category: 'backend', Domain: 'payment.example.com', PollIntervalMinutes: 3, NotifyEmails: ['payment@example.com'], CreatedAt: ago(10000), UpdatedAt: ago(10000) },
  { ID: 'svc-3', Name: 'User Service', Category: 'backend', Domain: 'user.example.com', PollIntervalMinutes: 5, NotifyEmails: ['team@example.com'], CreatedAt: ago(10000), UpdatedAt: ago(10000) },
  { ID: 'svc-4', Name: 'Notification Service', Category: 'backend', Domain: 'notify.example.com', PollIntervalMinutes: 10, NotifyEmails: ['team@example.com'], CreatedAt: ago(10000), UpdatedAt: ago(10000) },
  { ID: 'svc-5', Name: 'Inventory Service', Category: 'backend', Domain: 'inventory.example.com', PollIntervalMinutes: 5, NotifyEmails: ['warehouse@example.com'], CreatedAt: ago(10000), UpdatedAt: ago(10000) },
  { ID: 'svc-6', Name: 'Search Service', Category: 'backend', Domain: 'search.example.com', PollIntervalMinutes: 5, NotifyEmails: ['team@example.com'], CreatedAt: ago(10000), UpdatedAt: ago(10000) },
  { ID: 'svc-7', Name: 'Web App', Category: 'frontend', Domain: 'app.example.com', PollIntervalMinutes: 5, NotifyEmails: ['frontend@example.com'], CreatedAt: ago(10000), UpdatedAt: ago(10000) },
  { ID: 'svc-8', Name: 'Admin Dashboard', Category: 'frontend', Domain: 'admin.example.com', PollIntervalMinutes: 10, NotifyEmails: ['admin@example.com'], CreatedAt: ago(10000), UpdatedAt: ago(10000) },
  { ID: 'svc-9', Name: 'Mobile BFF', Category: 'gateway', Domain: 'mobile-api.example.com', PollIntervalMinutes: 3, NotifyEmails: ['mobile@example.com'], CreatedAt: ago(10000), UpdatedAt: ago(10000) },
]

const healthProfiles: Record<string, ServiceStatus[]> = {
  'svc-1': MOSTLY_HEALTHY,
  'svc-2': UNSTABLE,
  'svc-3': ALL_HEALTHY,
  'svc-4': MOSTLY_HEALTHY,
  'svc-5': ALL_HEALTHY,
  'svc-6': MOSTLY_HEALTHY,
  'svc-7': ALL_HEALTHY,
  'svc-8': MOSTLY_HEALTHY,
  'svc-9': ALL_HEALTHY,
}

export const mockHealthChecks: Record<string, HealthCheck[]> = Object.fromEntries(
  mockServices.map((s) => [s.ID, generateChecks(s.ID, 90, healthProfiles[s.ID] ?? MOSTLY_HEALTHY, s.PollIntervalMinutes)])
)

// ─── Domains ─────────────────────────────────────────────────────────────────

export const mockDomains: Domain[] = [
  { ID: 'dom-1', Domain: 'order.example.com', NotifyEmails: ['team@example.com'], CreatedAt: ago(10000), UpdatedAt: ago(10000) },
  { ID: 'dom-2', Domain: 'payment.example.com', NotifyEmails: ['payment@example.com'], CreatedAt: ago(10000), UpdatedAt: ago(10000) },
  { ID: 'dom-3', Domain: 'user.example.com', NotifyEmails: ['team@example.com'], CreatedAt: ago(10000), UpdatedAt: ago(10000) },
  { ID: 'dom-4', Domain: 'admin.example.com', NotifyEmails: ['admin@example.com'], CreatedAt: ago(10000), UpdatedAt: ago(10000) },
  { ID: 'dom-5', Domain: 'api.example.com', NotifyEmails: ['ops@example.com'], CreatedAt: ago(10000), UpdatedAt: ago(10000) },
  { ID: 'dom-6', Domain: 'cdn.example.com', NotifyEmails: ['ops@example.com'], CreatedAt: ago(10000), UpdatedAt: ago(10000) },
  { ID: 'dom-7', Domain: 'auth.example.com', NotifyEmails: ['security@example.com'], CreatedAt: ago(10000), UpdatedAt: ago(10000) },
  { ID: 'dom-8', Domain: 'app.example.com', NotifyEmails: ['frontend@example.com'], CreatedAt: ago(10000), UpdatedAt: ago(10000) },
  { ID: 'dom-9', Domain: 'staging.example.com', NotifyEmails: ['dev@example.com'], CreatedAt: ago(10000), UpdatedAt: ago(10000) },
]

export const mockCertChecks: Record<string, DomainCertCheck[]> = {
  'dom-1': [{ ID: id(), DomainID: 'dom-1', ExpiresAt: future(90), Status: 'normal', ErrorMsg: '', CheckedAt: ago(360) }],
  'dom-2': [{ ID: id(), DomainID: 'dom-2', ExpiresAt: future(60), Status: 'normal', ErrorMsg: '', CheckedAt: ago(360) }],
  'dom-3': [{ ID: id(), DomainID: 'dom-3', ExpiresAt: future(20), Status: 'expiring_soon', ErrorMsg: '', CheckedAt: ago(360) }],
  'dom-4': [{ ID: id(), DomainID: 'dom-4', ExpiresAt: future(10), Status: 'expiring_soon', ErrorMsg: '', CheckedAt: ago(360) }],
  'dom-5': [{ ID: id(), DomainID: 'dom-5', ExpiresAt: future(15), Status: 'expiring_soon', ErrorMsg: '', CheckedAt: ago(360) }],
  'dom-6': [{ ID: id(), DomainID: 'dom-6', ExpiresAt: future(90), Status: 'normal', ErrorMsg: '', CheckedAt: ago(360) }],
  'dom-7': [{ ID: id(), DomainID: 'dom-7', ExpiresAt: future(3), Status: 'expiring_soon', ErrorMsg: '', CheckedAt: ago(360) }],
  'dom-8': [{ ID: id(), DomainID: 'dom-8', ExpiresAt: future(45), Status: 'normal', ErrorMsg: '', CheckedAt: ago(360) }],
  'dom-9': [{ ID: id(), DomainID: 'dom-9', ExpiresAt: future(2), Status: 'expiring_soon', ErrorMsg: '', CheckedAt: ago(360) }],
}

export const mockCertDetail: CertDetail = {
  server_hostname: 'example.com',
  ip: '93.184.216.34',
  port: '443',
  protocol: 'TLS 1.3',
  cipher_suite: 'TLS_AES_128_GCM_SHA256',
  chain_valid: true,
  checked_at: new Date().toISOString(),
  chain: [
    {
      subject: 'CN=*.example.com,O=Example Inc.,L=San Francisco,ST=California,C=US',
      issuer: 'CN=DigiCert TLS RSA SHA256 2020 CA1,O=DigiCert Inc,C=US',
      serial_number: '0a1b2c3d4e5f6a7b8c9d0e1f',
      signature_algorithm: 'SHA256-RSA',
      public_key_algorithm: 'RSA',
      public_key_bits: 2048,
      not_before: ago(525600).toString(),
      not_after: future(90).toString(),
      dns_names: ['*.example.com', 'example.com'],
      is_ca: false,
      is_self_signed: false,
    },
    {
      subject: 'CN=DigiCert TLS RSA SHA256 2020 CA1,O=DigiCert Inc,C=US',
      issuer: 'CN=DigiCert Global Root CA,OU=www.digicert.com,O=DigiCert Inc,C=US',
      serial_number: '06d8d904d5584346f68a2fa754227ec4',
      signature_algorithm: 'SHA256-RSA',
      public_key_algorithm: 'RSA',
      public_key_bits: 2048,
      not_before: '2021-04-14T00:00:00Z',
      not_after: '2031-04-13T23:59:59Z',
      is_ca: true,
      is_self_signed: false,
    },
    {
      subject: 'CN=DigiCert Global Root CA,OU=www.digicert.com,O=DigiCert Inc,C=US',
      issuer: 'CN=DigiCert Global Root CA,OU=www.digicert.com,O=DigiCert Inc,C=US',
      serial_number: '083be056904246b1a1756ac95991c74a',
      signature_algorithm: 'SHA256-RSA',
      public_key_algorithm: 'RSA',
      public_key_bits: 4096,
      not_before: '2006-11-10T00:00:00Z',
      not_after: '2031-11-10T00:00:00Z',
      is_ca: true,
      is_self_signed: true,
    },
  ],
}

// ─── Incidents ───────────────────────────────────────────────────────────────

export const mockIncidents: Incident[] = [
  {
    ID: 'inc-1',
    Title: 'Elevated 5XX errors on Payment Service',
    Description: 'Payment service returning intermittent 503 errors since 14:30 UTC. Stripe API experiencing elevated latency.',
    Status: 'identified',
    ServiceIDs: ['svc-2'],
    CreatedBy: 'admin@example.com',
    CreatedAt: ago(120),
    UpdatedAt: ago(60),
  },
  {
    ID: 'inc-2',
    Title: 'CDN cache purge causing increased origin load',
    Description: 'Scheduled CDN cache purge at 10:00 UTC caused a thundering herd on origin servers.',
    Status: 'monitoring',
    ServiceIDs: ['svc-7'],
    CreatedBy: 'ops@example.com',
    CreatedAt: ago(240),
    UpdatedAt: ago(60),
  },
]

export const mockIncidentUpdates: Record<string, IncidentUpdate[]> = {
  'inc-1': [
    { ID: id(), IncidentID: 'inc-1', Status: 'identified', Message: 'Root cause identified: downstream Stripe API timeout.', CreatedBy: 'admin@example.com', CreatedAt: ago(60) },
  ],
  'inc-2': [
    { ID: id(), IncidentID: 'inc-2', Status: 'identified', Message: 'Origin auto-scaling kicked in.', CreatedBy: 'ops@example.com', CreatedAt: ago(180) },
    { ID: id(), IncidentID: 'inc-2', Status: 'monitoring', Message: 'Load normalised. Monitoring for 30 more minutes.', CreatedBy: 'ops@example.com', CreatedAt: ago(60) },
  ],
}

// ─── Subscriptions ───────────────────────────────────────────────────────────

export const mockSubscriptions: NotificationSubscription[] = [
  { ID: 'sub-1', UserEmail: 'admin@example.com', ServiceID: 'svc-1', Channel: 'email', Config: {}, CreatedAt: ago(5000) },
  { ID: 'sub-2', UserEmail: 'admin@example.com', ServiceID: 'svc-2', Channel: 'google_chat', Config: {}, CreatedAt: ago(4000) },
]

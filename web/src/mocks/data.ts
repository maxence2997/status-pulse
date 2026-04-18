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

// ─── Per-service deep health response configs ────────────────────────────────

interface ServiceDeepConfig {
  version: string
  dependencies: { name: string; type: string; status: string; message?: string }[]
  apiMetrics?: {
    since: string
    until: string
    endpoints: { path: string; total: number; status_2xx: number; status_4xx: number; status_5xx: number }[]
  }
  needVerifyReason?: string
  // Force the latest check to this status (for UI testing).
  forceLatestStatus?: ServiceStatus
}

const serviceConfigs: Record<string, ServiceDeepConfig> = {
  'svc-1': {
    version: '2.14.0',
    dependencies: [
      { name: 'postgresql', type: 'database', status: 'healthy' },
      { name: 'redis', type: 'cache', status: 'healthy' },
      { name: 'payment-service', type: 'service', status: 'healthy' },
      { name: 'inventory-service', type: 'service', status: 'healthy' },
    ],
    apiMetrics: {
      since: '',
      until: '',
      endpoints: [
        { path: 'POST /api/orders', total: 1200, status_2xx: 1006, status_4xx: 50, status_5xx: 144 },
        { path: 'GET /api/orders/:id', total: 3400, status_2xx: 3380, status_4xx: 20, status_5xx: 0 },
        { path: 'PUT /api/orders/:id/status', total: 890, status_2xx: 885, status_4xx: 3, status_5xx: 2 },
        { path: 'GET /api/orders', total: 2100, status_2xx: 2095, status_4xx: 5, status_5xx: 0 },
        { path: 'DELETE /api/orders/:id', total: 45, status_2xx: 44, status_4xx: 1, status_5xx: 0 },
      ],
    },
    needVerifyReason: 'service reports "healthy", but 5XX ratio 12% on POST /api/orders exceeds 10% threshold',
  },
  'svc-2': {
    version: '3.2.1',
    dependencies: [
      { name: 'postgresql', type: 'database', status: 'healthy' },
      { name: 'stripe-api', type: 'service', status: 'degraded', message: 'elevated latency p99=2.3s' },
      { name: 'redis', type: 'cache', status: 'healthy' },
    ],
    apiMetrics: {
      since: '',
      until: '',
      endpoints: [
        { path: 'POST /api/payments', total: 800, status_2xx: 680, status_4xx: 20, status_5xx: 100 },
        { path: 'POST /api/payments/:id/refund', total: 150, status_2xx: 145, status_4xx: 3, status_5xx: 2 },
        { path: 'GET /api/payments/:id', total: 2200, status_2xx: 2190, status_4xx: 10, status_5xx: 0 },
        { path: 'GET /api/payments/:id/receipt', total: 430, status_2xx: 428, status_4xx: 2, status_5xx: 0 },
        { path: 'POST /api/v2/checkout', total: 560, status_2xx: 480, status_4xx: 15, status_5xx: 65 },
        { path: 'GET /api/v2/payment-methods', total: 1100, status_2xx: 1098, status_4xx: 2, status_5xx: 0 },
      ],
    },
    needVerifyReason: 'service reports "healthy", but 5XX ratio 13% on POST /api/payments exceeds 10% threshold; dependency "stripe-api" is degraded',
    forceLatestStatus: 'need_verify',
  },
  'svc-3': {
    version: '1.8.0',
    dependencies: [
      { name: 'postgresql', type: 'database', status: 'healthy' },
      { name: 'redis', type: 'cache', status: 'healthy' },
      { name: 'auth0', type: 'service', status: 'healthy' },
    ],
    apiMetrics: {
      since: '',
      until: '',
      endpoints: [
        { path: 'POST /api/users', total: 320, status_2xx: 310, status_4xx: 10, status_5xx: 0 },
        { path: 'GET /api/users/:id', total: 8900, status_2xx: 8895, status_4xx: 5, status_5xx: 0 },
        { path: 'PUT /api/users/:id', total: 450, status_2xx: 448, status_4xx: 2, status_5xx: 0 },
        { path: 'GET /api/users/:id/preferences', total: 2100, status_2xx: 2100, status_4xx: 0, status_5xx: 0 },
        { path: 'POST /api/users/:id/avatar', total: 85, status_2xx: 83, status_4xx: 2, status_5xx: 0 },
        { path: 'GET /api/v2/users/search', total: 670, status_2xx: 668, status_4xx: 2, status_5xx: 0 },
      ],
    },
  },
  'svc-4': {
    version: '1.3.2',
    dependencies: [
      { name: 'rabbitmq', type: 'queue', status: 'unhealthy', message: 'connection refused' },
      { name: 'smtp-relay', type: 'service', status: 'healthy' },
      { name: 'firebase-fcm', type: 'service', status: 'healthy' },
      { name: 'telegram-bot-api', type: 'service', status: 'healthy' },
    ],
    apiMetrics: {
      since: '',
      until: '',
      endpoints: [
        { path: 'POST /api/notifications/send', total: 4500, status_2xx: 3800, status_4xx: 50, status_5xx: 650 },
        { path: 'GET /api/notifications/:id/status', total: 1200, status_2xx: 1200, status_4xx: 0, status_5xx: 0 },
        { path: 'POST /api/v2/notifications/batch', total: 230, status_2xx: 180, status_4xx: 5, status_5xx: 45 },
        { path: 'GET /api/v2/notifications/templates', total: 90, status_2xx: 90, status_4xx: 0, status_5xx: 0 },
      ],
    },
    needVerifyReason: 'service reports "degraded", but dependency "rabbitmq" is unhealthy: connection refused; 5XX ratio 14% on POST /api/notifications/send exceeds 10% threshold',
    forceLatestStatus: 'need_verify',
  },
  'svc-5': {
    version: '2.0.5',
    dependencies: [
      { name: 'postgresql', type: 'database', status: 'healthy' },
      { name: 's3', type: 'storage', status: 'healthy' },
    ],
    apiMetrics: {
      since: '',
      until: '',
      endpoints: [
        { path: 'GET /api/inventory/:sku', total: 6700, status_2xx: 6700, status_4xx: 0, status_5xx: 0 },
        { path: 'PUT /api/inventory/:sku/stock', total: 890, status_2xx: 890, status_4xx: 0, status_5xx: 0 },
        { path: 'POST /api/inventory/bulk-update', total: 12, status_2xx: 12, status_4xx: 0, status_5xx: 0 },
        { path: 'GET /api/inventory/low-stock', total: 340, status_2xx: 340, status_4xx: 0, status_5xx: 0 },
        { path: 'GET /api/v2/inventory/warehouses/:id/stock', total: 1500, status_2xx: 1500, status_4xx: 0, status_5xx: 0 },
      ],
    },
  },
  'svc-6': {
    version: '4.1.0',
    dependencies: [
      { name: 'elasticsearch', type: 'database', status: 'healthy' },
      { name: 'redis', type: 'cache', status: 'healthy' },
    ],
    apiMetrics: {
      since: '',
      until: '',
      endpoints: [
        { path: 'GET /api/search', total: 12000, status_2xx: 11950, status_4xx: 50, status_5xx: 0 },
        { path: 'GET /api/search/suggest', total: 8500, status_2xx: 8500, status_4xx: 0, status_5xx: 0 },
        { path: 'POST /api/search/reindex', total: 3, status_2xx: 3, status_4xx: 0, status_5xx: 0 },
        { path: 'GET /api/v2/search/facets', total: 4300, status_2xx: 4295, status_4xx: 5, status_5xx: 0 },
        { path: 'GET /api/v2/search/autocomplete', total: 15000, status_2xx: 14998, status_4xx: 2, status_5xx: 0 },
      ],
    },
  },
  'svc-7': {
    version: '5.12.3',
    dependencies: [
      { name: 'api-gateway', type: 'service', status: 'healthy' },
      { name: 'cdn', type: 'service', status: 'healthy' },
    ],
  },
  'svc-8': {
    version: '2.4.0',
    dependencies: [
      { name: 'api-gateway', type: 'service', status: 'unhealthy', message: 'connection timeout after 10s' },
    ],
    apiMetrics: {
      since: '',
      until: '',
      endpoints: [
        { path: 'GET /api/admin/dashboard', total: 120, status_2xx: 40, status_4xx: 5, status_5xx: 75 },
        { path: 'GET /api/admin/users', total: 85, status_2xx: 30, status_4xx: 0, status_5xx: 55 },
        { path: 'POST /api/admin/config', total: 8, status_2xx: 2, status_4xx: 0, status_5xx: 6 },
      ],
    },
    needVerifyReason: 'service reports "degraded", but dependency "api-gateway" is unhealthy: connection timeout after 10s; 5XX ratio 63% on GET /api/admin/dashboard exceeds 50% threshold',
    forceLatestStatus: 'need_verify',
  },
  'svc-9': {
    version: '3.0.1',
    dependencies: [
      { name: 'user-service', type: 'service', status: 'healthy' },
      { name: 'order-service', type: 'service', status: 'healthy' },
      { name: 'search-service', type: 'service', status: 'healthy' },
      { name: 'redis', type: 'cache', status: 'healthy' },
    ],
    apiMetrics: {
      since: '',
      until: '',
      endpoints: [
        { path: 'GET /api/v2/feed', total: 5000, status_2xx: 4950, status_4xx: 45, status_5xx: 5 },
        { path: 'POST /api/v2/actions', total: 1200, status_2xx: 1190, status_4xx: 8, status_5xx: 2 },
        { path: 'GET /api/v2/users/:id/profile', total: 3200, status_2xx: 3195, status_4xx: 5, status_5xx: 0 },
        { path: 'GET /api/v2/orders/active', total: 2800, status_2xx: 2798, status_4xx: 2, status_5xx: 0 },
        { path: 'POST /api/v2/cart/checkout', total: 680, status_2xx: 670, status_4xx: 5, status_5xx: 5 },
        { path: 'GET /api/v2/recommendations', total: 4100, status_2xx: 4098, status_4xx: 2, status_5xx: 0 },
        { path: 'PUT /api/v2/users/:id/settings', total: 340, status_2xx: 338, status_4xx: 2, status_5xx: 0 },
      ],
    },
  },
}

// ─── Health check generator ──────────────────────────────────────────────────

function generateChecks(serviceId: string, count: number, profile: ServiceStatus[], intervalMin: number): HealthCheck[] {
  const cfg = serviceConfigs[serviceId]
  return Array.from({ length: count }, (_, i) => {
    const isLatest = i === count - 1
    const status = (isLatest && cfg?.forceLatestStatus) ? cfg.forceLatestStatus : profile[Math.floor(Math.random() * profile.length)]

    // Clone dependencies and mutate for degraded/unhealthy states.
    const deps = cfg?.dependencies.map((d) => ({ ...d })) ?? []
    if (status === 'degraded' && deps.length > 0) {
      const target = deps[deps.length - 1]
      target.status = 'degraded'
      if (!target.message) target.message = 'high latency'
    }
    if (status === 'unhealthy' && deps.length > 0) {
      deps[0].status = 'unhealthy'
      deps[0].message = 'connection refused'
    }

    return {
      ID: id(),
      ServiceID: serviceId,
      BasicStatus: status === 'unhealthy' ? 503 : 200,
      DeepStatus: status,
      ReportedStatus: status,
      EffectiveStatus: status,
      NeedVerify: status === 'need_verify',
      NeedVerifyReason: status === 'need_verify' ? (cfg?.needVerifyReason ?? 'service reports "healthy", but 5XX ratio exceeds threshold') : '',
      ResponseTimeMs: status === 'unhealthy' ? 0 : Math.floor(50 + Math.random() * 350 + (status === 'degraded' ? 800 : 0)),
      RawResponse: {
        service: serviceId,
        version: cfg?.version ?? '1.0.0',
        status,
        dependencies: deps,
        // Only include api_metrics on latest check (like real responses).
        ...(isLatest && cfg?.apiMetrics ? {
          api_metrics: {
            ...cfg.apiMetrics,
            since: ago(intervalMin),
            until: ago(0),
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
  { ID: 'svc-9', Name: 'Mobile BFF', Category: 'api-gateway', Domain: 'mobile-api.example.com', PollIntervalMinutes: 3, NotifyEmails: ['mobile@example.com'], CreatedAt: ago(10000), UpdatedAt: ago(10000) },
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
  'dom-6': [{ ID: id(), DomainID: 'dom-6', ExpiresAt: future(-5), Status: 'expired', ErrorMsg: '', CheckedAt: ago(360) }],
  'dom-7': [{ ID: id(), DomainID: 'dom-7', ExpiresAt: future(3), Status: 'critical', ErrorMsg: '', CheckedAt: ago(360) }],
  'dom-8': [{ ID: id(), DomainID: 'dom-8', ExpiresAt: future(45), Status: 'normal', ErrorMsg: '', CheckedAt: ago(360) }],
  'dom-9': [{ ID: id(), DomainID: 'dom-9', ExpiresAt: null, Status: 'error', ErrorMsg: 'TLS dial staging.example.com: dial tcp: lookup staging.example.com: no such host', CheckedAt: ago(360) }],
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
  { ID: 'sub-3', UserEmail: 'admin@example.com', ServiceID: 'svc-9', Channel: 'telegram', Config: {}, CreatedAt: ago(3000) },
]

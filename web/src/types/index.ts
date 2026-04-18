export interface Domain {
  ID: string
  Domain: string
  NotifyEmails: string[]
  CreatedAt: string
  UpdatedAt: string
}

export interface DomainCertCheck {
  ID: string
  DomainID: string
  ExpiresAt: string | null
  Status: 'normal' | 'expiring_soon' | 'critical' | 'expired' | 'error'
  ErrorMsg: string
  CheckedAt: string
}

export type ServiceStatus = 'healthy' | 'degraded' | 'unhealthy' | 'need_verify'

export interface Service {
  ID: string
  Name: string
  Category: string
  Domain: string
  PollIntervalMinutes: number
  NotifyEmails: string[]
  CreatedAt: string
  UpdatedAt: string
}

export interface HealthCheck {
  ID: string
  ServiceID: string
  BasicStatus: number
  DeepStatus: string
  ReportedStatus: string
  EffectiveStatus: ServiceStatus
  NeedVerify: boolean
  NeedVerifyReason: string
  ResponseTimeMs: number
  RawResponse: any
  CheckedAt: string
}

export interface Incident {
  ID: string
  Title: string
  Description: string
  Status: 'investigating' | 'identified' | 'monitoring' | 'resolved'
  ServiceIDs: string[]
  CreatedBy: string
  CreatedAt: string
  UpdatedAt: string
}

export interface IncidentUpdate {
  ID: string
  IncidentID: string
  Status: string
  Message: string
  CreatedBy: string
  CreatedAt: string
}

export interface NotificationSubscription {
  ID: string
  UserEmail: string
  ServiceID: string
  Channel: 'email' | 'google_chat' | 'telegram'
  Config: any
  CreatedAt: string
}

export interface AuditLog {
  ID: string
  EntityType: string
  EntityID: string
  Action: 'create' | 'update' | 'delete'
  ActorEmail: string
  BeforeData: any
  AfterData: any
  CreatedAt: string
}

export interface PaginatedResponse<T> {
  data: T[]
  total: number
  limit: number
  offset: number
}

export interface ImportResult {
  success: number
  failed: number
  skipped: number
  errors?: { row: number; reason: string }[]
}

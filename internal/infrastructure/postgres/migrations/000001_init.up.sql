-- Domains and certificate monitoring
CREATE TABLE domains (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    domain      TEXT NOT NULL UNIQUE,
    notify_emails TEXT[] NOT NULL DEFAULT '{}',
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE domain_cert_checks (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    domain_id   UUID NOT NULL REFERENCES domains(id) ON DELETE CASCADE,
    expires_at  TIMESTAMPTZ,
    status      TEXT NOT NULL, -- normal, expiring_soon, expired, error
    error_msg   TEXT,
    checked_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX idx_domain_cert_checks_domain_id ON domain_cert_checks(domain_id);
CREATE INDEX idx_domain_cert_checks_checked_at ON domain_cert_checks(domain_id, checked_at DESC);

CREATE TABLE domain_cert_notifications (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    domain_id   UUID NOT NULL REFERENCES domains(id) ON DELETE CASCADE,
    days_before INT NOT NULL,
    notified_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE(domain_id, days_before)
);

-- Services and health checks
CREATE TABLE services (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name                TEXT NOT NULL,
    category            TEXT NOT NULL DEFAULT '',
    domain              TEXT NOT NULL,
    poll_interval_minutes INT NOT NULL DEFAULT 5,
    notify_emails       TEXT[] NOT NULL DEFAULT '{}',
    created_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX idx_services_category ON services(category);

CREATE TABLE health_checks (
    id                UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    service_id        UUID NOT NULL REFERENCES services(id) ON DELETE CASCADE,
    basic_status      INT NOT NULL,        -- HTTP status code from /health
    deep_status       TEXT,                 -- healthy, degraded, unhealthy (from /health/pulse)
    reported_status   TEXT,                 -- status as reported by the service
    effective_status  TEXT NOT NULL,        -- final status after contradiction detection
    need_verify       BOOLEAN NOT NULL DEFAULT false,
    need_verify_reason TEXT,
    raw_response      JSONB,
    checked_at        TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX idx_health_checks_service_id ON health_checks(service_id);
CREATE INDEX idx_health_checks_checked_at ON health_checks(service_id, checked_at DESC);

-- Incidents
CREATE TABLE incidents (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    title       TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    status      TEXT NOT NULL DEFAULT 'investigating', -- investigating, identified, monitoring, resolved
    created_by  TEXT NOT NULL,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE incident_services (
    incident_id UUID NOT NULL REFERENCES incidents(id) ON DELETE CASCADE,
    service_id  UUID NOT NULL REFERENCES services(id) ON DELETE CASCADE,
    PRIMARY KEY (incident_id, service_id)
);

CREATE TABLE incident_updates (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    incident_id UUID NOT NULL REFERENCES incidents(id) ON DELETE CASCADE,
    status      TEXT NOT NULL,
    message     TEXT NOT NULL DEFAULT '',
    created_by  TEXT NOT NULL,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX idx_incident_updates_incident_id ON incident_updates(incident_id);

-- Notification subscriptions
CREATE TABLE notification_subscriptions (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_email  TEXT NOT NULL,
    service_id  UUID NOT NULL REFERENCES services(id) ON DELETE CASCADE,
    channel     TEXT NOT NULL, -- email, google_chat, telegram
    config      JSONB NOT NULL DEFAULT '{}',
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE(user_email, service_id, channel)
);
CREATE INDEX idx_notification_subscriptions_user ON notification_subscriptions(user_email);
CREATE INDEX idx_notification_subscriptions_service ON notification_subscriptions(service_id);

-- Audit logs
CREATE TABLE audit_logs (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    entity_type TEXT NOT NULL, -- domain, service, incident
    entity_id   UUID NOT NULL,
    action      TEXT NOT NULL, -- create, update, delete
    actor_email TEXT NOT NULL,
    before_data JSONB,
    after_data  JSONB,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX idx_audit_logs_entity ON audit_logs(entity_type, entity_id);
CREATE INDEX idx_audit_logs_created_at ON audit_logs(created_at DESC);

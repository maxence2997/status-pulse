# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project

StatusPulse — self-hosted service status page with TLS cert monitoring, health check dashboard, contradiction detection, and incident management. Go backend + React frontend, single binary deployment.

## Commands

```bash
# Development
make dev          # Start backend (:8080) + frontend (:5173) together
make dev-be       # Backend only
make dev-fe       # Frontend only (Vite, proxies /api to :8080)
make dev-mock     # Frontend with mock data, no backend needed (VITE_MOCK=true)

# Build
make build        # Production: npm build → go build → single binary with embedded frontend
make clean        # Remove binary and dist

# Test
go test ./internal/... -count=1           # All backend tests
go test ./internal/domain/service/ -v     # Single package
go test ./internal/... -run TestDetect    # Single test by name
cd web && npx tsc --noEmit                # Frontend type check
cd web && npm run build                   # Frontend build

# Helpers
make seed         # Seed test data (services, domains, health checks, incidents)
make token        # Print a dev JWT token (admin@example.com)

# Docker
docker compose up # App + PostgreSQL
```

## Architecture

Hexagonal architecture. Dependencies point inward: infrastructure → application → domain.

```
cmd/statuspulse/        Entry point, wiring
cmd/seed/               Seed data + fixtures (edit fixtures.go to change test data)
internal/
  domain/
    entity/             Entities: Service, Domain, HealthCheck, Incident, etc.
    port/               Interfaces: repository ports, Notifier, CertChecker, HealthChecker
    service/            Pure domain logic: contradiction detection, cert expiry rules, notification builders
  application/          Use cases: DomainUseCase, ServiceUseCase, HealthCheckUseCase, etc.
  adapter/http/         Gin handlers, middleware (auth, admin), router, SPA handler
  infrastructure/
    postgres/           Repository implementations, migrations, connection pool
    tls/                TLS certificate checker
    healthcheck/        HTTP two-stage health checker
    notification/       LogNotifier (stub — swap for real email provider)
    worker/             Background schedulers (health check, cert check, data retention)
    config/             Environment variable config
web/                    Vite + React + TypeScript + Tailwind CSS v4
web.go                  go:embed for web/dist
```

## Key Design Decisions

- **Domain layer has zero infrastructure imports.** No database, no HTTP client in domain/.
- **Dark-only theme.** CSS variables in index.css, no light/dark toggle.
- **Trust but verify.** Services self-report status via `/health/pulse`. StatusPulse flags under-reporting (need_verify) but accepts self-escalation.
- **Unified subscriptions.** `notification_subscriptions` uses `entity_type` + `entity_id` for both services and domains. No `notify_emails` on entities.
- **Pre-check before adding.** Services must pass `/health` + `/health/pulse` validation. Domains must pass TLS handshake. Enforced in handlers.
- **Service hostname accepts IP:port.** When hostname is an IP, domain auto-linkage is skipped.
- **Notification rules.** unhealthy = immediate, degraded = consecutive 2, need_verify = no notification, cert critical/expired/error = notify, cert normal/expiring_soon = no notification.

## Database

PostgreSQL. Migrations auto-run on startup via golang-migrate (embedded SQL files). Local default: `postgres://statuspulse:statuspulse@localhost:5432/statuspulse?sslmode=disable`.

3 migration files: 000001_init (all tables), 000002_admins, 000003_unified_subscriptions.

## Frontend Mock Mode

`VITE_MOCK=true` or `make dev-mock` — swaps API client to return fixture data from `web/src/mocks/`. No backend or database needed. Edit `web/src/mocks/data.ts` for mock data.

## Conventions

- **Logger:** zap (not slog). All error paths must log.
- **HTTP framework:** Gin. Handlers use `c.ShouldBindJSON`, `c.JSON`, `c.Param`, `c.Query`.
- **Notification adapter:** `port.Notifier` interface. Current impl is `LogNotifier` (logs only). Swap adapter to send real emails — zero change to business logic.
- **Service categories:** Predefined `backend`, `frontend` + custom via "Other" option.
- **Cert statuses:** normal (>30d), expiring_soon (8-30d), critical (≤7d), expired, error.
- **API metrics time window:** `since`/`until` (ISO8601), not `period`. StatusPulse passes `?since=<last_check_time>` to `/health/pulse`.

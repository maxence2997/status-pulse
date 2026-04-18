# StatusPulse

A self-hosted service status page with TLS certificate monitoring, health check dashboard, and incident management. Built with Go + React, deployed as a single binary.

![Services Dashboard](docs/screenshots/services.png)

## What it does

- **Service Health Monitoring** — Two-stage health checks (`/health` + `/health/pulse`) with dependency tracking, API success rates, and response time
- **TLS Certificate Monitoring** — Tracks certificate expiry across all your domains, alerts at 7/3 days before expiration
- **Contradiction Detection** — Flags services that under-report their severity ("trust but verify")
- **Incident Management** — Track and communicate incidents with status timeline
- **Notification Subscriptions** — Users subscribe to services/domains they care about

![Domains Dashboard](docs/screenshots/domains.png)

## Quick Start

### Prerequisites

- Go 1.26+
- Node.js 22+
- PostgreSQL 15+

### 1. Clone and setup database

```bash
git clone https://github.com/maxence2997/status-pulse.git
cd status-pulse

# Create database
createdb statuspulse
```

### 2. Run locally

```bash
# Start backend + frontend dev servers
make dev

# Or frontend only with mock data (no backend needed)
make dev-mock
```

The app runs at `http://localhost:5173` (frontend) proxying API to `http://localhost:8080` (backend).

### 3. Seed test data

```bash
make seed
```

## Production Deployment

### Build

```bash
make build
# Output: ./statuspulse (single binary with embedded frontend)
```

### Docker

```bash
docker compose up
```

### Environment Variables

| Variable | Required | Description |
|----------|----------|-------------|
| `DATABASE_URL` | Yes | PostgreSQL connection string |
| `GOOGLE_CLIENT_ID` | Yes | Google OAuth Client ID |
| `GOOGLE_CLIENT_SECRET` | Yes | Google OAuth Client Secret |
| `JWT_SECRET` | Yes | JWT signing key (random string) |
| `BASE_URL` | No | Public URL for OAuth redirect (default: `http://localhost:{PORT}`) |
| `ALLOWED_EMAILS` | No | Glob patterns for login access, comma-separated (default: allow all) |
| `ADMIN_EMAILS` | No | Admin emails, comma-separated |
| `PORT` | No | HTTP port (default: `8080`) |
| `DATA_RETENTION_DAYS` | No | Health check data retention (default: `30`) |

Example:

```env
DATABASE_URL=postgres://statuspulse:statuspulse@localhost:5432/statuspulse?sslmode=disable
GOOGLE_CLIENT_ID=xxx.apps.googleusercontent.com
GOOGLE_CLIENT_SECRET=GOCSPX-xxx
JWT_SECRET=your-random-secret-here
BASE_URL=https://status.yourcompany.com
ALLOWED_EMAILS=*@yourcompany.com, admin@gmail.com
ADMIN_EMAILS=admin@yourcompany.com
```

### Google OAuth Setup

1. Go to [Google Cloud Console](https://console.cloud.google.com/apis/credentials)
2. Create OAuth 2.0 Client ID (Web application)
3. Set Authorized redirect URI to `{BASE_URL}/api/auth/google/callback`

## How Services Integrate

Each service implements two endpoints:

### `GET /health` — Basic liveness

Return HTTP 200 if alive. Any other status = unhealthy.

### `GET /health/pulse?since=<ISO8601>` — Deep health

```json
{
  "service": "order-service",
  "version": "1.2.3",
  "status": "healthy",
  "dependencies": [
    { "name": "postgresql", "type": "database", "status": "healthy" },
    { "name": "redis", "type": "cache", "status": "healthy" }
  ],
  "api_metrics": {
    "since": "2026-04-18T08:00:00Z",
    "until": "2026-04-18T08:05:00Z",
    "endpoints": [
      { "path": "POST /api/orders", "total": 1200, "status_2xx": 1150, "status_4xx": 40, "status_5xx": 10 }
    ]
  }
}
```

**Required fields:** `service`, `version`, `status`, `dependencies` (accepts `[]`)

**Optional:** `api_metrics` (include only if your service tracks request metrics)

**The `since` parameter:** StatusPulse passes the timestamp of the last check. Your service should return metrics aggregated since that time. If `since` is not provided, fall back to a default window (e.g. 5 minutes).

## Contradiction Detection

StatusPulse doesn't blindly trust service reports. It computes expected severity from the data and flags under-reporting:

| Data shows | Service reports | Result |
|-----------|----------------|--------|
| 5XX > 50% or dep unhealthy | healthy or degraded | **need_verify** |
| 5XX > 10% or dep degraded | healthy | **need_verify** |
| Anything | Same or worse | OK (self-escalation accepted) |

This creates positive pressure for teams to fix their health reporting logic.

## Architecture

```
Single binary (Go + embedded React SPA)
├── HTTP API (Gin)
├── Health Check Scheduler (goroutine pool, per-service intervals)
├── Cert Check Scheduler (every 6 hours)
├── Notification Dispatcher (log-based stub, interface-ready for SMTP/Telegram)
└── Data Retention Job (daily cleanup)
```

- **Hexagonal architecture**: domain logic has zero infrastructure imports
- **Single pod deployment**: K8s restart policy + liveness probe is sufficient for the scale
- **Pre-check validation**: services must pass `/health` + `/health/pulse` check before being added

## Roles

| Role | Permissions |
|------|------------|
| Public | View dashboards (services, domains, incidents) |
| Logged in | Subscribe/unsubscribe to notifications |
| Admin | CRUD services/domains, manage incidents, bulk import |

## Development

```bash
make dev          # Start backend + frontend
make dev-fe       # Frontend only (Vite on :5173)
make dev-be       # Backend only (Go on :8080)
make dev-mock     # Frontend with mock data (no backend needed)
make build        # Production build
make seed         # Seed test data
make token        # Generate dev JWT token
```

## Tech Stack

- **Backend**: Go 1.26, Gin, PostgreSQL, golang-migrate
- **Frontend**: React, TypeScript, Vite, Tailwind CSS v4
- **Deployment**: Single binary via `go:embed`, multi-stage Dockerfile (distroless)

## License

MIT

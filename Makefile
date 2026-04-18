.PHONY: dev dev-frontend dev-backend build clean seed token

# ──────────────────────────────────────────────
# Development
# ──────────────────────────────────────────────

# Start both frontend and backend dev servers.
# If one is already running, only starts the other.
dev:
	@$(MAKE) -j2 dev-backend dev-frontend

# Vite dev server (port 5173, proxies /api to :8080)
dev-frontend:
	@if lsof -i :5173 -sTCP:LISTEN -t >/dev/null 2>&1; then \
		echo "[frontend] already running on :5173"; \
	else \
		echo "[frontend] starting vite dev server on :5173..."; \
		cd web && npm run dev; \
	fi

# Go backend (port 8080)
dev-backend:
	@if lsof -i :8080 -sTCP:LISTEN -t >/dev/null 2>&1; then \
		echo "[backend] already running on :8080"; \
	else \
		echo "[backend] starting go server on :8080..."; \
		DATABASE_URL="postgres://statuspulse:statuspulse@localhost:5432/statuspulse?sslmode=disable" \
		JWT_SECRET=dev-secret \
		go run ./cmd/statuspulse; \
	fi

# ──────────────────────────────────────────────
# Build
# ──────────────────────────────────────────────

# Production build: frontend → embed → single binary
build:
	cd web && npm ci && npm run build
	CGO_ENABLED=0 go build -o statuspulse ./cmd/statuspulse

clean:
	rm -f statuspulse
	rm -rf web/dist

# ──────────────────────────────────────────────
# Helpers
# ──────────────────────────────────────────────

seed:
	go run ./cmd/seed

token:
	@go run ./cmd/gentoken

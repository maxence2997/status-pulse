.PHONY: dev dev-fe dev-be dev-mock build clean seed token

# ──────────────────────────────────────────────
# Development
# ──────────────────────────────────────────────

# Start both frontend and backend dev servers.
# If one is already running, only starts the other.
dev:
	@$(MAKE) -j2 dev-be dev-fe

# Vite dev server (port 5173, proxies /api to :8080)
dev-fe:
	@if lsof -i :5173 -sTCP:LISTEN -t >/dev/null 2>&1; then \
		echo "[frontend] already running on :5173"; \
	else \
		echo "[frontend] starting vite dev server on :5173..."; \
		cd web && npm run dev; \
	fi

# Go backend (port 8080)
dev-be:
	@if lsof -i :8080 -sTCP:LISTEN -t >/dev/null 2>&1; then \
		echo "[backend] already running on :8080"; \
	else \
		echo "[backend] starting go server on :8080..."; \
		DATABASE_URL="postgres://statuspulse:statuspulse@localhost:5432/statuspulse?sslmode=disable" \
		JWT_SECRET=dev-secret \
		go run ./cmd/statuspulse; \
	fi

# Frontend only with mock data (no backend needed)
dev-mock:
	@echo "[mock] starting frontend with mock data on :5173..."
	cd web && VITE_MOCK=true npm run dev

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

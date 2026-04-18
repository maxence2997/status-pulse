# ── Stage 1: Build frontend ──
FROM node:24-alpine AS frontend
WORKDIR /app/web
COPY web/package.json web/package-lock.json ./
RUN --mount=type=cache,target=/root/.npm \
    npm ci
COPY web/ ./
RUN npm run build

# ── Stage 2: Build Go binary ──
FROM golang:1.26-alpine AS backend
WORKDIR /app

# Download dependencies first (cached unless go.mod/go.sum change).
COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod \
    go mod download

# Copy source and embedded frontend assets.
COPY . .
COPY --from=frontend /app/web/dist ./web/dist

RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 go build \
      -ldflags="-s -w" \
      -o /statuspulse \
      ./cmd/statuspulse

# ── Stage 3: Runtime ──
FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=backend /statuspulse /statuspulse
EXPOSE 8080
ENTRYPOINT ["/statuspulse"]

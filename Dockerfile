# ── Stage 1: Build frontend ──
FROM node:24-alpine AS frontend
WORKDIR /app/web
COPY web/package.json web/package-lock.json ./
RUN npm ci
COPY web/ ./
RUN npm run build

# ── Stage 2: Build Go binary ──
FROM golang:1.26-alpine AS backend
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
COPY --from=frontend /app/web/dist ./web/dist
RUN CGO_ENABLED=0 go build -o /statuspulse ./cmd/statuspulse

# ── Stage 3: Runtime ──
FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=backend /statuspulse /statuspulse
EXPOSE 8080
ENTRYPOINT ["/statuspulse"]

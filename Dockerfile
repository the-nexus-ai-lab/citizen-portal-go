# ───────────────────────────────────────────────────────────
# Multi-stage Dockerfile for citizen-portal-go
# Optimized for Cloud Run: tiny image, fast cold starts
# ───────────────────────────────────────────────────────────

# ─── Build ─────────────────────────────────────────────────
FROM golang:1.22-alpine AS builder

RUN apk add --no-cache git ca-certificates

WORKDIR /src

# Cache dependencies first (layer optimization)
COPY go.mod go.sum ./
RUN go mod download

# Build the binary
COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -ldflags="-s -w" -o /app/server ./cmd/server

# ─── Runtime ───────────────────────────────────────────────
FROM alpine:3.19

RUN apk add --no-cache ca-certificates tzdata

# Create non-root user
RUN adduser -D -u 1001 appuser

WORKDIR /app
COPY --from=builder /app/server .

# Copy migrations (needed at runtime for RunMigrations)
COPY --from=builder /src/internal/database/migrations ./internal/database/migrations

USER appuser

# Health check
HEALTHCHECK --interval=30s --timeout=5s --start-period=5s --retries=3 \
    CMD wget --no-verbose --tries=1 --spider http://localhost:${PORT:-8080}/api/health || exit 1

EXPOSE 8080

CMD ["/app/server"]

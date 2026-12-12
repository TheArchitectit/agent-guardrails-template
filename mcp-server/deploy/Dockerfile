# spec: MCP-IMAGE-CODEX-CLIENT-ACCEPTANCE-01, MCP-DOCKER-CONTEXT-01
# Build stage
FROM golang:1.26.11-alpine@sha256:ecb67f987aa1a57794c91d19ade7ae0209f2f0f5496aaef9e6ae85ddf92d02ab AS builder

WORKDIR /app

# Install build dependencies (gcc/g++/musl-dev required for CGO + SQLite)
RUN apk add --no-cache git ca-certificates tzdata gcc g++ musl-dev

# Copy go mod files
COPY go.mod go.sum ./
RUN go mod download && go mod verify

# Copy source code
COPY . .

# Build arguments for versioning
ARG VERSION=dev
ARG BUILD_TIME
ARG GIT_COMMIT

# Build the server with ldflags for version info
# CGO_ENABLED=1 required for SQLite; static linking keeps the binary self-contained
RUN CGO_ENABLED=1 GOOS=linux go build \
    -a -installsuffix cgo \
    -tags "sqlite_omit_load_extension" \
    -ldflags "-w -s -linkmode external -extldflags \"-static\" \
        -X main.version=${VERSION} \
        -X main.buildTime=${BUILD_TIME} \
        -X main.gitCommit=${GIT_COMMIT}" \
    -o server ./cmd/server

# Build the explicit, versioned migration job used by the laptop Compose pilot.
RUN CGO_ENABLED=0 GOOS=linux go build -o /app/run-migrations ./scripts/run_migrations.go
RUN test -x /app/run-migrations

# Final stage - distroless with ca-certificates for TLS
FROM gcr.io/distroless/static:nonroot@sha256:e2e927ec666bae08560abb3c55d0659eceabb657f56b6782ab500a9fc7f555e3

# Copy CA certificates from builder for TLS connections
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=builder /usr/share/zoneinfo /usr/share/zoneinfo

# Non-root user (distroless nonroot user)
USER 65532:65532

# Copy binary
COPY --from=builder --chown=65532:65532 /app/server /server
COPY --from=builder --chown=65532:65532 /app/run-migrations /run-migrations
COPY --from=builder --chown=65532:65532 /app/internal/database/migrations /app/internal/database/migrations

# Copy Web UI files
COPY --from=builder --chown=65532:65532 /app/web /app/web

# Copy prevention rules for syncing
COPY --from=builder --chown=65532:65532 /app/.guardrails/prevention-rules /app/docs

# Expose ports
# 8080 - MCP server
# 8081 - Web UI
# 8082 - Health/metrics (optional separation)
EXPOSE 8080 8081

# No HEALTHCHECK in Dockerfile - use container orchestrator health checks
# This avoids the issue of running the binary incorrectly
# For Docker Compose/Kubernetes, use:
#   healthcheck:
#     test: ["CMD", "wget", "--no-verbose", "--tries=1", "--spider", "http://localhost:8081/health/live"]
#     interval: 30s
#     timeout: 5s
#     retries: 3
#     start_period: 10s

ENTRYPOINT ["/server"]

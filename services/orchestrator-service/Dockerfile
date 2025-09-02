# =============================================================================
# Privycs Orchestrator Service - Multi-Protocol VPN Management
# Features: WireGuard, OpenVPN, IPSec orchestration, agent coordination
# Target: < 100MB | Security: Service mesh integration
# =============================================================================

FROM golang:1.21-alpine AS builder
RUN adduser -D -s /bin/sh -u 1001 appuser
RUN apk add --no-cache git ca-certificates tzdata
ENV CGO_ENABLED=0 GOOS=linux GOARCH=amd64
WORKDIR /build
COPY go.mod go.sum ./
RUN go mod download && go mod verify
COPY . .
RUN go build \
    -a -installsuffix cgo \
    -ldflags="-w -s -X main.version=v0.1.4 -X main.service=orchestrator-service" \
    -o /app/orchestrator-service \
    ./services/orchestrator-service
RUN chmod +x /app/orchestrator-service

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=builder --chown=nonroot:nonroot /app/orchestrator-service /app/orchestrator-service
USER nonroot:nonroot
EXPOSE 8083
HEALTHCHECK --interval=25s --timeout=3s --start-period=15s --retries=3 \
    CMD ["/app/orchestrator-service", "--health"]
ENTRYPOINT ["/app/orchestrator-service"]
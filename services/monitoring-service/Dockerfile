# =============================================================================
# Privycs Monitoring Service - Real-time System & VPN Monitoring
# Features: Prometheus integration, alerting, system health, performance
# Target: < 100MB | Observability: OpenTelemetry tracing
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
    -ldflags="-w -s -X main.version=v0.1.4 -X main.service=monitoring-service" \
    -o /app/monitoring-service \
    ./services/monitoring-service
RUN chmod +x /app/monitoring-service

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=builder --chown=nonroot:nonroot /app/monitoring-service /app/monitoring-service
USER nonroot:nonroot
EXPOSE 8084 9090
HEALTHCHECK --interval=15s --timeout=2s --start-period=10s --retries=3 \
    CMD ["/app/monitoring-service", "--health"]
ENTRYPOINT ["/app/monitoring-service"]
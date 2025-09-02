# =============================================================================
# Privycs Notification Service - Multi-channel Alert System
# Features: Email, SMS, Slack, webhook notifications, alert routing
# Target: < 100MB | Reliability: Queue-based processing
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
    -ldflags="-w -s -X main.version=v0.1.4 -X main.service=notification-service" \
    -o /app/notification-service \
    ./services/notification-service
RUN chmod +x /app/notification-service

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=builder --chown=nonroot:nonroot /app/notification-service /app/notification-service
USER nonroot:nonroot
EXPOSE 8086
HEALTHCHECK --interval=30s --timeout=3s --start-period=15s --retries=3 \
    CMD ["/app/notification-service", "--health"]
ENTRYPOINT ["/app/notification-service"]
# =============================================================================
# Privycs Analytics Service - Traffic Analysis & Business Intelligence
# Features: Traffic analytics, usage reports, compliance reporting
# Target: < 100MB | Performance: Time-series data processing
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
    -ldflags="-w -s -X main.version=v0.1.4 -X main.service=analytics-service" \
    -o /app/analytics-service \
    ./services/analytics-service
RUN chmod +x /app/analytics-service

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=builder --chown=nonroot:nonroot /app/analytics-service /app/analytics-service
USER nonroot:nonroot
EXPOSE 8085
HEALTHCHECK --interval=20s --timeout=3s --start-period=10s --retries=3 \
    CMD ["/app/analytics-service", "--health"]
ENTRYPOINT ["/app/analytics-service"]
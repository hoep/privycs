# =============================================================================
# Privycs Security Service - Zero-Trust & Firewall Management
# Features: IPtables, VPN policies, threat detection, compliance
# Target: < 100MB | Security: Minimal attack surface
# =============================================================================

FROM golang:1.21-alpine AS builder
RUN adduser -D -s /bin/sh -u 1001 appuser
RUN apk add --no-cache git ca-certificates tzdata iptables-dev
ENV CGO_ENABLED=0 GOOS=linux GOARCH=amd64
WORKDIR /build
COPY go.mod go.sum ./
RUN go mod download && go mod verify
COPY . .
RUN go build \
    -a -installsuffix cgo \
    -ldflags="-w -s -X main.version=v0.1.4 -X main.service=security-service" \
    -o /app/security-service \
    ./services/security-service
RUN chmod +x /app/security-service

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=builder --chown=nonroot:nonroot /app/security-service /app/security-service
USER nonroot:nonroot
EXPOSE 8082
HEALTHCHECK --interval=30s --timeout=5s --start-period=20s --retries=3 \
    CMD ["/app/security-service", "--health"]
ENTRYPOINT ["/app/security-service"]
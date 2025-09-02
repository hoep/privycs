# =============================================================================
# Privycs API Gateway - Enterprise VPN Management Platform
# Optimized Multi-Stage Build: Target < 100MB
# Security: Distroless runtime, mTLS, rate limiting
# =============================================================================

FROM golang:1.21-alpine AS builder

# Security: Create non-root build user
RUN adduser -D -s /bin/sh -u 1001 appuser

# Install build dependencies
RUN apk add --no-cache git ca-certificates tzdata

# Build environment
ENV CGO_ENABLED=0 GOOS=linux GOARCH=amd64

WORKDIR /build

# Dependency management (better caching)
COPY go.mod go.sum ./
RUN go mod download && go mod verify

# Copy source
COPY . .

# Build with optimizations
RUN go build \
    -a -installsuffix cgo \
    -ldflags="-w -s -X main.version=v0.1.4 -X main.service=api-gateway" \
    -o /app/api-gateway \
    ./services/api-gateway

# Verify binary
RUN chmod +x /app/api-gateway

# -----------------------------------------------------------------------------
# Runtime Stage: Distroless for security
# -----------------------------------------------------------------------------
FROM gcr.io/distroless/static-debian12:nonroot

# Copy certificates
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/

# Copy binary
COPY --from=builder --chown=nonroot:nonroot /app/api-gateway /app/api-gateway

# Security: Non-root user
USER nonroot:nonroot

# API Gateway ports
EXPOSE 8080 8443

# Health check
HEALTHCHECK --interval=15s --timeout=3s --start-period=10s --retries=3 \
    CMD ["/app/api-gateway", "--health"]

ENTRYPOINT ["/app/api-gateway"]
CMD ["--config", "/etc/privycs/api-gateway.yaml"]
# =============================================================================
# Privycs User Service - Authentication & User Management
# Features: MFA, LDAP/AD, RBAC, GDPR compliance
# Target: < 100MB | Security: Zero-trust architecture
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
    -ldflags="-w -s -X main.version=v0.1.4 -X main.service=user-service" \
    -o /app/user-service \
    ./services/user-service
RUN chmod +x /app/user-service

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=builder --chown=nonroot:nonroot /app/user-service /app/user-service
USER nonroot:nonroot
EXPOSE 8081
HEALTHCHECK --interval=20s --timeout=3s --start-period=15s --retries=3 \
    CMD ["/app/user-service", "--health"]
ENTRYPOINT ["/app/user-service"]
# =============================================================================
# Privycs Agent Registry - Distributed Agent Management
# Features: Agent registration, heartbeat, configuration distribution
# Target: < 100MB | Reliability: High-availability clustering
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
    -ldflags="-w -s -X main.version=v0.1.4 -X main.service=agent-registry" \
    -o /app/agent-registry \
    ./services/agent-registry
RUN chmod +x /app/agent-registry

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=builder --chown=nonroot:nonroot /app/agent-registry /app/agent-registry
USER nonroot:nonroot
EXPOSE 8088
HEALTHCHECK --interval=20s --timeout=3s --start-period=15s --retries=3 \
    CMD ["/app/agent-registry", "--health"]
ENTRYPOINT ["/app/agent-registry"]
# =============================================================================
# Privycs Worker Service - Background Job Processing
# Features: Certificate generation, config updates, maintenance tasks
# Target: < 100MB | Scalability: Horizontal job processing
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
    -ldflags="-w -s -X main.version=v0.1.4 -X main.service=worker-service" \
    -o /app/worker-service \
    ./services/worker-service
RUN chmod +x /app/worker-service

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=builder --chown=nonroot:nonroot /app/worker-service /app/worker-service
USER nonroot:nonroot
EXPOSE 8087
HEALTHCHECK --interval=25s --timeout=3s --start-period=10s --retries=3 \
    CMD ["/app/worker-service", "--health"]
ENTRYPOINT ["/app/worker-service"]
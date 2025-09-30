FROM golang:1.19-alpine AS builder

WORKDIR /build
COPY go.mod go.sum ./
RUN go mod download && go mod verify

COPY . .
RUN go build -o /app/privycs .

FROM alpine:3.18
RUN apk --no-cache add ca-certificates
WORKDIR /root/
COPY --from=builder /app/privycs .

EXPOSE 8080
CMD ["./privycs"]

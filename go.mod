module github.com/privycs/privycs

go 1.21

require (
	github.com/gofiber/fiber/v2 v2.50.0
	github.com/golang-jwt/jwt/v5 v5.0.0
	github.com/lib/pq v1.10.9
	github.com/golang-migrate/migrate/v4 v4.16.2
	github.com/redis/go-redis/v9 v9.2.1
	github.com/nats-io/nats.go v1.31.0
	google.golang.org/grpc v1.58.3
	google.golang.org/protobuf v1.31.0
	github.com/hashicorp/vault/api v1.10.0
	github.com/prometheus/client_golang v1.17.0
	go.opentelemetry.io/otel v1.19.0
	go.opentelemetry.io/otel/trace v1.19.0
	go.opentelemetry.io/otel/exporters/jaeger v1.17.0
	github.com/google/uuid v1.4.0
	github.com/spf13/viper v1.17.0
	github.com/go-playground/validator/v10 v10.15.5
	github.com/swaggo/swag v1.16.2
	github.com/swaggo/fiber-swagger v1.3.0
	golang.org/x/crypto v0.14.0
	golang.org/x/time v0.3.0
)
.PHONY: help dev build test clean docker-up docker-down migrate lint security-scan format deps

# Default target
help: ## Show this help message
	@echo 'Usage: make [target]'
	@echo ''
	@echo 'Targets:'
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  %-15s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

# Development
dev: ## Start development environment
	docker-compose up -d postgres redis nats prometheus grafana jaeger vault mailhog
	@echo "Development environment started"
	@echo "Services available at:"
	@echo "  PostgreSQL: localhost:5432"
	@echo "  Redis: localhost:6379"  
	@echo "  NATS: localhost:4222"
	@echo "  Prometheus: http://localhost:9090"
	@echo "  Grafana: http://localhost:3001 (admin/admin_dev_password)"
	@echo "  Jaeger: http://localhost:16686"
	@echo "  Vault: http://localhost:8200 (token: dev_root_token_change_in_prod)"
	@echo "  MailHog: http://localhost:8025"

dev-stop: ## Stop development environment
	docker-compose down
	@echo "Development environment stopped"

# Build
build: ## Build all services
	@echo "Building all services..."
	@for service in services/*; do \
		if [ -d "$$service" ] && [ -f "$$service/main.go" ]; then \
			echo "Building $$service..."; \
			cd $$service && go build -o ../../bin/$$(basename $$service) .; \
			cd ../..; \
		fi \
	done
	@echo "Building agent..."
	@if [ -f "agent/main.go" ]; then \
		cd agent && go build -o ../bin/privycs-agent .; \
	fi

# Testing
test: ## Run all tests
	@echo "Running tests..."
	go test -v -race -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

test-unit: ## Run unit tests only
	go test -v -short -race -coverprofile=unit_coverage.out ./...

test-integration: ## Run integration tests only
	go test -v -run Integration -race ./...

benchmark: ## Run benchmarks
	go test -bench=. -benchmem ./...

# Code Quality
lint: ## Run linters
	@echo "Running linters..."
	gofmt -s -w .
	go vet ./...
	golangci-lint run ./...
	@echo "Linting completed"

format: ## Format code
	gofmt -s -w .
	goimports -w .

security-scan: ## Run security scans
	@echo "Running security scans..."
	gosec -fmt json -out gosec-report.json ./...
	govulncheck ./...
	@echo "Security scan completed"

# Dependencies
deps: ## Download and tidy dependencies
	go mod download
	go mod tidy
	go mod verify

deps-update: ## Update dependencies
	go get -u ./...
	go mod tidy

# Database
migrate-up: ## Run database migrations up
	@echo "Running migrations..."
	migrate -path migrations -database "postgres://privycs:dev_password_change_in_prod@localhost:5432/privycs_dev?sslmode=disable" up

migrate-down: ## Run database migrations down
	@echo "Rolling back migrations..."
	migrate -path migrations -database "postgres://privycs:dev_password_change_in_prod@localhost:5432/privycs_dev?sslmode=disable" down

migrate-create: ## Create new migration (usage: make migrate-create NAME=migration_name)
	@if [ -z "$(NAME)" ]; then \
		echo "Error: NAME is required. Usage: make migrate-create NAME=migration_name"; \
		exit 1; \
	fi
	migrate create -ext sql -dir migrations $(NAME)

# Docker
docker-build: ## Build Docker images
	@echo "Building Docker images..."
	@for service in services/*; do \
		if [ -d "$$service" ] && [ -f "$$service/Dockerfile" ]; then \
			echo "Building Docker image for $$service..."; \
			docker build -t privycs/$$(basename $$service):dev $$service; \
		fi \
	done
	@if [ -f "agent/Dockerfile" ]; then \
		echo "Building Docker image for agent..."; \
		docker build -t privycs/agent:dev agent; \
	fi

docker-up: ## Start all services with Docker Compose
	docker-compose up -d

docker-down: ## Stop all services
	docker-compose down -v

docker-logs: ## Show Docker logs
	docker-compose logs -f

# Development Tools
generate: ## Generate code (protobuf, swagger, etc.)
	@echo "Generating code..."
	@if [ -d "proto" ]; then \
		protoc --go_out=. --go-grpc_out=. proto/*.proto; \
	fi
	swag init -g cmd/api-gateway/main.go

proto-gen: ## Generate protobuf code
	@echo "Generating protobuf code..."
	@if [ -d "proto" ]; then \
		protoc --go_out=. --go-grpc_out=. proto/*.proto; \
	fi

swagger-gen: ## Generate Swagger documentation
	swag init -g cmd/api-gateway/main.go

# Cleanup
clean: ## Clean build artifacts
	rm -rf bin/
	rm -rf coverage.out coverage.html
	rm -rf gosec-report.json
	go clean ./...

clean-all: clean docker-down ## Clean everything including Docker volumes
	docker system prune -f
	docker volume prune -f

# Git hooks
install-hooks: ## Install Git hooks
	@echo "Installing Git hooks..."
	cp scripts/pre-commit .git/hooks/pre-commit
	chmod +x .git/hooks/pre-commit
	@echo "Git hooks installed"

# Compliance
compliance-check: ## Run CLAUDE.md compliance checks
	@echo "Running CLAUDE.md compliance checks..."
	@./scripts/claude-compliance-check.sh

# CI/CD
ci: deps lint test security-scan ## Run CI pipeline
	@echo "CI pipeline completed successfully"

# Development utilities
serve-docs: ## Serve documentation locally
	@echo "Starting documentation server..."
	@if command -v mkdocs > /dev/null; then \
		mkdocs serve; \
	else \
		echo "mkdocs not found. Install with: pip install mkdocs"; \
	fi

health-check: ## Check health of all services
	@echo "Checking service health..."
	@curl -f http://localhost:5432 || echo "PostgreSQL: DOWN"
	@curl -f http://localhost:6379 || echo "Redis: DOWN"
	@curl -f http://localhost:4222 || echo "NATS: DOWN"
	@curl -f http://localhost:9090/-/healthy || echo "Prometheus: DOWN"
	@curl -f http://localhost:3001/api/health || echo "Grafana: DOWN"

# Environment setup
setup: ## Setup development environment
	@echo "Setting up development environment..."
	go mod download
	make install-hooks
	make dev
	sleep 10
	make migrate-up
	@echo "Development environment ready!"
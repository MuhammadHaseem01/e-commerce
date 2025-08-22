.PHONY: help install-deps build run-services test clean logs restart status

# Default target
help:
	@echo "E-Commerce Go Platform - Available Commands:"
	@echo ""
	@echo "Development:"
	@echo "  install-deps    Install Go dependencies"
	@echo "  build          Build all Go services"
	@echo "  run-services   Run all services locally"
	@echo "  run-gateway    Run API Gateway only"
	@echo "  run-user       Run User Service only"
	@echo "  run-product    Run Product Service only"
	@echo "  run-cart       Run Cart Service only"
	@echo "  run-order      Run Order Service only"
	@echo "  run-payment    Run Payment Service only"
	@echo "  run-notification Run Notification Service only"
	@echo ""
	@echo "Testing:"
	@echo "  test           Run tests for all services"
	@echo "  test-unit      Run unit tests only"
	@echo "  test-integration Run integration tests only"
	@echo "  test-coverage  Run tests with coverage"
	@echo ""
	@echo "Database:"
	@echo "  db-migrate     Run database migrations"
	@echo "  db-seed        Seed database with sample data"
	@echo "  db-reset       Reset all databases"
	@echo ""
	@echo "Docker:"
	@echo "  docker-build   Build all Docker images"
	@echo "  docker-up      Start all services with Docker"
	@echo "  docker-down    Stop all Docker services"
	@echo "  docker-logs    Show Docker logs"
	@echo ""
	@echo "Frontend:"
	@echo "  frontend-install Install frontend dependencies"
	@echo "  frontend-dev    Start frontend development server"
	@echo "  frontend-build  Build frontend for production"
	@echo ""
	@echo "Maintenance:"
	@echo "  logs           Show service logs"
	@echo "  status         Show service status"
	@echo "  clean          Clean build artifacts"
	@echo "  format         Format Go code"
	@echo "  lint           Lint Go code"

# Install Go dependencies
install-deps:
	@echo "Installing Go dependencies..."
	cd backend && go mod tidy
	cd backend && go mod download
	@echo "Go dependencies installed!"

# Build all Go services
build:
	@echo "Building all Go services..."
	@cd backend && go build -o bin/api-gateway ./cmd/api-gateway
	@cd backend && go build -o bin/user-service ./cmd/user-service
	@cd backend && go build -o bin/product-service ./cmd/product-service
	@cd backend && go build -o bin/cart-service ./cmd/cart-service
	@cd backend && go build -o bin/order-service ./cmd/order-service
	@cd backend && go build -o bin/payment-service ./cmd/payment-service
	@cd backend && go build -o bin/notification-service ./cmd/notification-service
	@echo "All services built successfully!"

# Run all services locally
run-services:
	@echo "Starting all services locally..."
	@cd backend && make run-all

# Run individual services
run-gateway:
	@echo "Starting API Gateway..."
	@cd backend && go run ./cmd/api-gateway

run-user:
	@echo "Starting User Service..."
	@cd backend && go run ./cmd/user-service

run-product:
	@echo "Starting Product Service..."
	@cd backend && go run ./cmd/product-service

run-cart:
	@echo "Starting Cart Service..."
	@cd backend && go run ./cmd/cart-service

run-order:
	@echo "Starting Order Service..."
	@cd backend && go run ./cmd/order-service

run-payment:
	@echo "Starting Payment Service..."
	@cd backend && go run ./cmd/payment-service

run-notification:
	@echo "Starting Notification Service..."
	@cd backend && go run ./cmd/notification-service

# Testing
test:
	@echo "Running tests for all services..."
	@cd backend && go test ./...

test-unit:
	@echo "Running unit tests..."
	@cd backend && go test -short ./...

test-integration:
	@echo "Running integration tests..."
	@cd backend && go test -tags=integration ./...

test-coverage:
	@echo "Running tests with coverage..."
	@cd backend && go test -coverprofile=coverage.out ./...
	@cd backend && go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

# Database operations
db-migrate:
	@echo "Running database migrations..."
	@cd backend && go run ./cmd/migrate

db-seed:
	@echo "Seeding database with sample data..."
	@cd backend && go run ./cmd/seed

db-reset:
	@echo "Resetting all databases..."
	@docker-compose down -v
	@docker-compose up -d user-db product-db order-db payment-db
	@sleep 10
	@echo "Databases reset and ready!"

# Docker operations
docker-build:
	@echo "Building all Docker images..."
	@docker-compose build

docker-up:
	@echo "Starting all services with Docker..."
	@docker-compose up -d

docker-down:
	@echo "Stopping all Docker services..."
	@docker-compose down

docker-logs:
	@echo "Showing Docker logs..."
	@docker-compose logs -f

# Frontend operations
frontend-install:
	@echo "Installing frontend dependencies..."
	@cd frontend && npm install

frontend-dev:
	@echo "Starting frontend development server..."
	@cd frontend && npm run dev

frontend-build:
	@echo "Building frontend for production..."
	@cd frontend && npm run build

# Maintenance
logs:
	@echo "Showing service logs..."
	@docker-compose logs -f

status:
	@echo "Service Status:"
	@docker-compose ps

clean:
	@echo "Cleaning build artifacts..."
	@cd backend && rm -rf bin/
	@cd backend && rm -f coverage.out coverage.html
	@cd frontend && rm -rf dist/
	@echo "Cleanup completed!"

format:
	@echo "Formatting Go code..."
	@cd backend && go fmt ./...
	@cd backend && goimports -w .

lint:
	@echo "Linting Go code..."
	@cd backend && golangci-lint run

# Development helpers
dev-setup:
	@echo "Setting up development environment..."
	@make install-deps
	@make frontend-install
	@make docker-up
	@echo "Development environment ready!"
	@echo "Frontend: http://localhost:3000"
	@echo "API Gateway: http://localhost:3000"
	@echo "Grafana: http://localhost:3001"
	@echo "Consul: http://localhost:8500"

dev-stop:
	@echo "Stopping development environment..."
	@make docker-down
	@echo "Development environment stopped!"

# Health checks
health-check:
	@echo "Performing health checks..."
	@echo "API Gateway: $$(curl -s -o /dev/null -w "%{http_code}" http://localhost:3000/health || echo "unavailable")"
	@echo "User Service: $$(curl -s -o /dev/null -w "%{http_code}" http://localhost:3001/health || echo "unavailable")"
	@echo "Product Service: $$(curl -s -o /dev/null -w "%{http_code}" http://localhost:3002/health || echo "unavailable")"
	@echo "Cart Service: $$(curl -s -o /dev/null -w "%{http_code}" http://localhost:3003/health || echo "unavailable")"
	@echo "Order Service: $$(curl -s -o /dev/null -w "%{http_code}" http://localhost:3004/health || echo "unavailable")"
	@echo "Payment Service: $$(curl -s -o /dev/null -w "%{http_code}" http://localhost:3005/health || echo "unavailable")"
	@echo "Notification Service: $$(curl -s -o /dev/null -w "%{http_code}" http://localhost:3006/health || echo "unavailable")"

# Monitoring
monitor:
	@echo "Opening monitoring dashboards..."
	@echo "Grafana: http://localhost:3001 (admin/admin)"
	@echo "Prometheus: http://localhost:9090"
	@echo "Consul: http://localhost:8500"
	@echo "Kibana: http://localhost:5601"
	@echo "RabbitMQ: http://localhost:15672 (admin/admin)"
	@echo "Jaeger: http://localhost:16686"

# Backup and restore
backup:
	@echo "Creating database backups..."
	@mkdir -p backups/$$(date +%Y%m%d_%H%M%S)
	@docker-compose exec -T user-db pg_dump -U postgres user_service > backups/$$(date +%Y%m%d_%H%M%S)/user_service.sql
	@docker-compose exec -T product-db pg_dump -U postgres product_service > backups/$$(date +%Y%m%d_%H%M%S)/product_service.sql
	@docker-compose exec -T order-db pg_dump -U postgres order_service > backups/$$(date +%Y%m%d_%H%M%S)/order_service.sql
	@docker-compose exec -T payment-db pg_dump -U postgres payment_service > backups/$$(date +%Y%m%d_%H%M%S)/payment_service.sql
	@echo "Backups created in backups/$$(date +%Y%m%d_%H%M%S)/"

# Production deployment
deploy-prod:
	@echo "Deploying to production..."
	@make docker-build
	@make docker-up
	@echo "Production deployment completed!"

# Development with hot reload
dev-hot:
	@echo "Starting development with hot reload..."
	@cd backend && air

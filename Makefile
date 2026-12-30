.PHONY: help build run test docker-up docker-down clean install-deps

help:
	@echo "Inventory Order Management System - Available Commands"
	@echo ""
	@echo "Development:"
	@echo "  make install-deps    - Install Go dependencies"
	@echo "  make build           - Build the application"
	@echo "  make run             - Run the application (requires SQL Server)"
	@echo "  make test            - Run all tests"
	@echo "  make test-concurrency- Run concurrency test (100 orders)"
	@echo ""
	@echo "Docker:"
	@echo "  make docker-up       - Start all services with Docker Compose"
	@echo "  make docker-down     - Stop all services"
	@echo "  make docker-logs     - Show Docker logs"
	@echo ""
	@echo "Cleanup:"
	@echo "  make clean           - Remove build artifacts"
	@echo "  make fmt             - Format Go code"
	@echo "  make lint            - Run golangci-lint (if installed)"
	@echo ""

install-deps:
	go mod download
	go mod tidy

build:
	CGO_ENABLED=1 go build -o app ./cmd/app

run:
	go run ./cmd/app/main.go

test:
	go test -v ./...

test-concurrency:
	go test -v -run TestStockIntegrity100ConcurrentOrders ./internal/service

test-coverage:
	go test -v -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out

docker-up:
	docker-compose up -d

docker-down:
	docker-compose down

docker-logs:
	docker-compose logs -f

docker-logs-api:
	docker-compose logs -f api

docker-logs-db:
	docker-compose logs -f mssql

clean:
	rm -f app
	rm -f coverage.out

fmt:
	go fmt ./...

lint:
	@command -v golangci-lint >/dev/null 2>&1 || echo "golangci-lint not installed. Install with: go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest"
	golangci-lint run ./...

vet:
	go vet ./...

# Frontend commands
frontend-install:
	cd frontend && npm install

frontend-start:
	cd frontend && npm start

frontend-build:
	cd frontend && npm run build

# Development workflow
dev: docker-up
	@echo "Starting development environment..."
	@echo "API available at http://localhost:8080"
	@echo "Frontend available at http://localhost:3000"
	@echo "Database available at localhost:1433"

dev-stop: docker-down
	@echo "Stopped development environment"

# Database utilities
db-create-backup:
	docker exec inventory-order-management-v1_mssql_1 \
		/opt/mssql-tools18/bin/sqlcmd -S localhost -U sa -P "StrongPass@123" \
		-Q "BACKUP DATABASE [Inventory] TO DISK = '/var/opt/mssql/backup/Inventory.bak'"

db-restore:
	docker exec inventory-order-management-v1_mssql_1 \
		/opt/mssql-tools18/bin/sqlcmd -S localhost -U sa -P "StrongPass@123" \
		-Q "RESTORE DATABASE [Inventory] FROM DISK = '/var/opt/mssql/backup/Inventory.bak'"

db-query:
	docker exec -it inventory-order-management-v1_mssql_1 \
		/opt/mssql-tools18/bin/sqlcmd -S localhost -U sa -P "StrongPass@123"

# Load testing
load-test:
	@command -v ab >/dev/null 2>&1 || (echo "Apache Bench not installed. Install with: apt-get install apache2-utils" && exit 1)
	@echo "Running load test: 1000 requests, 100 concurrent..."
	ab -n 1000 -c 100 http://localhost:8080/products/available

# Git workflow
commit-message:
	@echo "Commit message template:"
	@echo "  feat: Add new feature"
	@echo "  fix: Fix bug"
	@echo "  docs: Update documentation"
	@echo "  test: Add tests"
	@echo "  chore: Maintenance"
	@echo ""
	@echo "Example:"
	@echo "  git commit -m 'feat: add order creation endpoint'"

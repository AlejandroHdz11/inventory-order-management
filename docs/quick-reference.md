# Quick Reference

Details are in the [README](/README.md).

## Start

```bash
docker compose up -d --build
```

- Frontend: http://localhost:3000
- API: http://localhost:8080
- SQL Server: localhost:1433 (`sa` / `StrongPass@123`)
- Accounts (development only): `admin` / `Admin@123`, `client` / `Client@123`

## API

```bash
# Public
curl http://localhost:8080/health
curl -X POST http://localhost:8080/auth/login \
  -H "Content-Type: application/json" \
  -d '{"username": "admin", "password": "Admin@123"}'

# Any role: set TOKEN to data.token from the login response
curl http://localhost:8080/products -H "Authorization: Bearer $TOKEN"
curl http://localhost:8080/products/available -H "Authorization: Bearer $TOKEN"
curl http://localhost:8080/orders/email/customer@example.com -H "Authorization: Bearer $TOKEN"

curl -X POST http://localhost:8080/orders \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"email": "customer@example.com", "items": [{"product_id": 1, "quantity": 2}]}'

# Admin
curl -X POST http://localhost:8080/admin/products \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"name": "Widget Pro", "price": 29.99, "stock": 100}'

curl http://localhost:8080/admin/orders -H "Authorization: Bearer $TOKEN"

# Renew an expired token, or revoke it
curl -X POST http://localhost:8080/auth/refresh -H "Authorization: Bearer $TOKEN"
curl -X POST http://localhost:8080/auth/logout -H "Authorization: Bearer $TOKEN"
```

## Tests

```bash
go test ./...           # needs SQL Server
go test -short ./...    # no database
go test -v -run TestStockIntegrity100ConcurrentOrders ./internal/service
pre-commit run --all-files
```

## Make targets

| Target | Action |
|--------|--------|
| `make run` / `make build` | Run or compile the API (`build` enables CGO, so it needs a C compiler) |
| `make test` / `make test-concurrency` | Run all tests or the concurrency test |
| `make test-coverage` | Coverage report |
| `make docker-up` / `make docker-down` / `make docker-logs` | Manage the Compose stack |
| `make frontend-install` / `make frontend-start` / `make frontend-build` | Frontend tasks |
| `make fmt` / `make vet` / `make lint` | Code quality (`lint` needs golangci-lint) |

`make help` lists the main ones.

## Where things are

| Topic | File |
|-------|------|
| Stock logic | `internal/service/order.go` |
| Routes | `internal/server/server.go` |
| Tables | `internal/db/db.go` |
| Queries | `internal/repository/` |
| Configuration | `cmd/app/main.go`, `.env.example` |
| Web pages | `frontend/src/pages/` |
| Concurrency test | `internal/service/service_test.go` |

# Inventory Order Management System

Inventory and order management built with Go, React and SQL Server. Its main guarantee is that stock is never oversold, even when many orders arrive at the same time.

## Features

| Role | What it can do |
|------|----------------|
| Administrator | Create products (name, price, stock) and list all orders with their total and products |
| Customer | List products with stock, create an order with several products and quantities, and search orders by email |

Both roles sign in with username and password. An order is accepted completely or rejected completely. There are no partially fulfilled orders.

## Architecture

```
┌─────────────────┐         ┌──────────────┐         ┌──────────────┐
│   React app     │  REST   │   Go API     │   TDS   │  SQL Server  │
│  (PrimeReact)   │◄───────►│    (chi)     │◄───────►│     2022     │
└─────────────────┘         └──────────────┘         └──────────────┘
       :3000                     :8080                    :1433
```

- **Backend**: Go 1.27, chi/v5, go-mssqldb. Layers: `server` → `service` → `repository`, with shared types in `domain`.
- **Frontend**: React 18, PrimeReact 9.

## Quick start with Docker

Requires Docker with Docker Compose v2.17 or later.

```bash
git clone https://github.com/AlejandroHdz11/inventory-order-management-v1.git
cd inventory-order-management-v1
docker compose up -d --build
```

| Service | Address |
|---------|---------|
| Frontend | http://localhost:3000 |
| API | http://localhost:8080 |
| SQL Server | localhost:1433 (`sa` / `StrongPass@123`) |

Startup order: `mssql` becomes healthy, `mssql-init` creates the `Inventory` database, and then `api` starts and creates its schema and tables. `mssql-init` exiting after it finishes is expected.

The credentials in `docker-compose.yml` are for local development only.

### Changing the SQL Server password

SQL Server applies `SA_PASSWORD` only when the data volume is first created. After changing it, either keep using the old password or recreate the volume, which **deletes all data**:

```bash
docker compose down -v
docker compose up -d --build
```

### Behind a TLS-inspecting proxy

If a build fails with a certificate error (for example `TLS: server certificate not trusted`), put your organization's root CA in `certs/` as a PEM file with a `.crt` extension. These files are git-ignored. Images built this way trust that CA, so don't publish them.

## Local development

Requires Go 1.27+, Node.js 20+ and SQL Server 2022 (the Compose one works).

The API creates its schema and tables, but **not the database**. To use the Compose SQL Server:

```bash
docker compose up -d mssql mssql-init
```

With another server, create the database first (`CREATE DATABASE Inventory`).

### Backend

```bash
cp .env.example .env    # then adjust the values
go run ./cmd/app
```

The API retries the database connection 15 times, 2 seconds apart, before giving up.

Only one process can use port 8080. Stop the container first (`docker compose stop api`) or set another `SERVER_PORT`.

### Frontend

```bash
cd frontend
npm install
npm start
```

The frontend calls `http://localhost:8080` unless `REACT_APP_API_URL` is set, for example in `frontend/.env`. The value is read when the app is built or started by `npm`, so setting it on an already built container has no effect.

## Configuration

The API reads environment variables, and loads a `.env` file from the working directory if there is one.

| Variable | Default | Description |
|----------|---------|-------------|
| `SERVER_HOST` | `0.0.0.0` | Listen address |
| `SERVER_PORT` | `8080` | Listen port |
| `DB_SERVER` | `localhost` | SQL Server host |
| `DB_PORT` | `1433` | SQL Server port |
| `DB_NAME` | `Inventory` | Database, which must already exist |
| `DB_USER` | `sa` | Database user |
| `DB_PASSWORD` | `StrongPass@123` | Placeholder; always set it |
| `ADMIN_USERNAME` / `ADMIN_PASSWORD` | `admin` / `Admin@123` | Administrator account created at startup |
| `CLIENT_USERNAME` / `CLIENT_PASSWORD` | `client` / `Client@123` | Customer account created at startup |
| `TOKEN_TTL` | `1h` | Lifetime of a token |
| `SESSION_TTL` | `8h` | How long after login a token can still be renewed |

The default passwords are for local development only. The accounts are created when they don't exist; changing a password variable later does **not** update an existing account.

## Using the web app

Sign in with one of the accounts above. The tabs depend on the role, and **Logout** revokes the token.

**Customer** (`client`)

1. **Products**: products with stock greater than 0. Stock below 5 is highlighted.
2. **Create Order**: enter an email, add one or more products with their quantities, and submit. Adding the same product again increases its quantity.
3. **My Orders**: search by email to see your orders with their products.

**Administrator** (`admin`)

1. **Admin Panel**: create products and see a summary of all orders.
2. **Orders**: all orders, with the products, quantities and prices of each one.
3. **Products** and **Create Order** work as for a customer.

The web app renews an expired token without asking for the password. When the session ends it returns to the sign-in screen. The session is kept in `localStorage`, so it survives a page reload.

## Authentication

```bash
curl -X POST http://localhost:8080/auth/login \
  -H "Content-Type: application/json" \
  -d '{"username": "admin", "password": "Admin@123"}'
```

```json
{"data": {"token": "<token>", "expires_at": "2026-01-15T11:30:00Z", "user": {"id": 1, "username": "admin", "role": "admin"}}}
```

Send the token as `Authorization: Bearer <token>` on every request except `/health` and `/auth/login`.

- A token expires after `TOKEN_TTL` (1 hour). The API then answers `401 TOKEN_EXPIRED`.
- `POST /auth/refresh`, sent with the expired (or still valid) token, returns a new one and revokes the old one.
- Renewal stops `SESSION_TTL` (8 hours) after the login, so a stolen token cannot be renewed forever.
- `POST /auth/logout` revokes the token.
- Passwords are stored as PBKDF2-SHA256 hashes with a random salt per user. Only the SHA-256 hash of each token is stored.

## API

Successful responses are wrapped in `{"data": ...}` and errors are `{"error": "CODE", "message": "..."}`.

| Method | Path | Access | Description |
|--------|------|--------|-------------|
| GET | `/health` | Public | `{"status":"ok"}` (does not check the database) |
| POST | `/auth/login` | Public | Get a token |
| POST | `/auth/refresh` | Token, may be expired | Replace the token |
| POST | `/auth/logout` | Any role | Revoke the token |
| GET | `/products` | Any role | All products |
| GET | `/products/available` | Any role | Products with stock greater than 0 |
| POST | `/orders` | Any role | Create an order |
| GET | `/orders/email/{email}` | Any role | Orders of an email, newest first. A customer only gets orders created with their own account |
| POST | `/admin/products` | Admin | Create a product |
| GET | `/admin/orders` | Admin | All orders, newest first |

In the examples, `$TOKEN` is the value returned by `/auth/login`.

### Create a product

```bash
curl -X POST http://localhost:8080/admin/products \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"name": "Widget Pro", "price": 29.99, "stock": 100}'
```

`201 Created`:

```json
{"data": {"id": 1, "name": "Widget Pro", "price": 29.99, "stock": 100}}
```

`name` is required (up to 250 characters); `price` and `stock` cannot be negative.

### Create an order

```bash
curl -X POST http://localhost:8080/orders \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"email": "customer@example.com", "items": [{"product_id": 1, "quantity": 5}, {"product_id": 2, "quantity": 1}]}'
```

`201 Created`:

```json
{
  "data": {
    "id": 1,
    "email": "customer@example.com",
    "items": [
      {"product_id": 1, "product_name": "Widget Pro", "quantity": 5, "price": 29.99},
      {"product_id": 2, "product_name": "Gadget", "quantity": 1, "price": 10}
    ],
    "total": 159.95,
    "status": "completed",
    "created_at": "2024-01-15T10:30:00Z"
  }
}
```

Prices and the total are always calculated from the catalog. A price sent by the client is ignored.

`409 Conflict` when any product lacks stock (nothing is saved):

```json
{"error": "INSUFFICIENT_STOCK", "message": "Product 1: insufficient stock. Available: 3, Requested: 5"}
```

### Error codes

| Status | Code | Cause |
|--------|------|-------|
| 400 | `INVALID_INPUT` | Malformed body, missing email or items, or a non-positive `product_id` or `quantity` |
| 401 | `INVALID_CREDENTIALS` | Wrong username or password |
| 401 | `UNAUTHORIZED` | Missing, malformed or revoked token, or the session ended |
| 401 | `TOKEN_EXPIRED` | The token expired; call `/auth/refresh` |
| 403 | `FORBIDDEN` | The role cannot use this endpoint |
| 404 | `PRODUCT_NOT_FOUND` | An item refers to a product that does not exist |
| 409 | `INSUFFICIENT_STOCK` | Requested quantity exceeds the stock |
| 500 | `INTERNAL_ERROR` | Unexpected error |

## Stock integrity

For each order, [`OrderService.CreateOrder`](internal/service/order.go):

1. Loads each product to get its name and price, and adds up quantities per product.
2. Opens a transaction.
3. For each product, in ascending ID order, runs a conditional update:
   ```sql
   UPDATE Production.Products
   SET Stock = Stock - @quantity
   WHERE Id = @id AND Stock >= @quantity
   ```
4. If no row is updated, returns `INSUFFICIENT_STOCK` and rolls everything back.
5. Inserts the order and its items, then commits.

The check and the decrement are one statement, and SQL Server locks the updated row until the transaction ends, so concurrent orders cannot both take the same units. Locking in a fixed order prevents orders with several products from deadlocking each other.

## Testing

```bash
go test ./...           # everything; needs SQL Server
go test -short ./...    # skips database tests
```

| Test | Covers |
|------|--------|
| `TestStockIntegrity100ConcurrentOrders` | 100 simultaneous one-unit orders on a product with 10 units: exactly 10 accepted, 90 rejected, final stock 0 |
| `TestOrderWithSeveralProducts` | Several products in one order, listed with their names, catalog prices used |
| `TestPasswordHashUsesSalt`, `TestTokenLifecycle` | Password hashing; login, expiry, renewal and logout |
| `TestRoutesRequireAuthorization` | 401 and 403 responses of the routes (no database) |
| `TestNewProduct`, `TestNewOrder`, `TestDomainError` | Domain types |

Run only the concurrency test:

```bash
docker compose up -d mssql
go test -v -run TestStockIntegrity100ConcurrentOrders ./internal/service
```

Database tests create `InventoryTestDB` if needed, **delete its contents**, and fail if they cannot connect. They connect to `localhost:1433` as `sa` with `StrongPass@123`; override this with the `DB_SERVER`, `DB_PORT`, `DB_USER` and `DB_PASSWORD` environment variables. Tests do not read `.env`.

## Pre-commit hooks

```bash
pip install pre-commit
pre-commit install
pre-commit run --all-files
```

They check whitespace, file endings, YAML and JSON, merge conflicts, large files and private keys, and run `gofmt`, `go vet`, `go build` and `go test -short`.

## Project structure

```
├── cmd/app/main.go          # Entry point and configuration
├── internal/
│   ├── db/                  # Connection, schema and tables
│   ├── domain/              # Entities, interfaces, errors
│   ├── middleware/          # Authentication and roles
│   ├── repository/          # SQL queries
│   ├── server/              # Routes and HTTP handlers
│   └── service/             # Business logic and integration tests
├── frontend/src/            # React app (pages/, services/)
├── certs/                   # Optional extra root CAs for Docker builds
├── docs/                    # Decisions and next steps
├── docker-compose.yml
├── Dockerfile
├── Makefile
└── .env.example
```

A short command list is in the [Quick reference](docs/quick-reference.md).

## Troubleshooting

| Symptom | Cause and fix |
|---------|---------------|
| `Cannot open database "Inventory"` | The database does not exist. Run `docker compose up -d mssql-init` or create it |
| `Login failed for user 'sa'` | The password differs from the one the volume was created with. See [Changing the SQL Server password](#changing-the-sql-server-password) |
| `bind: Only one usage of each socket address` | Port 8080 is in use. Stop the `api` container or the other process |
| Frontend cannot reach the API | Check `curl http://localhost:8080/health` and `REACT_APP_API_URL` |
| Login fails after changing `ADMIN_PASSWORD` or `CLIENT_PASSWORD` | Existing accounts keep their password. Delete the row in `Production.Users` and restart the API |
| The web app has no sign-in screen, or its requests return 401 | Rebuild both images: `docker compose up -d --build` |

View logs with `docker compose logs -f api` (or `mssql`, `frontend`).

## Known limitations

This is a technical exercise, not a production-ready system. In particular there is no HTTPS, login attempts are not rate limited, there is no user registration, and the API does not validate the email format. The full list is in [Next steps](docs/next-steps.md).

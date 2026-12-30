# Inventory Order Management System

Inventory and order management built with Go, React and SQL Server. Its main guarantee is that stock is never oversold, even when many orders arrive at the same time.

## Features

| Role | What it can do |
|------|----------------|
| Administrator | Create products (name, price, stock) and list all orders with their total and products |
| Customer | List products with stock, create an order with several products and quantities, and search orders by email |

An order is accepted completely or rejected completely. There are no partially fulfilled orders.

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
| `ADMIN_TOKEN` | `admin-secret-token` | Token for `/admin` endpoints; change it outside local development |

## Using the web app

**Customer**

1. **Products**: products with stock greater than 0. Stock below 5 is highlighted.
2. **Create Order**: enter an email, add one or more products with their quantities, and submit. Adding the same product again increases its quantity.
3. **My Orders**: search by email to see each order with its products.

**Administrator**

1. Open the **Admin** tab and enter the admin token.
2. **Admin Panel**: create products and see a summary of all orders.
3. **Orders**: all orders, with the products, quantities and prices of each one.
4. **Logout** removes the stored token.

The token is checked by the API on each admin request, not at login. With a wrong token the admin screens open but their requests fail. Reloading the page leaves admin mode.

## API

Successful responses are wrapped in `{"data": ...}` and errors are `{"error": "CODE", "message": "..."}`.

| Method | Path | Auth | Description |
|--------|------|------|-------------|
| GET | `/health` | No | `{"status":"ok"}` (does not check the database) |
| GET | `/products` | No | All products |
| GET | `/products/available` | No | Products with stock greater than 0 |
| POST | `/orders` | No | Create an order |
| GET | `/orders/email/{email}` | No | Orders of an email, newest first |
| POST | `/admin/products` | Bearer | Create a product |
| GET | `/admin/orders` | Bearer | All orders, newest first |

### Create a product

```bash
curl -X POST http://localhost:8080/admin/products \
  -H "Authorization: Bearer admin-secret-token" \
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
| 401 | `UNAUTHORIZED` | Missing, malformed or wrong admin token |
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
│   ├── middleware/          # Admin authentication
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
| Admin requests return 401 | The token entered must match `ADMIN_TOKEN`. Log out and log in again |

View logs with `docker compose logs -f api` (or `mssql`, `frontend`).

## Known limitations

This is a technical exercise, not a production-ready system. In particular there is no HTTPS, anyone can read the orders of any email, and the API does not validate the email format. The full list is in [Next steps](docs/next-steps.md).

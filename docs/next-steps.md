# Next Steps

Known limitations of the current code, ordered by priority.

## High: security and correctness

| Limitation | Proposed change |
|------------|-----------------|
| The token is stored in `localStorage` | `httpOnly` cookies |
| Authentication is custom, and the same token is used to call the API and to renew it | OAuth 2 with an established server or library: Client Credentials for integrations (not the password grant). Short-lived access tokens, rotating refresh tokens that revoke the session if reused, and only token hashes stored, with expired rows deleted |
| Any valid account gets a token with all the access of its role, and login attempts are not limited | Define the grant types and scopes allowed per client and role, limit failed attempts, let an administrator revoke sessions, and log issued, renewed and revoked tokens |
| Only two seeded accounts, with no registration or password change | User management, including the email of each user and disabling accounts, which revokes their tokens |
| The default account passwords are in `docker-compose.yml` | Require them from a secret store outside development |
| No HTTPS, and CORS allows any origin | Reverse proxy with TLS, restrict origins |
| The API does not validate the email format or limit items and quantities per order | Validate in the handler |
| `INTERNAL_ERROR` responses expose the underlying error message | Log the detail and return a generic message |
| Any error while loading a product in an order is reported as `PRODUCT_NOT_FOUND` | Return other errors as `INTERNAL_ERROR` |
| `CreatedAt` is saved in local time without a zone and read back as UTC, so times shift when the API does not run in UTC | Save and compare in UTC |

Proposed permissions per route:

| Permission | Routes | Roles |
|------------|--------|-------|
| `products:read` | `GET /products/available` | Admin, client |
| `products:manage` | `GET /products`, `POST /admin/products`, `PUT /admin/products/{id}` (new) | Admin |
| `orders:create` | `POST /orders` | Admin, client |
| `orders:read:all` | `GET /admin/orders`, `GET /orders/email/{email}` | Admin |

## Medium: quality and maintenance

- Move the order transaction behind a repository interface.
- Handle retries: repeat the whole order transaction on transient database errors (deadlock, timeout, lost connection) with limited attempts and increasing delays, but never on business errors such as `INSUFFICIENT_STOCK`.
- Accept an idempotency key in `POST /orders` so a repeated request cannot create the order twice. The web app should set timeouts and retry only reads and requests protected by that key.
- Add URL routes to the web app, protected with the same permissions as the API.
- Add tests for handlers, for every route with each role and for concurrent orders with several products, and a CI pipeline that runs them against SQL Server.
- Add a database migration tool.

## Low: features and operations

- Edit products (`PUT /admin/products/{id}` and a dialog in the Admin Panel):
  - Name and price, with a version column to detect two administrators editing the same product.
  - Stock, by adding or subtracting units in one statement, so units sold by concurrent orders are not overwritten.
  - No negative values, and a record of who changed what. Existing orders keep the price they were sold at.
- Show orders and products by user type: the administrator sees all products and all orders, with filters by customer and date; a customer sees products with stock and their own orders, without typing an email.
- Show the products of each order in the Admin Panel table, not only the count.
- Health check that verifies the database, graceful shutdown and server timeouts.
- Structured logging and metrics.
- OpenAPI description of the API.
- Order statuses for shipping and delivery.

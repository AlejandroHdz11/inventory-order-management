# Next Steps

Known limitations of the current code, ordered by priority.

## High: security and correctness

| Limitation | Proposed change |
|------------|-----------------|
| `GET /orders/email/{email}` is public, so anyone can read a customer's orders | Authenticate customers |
| The admin token is static, stored in `localStorage` and not rate limited | Expiring tokens |
| The API does not validate the email format or limit items and quantities per order | Validate in the handler |
| `INTERNAL_ERROR` responses expose the underlying error message | Log the detail and return a generic message |
| Any error while loading a product in an order is reported as `PRODUCT_NOT_FOUND` | Return other errors as `INTERNAL_ERROR` |
| `CreatedAt` is saved in local time without a zone and read back as UTC, so times shift when the API does not run in UTC | Save and compare in UTC

## Medium: quality and maintenance

- Remove or align unused code: `ProductRepository.UpdateStock` (not safe under concurrency), `OrderRepository.Create`, `GetByID`, `UpdateStatus` and `ErrCodePartialFulfillment`.
- Add tests for handlers, authentication and concurrent orders with several products, and a CI pipeline that runs them against SQL Server.
- Add a database migration tool.

## Low: features and operations

- Edit products and restock them.
- Show the products of each order in the Admin Panel table, not only the count.
- Validate the admin token at login and keep admin mode after a reload.
- Health check that verifies the database, graceful shutdown and server timeouts.
- Structured logging and metrics.
- OpenAPI description of the API.
- Order statuses for shipping and delivery.

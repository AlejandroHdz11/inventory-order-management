package repository

import (
	"context"
	"database/sql"

	"github.com/AlejandroHdz11/inventory-order-management-v1/backend/internal/domain"
)

// OrderRepository implements domain.OrderRepository for SQL Server
type OrderRepository struct {
	db *sql.DB
}

// NewOrderRepository creates a new OrderRepository
func NewOrderRepository(db *sql.DB) *OrderRepository {
	return &OrderRepository{
		db: db,
	}
}

// Create inserts a new order and its items into the database.
func (r *OrderRepository) Create(ctx context.Context, order *domain.Order) error {

	// Insert order
	orderQuery := `
		INSERT INTO Production.Orders (Email, Total, Status, CreatedAt)
		VALUES (@email, @total, @status, @createdAt);

		SELECT SCOPE_IDENTITY() AS Id
	`

	row := r.db.QueryRowContext(ctx, orderQuery,
		sql.Named("email", order.Email),
		sql.Named("total", order.Total),
		sql.Named("status", order.Status),
		sql.Named("createdAt", order.CreatedAt),
	)
	err := row.Scan(&order.ID)
	if err != nil {
		return err
	}

	// Insert order items
	itemQuery := `
		INSERT INTO Production.OrderItems (OrderId, ProductId, Quantity, Price)
		VALUES (@orderId, @productId, @quantity, @price)
	`

	for _, item := range order.Items {
		_, err = r.db.ExecContext(ctx, itemQuery,
			sql.Named("orderId", order.ID),
			sql.Named("productId", item.ProductID),
			sql.Named("quantity", item.Quantity),
			sql.Named("price", item.Price),
		)
		if err != nil {
			return err
		}
	}

	return nil
}

// GetByID retrieves an order by ID
func (r *OrderRepository) GetByID(ctx context.Context, id int64) (*domain.Order, error) {

	query := `
		SELECT Id, Email, Total, Status, CreatedAt
		FROM Production.Orders (NOLOCK)
		WHERE Id = @id
	`

	row := r.db.QueryRowContext(ctx, query, sql.Named("id", id))

	order := &domain.Order{}
	err := row.Scan(&order.ID, &order.Email, &order.Total, &order.Status, &order.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, domain.NewDomainError(domain.ErrCodeOrderNotFound, "Order not found")
	}
	if err != nil {
		return nil, err
	}

	// Get items
	itemsQuery := `
		SELECT ProductId, Quantity, Price
		FROM Production.OrderItems (NOLOCK)
		WHERE OrderId = @orderId
	`

	rows, err := r.db.QueryContext(ctx, itemsQuery, sql.Named("orderId", id))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	order.Items = []domain.OrderItem{}
	for rows.Next() {
		item := domain.OrderItem{}
		err := rows.Scan(&item.ProductID, &item.Quantity, &item.Price)
		if err != nil {
			return nil, err
		}
		order.Items = append(order.Items, item)
	}

	return order, rows.Err()
}

// GetAll retrieves all orders
func (r *OrderRepository) GetAll(ctx context.Context) ([]*domain.Order, error) {

	query := `
		SELECT Id, Email, Total, Status, CreatedAt
		FROM Production.Orders (NOLOCK)
		ORDER BY CreatedAt DESC
	`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	orders := []*domain.Order{}
	for rows.Next() {
		order := &domain.Order{}
		err := rows.Scan(&order.ID, &order.Email, &order.Total, &order.Status, &order.CreatedAt)
		if err != nil {
			return nil, err
		}

		// Get items for this order
		itemsQuery := `
			SELECT ProductId, Quantity, Price
			FROM Production.OrderItems (NOLOCK)
			WHERE OrderId = @orderId
		`

		itemRows, err := r.db.QueryContext(ctx, itemsQuery, sql.Named("orderId", order.ID))
		if err != nil {
			return nil, err
		}

		order.Items = []domain.OrderItem{}
		for itemRows.Next() {
			item := domain.OrderItem{}
			err := itemRows.Scan(&item.ProductID, &item.Quantity, &item.Price)
			if err != nil {
				itemRows.Close()
				return nil, err
			}
			order.Items = append(order.Items, item)
		}
		itemRows.Close()

		orders = append(orders, order)
	}

	return orders, rows.Err()
}

// GetByEmail retrieves orders by email
func (r *OrderRepository) GetByEmail(ctx context.Context, email string) ([]*domain.Order, error) {
	query := `
		SELECT Id, Email, Total, Status, CreatedAt
		FROM Production.Orders (NOLOCK)
		WHERE Email = @email
		ORDER BY CreatedAt DESC
	`

	rows, err := r.db.QueryContext(ctx, query, sql.Named("email", email))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	orders := []*domain.Order{}
	for rows.Next() {
		order := &domain.Order{}
		err := rows.Scan(&order.ID, &order.Email, &order.Total, &order.Status, &order.CreatedAt)
		if err != nil {
			return nil, err
		}

		// Get items for this order
		itemsQuery := `
			SELECT ProductId, Quantity, Price
			FROM Production.OrderItems (NOLOCK)
			WHERE OrderId = @orderId
		`

		itemRows, err := r.db.QueryContext(ctx, itemsQuery, sql.Named("orderId", order.ID))
		if err != nil {
			return nil, err
		}

		order.Items = []domain.OrderItem{}
		for itemRows.Next() {
			item := domain.OrderItem{}
			err := itemRows.Scan(&item.ProductID, &item.Quantity, &item.Price)
			if err != nil {
				itemRows.Close()
				return nil, err
			}
			order.Items = append(order.Items, item)
		}
		itemRows.Close()

		orders = append(orders, order)
	}

	return orders, rows.Err()
}

// UpdateStatus updates order status
func (r *OrderRepository) UpdateStatus(ctx context.Context, orderID int64, status string) error {
	query := `
	UPDATE Production.Orders
	SET Status = @status
	WHERE Id = @id
	`

	_, err := r.db.ExecContext(ctx, query,
		sql.Named("status", status),
		sql.Named("id", orderID),
	)

	return err
}

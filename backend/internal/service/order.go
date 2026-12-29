package service

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/AlejandroHdz11/inventory-order-management-v1/backend/internal/domain"
)

// OrderService implements domain.OrderService
type OrderService struct {
	orderRepo   domain.OrderRepository
	productRepo domain.ProductRepository
	db          *sql.DB
}

// NewOrderService creates a new OrderService
func NewOrderService(orderRepo domain.OrderRepository, productRepo domain.ProductRepository, db *sql.DB) *OrderService {
	return &OrderService{
		orderRepo:   orderRepo,
		productRepo: productRepo,
		db:          db,
	}
}

// CreateOrder creates a new order after validating stock and updates product stock accordingly.
func (s *OrderService) CreateOrder(ctx context.Context, email string, items []domain.OrderItem) (*domain.Order, error) {
	// Validate all products exist and calculate total
	total := 0.0
	stockUpdates := make(map[int64]int) // Map to track quantity changes per product

	for _, item := range items {
		// Get product details
		product, err := s.productRepo.GetByID(ctx, item.ProductID)
		if err != nil {
			return nil, domain.NewDomainError(domain.ErrCodeProductNotFound,
				fmt.Sprintf("Product %d not found", item.ProductID))
		}

		// Accumulate quantity requests (to handle multiple items of same product)
		stockUpdates[item.ProductID] += item.Quantity

		// Calculate item price if not provided
		if item.Price == 0 {
			item.Price = product.Price
		}

		total += item.Price * float64(item.Quantity)
	}

	// Validate stock for all products before creating the order
	for productID, quantity := range stockUpdates {
		query := `
			SELECT Stock
			FROM Production.Products WITH (NOLOCK)
			WHERE Id = @id
		`

		row := s.db.QueryRowContext(ctx, query, sql.Named("id", productID))

		var currentStock int
		err := row.Scan(&currentStock)
		if err == sql.ErrNoRows {
			return nil, domain.NewDomainError(domain.ErrCodeProductNotFound,
				fmt.Sprintf("Product %d not found", productID))
		}
		if err != nil {
			return nil, err
		}

		// CRITICAL CHECK: Ensure stock doesn't go negative
		if currentStock < quantity {
			return nil, domain.NewDomainError(domain.ErrCodeInsufficientStock,
				fmt.Sprintf("Product %d: insufficient stock. Available: %d, Requested: %d",
					productID, currentStock, quantity))
		}

		// Update stock for the product
		updateQuery := `UPDATE Production.Products SET Stock = Stock - @quantity WHERE Id = @id`
		result, err := s.db.ExecContext(ctx, updateQuery,
			sql.Named("quantity", quantity),
			sql.Named("id", productID),
		)
		if err != nil {
			return nil, err
		}

		rowsAffected, err := result.RowsAffected()
		if err != nil {
			return nil, err
		}

		if rowsAffected == 0 {
			return nil, domain.NewDomainError(domain.ErrCodeProductNotFound,
				fmt.Sprintf("Product %d not found", productID))
		}
	}

	// Create order
	order := domain.NewOrder(email, items)
	order.Total = total
	order.Status = "completed"

	// Insert order into transaction
	orderQuery := `
		INSERT INTO Production.Orders (Email, Total, Status, CreatedAt)
		VALUES (@email, @total, @status, @createdAt)

		SELECT SCOPE_IDENTITY() AS Id
	`

	row := s.db.QueryRowContext(ctx, orderQuery,
		sql.Named("email", order.Email),
		sql.Named("total", order.Total),
		sql.Named("status", order.Status),
		sql.Named("createdAt", order.CreatedAt),
	)
	err := row.Scan(&order.ID)
	if err != nil {
		return nil, err
	}

	// Insert order items
	itemQuery := `
		INSERT INTO Production.OrderItems (OrderId, ProductId, Quantity, Price)
		VALUES (@orderId, @productId, @quantity, @price)
	`

	for _, item := range items {
		_, err = s.db.ExecContext(ctx, itemQuery,
			sql.Named("orderId", order.ID),
			sql.Named("productId", item.ProductID),
			sql.Named("quantity", item.Quantity),
			sql.Named("price", item.Price),
		)
		if err != nil {
			return nil, err
		}
	}

	return order, nil
}

// GetOrders retrieves all orders
func (s *OrderService) GetOrders(ctx context.Context) ([]*domain.Order, error) {
	return s.orderRepo.GetAll(ctx)
}

// GetOrdersByEmail retrieves orders by email
func (s *OrderService) GetOrdersByEmail(ctx context.Context, email string) ([]*domain.Order, error) {
	return s.orderRepo.GetByEmail(ctx, email)
}

package service

import (
	"context"
	"database/sql"
	"fmt"
	"maps"
	"slices"

	"github.com/AlejandroHdz11/inventory-order-management-v1/internal/domain"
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

	for i, item := range items {
		// Get product details
		product, err := s.productRepo.GetByID(ctx, item.ProductID)
		if err != nil {
			return nil, domain.NewDomainError(domain.ErrCodeProductNotFound,
				fmt.Sprintf("Product %d not found", item.ProductID))
		}

		// Accumulate quantity requests (to handle multiple items of same product)
		stockUpdates[item.ProductID] += item.Quantity

		// The price always comes from the catalog, never from the client
		items[i].Price = product.Price
		items[i].ProductName = product.Name

		total += items[i].Price * float64(item.Quantity)
	}

	// Stock, order and items are saved together or not at all
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	// Lock products in a fixed order so that concurrent orders cannot deadlock
	for _, productID := range slices.Sorted(maps.Keys(stockUpdates)) {
		quantity := stockUpdates[productID]

		// The stock condition makes the check and the decrement a single atomic step
		updateQuery := `
			UPDATE Production.Products
			SET Stock = Stock - @quantity
			WHERE Id = @id AND Stock >= @quantity
		`
		result, err := tx.ExecContext(ctx, updateQuery,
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
			var currentStock int
			err := tx.QueryRowContext(ctx, `SELECT Stock FROM Production.Products WHERE Id = @id`,
				sql.Named("id", productID)).Scan(&currentStock)
			if err == sql.ErrNoRows {
				return nil, domain.NewDomainError(domain.ErrCodeProductNotFound,
					fmt.Sprintf("Product %d not found", productID))
			}
			if err != nil {
				return nil, err
			}
			return nil, domain.NewDomainError(domain.ErrCodeInsufficientStock,
				fmt.Sprintf("Product %d: insufficient stock. Available: %d, Requested: %d",
					productID, currentStock, quantity))
		}
	}

	// Create order
	order := domain.NewOrder(email, items)
	order.Total = total
	order.Status = "completed"

	var userID sql.NullInt64
	if user := domain.UserFromContext(ctx); user != nil {
		userID = sql.NullInt64{Int64: user.ID, Valid: true}
	}

	// Insert order into transaction
	orderQuery := `
		INSERT INTO Production.Orders (Email, Total, Status, CreatedAt, UserId)
		VALUES (@email, @total, @status, @createdAt, @userId)

		SELECT SCOPE_IDENTITY() AS Id
	`

	row := tx.QueryRowContext(ctx, orderQuery,
		sql.Named("email", order.Email),
		sql.Named("total", order.Total),
		sql.Named("status", order.Status),
		sql.Named("createdAt", order.CreatedAt),
		sql.Named("userId", userID),
	)
	err = row.Scan(&order.ID)
	if err != nil {
		return nil, err
	}

	// Insert order items
	itemQuery := `
		INSERT INTO Production.OrderItems (OrderId, ProductId, Quantity, Price)
		VALUES (@orderId, @productId, @quantity, @price)
	`

	for _, item := range items {
		_, err = tx.ExecContext(ctx, itemQuery,
			sql.Named("orderId", order.ID),
			sql.Named("productId", item.ProductID),
			sql.Named("quantity", item.Quantity),
			sql.Named("price", item.Price),
		)
		if err != nil {
			return nil, err
		}
	}

	if err := tx.Commit(); err != nil {
		return nil, err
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

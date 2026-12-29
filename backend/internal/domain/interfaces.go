package domain

import "context"

// ProductRepository defines operations for products
type ProductRepository interface {
	Create(ctx context.Context, product *Product) error
	GetByID(ctx context.Context, id string) (*Product, error)
	GetAll(ctx context.Context) ([]*Product, error)
	UpdateStock(ctx context.Context, productID string, quantity int) error
	GetAvailable(ctx context.Context) ([]*Product, error)
}

// OrderRepository defines operations for orders
type OrderRepository interface {
	Create(ctx context.Context, order *Order) error
	GetByID(ctx context.Context, id string) (*Order, error)
	GetAll(ctx context.Context) ([]*Order, error)
	GetByEmail(ctx context.Context, email string) ([]*Order, error)
	UpdateStatus(ctx context.Context, orderID string, status string) error
}

// OrderService defines business logic for orders
type OrderService interface {
	CreateOrder(ctx context.Context, email string, items []OrderItem) (*Order, error)
	GetOrders(ctx context.Context) ([]*Order, error)
	GetOrdersByEmail(ctx context.Context, email string) ([]*Order, error)
}

// ProductService defines business logic for products
type ProductService interface {
	CreateProduct(ctx context.Context, product *Product) error
	GetProducts(ctx context.Context) ([]*Product, error)
	GetAvailableProducts(ctx context.Context) ([]*Product, error)
}

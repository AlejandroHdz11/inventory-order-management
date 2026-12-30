package domain

import (
	"time"
)

// Product represents a product in the inventory
type Product struct {
	ID    int64   `json:"id"`
	Name  string  `json:"name"`
	Price float64 `json:"price"`
	Stock int     `json:"stock"`
}

// NewProduct creates a new product
func NewProduct(name string, price float64, stock int) *Product {
	return &Product{
		ID:    0,
		Name:  name,
		Price: price,
		Stock: stock,
	}
}

// OrderItem represents an item in an order
type OrderItem struct {
	ProductID   int64   `json:"product_id"`
	ProductName string  `json:"product_name"`
	Quantity    int     `json:"quantity"`
	Price       float64 `json:"price"`
}

// Order represents a customer order
type Order struct {
	ID        int64       `json:"id"`
	Email     string      `json:"email"`
	Items     []OrderItem `json:"items"`
	Total     float64     `json:"total"`
	Status    string      `json:"status"` // pending, completed, rejected
	CreatedAt time.Time   `json:"created_at"`
}

// NewOrder creates a new order
func NewOrder(email string, items []OrderItem) *Order {
	return &Order{
		ID:        0,
		Email:     email,
		Items:     items,
		Total:     0,
		Status:    "pending",
		CreatedAt: time.Now(),
	}
}

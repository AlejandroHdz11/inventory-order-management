package domain

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewProduct(t *testing.T) {
	// Arrange
	name := "Test Product"
	price := 29.99
	stock := 100

	// Act
	product := NewProduct(name, price, stock)

	// Assert
	assert.Equal(t, int64(0), product.ID, "Product ID should not be empty")
	assert.Equal(t, name, product.Name, "Product name should match")
	assert.Equal(t, price, product.Price, "Product price should match")
	assert.Equal(t, stock, product.Stock, "Product stock should match")
}

func TestNewOrder(t *testing.T) {
	// Arrange
	email := "customer@example.com"
	items := []OrderItem{
		{
			ProductID: 1,
			Quantity:  5,
			Price:     10.0,
		},
	}

	// Act
	order := NewOrder(email, items)

	// Assert
	assert.Equal(t, int64(0), order.ID, "Order ID should not be empty")
	assert.Equal(t, email, order.Email, "Order email should match")
	assert.Equal(t, len(items), len(order.Items), "Order items count should match")
	assert.Equal(t, "pending", order.Status, "Order status should be pending initially")
	assert.Equal(t, float64(0), order.Total, "Order total should be 0 initially")
}

func TestDomainError(t *testing.T) {
	// Arrange
	code := "INSUFFICIENT_STOCK"
	message := "Not enough stock available"

	// Act
	err := NewDomainError(code, message)

	// Assert
	assert.Equal(t, code, err.Code, "Error code should match")
	assert.Equal(t, message, err.Message, "Error message should match")
	assert.Equal(t, message, err.Error(), "Error() should return message")
}

package service_test

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/AlejandroHdz11/inventory-order-management-v1/internal/db"
	"github.com/AlejandroHdz11/inventory-order-management-v1/internal/domain"
	"github.com/AlejandroHdz11/inventory-order-management-v1/internal/repository"
	"github.com/AlejandroHdz11/inventory-order-management-v1/internal/service"
)

// TestStockIntegrity100ConcurrentOrders tests the critical concurrency scenario:
// 1. Create a product with stock < 100 (e.g., 10 units)
// 2. Send 100 orders simultaneously, each requesting 1 unit
// 3. Verify:
//   - Only 10 orders succeed
//   - 90 orders are rejected (insufficient stock)
//   - Stock never goes negative
//   - Final stock = initial stock - successful orders
func TestStockIntegrity100ConcurrentOrders(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping concurrency test in short mode")
	}

	// Setup test database (using SQLite for testing is simpler, but demonstrating SQL Server approach)
	// For this test, we'll use an in-memory simulation or a test database
	// You should run this against an actual SQL Server instance for validation

	const (
		initialStock      = 10
		numberOfOrders    = 100
		quantityPerOrder  = 1
		expectedSuccesses = initialStock
		expectedFailures  = numberOfOrders - expectedSuccesses
	)

	// Create test database connection
	// This should connect to a test SQL Server instance
	testDB := setupTestDatabase(t)
	defer testDB.Close()

	// Create repositories and services
	productRepo := repository.NewProductRepository(testDB)
	orderRepo := repository.NewOrderRepository(testDB)
	orderService := service.NewOrderService(orderRepo, productRepo, testDB)

	ctx := context.Background()

	// Create a test product
	testProduct := domain.NewProduct("Test Product", 10.0, initialStock)
	err := productRepo.Create(ctx, testProduct)
	require.NoError(t, err, "Failed to create test product")

	// Channel to collect results
	results := make(chan orderResult, numberOfOrders)
	var wg sync.WaitGroup

	// Send 100 orders concurrently
	for i := 0; i < numberOfOrders; i++ {
		wg.Add(1)
		go func(orderIndex int) {
			defer wg.Done()

			items := []domain.OrderItem{
				{
					ProductID: testProduct.ID,
					Quantity:  quantityPerOrder,
					Price:     testProduct.Price,
				},
			}

			order, err := orderService.CreateOrder(ctx, fmt.Sprintf("customer%d@example.com", orderIndex), items)

			results <- orderResult{
				orderIndex: orderIndex,
				success:    err == nil,
				order:      order,
				error:      err,
			}
		}(i)
	}

	// Wait for all orders to complete
	wg.Wait()
	close(results)

	// Analyze results
	successCount := 0
	failureCount := 0
	successfulOrders := []*domain.Order{}
	failureErrors := map[string]int{}

	for result := range results {
		if result.success {
			successCount++
			successfulOrders = append(successfulOrders, result.order)
		} else {
			failureCount++
			errorMsg := "unknown error"
			if result.error != nil {
				errorMsg = result.error.Error()
			}
			failureErrors[errorMsg]++
		}
	}

	t.Logf("Order Results: %d successful, %d failed", successCount, failureCount)
	t.Logf("Failure details: %v", failureErrors)

	// CRITICAL ASSERTIONS
	assert.Equal(t, expectedSuccesses, successCount,
		"Expected exactly %d successful orders (matching initial stock), but got %d",
		expectedSuccesses, successCount)

	assert.Equal(t, expectedFailures, failureCount,
		"Expected exactly %d failed orders, but got %d",
		expectedFailures, failureCount)

	// Verify final stock
	finalProduct, err := productRepo.GetByID(ctx, testProduct.ID)
	require.NoError(t, err, "Failed to retrieve product after orders")

	expectedFinalStock := initialStock - successCount
	assert.Equal(t, expectedFinalStock, finalProduct.Stock,
		"Stock integrity violation: expected %d, got %d. Initial: %d, Successful orders: %d",
		expectedFinalStock, finalProduct.Stock, initialStock, successCount)

	// Verify stock never went negative
	assert.GreaterOrEqual(t, finalProduct.Stock, 0,
		"Stock went negative: %d", finalProduct.Stock)

	// Verify all successful orders have completed status
	for _, order := range successfulOrders {
		assert.Equal(t, "completed", order.Status,
			"Order %d should have completed status", order.ID)

		// Verify order total is calculated correctly
		expectedTotal := 0.0
		for _, item := range order.Items {
			expectedTotal += item.Price * float64(item.Quantity)
		}
		assert.Equal(t, expectedTotal, order.Total,
			"Order %d has incorrect total", order.ID)
	}

	t.Log("✓ Stock integrity test PASSED")
	t.Logf("✓ All %d successful orders maintained data integrity", successCount)
	t.Logf("✓ All %d rejected orders handled correctly", failureCount)
	t.Logf("✓ Final stock %d = Initial stock %d - Successful orders %d", finalProduct.Stock, initialStock, successCount)
}

// An order with several products is saved completely or not at all
func TestOrderWithSeveralProducts(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping database test in short mode")
	}

	testDB := setupTestDatabase(t)
	defer testDB.Close()

	productRepo := repository.NewProductRepository(testDB)
	orderRepo := repository.NewOrderRepository(testDB)
	orderService := service.NewOrderService(orderRepo, productRepo, testDB)
	ctx := context.Background()

	first := domain.NewProduct("First", 10, 5)
	second := domain.NewProduct("Second", 20, 1)
	require.NoError(t, productRepo.Create(ctx, first))
	require.NoError(t, productRepo.Create(ctx, second))

	_, err := orderService.CreateOrder(ctx, "multi@example.com", []domain.OrderItem{
		{ProductID: first.ID, Quantity: 2},
		{ProductID: second.ID, Quantity: 2},
	})
	require.Error(t, err)

	unchanged, err := productRepo.GetByID(ctx, first.ID)
	require.NoError(t, err)
	assert.Equal(t, 5, unchanged.Stock, "a rejected order must not take stock")

	_, err = orderService.CreateOrder(ctx, "multi@example.com", []domain.OrderItem{
		{ProductID: first.ID, Quantity: 2, Price: 0.01}, // a client price must be ignored
		{ProductID: second.ID, Quantity: 1},
	})
	require.NoError(t, err)

	orders, err := orderService.GetOrdersByEmail(ctx, "multi@example.com")
	require.NoError(t, err)
	require.Len(t, orders, 1)
	assert.Equal(t, 40.0, orders[0].Total)
	assert.Equal(t, []domain.OrderItem{
		{ProductID: first.ID, ProductName: "First", Quantity: 2, Price: 10},
		{ProductID: second.ID, ProductName: "Second", Quantity: 1, Price: 20},
	}, orders[0].Items)
}

// orderResult holds the result of a concurrent order attempt
type orderResult struct {
	orderIndex int
	success    bool
	order      *domain.Order
	error      error
}

// setupTestDatabase connects to InventoryTestDB, creating it if needed, and empties it.
// It fails instead of skipping so that a missing database cannot look like a passing test.
func setupTestDatabase(t *testing.T) *sql.DB {
	t.Helper()

	env := func(key, fallback string) string {
		if value := os.Getenv(key); value != "" {
			return value
		}
		return fallback
	}
	// The database name is fixed because its contents are deleted
	connect := func(database string) *sql.DB {
		conn, err := db.InitDB(fmt.Sprintf("server=%s;user id=%s;password=%s;port=%s;database=%s",
			env("DB_SERVER", "localhost"), env("DB_USER", "sa"),
			env("DB_PASSWORD", "StrongPass@123"), env("DB_PORT", "1433"), database))
		require.NoError(t, err, "SQL Server is required; use -short to skip database tests")
		return conn
	}

	master := connect("master")
	defer master.Close()
	_, err := master.Exec("IF DB_ID('InventoryTestDB') IS NULL CREATE DATABASE InventoryTestDB")
	require.NoError(t, err)

	database := connect("InventoryTestDB")
	require.NoError(t, db.CreateSchema(database))
	require.NoError(t, db.CreateTables(database))

	for _, table := range []string{"OrderItems", "Orders", "Products", "Tokens", "Users"} {
		_, err := database.Exec("DELETE FROM Production." + table)
		require.NoError(t, err)
	}

	return database
}

package repository

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/AlejandroHdz11/inventory-order-management-v1/backend/internal/domain"
	_ "github.com/microsoft/go-mssqldb"
)

// ProductRepository implements domain.ProductRepository for SQL Server
type ProductRepository struct {
	db *sql.DB
}

// NewProductRepository creates a new ProductRepository
func NewProductRepository(db *sql.DB) *ProductRepository {
	return &ProductRepository{
		db: db,
	}
}

// Create creates a new product
func (r *ProductRepository) Create(ctx context.Context, product *domain.Product) error {

	query := `
		INSERT INTO Production.Products (Name, Price, Stock)
		VALUES (@name, @price, @stock)

		SELECT SCOPE_IDENTITY() AS Id
	`

	row := r.db.QueryRowContext(ctx, query,
		sql.Named("name", product.Name),
		sql.Named("price", product.Price),
		sql.Named("stock", product.Stock),
	)

	err := row.Scan(&product.ID)
	return err
}

// GetByID retrieves a product by ID
func (r *ProductRepository) GetByID(ctx context.Context, id int64) (*domain.Product, error) {

	query := `
	SELECT Id, Name, Price, Stock
	FROM Production.Products (NOLOCK)
	WHERE Id = @id
	`

	row := r.db.QueryRowContext(ctx, query, sql.Named("id", id))

	product := &domain.Product{}
	err := row.Scan(&product.ID, &product.Name, &product.Price, &product.Stock)
	if err == sql.ErrNoRows {
		return nil, domain.NewDomainError(domain.ErrCodeProductNotFound, "Product not found")
	}
	if err != nil {
		return nil, err
	}

	return product, nil
}

// GetAll retrieves all products
func (r *ProductRepository) GetAll(ctx context.Context) ([]*domain.Product, error) {

	query := `
	SELECT Id, Name, Price, Stock
	FROM Production.Products (NOLOCK)
	ORDER BY Id ASC
	`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	products := []*domain.Product{}
	for rows.Next() {
		product := &domain.Product{}
		err := rows.Scan(&product.ID, &product.Name, &product.Price, &product.Stock)
		if err != nil {
			return nil, err
		}
		products = append(products, product)
	}

	return products, rows.Err()
}

// GetAvailable retrieves products with stock > 0
func (r *ProductRepository) GetAvailable(ctx context.Context) ([]*domain.Product, error) {

	query := `
	SELECT Id, Name, Price, Stock
	FROM Production.Products (NOLOCK)
	WHERE Stock > 0
	ORDER BY Id ASC
	`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	products := []*domain.Product{}
	for rows.Next() {
		product := &domain.Product{}
		err := rows.Scan(&product.ID, &product.Name, &product.Price, &product.Stock)
		if err != nil {
			return nil, err
		}
		products = append(products, product)
	}

	return products, rows.Err()
}

// UpdateStock decreases the stock of a product by the specified quantity, ensuring it does not go negative.
func (r *ProductRepository) UpdateStock(ctx context.Context, productID int64, quantity int) error {
	// Get current stock for the product
	query := `
	SELECT Stock
	FROM Production.Products (NOLOCK)
	WHERE Id = @id
	`
	row := r.db.QueryRowContext(ctx, query, sql.Named("id", productID))

	var currentStock int
	err := row.Scan(&currentStock)
	if err == sql.ErrNoRows {
		return domain.NewDomainError(domain.ErrCodeProductNotFound, "Product not found")
	}
	if err != nil {
		return err
	}

	newStock := currentStock - quantity

	// Validate stock will not go negative
	if newStock < 0 {
		return domain.NewDomainError(domain.ErrCodeInsufficientStock,
			fmt.Sprintf("Insufficient stock. Available: %d, Requested: %d", currentStock, quantity))
	}

	// Update stock
	updateQuery := `
	UPDATE Production.Products
	SET Stock = @stock
	WHERE Id = @id
	`
	_, err = r.db.ExecContext(ctx, updateQuery,
		sql.Named("stock", newStock),
		sql.Named("id", productID),
	)
	if err != nil {
		return err
	}

	return nil
}

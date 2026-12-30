package db

import (
	"database/sql"
	"fmt"
	"log"

	_ "github.com/microsoft/go-mssqldb"
)

// InitDB initializes the SQL Server database connection
func InitDB(connectionString string) (*sql.DB, error) {
	db, err := sql.Open("sqlserver", connectionString)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	// Test connection
	err = db.Ping()
	if err != nil {
		db.Close()
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	log.Println("Database connection established")

	return db, nil
}

// CreateSchema creates the Production schema if it doesn't exist
func CreateSchema(db *sql.DB) error {
	schemaQuery := `IF NOT EXISTS (SELECT * FROM sys.schemas WHERE name = 'Production') BEGIN EXEC('CREATE SCHEMA Production') END`
	_, err := db.Exec(schemaQuery)
	if err != nil {
		return fmt.Errorf("failed to create schema Production: %w", err)
	}
	return nil
}

// CreateTables creates the required tables if they don't exist
func CreateTables(db *sql.DB) error {
	// Create Products table
	productsTable := `
	IF OBJECT_ID('Production.Products', 'U') IS NULL
	CREATE TABLE Production.Products (
		Id BIGINT PRIMARY KEY IDENTITY(1,1),
		Name VARCHAR(250) NOT NULL,
		Price MONEY NOT NULL,
		Stock INT NOT NULL DEFAULT 0,
		CreatedAt DATETIME DEFAULT GETDATE()
	)
	`

	_, err := db.Exec(productsTable)
	if err != nil {
		return fmt.Errorf("failed to create Products table: %w", err)
	}

	// Create Orders table
	ordersTable := `
	IF OBJECT_ID('Production.Orders', 'U') IS NULL
	CREATE TABLE Production.Orders (
		Id BIGINT PRIMARY KEY IDENTITY(1,1),
		Email NVARCHAR(255) NOT NULL,
		Total MONEY NOT NULL,
		Status NVARCHAR(50) NOT NULL DEFAULT 'pending',
		CreatedAt DATETIME DEFAULT GETDATE()
	)
	`

	_, err = db.Exec(ordersTable)
	if err != nil {
		return fmt.Errorf("failed to create Orders table: %w", err)
	}

	// Create OrderItems table
	orderItemsTable := `
	IF OBJECT_ID('Production.OrderItems', 'U') IS NULL
	CREATE TABLE Production.OrderItems (
		Id BIGINT PRIMARY KEY IDENTITY(1,1),
		OrderId BIGINT NOT NULL,
		ProductId BIGINT NOT NULL,
		Quantity INT NOT NULL,
		Price MONEY NOT NULL,
		FOREIGN KEY (OrderId) REFERENCES Production.Orders(Id) ON DELETE CASCADE,
		FOREIGN KEY (ProductId) REFERENCES Production.Products(Id)
	)
	`

	_, err = db.Exec(orderItemsTable)
	if err != nil {
		return fmt.Errorf("failed to create OrderItems table: %w", err)
	}

	authStatements := []string{
		`IF OBJECT_ID('Production.Users', 'U') IS NULL
		CREATE TABLE Production.Users (
			Id BIGINT PRIMARY KEY IDENTITY(1,1),
			Username NVARCHAR(100) NOT NULL UNIQUE,
			PasswordHash VARBINARY(32) NOT NULL,
			PasswordSalt VARBINARY(16) NOT NULL,
			Role NVARCHAR(20) NOT NULL CHECK (Role IN ('admin', 'client')),
			CreatedAt DATETIME2 NOT NULL DEFAULT SYSUTCDATETIME()
		)`,
		`IF OBJECT_ID('Production.Tokens', 'U') IS NULL
		CREATE TABLE Production.Tokens (
			Id BIGINT PRIMARY KEY IDENTITY(1,1),
			UserId BIGINT NOT NULL REFERENCES Production.Users(Id) ON DELETE CASCADE,
			TokenHash VARBINARY(32) NOT NULL UNIQUE,
			ExpiresAt DATETIME2 NOT NULL,
			SessionExpiresAt DATETIME2 NOT NULL,
			CreatedAt DATETIME2 NOT NULL DEFAULT SYSUTCDATETIME()
		)`,
		// Added separately so that existing Orders tables get the column too
		`IF COL_LENGTH('Production.Orders', 'UserId') IS NULL
		ALTER TABLE Production.Orders ADD UserId BIGINT NULL REFERENCES Production.Users(Id)`,
	}
	for _, statement := range authStatements {
		if _, err = db.Exec(statement); err != nil {
			return fmt.Errorf("failed to create authentication tables: %w", err)
		}
	}

	log.Println("Tables created/verified successfully")

	return nil
}

// Close closes the database connection
func Close(db *sql.DB) error {
	return db.Close()
}

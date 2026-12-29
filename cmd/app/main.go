// Package main is the entry point for the Inventory Order Management API
package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/joho/godotenv"

	"github.com/AlejandroHdz11/inventory-order-management-v1/internal/db"
	"github.com/AlejandroHdz11/inventory-order-management-v1/internal/server"
)

// Environment configuration
type AppConfig struct {
	ServerHost string
	ServerPort string
	DBServer   string
	DBName     string
	DBUser     string
	DBPassword string
	DBPort     string
	AdminToken string
}

func main() {
	// Load environment variables from .env file if it exists
	_ = godotenv.Load()

	// Load configuration
	config := loadConfig()

	// Initialize database connection
	connectionString := fmt.Sprintf("server=%s;user id=%s;password=%s;port=%s;database=%s",
		config.DBServer, config.DBUser, config.DBPassword, config.DBPort, config.DBName)

	database, err := db.InitDB(connectionString)
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer database.Close()

	// Create schema
	err = db.CreateSchema(database)
	if err != nil {
		log.Fatalf("Failed to create schema: %v", err)
	}

	// Create tables
	err = db.CreateTables(database)
	if err != nil {
		log.Fatalf("Failed to create tables: %v", err)
	}

	// Create HTTP server
	httpServer := server.NewServer(database, config.AdminToken)

	// Start server
	addr := fmt.Sprintf("%s:%s", config.ServerHost, config.ServerPort)
	log.Printf("Starting server on %s", addr)

	err = http.ListenAndServe(addr, httpServer.Router())
	if err != nil {
		log.Fatalf("Server error: %v", err)
	}
}

func loadConfig() AppConfig {
	return AppConfig{
		ServerHost: getEnv("SERVER_HOST", "0.0.0.0"),
		ServerPort: getEnv("SERVER_PORT", "8080"),
		DBServer:   getEnv("DB_SERVER", "localhost"),
		DBName:     getEnv("DB_NAME", "InventoryDB"),
		DBUser:     getEnv("DB_USER", "sa"),
		DBPassword: getEnv("DB_PASSWORD", "YourPasswordHere"),
		DBPort:     getEnv("DB_PORT", "1433"),
		AdminToken: getEnv("ADMIN_TOKEN", "admin-secret-token"),
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

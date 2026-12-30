// Package main is the entry point for the Inventory Order Management API
package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/joho/godotenv"

	"github.com/AlejandroHdz11/inventory-order-management-v1/internal/db"
	"github.com/AlejandroHdz11/inventory-order-management-v1/internal/domain"
	"github.com/AlejandroHdz11/inventory-order-management-v1/internal/repository"
	"github.com/AlejandroHdz11/inventory-order-management-v1/internal/server"
	"github.com/AlejandroHdz11/inventory-order-management-v1/internal/service"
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

	AdminUsername  string
	AdminPassword  string
	ClientUsername string
	ClientPassword string
	TokenTTL       time.Duration
	SessionTTL     time.Duration
}

func main() {
	// Load environment variables from .env file if it exists
	_ = godotenv.Load()

	// Load configuration
	config := loadConfig()

	// Initialize database connection
	connectionString := fmt.Sprintf("server=%s;user id=%s;password=%s;port=%s;database=%s",
		config.DBServer, config.DBUser, config.DBPassword, config.DBPort, config.DBName)

	// SQL Server accepts connections before its databases are online, so retry
	database, err := db.InitDB(connectionString)
	for attempt := 1; err != nil && attempt < 15; attempt++ {
		log.Printf("Database not ready (attempt %d/15): %v", attempt, err)
		time.Sleep(2 * time.Second)
		database, err = db.InitDB(connectionString)
	}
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

	authService := service.NewAuthService(repository.NewAuthRepository(database),
		config.TokenTTL, config.SessionTTL)
	ctx := context.Background()
	if err := authService.SeedUser(ctx, config.AdminUsername, config.AdminPassword, domain.RoleAdmin); err != nil {
		log.Fatalf("Failed to create admin user: %v", err)
	}
	if err := authService.SeedUser(ctx, config.ClientUsername, config.ClientPassword, domain.RoleClient); err != nil {
		log.Fatalf("Failed to create client user: %v", err)
	}

	// Create HTTP server
	httpServer := server.NewServer(database, authService)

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
		DBName:     getEnv("DB_NAME", "Inventory"),
		DBUser:     getEnv("DB_USER", "sa"),
		DBPassword: getEnv("DB_PASSWORD", "StrongPass@123"),
		DBPort:     getEnv("DB_PORT", "1433"),

		AdminUsername:  getEnv("ADMIN_USERNAME", "admin"),
		AdminPassword:  getEnv("ADMIN_PASSWORD", "Admin@123"),
		ClientUsername: getEnv("CLIENT_USERNAME", "client"),
		ClientPassword: getEnv("CLIENT_PASSWORD", "Client@123"),
		TokenTTL:       getDuration("TOKEN_TTL", time.Hour),
		SessionTTL:     getDuration("SESSION_TTL", 8*time.Hour),
	}
}

func getDuration(key string, defaultValue time.Duration) time.Duration {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	duration, err := time.ParseDuration(value)
	if err != nil || duration < time.Second {
		log.Fatalf("Invalid %s %q: use a duration such as 1h or 30m", key, value)
	}
	return duration
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

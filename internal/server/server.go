package server

import (
	"database/sql"
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"github.com/AlejandroHdz11/inventory-order-management-v1/internal/domain"
	middlewareAuth "github.com/AlejandroHdz11/inventory-order-management-v1/internal/middleware"
	"github.com/AlejandroHdz11/inventory-order-management-v1/internal/repository"
	"github.com/AlejandroHdz11/inventory-order-management-v1/internal/service"
)

// Server represents the HTTP server
type Server struct {
	router         *chi.Mux
	productService domain.ProductService
	orderService   domain.OrderService
	adminToken     string
	db             *sql.DB
}

// NewServer creates a new HTTP server
func NewServer(db *sql.DB, adminToken string) *Server {
	// Initialize repositories
	productRepo := repository.NewProductRepository(db)
	orderRepo := repository.NewOrderRepository(db)

	// Initialize services
	productService := service.NewProductService(productRepo)
	orderService := service.NewOrderService(orderRepo, productRepo, db)

	server := &Server{
		router:         chi.NewRouter(),
		productService: productService,
		orderService:   orderService,
		adminToken:     adminToken,
		db:             db,
	}

	server.setupRoutes()

	return server
}

func (s *Server) setupRoutes() {
	// Middleware
	s.router.Use(middleware.Logger)
	s.router.Use(middleware.Recoverer)
	s.router.Use(middleware.RequestID)

	// CORS handling
	s.router.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Access-Control-Allow-Origin", "*")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

			if r.Method == http.MethodOptions {
				w.WriteHeader(http.StatusOK)
				return
			}

			next.ServeHTTP(w, r)
		})
	})

	// Health check
	s.router.Get("/health", s.health)

	// Products routes (public - anyone can list products)
	s.router.Get("/products", s.listProducts)
	s.router.Get("/products/available", s.listAvailableProducts)

	// Admin routes (protected)
	adminRoutes := chi.NewRouter()
	adminRoutes.Use(middlewareAuth.AdminAuthMiddleware(s.adminToken))
	adminRoutes.Post("/products", s.createProduct)
	adminRoutes.Get("/orders", s.listOrders)

	s.router.Mount("/admin", adminRoutes)

	// Orders routes (public)
	s.router.Post("/orders", s.createOrder)
	s.router.Get("/orders/email/{email}", s.getOrdersByEmail)
}

// Router returns the chi router
func (s *Server) Router() *chi.Mux {
	return s.router
}

// Response types
type ErrorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message"`
}

type SuccessResponse struct {
	Data interface{} `json:"data,omitempty"`
}

func writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func writeError(w http.ResponseWriter, status int, errorCode, message string) {
	writeJSON(w, status, ErrorResponse{
		Error:   errorCode,
		Message: message,
	})
}

// Handler: GET /health
func (s *Server) health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

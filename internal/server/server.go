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
	authService    domain.AuthService
	db             *sql.DB
}

// NewServer creates a new HTTP server
func NewServer(db *sql.DB, authService domain.AuthService) *Server {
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
		authService:    authService,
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

	// Login is public; refresh accepts expired tokens, so it validates on its own
	s.router.Post("/auth/login", s.login)
	s.router.Post("/auth/refresh", s.refresh)

	// Every other route requires a valid token
	s.router.Group(func(r chi.Router) {
		r.Use(middlewareAuth.Authenticate(s.authService))

		r.Post("/auth/logout", s.logout)
		r.Get("/products", s.listProducts)
		r.Get("/products/available", s.listAvailableProducts)
		r.Post("/orders", s.createOrder)
		r.Get("/orders/email/{email}", s.getOrdersByEmail)

		r.Route("/admin", func(admin chi.Router) {
			admin.Use(middlewareAuth.RequireRole(domain.RoleAdmin))
			admin.Post("/products", s.createProduct)
			admin.Get("/orders", s.listOrders)
		})
	})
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

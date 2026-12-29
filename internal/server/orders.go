package server

import (
	"encoding/json"
	"net/http"

	"github.com/AlejandroHdz11/inventory-order-management-v1/internal/domain"
	"github.com/go-chi/chi/v5"
)

// CreateOrderRequest represents a request to create an order
type CreateOrderRequest struct {
	Email string `json:"email"`
	Items []struct {
		ProductID int64   `json:"product_id"`
		Quantity  int     `json:"quantity"`
		Price     float64 `json:"price,omitempty"`
	} `json:"items"`
}

// Handler: POST /orders
func (s *Server) createOrder(w http.ResponseWriter, r *http.Request) {
	var req CreateOrderRequest
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		writeError(w, http.StatusBadRequest, domain.ErrCodeInvalidInput, "Invalid request body")
		return
	}

	if req.Email == "" || len(req.Items) == 0 {
		writeError(w, http.StatusBadRequest, domain.ErrCodeInvalidInput,
			"Email and at least one item are required")
		return
	}

	// Convert request items to domain items
	items := make([]domain.OrderItem, len(req.Items))
	for i, item := range req.Items {
		if item.ProductID <= 0 || item.Quantity <= 0 {
			writeError(w, http.StatusBadRequest, domain.ErrCodeInvalidInput,
				"Each item must have a valid product_id and quantity > 0")
			return
		}
		items[i] = domain.OrderItem{
			ProductID: item.ProductID,
			Quantity:  item.Quantity,
			Price:     item.Price,
		}
	}

	// Create order (this handles stock validation and transaction atomicity)
	order, err := s.orderService.CreateOrder(r.Context(), req.Email, items)
	if err != nil {
		if domainErr, ok := err.(*domain.DomainError); ok {
			switch domainErr.Code {
			case domain.ErrCodeInsufficientStock:
				writeError(w, http.StatusConflict, domainErr.Code, domainErr.Message)
				return
			case domain.ErrCodeProductNotFound:
				writeError(w, http.StatusNotFound, domainErr.Code, domainErr.Message)
				return
			default:
				writeError(w, http.StatusBadRequest, domainErr.Code, domainErr.Message)
				return
			}
		}
		writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
		return
	}

	writeJSON(w, http.StatusCreated, SuccessResponse{Data: order})
}

// Handler: GET /admin/orders
func (s *Server) listOrders(w http.ResponseWriter, r *http.Request) {
	orders, err := s.orderService.GetOrders(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
		return
	}

	writeJSON(w, http.StatusOK, SuccessResponse{Data: orders})
}

// Handler: GET /orders/email/{email}
func (s *Server) getOrdersByEmail(w http.ResponseWriter, r *http.Request) {
	email := chi.URLParam(r, "email")
	if email == "" {
		writeError(w, http.StatusBadRequest, domain.ErrCodeInvalidInput, "Email parameter required")
		return
	}

	orders, err := s.orderService.GetOrdersByEmail(r.Context(), email)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
		return
	}

	writeJSON(w, http.StatusOK, SuccessResponse{Data: orders})
}

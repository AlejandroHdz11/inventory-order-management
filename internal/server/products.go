package server

import (
	"encoding/json"
	"net/http"

	"github.com/AlejandroHdz11/inventory-order-management-v1/internal/domain"
)

// CreateProductRequest represents request to create a product
type CreateProductRequest struct {
	Name  string  `json:"name"`
	Price float64 `json:"price"`
	Stock int     `json:"stock"`
}

// Handler: POST /admin/products
func (s *Server) createProduct(w http.ResponseWriter, r *http.Request) {
	var req CreateProductRequest
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		writeError(w, http.StatusBadRequest, domain.ErrCodeInvalidInput, "Invalid request body")
		return
	}

	if req.Name == "" || req.Price < 0 || req.Stock < 0 {
		writeError(w, http.StatusBadRequest, domain.ErrCodeInvalidInput,
			"Name is required, Price and Stock must be non-negative")
		return
	}

	product := domain.NewProduct(req.Name, req.Price, req.Stock)
	err = s.productService.CreateProduct(r.Context(), product)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
		return
	}

	writeJSON(w, http.StatusCreated, SuccessResponse{Data: product})
}

// Handler: GET /products
func (s *Server) listProducts(w http.ResponseWriter, r *http.Request) {
	products, err := s.productService.GetProducts(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
		return
	}

	writeJSON(w, http.StatusOK, SuccessResponse{Data: products})
}

// Handler: GET /products/available
func (s *Server) listAvailableProducts(w http.ResponseWriter, r *http.Request) {
	products, err := s.productService.GetAvailableProducts(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
		return
	}

	writeJSON(w, http.StatusOK, SuccessResponse{Data: products})
}

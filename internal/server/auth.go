package server

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/AlejandroHdz11/inventory-order-management-v1/internal/domain"
	middlewareAuth "github.com/AlejandroHdz11/inventory-order-management-v1/internal/middleware"
)

// LoginRequest represents the credentials of a user
type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

// Handler: POST /auth/login
func (s *Server) login(w http.ResponseWriter, r *http.Request) {
	var req LoginRequest
	err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&req)
	if err != nil || req.Username == "" || req.Password == "" {
		writeError(w, http.StatusBadRequest, domain.ErrCodeInvalidInput, "Username and password are required")
		return
	}

	session, err := s.authService.Login(r.Context(), req.Username, req.Password)
	if err != nil {
		writeAuthError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, SuccessResponse{Data: session})
}

// Handler: POST /auth/refresh
func (s *Server) refresh(w http.ResponseWriter, r *http.Request) {
	token, ok := middlewareAuth.BearerToken(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, domain.ErrCodeUnauthorized, "Authorization header required")
		return
	}

	session, err := s.authService.Refresh(r.Context(), token)
	if err != nil {
		writeAuthError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, SuccessResponse{Data: session})
}

// Handler: POST /auth/logout
func (s *Server) logout(w http.ResponseWriter, r *http.Request) {
	token, _ := middlewareAuth.BearerToken(r)
	if err := s.authService.Logout(r.Context(), token); err != nil {
		writeAuthError(w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func writeAuthError(w http.ResponseWriter, err error) {
	if domainErr, ok := err.(*domain.DomainError); ok {
		writeError(w, http.StatusUnauthorized, domainErr.Code, domainErr.Message)
		return
	}
	log.Printf("Authentication failed: %v", err)
	writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Internal error")
}

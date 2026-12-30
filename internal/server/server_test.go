package server

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/AlejandroHdz11/inventory-order-management-v1/internal/domain"
	"github.com/stretchr/testify/assert"
)

// fakeAuth accepts the token "client" and rejects any other
type fakeAuth struct{ domain.AuthService }

func (fakeAuth) Authenticate(_ context.Context, token string) (*domain.User, error) {
	if token != "client" {
		return nil, domain.NewDomainError(domain.ErrCodeUnauthorized, "Invalid token")
	}
	return &domain.User{ID: 1, Role: domain.RoleClient}, nil
}

func TestRoutesRequireAuthorization(t *testing.T) {
	router := NewServer(nil, fakeAuth{}).Router()

	status := func(method, path, token string) int {
		request := httptest.NewRequest(method, path, nil)
		if token != "" {
			request.Header.Set("Authorization", "Bearer "+token)
		}
		response := httptest.NewRecorder()
		router.ServeHTTP(response, request)
		return response.Code
	}

	for _, route := range []struct{ method, path string }{
		{"GET", "/products"},
		{"GET", "/products/available"},
		{"POST", "/orders"},
		{"GET", "/orders/email/a@b.com"},
		{"POST", "/admin/products"},
		{"GET", "/admin/orders"},
		{"POST", "/auth/logout"},
	} {
		assert.Equal(t, http.StatusUnauthorized, status(route.method, route.path, ""), route.path)
		assert.Equal(t, http.StatusUnauthorized, status(route.method, route.path, "forged"), route.path)
	}

	assert.Equal(t, http.StatusForbidden, status("GET", "/admin/orders", "client"))
	assert.Equal(t, http.StatusForbidden, status("POST", "/admin/products", "client"))
	assert.Equal(t, http.StatusOK, status("GET", "/health", ""))
}

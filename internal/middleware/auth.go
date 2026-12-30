package middleware

import (
	"encoding/json"
	"log"
	"net/http"
	"strings"

	"github.com/AlejandroHdz11/inventory-order-management-v1/internal/domain"
)

// BearerToken extracts the token from the Authorization header
func BearerToken(r *http.Request) (string, bool) {
	token, found := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	return token, found && token != ""
}

// Authenticate requires a valid token and puts its user in the request context
func Authenticate(auth domain.AuthService) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			token, ok := BearerToken(r)
			if !ok {
				writeError(w, http.StatusUnauthorized, domain.ErrCodeUnauthorized, "Authorization header required")
				return
			}

			user, err := auth.Authenticate(r.Context(), token)
			if err != nil {
				if domainErr, ok := err.(*domain.DomainError); ok {
					writeError(w, http.StatusUnauthorized, domainErr.Code, domainErr.Message)
					return
				}
				log.Printf("Authentication failed: %v", err)
				writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Internal error")
				return
			}

			next.ServeHTTP(w, r.WithContext(domain.ContextWithUser(r.Context(), user)))
		})
	}
}

// RequireRole rejects users without the role. It must run after Authenticate.
func RequireRole(role string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			user := domain.UserFromContext(r.Context())
			if user == nil || user.Role != role {
				writeError(w, http.StatusForbidden, domain.ErrCodeForbidden, "You do not have permission")
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

func writeError(w http.ResponseWriter, status int, code, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]string{"error": code, "message": message})
}

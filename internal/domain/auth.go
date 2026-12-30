package domain

import (
	"context"
	"time"
)

// User roles
const (
	RoleAdmin  = "admin"
	RoleClient = "client"
)

// User is an account that can sign in
type User struct {
	ID           int64  `json:"id"`
	Username     string `json:"username"`
	Role         string `json:"role"`
	PasswordHash []byte `json:"-"`
	PasswordSalt []byte `json:"-"`
}

// Session is an issued access token. Only its hash is stored.
type Session struct {
	Token     string    `json:"token"`
	ExpiresAt time.Time `json:"expires_at"`
	User      *User     `json:"user"`
}

// AuthRepository defines persistence for users and tokens
type AuthRepository interface {
	CreateUserIfMissing(ctx context.Context, user *User) error
	GetUserByUsername(ctx context.Context, username string) (*User, error)
	CreateToken(ctx context.Context, userID int64, tokenHash []byte, ttl, sessionTTL time.Duration) (time.Time, error)
	// GetUserByToken returns the token owner and whether the token has expired
	GetUserByToken(ctx context.Context, tokenHash []byte) (*User, bool, error)
	RotateToken(ctx context.Context, oldHash, newHash []byte, ttl time.Duration) (*User, time.Time, error)
	DeleteToken(ctx context.Context, tokenHash []byte) error
}

// AuthService defines authentication rules
type AuthService interface {
	Login(ctx context.Context, username, password string) (*Session, error)
	Authenticate(ctx context.Context, token string) (*User, error)
	Refresh(ctx context.Context, token string) (*Session, error)
	Logout(ctx context.Context, token string) error
}

type userKey struct{}

// ContextWithUser stores the authenticated user in the context
func ContextWithUser(ctx context.Context, user *User) context.Context {
	return context.WithValue(ctx, userKey{}, user)
}

// UserFromContext returns the authenticated user, or nil if there is none
func UserFromContext(ctx context.Context) *User {
	user, _ := ctx.Value(userKey{}).(*User)
	return user
}

package service

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"time"

	"github.com/AlejandroHdz11/inventory-order-management-v1/internal/domain"
)

// AuthService implements domain.AuthService
type AuthService struct {
	repo       domain.AuthRepository
	tokenTTL   time.Duration
	sessionTTL time.Duration
}

// NewAuthService creates an AuthService. A token lasts tokenTTL and can be
// renewed without the password until sessionTTL has passed since the login.
func NewAuthService(repo domain.AuthRepository, tokenTTL, sessionTTL time.Duration) *AuthService {
	return &AuthService{repo: repo, tokenTTL: tokenTTL, sessionTTL: sessionTTL}
}

// SeedUser creates an account if it does not exist. An existing password is kept.
func (s *AuthService) SeedUser(ctx context.Context, username, password, role string) error {
	hash, salt, err := HashPassword(password)
	if err != nil {
		return err
	}
	return s.repo.CreateUserIfMissing(ctx, &domain.User{
		Username:     username,
		Role:         role,
		PasswordHash: hash,
		PasswordSalt: salt,
	})
}

// Login checks the credentials and issues a token
func (s *AuthService) Login(ctx context.Context, username, password string) (*domain.Session, error) {
	user, err := s.repo.GetUserByUsername(ctx, username)
	if err != nil {
		return nil, err
	}

	invalid := domain.NewDomainError(domain.ErrCodeInvalidCredentials, "Invalid username or password")
	if user == nil {
		// Spend the same time as with a real user, so usernames cannot be guessed
		_, _ = derivePassword(password, make([]byte, passwordSaltSize))
		return nil, invalid
	}
	if !VerifyPassword(password, user.PasswordHash, user.PasswordSalt) {
		return nil, invalid
	}

	token := newToken()
	expiresAt, err := s.repo.CreateToken(ctx, user.ID, hashToken(token), s.tokenTTL, s.sessionTTL)
	if err != nil {
		return nil, err
	}

	return &domain.Session{Token: token, ExpiresAt: expiresAt, User: user}, nil
}

// Authenticate returns the owner of a valid, unexpired token
func (s *AuthService) Authenticate(ctx context.Context, token string) (*domain.User, error) {
	user, expired, err := s.repo.GetUserByToken(ctx, hashToken(token))
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, domain.NewDomainError(domain.ErrCodeUnauthorized, "Invalid token")
	}
	if expired {
		return nil, domain.NewDomainError(domain.ErrCodeTokenExpired, "Token expired")
	}
	return user, nil
}

// Refresh exchanges a token, expired or not, for a new one while the session lasts
func (s *AuthService) Refresh(ctx context.Context, token string) (*domain.Session, error) {
	next := newToken()
	user, expiresAt, err := s.repo.RotateToken(ctx, hashToken(token), hashToken(next), s.tokenTTL)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, domain.NewDomainError(domain.ErrCodeUnauthorized, "Session expired, log in again")
	}
	return &domain.Session{Token: next, ExpiresAt: expiresAt, User: user}, nil
}

// Logout revokes the token
func (s *AuthService) Logout(ctx context.Context, token string) error {
	return s.repo.DeleteToken(ctx, hashToken(token))
}

func newToken() string {
	b := make([]byte, 32)
	rand.Read(b)
	return base64.RawURLEncoding.EncodeToString(b)
}

// Tokens are random, so a fast hash is enough to keep them unusable if the table leaks
func hashToken(token string) []byte {
	sum := sha256.Sum256([]byte(token))
	return sum[:]
}

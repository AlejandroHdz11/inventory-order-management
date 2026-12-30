package service_test

import (
	"context"
	"testing"
	"time"

	"github.com/AlejandroHdz11/inventory-order-management-v1/internal/domain"
	"github.com/AlejandroHdz11/inventory-order-management-v1/internal/repository"
	"github.com/AlejandroHdz11/inventory-order-management-v1/internal/service"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPasswordHashUsesSalt(t *testing.T) {
	hash, salt, err := service.HashPassword("secret")
	require.NoError(t, err)
	otherHash, otherSalt, err := service.HashPassword("secret")
	require.NoError(t, err)

	assert.True(t, service.VerifyPassword("secret", hash, salt))
	assert.False(t, service.VerifyPassword("Secret", hash, salt))
	assert.NotEqual(t, salt, otherSalt)
	assert.NotEqual(t, hash, otherHash)
}

func TestTokenLifecycle(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	ctx := context.Background()
	database := setupTestDatabase(t)
	defer database.Close()
	auth := service.NewAuthService(repository.NewAuthRepository(database), time.Hour, 8*time.Hour)
	require.NoError(t, auth.SeedUser(ctx, "client", "secret", domain.RoleClient))

	errorCode := func(err error) string {
		var domainErr *domain.DomainError
		require.ErrorAs(t, err, &domainErr)
		return domainErr.Code
	}
	exec := func(query string) {
		_, err := database.Exec(query)
		require.NoError(t, err)
	}

	_, err := auth.Login(ctx, "client", "wrong")
	assert.Equal(t, domain.ErrCodeInvalidCredentials, errorCode(err))
	_, err = auth.Login(ctx, "nobody", "secret")
	assert.Equal(t, domain.ErrCodeInvalidCredentials, errorCode(err))

	session, err := auth.Login(ctx, "client", "secret")
	require.NoError(t, err)
	assert.WithinDuration(t, time.Now().Add(time.Hour), session.ExpiresAt, time.Minute)
	user, err := auth.Authenticate(ctx, session.Token)
	require.NoError(t, err)
	assert.Equal(t, domain.RoleClient, user.Role)

	// An expired token is rejected but can be exchanged once for a new one
	exec("UPDATE Production.Tokens SET ExpiresAt = DATEADD(minute, -1, SYSUTCDATETIME())")
	_, err = auth.Authenticate(ctx, session.Token)
	assert.Equal(t, domain.ErrCodeTokenExpired, errorCode(err))

	renewed, err := auth.Refresh(ctx, session.Token)
	require.NoError(t, err)
	assert.NotEqual(t, session.Token, renewed.Token)
	_, err = auth.Authenticate(ctx, renewed.Token)
	require.NoError(t, err)
	_, err = auth.Refresh(ctx, session.Token)
	assert.Equal(t, domain.ErrCodeUnauthorized, errorCode(err))

	// Once the session is over the password is required again
	exec("UPDATE Production.Tokens SET SessionExpiresAt = DATEADD(minute, -1, SYSUTCDATETIME())")
	_, err = auth.Refresh(ctx, renewed.Token)
	assert.Equal(t, domain.ErrCodeUnauthorized, errorCode(err))

	session, err = auth.Login(ctx, "client", "secret")
	require.NoError(t, err)
	require.NoError(t, auth.Logout(ctx, session.Token))
	_, err = auth.Authenticate(ctx, session.Token)
	assert.Equal(t, domain.ErrCodeUnauthorized, errorCode(err))
}

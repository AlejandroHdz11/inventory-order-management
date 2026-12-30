package repository

import (
	"context"
	"database/sql"
	"time"

	"github.com/AlejandroHdz11/inventory-order-management-v1/internal/domain"
)

// AuthRepository implements domain.AuthRepository for SQL Server.
// Dates are written and compared with the database clock in UTC.
type AuthRepository struct {
	db *sql.DB
}

// NewAuthRepository creates a new AuthRepository
func NewAuthRepository(db *sql.DB) *AuthRepository {
	return &AuthRepository{db: db}
}

// CreateUserIfMissing inserts the user unless the username is already taken
func (r *AuthRepository) CreateUserIfMissing(ctx context.Context, user *domain.User) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO Production.Users (Username, PasswordHash, PasswordSalt, Role)
		SELECT @username, @hash, @salt, @role
		WHERE NOT EXISTS (SELECT 1 FROM Production.Users WITH (NOLOCK) WHERE Username = @username)
	`,
		sql.Named("username", user.Username),
		sql.Named("hash", user.PasswordHash),
		sql.Named("salt", user.PasswordSalt),
		sql.Named("role", user.Role),
	)
	return err
}

// GetUserByUsername returns nil if the user does not exist
func (r *AuthRepository) GetUserByUsername(ctx context.Context, username string) (*domain.User, error) {
	user := &domain.User{}
	err := r.db.QueryRowContext(ctx, `
		SELECT Id, Username, Role, PasswordHash, PasswordSalt
		FROM Production.Users WITH (NOLOCK)
		WHERE Username = @username
	`, sql.Named("username", username)).
		Scan(&user.ID, &user.Username, &user.Role, &user.PasswordHash, &user.PasswordSalt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return user, nil
}

// CreateToken stores a new session token and removes the user's finished sessions
func (r *AuthRepository) CreateToken(ctx context.Context, userID int64, tokenHash []byte, ttl, sessionTTL time.Duration) (time.Time, error) {
	var expiresAt time.Time
	err := r.db.QueryRowContext(ctx, `
		DELETE FROM Production.Tokens WHERE UserId = @userId AND SessionExpiresAt <= GETDATE();

		INSERT INTO Production.Tokens (UserId, TokenHash, ExpiresAt, SessionExpiresAt)
		OUTPUT inserted.ExpiresAt
		VALUES (@userId, @hash,
			DATEADD(second, @ttl, GETDATE()),
			DATEADD(second, @sessionTtl, GETDATE()))
	`,
		sql.Named("userId", userID),
		sql.Named("hash", tokenHash),
		sql.Named("ttl", int(ttl.Seconds())),
		sql.Named("sessionTtl", int(sessionTTL.Seconds())),
	).Scan(&expiresAt)
	return expiresAt, err
}

// GetUserByToken returns a nil user if the token does not exist
func (r *AuthRepository) GetUserByToken(ctx context.Context, tokenHash []byte) (*domain.User, bool, error) {
	user := &domain.User{}
	var expired bool
	err := r.db.QueryRowContext(ctx, `
		SELECT u.Id, u.Username, u.Role,
			CAST(CASE WHEN t.ExpiresAt > GETDATE() THEN 0 ELSE 1 END AS BIT)
		FROM Production.Tokens t WITH (NOLOCK)
		JOIN Production.Users u WITH (NOLOCK) ON u.Id = t.UserId
		WHERE t.TokenHash = @hash
	`, sql.Named("hash", tokenHash)).Scan(&user.ID, &user.Username, &user.Role, &expired)
	if err == sql.ErrNoRows {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	return user, expired, nil
}

// RotateToken replaces a token of a live session, even if the token itself expired.
// It returns a nil user if there is no such session.
func (r *AuthRepository) RotateToken(ctx context.Context, oldHash, newHash []byte, ttl time.Duration) (*domain.User, time.Time, error) {
	var expiresAt time.Time

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, expiresAt, err
	}
	defer tx.Rollback()

	// Deleting first guarantees that a token can be exchanged only once
	var userID int64
	var sessionExpiresAt time.Time
	err = tx.QueryRowContext(ctx, `
		DELETE FROM Production.Tokens
		OUTPUT deleted.UserId, deleted.SessionExpiresAt
		WHERE TokenHash = @hash AND SessionExpiresAt > GETDATE()
	`, sql.Named("hash", oldHash)).Scan(&userID, &sessionExpiresAt)
	if err == sql.ErrNoRows {
		return nil, expiresAt, nil
	}
	if err != nil {
		return nil, expiresAt, err
	}

	// A renewed token never outlives its session
	err = tx.QueryRowContext(ctx, `
		INSERT INTO Production.Tokens (UserId, TokenHash, ExpiresAt, SessionExpiresAt)
		OUTPUT inserted.ExpiresAt
		VALUES (@userId, @hash,
			CASE WHEN DATEADD(second, @ttl, GETDATE()) < @sessionExpiresAt
				THEN DATEADD(second, @ttl, GETDATE()) ELSE @sessionExpiresAt END,
			@sessionExpiresAt)
	`,
		sql.Named("userId", userID),
		sql.Named("hash", newHash),
		sql.Named("ttl", int(ttl.Seconds())),
		sql.Named("sessionExpiresAt", sessionExpiresAt),
	).Scan(&expiresAt)
	if err != nil {
		return nil, expiresAt, err
	}

	user := &domain.User{ID: userID}
	err = tx.QueryRowContext(ctx, `SELECT Username, Role FROM Production.Users WITH (NOLOCK) WHERE Id = @id`,
		sql.Named("id", userID)).Scan(&user.Username, &user.Role)
	if err != nil {
		return nil, expiresAt, err
	}

	return user, expiresAt, tx.Commit()
}

// DeleteToken revokes a token
func (r *AuthRepository) DeleteToken(ctx context.Context, tokenHash []byte) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM Production.Tokens WHERE TokenHash = @hash`,
		sql.Named("hash", tokenHash))
	return err
}

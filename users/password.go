// Package users provides shared user-account database operations.
package users

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/whalelogic/pg-user-service/models"
	"github.com/whalelogic/pg-user-service/password"
)

var (
	// ErrInvalidCredentials avoids revealing whether an account or password failed authentication.
	ErrInvalidCredentials = errors.New("invalid credentials")
	// ErrUserNotFound indicates that the requested user does not exist.
	ErrUserNotFound = errors.New("user not found")
)

// CreateParams contains the values needed to create a user account.
type CreateParams struct {
	Username    string
	Email       string
	Password    string
	LastLoginIP string
}

// UpdateParams contains the editable fields of a user account.
type UpdateParams struct {
	Username    string
	Email       string
	LastLoginIP string
	Preferences string
	IsActive    bool
}

// Create adds a user and stores an Argon2id password hash. It never persists
// the plaintext password.
func Create(ctx context.Context, pool *pgxpool.Pool, params CreateParams) (models.User, error) {
	if pool == nil {
		return models.User{}, errors.New("PostgreSQL pool is nil")
	}
	if strings.TrimSpace(params.Username) == "" {
		return models.User{}, errors.New("username is required")
	}
	if strings.TrimSpace(params.Email) == "" {
		return models.User{}, errors.New("email is required")
	}
	if strings.TrimSpace(params.LastLoginIP) == "" {
		return models.User{}, errors.New("last login IP is required")
	}

	hash, err := password.Hash(params.Password)
	if err != nil {
		return models.User{}, err
	}

	var user models.User
	err = pool.QueryRow(ctx, `
		INSERT INTO users (username, email, last_login_ip, password_hash)
		VALUES ($1, $2, $3, $4)
		RETURNING id, username, email, last_login_ip::text, preferences, is_active, created_at, updated_at`,
		params.Username, params.Email, params.LastLoginIP, hash,
	).Scan(
		&user.ID,
		&user.Username,
		&user.Email,
		&user.LastLoginIP,
		&user.Preferences,
		&user.IsActive,
		&user.CreatedAt,
		&user.UpdatedAt,
	)
	if err != nil {
		return models.User{}, fmt.Errorf("create user: %w", err)
	}
	return user, nil
}

// List returns users ordered by creation time, newest first. Password hashes
// are intentionally excluded from the query.
func List(ctx context.Context, pool *pgxpool.Pool) ([]models.User, error) {
	if pool == nil {
		return nil, errors.New("PostgreSQL pool is nil")
	}

	rows, err := pool.Query(ctx, `
		SELECT id, username, email, last_login_ip::text, preferences, is_active, created_at, updated_at
		FROM users
		ORDER BY created_at DESC`)
	if err != nil {
		return nil, fmt.Errorf("list users: %w", err)
	}
	defer rows.Close()

	users := make([]models.User, 0)
	for rows.Next() {
		var user models.User
		if err := rows.Scan(
			&user.ID,
			&user.Username,
			&user.Email,
			&user.LastLoginIP,
			&user.Preferences,
			&user.IsActive,
			&user.CreatedAt,
			&user.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan user: %w", err)
		}
		users = append(users, user)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate users: %w", err)
	}
	return users, nil
}

// Get returns one user by ID. Password hashes are intentionally excluded.
func Get(ctx context.Context, pool *pgxpool.Pool, userID int64) (models.User, error) {
	if pool == nil {
		return models.User{}, errors.New("PostgreSQL pool is nil")
	}
	if userID < 1 {
		return models.User{}, errors.New("user ID is required")
	}

	var user models.User
	err := pool.QueryRow(ctx, `
		SELECT id, username, email, last_login_ip::text, preferences, is_active, created_at, updated_at
		FROM users
		WHERE id = $1`, userID,
	).Scan(
		&user.ID,
		&user.Username,
		&user.Email,
		&user.LastLoginIP,
		&user.Preferences,
		&user.IsActive,
		&user.CreatedAt,
		&user.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return models.User{}, ErrUserNotFound
	}
	if err != nil {
		return models.User{}, fmt.Errorf("get user: %w", err)
	}
	return user, nil
}

// SetPassword hashes value with Argon2id and stores only the resulting hash.
func SetPassword(ctx context.Context, pool *pgxpool.Pool, userID int64, value string) error {
	if pool == nil {
		return errors.New("PostgreSQL pool is nil")
	}
	if userID < 1 {
		return errors.New("user ID is required")
	}

	hash, err := password.Hash(value)
	if err != nil {
		return err
	}
	tag, err := pool.Exec(ctx, `UPDATE users SET password_hash = $1, updated_at = CURRENT_TIMESTAMP WHERE id = $2`, hash, userID)
	if err != nil {
		return fmt.Errorf("store user password: %w", err)
	}
	if tag.RowsAffected() != 1 {
		return ErrUserNotFound
	}
	return nil
}

// Update changes a user's editable account fields.
func Update(ctx context.Context, pool *pgxpool.Pool, userID int64, params UpdateParams) error {
	if pool == nil {
		return errors.New("PostgreSQL pool is nil")
	}
	if userID < 1 {
		return errors.New("user ID is required")
	}
	if strings.TrimSpace(params.Username) == "" {
		return errors.New("username is required")
	}
	if strings.TrimSpace(params.Email) == "" {
		return errors.New("email is required")
	}
	if strings.TrimSpace(params.LastLoginIP) == "" {
		return errors.New("last login IP is required")
	}
	if strings.TrimSpace(params.Preferences) == "" {
		params.Preferences = "{}"
	}
	if !json.Valid([]byte(params.Preferences)) {
		return errors.New("preferences must be valid JSON")
	}

	tag, err := pool.Exec(ctx, `
		UPDATE users
		SET username = $1, email = $2, last_login_ip = $3, preferences = $4::jsonb,
			is_active = $5, updated_at = CURRENT_TIMESTAMP
		WHERE id = $6`,
		params.Username, params.Email, params.LastLoginIP, params.Preferences, params.IsActive, userID,
	)
	if err != nil {
		return fmt.Errorf("update user: %w", err)
	}
	if tag.RowsAffected() != 1 {
		return ErrUserNotFound
	}
	return nil
}

// Delete permanently removes a user account.
func Delete(ctx context.Context, pool *pgxpool.Pool, userID int64) error {
	if pool == nil {
		return errors.New("PostgreSQL pool is nil")
	}
	if userID < 1 {
		return errors.New("user ID is required")
	}

	tag, err := pool.Exec(ctx, `DELETE FROM users WHERE id = $1`, userID)
	if err != nil {
		return fmt.Errorf("delete user: %w", err)
	}
	if tag.RowsAffected() != 1 {
		return ErrUserNotFound
	}
	return nil
}

// Authenticate verifies a user's password and returns the user when valid.
// It never returns the password hash.
func Authenticate(ctx context.Context, pool *pgxpool.Pool, email, value string) (models.User, error) {
	if pool == nil {
		return models.User{}, errors.New("PostgreSQL pool is nil")
	}
	if strings.TrimSpace(email) == "" {
		return models.User{}, ErrInvalidCredentials
	}

	var user models.User
	err := pool.QueryRow(ctx, `
		SELECT id, username, email, last_login_ip::text, preferences, password_hash, is_active, created_at, updated_at
		FROM users
		WHERE email = $1 AND is_active = true`, email).Scan(
		&user.ID,
		&user.Username,
		&user.Email,
		&user.LastLoginIP,
		&user.Preferences,
		&user.PasswordHash,
		&user.IsActive,
		&user.CreatedAt,
		&user.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return models.User{}, ErrInvalidCredentials
	}
	if err != nil {
		return models.User{}, fmt.Errorf("load user credentials: %w", err)
	}

	valid, err := password.Verify(value, user.PasswordHash)
	if err != nil {
		return models.User{}, ErrInvalidCredentials
	}
	if !valid {
		return models.User{}, ErrInvalidCredentials
	}
	user.PasswordHash = ""
	return user, nil
}

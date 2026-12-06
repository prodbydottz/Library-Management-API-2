package repository

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/jackc/pgx/v5/pgconn"

	"github.com/dottzotb/library-management-api/internal/models"
	"github.com/dottzotb/library-management-api/internal/response"
)

type UserRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) Create(ctx context.Context, user models.User) (models.User, error) {
	c, cancel := ctx5(ctx)
	defer cancel()

	err := r.db.QueryRowContext(c, `
		INSERT INTO users (username, email, password_hash, role, created_at)
		VALUES ($1, $2, $3, 'USER', NOW())
		RETURNING id, username, email, role, created_at`,
		user.Username, user.Email, user.PasswordHash,
	).Scan(&user.ID, &user.Username, &user.Email, &user.Role, &user.CreatedAt)

	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return models.User{}, response.Conflict("username or email already exists")
	}
	if err != nil {
		return models.User{}, response.Internal("failed to create user")
	}
	return user, nil
}

func (r *UserRepository) GetByUsernameOrEmail(ctx context.Context, login string) (models.User, error) {
	c, cancel := ctx5(ctx)
	defer cancel()

	var user models.User
	err := r.db.QueryRowContext(c, `
		SELECT id, username, email, password_hash, role, created_at
		FROM users WHERE username = $1 OR email = $1`, login).Scan(
		&user.ID, &user.Username, &user.Email, &user.PasswordHash, &user.Role, &user.CreatedAt)
	if err == sql.ErrNoRows {
		return models.User{}, response.Unauthorized("invalid credentials")
	}
	if err != nil {
		return models.User{}, response.Internal("failed to find user")
	}
	return user, nil
}

func (r *UserRepository) GetByID(ctx context.Context, id int64) (models.User, error) {
	c, cancel := ctx5(ctx)
	defer cancel()

	var user models.User
	err := r.db.QueryRowContext(c, `
		SELECT id, username, email, password_hash, role, created_at
		FROM users WHERE id = $1`, id).Scan(
		&user.ID, &user.Username, &user.Email, &user.PasswordHash, &user.Role, &user.CreatedAt)
	if err == sql.ErrNoRows {
		return models.User{}, response.NotFound("user not found")
	}
	if err != nil {
		return models.User{}, response.Internal("failed to get user")
	}
	return user, nil
}

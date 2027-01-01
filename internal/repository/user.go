package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/quondem/job-tracker/internal/model"
)

type userRecord struct {
	ID           int64     `db:"id"`
	Email        string    `db:"email"`
	PasswordHash string    `db:"password_hash"`
	CreatedAt    time.Time `db:"created_at"`
}

func (r userRecord) toModel() model.User {
	return model.User{
		ID:           r.ID,
		Email:        r.Email,
		PasswordHash: r.PasswordHash,
		CreatedAt:    r.CreatedAt,
	}
}

type UserRepository struct {
	pool *pgxpool.Pool
}

func NewUserRepository(pool *pgxpool.Pool) *UserRepository {
	return &UserRepository{pool: pool}
}

func (r *UserRepository) Create(ctx context.Context, email, passwordHash string) (model.User, error) {
	query := `
INSERT INTO users (email, password_hash)
VALUES ($1, $2)
RETURNING id, email, password_hash, created_at;`

	rows, err := r.pool.Query(ctx, query, email, passwordHash)
	if err != nil {
		return model.User{}, fmt.Errorf("repository.UserCreate query: %w", err)
	}

	record, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[userRecord])
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.SQLState() == "23505" {
			return model.User{}, model.ErrEmailAlreadyExists
		}
		return model.User{}, fmt.Errorf("repository.UserCreate scan: %w", err)
	}

	return record.toModel(), nil
}

func (r *UserRepository) GetByEmail(ctx context.Context, email string) (model.User, error) {
	query := `
SELECT id, email, password_hash, created_at
FROM users
WHERE email = $1;`

	rows, err := r.pool.Query(ctx, query, email)
	if err != nil {
		return model.User{}, fmt.Errorf("repository.UserGetByEmail query: %w", err)
	}

	record, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[userRecord])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return model.User{}, model.ErrNotFound
		}
		return model.User{}, fmt.Errorf("repository.UserGetByEmail scan: %w", err)
	}

	return record.toModel(), nil
}

package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/quondem/job-tracker/internal/model"
)

type ApplicationRepository struct {
	pool *pgxpool.Pool
}

func NewApplicationRepository(pool *pgxpool.Pool) *ApplicationRepository {
	return &ApplicationRepository{pool: pool}
}

func (r *ApplicationRepository) GetAll(ctx context.Context, userID int64) ([]model.Application, error) {
	query := `
SELECT id, user_id, company, position, vacancy_url, salary_min, salary_max, status, created_at, updated_at
FROM applications
WHERE user_id = $1
ORDER BY created_at DESC;`

	rows, err := r.pool.Query(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("repository.GetAll query: %w", err)
	}

	records, err := pgx.CollectRows(rows, pgx.RowToStructByName[applicationRecord])
	if err != nil {
		return nil, fmt.Errorf("repository.GetAll collect: %w", err)
	}

	return toModels(records), nil
}

func (r *ApplicationRepository) GetByID(ctx context.Context, userID, id int64) (model.Application, error) {
	query := `
SELECT id, user_id, company, position, vacancy_url, salary_min, salary_max, status, created_at, updated_at
FROM applications
WHERE id = $1 AND user_id = $2;`

	rows, err := r.pool.Query(ctx, query, id, userID)
	if err != nil {
		return model.Application{}, fmt.Errorf("repository.GetByID query: %w", err)
	}

	record, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[applicationRecord])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return model.Application{}, model.ErrNotFound
		}
		return model.Application{}, fmt.Errorf("repository.GetByID scan: %w", err)
	}

	return record.toModel(), nil
}

func (r *ApplicationRepository) Create(ctx context.Context, userID int64, input model.CreateApplicationInput) (model.Application, error) {
	query := `
INSERT INTO applications (user_id, company, position, vacancy_url, salary_min, salary_max, status)
VALUES ($1, $2, $3, $4, $5, $6, $7)
RETURNING id, user_id, company, position, vacancy_url, salary_min, salary_max, status, created_at, updated_at;`

	rows, err := r.pool.Query(
		ctx,
		query,
		userID,
		input.Company,
		input.Position,
		input.VacancyURL,
		input.SalaryMin,
		input.SalaryMax,
		string(input.Status),
	)
	if err != nil {
		return model.Application{}, fmt.Errorf("repository.Create query: %w", err)
	}

	record, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[applicationRecord])
	if err != nil {
		return model.Application{}, fmt.Errorf("repository.Create scan: %w", err)
	}

	return record.toModel(), nil
}

func (r *ApplicationRepository) Update(ctx context.Context, userID, id int64, updateFn func(app *model.Application) error) (model.Application, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return model.Application{}, fmt.Errorf("repository.Update begin tx: %w", err)
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()

	selectQuery := `
SELECT id, user_id, company, position, vacancy_url, salary_min, salary_max, status, created_at, updated_at
FROM applications
WHERE id = $1 AND user_id = $2
FOR UPDATE;`

	rows, err := tx.Query(ctx, selectQuery, id, userID)
	if err != nil {
		return model.Application{}, fmt.Errorf("repository.Update select: %w", err)
	}

	record, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[applicationRecord])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return model.Application{}, model.ErrNotFound
		}
		return model.Application{}, fmt.Errorf("repository.Update scan current: %w", err)
	}

	app := record.toModel()
	if err := updateFn(&app); err != nil {
		return model.Application{}, err
	}

	updateQuery := `
UPDATE applications
SET company = $1, position = $2, vacancy_url = $3, salary_min = $4, salary_max = $5, status = $6, updated_at = NOW()
WHERE id = $7 AND user_id = $8
RETURNING id, user_id, company, position, vacancy_url, salary_min, salary_max, status, created_at, updated_at;`

	rows, err = tx.Query(
		ctx,
		updateQuery,
		app.Company,
		app.Position,
		app.VacancyURL,
		app.SalaryMin,
		app.SalaryMax,
		string(app.Status),
		id,
		userID,
	)
	if err != nil {
		return model.Application{}, fmt.Errorf("repository.Update update: %w", err)
	}

	updatedRecord, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[applicationRecord])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return model.Application{}, model.ErrNotFound
		}
		return model.Application{}, fmt.Errorf("repository.Update scan updated: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return model.Application{}, fmt.Errorf("repository.Update commit: %w", err)
	}

	return updatedRecord.toModel(), nil
}

func (r *ApplicationRepository) Delete(ctx context.Context, userID, id int64) error {
	query := `DELETE FROM applications WHERE id = $1 AND user_id = $2;`

	tag, err := r.pool.Exec(ctx, query, id, userID)
	if err != nil {
		return fmt.Errorf("repository.Delete exec: %w", err)
	}

	if tag.RowsAffected() == 0 {
		return model.ErrNotFound
	}

	return nil
}

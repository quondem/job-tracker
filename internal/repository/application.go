package repository

import (
	"context"
	"errors"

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

func (r *ApplicationRepository) GetAll(ctx context.Context) ([]model.Application, error) {
	query := `
SELECT id, company, position, vacancy_url, salary_min, salary_max, status, created_at, updated_at
FROM applications
ORDER BY created_at DESC;`

	rows, err := r.pool.Query(ctx, query)
	if err != nil {
		return nil, err
	}

	records, err := pgx.CollectRows(rows, pgx.RowToStructByName[applicationRecord])
	if err != nil {
		return nil, err
	}

	return toModels(records), nil
}

func (r *ApplicationRepository) GetByID(ctx context.Context, id int64) (model.Application, error) {
	query := `
SELECT id, company, position, vacancy_url, salary_min, salary_max, status, created_at, updated_at
FROM applications
WHERE id = $1;`

	rows, err := r.pool.Query(ctx, query, id)
	if err != nil {
		return model.Application{}, err
	}

	record, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[applicationRecord])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return model.Application{}, model.ErrNotFound
		}
		return model.Application{}, err
	}

	return record.toModel(), nil
}

func (r *ApplicationRepository) Create(ctx context.Context, input model.CreateApplicationInput) (model.Application, error) {
	query := `
INSERT INTO applications (company, position, vacancy_url, salary_min, salary_max, status)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING id, company, position, vacancy_url, salary_min, salary_max, status, created_at, updated_at;`

	rows, err := r.pool.Query(
		ctx,
		query,
		input.Company,
		input.Position,
		input.VacancyURL,
		input.SalaryMin,
		input.SalaryMax,
		string(input.Status),
	)
	if err != nil {
		return model.Application{}, err
	}

	record, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[applicationRecord])
	if err != nil {
		return model.Application{}, err
	}

	return record.toModel(), nil
}

func (r *ApplicationRepository) Update(ctx context.Context, app model.Application) (model.Application, error) {
	query := `
UPDATE applications
SET company = $1, position = $2, vacancy_url = $3, salary_min = $4, salary_max = $5, status = $6, updated_at = NOW()
WHERE id = $7
RETURNING id, company, position, vacancy_url, salary_min, salary_max, status, created_at, updated_at;`

	rows, err := r.pool.Query(
		ctx,
		query,
		app.Company,
		app.Position,
		app.VacancyURL,
		app.SalaryMin,
		app.SalaryMax,
		string(app.Status),
		app.ID,
	)
	if err != nil {
		return model.Application{}, err
	}

	record, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[applicationRecord])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return model.Application{}, model.ErrNotFound
		}
		return model.Application{}, err
	}

	return record.toModel(), nil
}

func (r *ApplicationRepository) Delete(ctx context.Context, id int64) error {
	query := `DELETE FROM applications WHERE id = $1;`

	tag, err := r.pool.Exec(ctx, query, id)
	if err != nil {
		return err
	}

	if tag.RowsAffected() == 0 {
		return model.ErrNotFound
	}

	return nil
}

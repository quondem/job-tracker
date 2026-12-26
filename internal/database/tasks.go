package database

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/quondem/job-tracker/internal/models"
)

type TaskStore struct {
	pool *pgxpool.Pool
}

func NewTaskStore(pool *pgxpool.Pool) *TaskStore {
	return &TaskStore{pool: pool}
}

func (s *TaskStore) GetAll(ctx context.Context) ([]models.Task, error) {
	query := `
SELECT id, title, description, completed, created_at, updated_at
FROM tasks
ORDER BY created_at DESC;`

	rows, err := s.pool.Query(ctx, query)
	if err != nil {
		return nil, err
	}

	return pgx.CollectRows(rows, pgx.RowToStructByName[models.Task])
}

func (s *TaskStore) GetByID(ctx context.Context, id int) (models.Task, error) {
	query := `
SELECT id, title, description, completed, created_at, updated_at
FROM tasks
WHERE id = $1;`

	rows, err := s.pool.Query(ctx, query, id)
	if err != nil {
		return models.Task{}, err
	}

	return pgx.CollectOneRow(rows, pgx.RowToStructByName[models.Task])
}

func (s *TaskStore) Create(ctx context.Context, input models.CreateTaskInput) (*models.Task, error) {
	query := `
INSERT INTO tasks (title, description, completed, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5)
RETURNING id, title, description, completed, created_at, updated_at;`

	now := time.Now()

	rows, err := s.pool.Query(ctx, query, input.Title, input.Description, input.Completed, now, now)
	if err != nil {
		return nil, err
	}

	task, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[models.Task])
	if err != nil {
		return nil, err
	}

	return &task, nil
}

func (s *TaskStore) Update(ctx context.Context, id int, input models.UpdateTaskInput) (*models.Task, error) {
	task, err := s.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if input.Title != nil {
		task.Title = *input.Title
	}

	if input.Description != nil {
		task.Description = *input.Description
	}

	if input.Completed != nil {
		task.Completed = *input.Completed
	}

	task.UpdatedAt = time.Now()

	query := `
UPDATE tasks
SET title = $1, description = $2, completed = $3, updated_at = $4
WHERE id = $5
RETURNING id, title, description, completed, created_at, updated_at;`

	rows, err := s.pool.Query(ctx, query, task.Title, task.Description, task.Completed, task.UpdatedAt, id)
	if err != nil {
		return nil, err
	}

	updatedTask, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[models.Task])
	if err != nil {
		return nil, err
	}

	return &updatedTask, nil
}

func (s *TaskStore) Delete(ctx context.Context, id int) error {
	query := `DELETE FROM tasks WHERE id = $1;`

	tag, err := s.pool.Exec(ctx, query, id)
	if err != nil {
		return err
	}

	if tag.RowsAffected() == 0 {
		return fmt.Errorf("task with id %d not found", id)
	}

	return nil
}

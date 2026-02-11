package store

import (
	"context"
	"fmt"

	"github.com/demo/fiber-app/models"
	"github.com/jackc/pgx/v5/pgxpool"
)

// PostgresStore wraps a pgxpool.Pool for database operations.
type PostgresStore struct {
	Pool *pgxpool.Pool
}

// NewPostgresStore creates a new connection pool and returns a PostgresStore.
func NewPostgresStore(ctx context.Context, databaseURL string) (*PostgresStore, error) {
	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		return nil, fmt.Errorf("unable to create connection pool: %w", err)
	}
	if err := pool.Ping(ctx); err != nil {
		return nil, fmt.Errorf("unable to ping database: %w", err)
	}
	return &PostgresStore{Pool: pool}, nil
}

// ListTasks returns all tasks ordered by creation date descending.
func (s *PostgresStore) ListTasks(ctx context.Context) ([]models.Task, error) {
	rows, err := s.Pool.Query(ctx,
		`SELECT id, title, description, completed, created_by, created_at, updated_at
		 FROM tasks ORDER BY created_at DESC`)
	if err != nil {
		return nil, fmt.Errorf("query tasks: %w", err)
	}
	defer rows.Close()

	var tasks []models.Task
	for rows.Next() {
		var t models.Task
		if err := rows.Scan(&t.ID, &t.Title, &t.Description, &t.Completed, &t.CreatedBy, &t.CreatedAt, &t.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scan task: %w", err)
		}
		tasks = append(tasks, t)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows iteration: %w", err)
	}
	return tasks, nil
}

// GetTask returns a single task by ID.
func (s *PostgresStore) GetTask(ctx context.Context, id int) (*models.Task, error) {
	var t models.Task
	err := s.Pool.QueryRow(ctx,
		`SELECT id, title, description, completed, created_by, created_at, updated_at
		 FROM tasks WHERE id = $1`, id).
		Scan(&t.ID, &t.Title, &t.Description, &t.Completed, &t.CreatedBy, &t.CreatedAt, &t.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("get task %d: %w", id, err)
	}
	return &t, nil
}

// UpdateTask sets the completed status for a task by ID.
func (s *PostgresStore) UpdateTask(ctx context.Context, id int, completed bool) error {
	_, err := s.Pool.Exec(ctx,
		`UPDATE tasks SET completed = $1, updated_at = NOW() WHERE id = $2`, completed, id)
	if err != nil {
		return fmt.Errorf("update task %d: %w", id, err)
	}
	return nil
}

// GetStats returns aggregate task statistics.
func (s *PostgresStore) GetStats(ctx context.Context) (*models.TaskStats, error) {
	var stats models.TaskStats
	err := s.Pool.QueryRow(ctx,
		`SELECT
			COUNT(*) AS total,
			COUNT(*) FILTER (WHERE completed = true) AS completed,
			COUNT(*) FILTER (WHERE completed = false) AS pending
		 FROM tasks`).
		Scan(&stats.Total, &stats.Completed, &stats.Pending)
	if err != nil {
		return nil, fmt.Errorf("get stats: %w", err)
	}
	return &stats, nil
}

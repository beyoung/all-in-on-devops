package models

import "time"

// Task represents a task entity from the database.
type Task struct {
	ID          int       `json:"id"`
	Title       string    `json:"title"`
	Description *string   `json:"description"`
	Completed   bool      `json:"completed"`
	CreatedBy   string    `json:"created_by"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// TaskCreate holds the fields needed to create a new task.
type TaskCreate struct {
	Title       string  `json:"title" validate:"required"`
	Description *string `json:"description"`
}

// TaskStats holds aggregate task statistics.
type TaskStats struct {
	Total     int `json:"total"`
	Completed int `json:"completed"`
	Pending   int `json:"pending"`
}

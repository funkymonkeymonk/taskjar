package repository

import (
	"context"
	"time"

	"taskjar/models"
)

// TaskRepository defines the interface for task persistence operations.
type TaskRepository interface {
	// CreateTask inserts a new task and returns its ID.
	CreateTask(ctx context.Context, task *models.Task) (int64, error)

	// GetTask retrieves a task by its ID.
	GetTask(ctx context.Context, id int64) (*models.Task, error)

	// ListTasks returns all tasks, optionally filtered by completion status.
	ListTasks(ctx context.Context, showCompleted bool) ([]*models.Task, error)

	// UpdateTask updates an existing task.
	UpdateTask(ctx context.Context, task *models.Task) error

	// DeleteTask removes a task by its ID.
	DeleteTask(ctx context.Context, id int64) error

	// MarkTaskComplete sets a task's Completed status to true and updates UpdatedAt.
	MarkTaskComplete(ctx context.Context, id int64, completedAt time.Time) error

	// NextTask returns the next task according to the business logic:
	// - Tasks due today (by date, not time) are prioritized, ordered by creation time.
	// - Then, all other incomplete tasks, ordered by creation time.
	// - Completed tasks are not returned.
	NextTask(ctx context.Context, today time.Time) (*models.Task, error)
}

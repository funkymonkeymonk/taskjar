package repository

import (
	"context"
	"database/sql"
	"time"

	"taskjar/models"
)

// SQLiteTaskRepository implements TaskRepository using SQLite as the backend.
type SQLiteTaskRepository struct {
	db *sql.DB
}

// NewSQLiteTaskRepository creates a new SQLiteTaskRepository with the given *sql.DB.
func NewSQLiteTaskRepository(db *sql.DB) *SQLiteTaskRepository {
	return &SQLiteTaskRepository{db: db}
}

func (r *SQLiteTaskRepository) CreateTask(ctx context.Context, task *models.Task) (int64, error) {
	stmt := `
		INSERT INTO tasks (description, due_date, completed, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?)
	`
	res, err := r.db.ExecContext(
		ctx,
		stmt,
		task.Description,
		task.DueDate,
		task.Completed,
		task.CreatedAt,
		task.UpdatedAt,
	)
	if err != nil {
		return 0, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}
	task.ID = id
	return id, nil
}

func (r *SQLiteTaskRepository) GetTask(ctx context.Context, id int64) (*models.Task, error) {
	stmt := `
		SELECT id, description, due_date, completed, created_at, updated_at
		FROM tasks
		WHERE id = ?
	`
	row := r.db.QueryRowContext(ctx, stmt, id)
	var task models.Task
	var dueDate sql.NullTime
	err := row.Scan(
		&task.ID,
		&task.Description,
		&dueDate,
		&task.Completed,
		&task.CreatedAt,
		&task.UpdatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	if dueDate.Valid {
		task.DueDate = &dueDate.Time
	}
	return &task, nil
}

func (r *SQLiteTaskRepository) ListTasks(ctx context.Context, showCompleted bool) ([]*models.Task, error) {
	var (
		rows *sql.Rows
		err  error
	)
	if showCompleted {
		rows, err = r.db.QueryContext(ctx, `
			SELECT id, description, due_date, completed, created_at, updated_at
			FROM tasks
			ORDER BY created_at ASC
		`)
	} else {
		rows, err = r.db.QueryContext(ctx, `
			SELECT id, description, due_date, completed, created_at, updated_at
			FROM tasks
			WHERE completed = 0
			ORDER BY created_at ASC
		`)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tasks []*models.Task
	for rows.Next() {
		var task models.Task
		var dueDate sql.NullTime
		if err := rows.Scan(
			&task.ID,
			&task.Description,
			&dueDate,
			&task.Completed,
			&task.CreatedAt,
			&task.UpdatedAt,
		); err != nil {
			return nil, err
		}
		if dueDate.Valid {
			task.DueDate = &dueDate.Time
		}
		tasks = append(tasks, &task)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return tasks, nil
}

func (r *SQLiteTaskRepository) UpdateTask(ctx context.Context, task *models.Task) error {
	stmt := `
		UPDATE tasks
		SET description = ?, due_date = ?, completed = ?, updated_at = ?
		WHERE id = ?
	`
	_, err := r.db.ExecContext(
		ctx,
		stmt,
		task.Description,
		task.DueDate,
		task.Completed,
		task.UpdatedAt,
		task.ID,
	)
	return err
}

func (r *SQLiteTaskRepository) DeleteTask(ctx context.Context, id int64) error {
	stmt := `
		DELETE FROM tasks
		WHERE id = ?
	`
	_, err := r.db.ExecContext(ctx, stmt, id)
	return err
}

func (r *SQLiteTaskRepository) MarkTaskComplete(ctx context.Context, id int64, completedAt time.Time) error {
	stmt := `
		UPDATE tasks
		SET completed = 1, updated_at = ?
		WHERE id = ?
	`
	_, err := r.db.ExecContext(ctx, stmt, completedAt, id)
	return err
}

func (r *SQLiteTaskRepository) NextTask(ctx context.Context, today time.Time) (*models.Task, error) {
	// Find the next incomplete task, prioritizing those due today (by date, not time), then by oldest created_at.
	stmt := `
		SELECT id, description, due_date, completed, created_at, updated_at
		FROM tasks
		WHERE completed = 0
		ORDER BY
			CASE
				WHEN due_date IS NOT NULL AND DATE(due_date) = DATE(?) THEN 0
				ELSE 1
			END,
			created_at ASC
		LIMIT 1
	`
	row := r.db.QueryRowContext(ctx, stmt, today.Format("2006-01-02"))
	var task models.Task
	var dueDate sql.NullTime
	err := row.Scan(
		&task.ID,
		&task.Description,
		&dueDate,
		&task.Completed,
		&task.CreatedAt,
		&task.UpdatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	if dueDate.Valid {
		task.DueDate = &dueDate.Time
	}
	return &task, nil
}

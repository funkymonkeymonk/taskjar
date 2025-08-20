package repository

import (
	"context"
	"testing"
	"time"

	"taskjar/models"
)

// mockTaskRepository is a mock implementation of TaskRepository for testing interface compliance.
type mockTaskRepository struct{}

func (m *mockTaskRepository) CreateTask(ctx context.Context, task *models.Task) (int64, error) {
	return 1, nil
}
func (m *mockTaskRepository) GetTask(ctx context.Context, id int64) (*models.Task, error) {
	return &models.Task{ID: id, Description: "Test", CreatedAt: time.Now()}, nil
}
func (m *mockTaskRepository) ListTasks(ctx context.Context, showCompleted bool) ([]*models.Task, error) {
	return []*models.Task{
		{ID: 1, Description: "Test", CreatedAt: time.Now()},
	}, nil
}
func (m *mockTaskRepository) UpdateTask(ctx context.Context, task *models.Task) error {
	return nil
}
func (m *mockTaskRepository) DeleteTask(ctx context.Context, id int64) error {
	return nil
}
func (m *mockTaskRepository) MarkTaskComplete(ctx context.Context, id int64, completedAt time.Time) error {
	return nil
}
func (m *mockTaskRepository) NextTask(ctx context.Context, today time.Time) (*models.Task, error) {
	return &models.Task{ID: 1, Description: "Test", CreatedAt: time.Now()}, nil
}

func TestTaskRepositoryInterface(t *testing.T) {
	var repo TaskRepository = &mockTaskRepository{}

	ctx := context.Background()
	now := time.Now()

	// Test CreateTask
	task := &models.Task{Description: "Test", CreatedAt: now}
	id, err := repo.CreateTask(ctx, task)
	if err != nil {
		t.Fatalf("CreateTask failed: %v", err)
	}
	if id == 0 {
		t.Error("CreateTask returned invalid ID")
	}

	// Test GetTask
	got, err := repo.GetTask(ctx, id)
	if err != nil {
		t.Fatalf("GetTask failed: %v", err)
	}
	if got == nil || got.ID != id {
		t.Error("GetTask returned wrong task")
	}

	// Test ListTasks
	tasks, err := repo.ListTasks(ctx, false)
	if err != nil {
		t.Fatalf("ListTasks failed: %v", err)
	}
	if len(tasks) == 0 {
		t.Error("ListTasks returned no tasks")
	}

	// Test UpdateTask
	err = repo.UpdateTask(ctx, got)
	if err != nil {
		t.Fatalf("UpdateTask failed: %v", err)
	}

	// Test DeleteTask
	err = repo.DeleteTask(ctx, id)
	if err != nil {
		t.Fatalf("DeleteTask failed: %v", err)
	}

	// Test MarkTaskComplete
	err = repo.MarkTaskComplete(ctx, id, now)
	if err != nil {
		t.Fatalf("MarkTaskComplete failed: %v", err)
	}

	// Test NextTask
	next, err := repo.NextTask(ctx, now)
	if err != nil {
		t.Fatalf("NextTask failed: %v", err)
	}
	if next == nil {
		t.Error("NextTask returned nil")
	}
}

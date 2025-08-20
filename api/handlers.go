package api

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"taskjar/models"
	"taskjar/repository"

	"github.com/go-chi/chi/v5"
)

// APIHandler holds dependencies for HTTP handlers.
type APIHandler struct {
	Repo repository.TaskRepository
}

// RegisterRoutes registers all API routes to the router.
func (h *APIHandler) RegisterRoutes(r chi.Router) {
	r.Route("/tasks", func(r chi.Router) {
		r.Post("/", h.CreateTask)
		r.Get("/", h.ListTasks)
		r.Get("/next", h.GetNextTask)
		r.Route("/{taskID}", func(r chi.Router) {
			r.Get("/", h.GetTask)
			r.Put("/", h.UpdateTask)
			r.Delete("/", h.DeleteTask)
			r.Post("/complete", h.MarkTaskComplete)
		})
	})
}

// CreateTask handles POST /tasks
func (h *APIHandler) CreateTask(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Description string     `json:"description"`
		DueDate     *time.Time `json:"due_date,omitempty"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}
	now := time.Now()
	task := &models.Task{
		Description: req.Description,
		DueDate:     req.DueDate,
		Completed:   false,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	id, err := h.Repo.CreateTask(r.Context(), task)
	if err != nil {
		http.Error(w, "failed to create task", http.StatusInternalServerError)
		return
	}
	task.ID = id
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(task)
}

// ListTasks handles GET /tasks
func (h *APIHandler) ListTasks(w http.ResponseWriter, r *http.Request) {
	showCompleted := r.URL.Query().Get("completed") == "true"
	tasks, err := h.Repo.ListTasks(r.Context(), showCompleted)
	if err != nil {
		http.Error(w, "failed to list tasks", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(tasks)
}

// GetTask handles GET /tasks/{taskID}
func (h *APIHandler) GetTask(w http.ResponseWriter, r *http.Request) {
	taskID, err := strconv.ParseInt(chi.URLParam(r, "taskID"), 10, 64)
	if err != nil {
		http.Error(w, "invalid task id", http.StatusBadRequest)
		return
	}
	task, err := h.Repo.GetTask(r.Context(), taskID)
	if err != nil {
		http.Error(w, "failed to get task", http.StatusInternalServerError)
		return
	}
	if task == nil {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(task)
}

// UpdateTask handles PUT /tasks/{taskID}
func (h *APIHandler) UpdateTask(w http.ResponseWriter, r *http.Request) {
	taskID, err := strconv.ParseInt(chi.URLParam(r, "taskID"), 10, 64)
	if err != nil {
		http.Error(w, "invalid task id", http.StatusBadRequest)
		return
	}
	var req struct {
		Description string     `json:"description"`
		DueDate     *time.Time `json:"due_date,omitempty"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}
	task, err := h.Repo.GetTask(r.Context(), taskID)
	if err != nil {
		http.Error(w, "failed to get task", http.StatusInternalServerError)
		return
	}
	if task == nil {
		http.NotFound(w, r)
		return
	}
	task.Description = req.Description
	task.DueDate = req.DueDate
	task.UpdatedAt = time.Now()
	if err := h.Repo.UpdateTask(r.Context(), task); err != nil {
		http.Error(w, "failed to update task", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(task)
}

// DeleteTask handles DELETE /tasks/{taskID}
func (h *APIHandler) DeleteTask(w http.ResponseWriter, r *http.Request) {
	taskID, err := strconv.ParseInt(chi.URLParam(r, "taskID"), 10, 64)
	if err != nil {
		http.Error(w, "invalid task id", http.StatusBadRequest)
		return
	}
	if err := h.Repo.DeleteTask(r.Context(), taskID); err != nil {
		http.Error(w, "failed to delete task", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// MarkTaskComplete handles POST /tasks/{taskID}/complete
func (h *APIHandler) MarkTaskComplete(w http.ResponseWriter, r *http.Request) {
	taskID, err := strconv.ParseInt(chi.URLParam(r, "taskID"), 10, 64)
	if err != nil {
		http.Error(w, "invalid task id", http.StatusBadRequest)
		return
	}
	now := time.Now()
	if err := h.Repo.MarkTaskComplete(r.Context(), taskID, now); err != nil {
		http.Error(w, "failed to mark task complete", http.StatusInternalServerError)
		return
	}
	task, err := h.Repo.GetTask(r.Context(), taskID)
	if err != nil {
		http.Error(w, "failed to get updated task", http.StatusInternalServerError)
		return
	}
	if task == nil {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(task)
}

// GetNextTask handles GET /tasks/next
func (h *APIHandler) GetNextTask(w http.ResponseWriter, r *http.Request) {
	now := time.Now()
	task, err := h.Repo.NextTask(r.Context(), now)
	if err != nil {
		http.Error(w, "failed to get next task", http.StatusInternalServerError)
		return
	}
	if task == nil {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(task)
}

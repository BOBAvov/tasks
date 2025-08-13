package http

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"

	"tasks/internal/domain"
	"tasks/internal/service"
)

type TaskService interface {
	CreateTask(ctx context.Context, in domain.CreateTaskInput) (domain.Task, error)
	GetTaskByID(ctx context.Context, id int64) (domain.Task, error)
	ListTasks(ctx context.Context, status string) ([]domain.Task, error)
}

type Logger interface {
	Info(msg string, fields map[string]any)
	Error(msg string, fields map[string]any)
}

type Handler struct {
	svc    TaskService
	logger Logger
}

func NewHandler(svc TaskService, logger Logger) *Handler {
	return &Handler{svc: svc, logger: logger}
}

func (h *Handler) Routes() http.Handler {
	mux := http.NewServeMux()
	// /tasks -> GET(list), POST(create)
	mux.HandleFunc("/tasks", h.tasksRoot)
	// /tasks/{id} -> GET
	mux.HandleFunc("/tasks/", h.taskByID)
	return mux
}

func (h *Handler) tasksRoot(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		h.getTasks(w, r)
	case http.MethodPost:
		h.createTask(w, r)
	default:
		w.Header().Set("Allow", "GET, POST")
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func (h *Handler) taskByID(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", "GET")
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	// Path: /tasks/{id}
	idStr := strings.TrimPrefix(r.URL.Path, "/tasks/")
	if idStr == "" || strings.Contains(idStr, "/") {
		http.NotFound(w, r)
		return
	}
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil || id <= 0 {
		writeError(w, http.StatusBadRequest, "invalid task id")
		return
	}
	task, err := h.svc.GetTaskByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, service.ErrNotFound) {
			writeError(w, http.StatusNotFound, "task not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	writeJSON(w, http.StatusOK, task)
}

type createTaskRequest struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	Status      string `json:"status"` // optional: todo|in_progress|done
}

func (h *Handler) createTask(w http.ResponseWriter, r *http.Request) {
	defer func(Body io.ReadCloser) {
		err := Body.Close()
		if err != nil {
			return
		}
	}(r.Body)

	var req createTaskRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json")
		return
	}

	in := domain.CreateTaskInput{
		Title:       req.Title,
		Description: req.Description,
		Status:      domain.TaskStatus(req.Status),
	}
	task, err := h.svc.CreateTask(r.Context(), in)
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrInvalidTitle):
			writeError(w, http.StatusBadRequest, err.Error())
			return
		case errors.Is(err, domain.ErrInvalidStatus):
			writeError(w, http.StatusBadRequest, fmt.Sprintf("status must be one of: %q, %q, %q", domain.StatusTodo, domain.StatusInProgress, domain.StatusDone))
			return
		default:
			writeError(w, http.StatusInternalServerError, "internal error")
			return
		}
	}

	w.Header().Set("Location", fmt.Sprintf("/tasks/%d", task.ID))
	writeJSON(w, http.StatusCreated, task)
}

func (h *Handler) getTasks(w http.ResponseWriter, r *http.Request) {
	status := r.URL.Query().Get("status")
	tasks, err := h.svc.ListTasks(r.Context(), status)
	if err != nil {
		if errors.Is(err, domain.ErrInvalidStatus) {
			writeError(w, http.StatusBadRequest, fmt.Sprintf("status must be one of: %q, %q, %q", domain.StatusTodo, domain.StatusInProgress, domain.StatusDone))
			return
		}
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"data":   tasks,
		"count":  len(tasks),
		"status": status,
	})
}

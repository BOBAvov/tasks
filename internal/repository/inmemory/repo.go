package inmemory

import (
	"sync"
	"sync/atomic"
	"time"

	"tasks/internal/domain"
)

type TaskRepository struct {
	mu    sync.RWMutex
	idSeq int64
	data  map[int64]domain.Task
}

func NewTaskRepository() *TaskRepository {
	return &TaskRepository{
		data: make(map[int64]domain.Task, 128),
	}
}

func (r *TaskRepository) Create(in domain.CreateTaskInput) (domain.Task, error) {
	now := time.Now().UTC()
	id := atomic.AddInt64(&r.idSeq, 1)

	task := domain.Task{
		ID:          id,
		Title:       in.Title,
		Description: in.Description,
		Status:      in.Status,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	r.mu.Lock()
	r.data[id] = task
	r.mu.Unlock()

	return task, nil
}

func (r *TaskRepository) GetByID(id int64) (domain.Task, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	t, ok := r.data[id]
	return t, ok
}

func (r *TaskRepository) List(status string) []domain.Task {
	r.mu.RLock()
	defer r.mu.RUnlock()

	out := make([]domain.Task, 0, len(r.data))
	if status == "" {
		for _, t := range r.data {
			out = append(out, t)
		}
		return out
	}

	for _, t := range r.data {
		if string(t.Status) == status {
			out = append(out, t)
		}
	}
	return out
}

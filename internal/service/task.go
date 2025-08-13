package service

import (
	"context"
	"errors"

	"tasks/internal/domain"
)

var (
	ErrNotFound = errors.New("task not found")
)

type TaskRepository interface {
	Create(in domain.CreateTaskInput) (domain.Task, error)
	GetByID(id int64) (domain.Task, bool)
	List(status string) []domain.Task
}

type Logger interface {
	Info(msg string, fields map[string]any)
	Error(msg string, fields map[string]any)
}

type TaskService struct {
	repo   TaskRepository
	logger Logger
}

func NewTaskService(repo TaskRepository, logger Logger) *TaskService {
	return &TaskService{repo: repo, logger: logger}
}

func (s *TaskService) CreateTask(ctx context.Context, in domain.CreateTaskInput) (domain.Task, error) {
	if err := in.NormalizeAndValidate(); err != nil {
		s.logger.Error("task_create_validation_failed", map[string]any{"error": err.Error()})
		return domain.Task{}, err
	}

	t, err := s.repo.Create(in)
	if err != nil {
		s.logger.Error("task_create_failed", map[string]any{"error": err.Error()})
		return domain.Task{}, err
	}

	s.logger.Info("task_created", map[string]any{"task_id": t.ID, "status": t.Status})
	return t, nil
}

func (s *TaskService) GetTaskByID(ctx context.Context, id int64) (domain.Task, error) {
	t, ok := s.repo.GetByID(id)
	if !ok {
		s.logger.Info("task_not_found", map[string]any{"task_id": id})
		return domain.Task{}, ErrNotFound
	}

	s.logger.Info("task_fetched", map[string]any{"task_id": id})
	return t, nil
}

func (s *TaskService) ListTasks(ctx context.Context, status string) ([]domain.Task, error) {
	if status != "" && !domain.IsValidStatus(status) {
		return nil, domain.ErrInvalidStatus
	}
	tasks := s.repo.List(status)
	s.logger.Info("tasks_listed", map[string]any{"count": len(tasks), "status": status})
	return tasks, nil
}

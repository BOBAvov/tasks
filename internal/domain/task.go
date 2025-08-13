package domain

import (
	"errors"
	"strings"
	"time"
)

type TaskStatus string

const (
	StatusTodo       TaskStatus = "todo"
	StatusInProgress TaskStatus = "in_progress"
	StatusDone       TaskStatus = "done"
)

func IsValidStatus(s string) bool {
	switch TaskStatus(s) {
	case StatusTodo, StatusInProgress, StatusDone:
		return true
	default:
		return false
	}
}

type Task struct {
	ID          int64      `json:"id"`
	Title       string     `json:"title"`
	Description string     `json:"description,omitempty"`
	Status      TaskStatus `json:"status"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

type CreateTaskInput struct {
	Title       string
	Description string
	Status      TaskStatus
}

var (
	ErrInvalidTitle  = errors.New("title must be non-empty and <= 200 chars")
	ErrInvalidStatus = errors.New("invalid status")
)

func (in *CreateTaskInput) NormalizeAndValidate() error {
	in.Title = strings.TrimSpace(in.Title)
	if in.Title == "" || len(in.Title) > 200 {
		return ErrInvalidTitle
	}
	if in.Status == "" {
		in.Status = StatusTodo
	}
	if !IsValidStatus(string(in.Status)) {
		return ErrInvalidStatus
	}
	return nil
}

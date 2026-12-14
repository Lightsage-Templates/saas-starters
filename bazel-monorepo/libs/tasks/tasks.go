// Package tasks holds Tasklane's task model and status rules.
package tasks

import (
	"errors"
	"time"
)

type Status string

const (
	Todo       Status = "todo"
	InProgress Status = "in_progress"
	Done       Status = "done"
)

type Task struct {
	ID        string
	ProjectID string
	Title     string
	Status    Status
	Due       *time.Time
}

var ErrBadTransition = errors.New("tasks: status change not allowed")

// Move changes a task's status, rejecting moves out of Done.
func (t *Task) Move(to Status) error {
	if t.Status == Done && to != Done {
		return ErrBadTransition
	}
	t.Status = to
	return nil
}

// Overdue reports whether an unfinished task is past its due date.
func (t Task) Overdue(now time.Time) bool {
	return t.Status != Done && t.Due != nil && now.After(*t.Due)
}

package tasks

import (
	"testing"
	"time"
)

func TestMoveOutOfDone(t *testing.T) {
	task := Task{Status: Done}
	if err := task.Move(Todo); err != ErrBadTransition {
		t.Fatalf("got %v, want ErrBadTransition", err)
	}
}

func TestOverdue(t *testing.T) {
	due := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	task := Task{Status: InProgress, Due: &due}
	if !task.Overdue(due.Add(time.Hour)) {
		t.Fatal("want overdue")
	}
}

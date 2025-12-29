package queue

import (
	"context"
	"errors"
)

var (
	ErrQueueEmpty = errors.New("queue is empty")
	ErrQueueFull  = errors.New("queue is full")
	ErrNotFound   = errors.New("task not found")
)

type Queue interface {
	// Enqueue adds the task to the queue.
	Enqueue(task *Task) error

	// Dequeue removes the task from the queue.
	Dequeue(ctx context.Context) (*Task, error)

	// Get retrieves a task by its ID from the queue without removing it.
	Get(id string) (*Task, error)

	// Update updates a task's status and details.
	Update(task *Task) error

	// List returns all the tasks in the queue.
	List() ([]*Task, error)

	// Size returns the number of tasks in the queue.
	Size() int
}

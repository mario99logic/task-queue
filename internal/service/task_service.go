package service

import (
	"time"

	"github/mario99logic/task-queue/internal/queue"

	"github.com/google/uuid"
)

type TaskService struct {
	queue queue.Queue
}

// TaskService handles business logic for tasks.
func NewTaskService(q queue.Queue) *TaskService {
	return &TaskService{queue: q}
}

type CreateTaskInput struct {
	Type       string
	Payload    []byte
	MaxRetries int
}

// CreateTask creates a enqueue a new task.
func (s *TaskService) CreateTask(input CreateTaskInput) (*queue.Task, error) {
	// Business validation.
	if input.Type == "" {
		return nil, queue.ErrInvalidTaskType
	}

	// Set defaults.
	if input.MaxRetries == 0 {
		input.MaxRetries = 3
	}

	// Create task.
	task := &queue.Task{
		ID:         uuid.NewString(),
		Type:       input.Type,
		Payload:    input.Payload,
		Status:     queue.StatusPending,
		CreatedAt:  time.Now(),
		MaxRetries: input.MaxRetries,
	}

	if err := s.queue.Enqueue(task); err != nil {
		return nil, err
	}

	return task, nil
}

// GetTask retrieves a task by ID
func (s *TaskService) GetTask(id string) (*queue.Task, error) {
	task, err := s.queue.Get(id)
	if err != nil {
		if err == queue.ErrNotFound {
			return nil, queue.ErrTaskNotFound
		}
		return nil, err
	}

	return task, nil
}

// ListTasks returns all tasks
func (s *TaskService) ListTasks() ([]*queue.Task, error) {
	return s.queue.List()
}

type TaskStats struct {
	Total     int `json:"total"`
	Pending   int `json:"pending"`
	Running   int `json:"running"`
	Completed int `json:"completed"`
	Failed    int `json:"failed"`
}

func (s *TaskService) GetStats() (*TaskStats, error) {
	tasks, err := s.queue.List()
	if err != nil {
		return nil, err
	}

	stats := &TaskStats{
		Total:   len(tasks),
		Pending: s.queue.Size(),
	}

	for _, task := range tasks {
		switch task.Status {
		case queue.StatusRunning:
			stats.Running++
		case queue.StatusCompleted:
			stats.Completed++
		case queue.StatusFailed:
			stats.Failed++
		}
	}

	return stats, nil
}

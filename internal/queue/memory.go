package queue

import (
	"context"
	"sync"
)

type MemoryQueue struct {
	mu       sync.RWMutex
	tasks    chan *Task
	store    map[string]*Task
	capacity int
}

func NewMemoryQueue(capacity int) *MemoryQueue {
	return &MemoryQueue{
		tasks:    make(chan *Task, capacity),
		store:    make(map[string]*Task),
		capacity: capacity,
	}
}

func (q *MemoryQueue) Enqueue(task *Task) error {
	q.mu.Lock()
	defer q.mu.Unlock()

	if len(q.tasks) >= q.capacity {
		return ErrQueueFull
	}

	q.store[task.ID] = task

	q.tasks <- task

	return nil
}

func (q *MemoryQueue) Dequeue(ctx context.Context) (*Task, error) {
	select {
	case task := <-q.tasks:
		return task, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

func (q *MemoryQueue) Get(id string) (*Task, error) {
	q.mu.RLock()
	defer q.mu.RUnlock()

	task, exists := q.store[id]
	if !exists {
		return nil, ErrNotFound
	}

	return task, nil
}

func (q *MemoryQueue) Update(task *Task) error {
	q.mu.Lock()
	defer q.mu.Unlock()

	if _, exists := q.store[task.ID]; !exists {
		return ErrNotFound
	}

	q.store[task.ID] = task
	return nil
}

func (q *MemoryQueue) List() ([]*Task, error) {
	q.mu.RLock()
	defer q.mu.RUnlock()

	tasks := make([]*Task, 0, len(q.store))
	for _, task := range q.store {
		tasks = append(tasks, task)
	}

	return tasks, nil
}

func (q *MemoryQueue) Size() int {
	return len(q.tasks)
}

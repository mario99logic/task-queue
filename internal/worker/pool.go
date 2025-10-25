package worker

import "github.com/mario99logic/task-queue/internal/queue"

type WorkerPool struct {
	queue    queue.Queue
	registry *handlerRegistry
}

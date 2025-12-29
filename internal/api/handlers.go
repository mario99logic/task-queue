package api

import "github/mario99logic/task-queue/internal/queue"

type API struct {
	queue queue.Queue
}

// API constructor.
func NewAPI(q queue.Queue) *API {
	return &API{queue: q}
}

type CreateTaskRequest struct{
	
}

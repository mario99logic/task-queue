package worker

import (
	"context"
	"encoding/json"
)

type TaskHnadler func(ctx context.Context, payload json.RawMessage) (string, error)

type handlerRegistry struct {
	handlers map[string]TaskHnadler
}

func NewHandlerRegistry() *handlerRegistry {
	return &handlerRegistry{
		handlers: make(map[string]TaskHnadler),
	}
}

func (r *handlerRegistry) Register(taskType string, handler TaskHnadler) {
	r.handlers[taskType] = handler
}

func (r *handlerRegistry) Get(taskType string) (TaskHnadler, bool) {
	handler, exists := r.handlers[taskType]
	return handler, exists
}

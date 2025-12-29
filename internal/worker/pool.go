package worker

import (
	"context"
	"fmt"
	"log"
	"sync"
	"time"

	"github/mario99logic/task-queue/internal/queue"
)

type WorkerPool struct {
	queue       queue.Queue
	registry    *handlerRegistry
	workerCount int
	wg          sync.WaitGroup
	ctx         context.Context
	cancel      context.CancelFunc
}

func NewWorkerPool(q queue.Queue, workerCount int) *WorkerPool {
	ctx, cancel := context.WithCancel(context.Background())

	return &WorkerPool{
		queue:       q,
		registry:    NewHandlerRegistry(),
		workerCount: workerCount,
		ctx:         ctx,
		cancel:      cancel,
	}
}

func (p *WorkerPool) RegisterHandler(taskType string, handler TaskHnadler) {
	p.registry.Register(taskType, handler)
}

func (p *WorkerPool) Start() {
	log.Printf("Starting worker pool with %d workers", p.workerCount)

	for i := 0; i < p.workerCount; i++ {
		p.wg.Add(1)
		go p.worker(i)
	}
}

func (p *WorkerPool) Stop() {
	log.Println("Stopping worker pool...")
	p.cancel()
	p.wg.Wait()
	log.Println("Worker pool stopped")
}

func (p *WorkerPool) worker(id int) { // TODO: understand the func better
	defer p.wg.Done()

	log.Printf("Worker %d started", id)

	for {
		select {
		case <-p.ctx.Done():
			log.Printf("Worker %d stopping", id)
			return

		default:
			ctx, cancel := context.WithTimeout(p.ctx, 5*time.Second)
			task, err := p.queue.Dequeue(ctx)
			cancel()

			if err != nil {
				if err == context.DeadlineExceeded {
					// No tasks available, continue loop.
					continue
				}

				if err == context.Canceled {
					return
				}
				log.Printf("Worker %d: Error dequeuing task: %v", id, err)
				continue
			}

			p.processTask(id, task)
		}
	}
}

func (p *WorkerPool) processTask(workerID int, task *queue.Task) {
	log.Printf("Worker %d: Processing task %s (type: %s)", workerID, task.ID, task.Type)

	// Update task status to running.
	now := time.Now()
	task.Status = queue.StatusRunning
	task.StartedAt = &now
	p.queue.Update(task)

	// Get handler for this task type.
	handler, exists := p.registry.Get(task.Type)
	if !exists {
		errorMsg := fmt.Sprintf("no handler registered for task type: %s", task.Type)
		log.Print(errorMsg)
		p.failTask(task, errorMsg)
		return
	}

	// Execute handler with timeout.
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	result, err := handler(ctx, task.Payload)

	completedAt := time.Now()
	task.CompletedAt = &completedAt

	if err != nil {
		log.Printf("task %s failed: %s", task.ID, err.Error())
		p.failTask(task, err.Error())
		return
	}

	// Update task as completed.
	task.Status = queue.StatusCompleted
	task.Result = result
	p.queue.Update(task)

	log.Printf("Worker %d: Task %s completed", workerID, task.ID)
}

func (p *WorkerPool) failTask(task *queue.Task, errorMsg string) {
	task.Status = queue.StatusFailed
	task.Error = errorMsg
	p.queue.Update(task)

	log.Printf("Task %s failed: %s", task.ID, errorMsg)
}

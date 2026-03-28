package worker

import (
	"context"
	"log"
	"sync"
	"time"

	"github.com/muhammedfazall/GoTaskQ/internal/broker"
	"github.com/muhammedfazall/GoTaskQ/internal/job"
)

type HandlerFunc func(ctx context.Context, j *job.Job) error

type Pool struct {
	broker     *broker.Broker
	repo       *job.Repository
	handlers   map[string]HandlerFunc
	numWorkers int
	wg         sync.WaitGroup
}

func NewPool(b *broker.Broker, repo *job.Repository, numWorkers int) *Pool {
	return &Pool{
		broker:     b,
		repo:       repo,
		handlers:   make(map[string]HandlerFunc),
		numWorkers: numWorkers,
	}
}

func (p *Pool) Register(jobType string, fn HandlerFunc) {
	p.handlers[jobType] = fn
}

func (p *Pool) Start(ctx context.Context) {
	log.Printf("started %d workers\n", p.numWorkers)
	for i := 0; i < p.numWorkers; i++ {
		p.wg.Add(1)
		go p.runWorker(ctx, i)
	}
}

func (p *Pool) Wait() {
	p.wg.Wait()
}

func (p *Pool) runWorker(ctx context.Context, id int) {
	defer p.wg.Done()
	log.Printf("worker %d starter\n", id)

	for {
		select {
		case <-ctx.Done():
			log.Printf("worker %d stopping", id)
			return
		default:
			p.processNext(ctx, id)
		}

	}
}

func (p *Pool) processNext(ctx context.Context, workerID int) {
	msg, err := p.broker.Pop(ctx)
	if err != nil {
		log.Printf("worker %d: failed to pop job: %v\n", workerID, err)
		time.Sleep(time.Second)
		return
	}

	// Queue is empty - wait before polling again
	if msg == nil {
		time.Sleep(500 * time.Millisecond)
		return
	}

	log.Printf("worker %d: picked up job %s (type: %s)\n", workerID, msg.ID, msg.Type)

	// Fetch full job from Postgres
	j, err := p.repo.GetByID(ctx, msg.ID)
	if err != nil {
		log.Printf("worker %d: job %s not found in db: %v\n", workerID, msg.ID, err)
		return
	}

	// Mark as running
	if err := p.repo.UpdateStatus(ctx, j.ID, job.StatusRunning, nil); err != nil {
		log.Printf("worker %d: failed to mark job running: %v\n", workerID, err)
		return
	}

	// Find the handler
	fn, ok := p.handlers[j.Type]
	if !ok {
		errMsg := "no handler registered for job type: " + j.Type
		log.Printf("worker %d: %s\n", workerID, errMsg)
		p.repo.UpdateStatus(ctx, j.ID, job.StatusFailed, &errMsg)
		return
	}

	// execute handler
	if err := fn(ctx, j); err != nil {
		errMsg := err.Error()
		log.Printf("worker %d: job %s failed: %v\n", workerID, j.ID, err)

		if j.Retries+1 >= j.MaxRetries {
			p.repo.UpdateStatus(ctx, j.ID, job.StatusDead, &errMsg)
		} else {
			//re queue
			j.Retries++
			p.repo.UpdateStatus(ctx, j.ID, job.StatusPending, &errMsg)
			p.broker.Push(ctx, broker.JobMessage{
				ID:       j.ID,
				Type:     j.Type,
				Priority: j.Priority,
			})
		}
		return
	}

	//success
	p.repo.UpdateStatus(ctx, j.ID, job.StatusCompleted, nil)
	log.Printf("worker %d: job %s completed\n", workerID, j.ID)
}

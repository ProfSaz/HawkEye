package fetcher

import (
	"context"
	"sync"
)

// WorkerPool manages a pool of workers for concurrent balance fetching
type WorkerPool struct {
	maxWorkers int
	jobQueue   chan FetchJob
	results    chan FetchResult
	wg         sync.WaitGroup
	ctx        context.Context
	cancel     context.CancelFunc
}

// NewWorkerPool creates a new worker pool
func NewWorkerPool(maxWorkers, queueSize int) *WorkerPool {
	ctx, cancel := context.WithCancel(context.Background())

	return &WorkerPool{
		maxWorkers: maxWorkers,
		jobQueue:   make(chan FetchJob, queueSize),
		results:    make(chan FetchResult, queueSize),
		ctx:        ctx,
		cancel:     cancel,
	}
}

// Start starts the worker pool
func (wp *WorkerPool) Start(fetcher func(context.Context, FetchJob) FetchResult) {
	for i := 0; i < wp.maxWorkers; i++ {
		wp.wg.Add(1)
		go wp.worker(fetcher)
	}
}

// worker is the worker goroutine
func (wp *WorkerPool) worker(fetcher func(context.Context, FetchJob) FetchResult) {
	defer wp.wg.Done()

	for {
		select {
		case <-wp.ctx.Done():
			return
		case job, ok := <-wp.jobQueue:
			if !ok {
				return
			}

			// Execute the job
			result := fetcher(wp.ctx, job)

			// Send result
			select {
			case wp.results <- result:
			case <-wp.ctx.Done():
				return
			}
		}
	}
}

// Submit submits a job to the worker pool
func (wp *WorkerPool) Submit(job FetchJob) {
	select {
	case wp.jobQueue <- job:
	case <-wp.ctx.Done():
	}
}

// Results returns the results channel
func (wp *WorkerPool) Results() <-chan FetchResult {
	return wp.results
}

// Close closes the worker pool and waits for all workers to finish
func (wp *WorkerPool) Close() {
	close(wp.jobQueue)
	wp.wg.Wait()
	close(wp.results)
}

// Stop stops the worker pool immediately
func (wp *WorkerPool) Stop() {
	wp.cancel()
	wp.wg.Wait()
}

// QueueSize returns the current size of the job queue
func (wp *WorkerPool) QueueSize() int {
	return len(wp.jobQueue)
}

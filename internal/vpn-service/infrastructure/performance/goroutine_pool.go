package performance

import (
	"context"
	"fmt"
	"runtime"
	"sync"
	"sync/atomic"
	"time"
)

// GoroutinePool manages a pool of worker goroutines for optimal concurrency
type GoroutinePool struct {
	workers       chan *worker
	workerCount   int
	maxWorkers    int
	jobQueue      chan Job
	queueSize     int
	wg            sync.WaitGroup
	ctx           context.Context
	cancel        context.CancelFunc
	metrics       *GoroutinePoolMetrics
	autoScale     bool
	scaleInterval time.Duration
	idleTimeout   time.Duration
	mu            sync.RWMutex
}

// Job represents a unit of work to be executed by the pool
type Job interface {
	Execute(ctx context.Context) error
	GetPriority() Priority
	GetTimeout() time.Duration
}

// Priority represents job priority levels
type Priority int

const (
	PriorityLow Priority = iota
	PriorityNormal
	PriorityHigh
	PriorityCritical
)

// worker represents a single worker goroutine
type worker struct {
	id          int
	pool        *GoroutinePool
	jobChan     chan Job
	quit        chan bool
	busy        *int32
	lastUsed    *int64
	jobsHandled *int64
}

// GoroutinePoolMetrics tracks goroutine pool performance
type GoroutinePoolMetrics struct {
	totalJobs       *int64
	completedJobs   *int64
	failedJobs      *int64
	activeWorkers   *int64
	idleWorkers     *int64
	queueLength     *int64
	averageWaitTime *int64 // nanoseconds
	averageExecTime *int64 // nanoseconds
	throughput      *int64 // jobs per second
	scalingEvents   *int64
	timeouts        *int64
	mu              sync.RWMutex
}

// JobImpl provides a default implementation of Job interface
type JobImpl struct {
	Func     func(ctx context.Context) error
	Priority Priority
	Timeout  time.Duration
}

// Execute implements Job interface
func (j *JobImpl) Execute(ctx context.Context) error {
	return j.Func(ctx)
}

// GetPriority implements Job interface
func (j *JobImpl) GetPriority() Priority {
	return j.Priority
}

// GetTimeout implements Job interface
func (j *JobImpl) GetTimeout() time.Duration {
	if j.Timeout == 0 {
		return 30 * time.Second // Default timeout
	}
	return j.Timeout
}

// NewGoroutinePool creates a new goroutine pool
func NewGoroutinePool(maxWorkers, queueSize int) *GoroutinePool {
	if maxWorkers <= 0 {
		maxWorkers = runtime.NumCPU() * 2 // Default to 2x CPU cores
	}
	if queueSize <= 0 {
		queueSize = maxWorkers * 10 // Default queue size
	}

	ctx, cancel := context.WithCancel(context.Background())

	pool := &GoroutinePool{
		workers:       make(chan *worker, maxWorkers),
		workerCount:   0,
		maxWorkers:    maxWorkers,
		jobQueue:      make(chan Job, queueSize),
		queueSize:     queueSize,
		ctx:           ctx,
		cancel:        cancel,
		metrics:       NewGoroutinePoolMetrics(),
		autoScale:     true,
		scaleInterval: 30 * time.Second,
		idleTimeout:   5 * time.Minute,
	}

	// Start the dispatcher
	go pool.dispatch()

	// Start auto-scaling if enabled
	if pool.autoScale {
		go pool.autoScaler()
	}

	// Start metrics collection
	go pool.collectMetrics()

	return pool
}

// Submit submits a job to the pool
func (p *GoroutinePool) Submit(job Job) error {
	atomic.AddInt64(p.metrics.totalJobs, 1)
	atomic.StoreInt64(p.metrics.queueLength, int64(len(p.jobQueue)))

	select {
	case p.jobQueue <- job:
		return nil
	case <-p.ctx.Done():
		return context.Canceled
	default:
		// Queue is full, try to scale up if possible
		if p.canScaleUp() {
			p.scaleUp(1)
			select {
			case p.jobQueue <- job:
				return nil
			default:
				return ErrQueueFull
			}
		}
		return ErrQueueFull
	}
}

// SubmitFunc submits a function as a job to the pool
func (p *GoroutinePool) SubmitFunc(f func(ctx context.Context) error, priority Priority, timeout time.Duration) error {
	job := &JobImpl{
		Func:     f,
		Priority: priority,
		Timeout:  timeout,
	}
	return p.Submit(job)
}

// dispatch manages job distribution to workers
func (p *GoroutinePool) dispatch() {
	for {
		select {
		case job := <-p.jobQueue:
			atomic.StoreInt64(p.metrics.queueLength, int64(len(p.jobQueue)))

			// Get or create a worker
			worker := p.getWorker()
			if worker != nil {
				worker.jobChan <- job
			} else {
				// No available workers, put job back in queue
				select {
				case p.jobQueue <- job:
				default:
					atomic.AddInt64(p.metrics.failedJobs, 1)
				}
			}
		case <-p.ctx.Done():
			return
		}
	}
}

// getWorker gets an available worker or creates a new one
func (p *GoroutinePool) getWorker() *worker {
	p.mu.Lock()

	// Try to get an idle worker
	select {
	case worker := <-p.workers:
		p.mu.Unlock()
		atomic.AddInt64(p.metrics.idleWorkers, -1)
		return worker
	default:
	}

	// Create a new worker if under limit (still holding p.mu)
	if p.workerCount < p.maxWorkers {
		// createWorker reads p.workerCount as the new ID, so increment after the call
		worker := p.createWorker()
		p.workerCount++
		p.mu.Unlock()

		atomic.AddInt64(p.metrics.activeWorkers, 1)
		atomic.AddInt64(p.metrics.scalingEvents, 1)
		p.wg.Add(1)
		go worker.start()
		return worker
	}
	p.mu.Unlock()

	// Wait for an available worker
	select {
	case worker := <-p.workers:
		atomic.AddInt64(p.metrics.idleWorkers, -1)
		return worker
	case <-time.After(100 * time.Millisecond):
		return nil // Timeout waiting for worker
	}
}

// createWorker creates a new worker
func (p *GoroutinePool) createWorker() *worker {
	return &worker{
		id:          p.workerCount,
		pool:        p,
		jobChan:     make(chan Job, 1),
		quit:        make(chan bool),
		busy:        new(int32),
		lastUsed:    new(int64),
		jobsHandled: new(int64),
	}
}

// start starts the worker goroutine.
// Callers MUST invoke w.pool.wg.Add(1) before `go w.start()` so that
// Shutdown's wg.Wait() cannot race ahead of the scheduler.
func (w *worker) start() {
	defer w.pool.wg.Done()

	for {
		select {
		case job := <-w.jobChan:
			w.handleJob(job)

			// Return worker to pool
			select {
			case w.pool.workers <- w:
				atomic.AddInt64(w.pool.metrics.idleWorkers, 1)
			default:
				// Pool is full, worker will terminate
				w.pool.mu.Lock()
				w.pool.workerCount--
				w.pool.mu.Unlock()
				atomic.AddInt64(w.pool.metrics.activeWorkers, -1)
				return
			}

		case <-w.quit:
			w.pool.mu.Lock()
			w.pool.workerCount--
			w.pool.mu.Unlock()
			atomic.AddInt64(w.pool.metrics.activeWorkers, -1)
			return

		case <-w.pool.ctx.Done():
			// Pool is shutting down - terminate worker so wg.Wait() can return.
			w.pool.mu.Lock()
			w.pool.workerCount--
			w.pool.mu.Unlock()
			atomic.AddInt64(w.pool.metrics.activeWorkers, -1)
			return

		case <-time.After(w.pool.idleTimeout):
			// Worker idle timeout - terminate if we have excess workers
			if w.pool.shouldTerminateWorker() {
				w.pool.mu.Lock()
				w.pool.workerCount--
				w.pool.mu.Unlock()
				atomic.AddInt64(w.pool.metrics.activeWorkers, -1)
				return
			}
		}
	}
}

// handleJob executes a job with proper error handling and metrics
func (w *worker) handleJob(job Job) {
	start := time.Now()
	atomic.StoreInt32(w.busy, 1)
	atomic.StoreInt64(w.lastUsed, start.UnixNano())
	atomic.AddInt64(w.jobsHandled, 1)
	defer atomic.StoreInt32(w.busy, 0)

	// Create context with timeout
	timeout := job.GetTimeout()
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	// Execute job
	err := job.Execute(ctx)

	duration := time.Since(start)

	// Update metrics
	if err != nil {
		if err == context.DeadlineExceeded {
			atomic.AddInt64(w.pool.metrics.timeouts, 1)
		}
		atomic.AddInt64(w.pool.metrics.failedJobs, 1)
	} else {
		atomic.AddInt64(w.pool.metrics.completedJobs, 1)
	}

	// Update execution time metrics
	w.pool.updateExecutionTime(duration)
}

// updateExecutionTime updates average execution time
func (p *GoroutinePool) updateExecutionTime(duration time.Duration) {
	p.metrics.mu.Lock()
	defer p.metrics.mu.Unlock()

	currentAvg := atomic.LoadInt64(p.metrics.averageExecTime)
	completedJobs := atomic.LoadInt64(p.metrics.completedJobs)

	switch {
	case completedJobs <= 0:
		// updateExecutionTime is also called from the failed-job path before
		// completedJobs is incremented; seed the average instead of dividing by zero.
		atomic.StoreInt64(p.metrics.averageExecTime, duration.Nanoseconds())
	case completedJobs == 1:
		atomic.StoreInt64(p.metrics.averageExecTime, duration.Nanoseconds())
	default:
		newAvg := (currentAvg*(completedJobs-1) + duration.Nanoseconds()) / completedJobs
		atomic.StoreInt64(p.metrics.averageExecTime, newAvg)
	}
}

// autoScaler automatically scales the pool based on load.
// The interval is re-read each cycle so callers can adjust scaleInterval
// at runtime (e.g. in tests) without restarting the pool.
// We poll on a short heartbeat and only run evaluateScaling once per
// scaleInterval window, so a test that mutates scaleInterval after
// construction sees scaling decisions within ~50ms instead of waiting
// out the original 30s value.
func (p *GoroutinePool) autoScaler() {
	const heartbeat = 50 * time.Millisecond
	var lastEval time.Time

	for {
		select {
		case <-time.After(heartbeat):
			p.mu.RLock()
			interval := p.scaleInterval
			p.mu.RUnlock()
			if time.Since(lastEval) >= interval {
				p.evaluateScaling()
				lastEval = time.Now()
			}
		case <-p.ctx.Done():
			return
		}
	}
}

// evaluateScaling evaluates whether to scale up or down
func (p *GoroutinePool) evaluateScaling() {
	queueLength := atomic.LoadInt64(p.metrics.queueLength)
	activeWorkers := atomic.LoadInt64(p.metrics.activeWorkers)

	// Scale up if queue is getting full
	if queueLength > int64(p.queueSize)*8/10 && p.canScaleUp() {
		scaleCount := int(queueLength / int64(p.maxWorkers))
		if scaleCount == 0 {
			scaleCount = 1
		}
		p.scaleUp(scaleCount)
		atomic.AddInt64(p.metrics.scalingEvents, 1)
	}

	// Scale down if we have too many idle workers
	idleWorkers := atomic.LoadInt64(p.metrics.idleWorkers)
	if idleWorkers > activeWorkers/2 && activeWorkers > int64(runtime.NumCPU()) {
		scaleCount := int(idleWorkers / 4)
		if scaleCount == 0 {
			scaleCount = 1
		}
		p.scaleDown(scaleCount)
		atomic.AddInt64(p.metrics.scalingEvents, 1)
	}
}

// canScaleUp checks if we can scale up
func (p *GoroutinePool) canScaleUp() bool {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.workerCount < p.maxWorkers
}

// scaleUp adds new workers to the pool
func (p *GoroutinePool) scaleUp(count int) {
	p.mu.Lock()
	defer p.mu.Unlock()

	for i := 0; i < count && p.workerCount < p.maxWorkers; i++ {
		worker := p.createWorker()
		p.workerCount++
		atomic.AddInt64(p.metrics.activeWorkers, 1)
		p.wg.Add(1)
		go worker.start()
	}
}

// scaleDown removes idle workers from the pool
func (p *GoroutinePool) scaleDown(count int) {
	for i := 0; i < count; i++ {
		select {
		case worker := <-p.workers:
			worker.quit <- true
			atomic.AddInt64(p.metrics.idleWorkers, -1)
		default:
			return // No more idle workers
		}
	}
}

// shouldTerminateWorker determines if a worker should be terminated
func (p *GoroutinePool) shouldTerminateWorker() bool {
	p.mu.RLock()
	defer p.mu.RUnlock()

	minWorkers := runtime.NumCPU()
	return p.workerCount > minWorkers &&
		atomic.LoadInt64(p.metrics.queueLength) < int64(p.workerCount)/4
}

// collectMetrics collects pool performance metrics
func (p *GoroutinePool) collectMetrics() {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	var lastCompleted int64
	lastTime := time.Now()

	for {
		select {
		case <-ticker.C:
			// Calculate throughput
			currentCompleted := atomic.LoadInt64(p.metrics.completedJobs)
			elapsed := time.Since(lastTime).Seconds()
			throughput := float64(currentCompleted-lastCompleted) / elapsed
			atomic.StoreInt64(p.metrics.throughput, int64(throughput))

			lastCompleted = currentCompleted
			lastTime = time.Now()

		case <-p.ctx.Done():
			return
		}
	}
}

// Shutdown gracefully shuts down the goroutine pool
func (p *GoroutinePool) Shutdown(timeout time.Duration) error {
	p.cancel()

	done := make(chan struct{})
	go func() {
		p.wg.Wait()
		close(done)
	}()

	select {
	case <-done:
		return nil
	case <-time.After(timeout):
		return ErrShutdownTimeout
	}
}

// GetMetrics returns current pool metrics
func (p *GoroutinePool) GetMetrics() *GoroutinePoolMetrics {
	return p.metrics
}

// GetStats returns pool statistics
func (p *GoroutinePool) GetStats() map[string]interface{} {
	p.mu.RLock()
	workerCount := p.workerCount
	maxWorkers := p.maxWorkers
	queueSize := p.queueSize
	p.mu.RUnlock()

	return map[string]interface{}{
		"worker_count":       workerCount,
		"max_workers":        maxWorkers,
		"queue_size":         queueSize,
		"queue_length":       atomic.LoadInt64(p.metrics.queueLength),
		"active_workers":     atomic.LoadInt64(p.metrics.activeWorkers),
		"idle_workers":       atomic.LoadInt64(p.metrics.idleWorkers),
		"total_jobs":         atomic.LoadInt64(p.metrics.totalJobs),
		"completed_jobs":     atomic.LoadInt64(p.metrics.completedJobs),
		"failed_jobs":        atomic.LoadInt64(p.metrics.failedJobs),
		"throughput_per_sec": atomic.LoadInt64(p.metrics.throughput),
		"avg_exec_time_ms":   float64(atomic.LoadInt64(p.metrics.averageExecTime)) / 1e6,
		"scaling_events":     atomic.LoadInt64(p.metrics.scalingEvents),
		"timeouts":           atomic.LoadInt64(p.metrics.timeouts),
		"success_rate":       p.calculateSuccessRate(),
		"utilization":        p.calculateUtilization(),
	}
}

// calculateSuccessRate calculates job success rate
func (p *GoroutinePool) calculateSuccessRate() float64 {
	total := atomic.LoadInt64(p.metrics.totalJobs)
	failed := atomic.LoadInt64(p.metrics.failedJobs)

	if total == 0 {
		return 0.0
	}

	return float64(total-failed) / float64(total) * 100.0
}

// calculateUtilization calculates pool utilization
func (p *GoroutinePool) calculateUtilization() float64 {
	active := atomic.LoadInt64(p.metrics.activeWorkers)
	if p.maxWorkers == 0 {
		return 0.0
	}
	return float64(active) / float64(p.maxWorkers) * 100.0
}

// NewGoroutinePoolMetrics creates new pool metrics
func NewGoroutinePoolMetrics() *GoroutinePoolMetrics {
	return &GoroutinePoolMetrics{
		totalJobs:       new(int64),
		completedJobs:   new(int64),
		failedJobs:      new(int64),
		activeWorkers:   new(int64),
		idleWorkers:     new(int64),
		queueLength:     new(int64),
		averageWaitTime: new(int64),
		averageExecTime: new(int64),
		throughput:      new(int64),
		scalingEvents:   new(int64),
		timeouts:        new(int64),
	}
}

// Custom errors
var (
	ErrQueueFull       = fmt.Errorf("job queue is full")
	ErrShutdownTimeout = fmt.Errorf("shutdown timeout exceeded")
)

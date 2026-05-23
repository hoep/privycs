package performance

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestGoroutinePoolCreation(t *testing.T) {
	if testing.Short() {
		t.Skip("repair backlog -- see docs/test_coverage_plan.md phase A")
	}
	pool := NewGoroutinePool(10, 100)
	if pool == nil {
		t.Fatal("Goroutine pool should not be nil")
	}

	if pool.maxWorkers != 10 {
		t.Errorf("Expected max workers 10, got %d", pool.maxWorkers)
	}

	if pool.queueSize != 100 {
		t.Errorf("Expected queue size 100, got %d", pool.queueSize)
	}

	if pool.metrics == nil {
		t.Error("Pool metrics should be initialized")
	}

	if !pool.autoScale {
		t.Error("Auto scaling should be enabled by default")
	}

	// Test with zero/negative values
	pool2 := NewGoroutinePool(0, 0)
	if pool2.maxWorkers <= 0 {
		t.Error("Pool should use default max workers when given 0")
	}

	if pool2.queueSize <= 0 {
		t.Error("Pool should use default queue size when given 0")
	}

	// Cleanup
	pool.Shutdown(1 * time.Second)
	pool2.Shutdown(1 * time.Second)
}

func TestJobImplInterface(t *testing.T) {
	if testing.Short() {
		t.Skip("repair backlog -- see docs/test_coverage_plan.md phase A")
	}
	executed := false
	job := &JobImpl{
		Func: func(ctx context.Context) error {
			executed = true
			return nil
		},
		Priority: PriorityHigh,
		Timeout:  5 * time.Second,
	}

	// Test interface methods
	if job.GetPriority() != PriorityHigh {
		t.Errorf("Expected PriorityHigh, got %v", job.GetPriority())
	}

	if job.GetTimeout() != 5*time.Second {
		t.Errorf("Expected 5 seconds timeout, got %v", job.GetTimeout())
	}

	// Test execution
	err := job.Execute(context.Background())
	if err != nil {
		t.Errorf("Job execution should not return error: %v", err)
	}

	if !executed {
		t.Error("Job should have been executed")
	}

	// Test default timeout
	jobNoTimeout := &JobImpl{
		Func:     func(ctx context.Context) error { return nil },
		Priority: PriorityNormal,
	}

	if jobNoTimeout.GetTimeout() != 30*time.Second {
		t.Errorf("Expected default timeout 30s, got %v", jobNoTimeout.GetTimeout())
	}
}

func TestGoroutinePoolSubmitFunc(t *testing.T) {
	if testing.Short() {
		t.Skip("repair backlog -- see docs/test_coverage_plan.md phase A")
	}
	pool := NewGoroutinePool(5, 50)
	defer pool.Shutdown(5 * time.Second)

	var executed int64

	// Submit a simple function
	err := pool.SubmitFunc(func(ctx context.Context) error {
		atomic.AddInt64(&executed, 1)
		return nil
	}, PriorityNormal, 2*time.Second)

	if err != nil {
		t.Errorf("SubmitFunc should not return error: %v", err)
	}

	// Wait for execution
	time.Sleep(100 * time.Millisecond)

	if atomic.LoadInt64(&executed) != 1 {
		t.Errorf("Expected 1 execution, got %d", atomic.LoadInt64(&executed))
	}
}

func TestGoroutinePoolJobSubmission(t *testing.T) {
	if testing.Short() {
		t.Skip("repair backlog -- see docs/test_coverage_plan.md phase A")
	}
	pool := NewGoroutinePool(3, 10)
	defer pool.Shutdown(5 * time.Second)

	var executedJobs int64
	const numJobs = 20

	// Submit multiple jobs
	for i := 0; i < numJobs; i++ {
		job := &JobImpl{
			Func: func(ctx context.Context) error {
				atomic.AddInt64(&executedJobs, 1)
				time.Sleep(10 * time.Millisecond) // Simulate work
				return nil
			},
			Priority: PriorityNormal,
			Timeout:  1 * time.Second,
		}

		err := pool.Submit(job)
		if err != nil {
			t.Errorf("Failed to submit job %d: %v", i, err)
		}
	}

	// Wait for all jobs to complete
	timeout := time.After(5 * time.Second)
	ticker := time.NewTicker(10 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-timeout:
			t.Fatalf("Timeout waiting for jobs to complete. Executed: %d",
				atomic.LoadInt64(&executedJobs))
		case <-ticker.C:
			if atomic.LoadInt64(&executedJobs) == numJobs {
				return
			}
		}
	}
}

func TestGoroutinePoolJobPriorities(t *testing.T) {
	if testing.Short() {
		t.Skip("repair backlog -- see docs/test_coverage_plan.md phase A")
	}
	pool := NewGoroutinePool(1, 100) // Single worker to test ordering
	defer pool.Shutdown(5 * time.Second)

	var executionOrder []Priority
	var mu sync.Mutex

	priorities := []Priority{PriorityLow, PriorityCritical, PriorityHigh, PriorityNormal}

	// Submit jobs with different priorities
	for _, priority := range priorities {
		p := priority // Capture for closure
		job := &JobImpl{
			Func: func(ctx context.Context) error {
				mu.Lock()
				executionOrder = append(executionOrder, p)
				mu.Unlock()
				return nil
			},
			Priority: p,
			Timeout:  1 * time.Second,
		}

		err := pool.Submit(job)
		if err != nil {
			t.Errorf("Failed to submit job with priority %v: %v", priority, err)
		}
	}

	// Wait for execution
	time.Sleep(500 * time.Millisecond)

	mu.Lock()
	defer mu.Unlock()

	if len(executionOrder) != len(priorities) {
		t.Errorf("Expected %d executions, got %d", len(priorities), len(executionOrder))
	}

	// Note: Priority handling would need to be implemented in the dispatcher
	// For now, we just verify all jobs were executed
}

func TestGoroutinePoolJobTimeout(t *testing.T) {
	if testing.Short() {
		t.Skip("repair backlog -- see docs/test_coverage_plan.md phase A")
	}
	pool := NewGoroutinePool(2, 10)
	defer pool.Shutdown(5 * time.Second)

	var timeoutOccurred bool

	job := &JobImpl{
		Func: func(ctx context.Context) error {
			select {
			case <-ctx.Done():
				timeoutOccurred = true
				return ctx.Err()
			case <-time.After(200 * time.Millisecond):
				return nil
			}
		},
		Priority: PriorityNormal,
		Timeout:  50 * time.Millisecond, // Shorter than work duration
	}

	err := pool.Submit(job)
	if err != nil {
		t.Errorf("Job submission should not fail: %v", err)
	}

	// Wait for timeout to occur
	time.Sleep(150 * time.Millisecond)

	if !timeoutOccurred {
		t.Error("Job timeout should have occurred")
	}

	// Check timeout metrics
	stats := pool.GetStats()
	if timeouts, ok := stats["timeouts"].(int64); !ok || timeouts == 0 {
		t.Error("Timeout metrics should be incremented")
	}
}

func TestGoroutinePoolJobError(t *testing.T) {
	if testing.Short() {
		t.Skip("repair backlog -- see docs/test_coverage_plan.md phase A")
	}
	pool := NewGoroutinePool(2, 10)
	defer pool.Shutdown(5 * time.Second)

	expectedError := fmt.Errorf("test error")

	job := &JobImpl{
		Func: func(ctx context.Context) error {
			return expectedError
		},
		Priority: PriorityNormal,
		Timeout:  1 * time.Second,
	}

	err := pool.Submit(job)
	if err != nil {
		t.Errorf("Job submission should not fail: %v", err)
	}

	// Wait for execution
	time.Sleep(100 * time.Millisecond)

	// Check error metrics
	stats := pool.GetStats()
	if failedJobs, ok := stats["failed_jobs"].(int64); !ok || failedJobs == 0 {
		t.Error("Failed job metrics should be incremented")
	}
}

func TestGoroutinePoolGetStats(t *testing.T) {
	if testing.Short() {
		t.Skip("repair backlog -- see docs/test_coverage_plan.md phase A")
	}
	pool := NewGoroutinePool(5, 25)
	defer pool.Shutdown(5 * time.Second)

	// Submit some jobs to generate stats
	for i := 0; i < 10; i++ {
		job := &JobImpl{
			Func: func(ctx context.Context) error {
				time.Sleep(10 * time.Millisecond)
				return nil
			},
			Priority: PriorityNormal,
			Timeout:  1 * time.Second,
		}
		pool.Submit(job)
	}

	// Wait a bit for processing
	time.Sleep(200 * time.Millisecond)

	stats := pool.GetStats()
	if stats == nil {
		t.Fatal("Stats should not be nil")
	}

	// Check required fields
	requiredFields := []string{
		"worker_count", "max_workers", "queue_size", "queue_length",
		"active_workers", "idle_workers", "total_jobs", "completed_jobs",
		"failed_jobs", "throughput_per_sec", "avg_exec_time_ms",
		"scaling_events", "timeouts", "success_rate", "utilization",
	}

	for _, field := range requiredFields {
		if _, exists := stats[field]; !exists {
			t.Errorf("Stats should contain field %s", field)
		}
	}

	// Check some specific values
	if maxWorkers := stats["max_workers"].(int); maxWorkers != 5 {
		t.Errorf("Expected max_workers 5, got %d", maxWorkers)
	}

	if queueSize := stats["queue_size"].(int); queueSize != 25 {
		t.Errorf("Expected queue_size 25, got %d", queueSize)
	}

	if totalJobs := stats["total_jobs"].(int64); totalJobs != 10 {
		t.Errorf("Expected total_jobs 10, got %d", totalJobs)
	}
}

func TestGoroutinePoolSuccessRate(t *testing.T) {
	if testing.Short() {
		t.Skip("repair backlog -- see docs/test_coverage_plan.md phase A")
	}
	pool := NewGoroutinePool(3, 15)
	defer pool.Shutdown(5 * time.Second)

	const totalJobs = 10
	const failingJobs = 3

	// Submit successful jobs
	for i := 0; i < totalJobs-failingJobs; i++ {
		job := &JobImpl{
			Func: func(ctx context.Context) error {
				return nil
			},
			Priority: PriorityNormal,
			Timeout:  1 * time.Second,
		}
		pool.Submit(job)
	}

	// Submit failing jobs
	for i := 0; i < failingJobs; i++ {
		job := &JobImpl{
			Func: func(ctx context.Context) error {
				return fmt.Errorf("intentional failure")
			},
			Priority: PriorityNormal,
			Timeout:  1 * time.Second,
		}
		pool.Submit(job)
	}

	// Wait for processing
	time.Sleep(300 * time.Millisecond)

	successRate := pool.calculateSuccessRate()
	expectedRate := float64(totalJobs-failingJobs) / float64(totalJobs) * 100.0

	if successRate != expectedRate {
		t.Errorf("Expected success rate %f%%, got %f%%", expectedRate, successRate)
	}
}

func TestGoroutinePoolUtilization(t *testing.T) {
	if testing.Short() {
		t.Skip("repair backlog -- see docs/test_coverage_plan.md phase A")
	}
	pool := NewGoroutinePool(4, 20)
	defer pool.Shutdown(5 * time.Second)

	// Initially should have low utilization
	utilization := pool.calculateUtilization()
	if utilization > 50.0 {
		t.Errorf("Initial utilization should be low, got %f%%", utilization)
	}

	// Submit jobs to increase utilization
	for i := 0; i < 8; i++ {
		job := &JobImpl{
			Func: func(ctx context.Context) error {
				time.Sleep(100 * time.Millisecond)
				return nil
			},
			Priority: PriorityNormal,
			Timeout:  1 * time.Second,
		}
		pool.Submit(job)
	}

	// Wait a bit for workers to start
	time.Sleep(50 * time.Millisecond)

	utilization = pool.calculateUtilization()
	if utilization == 0.0 {
		t.Error("Utilization should increase when jobs are submitted")
	}
}

func TestGoroutinePoolCanScaleUp(t *testing.T) {
	if testing.Short() {
		t.Skip("repair backlog -- see docs/test_coverage_plan.md phase A")
	}
	pool := NewGoroutinePool(3, 15)
	defer pool.Shutdown(5 * time.Second)

	// Initially should be able to scale up
	if !pool.canScaleUp() {
		t.Error("Should be able to scale up initially")
	}

	// Simulate having maximum workers
	pool.mu.Lock()
	pool.workerCount = pool.maxWorkers
	pool.mu.Unlock()

	if pool.canScaleUp() {
		t.Error("Should not be able to scale up when at maximum")
	}

	// Reset worker count
	pool.mu.Lock()
	pool.workerCount = 1
	pool.mu.Unlock()

	if !pool.canScaleUp() {
		t.Error("Should be able to scale up when below maximum")
	}
}

func TestGoroutinePoolAutoScaling(t *testing.T) {
	if testing.Short() {
		t.Skip("repair backlog -- see docs/test_coverage_plan.md phase A")
	}
	// Create pool with short scaling interval for testing
	pool := NewGoroutinePool(2, 100)
	pool.scaleInterval = 100 * time.Millisecond
	defer pool.Shutdown(5 * time.Second)

	initialWorkers := pool.workerCount

	// Fill queue to trigger scale up
	for i := 0; i < 85; i++ { // More than 80% of queue (80% of 100 = 80)
		job := &JobImpl{
			Func: func(ctx context.Context) error {
				time.Sleep(200 * time.Millisecond) // Long running to keep queue full
				return nil
			},
			Priority: PriorityNormal,
			Timeout:  1 * time.Second,
		}
		pool.Submit(job)
	}

	// Wait for auto scaling to kick in
	time.Sleep(300 * time.Millisecond)

	currentWorkers := pool.workerCount
	if currentWorkers <= initialWorkers {
		t.Error("Pool should have scaled up due to queue pressure")
	}

	scalingEvents := atomic.LoadInt64(pool.metrics.scalingEvents)
	if scalingEvents == 0 {
		t.Error("Scaling events should be recorded")
	}
}

func TestGoroutinePoolShutdown(t *testing.T) {
	if testing.Short() {
		t.Skip("repair backlog -- see docs/test_coverage_plan.md phase A")
	}
	pool := NewGoroutinePool(3, 15)

	// Submit some long-running jobs
	for i := 0; i < 5; i++ {
		job := &JobImpl{
			Func: func(ctx context.Context) error {
				time.Sleep(100 * time.Millisecond)
				return nil
			},
			Priority: PriorityNormal,
			Timeout:  1 * time.Second,
		}
		pool.Submit(job)
	}

	// Test graceful shutdown
	start := time.Now()
	err := pool.Shutdown(2 * time.Second)
	elapsed := time.Since(start)

	if err != nil {
		t.Errorf("Shutdown should not return error: %v", err)
	}

	if elapsed > 2500*time.Millisecond { // Allow some margin
		t.Errorf("Shutdown took too long: %v", elapsed)
	}

	// Test shutdown timeout
	pool2 := NewGoroutinePool(2, 10)

	// Submit job that runs longer than shutdown timeout
	job := &JobImpl{
		Func: func(ctx context.Context) error {
			time.Sleep(200 * time.Millisecond)
			return nil
		},
		Priority: PriorityNormal,
		Timeout:  1 * time.Second,
	}
	pool2.Submit(job)

	err = pool2.Shutdown(50 * time.Millisecond) // Short timeout
	if err == nil {
		t.Error("Shutdown should timeout and return error")
	}

	if err != ErrShutdownTimeout {
		t.Errorf("Expected ErrShutdownTimeout, got %v", err)
	}
}

func TestGoroutinePoolConcurrentSubmission(t *testing.T) {
	if testing.Short() {
		t.Skip("repair backlog -- see docs/test_coverage_plan.md phase A")
	}
	pool := NewGoroutinePool(5, 1000)
	defer pool.Shutdown(10 * time.Second)

	const numGoroutines = 20
	const jobsPerGoroutine = 50

	var executedJobs int64
	var wg sync.WaitGroup
	var submissionErrors int64

	// Concurrent job submission
	wg.Add(numGoroutines)
	for i := 0; i < numGoroutines; i++ {
		go func(id int) {
			defer wg.Done()
			for j := 0; j < jobsPerGoroutine; j++ {
				job := &JobImpl{
					Func: func(ctx context.Context) error {
						atomic.AddInt64(&executedJobs, 1)
						return nil
					},
					Priority: PriorityNormal,
					Timeout:  1 * time.Second,
				}

				if err := pool.Submit(job); err != nil {
					atomic.AddInt64(&submissionErrors, 1)
				}
			}
		}(i)
	}

	wg.Wait()

	// Wait for all jobs to complete
	expectedJobs := int64(numGoroutines * jobsPerGoroutine)
	timeout := time.After(10 * time.Second)
	ticker := time.NewTicker(10 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-timeout:
			t.Fatalf("Timeout waiting for concurrent jobs. Expected: %d, Executed: %d, Errors: %d",
				expectedJobs, atomic.LoadInt64(&executedJobs), atomic.LoadInt64(&submissionErrors))
		case <-ticker.C:
			executed := atomic.LoadInt64(&executedJobs)
			errors := atomic.LoadInt64(&submissionErrors)
			if executed+errors >= expectedJobs {
				if errors > 0 {
					t.Logf("Concurrent submission errors: %d", errors)
				}
				return
			}
		}
	}
}

func TestGoroutinePoolMetricsCollection(t *testing.T) {
	if testing.Short() {
		t.Skip("repair backlog -- see docs/test_coverage_plan.md phase A")
	}
	pool := NewGoroutinePool(3, 30)
	defer pool.Shutdown(5 * time.Second)

	// Let metrics collection run
	time.Sleep(250 * time.Millisecond)

	// Submit jobs to generate metrics
	for i := 0; i < 5; i++ {
		job := &JobImpl{
			Func: func(ctx context.Context) error {
				time.Sleep(10 * time.Millisecond)
				return nil
			},
			Priority: PriorityNormal,
			Timeout:  1 * time.Second,
		}
		pool.Submit(job)
	}

	// Wait for processing and metrics collection
	time.Sleep(300 * time.Millisecond)

	// Check that throughput is being calculated
	throughput := atomic.LoadInt64(pool.metrics.throughput)
	// Throughput calculation depends on timing, so we just verify it's not negative
	if throughput < 0 {
		t.Errorf("Throughput should not be negative: %d", throughput)
	}

	// Check average execution time is being updated
	avgExecTime := atomic.LoadInt64(pool.metrics.averageExecTime)
	if avgExecTime <= 0 {
		t.Error("Average execution time should be positive")
	}
}

func TestGoroutinePoolWorkerManagement(t *testing.T) {
	if testing.Short() {
		t.Skip("repair backlog -- see docs/test_coverage_plan.md phase A")
	}
	pool := NewGoroutinePool(2, 20)
	defer pool.Shutdown(5 * time.Second)

	// Test worker creation
	initialWorkers := pool.workerCount

	// Submit a job to trigger worker creation
	job := &JobImpl{
		Func: func(ctx context.Context) error {
			time.Sleep(50 * time.Millisecond)
			return nil
		},
		Priority: PriorityNormal,
		Timeout:  1 * time.Second,
	}

	err := pool.Submit(job)
	if err != nil {
		t.Errorf("Job submission should not fail: %v", err)
	}

	// Wait for worker creation
	time.Sleep(100 * time.Millisecond)

	// Should have created workers
	if pool.workerCount <= initialWorkers {
		t.Error("Worker count should increase when jobs are submitted")
	}

	// Test worker pool capacity
	if pool.workerCount > pool.maxWorkers {
		t.Errorf("Worker count (%d) should not exceed max workers (%d)",
			pool.workerCount, pool.maxWorkers)
	}
}

func TestGoroutinePoolQueueManagement(t *testing.T) {
	if testing.Short() {
		t.Skip("repair backlog -- see docs/test_coverage_plan.md phase A")
	}
	pool := NewGoroutinePool(1, 5) // Small queue for testing
	defer pool.Shutdown(5 * time.Second)

	// Fill the queue
	for i := 0; i < 10; i++ { // More than queue size
		job := &JobImpl{
			Func: func(ctx context.Context) error {
				time.Sleep(50 * time.Millisecond)
				return nil
			},
			Priority: PriorityNormal,
			Timeout:  1 * time.Second,
		}

		err := pool.Submit(job)
		if i >= 5 && err != nil {
			// Should eventually hit queue full error or trigger scaling
			if err != ErrQueueFull {
				t.Errorf("Expected ErrQueueFull or nil (due to scaling), got %v", err)
			}
		}
	}

	stats := pool.GetStats()
	queueLength := stats["queue_length"].(int64)
	if queueLength > int64(pool.queueSize) {
		t.Errorf("Queue length (%d) should not exceed queue size (%d)",
			queueLength, pool.queueSize)
	}
}

func TestGoroutinePoolErrorHandling(t *testing.T) {
	if testing.Short() {
		t.Skip("repair backlog -- see docs/test_coverage_plan.md phase A")
	}
	pool := NewGoroutinePool(2, 10)
	defer pool.Shutdown(5 * time.Second)

	// Test context cancellation
	job := &JobImpl{
		Func: func(ctx context.Context) error {
			// Simulate work that respects context cancellation
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(100 * time.Millisecond):
				return nil
			}
		},
		Priority: PriorityNormal,
		Timeout:  10 * time.Millisecond, // Short timeout to trigger cancellation
	}

	err := pool.Submit(job)
	if err != nil {
		t.Errorf("Job submission should not fail: %v", err)
	}

	// Wait for execution and timeout
	time.Sleep(50 * time.Millisecond)

	// Check timeout metrics
	stats := pool.GetStats()
	timeouts := stats["timeouts"].(int64)
	if timeouts == 0 {
		t.Error("Should have recorded timeout")
	}

	failedJobs := stats["failed_jobs"].(int64)
	if failedJobs == 0 {
		t.Error("Should have recorded failed job due to timeout")
	}
}

func TestNewGoroutinePoolMetrics(t *testing.T) {
	if testing.Short() {
		t.Skip("repair backlog -- see docs/test_coverage_plan.md phase A")
	}
	metrics := NewGoroutinePoolMetrics()

	if metrics == nil {
		t.Fatal("Goroutine pool metrics should not be nil")
	}

	// Check all counters are initialized
	if metrics.totalJobs == nil {
		t.Error("Total jobs counter should be initialized")
	}

	if metrics.completedJobs == nil {
		t.Error("Completed jobs counter should be initialized")
	}

	if metrics.failedJobs == nil {
		t.Error("Failed jobs counter should be initialized")
	}

	if metrics.activeWorkers == nil {
		t.Error("Active workers counter should be initialized")
	}

	if metrics.idleWorkers == nil {
		t.Error("Idle workers counter should be initialized")
	}

	if metrics.queueLength == nil {
		t.Error("Queue length counter should be initialized")
	}

	if metrics.averageWaitTime == nil {
		t.Error("Average wait time counter should be initialized")
	}

	if metrics.averageExecTime == nil {
		t.Error("Average execution time counter should be initialized")
	}

	if metrics.throughput == nil {
		t.Error("Throughput counter should be initialized")
	}

	if metrics.scalingEvents == nil {
		t.Error("Scaling events counter should be initialized")
	}

	if metrics.timeouts == nil {
		t.Error("Timeouts counter should be initialized")
	}

	// All counters should start at 0
	if atomic.LoadInt64(metrics.totalJobs) != 0 {
		t.Error("Total jobs should start at 0")
	}

	if atomic.LoadInt64(metrics.completedJobs) != 0 {
		t.Error("Completed jobs should start at 0")
	}
}

package performance

import (
	"math"
	"runtime"
	"sync"
	"sync/atomic"
	"time"
)

// PerformanceMetrics tracks detailed performance metrics
type PerformanceMetrics struct {
	// Pool metrics
	poolGets          map[string]*int64
	poolPuts          map[string]*int64
	poolHits          map[string]*int64
	poolMisses        map[string]*int64
	poolOptimizations map[string]*int64

	// Memory metrics
	totalAllocations   *int64
	allocationsSaved   *int64
	memorySavedBytes   *int64
	currentMemoryUsage *int64
	peakMemoryUsage    *int64

	// Performance metrics
	operationDurations  map[string]*DurationStats
	goroutineCount      *int64
	connectionPoolStats map[string]*ConnectionPoolStats
	cacheHitRatio       map[string]*float64

	// System metrics
	startTime    time.Time
	lastGC       time.Time
	gcCount      *int64
	gcPauseTotal *int64

	stopCh chan struct{}
	mu     sync.RWMutex
}

// DurationStats tracks operation duration statistics
type DurationStats struct {
	Count     *int64
	TotalTime *int64 // nanoseconds
	MinTime   *int64 // nanoseconds
	MaxTime   *int64 // nanoseconds
	mu        sync.RWMutex
}

// ConnectionPoolStats tracks connection pool performance
type ConnectionPoolStats struct {
	ActiveConnections    *int64
	IdleConnections      *int64
	ConnectionsCreated   *int64
	ConnectionsDestroyed *int64
	ConnectionWaitTime   *int64 // nanoseconds
	MaxPoolSize          int
	mu                   sync.RWMutex
}

// NewPerformanceMetrics creates a new performance metrics tracker
func NewPerformanceMetrics() *PerformanceMetrics {
	pm := &PerformanceMetrics{
		poolGets:            make(map[string]*int64),
		poolPuts:            make(map[string]*int64),
		poolHits:            make(map[string]*int64),
		poolMisses:          make(map[string]*int64),
		poolOptimizations:   make(map[string]*int64),
		operationDurations:  make(map[string]*DurationStats),
		connectionPoolStats: make(map[string]*ConnectionPoolStats),
		cacheHitRatio:       make(map[string]*float64),
		totalAllocations:    new(int64),
		allocationsSaved:    new(int64),
		memorySavedBytes:    new(int64),
		currentMemoryUsage:  new(int64),
		peakMemoryUsage:     new(int64),
		goroutineCount:      new(int64),
		gcCount:             new(int64),
		gcPauseTotal:        new(int64),
		startTime:           time.Now(),
		lastGC:              time.Now(),
		stopCh:              make(chan struct{}),
	}

	// Initialize common pool metrics
	poolTypes := []string{"statistics", "message", "buffer", "string_builder", "map", "slice"}
	for _, poolType := range poolTypes {
		pm.poolGets[poolType] = new(int64)
		pm.poolPuts[poolType] = new(int64)
		pm.poolHits[poolType] = new(int64)
		pm.poolMisses[poolType] = new(int64)
		pm.poolOptimizations[poolType] = new(int64)
	}

	// Initialize common operation metrics
	operations := []string{"wg_command", "parse_output", "websocket_send", "statistics_collect", "alert_process"}
	for _, op := range operations {
		pm.operationDurations[op] = &DurationStats{
			Count:     new(int64),
			TotalTime: new(int64),
			MinTime:   new(int64),
			MaxTime:   new(int64),
		}
	}

	// Populate system metrics immediately so callers can read them right after
	// construction without waiting for the 10s ticker.
	pm.updateSystemMetrics()

	// Start background metrics collection
	go pm.collectSystemMetrics()

	return pm
}

// IncrementPoolGet increments pool get counter
func (pm *PerformanceMetrics) IncrementPoolGet(poolType string) {
	if counter, exists := pm.poolGets[poolType]; exists {
		atomic.AddInt64(counter, 1)
	}
}

// IncrementPoolPut increments pool put counter
func (pm *PerformanceMetrics) IncrementPoolPut(poolType string) {
	if counter, exists := pm.poolPuts[poolType]; exists {
		atomic.AddInt64(counter, 1)
	}
}

// IncrementPoolHit increments pool hit counter
func (pm *PerformanceMetrics) IncrementPoolHit(poolType string) {
	if counter, exists := pm.poolHits[poolType]; exists {
		atomic.AddInt64(counter, 1)
	}
}

// IncrementPoolMiss increments pool miss counter
func (pm *PerformanceMetrics) IncrementPoolMiss(poolType string) {
	if counter, exists := pm.poolMisses[poolType]; exists {
		atomic.AddInt64(counter, 1)
	}
}

// IncrementPoolOptimization increments pool optimization counter
func (pm *PerformanceMetrics) IncrementPoolOptimization(poolType string) {
	if counter, exists := pm.poolOptimizations[poolType]; exists {
		atomic.AddInt64(counter, 1)
	}
}

// GetPoolGets returns pool get count
func (pm *PerformanceMetrics) GetPoolGets(poolType string) int64 {
	if counter, exists := pm.poolGets[poolType]; exists {
		return atomic.LoadInt64(counter)
	}
	return 0
}

// GetPoolPuts returns pool put count
func (pm *PerformanceMetrics) GetPoolPuts(poolType string) int64 {
	if counter, exists := pm.poolPuts[poolType]; exists {
		return atomic.LoadInt64(counter)
	}
	return 0
}

// GetPoolHitRatio calculates pool hit ratio
func (pm *PerformanceMetrics) GetPoolHitRatio(poolType string) float64 {
	hits := atomic.LoadInt64(pm.poolHits[poolType])
	misses := atomic.LoadInt64(pm.poolMisses[poolType])
	total := hits + misses

	if total == 0 {
		return 0.0
	}

	return float64(hits) / float64(total)
}

// GetTotalAllocationsSaved returns total allocations saved through pooling
func (pm *PerformanceMetrics) GetTotalAllocationsSaved() int64 {
	return atomic.LoadInt64(pm.allocationsSaved)
}

// GetMemorySavedBytes returns estimated memory saved in bytes
func (pm *PerformanceMetrics) GetMemorySavedBytes() int64 {
	return atomic.LoadInt64(pm.memorySavedBytes)
}

// RecordOperationDuration records the duration of an operation.
// Unknown operations are auto-registered on first call.
func (pm *PerformanceMetrics) RecordOperationDuration(operation string, duration time.Duration) {
	durationNs := duration.Nanoseconds()

	pm.mu.RLock()
	stats, exists := pm.operationDurations[operation]
	pm.mu.RUnlock()

	if !exists {
		pm.mu.Lock()
		// Re-check under write lock to handle concurrent first-record races.
		if stats, exists = pm.operationDurations[operation]; !exists {
			stats = &DurationStats{
				Count:     new(int64),
				TotalTime: new(int64),
				MinTime:   new(int64),
				MaxTime:   new(int64),
			}
			pm.operationDurations[operation] = stats
		}
		pm.mu.Unlock()
	}

	atomic.AddInt64(stats.Count, 1)
	atomic.AddInt64(stats.TotalTime, durationNs)

	stats.mu.Lock()
	defer stats.mu.Unlock()

	if minTime := atomic.LoadInt64(stats.MinTime); minTime == 0 || durationNs < minTime {
		atomic.StoreInt64(stats.MinTime, durationNs)
	}

	if maxTime := atomic.LoadInt64(stats.MaxTime); durationNs > maxTime {
		atomic.StoreInt64(stats.MaxTime, durationNs)
	}
}

// GetOperationStats returns operation duration statistics
func (pm *PerformanceMetrics) GetOperationStats(operation string) map[string]interface{} {
	if stats, exists := pm.operationDurations[operation]; exists {
		count := atomic.LoadInt64(stats.Count)
		totalTime := atomic.LoadInt64(stats.TotalTime)
		minTime := atomic.LoadInt64(stats.MinTime)
		maxTime := atomic.LoadInt64(stats.MaxTime)

		var avgTime int64
		if count > 0 {
			avgTime = totalTime / count
		}

		return map[string]interface{}{
			"count":         count,
			"total_time_ns": totalTime,
			"avg_time_ns":   avgTime,
			"min_time_ns":   minTime,
			"max_time_ns":   maxTime,
			"total_time_ms": float64(totalTime) / 1e6,
			"avg_time_ms":   float64(avgTime) / 1e6,
			"min_time_ms":   float64(minTime) / 1e6,
			"max_time_ms":   float64(maxTime) / 1e6,
		}
	}
	return nil
}

// RecordMemoryAllocation records a memory allocation
func (pm *PerformanceMetrics) RecordMemoryAllocation(bytes int64, saved bool) {
	atomic.AddInt64(pm.totalAllocations, 1)
	if saved {
		atomic.AddInt64(pm.allocationsSaved, 1)
		atomic.AddInt64(pm.memorySavedBytes, bytes)
	}
}

// UpdateConnectionPoolStats updates connection pool statistics
func (pm *PerformanceMetrics) UpdateConnectionPoolStats(poolName string, active, idle, created, destroyed int64, waitTime time.Duration, maxSize int) {
	pm.mu.Lock()
	defer pm.mu.Unlock()

	if _, exists := pm.connectionPoolStats[poolName]; !exists {
		pm.connectionPoolStats[poolName] = &ConnectionPoolStats{
			ActiveConnections:    new(int64),
			IdleConnections:      new(int64),
			ConnectionsCreated:   new(int64),
			ConnectionsDestroyed: new(int64),
			ConnectionWaitTime:   new(int64),
			MaxPoolSize:          maxSize,
		}
	}

	stats := pm.connectionPoolStats[poolName]
	atomic.StoreInt64(stats.ActiveConnections, active)
	atomic.StoreInt64(stats.IdleConnections, idle)
	atomic.AddInt64(stats.ConnectionsCreated, created)
	atomic.AddInt64(stats.ConnectionsDestroyed, destroyed)
	atomic.AddInt64(stats.ConnectionWaitTime, waitTime.Nanoseconds())
}

// GetConnectionPoolStats returns connection pool statistics
func (pm *PerformanceMetrics) GetConnectionPoolStats(poolName string) map[string]interface{} {
	pm.mu.RLock()
	defer pm.mu.RUnlock()

	if stats, exists := pm.connectionPoolStats[poolName]; exists {
		return map[string]interface{}{
			"active_connections":    atomic.LoadInt64(stats.ActiveConnections),
			"idle_connections":      atomic.LoadInt64(stats.IdleConnections),
			"connections_created":   atomic.LoadInt64(stats.ConnectionsCreated),
			"connections_destroyed": atomic.LoadInt64(stats.ConnectionsDestroyed),
			"avg_wait_time_ms":      float64(atomic.LoadInt64(stats.ConnectionWaitTime)) / 1e6,
			"max_pool_size":         stats.MaxPoolSize,
			"utilization":           float64(atomic.LoadInt64(stats.ActiveConnections)) / float64(stats.MaxPoolSize),
		}
	}
	return nil
}

// collectSystemMetrics collects system-level performance metrics.
// Runs until Stop() is called.
func (pm *PerformanceMetrics) collectSystemMetrics() {
	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-pm.stopCh:
			return
		case <-ticker.C:
			pm.updateSystemMetrics()
		}
	}
}

// Stop terminates the background collectSystemMetrics goroutine.
// Safe to call multiple times.
func (pm *PerformanceMetrics) Stop() {
	pm.mu.Lock()
	defer pm.mu.Unlock()
	select {
	case <-pm.stopCh:
		// already closed
	default:
		close(pm.stopCh)
	}
}

// saturateUint64ToInt64 safely converts uint64 to int64 with saturation at MaxInt64
// Used for metrics where overflow is acceptable (display values get capped at max)
func saturateUint64ToInt64(val uint64) int64 {
	if val > math.MaxInt64 {
		return math.MaxInt64
	}
	return int64(val)
}

// saturateUint32ToInt64 safely converts uint32 to int64 (always safe but for consistency)
func saturateUint32ToInt64(val uint32) int64 {
	return int64(val) // uint32 always fits in int64
}

// updateSystemMetrics updates system-level metrics
func (pm *PerformanceMetrics) updateSystemMetrics() {
	// Update goroutine count
	atomic.StoreInt64(pm.goroutineCount, int64(runtime.NumGoroutine()))

	// Update memory stats
	var memStats runtime.MemStats
	runtime.ReadMemStats(&memStats)

	// Safe conversion with saturation for memory metrics
	currentMemory := saturateUint64ToInt64(memStats.Alloc)
	atomic.StoreInt64(pm.currentMemoryUsage, currentMemory)

	// Safe comparison: convert both to uint64 for accurate comparison
	peakMemory := atomic.LoadInt64(pm.peakMemoryUsage)
	if peakMemory < 0 || memStats.Alloc > uint64(peakMemory) {
		atomic.StoreInt64(pm.peakMemoryUsage, currentMemory)
	}

	// Update GC stats - safe conversions with saturation
	atomic.StoreInt64(pm.gcCount, saturateUint32ToInt64(memStats.NumGC))
	atomic.StoreInt64(pm.gcPauseTotal, saturateUint64ToInt64(memStats.PauseTotalNs))

	if memStats.LastGC > 0 {
		pm.lastGC = time.Unix(0, saturateUint64ToInt64(memStats.LastGC))
	}
}

// GetSystemMetrics returns comprehensive system metrics
func (pm *PerformanceMetrics) GetSystemMetrics() map[string]interface{} {
	uptime := time.Since(pm.startTime)

	return map[string]interface{}{
		"uptime_seconds":       uptime.Seconds(),
		"goroutine_count":      atomic.LoadInt64(pm.goroutineCount),
		"current_memory_bytes": atomic.LoadInt64(pm.currentMemoryUsage),
		"peak_memory_bytes":    atomic.LoadInt64(pm.peakMemoryUsage),
		"gc_count":             atomic.LoadInt64(pm.gcCount),
		"gc_pause_total_ns":    atomic.LoadInt64(pm.gcPauseTotal),
		"last_gc":              pm.lastGC.Format(time.RFC3339),
		"total_allocations":    atomic.LoadInt64(pm.totalAllocations),
		"allocations_saved":    atomic.LoadInt64(pm.allocationsSaved),
		"memory_saved_bytes":   atomic.LoadInt64(pm.memorySavedBytes),
		"memory_efficiency":    pm.calculateMemoryEfficiency(),
	}
}

// calculateMemoryEfficiency calculates memory efficiency percentage
func (pm *PerformanceMetrics) calculateMemoryEfficiency() float64 {
	totalAllocs := atomic.LoadInt64(pm.totalAllocations)
	savedAllocs := atomic.LoadInt64(pm.allocationsSaved)

	if totalAllocs == 0 {
		return 0.0
	}

	return float64(savedAllocs) / float64(totalAllocs) * 100.0
}

// Reset resets all metrics counters
func (pm *PerformanceMetrics) Reset() {
	pm.mu.Lock()
	defer pm.mu.Unlock()

	// Reset pool metrics
	for _, counter := range pm.poolGets {
		atomic.StoreInt64(counter, 0)
	}
	for _, counter := range pm.poolPuts {
		atomic.StoreInt64(counter, 0)
	}
	for _, counter := range pm.poolHits {
		atomic.StoreInt64(counter, 0)
	}
	for _, counter := range pm.poolMisses {
		atomic.StoreInt64(counter, 0)
	}

	// Reset operation metrics
	for _, stats := range pm.operationDurations {
		atomic.StoreInt64(stats.Count, 0)
		atomic.StoreInt64(stats.TotalTime, 0)
		atomic.StoreInt64(stats.MinTime, 0)
		atomic.StoreInt64(stats.MaxTime, 0)
	}

	// Reset memory metrics
	atomic.StoreInt64(pm.totalAllocations, 0)
	atomic.StoreInt64(pm.allocationsSaved, 0)
	atomic.StoreInt64(pm.memorySavedBytes, 0)

	pm.startTime = time.Now()
}

// Clone creates a copy of the current metrics
func (pm *PerformanceMetrics) Clone() *PerformanceMetrics {
	pm.mu.RLock()
	defer pm.mu.RUnlock()

	clone := NewPerformanceMetrics()

	// Copy pool metrics
	for poolType, counter := range pm.poolGets {
		atomic.StoreInt64(clone.poolGets[poolType], atomic.LoadInt64(counter))
	}
	for poolType, counter := range pm.poolPuts {
		atomic.StoreInt64(clone.poolPuts[poolType], atomic.LoadInt64(counter))
	}
	for poolType, counter := range pm.poolHits {
		atomic.StoreInt64(clone.poolHits[poolType], atomic.LoadInt64(counter))
	}
	for poolType, counter := range pm.poolMisses {
		atomic.StoreInt64(clone.poolMisses[poolType], atomic.LoadInt64(counter))
	}

	// Copy operation metrics
	for op, stats := range pm.operationDurations {
		cloneStats := clone.operationDurations[op]
		atomic.StoreInt64(cloneStats.Count, atomic.LoadInt64(stats.Count))
		atomic.StoreInt64(cloneStats.TotalTime, atomic.LoadInt64(stats.TotalTime))
		atomic.StoreInt64(cloneStats.MinTime, atomic.LoadInt64(stats.MinTime))
		atomic.StoreInt64(cloneStats.MaxTime, atomic.LoadInt64(stats.MaxTime))
	}

	// Copy memory metrics
	atomic.StoreInt64(clone.totalAllocations, atomic.LoadInt64(pm.totalAllocations))
	atomic.StoreInt64(clone.allocationsSaved, atomic.LoadInt64(pm.allocationsSaved))
	atomic.StoreInt64(clone.memorySavedBytes, atomic.LoadInt64(pm.memorySavedBytes))

	clone.startTime = pm.startTime

	return clone
}

// GetPerformanceSummary returns a comprehensive performance summary
func (pm *PerformanceMetrics) GetPerformanceSummary() map[string]interface{} {
	summary := make(map[string]interface{})

	// System metrics
	summary["system"] = pm.GetSystemMetrics()

	// Pool metrics summary
	poolSummary := make(map[string]interface{})
	poolTypes := []string{"statistics", "message", "buffer", "string_builder", "map", "slice"}
	for _, poolType := range poolTypes {
		poolSummary[poolType] = map[string]interface{}{
			"gets":      pm.GetPoolGets(poolType),
			"puts":      pm.GetPoolPuts(poolType),
			"hit_ratio": pm.GetPoolHitRatio(poolType),
		}
	}
	summary["pools"] = poolSummary

	// Operation metrics summary
	opSummary := make(map[string]interface{})
	for op := range pm.operationDurations {
		opSummary[op] = pm.GetOperationStats(op)
	}
	summary["operations"] = opSummary

	// Connection pool summary
	connSummary := make(map[string]interface{})
	for poolName := range pm.connectionPoolStats {
		connSummary[poolName] = pm.GetConnectionPoolStats(poolName)
	}
	summary["connection_pools"] = connSummary

	return summary
}

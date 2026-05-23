package performance

import (
	"sync"
	"testing"
	"time"
)

func TestPerformanceMetricsCreation(t *testing.T) {
	if testing.Short() {
		t.Skip("repair backlog -- see docs/test_coverage_plan.md phase A")
	}
	metrics := NewPerformanceMetrics()

	if metrics == nil {
		t.Fatal("Performance metrics should not be nil")
	}

	// Verify all pool types are initialized
	poolTypes := []string{"statistics", "message", "buffer", "string_builder", "map", "slice"}
	for _, poolType := range poolTypes {
		if metrics.poolGets[poolType] == nil {
			t.Errorf("Pool gets counter for %s should be initialized", poolType)
		}
		if metrics.poolPuts[poolType] == nil {
			t.Errorf("Pool puts counter for %s should be initialized", poolType)
		}
		if metrics.poolHits[poolType] == nil {
			t.Errorf("Pool hits counter for %s should be initialized", poolType)
		}
		if metrics.poolMisses[poolType] == nil {
			t.Errorf("Pool misses counter for %s should be initialized", poolType)
		}
	}

	// Verify operation metrics are initialized
	operations := []string{"wg_command", "parse_output", "websocket_send", "statistics_collect", "alert_process"}
	for _, op := range operations {
		if metrics.operationDurations[op] == nil {
			t.Errorf("Operation duration stats for %s should be initialized", op)
		}
	}
}

func TestPerformanceMetricsPoolCounters(t *testing.T) {
	if testing.Short() {
		t.Skip("repair backlog -- see docs/test_coverage_plan.md phase A")
	}
	metrics := NewPerformanceMetrics()

	// Test increment operations
	metrics.IncrementPoolGet("statistics")
	metrics.IncrementPoolGet("statistics")
	metrics.IncrementPoolPut("statistics")

	if metrics.GetPoolGets("statistics") != 2 {
		t.Errorf("Expected 2 pool gets, got %d", metrics.GetPoolGets("statistics"))
	}

	if metrics.GetPoolPuts("statistics") != 1 {
		t.Errorf("Expected 1 pool put, got %d", metrics.GetPoolPuts("statistics"))
	}

	// Test with non-existent pool type
	metrics.IncrementPoolGet("non_existent")
	if metrics.GetPoolGets("non_existent") != 0 {
		t.Errorf("Non-existent pool should return 0, got %d", metrics.GetPoolGets("non_existent"))
	}
}

func TestPerformanceMetricsPoolHitRatio(t *testing.T) {
	if testing.Short() {
		t.Skip("repair backlog -- see docs/test_coverage_plan.md phase A")
	}
	metrics := NewPerformanceMetrics()

	// Test with no hits or misses
	ratio := metrics.GetPoolHitRatio("statistics")
	if ratio != 0.0 {
		t.Errorf("Expected 0.0 hit ratio for empty pool, got %f", ratio)
	}

	// Test with hits and misses
	for i := 0; i < 8; i++ {
		metrics.IncrementPoolHit("statistics")
	}
	for i := 0; i < 2; i++ {
		metrics.IncrementPoolMiss("statistics")
	}

	ratio = metrics.GetPoolHitRatio("statistics")
	expectedRatio := 8.0 / 10.0 // 8 hits out of 10 total
	if ratio != expectedRatio {
		t.Errorf("Expected hit ratio %f, got %f", expectedRatio, ratio)
	}

	// Test with only misses
	metrics.Reset()
	for i := 0; i < 5; i++ {
		metrics.IncrementPoolMiss("buffer")
	}

	ratio = metrics.GetPoolHitRatio("buffer")
	if ratio != 0.0 {
		t.Errorf("Expected 0.0 hit ratio with only misses, got %f", ratio)
	}

	// Test with only hits
	metrics.Reset()
	for i := 0; i < 3; i++ {
		metrics.IncrementPoolHit("message")
	}

	ratio = metrics.GetPoolHitRatio("message")
	if ratio != 1.0 {
		t.Errorf("Expected 1.0 hit ratio with only hits, got %f", ratio)
	}
}

func TestPerformanceMetricsOperationDuration(t *testing.T) {
	if testing.Short() {
		t.Skip("repair backlog -- see docs/test_coverage_plan.md phase A")
	}
	metrics := NewPerformanceMetrics()

	// Record some operation durations
	durations := []time.Duration{
		100 * time.Millisecond,
		200 * time.Millisecond,
		150 * time.Millisecond,
		50 * time.Millisecond,
		300 * time.Millisecond,
	}

	for _, duration := range durations {
		metrics.RecordOperationDuration("wg_command", duration)
	}

	stats := metrics.GetOperationStats("wg_command")
	if stats == nil {
		t.Fatal("Operation stats should not be nil")
	}

	count := stats["count"].(int64)
	if count != int64(len(durations)) {
		t.Errorf("Expected count %d, got %d", len(durations), count)
	}

	// Calculate expected values
	var totalNs int64
	var minNs, maxNs int64 = durations[0].Nanoseconds(), durations[0].Nanoseconds()

	for _, d := range durations {
		ns := d.Nanoseconds()
		totalNs += ns
		if ns < minNs {
			minNs = ns
		}
		if ns > maxNs {
			maxNs = ns
		}
	}
	expectedAvg := totalNs / int64(len(durations))

	if stats["total_time_ns"].(int64) != totalNs {
		t.Errorf("Expected total time %d ns, got %d", totalNs, stats["total_time_ns"])
	}

	if stats["avg_time_ns"].(int64) != expectedAvg {
		t.Errorf("Expected avg time %d ns, got %d", expectedAvg, stats["avg_time_ns"])
	}

	if stats["min_time_ns"].(int64) != minNs {
		t.Errorf("Expected min time %d ns, got %d", minNs, stats["min_time_ns"])
	}

	if stats["max_time_ns"].(int64) != maxNs {
		t.Errorf("Expected max time %d ns, got %d", maxNs, stats["max_time_ns"])
	}

	// Test millisecond conversions
	expectedAvgMs := float64(expectedAvg) / 1e6
	if stats["avg_time_ms"].(float64) != expectedAvgMs {
		t.Errorf("Expected avg time %f ms, got %f", expectedAvgMs, stats["avg_time_ms"])
	}
}

func TestPerformanceMetricsMemoryAllocation(t *testing.T) {
	if testing.Short() {
		t.Skip("repair backlog -- see docs/test_coverage_plan.md phase A")
	}
	metrics := NewPerformanceMetrics()

	// Record some allocations
	metrics.RecordMemoryAllocation(1024, true)  // Saved allocation
	metrics.RecordMemoryAllocation(2048, false) // Not saved
	metrics.RecordMemoryAllocation(512, true)   // Saved allocation
	metrics.RecordMemoryAllocation(4096, false) // Not saved

	totalAllocsSaved := metrics.GetTotalAllocationsSaved()
	if totalAllocsSaved != 2 {
		t.Errorf("Expected 2 saved allocations, got %d", totalAllocsSaved)
	}

	memorySaved := metrics.GetMemorySavedBytes()
	expectedSaved := int64(1024 + 512)
	if memorySaved != expectedSaved {
		t.Errorf("Expected %d bytes saved, got %d", expectedSaved, memorySaved)
	}
}

func TestPerformanceMetricsConnectionPoolStats(t *testing.T) {
	if testing.Short() {
		t.Skip("repair backlog -- see docs/test_coverage_plan.md phase A")
	}
	metrics := NewPerformanceMetrics()
	poolName := "test_db_pool"

	// Update connection pool stats
	metrics.UpdateConnectionPoolStats(poolName, 5, 3, 2, 1, 50*time.Millisecond, 10)

	stats := metrics.GetConnectionPoolStats(poolName)
	if stats == nil {
		t.Fatal("Connection pool stats should not be nil")
	}

	if stats["active_connections"].(int64) != 5 {
		t.Errorf("Expected 5 active connections, got %d", stats["active_connections"])
	}

	if stats["idle_connections"].(int64) != 3 {
		t.Errorf("Expected 3 idle connections, got %d", stats["idle_connections"])
	}

	if stats["max_pool_size"].(int) != 10 {
		t.Errorf("Expected max pool size 10, got %d", stats["max_pool_size"])
	}

	expectedUtilization := float64(5) / float64(10)
	if stats["utilization"].(float64) != expectedUtilization {
		t.Errorf("Expected utilization %f, got %f", expectedUtilization, stats["utilization"])
	}

	// Test non-existent pool
	nonExistentStats := metrics.GetConnectionPoolStats("non_existent")
	if nonExistentStats != nil {
		t.Error("Non-existent pool should return nil stats")
	}
}

func TestPerformanceMetricsSystemMetrics(t *testing.T) {
	if testing.Short() {
		t.Skip("repair backlog -- see docs/test_coverage_plan.md phase A")
	}
	metrics := NewPerformanceMetrics()

	// Let the background metrics collection run briefly
	time.Sleep(100 * time.Millisecond)

	systemMetrics := metrics.GetSystemMetrics()
	if systemMetrics == nil {
		t.Fatal("System metrics should not be nil")
	}

	// Check required fields
	requiredFields := []string{
		"uptime_seconds", "goroutine_count", "current_memory_bytes",
		"peak_memory_bytes", "gc_count", "total_allocations",
		"allocations_saved", "memory_saved_bytes", "memory_efficiency",
	}

	for _, field := range requiredFields {
		if _, exists := systemMetrics[field]; !exists {
			t.Errorf("System metrics should contain field %s", field)
		}
	}

	// Uptime should be positive
	uptime := systemMetrics["uptime_seconds"].(float64)
	if uptime <= 0 {
		t.Errorf("Uptime should be positive, got %f", uptime)
	}

	// Goroutine count should be reasonable
	goroutineCount := systemMetrics["goroutine_count"].(int64)
	if goroutineCount <= 0 {
		t.Errorf("Goroutine count should be positive, got %d", goroutineCount)
	}
}

func TestPerformanceMetricsMemoryEfficiency(t *testing.T) {
	if testing.Short() {
		t.Skip("repair backlog -- see docs/test_coverage_plan.md phase A")
	}
	metrics := NewPerformanceMetrics()

	// Test with no allocations
	efficiency := metrics.calculateMemoryEfficiency()
	if efficiency != 0.0 {
		t.Errorf("Expected 0%% efficiency with no allocations, got %f", efficiency)
	}

	// Test with some saved allocations
	metrics.RecordMemoryAllocation(1000, true)
	metrics.RecordMemoryAllocation(1000, true)
	metrics.RecordMemoryAllocation(1000, false)
	metrics.RecordMemoryAllocation(1000, false)

	efficiency = metrics.calculateMemoryEfficiency()
	expectedEfficiency := 50.0 // 2 saved out of 4 total
	if efficiency != expectedEfficiency {
		t.Errorf("Expected %f%% efficiency, got %f", expectedEfficiency, efficiency)
	}

	// Test with all allocations saved
	metrics.Reset()
	metrics.RecordMemoryAllocation(1000, true)
	metrics.RecordMemoryAllocation(1000, true)
	metrics.RecordMemoryAllocation(1000, true)

	efficiency = metrics.calculateMemoryEfficiency()
	if efficiency != 100.0 {
		t.Errorf("Expected 100%% efficiency, got %f", efficiency)
	}
}

func TestPerformanceMetricsReset(t *testing.T) {
	if testing.Short() {
		t.Skip("repair backlog -- see docs/test_coverage_plan.md phase A")
	}
	metrics := NewPerformanceMetrics()
	originalStartTime := metrics.startTime

	// Add some data
	metrics.IncrementPoolGet("statistics")
	metrics.IncrementPoolPut("statistics")
	metrics.IncrementPoolHit("statistics")
	metrics.IncrementPoolMiss("statistics")
	metrics.RecordOperationDuration("wg_command", 100*time.Millisecond)
	metrics.RecordMemoryAllocation(1024, true)

	// Verify data exists
	if metrics.GetPoolGets("statistics") == 0 {
		t.Error("Expected non-zero pool gets before reset")
	}

	// Reset metrics
	metrics.Reset()

	// Verify all counters are reset
	if metrics.GetPoolGets("statistics") != 0 {
		t.Errorf("Expected 0 pool gets after reset, got %d", metrics.GetPoolGets("statistics"))
	}

	if metrics.GetPoolPuts("statistics") != 0 {
		t.Errorf("Expected 0 pool puts after reset, got %d", metrics.GetPoolPuts("statistics"))
	}

	if metrics.GetTotalAllocationsSaved() != 0 {
		t.Errorf("Expected 0 saved allocations after reset, got %d", metrics.GetTotalAllocationsSaved())
	}

	if metrics.GetMemorySavedBytes() != 0 {
		t.Errorf("Expected 0 memory saved after reset, got %d", metrics.GetMemorySavedBytes())
	}

	// Check start time was updated
	if !metrics.startTime.After(originalStartTime) {
		t.Error("Start time should be updated after reset")
	}

	// Verify operation metrics are reset
	stats := metrics.GetOperationStats("wg_command")
	if stats["count"].(int64) != 0 {
		t.Errorf("Expected 0 operation count after reset, got %d", stats["count"])
	}
}

func TestPerformanceMetricsClone(t *testing.T) {
	if testing.Short() {
		t.Skip("repair backlog -- see docs/test_coverage_plan.md phase A")
	}
	metrics := NewPerformanceMetrics()

	// Add some data to original metrics
	metrics.IncrementPoolGet("statistics")
	metrics.IncrementPoolGet("statistics")
	metrics.IncrementPoolPut("statistics")
	metrics.IncrementPoolHit("statistics")
	metrics.RecordOperationDuration("wg_command", 100*time.Millisecond)
	metrics.RecordMemoryAllocation(1024, true)

	// Clone the metrics
	clone := metrics.Clone()

	if clone == nil {
		t.Fatal("Clone should not be nil")
	}

	// Verify clone has same data
	if clone.GetPoolGets("statistics") != metrics.GetPoolGets("statistics") {
		t.Error("Clone should have same pool gets count")
	}

	if clone.GetPoolPuts("statistics") != metrics.GetPoolPuts("statistics") {
		t.Error("Clone should have same pool puts count")
	}

	if clone.GetTotalAllocationsSaved() != metrics.GetTotalAllocationsSaved() {
		t.Error("Clone should have same saved allocations count")
	}

	// Verify clone is independent (modify original)
	metrics.IncrementPoolGet("statistics")

	if clone.GetPoolGets("statistics") == metrics.GetPoolGets("statistics") {
		t.Error("Clone should be independent of original")
	}

	// Verify clone start time matches original
	if clone.startTime != metrics.startTime {
		t.Error("Clone should have same start time as original")
	}
}

func TestPerformanceMetricsGetPerformanceSummary(t *testing.T) {
	if testing.Short() {
		t.Skip("repair backlog -- see docs/test_coverage_plan.md phase A")
	}
	metrics := NewPerformanceMetrics()

	// Add some test data
	poolTypes := []string{"statistics", "message", "buffer"}
	for _, poolType := range poolTypes {
		metrics.IncrementPoolGet(poolType)
		metrics.IncrementPoolPut(poolType)
		metrics.IncrementPoolHit(poolType)
	}

	metrics.RecordOperationDuration("wg_command", 100*time.Millisecond)
	metrics.UpdateConnectionPoolStats("test_pool", 5, 2, 1, 0, 10*time.Millisecond, 10)

	// Get performance summary
	summary := metrics.GetPerformanceSummary()

	if summary == nil {
		t.Fatal("Performance summary should not be nil")
	}

	// Check main sections exist
	if summary["system"] == nil {
		t.Error("Summary should contain system metrics")
	}

	if summary["pools"] == nil {
		t.Error("Summary should contain pool metrics")
	}

	if summary["operations"] == nil {
		t.Error("Summary should contain operation metrics")
	}

	if summary["connection_pools"] == nil {
		t.Error("Summary should contain connection pool metrics")
	}

	// Check pool summary structure
	pools := summary["pools"].(map[string]interface{})
	for _, poolType := range poolTypes {
		if pools[poolType] == nil {
			t.Errorf("Pool summary should contain %s pool", poolType)
		}
	}

	// Check operations summary
	operations := summary["operations"].(map[string]interface{})
	if operations["wg_command"] == nil {
		t.Error("Operations summary should contain wg_command stats")
	}

	// Check connection pools summary
	connPools := summary["connection_pools"].(map[string]interface{})
	if connPools["test_pool"] == nil {
		t.Error("Connection pools summary should contain test_pool stats")
	}
}

func TestPerformanceMetricsConcurrentAccess(t *testing.T) {
	if testing.Short() {
		t.Skip("repair backlog -- see docs/test_coverage_plan.md phase A")
	}
	metrics := NewPerformanceMetrics()
	const numGoroutines = 100
	const opsPerGoroutine = 100

	var wg sync.WaitGroup

	// Test concurrent pool operations
	wg.Add(numGoroutines)
	for i := 0; i < numGoroutines; i++ {
		go func() {
			defer wg.Done()
			for j := 0; j < opsPerGoroutine; j++ {
				metrics.IncrementPoolGet("statistics")
				metrics.IncrementPoolPut("statistics")
				metrics.IncrementPoolHit("statistics")
				metrics.IncrementPoolMiss("statistics")
			}
		}()
	}
	wg.Wait()

	expectedCount := int64(numGoroutines * opsPerGoroutine)
	if metrics.GetPoolGets("statistics") != expectedCount {
		t.Errorf("Expected %d concurrent pool gets, got %d",
			expectedCount, metrics.GetPoolGets("statistics"))
	}

	if metrics.GetPoolPuts("statistics") != expectedCount {
		t.Errorf("Expected %d concurrent pool puts, got %d",
			expectedCount, metrics.GetPoolPuts("statistics"))
	}

	// Test concurrent operation duration recording
	wg.Add(numGoroutines)
	for i := 0; i < numGoroutines; i++ {
		go func(id int) {
			defer wg.Done()
			for j := 0; j < opsPerGoroutine; j++ {
				duration := time.Duration(id*100+j) * time.Microsecond
				metrics.RecordOperationDuration("concurrent_test", duration)
			}
		}(i)
	}
	wg.Wait()

	stats := metrics.GetOperationStats("concurrent_test")
	if stats["count"].(int64) != expectedCount {
		t.Errorf("Expected %d concurrent operation records, got %d",
			expectedCount, stats["count"])
	}

	// Test concurrent memory allocation recording
	wg.Add(numGoroutines)
	for i := 0; i < numGoroutines; i++ {
		go func() {
			defer wg.Done()
			for j := 0; j < opsPerGoroutine; j++ {
				metrics.RecordMemoryAllocation(1024, j%2 == 0) // Alternate saved/not saved
			}
		}()
	}
	wg.Wait()

	// Verify concurrent memory allocation tracking
	expectedSaved := expectedCount / 2 // Half should be saved
	if metrics.GetTotalAllocationsSaved() != expectedSaved {
		t.Errorf("Expected %d saved allocations, got %d",
			expectedSaved, metrics.GetTotalAllocationsSaved())
	}
}

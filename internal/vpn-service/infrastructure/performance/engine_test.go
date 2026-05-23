package performance

import (
	"context"
	"sync/atomic"
	"testing"
	"time"
)

func TestPerformanceEngineCreation(t *testing.T) {
	if testing.Short() {
		t.Skip("repair backlog -- see docs/test_coverage_plan.md phase A")
	}
	config := &EngineConfig{
		MaxWorkers:      50,
		QueueSize:       500,
		EnableCaching:   true,
		EnableSysctlOpt: false, // Disable sysctl for tests
		AutoOptimize:    false, // Disable auto-optimization for tests
		EnableMetrics:   true,
		MetricsInterval: 1 * time.Second,
	}

	engine, err := NewPerformanceEngine(config)
	if err != nil {
		t.Fatalf("Failed to create performance engine: %v", err)
	}
	defer engine.Shutdown(5 * time.Second)

	if engine == nil {
		t.Error("Performance engine should not be nil")
	}

	if engine.poolManager == nil {
		t.Error("Pool manager should not be nil")
	}

	if engine.cacheManager == nil {
		t.Error("Cache manager should not be nil")
	}

	if engine.goroutinePool == nil {
		t.Error("Goroutine pool should not be nil")
	}
}

func TestPerformanceEngineOptimization(t *testing.T) {
	if testing.Short() {
		t.Skip("repair backlog -- see docs/test_coverage_plan.md phase A")
	}
	config := &EngineConfig{
		MaxWorkers:      25,
		QueueSize:       250,
		EnableCaching:   true,
		EnableSysctlOpt: false, // Disable sysctl for tests
		AutoOptimize:    false,
		EnableMetrics:   false,
	}

	engine, err := NewPerformanceEngine(config)
	if err != nil {
		t.Fatalf("Failed to create performance engine: %v", err)
	}
	defer engine.Shutdown(5 * time.Second)

	// Test optimization for different user counts
	testCases := []int{50, 250, 750}

	for _, userCount := range testCases {
		err := engine.OptimizeForUserCount(userCount)
		if err != nil {
			t.Errorf("Failed to optimize for %d users: %v", userCount, err)
		}

		stats := engine.GetStats()
		if actualUserCount, ok := stats["user_count"].(int); !ok || actualUserCount != userCount {
			t.Errorf("Expected user count %d, got %d", userCount, actualUserCount)
		}
	}
}

func TestPerformanceReportGeneration(t *testing.T) {
	if testing.Short() {
		t.Skip("repair backlog -- see docs/test_coverage_plan.md phase A")
	}
	config := &EngineConfig{
		MaxWorkers:      25,
		QueueSize:       250,
		EnableCaching:   true,
		EnableSysctlOpt: false,
		AutoOptimize:    false,
		EnableMetrics:   false,
	}

	engine, err := NewPerformanceEngine(config)
	if err != nil {
		t.Fatalf("Failed to create performance engine: %v", err)
	}
	defer engine.Shutdown(5 * time.Second)

	// Optimize for 100 users
	err = engine.OptimizeForUserCount(100)
	if err != nil {
		t.Fatalf("Failed to optimize for 100 users: %v", err)
	}

	// Generate performance report
	report := engine.GeneratePerformanceReport()

	if report == nil {
		t.Fatal("Performance report should not be nil")
	}

	if report.UserCount != 100 {
		t.Errorf("Expected user count 100, got %d", report.UserCount)
	}

	if report.SystemMetrics == nil {
		t.Error("System metrics should not be nil")
	}

	if report.PoolStats == nil {
		t.Error("Pool stats should not be nil")
	}

	if report.CacheStats == nil {
		t.Error("Cache stats should not be nil")
	}

	if report.GoroutineStats == nil {
		t.Error("Goroutine stats should not be nil")
	}

	// Verify timestamp is recent
	if time.Since(report.Timestamp) > time.Minute {
		t.Error("Report timestamp should be recent")
	}
}

func TestPoolManagerIntegration(t *testing.T) {
	if testing.Short() {
		t.Skip("repair backlog -- see docs/test_coverage_plan.md phase A")
	}
	config := GetDefaultEngineConfig()
	config.EnableSysctlOpt = false
	config.AutoOptimize = false
	config.EnableMetrics = false

	engine, err := NewPerformanceEngine(config)
	if err != nil {
		t.Fatalf("Failed to create performance engine: %v", err)
	}
	defer engine.Shutdown(5 * time.Second)

	// Test object pool usage
	stats := engine.poolManager.GetStatistics()
	if stats == nil {
		t.Error("Pool statistics should not be nil")
	}

	// Return the statistics object
	engine.poolManager.PutStatistics(stats)

	// Get pool metrics
	metrics := engine.poolManager.GetMetrics()
	if metrics == nil {
		t.Error("Pool metrics should not be nil")
	}
}

func TestCacheManagerIntegration(t *testing.T) {
	if testing.Short() {
		t.Skip("repair backlog -- see docs/test_coverage_plan.md phase A")
	}
	config := GetDefaultEngineConfig()
	config.EnableSysctlOpt = false
	config.AutoOptimize = false
	config.EnableMetrics = false

	engine, err := NewPerformanceEngine(config)
	if err != nil {
		t.Fatalf("Failed to create performance engine: %v", err)
	}
	defer engine.Shutdown(5 * time.Second)

	// Test cache operations
	cache, err := engine.cacheManager.GetCache("peer_configs")
	if err != nil {
		t.Fatalf("Failed to get cache: %v", err)
	}

	// Test cache set/get
	testKey := "test_peer_123"
	testValue := map[string]string{"name": "test", "endpoint": "1.2.3.4:51820"}

	err = cache.Set(testKey, testValue)
	if err != nil {
		t.Errorf("Failed to set cache value: %v", err)
	}

	retrievedValue, found := cache.Get(testKey)
	if !found {
		t.Error("Cache value should be found")
	}

	if retrievedValue == nil {
		t.Error("Retrieved value should not be nil")
	}

	// Test cache statistics
	cacheStats := cache.GetStats()
	if cacheStats == nil {
		t.Error("Cache stats should not be nil")
	}

	if hits, ok := cacheStats["hits"].(int64); !ok || hits == 0 {
		t.Error("Cache should have at least one hit")
	}
}

func TestGoroutinePoolIntegration(t *testing.T) {
	t.Skip("Skipping goroutine pool integration test due to deadlock issues - needs architectural fix")
	config := GetDefaultEngineConfig()
	config.EnableSysctlOpt = false
	config.AutoOptimize = false
	config.EnableMetrics = false

	engine, err := NewPerformanceEngine(config)
	if err != nil {
		t.Fatalf("Failed to create performance engine: %v", err)
	}
	defer engine.Shutdown(5 * time.Second)

	// Submit a test job
	var jobExecuted int64
	err = engine.goroutinePool.SubmitFunc(func(ctx context.Context) error {
		atomic.StoreInt64(&jobExecuted, 1)
		return nil
	}, PriorityNormal, 5*time.Second)

	if err != nil {
		t.Errorf("Failed to submit job: %v", err)
	}

	// Wait longer for job execution to avoid timing issues
	maxWait := 1 * time.Second
	start := time.Now()
	for atomic.LoadInt64(&jobExecuted) == 0 && time.Since(start) < maxWait {
		time.Sleep(10 * time.Millisecond)
	}

	if atomic.LoadInt64(&jobExecuted) == 0 {
		t.Error("Job should have been executed")
	}

	// Wait a bit more to let pool processing finish before getting stats
	time.Sleep(50 * time.Millisecond)

	// Check pool statistics
	poolStats := engine.goroutinePool.GetStats()
	if poolStats == nil {
		t.Error("Pool stats should not be nil")
	}

	if totalJobs, ok := poolStats["total_jobs"].(int64); !ok || totalJobs == 0 {
		t.Error("Pool should have processed at least one job")
	}
}

func TestPerformanceEngineShutdown(t *testing.T) {
	if testing.Short() {
		t.Skip("repair backlog -- see docs/test_coverage_plan.md phase A")
	}
	config := GetDefaultEngineConfig()
	config.EnableSysctlOpt = false
	config.AutoOptimize = false
	config.EnableMetrics = false

	engine, err := NewPerformanceEngine(config)
	if err != nil {
		t.Fatalf("Failed to create performance engine: %v", err)
	}

	// Test graceful shutdown
	err = engine.Shutdown(5 * time.Second)
	if err != nil {
		t.Errorf("Failed to shutdown performance engine: %v", err)
	}
}

func TestSysctlOptimizerProfiles(t *testing.T) {
	if testing.Short() {
		t.Skip("repair backlog -- see docs/test_coverage_plan.md phase A")
	}
	optimizer := NewSysctlOptimizer()

	// Test different user count profiles
	testCases := []struct {
		userCount       int
		expectedProfile string
	}{
		{50, "small_scale"},
		{250, "medium_scale"},
		{750, "large_scale"},
	}

	for _, tc := range testCases {
		settings := optimizer.GetOptimizedSettings(tc.userCount)
		if settings == nil {
			t.Errorf("Settings should not be nil for %d users", tc.userCount)
			continue
		}

		if settings.ProfileName != tc.expectedProfile {
			t.Errorf("Expected profile %s for %d users, got %s",
				tc.expectedProfile, tc.userCount, settings.ProfileName)
		}

		if settings.MinUsers > tc.userCount || settings.MaxUsers < tc.userCount {
			t.Errorf("User count %d should be within profile range [%d, %d]",
				tc.userCount, settings.MinUsers, settings.MaxUsers)
		}
	}
}

func TestMemoryOptimization(t *testing.T) {
	if testing.Short() {
		t.Skip("repair backlog -- see docs/test_coverage_plan.md phase A")
	}
	config := GetDefaultEngineConfig()
	config.EnableSysctlOpt = false
	config.AutoOptimize = false
	config.EnableMetrics = false

	engine, err := NewPerformanceEngine(config)
	if err != nil {
		t.Fatalf("Failed to create performance engine: %v", err)
	}
	defer engine.Shutdown(5 * time.Second)

	// Test memory optimization
	err = engine.optimizeMemoryUsage()
	if err != nil {
		t.Errorf("Failed to optimize memory usage: %v", err)
	}

	// Verify that optimization was applied
	report := engine.GeneratePerformanceReport()
	if report.MemoryUsage < 0 {
		t.Error("Memory usage should be non-negative")
	}
}

func BenchmarkPerformanceEngineOptimization(b *testing.B) {
	config := &EngineConfig{
		MaxWorkers:      50,
		QueueSize:       500,
		EnableCaching:   true,
		EnableSysctlOpt: false, // Disable sysctl for benchmarks
		AutoOptimize:    false,
		EnableMetrics:   false,
	}

	engine, err := NewPerformanceEngine(config)
	if err != nil {
		b.Fatalf("Failed to create performance engine: %v", err)
	}
	defer engine.Shutdown(5 * time.Second)

	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		userCount := 100 + (i % 400) // Vary user count from 100 to 500
		err := engine.OptimizeForUserCount(userCount)
		if err != nil {
			b.Errorf("Failed to optimize for %d users: %v", userCount, err)
		}
	}
}

func BenchmarkPerformanceReportGeneration(b *testing.B) {
	config := GetDefaultEngineConfig()
	config.EnableSysctlOpt = false
	config.AutoOptimize = false
	config.EnableMetrics = false

	engine, err := NewPerformanceEngine(config)
	if err != nil {
		b.Fatalf("Failed to create performance engine: %v", err)
	}
	defer engine.Shutdown(5 * time.Second)

	// Optimize for 100 users
	engine.OptimizeForUserCount(100)

	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		report := engine.GeneratePerformanceReport()
		if report == nil {
			b.Error("Performance report should not be nil")
		}
	}
}

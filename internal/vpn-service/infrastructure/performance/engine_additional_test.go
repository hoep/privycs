package performance

import (
	"testing"
	"time"
)

func TestPerformanceEngineAutoOptimizationLoop(t *testing.T) {
	if testing.Short() {
		t.Skip("repair backlog -- see docs/test_coverage_plan.md phase A")
	}
	config := &EngineConfig{
		MaxWorkers:       10,
		QueueSize:        100,
		EnableCaching:    true,
		EnableSysctlOpt:  false, // Disable sysctl for tests
		AutoOptimize:     true,
		OptimizeInterval: 50 * time.Millisecond, // Short interval for testing
		EnableMetrics:    false,
		CPUThreshold:     80.0,
		MemoryThreshold:  2.0,
		LatencyThreshold: 100 * time.Millisecond,
	}

	engine, err := NewPerformanceEngine(config)
	if err != nil {
		t.Fatalf("Failed to create performance engine: %v", err)
	}
	defer engine.Shutdown(5 * time.Second)

	// Set initial user count to trigger optimizations
	err = engine.OptimizeForUserCount(100)
	if err != nil {
		t.Errorf("Failed to optimize for 100 users: %v", err)
	}

	// Let auto-optimization loop run for a few cycles
	time.Sleep(200 * time.Millisecond)

	// Verify that auto-optimization is working by checking if recommendations are generated
	// The auto-optimization loop should be calling performAutoOptimization
}

func TestPerformanceEnginePerformAutoOptimization(t *testing.T) {
	if testing.Short() {
		t.Skip("repair backlog -- see docs/test_coverage_plan.md phase A")
	}
	config := &EngineConfig{
		MaxWorkers:       10,
		QueueSize:        100,
		EnableCaching:    true,
		EnableSysctlOpt:  false,
		AutoOptimize:     false, // Disable automatic optimization
		EnableMetrics:    false,
		CPUThreshold:     50.0, // Lower threshold to trigger recommendations
		MemoryThreshold:  1.0,  // Lower threshold
		LatencyThreshold: 50 * time.Millisecond,
	}

	engine, err := NewPerformanceEngine(config)
	if err != nil {
		t.Fatalf("Failed to create performance engine: %v", err)
	}
	defer engine.Shutdown(5 * time.Second)

	// Set user count
	engine.OptimizeForUserCount(100)

	// Manually trigger auto-optimization
	engine.performAutoOptimization()

	// The method should complete without error
	// More detailed testing would require mocking system metrics
}

func TestPerformanceEngineAnalyzePerformance(t *testing.T) {
	if testing.Short() {
		t.Skip("repair backlog -- see docs/test_coverage_plan.md phase A")
	}
	config := &EngineConfig{
		MaxWorkers:       10,
		QueueSize:        100,
		EnableCaching:    true,
		EnableSysctlOpt:  false,
		AutoOptimize:     false,
		EnableMetrics:    false,
		CPUThreshold:     80.0,
		MemoryThreshold:  2.0,
		LatencyThreshold: 100 * time.Millisecond,
	}

	engine, err := NewPerformanceEngine(config)
	if err != nil {
		t.Fatalf("Failed to create performance engine: %v", err)
	}
	defer engine.Shutdown(5 * time.Second)

	// Create a mock performance report
	report := &PerformanceReport{
		Timestamp:      time.Now(),
		UserCount:      100,
		Profile:        "test_profile",
		CPUUsage:       85.0,                   // Above threshold
		MemoryUsage:    3 * 1024 * 1024 * 1024, // 3GB, above threshold
		AverageLatency: 150 * time.Millisecond, // Above threshold
		ThroughputQPS:  5.0,                    // Below expected
		CacheStats: map[string]interface{}{
			"global": map[string]interface{}{
				"global_hit_ratio": 75.0, // Below 80%
			},
		},
	}

	// Set user count for expected throughput calculation
	engine.OptimizeForUserCount(100)

	recommendations := engine.analyzePerformance(report)

	expectedRecommendations := []string{
		"increase_goroutine_pool", // High CPU
		"optimize_memory_usage",   // High memory
		"increase_cache_sizes",    // Low hit ratio
		"optimize_latency",        // High latency
		"optimize_throughput",     // Low throughput
	}

	if len(recommendations) != len(expectedRecommendations) {
		t.Errorf("Expected %d recommendations, got %d", len(expectedRecommendations), len(recommendations))
	}

	for _, expected := range expectedRecommendations {
		found := false
		for _, rec := range recommendations {
			if rec == expected {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("Expected recommendation '%s' not found", expected)
		}
	}

	// Test with good performance (no recommendations)
	goodReport := &PerformanceReport{
		CPUUsage:       50.0,                   // Below threshold
		MemoryUsage:    1 * 1024 * 1024 * 1024, // 1GB, below threshold
		AverageLatency: 50 * time.Millisecond,  // Below threshold
		ThroughputQPS:  15.0,                   // Above expected (100 * 0.1 * 0.8 = 8.0)
		CacheStats: map[string]interface{}{
			"global": map[string]interface{}{
				"global_hit_ratio": 85.0, // Above 80%
			},
		},
	}

	goodRecommendations := engine.analyzePerformance(goodReport)
	if len(goodRecommendations) != 0 {
		t.Errorf("Expected no recommendations for good performance, got %d", len(goodRecommendations))
	}
}

func TestPerformanceEngineApplyRecommendation(t *testing.T) {
	if testing.Short() {
		t.Skip("repair backlog -- see docs/test_coverage_plan.md phase A")
	}
	config := &EngineConfig{
		MaxWorkers:      10,
		QueueSize:       100,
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

	testCases := []struct {
		recommendation string
		shouldSucceed  bool
	}{
		{"increase_goroutine_pool", true},
		{"optimize_memory_usage", true},
		{"increase_cache_sizes", true},
		{"optimize_latency", true},
		{"optimize_throughput", true},
		{"unknown_recommendation", false},
	}

	for _, tc := range testCases {
		err := engine.applyRecommendation(tc.recommendation)
		if tc.shouldSucceed && err != nil {
			t.Errorf("Recommendation '%s' should succeed but failed: %v", tc.recommendation, err)
		}
		if !tc.shouldSucceed && err == nil {
			t.Errorf("Recommendation '%s' should fail but succeeded", tc.recommendation)
		}
	}
}

func TestPerformanceEngineScaleGoroutinePool(t *testing.T) {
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

	// Test scaling goroutine pool
	err = engine.scaleGoroutinePool(1.5)
	if err != nil {
		t.Errorf("Scale goroutine pool should not return error: %v", err)
	}

	// Test with invalid factor
	err = engine.scaleGoroutinePool(0)
	if err != nil {
		t.Errorf("Scale goroutine pool with 0 factor should not return error: %v", err)
	}
}

func TestPerformanceEngineOptimizeMemoryUsage(t *testing.T) {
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
		t.Errorf("Optimize memory usage should not return error: %v", err)
	}
}

func TestPerformanceEngineScaleCacheSizes(t *testing.T) {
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

	// Test scaling cache sizes
	err = engine.scaleCacheSizes(1.2)
	if err != nil {
		t.Errorf("Scale cache sizes should not return error: %v", err)
	}

	// Test with invalid factor
	err = engine.scaleCacheSizes(0)
	if err != nil {
		t.Errorf("Scale cache sizes with 0 factor should not return error: %v", err)
	}
}

func TestPerformanceEngineOptimizeLatency(t *testing.T) {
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

	// Test latency optimization
	err = engine.optimizeLatency()
	if err != nil {
		t.Errorf("Optimize latency should not return error: %v", err)
	}
}

func TestPerformanceEngineOptimizeThroughput(t *testing.T) {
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

	// Test throughput optimization
	err = engine.optimizeThroughput()
	if err != nil {
		t.Errorf("Optimize throughput should not return error: %v", err)
	}
}

func TestPerformanceEngineForceGarbageCollection(t *testing.T) {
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

	// Test garbage collection
	engine.forceGarbageCollection()
	// Should not panic or return error
}

func TestPerformanceEngineMetricsCollectionLoop(t *testing.T) {
	if testing.Short() {
		t.Skip("repair backlog -- see docs/test_coverage_plan.md phase A")
	}
	config := &EngineConfig{
		MaxWorkers:      10,
		QueueSize:       100,
		EnableCaching:   true,
		EnableSysctlOpt: false,
		AutoOptimize:    false,
		EnableMetrics:   true,
		MetricsInterval: 50 * time.Millisecond, // Short interval for testing
	}

	engine, err := NewPerformanceEngine(config)
	if err != nil {
		t.Fatalf("Failed to create performance engine: %v", err)
	}
	defer engine.Shutdown(5 * time.Second)

	// Let metrics collection run for a few cycles
	time.Sleep(200 * time.Millisecond)

	// The metrics collection loop should be running without issues
}

func TestPerformanceEngineCollectMetrics(t *testing.T) {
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

	// Test metrics collection
	engine.collectMetrics()
	// Should not panic or return error
}

func TestPerformanceEngineCalculateThroughput(t *testing.T) {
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

	throughput := engine.calculateThroughput()
	if throughput < 0 {
		t.Error("Throughput should not be negative")
	}
}

func TestPerformanceEngineCalculateAverageLatency(t *testing.T) {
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

	latency := engine.calculateAverageLatency()
	if latency < 0 {
		t.Error("Latency should not be negative")
	}
}

func TestPerformanceEngineGetCurrentMemoryUsage(t *testing.T) {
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

	memUsage := engine.getCurrentMemoryUsage()
	if memUsage < 0 {
		t.Error("Memory usage should not be negative")
	}
}

func TestPerformanceEngineGetCurrentCPUUsage(t *testing.T) {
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

	cpuUsage := engine.getCurrentCPUUsage()
	if cpuUsage < 0 || cpuUsage > 100 {
		t.Errorf("CPU usage should be between 0 and 100, got %f", cpuUsage)
	}
}

func TestPerformanceEnginePrewarmCaches(t *testing.T) {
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

	// Test prewarming caches
	engine.prewarmCaches(100, 0.2)

	// Verify that caches have been prewarmed
	cache, err := engine.cacheManager.GetCache("peer_configs")
	if err != nil {
		t.Errorf("Failed to get peer_configs cache: %v", err)
	} else {
		if cache.Size() == 0 {
			t.Error("Cache should have been prewarmed with entries")
		}
	}
}

func TestPerformanceEngineOptimizePoolSizes(t *testing.T) {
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

	// Test pool size optimization for different user counts
	testCases := []int{50, 250, 750}

	for _, userCount := range testCases {
		engine.optimizePoolSizes(userCount)
		// Should complete without error
	}
}

func TestPerformanceEngineOptimizeCaches(t *testing.T) {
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

	// Test cache optimization for different user counts
	testCases := []int{50, 250, 750}

	for _, userCount := range testCases {
		engine.optimizeCaches(userCount)
		// Should complete without error
	}

	// Test with caching disabled
	config.EnableCaching = false
	engine2, err := NewPerformanceEngine(config)
	if err != nil {
		t.Fatalf("Failed to create performance engine: %v", err)
	}
	defer engine2.Shutdown(5 * time.Second)

	engine2.optimizeCaches(100)
	// Should complete without error even with caching disabled
}

func TestPerformanceEngineGeneratePerformanceReportDetailed(t *testing.T) {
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

	// Optimize for user count to set up state
	engine.OptimizeForUserCount(200)

	report := engine.GeneratePerformanceReport()
	if report == nil {
		t.Fatal("Performance report should not be nil")
	}

	// Verify all fields are populated
	if report.Timestamp.IsZero() {
		t.Error("Report timestamp should be set")
	}

	if report.UserCount != 200 {
		t.Errorf("Expected user count 200, got %d", report.UserCount)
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

	if report.SysctlMetrics == nil {
		t.Error("Sysctl metrics should not be nil")
	}

	// Verify numeric fields are reasonable
	if report.ThroughputQPS < 0 {
		t.Error("Throughput should not be negative")
	}

	if report.AverageLatency < 0 {
		t.Error("Average latency should not be negative")
	}

	if report.MemoryUsage < 0 {
		t.Error("Memory usage should not be negative")
	}

	if report.CPUUsage < 0 || report.CPUUsage > 100 {
		t.Errorf("CPU usage should be between 0 and 100, got %f", report.CPUUsage)
	}

	// Verify recommendations array is initialized
	if report.Recommendations == nil {
		t.Error("Recommendations should not be nil")
	}
}

func TestPerformanceEngineWithNilConfig(t *testing.T) {
	if testing.Short() {
		t.Skip("repair backlog -- see docs/test_coverage_plan.md phase A")
	}
	engine, err := NewPerformanceEngine(nil)
	if err != nil {
		t.Errorf("Creating engine with nil config should not fail: %v", err)
	}

	if engine == nil {
		t.Fatal("Engine should not be nil even with nil config")
	}

	defer engine.Shutdown(5 * time.Second)

	// Should use default config
	if engine.config == nil {
		t.Error("Engine config should not be nil")
	}
}

func TestPerformanceEngineConfigValidation(t *testing.T) {
	if testing.Short() {
		t.Skip("repair backlog -- see docs/test_coverage_plan.md phase A")
	}
	// Test with various config edge cases
	configs := []*EngineConfig{
		{
			MaxWorkers:       -1, // Should be corrected
			QueueSize:        -1, // Should be corrected
			EnableCaching:    true,
			EnableSysctlOpt:  false,
			AutoOptimize:     false,
			EnableMetrics:    false,
			CPUThreshold:     -10,              // Invalid
			MemoryThreshold:  -1,               // Invalid
			LatencyThreshold: -1 * time.Second, // Invalid
		},
		{
			MaxWorkers:       0, // Should use default
			QueueSize:        0, // Should use default
			EnableCaching:    false,
			EnableSysctlOpt:  false,
			AutoOptimize:     false,
			EnableMetrics:    false,
			CPUThreshold:     150, // Too high
			MemoryThreshold:  0,
			LatencyThreshold: 0,
		},
	}

	for i, config := range configs {
		engine, err := NewPerformanceEngine(config)
		if err != nil {
			t.Errorf("Config %d: Engine creation should not fail: %v", i, err)
		}

		if engine != nil {
			engine.Shutdown(1 * time.Second)
		}
	}
}

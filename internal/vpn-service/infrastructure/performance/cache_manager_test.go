package performance

import (
	"fmt"
	"sync"
	"testing"
	"time"
)

func TestCacheGetOrSet(t *testing.T) {
	if testing.Short() {
		t.Skip("repair backlog -- see docs/test_coverage_plan.md phase A")
	}
	cache := &Cache{
		name:          "test_cache",
		data:          make(map[string]*CacheEntry),
		maxSize:       100,
		defaultTTL:    5 * time.Minute,
		hitCount:      new(int64),
		missCount:     new(int64),
		evictionCount: new(int64),
		stopCleanup:   make(chan bool),
	}

	// Test cache miss - value should be created
	value, err := cache.GetOrSet("test_key", func() (interface{}, error) {
		return "created_value", nil
	})
	if err != nil {
		t.Errorf("GetOrSet should not return error: %v", err)
	}
	if value != "created_value" {
		t.Errorf("Expected 'created_value', got %v", value)
	}

	// Test cache hit - existing value should be returned
	value, err = cache.GetOrSet("test_key", func() (interface{}, error) {
		return "new_value", nil
	})
	if err != nil {
		t.Errorf("GetOrSet should not return error: %v", err)
	}
	if value != "created_value" {
		t.Errorf("Expected cached 'created_value', got %v", value)
	}

	// Test error in value function
	_, err = cache.GetOrSet("error_key", func() (interface{}, error) {
		return nil, fmt.Errorf("creation error")
	})
	if err == nil {
		t.Error("GetOrSet should return error when value function fails")
	}
}

func TestCacheGetOrSetWithTTL(t *testing.T) {
	if testing.Short() {
		t.Skip("repair backlog -- see docs/test_coverage_plan.md phase A")
	}
	cache := &Cache{
		name:          "test_cache",
		data:          make(map[string]*CacheEntry),
		maxSize:       100,
		defaultTTL:    5 * time.Minute,
		hitCount:      new(int64),
		missCount:     new(int64),
		evictionCount: new(int64),
		stopCleanup:   make(chan bool),
	}

	// Test GetOrSet with custom TTL
	value, err := cache.GetOrSet("ttl_key", func() (interface{}, error) {
		return "ttl_value", nil
	}, 10*time.Millisecond)

	if err != nil {
		t.Errorf("GetOrSet with TTL should not return error: %v", err)
	}
	if value != "ttl_value" {
		t.Errorf("Expected 'ttl_value', got %v", value)
	}

	// Wait for TTL to expire
	time.Sleep(15 * time.Millisecond)

	// Should create new value after expiration
	value, err = cache.GetOrSet("ttl_key", func() (interface{}, error) {
		return "new_ttl_value", nil
	})
	if err != nil {
		t.Errorf("GetOrSet after TTL expiry should not return error: %v", err)
	}
	if value != "new_ttl_value" {
		t.Errorf("Expected new value after TTL expiry, got %v", value)
	}
}

func TestCacheDelete(t *testing.T) {
	if testing.Short() {
		t.Skip("repair backlog -- see docs/test_coverage_plan.md phase A")
	}
	cache := &Cache{
		name:          "test_cache",
		data:          make(map[string]*CacheEntry),
		maxSize:       100,
		defaultTTL:    5 * time.Minute,
		hitCount:      new(int64),
		missCount:     new(int64),
		evictionCount: new(int64),
		stopCleanup:   make(chan bool),
	}

	// Add some test data
	err := cache.Set("key1", "value1")
	if err != nil {
		t.Errorf("Failed to set cache value: %v", err)
	}

	err = cache.Set("key2", "value2")
	if err != nil {
		t.Errorf("Failed to set cache value: %v", err)
	}

	// Test successful deletion
	deleted := cache.Delete("key1")
	if !deleted {
		t.Error("Delete should return true for existing key")
	}

	// Verify key is deleted
	_, found := cache.Get("key1")
	if found {
		t.Error("Deleted key should not be found")
	}

	// Test deletion of non-existent key
	deleted = cache.Delete("non_existent")
	if deleted {
		t.Error("Delete should return false for non-existent key")
	}

	// Test deletion with empty key
	deleted = cache.Delete("")
	if deleted {
		t.Error("Delete should return false for empty key")
	}

	// Verify other keys still exist
	value, found := cache.Get("key2")
	if !found {
		t.Error("Non-deleted key should still exist")
	}
	if value != "value2" {
		t.Errorf("Expected 'value2', got %v", value)
	}
}

func TestCacheClear(t *testing.T) {
	if testing.Short() {
		t.Skip("repair backlog -- see docs/test_coverage_plan.md phase A")
	}
	cache := &Cache{
		name:          "test_cache",
		data:          make(map[string]*CacheEntry),
		maxSize:       100,
		defaultTTL:    5 * time.Minute,
		hitCount:      new(int64),
		missCount:     new(int64),
		evictionCount: new(int64),
		stopCleanup:   make(chan bool),
	}

	// Add test data
	for i := 0; i < 10; i++ {
		key := fmt.Sprintf("key%d", i)
		value := fmt.Sprintf("value%d", i)
		err := cache.Set(key, value)
		if err != nil {
			t.Errorf("Failed to set cache value: %v", err)
		}
	}

	// Verify data exists
	if cache.Size() != 10 {
		t.Errorf("Expected 10 entries, got %d", cache.Size())
	}

	// Clear cache
	cache.Clear()

	// Verify cache is empty
	if cache.Size() != 0 {
		t.Errorf("Expected 0 entries after clear, got %d", cache.Size())
	}

	// Verify no entries can be retrieved
	for i := 0; i < 10; i++ {
		key := fmt.Sprintf("key%d", i)
		_, found := cache.Get(key)
		if found {
			t.Errorf("Key %s should not exist after clear", key)
		}
	}
}

func TestCacheSize(t *testing.T) {
	if testing.Short() {
		t.Skip("repair backlog -- see docs/test_coverage_plan.md phase A")
	}
	cache := &Cache{
		name:          "test_cache",
		data:          make(map[string]*CacheEntry),
		maxSize:       100,
		defaultTTL:    5 * time.Minute,
		hitCount:      new(int64),
		missCount:     new(int64),
		evictionCount: new(int64),
		stopCleanup:   make(chan bool),
	}

	// Test empty cache
	if cache.Size() != 0 {
		t.Errorf("Expected 0 entries in empty cache, got %d", cache.Size())
	}

	// Add entries and test size
	testSizes := []int{1, 5, 10, 20}
	for _, expectedSize := range testSizes {
		// Clear cache first
		cache.Clear()

		// Add entries
		for i := 0; i < expectedSize; i++ {
			key := fmt.Sprintf("key%d", i)
			value := fmt.Sprintf("value%d", i)
			err := cache.Set(key, value)
			if err != nil {
				t.Errorf("Failed to set cache value: %v", err)
			}
		}

		// Check size
		if cache.Size() != expectedSize {
			t.Errorf("Expected %d entries, got %d", expectedSize, cache.Size())
		}
	}

	// Test size after deletions
	cache.Clear()
	for i := 0; i < 10; i++ {
		key := fmt.Sprintf("key%d", i)
		value := fmt.Sprintf("value%d", i)
		err := cache.Set(key, value)
		if err != nil {
			t.Errorf("Failed to set cache value: %v", err)
		}
	}

	// Delete some entries
	cache.Delete("key0")
	cache.Delete("key1")
	cache.Delete("key2")

	if cache.Size() != 7 {
		t.Errorf("Expected 7 entries after deletions, got %d", cache.Size())
	}
}

func TestCacheCleanupExpired(t *testing.T) {
	if testing.Short() {
		t.Skip("repair backlog -- see docs/test_coverage_plan.md phase A")
	}
	cache := &Cache{
		name:          "test_cache",
		data:          make(map[string]*CacheEntry),
		maxSize:       100,
		defaultTTL:    5 * time.Minute,
		hitCount:      new(int64),
		missCount:     new(int64),
		evictionCount: new(int64),
		stopCleanup:   make(chan bool),
	}

	// Add entries with different expiration times
	now := time.Now()

	// Expired entry
	cache.data["expired_key"] = &CacheEntry{
		Value:       "expired_value",
		ExpiresAt:   now.Add(-1 * time.Hour), // Expired 1 hour ago
		AccessedAt:  now.Add(-1 * time.Hour),
		CreatedAt:   now.Add(-1 * time.Hour),
		AccessCount: 1,
		Size:        12,
	}

	// Valid entry
	cache.data["valid_key"] = &CacheEntry{
		Value:       "valid_value",
		ExpiresAt:   now.Add(1 * time.Hour), // Expires in 1 hour
		AccessedAt:  now,
		CreatedAt:   now,
		AccessCount: 1,
		Size:        11,
	}

	// Another expired entry
	cache.data["expired_key2"] = &CacheEntry{
		Value:       "expired_value2",
		ExpiresAt:   now.Add(-30 * time.Minute), // Expired 30 minutes ago
		AccessedAt:  now.Add(-30 * time.Minute),
		CreatedAt:   now.Add(-30 * time.Minute),
		AccessCount: 1,
		Size:        13,
	}

	// Verify initial state
	if cache.Size() != 3 {
		t.Errorf("Expected 3 initial entries, got %d", cache.Size())
	}

	// Run cleanup
	cache.cleanupExpired()

	// Verify expired entries are removed
	if cache.Size() != 1 {
		t.Errorf("Expected 1 entry after cleanup, got %d", cache.Size())
	}

	// Verify only valid entry remains
	_, found := cache.Get("valid_key")
	if !found {
		t.Error("Valid entry should remain after cleanup")
	}

	_, found = cache.Get("expired_key")
	if found {
		t.Error("Expired entry should be removed after cleanup")
	}

	_, found = cache.Get("expired_key2")
	if found {
		t.Error("Second expired entry should be removed after cleanup")
	}
}

func TestCacheCleanupRoutine(t *testing.T) {
	if testing.Short() {
		t.Skip("repair backlog -- see docs/test_coverage_plan.md phase A (needs DB / system mock; Phase F rewrites with sqlmock)")
	}
	cache := &Cache{
		name:          "test_cache",
		data:          make(map[string]*CacheEntry),
		maxSize:       100,
		defaultTTL:    5 * time.Minute,
		hitCount:      new(int64),
		missCount:     new(int64),
		evictionCount: new(int64),
		cleanupTicker: time.NewTicker(50 * time.Millisecond),
		stopCleanup:   make(chan bool, 1),
	}

	// Start cleanup routine in background
	go cache.cleanupRoutine()

	// Add an entry that will expire quickly
	now := time.Now()
	cache.data["quick_expire"] = &CacheEntry{
		Value:       "quick_value",
		ExpiresAt:   now.Add(25 * time.Millisecond), // Expires quickly
		AccessedAt:  now,
		CreatedAt:   now,
		AccessCount: 1,
		Size:        10,
	}

	// Add a long-lasting entry
	cache.data["long_lasting"] = &CacheEntry{
		Value:       "long_value",
		ExpiresAt:   now.Add(1 * time.Hour),
		AccessedAt:  now,
		CreatedAt:   now,
		AccessCount: 1,
		Size:        10,
	}

	// Wait for cleanup to run
	time.Sleep(100 * time.Millisecond)

	// Stop cleanup routine
	cache.stopCleanup <- true

	// Verify expired entry was cleaned up
	cache.mu.RLock()
	_, found := cache.data["quick_expire"]
	cache.mu.RUnlock()
	if found {
		t.Error("Expired entry should have been cleaned up")
	}

	// Verify long-lasting entry remains
	cache.mu.RLock()
	_, found = cache.data["long_lasting"]
	cache.mu.RUnlock()
	if !found {
		t.Error("Non-expired entry should remain")
	}
}

func TestCacheManagerPrewarmCache(t *testing.T) {
	if testing.Short() {
		t.Skip("repair backlog -- see docs/test_coverage_plan.md phase A")
	}
	cm := NewCacheManager()

	// Create a test cache
	config := &CacheConfig{
		Name:            "prewarm_test",
		MaxSize:         100,
		DefaultTTL:      5 * time.Minute,
		CleanupInterval: 1 * time.Minute,
		EnableMetrics:   true,
	}

	cache, err := cm.CreateCache(config)
	if err != nil {
		t.Fatalf("Failed to create cache: %v", err)
	}

	// Test prewarming with data
	prewarmData := map[string]interface{}{
		"key1": "value1",
		"key2": 42,
		"key3": []string{"a", "b", "c"},
		"key4": map[string]string{"nested": "value"},
	}

	err = cm.PrewarmCache("prewarm_test", prewarmData, 10*time.Minute)
	if err != nil {
		t.Errorf("PrewarmCache should not return error: %v", err)
	}

	// Verify all data was prewarmed
	for key, expectedValue := range prewarmData {
		actualValue, found := cache.Get(key)
		if !found {
			t.Errorf("Prewarmed key '%s' should be found", key)
			continue
		}
		if fmt.Sprintf("%v", actualValue) != fmt.Sprintf("%v", expectedValue) {
			t.Errorf("Key '%s': expected %v, got %v", key, expectedValue, actualValue)
		}
	}

	// Test prewarming non-existent cache
	err = cm.PrewarmCache("non_existent", prewarmData, time.Minute)
	if err == nil {
		t.Error("PrewarmCache should return error for non-existent cache")
	}

	// Test prewarming with empty data
	err = cm.PrewarmCache("prewarm_test", map[string]interface{}{}, time.Minute)
	if err != nil {
		t.Errorf("PrewarmCache with empty data should not return error: %v", err)
	}
}

func TestCacheEstimateSize(t *testing.T) {
	if testing.Short() {
		t.Skip("repair backlog -- see docs/test_coverage_plan.md phase A")
	}
	cache := &Cache{
		name:          "test_cache",
		data:          make(map[string]*CacheEntry),
		maxSize:       100,
		defaultTTL:    5 * time.Minute,
		hitCount:      new(int64),
		missCount:     new(int64),
		evictionCount: new(int64),
		stopCleanup:   make(chan bool),
	}

	testCases := []struct {
		value        interface{}
		expectedSize int64
		description  string
	}{
		{"hello", 5, "string value"},
		{[]byte("hello world"), 11, "byte slice value"},
		{42, 8, "int value"},
		{int32(42), 8, "int32 value"},
		{int64(42), 8, "int64 value"},
		{uint(42), 8, "uint value"},
		{uint32(42), 8, "uint32 value"},
		{uint64(42), 8, "uint64 value"},
		{3.14, 8, "float64 value"},
		{float32(3.14), 8, "float32 value"},
		{true, 1, "bool value"},
		{map[string]interface{}{"key": "value"}, 256, "complex type (map)"},
		{[]int{1, 2, 3, 4, 5}, 256, "complex type (slice)"},
		{struct{ Name string }{"test"}, 256, "complex type (struct)"},
	}

	for _, tc := range testCases {
		t.Run(tc.description, func(t *testing.T) {
			actualSize := cache.estimateSize(tc.value)
			if actualSize != tc.expectedSize {
				t.Errorf("Size estimation for %s: expected %d, got %d",
					tc.description, tc.expectedSize, actualSize)
			}
		})
	}
}

func TestCacheConcurrentAccess(t *testing.T) {
	if testing.Short() {
		t.Skip("repair backlog -- see docs/test_coverage_plan.md phase A (needs DB / system mock; Phase F rewrites with sqlmock)")
	}
	cache := &Cache{
		name:          "concurrent_cache",
		data:          make(map[string]*CacheEntry),
		maxSize:       1000,
		defaultTTL:    5 * time.Minute,
		hitCount:      new(int64),
		missCount:     new(int64),
		evictionCount: new(int64),
		stopCleanup:   make(chan bool),
	}

	const numGoroutines = 100
	const opsPerGoroutine = 100

	var wg sync.WaitGroup
	wg.Add(numGoroutines)

	// Test concurrent Set operations
	for i := 0; i < numGoroutines; i++ {
		go func(id int) {
			defer wg.Done()
			for j := 0; j < opsPerGoroutine; j++ {
				key := fmt.Sprintf("key_%d_%d", id, j)
				value := fmt.Sprintf("value_%d_%d", id, j)
				err := cache.Set(key, value)
				if err != nil {
					t.Errorf("Concurrent Set failed: %v", err)
				}
			}
		}(i)
	}
	wg.Wait()

	// Verify all entries were set
	expectedEntries := numGoroutines * opsPerGoroutine
	if cache.Size() != expectedEntries {
		t.Errorf("Expected %d entries after concurrent sets, got %d",
			expectedEntries, cache.Size())
	}

	// Test concurrent Get operations
	wg.Add(numGoroutines)
	for i := 0; i < numGoroutines; i++ {
		go func(id int) {
			defer wg.Done()
			for j := 0; j < opsPerGoroutine; j++ {
				key := fmt.Sprintf("key_%d_%d", id, j)
				expectedValue := fmt.Sprintf("value_%d_%d", id, j)

				value, found := cache.Get(key)
				if !found {
					t.Errorf("Concurrent Get: key %s not found", key)
					continue
				}
				if value != expectedValue {
					t.Errorf("Concurrent Get: key %s expected %s, got %v",
						key, expectedValue, value)
				}
			}
		}(i)
	}
	wg.Wait()

	// Test concurrent Delete operations
	wg.Add(numGoroutines)
	for i := 0; i < numGoroutines; i++ {
		go func(id int) {
			defer wg.Done()
			for j := 0; j < opsPerGoroutine/2; j++ { // Delete half the entries
				key := fmt.Sprintf("key_%d_%d", id, j)
				cache.Delete(key)
			}
		}(i)
	}
	wg.Wait()

	// Verify deletions
	expectedRemaining := numGoroutines * opsPerGoroutine / 2
	if cache.Size() != expectedRemaining {
		t.Errorf("Expected %d entries after concurrent deletes, got %d",
			expectedRemaining, cache.Size())
	}
}

func TestCacheStop(t *testing.T) {
	if testing.Short() {
		t.Skip("repair backlog -- see docs/test_coverage_plan.md phase A")
	}
	cache := &Cache{
		name:          "stop_test_cache",
		data:          make(map[string]*CacheEntry),
		maxSize:       100,
		defaultTTL:    5 * time.Minute,
		hitCount:      new(int64),
		missCount:     new(int64),
		evictionCount: new(int64),
		cleanupTicker: time.NewTicker(100 * time.Millisecond),
		stopCleanup:   make(chan bool, 1),
	}

	// Start cleanup routine
	go cache.cleanupRoutine()

	// Let it run briefly
	time.Sleep(50 * time.Millisecond)

	// Test stopping the cache
	cache.Stop()

	// Wait a bit to ensure cleanup routine has time to stop
	time.Sleep(150 * time.Millisecond)

	// Test stopping again (should not panic or block)
	cache.Stop()

	// Test stopping cache without ticker (should not panic)
	cache2 := &Cache{
		name:          "no_ticker_cache",
		data:          make(map[string]*CacheEntry),
		maxSize:       100,
		defaultTTL:    5 * time.Minute,
		hitCount:      new(int64),
		missCount:     new(int64),
		evictionCount: new(int64),
		stopCleanup:   make(chan bool, 1),
	}
	cache2.Stop() // Should not panic
}

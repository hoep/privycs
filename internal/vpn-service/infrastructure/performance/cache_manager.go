package performance

import (
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

// CacheManager provides intelligent caching for frequently accessed data
type CacheManager struct {
	caches        map[string]*Cache
	globalMetrics *CacheMetrics
	mu            sync.RWMutex
}

// Cache represents a single cache instance with TTL and size limits
type Cache struct {
	name          string
	data          map[string]*CacheEntry
	maxSize       int
	defaultTTL    time.Duration
	hitCount      *int64
	missCount     *int64
	evictionCount *int64
	mu            sync.RWMutex
	cleanupTicker *time.Ticker
	stopCleanup   chan bool
}

// CacheEntry represents a cached data entry
type CacheEntry struct {
	Value       interface{}
	ExpiresAt   time.Time
	AccessedAt  time.Time
	CreatedAt   time.Time
	AccessCount int64
	Size        int64 // Estimated size in bytes
}

// CacheMetrics tracks cache performance across all caches
type CacheMetrics struct {
	TotalHits       *int64
	TotalMisses     *int64
	TotalEvictions  *int64
	TotalMemoryUsed *int64
	CacheCount      int
	mu              sync.RWMutex
}

// CacheConfig defines cache configuration
type CacheConfig struct {
	Name            string
	MaxSize         int
	DefaultTTL      time.Duration
	CleanupInterval time.Duration
	EnableMetrics   bool
}

// NewCacheManager creates a new cache manager
func NewCacheManager() *CacheManager {
	return &CacheManager{
		caches:        make(map[string]*Cache),
		globalMetrics: NewCacheMetrics(),
	}
}

// CreateCache creates a new cache instance
func (cm *CacheManager) CreateCache(config *CacheConfig) (*Cache, error) {
	if config == nil {
		return nil, fmt.Errorf("cache config cannot be nil")
	}

	if config.Name == "" {
		return nil, fmt.Errorf("cache name cannot be empty")
	}

	cm.mu.Lock()
	defer cm.mu.Unlock()

	if _, exists := cm.caches[config.Name]; exists {
		return nil, fmt.Errorf("cache %s already exists", config.Name)
	}

	cache := &Cache{
		name:          config.Name,
		data:          make(map[string]*CacheEntry),
		maxSize:       config.MaxSize,
		defaultTTL:    config.DefaultTTL,
		hitCount:      new(int64),
		missCount:     new(int64),
		evictionCount: new(int64),
		stopCleanup:   make(chan bool),
	}

	// Start cleanup routine
	if config.CleanupInterval > 0 {
		cache.cleanupTicker = time.NewTicker(config.CleanupInterval)
		go cache.cleanupRoutine()
	}

	cm.caches[config.Name] = cache
	cm.globalMetrics.CacheCount++

	return cache, nil
}

// GetCache retrieves a cache by name
func (cm *CacheManager) GetCache(name string) (*Cache, error) {
	cm.mu.RLock()
	defer cm.mu.RUnlock()

	cache, exists := cm.caches[name]
	if !exists {
		return nil, fmt.Errorf("cache %s not found", name)
	}

	return cache, nil
}

// CreateDefaultCaches creates commonly used caches
func (cm *CacheManager) CreateDefaultCaches() error {
	defaultCaches := []*CacheConfig{
		{
			Name:            "wireguard_stats",
			MaxSize:         1000,
			DefaultTTL:      30 * time.Second,
			CleanupInterval: 60 * time.Second,
			EnableMetrics:   true,
		},
		{
			Name:            "peer_configs",
			MaxSize:         5000,
			DefaultTTL:      5 * time.Minute,
			CleanupInterval: 2 * time.Minute,
			EnableMetrics:   true,
		},
		{
			Name:            "interface_configs",
			MaxSize:         100,
			DefaultTTL:      10 * time.Minute,
			CleanupInterval: 5 * time.Minute,
			EnableMetrics:   true,
		},
		{
			Name:            "dns_queries",
			MaxSize:         10000,
			DefaultTTL:      60 * time.Second,
			CleanupInterval: 120 * time.Second,
			EnableMetrics:   true,
		},
		{
			Name:            "authentication_tokens",
			MaxSize:         50000,
			DefaultTTL:      15 * time.Minute,
			CleanupInterval: 5 * time.Minute,
			EnableMetrics:   true,
		},
		{
			Name:            "system_metrics",
			MaxSize:         500,
			DefaultTTL:      10 * time.Second,
			CleanupInterval: 30 * time.Second,
			EnableMetrics:   true,
		},
	}

	for _, config := range defaultCaches {
		if _, err := cm.CreateCache(config); err != nil {
			return fmt.Errorf("failed to create cache %s: %w", config.Name, err)
		}
	}

	return nil
}

// Set stores a value in the cache
func (c *Cache) Set(key string, value interface{}, ttl ...time.Duration) error {
	if key == "" {
		return fmt.Errorf("cache key cannot be empty")
	}

	expiration := c.defaultTTL
	if len(ttl) > 0 && ttl[0] > 0 {
		expiration = ttl[0]
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	// Check if we need to evict entries
	if len(c.data) >= c.maxSize {
		c.evictLRU()
	}

	now := time.Now()
	entry := &CacheEntry{
		Value:       value,
		ExpiresAt:   now.Add(expiration),
		AccessedAt:  now,
		CreatedAt:   now,
		AccessCount: 1,
		Size:        c.estimateSize(value),
	}

	c.data[key] = entry
	return nil
}

// Get retrieves a value from the cache
func (c *Cache) Get(key string) (interface{}, bool) {
	if key == "" {
		return nil, false
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	entry, exists := c.data[key]
	if !exists {
		atomic.AddInt64(c.missCount, 1)
		return nil, false
	}

	// Check if entry has expired
	if time.Now().After(entry.ExpiresAt) {
		delete(c.data, key)
		atomic.AddInt64(c.missCount, 1)
		return nil, false
	}

	// Update access statistics
	entry.AccessedAt = time.Now()
	entry.AccessCount++
	atomic.AddInt64(c.hitCount, 1)

	return entry.Value, true
}

// GetOrSet retrieves a value or sets it if it doesn't exist
func (c *Cache) GetOrSet(key string, valueFunc func() (interface{}, error), ttl ...time.Duration) (interface{}, error) {
	// Try to get existing value first
	if value, exists := c.Get(key); exists {
		return value, nil
	}

	// Value doesn't exist, create it
	value, err := valueFunc()
	if err != nil {
		return nil, err
	}

	// Set the value in cache
	if err := c.Set(key, value, ttl...); err != nil {
		return value, err // Return the value anyway, even if caching failed
	}

	return value, nil
}

// Delete removes a value from the cache
func (c *Cache) Delete(key string) bool {
	if key == "" {
		return false
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	if _, exists := c.data[key]; exists {
		delete(c.data, key)
		return true
	}

	return false
}

// Clear removes all entries from the cache
func (c *Cache) Clear() {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.data = make(map[string]*CacheEntry)
}

// Size returns the current number of entries in the cache
func (c *Cache) Size() int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return len(c.data)
}

// GetStats returns cache statistics
func (c *Cache) GetStats() map[string]interface{} {
	c.mu.RLock()
	defer c.mu.RUnlock()

	hits := atomic.LoadInt64(c.hitCount)
	misses := atomic.LoadInt64(c.missCount)
	total := hits + misses

	var hitRatio float64
	if total > 0 {
		hitRatio = float64(hits) / float64(total) * 100
	}

	var totalMemory int64
	for _, entry := range c.data {
		totalMemory += entry.Size
	}

	return map[string]interface{}{
		"name":         c.name,
		"size":         len(c.data),
		"max_size":     c.maxSize,
		"hits":         hits,
		"misses":       misses,
		"hit_ratio":    hitRatio,
		"evictions":    atomic.LoadInt64(c.evictionCount),
		"memory_bytes": totalMemory,
		"utilization":  float64(len(c.data)) / float64(c.maxSize) * 100,
	}
}

// evictLRU evicts the least recently used entry
func (c *Cache) evictLRU() {
	var oldestKey string
	var oldestTime time.Time = time.Now()

	for key, entry := range c.data {
		if entry.AccessedAt.Before(oldestTime) {
			oldestTime = entry.AccessedAt
			oldestKey = key
		}
	}

	if oldestKey != "" {
		delete(c.data, oldestKey)
		atomic.AddInt64(c.evictionCount, 1)
	}
}

// cleanupRoutine removes expired entries
func (c *Cache) cleanupRoutine() {
	for {
		select {
		case <-c.cleanupTicker.C:
			c.cleanupExpired()
		case <-c.stopCleanup:
			c.cleanupTicker.Stop()
			return
		}
	}
}

// cleanupExpired removes all expired entries
func (c *Cache) cleanupExpired() {
	c.mu.Lock()
	defer c.mu.Unlock()

	now := time.Now()
	expiredKeys := make([]string, 0)

	for key, entry := range c.data {
		if now.After(entry.ExpiresAt) {
			expiredKeys = append(expiredKeys, key)
		}
	}

	for _, key := range expiredKeys {
		delete(c.data, key)
	}
}

// estimateSize estimates the memory size of a cached value
func (c *Cache) estimateSize(value interface{}) int64 {
	switch v := value.(type) {
	case string:
		return int64(len(v))
	case []byte:
		return int64(len(v))
	case int, int32, int64, uint, uint32, uint64:
		return 8
	case float32, float64:
		return 8
	case bool:
		return 1
	default:
		// Rough estimate for complex types
		return 256
	}
}

// Stop stops the cache cleanup routine
func (c *Cache) Stop() {
	if c.cleanupTicker != nil {
		select {
		case c.stopCleanup <- true:
		default:
			// Channel might be full or cleanup routine already stopped
		}
	}
}

// NewCacheMetrics creates new cache metrics
func NewCacheMetrics() *CacheMetrics {
	return &CacheMetrics{
		TotalHits:       new(int64),
		TotalMisses:     new(int64),
		TotalEvictions:  new(int64),
		TotalMemoryUsed: new(int64),
		CacheCount:      0,
	}
}

// GetGlobalStats returns global cache statistics
func (cm *CacheManager) GetGlobalStats() map[string]interface{} {
	cm.mu.RLock()
	defer cm.mu.RUnlock()
	return cm.getGlobalStatsLocked()
}

// getGlobalStatsLocked computes global statistics. Caller must hold cm.mu (read or write).
// Internal helper to avoid recursive RLock chains that deadlock against pending writers.
func (cm *CacheManager) getGlobalStatsLocked() map[string]interface{} {
	var totalHits, totalMisses, totalEvictions, totalMemory int64
	var totalSize, totalMaxSize int

	for _, cache := range cm.caches {
		stats := cache.GetStats()
		totalHits += stats["hits"].(int64)
		totalMisses += stats["misses"].(int64)
		totalEvictions += stats["evictions"].(int64)
		totalMemory += stats["memory_bytes"].(int64)
		totalSize += stats["size"].(int)
		totalMaxSize += cache.maxSize
	}

	total := totalHits + totalMisses
	var globalHitRatio float64
	if total > 0 {
		globalHitRatio = float64(totalHits) / float64(total) * 100
	}

	return map[string]interface{}{
		"cache_count":        len(cm.caches),
		"total_entries":      totalSize,
		"total_capacity":     totalMaxSize,
		"global_hits":        totalHits,
		"global_misses":      totalMisses,
		"global_hit_ratio":   globalHitRatio,
		"total_evictions":    totalEvictions,
		"total_memory_bytes": totalMemory,
		"memory_efficiency":  cm.calculateMemoryEfficiencyLocked(),
	}
}

// calculateMemoryEfficiency calculates memory usage efficiency
func (cm *CacheManager) calculateMemoryEfficiency() float64 {
	cm.mu.RLock()
	defer cm.mu.RUnlock()
	return cm.calculateMemoryEfficiencyLocked()
}

// calculateMemoryEfficiencyLocked is the lock-free body. Caller must hold cm.mu.
func (cm *CacheManager) calculateMemoryEfficiencyLocked() float64 {
	var usedCapacity, totalCapacity int

	for _, cache := range cm.caches {
		usedCapacity += len(cache.data)
		totalCapacity += cache.maxSize
	}

	if totalCapacity == 0 {
		return 0.0
	}

	return float64(usedCapacity) / float64(totalCapacity) * 100.0
}

// GetAllCacheStats returns statistics for all caches
func (cm *CacheManager) GetAllCacheStats() map[string]interface{} {
	cm.mu.RLock()
	defer cm.mu.RUnlock()

	allStats := make(map[string]interface{})

	for name, cache := range cm.caches {
		allStats[name] = cache.GetStats()
	}

	allStats["global"] = cm.getGlobalStatsLocked()

	return allStats
}

// Shutdown stops all cache cleanup routines
func (cm *CacheManager) Shutdown() {
	cm.mu.Lock()
	defer cm.mu.Unlock()

	for _, cache := range cm.caches {
		cache.Stop()
	}
}

// PrewarmCache preloads frequently accessed data into cache
func (cm *CacheManager) PrewarmCache(cacheName string, data map[string]interface{}, ttl time.Duration) error {
	cache, err := cm.GetCache(cacheName)
	if err != nil {
		return err
	}

	for key, value := range data {
		if err := cache.Set(key, value, ttl); err != nil {
			return fmt.Errorf("failed to prewarm key %s: %w", key, err)
		}
	}

	return nil
}

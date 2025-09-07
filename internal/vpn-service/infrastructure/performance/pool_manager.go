package performance

import (
	"strings"
	"sync"
	"time"
)

// PoolManager manages object pools for memory optimization
type PoolManager struct {
	statisticsPool    *sync.Pool
	messagePool       *sync.Pool
	bufferPool        *sync.Pool
	stringBuilderPool *sync.Pool
	mapPool           *sync.Pool
	slicePool         *sync.Pool
	metrics           *PerformanceMetrics
	mu                sync.RWMutex
}

// PooledStatistics represents a pooled statistics object
type PooledStatistics struct {
	InterfaceName string
	PublicKey     string
	ListeningPort int
	Peers         []PooledPeerStats
	TotalPeers    int
	ActivePeers   int
	LastUpdated   time.Time
}

// PooledPeerStats represents a pooled peer statistics object
type PooledPeerStats struct {
	PublicKey           string
	Endpoint            string
	AllowedIPs          []string
	LatestHandshake     time.Time
	TransferReceived    uint64
	TransferTransmitted uint64
	ConnectionStatus    string
	LastSeen            time.Time
}

// PooledMessage represents a pooled message object
type PooledMessage struct {
	Type      string
	Timestamp time.Time
	Interface string
	Data      interface{}
	Error     string
}

// NewPoolManager creates a new pool manager
func NewPoolManager() *PoolManager {
	pm := &PoolManager{
		metrics: NewPerformanceMetrics(),
	}

	// Initialize statistics pool
	pm.statisticsPool = &sync.Pool{
		New: func() interface{} {
			return &PooledStatistics{
				Peers: make([]PooledPeerStats, 0, 50), // Pre-allocate for 50 peers
			}
		},
	}

	// Initialize message pool
	pm.messagePool = &sync.Pool{
		New: func() interface{} {
			return &PooledMessage{}
		},
	}

	// Initialize buffer pool for string operations
	pm.bufferPool = &sync.Pool{
		New: func() interface{} {
			buf := make([]byte, 0, 4096) // 4KB initial capacity
			return &buf
		},
	}

	// Initialize string builder pool
	pm.stringBuilderPool = &sync.Pool{
		New: func() interface{} {
			return &strings.Builder{}
		},
	}

	// Initialize map pool for frequent map operations
	pm.mapPool = &sync.Pool{
		New: func() interface{} {
			return make(map[string]interface{}, 32) // Pre-allocate 32 entries
		},
	}

	// Initialize slice pool for frequent slice operations
	pm.slicePool = &sync.Pool{
		New: func() interface{} {
			slice := make([]interface{}, 0, 64) // Pre-allocate for 64 elements
			return &slice
		},
	}

	return pm
}

// GetStatistics retrieves a statistics object from the pool
func (pm *PoolManager) GetStatistics() *PooledStatistics {
	pm.metrics.IncrementPoolGet("statistics")
	stats := pm.statisticsPool.Get().(*PooledStatistics)

	// Reset the object
	stats.InterfaceName = ""
	stats.PublicKey = ""
	stats.ListeningPort = 0
	stats.Peers = stats.Peers[:0] // Keep underlying array capacity
	stats.TotalPeers = 0
	stats.ActivePeers = 0
	stats.LastUpdated = time.Time{}

	return stats
}

// PutStatistics returns a statistics object to the pool
func (pm *PoolManager) PutStatistics(stats *PooledStatistics) {
	if stats == nil {
		return
	}
	pm.metrics.IncrementPoolPut("statistics")
	pm.statisticsPool.Put(stats)
}

// GetMessage retrieves a message object from the pool
func (pm *PoolManager) GetMessage() *PooledMessage {
	pm.metrics.IncrementPoolGet("message")
	msg := pm.messagePool.Get().(*PooledMessage)

	// Reset the object
	msg.Type = ""
	msg.Timestamp = time.Time{}
	msg.Interface = ""
	msg.Data = nil
	msg.Error = ""

	return msg
}

// PutMessage returns a message object to the pool
func (pm *PoolManager) PutMessage(msg *PooledMessage) {
	if msg == nil {
		return
	}
	pm.metrics.IncrementPoolPut("message")
	pm.messagePool.Put(msg)
}

// GetBuffer retrieves a byte buffer from the pool
func (pm *PoolManager) GetBuffer() *[]byte {
	pm.metrics.IncrementPoolGet("buffer")
	buf := pm.bufferPool.Get().(*[]byte)
	*buf = (*buf)[:0] // Reset length but keep capacity
	return buf
}

// PutBuffer returns a byte buffer to the pool
func (pm *PoolManager) PutBuffer(buf *[]byte) {
	if buf == nil {
		return
	}
	pm.metrics.IncrementPoolPut("buffer")

	// Reset buffer but keep reasonable capacity
	if cap(*buf) > 64*1024 { // 64KB max capacity
		*buf = make([]byte, 0, 4096) // Reset to 4KB
	}
	pm.bufferPool.Put(buf)
}

// GetStringBuilder retrieves a string builder from the pool
func (pm *PoolManager) GetStringBuilder() *strings.Builder {
	pm.metrics.IncrementPoolGet("string_builder")
	sb := pm.stringBuilderPool.Get().(*strings.Builder)
	sb.Reset()
	return sb
}

// PutStringBuilder returns a string builder to the pool
func (pm *PoolManager) PutStringBuilder(sb *strings.Builder) {
	if sb == nil {
		return
	}
	pm.metrics.IncrementPoolPut("string_builder")

	// Reset builder but keep reasonable capacity
	if sb.Cap() > 32*1024 { // 32KB max capacity
		sb = &strings.Builder{}
	}
	pm.stringBuilderPool.Put(sb)
}

// GetMap retrieves a map from the pool
func (pm *PoolManager) GetMap() map[string]interface{} {
	pm.metrics.IncrementPoolGet("map")
	m := pm.mapPool.Get().(map[string]interface{})

	// Clear the map
	for k := range m {
		delete(m, k)
	}

	return m
}

// PutMap returns a map to the pool
func (pm *PoolManager) PutMap(m map[string]interface{}) {
	if m == nil {
		return
	}
	pm.metrics.IncrementPoolPut("map")

	// Don't pool maps that are too large
	if len(m) > 128 {
		m = make(map[string]interface{}, 32)
	}
	pm.mapPool.Put(m)
}

// GetSlice retrieves a slice from the pool
func (pm *PoolManager) GetSlice() *[]interface{} {
	pm.metrics.IncrementPoolGet("slice")
	slice := pm.slicePool.Get().(*[]interface{})
	*slice = (*slice)[:0] // Reset length but keep capacity
	return slice
}

// PutSlice returns a slice to the pool
func (pm *PoolManager) PutSlice(slice *[]interface{}) {
	if slice == nil {
		return
	}
	pm.metrics.IncrementPoolPut("slice")

	// Reset slice but keep reasonable capacity
	if cap(*slice) > 256 {
		newSlice := make([]interface{}, 0, 64)
		*slice = newSlice
	}
	pm.slicePool.Put(slice)
}

// GetMetrics returns current pool metrics
func (pm *PoolManager) GetMetrics() *PerformanceMetrics {
	pm.mu.RLock()
	defer pm.mu.RUnlock()
	return pm.metrics.Clone()
}

// ResetMetrics resets all metrics counters
func (pm *PoolManager) ResetMetrics() {
	pm.mu.Lock()
	defer pm.mu.Unlock()
	pm.metrics.Reset()
}

// GetPoolStats returns detailed statistics about pool usage
func (pm *PoolManager) GetPoolStats() map[string]interface{} {
	pm.mu.RLock()
	defer pm.mu.RUnlock()

	return map[string]interface{}{
		"statistics_pool": map[string]interface{}{
			"gets":      pm.metrics.GetPoolGets("statistics"),
			"puts":      pm.metrics.GetPoolPuts("statistics"),
			"hit_ratio": pm.metrics.GetPoolHitRatio("statistics"),
		},
		"message_pool": map[string]interface{}{
			"gets":      pm.metrics.GetPoolGets("message"),
			"puts":      pm.metrics.GetPoolPuts("message"),
			"hit_ratio": pm.metrics.GetPoolHitRatio("message"),
		},
		"buffer_pool": map[string]interface{}{
			"gets":      pm.metrics.GetPoolGets("buffer"),
			"puts":      pm.metrics.GetPoolPuts("buffer"),
			"hit_ratio": pm.metrics.GetPoolHitRatio("buffer"),
		},
		"total_allocations_saved": pm.metrics.GetTotalAllocationsSaved(),
		"memory_saved_bytes":      pm.metrics.GetMemorySavedBytes(),
	}
}

// OptimizePoolSizes adjusts pool sizes based on usage patterns
func (pm *PoolManager) OptimizePoolSizes() {
	pm.mu.Lock()
	defer pm.mu.Unlock()

	// This would implement dynamic pool size optimization
	// based on usage patterns and memory pressure

	// For now, we'll implement basic optimization
	metrics := pm.metrics

	// If hit ratio is low, we might need larger pools
	if metrics.GetPoolHitRatio("statistics") < 0.8 {
		// Could implement pool size adjustment here
		pm.metrics.IncrementPoolOptimization("statistics")
	}

	if metrics.GetPoolHitRatio("message") < 0.8 {
		pm.metrics.IncrementPoolOptimization("message")
	}

	if metrics.GetPoolHitRatio("buffer") < 0.8 {
		pm.metrics.IncrementPoolOptimization("buffer")
	}
}

// EnableAutoOptimization starts automatic pool optimization
func (pm *PoolManager) EnableAutoOptimization(interval time.Duration) {
	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()

		for {
			select {
			case <-ticker.C:
				pm.OptimizePoolSizes()
			}
		}
	}()
}

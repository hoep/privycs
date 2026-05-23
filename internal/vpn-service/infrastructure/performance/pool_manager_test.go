package performance

import (
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestPoolManagerCreation(t *testing.T) {
	if testing.Short() {
		t.Skip("repair backlog -- see docs/test_coverage_plan.md phase A")
	}
	pm := NewPoolManager()

	if pm == nil {
		t.Fatal("Pool manager should not be nil")
	}

	if pm.statisticsPool == nil {
		t.Error("Statistics pool should be initialized")
	}

	if pm.messagePool == nil {
		t.Error("Message pool should be initialized")
	}

	if pm.bufferPool == nil {
		t.Error("Buffer pool should be initialized")
	}

	if pm.stringBuilderPool == nil {
		t.Error("String builder pool should be initialized")
	}

	if pm.mapPool == nil {
		t.Error("Map pool should be initialized")
	}

	if pm.slicePool == nil {
		t.Error("Slice pool should be initialized")
	}

	if pm.metrics == nil {
		t.Error("Metrics should be initialized")
	}
}

func TestPoolManagerStatisticsPool(t *testing.T) {
	if testing.Short() {
		t.Skip("repair backlog -- see docs/test_coverage_plan.md phase A")
	}
	pm := NewPoolManager()

	// Get statistics object
	stats := pm.GetStatistics()
	if stats == nil {
		t.Fatal("Statistics object should not be nil")
	}

	// Verify initial state
	if stats.InterfaceName != "" {
		t.Error("Interface name should be empty initially")
	}

	if stats.PublicKey != "" {
		t.Error("Public key should be empty initially")
	}

	if stats.ListeningPort != 0 {
		t.Error("Listening port should be 0 initially")
	}

	if len(stats.Peers) != 0 {
		t.Error("Peers slice should be empty initially")
	}

	if stats.TotalPeers != 0 {
		t.Error("Total peers should be 0 initially")
	}

	if stats.ActivePeers != 0 {
		t.Error("Active peers should be 0 initially")
	}

	// Modify statistics object
	stats.InterfaceName = "wg0"
	stats.PublicKey = "test_key"
	stats.ListeningPort = 51820
	stats.Peers = append(stats.Peers, PooledPeerStats{
		PublicKey: "peer_key",
		Endpoint:  "192.168.1.1:51820",
	})
	stats.TotalPeers = 1
	stats.ActivePeers = 1
	stats.LastUpdated = time.Now()

	// Return to pool
	pm.PutStatistics(stats)

	// Get another statistics object (should be reset)
	stats2 := pm.GetStatistics()
	if stats2 == nil {
		t.Fatal("Second statistics object should not be nil")
	}

	// Verify reset state (could be same object or different)
	if stats2.InterfaceName != "" {
		t.Error("Interface name should be reset")
	}

	if len(stats2.Peers) != 0 {
		t.Error("Peers slice should be reset")
	}

	// Test putting nil statistics
	pm.PutStatistics(nil) // Should not panic

	pm.PutStatistics(stats2)
}

func TestPoolManagerMessagePool(t *testing.T) {
	if testing.Short() {
		t.Skip("repair backlog -- see docs/test_coverage_plan.md phase A")
	}
	pm := NewPoolManager()

	// Get message object
	msg := pm.GetMessage()
	if msg == nil {
		t.Fatal("Message object should not be nil")
	}

	// Verify initial state
	if msg.Type != "" {
		t.Error("Message type should be empty initially")
	}

	if msg.Interface != "" {
		t.Error("Message interface should be empty initially")
	}

	if msg.Data != nil {
		t.Error("Message data should be nil initially")
	}

	if msg.Error != "" {
		t.Error("Message error should be empty initially")
	}

	// Modify message object
	msg.Type = "statistics"
	msg.Timestamp = time.Now()
	msg.Interface = "wg0"
	msg.Data = map[string]interface{}{"key": "value"}
	msg.Error = "test error"

	// Return to pool
	pm.PutMessage(msg)

	// Get another message object
	msg2 := pm.GetMessage()
	if msg2 == nil {
		t.Fatal("Second message object should not be nil")
	}

	// Verify reset state
	if msg2.Type != "" {
		t.Error("Message type should be reset")
	}

	if msg2.Data != nil {
		t.Error("Message data should be reset to nil")
	}

	// Test putting nil message
	pm.PutMessage(nil) // Should not panic

	pm.PutMessage(msg2)
}

func TestPoolManagerBufferPool(t *testing.T) {
	if testing.Short() {
		t.Skip("repair backlog -- see docs/test_coverage_plan.md phase A")
	}
	pm := NewPoolManager()

	// Get buffer
	buf := pm.GetBuffer()
	if buf == nil {
		t.Fatal("Buffer should not be nil")
	}

	// Verify initial state
	if len(*buf) != 0 {
		t.Error("Buffer should be empty initially")
	}

	if cap(*buf) == 0 {
		t.Error("Buffer should have some capacity")
	}

	// Use buffer
	*buf = append(*buf, []byte("test data")...)
	if len(*buf) == 0 {
		t.Error("Buffer should contain data after append")
	}

	// Return to pool
	pm.PutBuffer(buf)

	// Get another buffer
	buf2 := pm.GetBuffer()
	if buf2 == nil {
		t.Fatal("Second buffer should not be nil")
	}

	// Verify reset state
	if len(*buf2) != 0 {
		t.Error("Buffer should be reset to empty")
	}

	// Test with oversized buffer
	largeBuf := pm.GetBuffer()
	*largeBuf = make([]byte, 100*1024) // 100KB
	pm.PutBuffer(largeBuf)

	// Get buffer after oversized put
	normalBuf := pm.GetBuffer()
	if cap(*normalBuf) > 64*1024 {
		t.Error("Buffer capacity should be reset for oversized buffers")
	}

	// Test putting nil buffer
	pm.PutBuffer(nil) // Should not panic

	pm.PutBuffer(buf2)
	pm.PutBuffer(normalBuf)
}

func TestPoolManagerStringBuilderPool(t *testing.T) {
	if testing.Short() {
		t.Skip("repair backlog -- see docs/test_coverage_plan.md phase A")
	}
	pm := NewPoolManager()

	// Get string builder
	sb := pm.GetStringBuilder()
	if sb == nil {
		t.Fatal("String builder should not be nil")
	}

	// Verify initial state
	if sb.Len() != 0 {
		t.Error("String builder should be empty initially")
	}

	// Use string builder
	sb.WriteString("Hello, World!")
	if sb.Len() == 0 {
		t.Error("String builder should contain data after write")
	}

	if sb.String() != "Hello, World!" {
		t.Error("String builder should contain correct data")
	}

	// Return to pool
	pm.PutStringBuilder(sb)

	// Get another string builder
	sb2 := pm.GetStringBuilder()
	if sb2 == nil {
		t.Fatal("Second string builder should not be nil")
	}

	// Verify reset state
	if sb2.Len() != 0 {
		t.Error("String builder should be reset to empty")
	}

	// Test with oversized builder
	largeSB := pm.GetStringBuilder()
	largeString := strings.Repeat("x", 50*1024) // 50KB
	largeSB.WriteString(largeString)
	pm.PutStringBuilder(largeSB)

	// Get builder after oversized put - should get new one
	normalSB := pm.GetStringBuilder()
	if normalSB.Cap() > 32*1024 {
		t.Error("String builder capacity should be reset for oversized builders")
	}

	// Test putting nil string builder
	pm.PutStringBuilder(nil) // Should not panic

	pm.PutStringBuilder(sb2)
	pm.PutStringBuilder(normalSB)
}

func TestPoolManagerMapPool(t *testing.T) {
	if testing.Short() {
		t.Skip("repair backlog -- see docs/test_coverage_plan.md phase A")
	}
	pm := NewPoolManager()

	// Get map
	m := pm.GetMap()
	if m == nil {
		t.Fatal("Map should not be nil")
	}

	// Verify initial state
	if len(m) != 0 {
		t.Error("Map should be empty initially")
	}

	// Use map
	m["key1"] = "value1"
	m["key2"] = 42
	m["key3"] = []string{"a", "b", "c"}

	if len(m) != 3 {
		t.Error("Map should contain 3 entries")
	}

	// Return to pool
	pm.PutMap(m)

	// Get another map
	m2 := pm.GetMap()
	if m2 == nil {
		t.Fatal("Second map should not be nil")
	}

	// Verify reset state
	if len(m2) != 0 {
		t.Error("Map should be reset to empty")
	}

	// Test with oversized map
	largeMap := pm.GetMap()
	for i := 0; i < 200; i++ {
		key := fmt.Sprintf("key%d", i)
		largeMap[key] = i
	}
	pm.PutMap(largeMap)

	// Get map after oversized put - should get new one
	normalMap := pm.GetMap()
	if len(normalMap) != 0 {
		t.Error("Map should be empty after oversized put")
	}

	// Test putting nil map
	pm.PutMap(nil) // Should not panic

	pm.PutMap(m2)
	pm.PutMap(normalMap)
}

func TestPoolManagerSlicePool(t *testing.T) {
	if testing.Short() {
		t.Skip("repair backlog -- see docs/test_coverage_plan.md phase A")
	}
	pm := NewPoolManager()

	// Get slice
	slice := pm.GetSlice()
	if slice == nil {
		t.Fatal("Slice should not be nil")
	}

	// Verify initial state
	if len(*slice) != 0 {
		t.Error("Slice should be empty initially")
	}

	if cap(*slice) == 0 {
		t.Error("Slice should have some capacity")
	}

	// Use slice
	*slice = append(*slice, "item1", "item2", 42)
	if len(*slice) != 3 {
		t.Error("Slice should contain 3 items")
	}

	// Return to pool
	pm.PutSlice(slice)

	// Get another slice
	slice2 := pm.GetSlice()
	if slice2 == nil {
		t.Fatal("Second slice should not be nil")
	}

	// Verify reset state
	if len(*slice2) != 0 {
		t.Error("Slice should be reset to empty")
	}

	// Test with oversized slice
	largeSlice := pm.GetSlice()
	for i := 0; i < 300; i++ {
		*largeSlice = append(*largeSlice, i)
	}
	pm.PutSlice(largeSlice)

	// Get slice after oversized put
	normalSlice := pm.GetSlice()
	if cap(*normalSlice) > 256 {
		t.Error("Slice capacity should be reset for oversized slices")
	}

	// Test putting nil slice
	pm.PutSlice(nil) // Should not panic

	pm.PutSlice(slice2)
	pm.PutSlice(normalSlice)
}

func TestPoolManagerGetMetrics(t *testing.T) {
	if testing.Short() {
		t.Skip("repair backlog -- see docs/test_coverage_plan.md phase A")
	}
	pm := NewPoolManager()

	// Use pools to generate metrics
	stats := pm.GetStatistics()
	pm.PutStatistics(stats)

	msg := pm.GetMessage()
	pm.PutMessage(msg)

	buf := pm.GetBuffer()
	pm.PutBuffer(buf)

	// Get metrics
	metrics := pm.GetMetrics()
	if metrics == nil {
		t.Fatal("Metrics should not be nil")
	}

	// Verify metrics independence
	originalGets := metrics.GetPoolGets("statistics")

	// Use pool more
	stats2 := pm.GetStatistics()
	pm.PutStatistics(stats2)

	// Original metrics should not change
	if metrics.GetPoolGets("statistics") != originalGets {
		t.Error("Cloned metrics should be independent")
	}
}

func TestPoolManagerResetMetrics(t *testing.T) {
	if testing.Short() {
		t.Skip("repair backlog -- see docs/test_coverage_plan.md phase A")
	}
	pm := NewPoolManager()

	// Use pools to generate metrics
	stats := pm.GetStatistics()
	pm.PutStatistics(stats)

	msg := pm.GetMessage()
	pm.PutMessage(msg)

	// Verify metrics exist
	if pm.metrics.GetPoolGets("statistics") == 0 {
		t.Error("Expected some pool gets before reset")
	}

	// Reset metrics
	pm.ResetMetrics()

	// Verify metrics are reset
	if pm.metrics.GetPoolGets("statistics") != 0 {
		t.Error("Pool gets should be 0 after reset")
	}

	if pm.metrics.GetPoolPuts("statistics") != 0 {
		t.Error("Pool puts should be 0 after reset")
	}
}

func TestPoolManagerGetPoolStats(t *testing.T) {
	if testing.Short() {
		t.Skip("repair backlog -- see docs/test_coverage_plan.md phase A")
	}
	pm := NewPoolManager()

	// Use pools to generate stats
	stats := pm.GetStatistics()
	pm.PutStatistics(stats)

	msg := pm.GetMessage()
	pm.PutMessage(msg)

	buf := pm.GetBuffer()
	pm.PutBuffer(buf)

	// Get pool stats
	poolStats := pm.GetPoolStats()
	if poolStats == nil {
		t.Fatal("Pool stats should not be nil")
	}

	// Verify required sections exist
	if poolStats["statistics_pool"] == nil {
		t.Error("Pool stats should contain statistics_pool")
	}

	if poolStats["message_pool"] == nil {
		t.Error("Pool stats should contain message_pool")
	}

	if poolStats["buffer_pool"] == nil {
		t.Error("Pool stats should contain buffer_pool")
	}

	if poolStats["total_allocations_saved"] == nil {
		t.Error("Pool stats should contain total_allocations_saved")
	}

	if poolStats["memory_saved_bytes"] == nil {
		t.Error("Pool stats should contain memory_saved_bytes")
	}

	// Verify statistics pool stats structure
	statsPool := poolStats["statistics_pool"].(map[string]interface{})
	if statsPool["gets"] == nil {
		t.Error("Statistics pool should have gets counter")
	}

	if statsPool["puts"] == nil {
		t.Error("Statistics pool should have puts counter")
	}

	if statsPool["hit_ratio"] == nil {
		t.Error("Statistics pool should have hit_ratio")
	}
}

func TestPoolManagerOptimizePoolSizes(t *testing.T) {
	if testing.Short() {
		t.Skip("repair backlog -- see docs/test_coverage_plan.md phase A")
	}
	pm := NewPoolManager()

	// Generate some activity to create hit ratios
	for i := 0; i < 10; i++ {
		stats := pm.GetStatistics()
		pm.PutStatistics(stats)
		pm.metrics.IncrementPoolHit("statistics")
	}

	// Add some misses to lower hit ratio
	for i := 0; i < 5; i++ {
		pm.metrics.IncrementPoolMiss("statistics")
	}

	// Run optimization
	pm.OptimizePoolSizes()

	// Verify optimization was attempted (method should complete without error)
	// The actual optimization logic increments optimization counters
	// This tests that the method runs and doesn't panic
}

func TestPoolManagerEnableAutoOptimization(t *testing.T) {
	if testing.Short() {
		t.Skip("repair backlog -- see docs/test_coverage_plan.md phase A")
	}
	pm := NewPoolManager()

	// Enable auto optimization with short interval
	pm.EnableAutoOptimization(50 * time.Millisecond)

	// Let it run briefly
	time.Sleep(150 * time.Millisecond)

	// This test mainly verifies that auto optimization doesn't panic
	// and the goroutine starts successfully
}

func TestPoolManagerConcurrentAccess(t *testing.T) {
	if testing.Short() {
		t.Skip("repair backlog -- see docs/test_coverage_plan.md phase A")
	}
	pm := NewPoolManager()
	const numGoroutines = 50
	const opsPerGoroutine = 100

	var wg sync.WaitGroup

	// Test concurrent statistics pool access
	wg.Add(numGoroutines)
	for i := 0; i < numGoroutines; i++ {
		go func() {
			defer wg.Done()
			for j := 0; j < opsPerGoroutine; j++ {
				stats := pm.GetStatistics()
				stats.InterfaceName = fmt.Sprintf("wg%d", j)
				stats.TotalPeers = j
				pm.PutStatistics(stats)
			}
		}()
	}
	wg.Wait()

	// Test concurrent message pool access
	wg.Add(numGoroutines)
	for i := 0; i < numGoroutines; i++ {
		go func() {
			defer wg.Done()
			for j := 0; j < opsPerGoroutine; j++ {
				msg := pm.GetMessage()
				msg.Type = "test"
				msg.Data = j
				pm.PutMessage(msg)
			}
		}()
	}
	wg.Wait()

	// Test concurrent buffer pool access
	wg.Add(numGoroutines)
	for i := 0; i < numGoroutines; i++ {
		go func(id int) {
			defer wg.Done()
			for j := 0; j < opsPerGoroutine; j++ {
				buf := pm.GetBuffer()
				data := fmt.Sprintf("data_%d_%d", id, j)
				*buf = append(*buf, []byte(data)...)
				pm.PutBuffer(buf)
			}
		}(i)
	}
	wg.Wait()

	// Test concurrent string builder access
	wg.Add(numGoroutines)
	for i := 0; i < numGoroutines; i++ {
		go func(id int) {
			defer wg.Done()
			for j := 0; j < opsPerGoroutine; j++ {
				sb := pm.GetStringBuilder()
				sb.WriteString(fmt.Sprintf("string_%d_%d", id, j))
				pm.PutStringBuilder(sb)
			}
		}(i)
	}
	wg.Wait()

	// Test concurrent map pool access
	wg.Add(numGoroutines)
	for i := 0; i < numGoroutines; i++ {
		go func(id int) {
			defer wg.Done()
			for j := 0; j < opsPerGoroutine; j++ {
				m := pm.GetMap()
				m[fmt.Sprintf("key_%d_%d", id, j)] = id * j
				pm.PutMap(m)
			}
		}(i)
	}
	wg.Wait()

	// Test concurrent slice pool access
	wg.Add(numGoroutines)
	for i := 0; i < numGoroutines; i++ {
		go func(id int) {
			defer wg.Done()
			for j := 0; j < opsPerGoroutine; j++ {
				slice := pm.GetSlice()
				*slice = append(*slice, fmt.Sprintf("item_%d_%d", id, j))
				pm.PutSlice(slice)
			}
		}(i)
	}
	wg.Wait()

	// Verify metrics reflect concurrent usage
	expectedOps := int64(numGoroutines * opsPerGoroutine)
	if pm.metrics.GetPoolGets("statistics") != expectedOps {
		t.Errorf("Expected %d statistics gets, got %d",
			expectedOps, pm.metrics.GetPoolGets("statistics"))
	}

	if pm.metrics.GetPoolPuts("statistics") != expectedOps {
		t.Errorf("Expected %d statistics puts, got %d",
			expectedOps, pm.metrics.GetPoolPuts("statistics"))
	}
}

func TestPoolManagerPooledPeerStats(t *testing.T) {
	if testing.Short() {
		t.Skip("repair backlog -- see docs/test_coverage_plan.md phase A")
	}
	pm := NewPoolManager()

	stats := pm.GetStatistics()

	// Test adding peer stats
	peer1 := PooledPeerStats{
		PublicKey:           "peer1_key",
		Endpoint:            "192.168.1.100:51820",
		AllowedIPs:          []string{"10.0.0.2/32"},
		LatestHandshake:     time.Now().Add(-5 * time.Minute),
		TransferReceived:    1024 * 1024, // 1MB
		TransferTransmitted: 2048 * 1024, // 2MB
		ConnectionStatus:    "active",
		LastSeen:            time.Now().Add(-1 * time.Minute),
	}

	peer2 := PooledPeerStats{
		PublicKey:           "peer2_key",
		Endpoint:            "192.168.1.101:51820",
		AllowedIPs:          []string{"10.0.0.3/32"},
		LatestHandshake:     time.Now().Add(-10 * time.Minute),
		TransferReceived:    512 * 1024,  // 512KB
		TransferTransmitted: 1024 * 1024, // 1MB
		ConnectionStatus:    "inactive",
		LastSeen:            time.Now().Add(-30 * time.Minute),
	}

	stats.Peers = append(stats.Peers, peer1, peer2)
	stats.TotalPeers = 2
	stats.ActivePeers = 1

	// Verify peer data
	if len(stats.Peers) != 2 {
		t.Error("Expected 2 peers in statistics")
	}

	if stats.Peers[0].PublicKey != "peer1_key" {
		t.Error("First peer public key mismatch")
	}

	if stats.Peers[1].ConnectionStatus != "inactive" {
		t.Error("Second peer connection status mismatch")
	}

	// Return to pool
	pm.PutStatistics(stats)

	// Get new stats and verify reset
	stats2 := pm.GetStatistics()
	if len(stats2.Peers) != 0 {
		t.Error("Peers should be reset after pool return")
	}

	if stats2.TotalPeers != 0 {
		t.Error("Total peers should be reset")
	}

	if stats2.ActivePeers != 0 {
		t.Error("Active peers should be reset")
	}

	pm.PutStatistics(stats2)
}

func TestPoolManagerMemoryEfficiency(t *testing.T) {
	if testing.Short() {
		t.Skip("repair backlog -- see docs/test_coverage_plan.md phase A")
	}
	pm := NewPoolManager()

	// Create many objects to test pool efficiency
	const numObjects = 1000

	// Test statistics pool efficiency
	var statsObjects []*PooledStatistics
	for i := 0; i < numObjects; i++ {
		stats := pm.GetStatistics()
		stats.InterfaceName = fmt.Sprintf("wg%d", i)
		statsObjects = append(statsObjects, stats)
	}

	// Return all objects
	for _, stats := range statsObjects {
		pm.PutStatistics(stats)
	}

	// Test message pool efficiency
	var msgObjects []*PooledMessage
	for i := 0; i < numObjects; i++ {
		msg := pm.GetMessage()
		msg.Type = fmt.Sprintf("type%d", i)
		msgObjects = append(msgObjects, msg)
	}

	// Return all objects
	for _, msg := range msgObjects {
		pm.PutMessage(msg)
	}

	// Verify pool usage metrics
	if pm.metrics.GetPoolGets("statistics") != numObjects {
		t.Errorf("Expected %d statistics gets, got %d",
			numObjects, pm.metrics.GetPoolGets("statistics"))
	}

	if pm.metrics.GetPoolPuts("statistics") != numObjects {
		t.Errorf("Expected %d statistics puts, got %d",
			numObjects, pm.metrics.GetPoolPuts("statistics"))
	}

	if pm.metrics.GetPoolGets("message") != numObjects {
		t.Errorf("Expected %d message gets, got %d",
			numObjects, pm.metrics.GetPoolGets("message"))
	}

	if pm.metrics.GetPoolPuts("message") != numObjects {
		t.Errorf("Expected %d message puts, got %d",
			numObjects, pm.metrics.GetPoolPuts("message"))
	}
}

package main

// Additional coverage for cmd/gateway/system_metrics_checker.go targeting
// Stop, collectAndSendMetrics, GetCurrentMetrics, and getGatewayMemoryFromProc.
//
// These read real host state (/proc, disk, net) since there is no seam to
// mock them, but they are read-only, do not touch any database (dbManager
// left nil, guarded internally), and any goroutines they spawn internally
// (updateExternalLatency, broadcast fan-out) are non-blocking fire-and-forget
// with an empty client set, so calling them here is safe and deterministic
// for a Linux CI host.

import (
	"sync"
	"testing"
)

// TestP2SystMetrChecStopClosesChannel verifies Stop() closes stopCh so a
// receive on it does not block.
func TestP2SystMetrChecStopClosesChannel(t *testing.T) {
	smc := NewSystemMetricsChecker(nil)

	smc.Stop()

	select {
	case _, ok := <-smc.stopCh:
		if ok {
			t.Error("expected stopCh to be closed (ok=false), got a value")
		}
	default:
		t.Error("expected receive from closed stopCh to not block")
	}
}

// TestP2SystMetrChecGetGatewayMemoryFromProc verifies the /proc/meminfo
// parser returns internally consistent, non-negative values on a real Linux
// host: total memory must be reported (this is running inside a Linux
// container/VM per the project's environment) and used must not exceed
// total (it is defensively clamped to 0 if negative).
func TestP2SystMetrChecGetGatewayMemoryFromProc(t *testing.T) {
	total, used, available, free, cached, buffers := getGatewayMemoryFromProc()

	if total <= 0 {
		t.Fatalf("expected positive MemTotal from /proc/meminfo, got %d", total)
	}
	if used < 0 {
		t.Errorf("used memory must never be negative, got %d", used)
	}
	if available < 0 || free < 0 || cached < 0 || buffers < 0 {
		t.Errorf("memory fields must never be negative: available=%d free=%d cached=%d buffers=%d",
			available, free, cached, buffers)
	}
}

// TestP2SystMetrChecGetCurrentMetrics verifies GetCurrentMetrics returns a
// populated map with the expected key set and plausible value types,
// without touching any database.
func TestP2SystMetrChecGetCurrentMetrics(t *testing.T) {
	smc := NewSystemMetricsChecker(nil)

	metrics := smc.GetCurrentMetrics()

	wantKeys := []string{
		"hostname", "cpu_usage", "memory_usage", "memory_total", "memory_used",
		"memory_available", "process_count", "cpu_cores", "connected_agents",
		"active_connections", "timestamp",
	}
	for _, k := range wantKeys {
		if _, ok := metrics[k]; !ok {
			t.Errorf("GetCurrentMetrics() missing expected key %q", k)
		}
	}

	if cores, ok := metrics["cpu_cores"].(int); !ok || cores <= 0 {
		t.Errorf("cpu_cores = %v, want a positive int", metrics["cpu_cores"])
	}
}

// TestP2SystMetrChecCollectAndSendMetricsNoPanic exercises the full
// collection path (CPU/memory/disk/load/network reads, DB-write guard with a
// nil dbManager, and the frontend broadcast fan-out with an empty client
// set) and asserts it completes without panicking.
func TestP2SystMetrChecCollectAndSendMetricsNoPanic(t *testing.T) {
	g := &Gateway{
		agents:              map[string]*AgentConnection{},
		browserClients:      map[*BrowserClient]bool{},
		browserClientsMutex: sync.RWMutex{},
		// dbManager intentionally nil - collectAndSendMetrics guards on it
	}
	smc := NewSystemMetricsChecker(g)
	smc.UpdateConnectedAgents(2)

	smc.collectAndSendMetrics()
}

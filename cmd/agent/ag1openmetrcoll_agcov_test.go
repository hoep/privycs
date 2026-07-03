package main

import (
	"strings"
	"testing"
)

// ---------------------------------------------------------------------------
// NOTE on Start(): OpenVPNMetricsCollector.Start() spawns a persistent
// background worker (`go c.collectionLoop()`, a ticker + blocking select
// loop) -- exactly the ".Start() ticker/worker" shape the harness rules say
// to exclude from this batch. It is intentionally NOT exercised here.
// ---------------------------------------------------------------------------

func ag1OpenMetrCollNewCollector() *OpenVPNMetricsCollector {
	return NewOpenVPNMetricsCollector(&WebSocketAgent{})
}

// ---------------------------------------------------------------------------
// Stop -- closes stopCh. Safe to call directly as long as collectionLoop was
// never started (no reader to race with the close).
// ---------------------------------------------------------------------------

func TestAG1OpenMetrCollStop(t *testing.T) {
	c := ag1OpenMetrCollNewCollector()
	c.Stop()

	select {
	case <-c.stopCh:
		// closed, as expected
	default:
		t.Error("expected stopCh to be closed after Stop()")
	}
}

// ---------------------------------------------------------------------------
// collectAllMetrics -- rediscovers interfaces (filesystem glob + real
// `systemctl is-active`, both safe/read-only) then iterates whatever it
// found. On a host without any /etc/openvpn/server/*.conf files this is an
// empty, fast no-op.
// ---------------------------------------------------------------------------

func TestAG1OpenMetrCollCollectAllMetrics(t *testing.T) {
	c := ag1OpenMetrCollNewCollector()
	// Must not panic regardless of what OpenVPN interfaces (if any) exist on
	// the host running the test.
	c.collectAllMetrics()
}

// ---------------------------------------------------------------------------
// collectInterfaceMetrics -- attempts a TCP connection to the management
// interface. Using a management port with no listener yields a fast,
// deterministic "connection refused" error without touching any real
// OpenVPN process.
// ---------------------------------------------------------------------------

func TestAG1OpenMetrCollCollectInterfaceMetrics(t *testing.T) {
	c := ag1OpenMetrCollNewCollector()
	iface := &OpenVPNInterfaceState{
		Name:           "ag1-test-iface",
		ManagementPort: 1, // privileged, unbound port -> connection refused
	}

	err := c.collectInterfaceMetrics(iface)
	if err == nil {
		t.Fatal("expected error connecting to a management port with no listener")
	}
	if !strings.Contains(err.Error(), "connect to management interface") {
		t.Errorf("unexpected error: %v", err)
	}
}

package main

import (
	"testing"
)

// TestP3BrowClie_SendMetricsUpdate_NilSubsystems exercises sendMetricsUpdate with
// a Gateway that has no metrics checker, no latency monitor, and no connected
// agents. Every conn-touching branch is skipped in this configuration so the
// call must complete without panicking and without needing a real websocket.
func TestP3BrowClie_SendMetricsUpdate_NilSubsystems(t *testing.T) {
	gw := &Gateway{}
	c := &BrowserClient{gateway: gw}

	c.sendMetricsUpdate()
}

func TestP3BrowClie_SubscribeToMetrics_NoOp(t *testing.T) {
	gw := &Gateway{}
	c := &BrowserClient{gateway: gw}

	// subscribeToMetrics is currently a stub; verify it is safe to call with
	// both an empty and a populated agent id.
	c.subscribeToMetrics("")
	c.subscribeToMetrics("agent-123")
}

func TestP3BrowClie_SendGatewaySystemMetrics_NilChecker(t *testing.T) {
	gw := &Gateway{}
	c := &BrowserClient{gateway: gw}

	// systemMetricsChecker is nil -> function must return immediately without
	// touching c.conn.
	c.sendGatewaySystemMetrics()
}

func TestP3BrowClie_SendGatewayLatencyMetrics_NilMonitor(t *testing.T) {
	gw := &Gateway{}
	c := &BrowserClient{gateway: gw}

	// latencyMonitor is nil -> function must return immediately without
	// touching c.conn.
	c.sendGatewayLatencyMetrics()
}

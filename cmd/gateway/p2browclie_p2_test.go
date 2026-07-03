package main

import (
	"testing"
)

// These tests exercise BrowserClient helper methods that can early-return
// without ever touching the (nil, in these tests) *websocket.Conn: when the
// gateway has no systemMetricsChecker/latencyMonitor and no connected agents,
// sendMetricsUpdate/sendGatewaySystemMetrics/sendGatewayLatencyMetrics return
// before reaching any c.conn.Write* call. subscribeToMetrics is presently a
// no-op stub. None of this requires a real WebSocket connection.

// --- sendMetricsUpdate ---

func TestP2BrowClieSendMetricsUpdate_NoAgentsNoMetricsCheckers(t *testing.T) {
	c := &BrowserClient{gateway: &Gateway{}}

	// Must not panic even though c.conn is nil: with no systemMetricsChecker,
	// no latencyMonitor, and an empty agents map, the conn is never touched.
	c.sendMetricsUpdate()
}

// --- subscribeToMetrics ---

func TestP2BrowClieSubscribeToMetrics_NoOp(t *testing.T) {
	c := &BrowserClient{gateway: &Gateway{}}

	// Currently unimplemented (TODO stub); must not panic regardless of input.
	c.subscribeToMetrics("some-agent-id")
	c.subscribeToMetrics("")
}

// --- sendGatewaySystemMetrics ---

func TestP2BrowClieSendGatewaySystemMetrics_NilChecker(t *testing.T) {
	c := &BrowserClient{gateway: &Gateway{}}

	// gateway.systemMetricsChecker is nil -> early return, no conn usage.
	c.sendGatewaySystemMetrics()
}

// --- sendGatewayLatencyMetrics ---

func TestP2BrowClieSendGatewayLatencyMetrics_NilMonitor(t *testing.T) {
	c := &BrowserClient{gateway: &Gateway{}}

	// gateway.latencyMonitor is nil -> early return, no conn usage.
	c.sendGatewayLatencyMetrics()
}

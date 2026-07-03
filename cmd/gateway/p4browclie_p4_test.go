package main

// Coverage for cmd/gateway/browser_client.go (Phase P4 batch).
// Prefix: P4BrowClie
//
// sendMessage (and therefore any BrowserClient method that reaches it) needs
// a live *websocket.Conn, so these tests only exercise the branches that
// return before c.conn is touched: nil metrics checker / nil latency
// monitor / a populated-agents map with both subsystems nil (sendMetricsUpdate
// iterates the agents map itself before ever calling sendMessage, so with no
// agents in the map the loop body never executes and conn is never reached).
// subscribeToMetrics is a documented no-op stub and is always conn-free.

import (
	"sync"
	"testing"
)

func TestP4BrowClieSendMetricsUpdate_NoAgentsNoSubsystems(t *testing.T) {
	gw := &Gateway{agents: map[string]*AgentConnection{}, agentsMutex: sync.RWMutex{}}
	c := &BrowserClient{gateway: gw}

	// No systemMetricsChecker, no latencyMonitor, empty agents map: every
	// conn-touching branch is skipped, so this must complete without panic.
	c.sendMetricsUpdate()
}

func TestP4BrowClieSubscribeToMetrics_EmptyAndNonEmptyAgentID(t *testing.T) {
	gw := &Gateway{}
	c := &BrowserClient{gateway: gw}

	c.subscribeToMetrics("")
	c.subscribeToMetrics("some-agent-id")
}

func TestP4BrowClieSendGatewaySystemMetrics_NilChecker_NoOp(t *testing.T) {
	gw := &Gateway{}
	c := &BrowserClient{gateway: gw}

	c.sendGatewaySystemMetrics()
}

func TestP4BrowClieSendGatewayLatencyMetrics_NilMonitor_NoOp(t *testing.T) {
	gw := &Gateway{}
	c := &BrowserClient{gateway: gw}

	c.sendGatewayLatencyMetrics()
}

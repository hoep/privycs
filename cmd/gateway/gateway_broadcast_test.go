package main

// Coverage tests for gateway_broadcast.go (Phase F-162).
//
// Covers:
//   registerBrowserClient   -- adds to browserClients map (with the
//                              SystemMetricsChecker nil-guard)
//   unregisterBrowserClient -- removes from map
//
// BroadcastToFrontendClients / SendMessage need a real WebSocket
// fixture; covered by integration tests.

import (
	"sync"
	"testing"
)

func TestRegisterBrowserClient_AddsToMap(t *testing.T) {
	t.Parallel()
	g := &Gateway{
		browserClients:      map[*BrowserClient]bool{},
		browserClientsMutex: sync.RWMutex{},
		agents:              map[string]*AgentConnection{},
		// systemMetricsChecker = nil exercises the guard
	}
	client := &BrowserClient{}

	g.registerBrowserClient(client)
	if !g.browserClients[client] {
		t.Error("client was not added to browserClients map")
	}
}

// CONTRACT PIN: with systemMetricsChecker = nil, registerBrowserClient
// MUST NOT panic. This is the cold-boot path before the metrics
// stack is wired; without the guard the gateway would crash on the
// first browser connect.
func TestRegisterBrowserClient_NilMetricsCheckerNoPanic(t *testing.T) {
	t.Parallel()
	g := &Gateway{
		browserClients:       map[*BrowserClient]bool{},
		browserClientsMutex:  sync.RWMutex{},
		agents:               map[string]*AgentConnection{},
		systemMetricsChecker: nil,
	}
	// Must not panic.
	g.registerBrowserClient(&BrowserClient{})
}

func TestUnregisterBrowserClient_RemovesFromMap(t *testing.T) {
	t.Parallel()
	g := &Gateway{
		browserClients:      map[*BrowserClient]bool{},
		browserClientsMutex: sync.RWMutex{},
	}
	client := &BrowserClient{}
	g.browserClients[client] = true

	g.unregisterBrowserClient(client)
	if _, ok := g.browserClients[client]; ok {
		t.Error("client was not removed from browserClients map")
	}
}

func TestUnregisterBrowserClient_MissingIsNoOp(t *testing.T) {
	t.Parallel()
	g := &Gateway{
		browserClients:      map[*BrowserClient]bool{},
		browserClientsMutex: sync.RWMutex{},
	}
	// Must not panic when removing a client that was never registered.
	g.unregisterBrowserClient(&BrowserClient{})
}

// CONTRACT PIN: BroadcastToFrontendClients with an empty client
// map MUST return immediately without spawning goroutines (the
// for-loop simply doesn't iterate). Pin no-panic on the cold path.
func TestBroadcastToFrontendClients_EmptyMapNoOp(t *testing.T) {
	t.Parallel()
	g := &Gateway{
		browserClients:      map[*BrowserClient]bool{},
		browserClientsMutex: sync.RWMutex{},
	}
	g.BroadcastToFrontendClients(map[string]interface{}{"hello": "world"})
}

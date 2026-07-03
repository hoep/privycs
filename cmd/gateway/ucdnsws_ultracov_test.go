package main

import (
	"context"
	"testing"
	"time"
)

// These tests exercise the pure / error-branch logic in dns_websocket_handler.go
// without a live WebSocket agent connection. Database-touching code paths are
// driven through a sqlmock-backed *DatabaseManager with NO registered
// expectations, so every query returns an error and the handlers take their
// documented "log and continue / early return" branches instead of panicking.
//
// All top-level identifiers are prefixed with UcDnsWs for collision-free merge.

// ucDnsWsGateway returns a *Gateway wired with a sqlmock-backed DB manager and
// an empty (but non-nil) agents map so DB and agent-lookup code paths run.
func ucDnsWsGateway(t *testing.T) *Gateway {
	t.Helper()
	return &Gateway{
		dbManager: newSQLMockDBManager(t),
		agents:    make(map[string]*AgentConnection),
	}
}

// =============================================================================
// getCustomDNSRecordsForSync
// =============================================================================

func TestUcDnsWsGetCustomDNSRecordsForSync_RepoError(t *testing.T) {
	g := ucDnsWsGateway(t)
	// No sqlmock expectations => ListMergedRecordsForAgent errors. The helper
	// must swallow the error and return a non-nil empty slice (so the JSON
	// field serializes as [] rather than null).
	out := g.getCustomDNSRecordsForSync(context.Background(), "agent-1")
	if out == nil {
		t.Fatal("expected non-nil slice, got nil")
	}
	if len(out) != 0 {
		t.Fatalf("expected empty slice on repo error, got %d records", len(out))
	}
}

// =============================================================================
// getConfigIDForAgent
// =============================================================================

func TestUcDnsWsGetConfigIDForAgent_Error(t *testing.T) {
	g := ucDnsWsGateway(t)
	repo := NewDNSRepository(g.dbManager.GetDB())
	// No expectations => GetDNSConfigByAgentID errors => returns nil.
	if id := getConfigIDForAgent(context.Background(), repo, "agent-1"); id != nil {
		t.Fatalf("expected nil config id on error, got %v", *id)
	}
}

// =============================================================================
// handleDNSConfigAck
// =============================================================================

func TestUcDnsWsHandleDNSConfigAck_Success(t *testing.T) {
	g := ucDnsWsGateway(t)
	agent := &AgentConnection{ID: "agent-1"}
	msg := GatewayMessage{
		Type:    MessageTypeDNSConfigSync,
		AgentID: "agent-1",
		Data: map[string]interface{}{
			"success":        true,
			"config_version": float64(7),
		},
	}
	// All repo calls fail (no expectations) but the handler must only log and
	// return without panicking.
	g.handleDNSConfigAck(agent, msg)
}

func TestUcDnsWsHandleDNSConfigAck_Failure(t *testing.T) {
	cases := map[string]string{
		"generic_error":       "some agent error",
		"coredns_not_present": "CoreDNS not installed on this host",
	}
	for name, errMsg := range cases {
		errMsg := errMsg
		t.Run(name, func(t *testing.T) {
			g := ucDnsWsGateway(t)
			agent := &AgentConnection{ID: "agent-x"}
			msg := GatewayMessage{
				Type:    MessageTypeDNSConfigSync,
				AgentID: "agent-x",
				Data: map[string]interface{}{
					"success": false,
					"error":   errMsg,
				},
			}
			g.handleDNSConfigAck(agent, msg)
		})
	}
}

// =============================================================================
// handleDNSMetricsReport
// =============================================================================

func TestUcDnsWsHandleDNSMetricsReport_SaveError(t *testing.T) {
	g := ucDnsWsGateway(t)
	agent := &AgentConnection{ID: "agent-1"}
	msg := GatewayMessage{
		Type:    MessageTypeDNSConfigSync,
		AgentID: "agent-1",
		Data: map[string]interface{}{
			"queries_total":   float64(1234),
			"cache_hit_ratio": 0.75,
			"coredns_healthy": true,
		},
	}
	// Data unmarshals cleanly into DNSMetrics, but SaveDNSMetrics fails (no
	// expectations) so the handler returns before broadcasting.
	g.handleDNSMetricsReport(agent, msg)
}

func TestUcDnsWsHandleDNSMetricsReport_UnmarshalError(t *testing.T) {
	g := ucDnsWsGateway(t)
	agent := &AgentConnection{ID: "agent-1"}
	msg := GatewayMessage{
		Type:    MessageTypeDNSConfigSync,
		AgentID: "agent-1",
		Data: map[string]interface{}{
			// queries_total is typed int64 in DNSMetrics; a string value makes
			// json.Unmarshal fail, exercising the early-return branch.
			"queries_total": "not-a-number",
		},
	}
	g.handleDNSMetricsReport(agent, msg)
}

// =============================================================================
// broadcastDNSMetricsUpdate
// =============================================================================

func TestUcDnsWsBroadcastDNSMetricsUpdate_NoClients(t *testing.T) {
	g := &Gateway{}
	metrics := &DNSMetrics{
		AgentID:       "agent-1",
		QueriesTotal:  10,
		CacheHitRatio: 0.5,
		RecordedAt:    time.Now(),
	}
	// With no registered browser clients this must be a no-op, not a panic.
	g.broadcastDNSMetricsUpdate("agent-1", metrics)
}

// =============================================================================
// SendDNSTestToAgent
// =============================================================================

func TestUcDnsWsSendDNSTestToAgent_NotConnected(t *testing.T) {
	g := &Gateway{agents: make(map[string]*AgentConnection)}
	res, err := g.SendDNSTestToAgent("ghost-agent", "1.1.1.1", "example.com")
	if err == nil {
		t.Fatal("expected error for disconnected agent")
	}
	if res != nil {
		t.Fatalf("expected nil result, got %+v", res)
	}
}

// =============================================================================
// handleDNSTestResult
// =============================================================================

func TestUcDnsWsHandleDNSTestResult_EmptyRequestID(t *testing.T) {
	g := &Gateway{}
	agent := &AgentConnection{ID: "agent-1"}
	msg := GatewayMessage{Data: map[string]interface{}{}}
	// No request_id => warning + return, no panic.
	g.handleDNSTestResult(agent, msg)
}

func TestUcDnsWsHandleDNSTestResult_UnknownRequestID(t *testing.T) {
	g := &Gateway{}
	agent := &AgentConnection{ID: "agent-1"}
	msg := GatewayMessage{Data: map[string]interface{}{"request_id": "does-not-exist-uc"}}
	g.handleDNSTestResult(agent, msg)
}

func TestUcDnsWsHandleDNSTestResult_DeliversResult(t *testing.T) {
	g := &Gateway{}
	agent := &AgentConnection{ID: "agent-1"}

	reqID := "ucdnsws-req-1"
	ch := make(chan DNSTestResult, 1)
	pendingDNSTestsMutex.Lock()
	pendingDNSTests[reqID] = ch
	pendingDNSTestsMutex.Unlock()
	t.Cleanup(func() {
		pendingDNSTestsMutex.Lock()
		delete(pendingDNSTests, reqID)
		pendingDNSTestsMutex.Unlock()
	})

	msg := GatewayMessage{Data: map[string]interface{}{
		"request_id": reqID,
		"success":    true,
		"latency_ms": 12.5,
		"result":     "93.184.216.34",
	}}
	g.handleDNSTestResult(agent, msg)

	select {
	case got := <-ch:
		if !got.Success {
			t.Fatal("expected Success=true")
		}
		if got.LatencyMS != 12.5 {
			t.Fatalf("expected latency 12.5, got %v", got.LatencyMS)
		}
		if got.Result != "93.184.216.34" {
			t.Fatalf("unexpected result: %q", got.Result)
		}
	default:
		t.Fatal("expected a result delivered to the channel")
	}
}

func TestUcDnsWsHandleDNSTestResult_ErrorFields(t *testing.T) {
	g := &Gateway{}
	agent := &AgentConnection{ID: "agent-1"}

	reqID := "ucdnsws-req-err"
	ch := make(chan DNSTestResult, 1)
	pendingDNSTestsMutex.Lock()
	pendingDNSTests[reqID] = ch
	pendingDNSTestsMutex.Unlock()
	t.Cleanup(func() {
		pendingDNSTestsMutex.Lock()
		delete(pendingDNSTests, reqID)
		pendingDNSTestsMutex.Unlock()
	})

	msg := GatewayMessage{Data: map[string]interface{}{
		"request_id": reqID,
		"success":    false,
		"error":      "resolution failed",
	}}
	g.handleDNSTestResult(agent, msg)

	select {
	case got := <-ch:
		if got.Success {
			t.Fatal("expected Success=false")
		}
		if got.Error != "resolution failed" {
			t.Fatalf("unexpected error: %q", got.Error)
		}
	default:
		t.Fatal("expected a result delivered to the channel")
	}
}

// =============================================================================
// PushDNSConfigToAgent (config lookup error branch)
// =============================================================================

func TestUcDnsWsPushDNSConfigToAgent_ConfigLookupError(t *testing.T) {
	g := ucDnsWsGateway(t)
	// GetDNSConfigByAgentID errors (no expectations) => PushDNSConfigToAgent
	// returns the error before touching the (absent) agent connection.
	if err := g.PushDNSConfigToAgent("agent-1"); err == nil {
		t.Fatal("expected error from config lookup")
	}
}

// =============================================================================
// RequestDebouncedDNSSync (register + cancel-existing branches)
// =============================================================================

func TestUcDnsWsRequestDebouncedDNSSync_RegisterAndReplace(t *testing.T) {
	g := ucDnsWsGateway(t)
	const agentID = "ucdnsws-debounce-agent"

	// First call registers a debounced request.
	g.RequestDebouncedDNSSync(agentID)
	// Second call must hit the "cancel existing timer" branch.
	g.RequestDebouncedDNSSync(agentID)

	// Verify a pending request is registered, then defuse its timer so the
	// 5s AfterFunc never fires PushDNSConfigToAgent after the test ends.
	debouncedDNSSyncsMutex.Lock()
	req, ok := debouncedDNSSyncs[agentID]
	if ok {
		req.timer.Stop()
		delete(debouncedDNSSyncs, agentID)
	}
	debouncedDNSSyncsMutex.Unlock()

	if !ok {
		t.Fatal("expected a registered debounced sync request")
	}
}

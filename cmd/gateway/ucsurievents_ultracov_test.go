package main

import (
	"sync"
	"testing"
	"time"
)

// Coverage tests for cmd/gateway/suricata_websocket_events.go.
//
// Strategy: these WebSocket event handlers are methods on *Gateway that
// validate the incoming message, parse fields, then fan out to broadcast
// helpers (BroadcastToFrontendClients / broadcast* -> browserClients map) and,
// for some paths, the Suricata repository / session manager.
//
// The broadcast helpers are safe to drive with an EMPTY browserClients map
// (range over the empty map is a no-op, no live WebSocket needed). The DB
// paths are driven with a go-sqlmock-backed DatabaseManager (newSQLMockDBManager
// from test_db_helper_test.go) so that RecordStatus/RecordAlert/SetSuricata*
// return an error the handler logs and returns from -- exercising the parse +
// validation branches without a real database and without panicking on a nil
// *sql.DB.
//
// All top-level identifiers are prefixed "UcSuriEvents" for collision-free merge.

// UcSuriEventsNewGateway returns a *Gateway wired with just enough state for the
// broadcast helpers and Suricata session manager to run without panicking.
func UcSuriEventsNewGateway() *Gateway {
	return &Gateway{
		browserClients:         map[*BrowserClient]bool{},
		browserClientsMutex:    sync.RWMutex{},
		agents:                 map[string]*AgentConnection{},
		suricataSessionManager: NewSuricataSessionManager(),
	}
}

// UcSuriEventsRecentTS returns a timestamp that passes validateSuricataMessage
// (not older than 5 minutes, not more than 1 minute in the future).
func UcSuriEventsRecentTS() time.Time {
	return time.Now().Add(-1 * time.Second)
}

func TestUcSuriEventsCheckHealthConditions(t *testing.T) {
	g := UcSuriEventsNewGateway()

	tests := []struct {
		name   string
		status *SuricataStatus
	}{
		{
			name:   "all healthy triggers nothing",
			status: &SuricataStatus{Installed: true, ServiceRunning: true, DropRate: 0.1, CPUUsage: 10, AlertsCritical: 0},
		},
		{
			name:   "service down triggers critical alert",
			status: &SuricataStatus{Installed: true, ServiceRunning: false},
		},
		{
			name:   "high drop rate triggers warning",
			status: &SuricataStatus{Installed: true, ServiceRunning: true, DropRate: 7.5},
		},
		{
			name:   "high cpu triggers warning",
			status: &SuricataStatus{Installed: true, ServiceRunning: true, CPUUsage: 95.0},
		},
		{
			name:   "critical alerts triggers critical alert",
			status: &SuricataStatus{Installed: true, ServiceRunning: true, AlertsCritical: 4},
		},
		{
			name:   "not installed short-circuits service-down check",
			status: &SuricataStatus{Installed: false, ServiceRunning: false},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// Must not panic regardless of which alert branches fire.
			g.checkSuricataHealthConditions("agent-health-test", tc.status)
		})
	}
}

func TestUcSuriEventsCheckUpdateResponse(t *testing.T) {
	g := UcSuriEventsNewGateway()
	agent := &AgentConnection{ID: "agent-upd-1"}
	msg := GatewayMessage{
		Type:      "suricata_check_update_response",
		AgentID:   "agent-upd-1",
		Timestamp: UcSuriEventsRecentTS(),
		Data:      map[string]interface{}{"update_available": true, "current": "7.0.0", "latest": "7.0.2"},
	}
	// No frontend clients registered -> broadcast is a no-op; must not panic.
	g.handleSuricataCheckUpdateResponse(agent, msg)
}

func TestUcSuriEventsCheckRulesetUpdateResponse(t *testing.T) {
	g := UcSuriEventsNewGateway()
	agent := &AgentConnection{ID: "agent-rules-1"}
	msg := GatewayMessage{
		Type:      "suricata_check_ruleset_update_response",
		AgentID:   "agent-rules-1",
		Timestamp: UcSuriEventsRecentTS(),
		Data:      map[string]interface{}{"ruleset_update_available": false},
	}
	g.handleSuricataCheckRulesetUpdateResponse(agent, msg)
}

func TestUcSuriEventsUpdateRulesResponse(t *testing.T) {
	g := UcSuriEventsNewGateway()
	agent := &AgentConnection{ID: "agent-rules-2"}
	msg := GatewayMessage{
		Type:      "suricata_update_rules_response",
		AgentID:   "agent-rules-2",
		Timestamp: UcSuriEventsRecentTS(),
		Data:      map[string]interface{}{"success": true, "rules_loaded": 30000},
	}
	g.handleSuricataUpdateRulesResponse(agent, msg)
}

func TestUcSuriEventsHomeNetUpdateResponse(t *testing.T) {
	g := UcSuriEventsNewGateway()
	agent := &AgentConnection{ID: "agent-homenet-1"}

	// Success branch.
	g.handleSuricataHomeNetUpdateResponse(agent, GatewayMessage{
		Type:      "suricata_home_net_update_response",
		AgentID:   "agent-homenet-1",
		Timestamp: UcSuriEventsRecentTS(),
		Data:      map[string]interface{}{"success": true, "message": "HOME_NET applied"},
	})

	// Failure branch.
	g.handleSuricataHomeNetUpdateResponse(agent, GatewayMessage{
		Type:      "suricata_home_net_update_response",
		AgentID:   "agent-homenet-1",
		Timestamp: UcSuriEventsRecentTS(),
		Data:      map[string]interface{}{"success": false, "message": "invalid CIDR"},
	})
}

func TestUcSuriEventsInstallProgressInvalidMessage(t *testing.T) {
	g := UcSuriEventsNewGateway()
	agent := &AgentConnection{ID: "agent-install-1"}
	// Missing Data payload -> validateSuricataMessage fails -> early return.
	msg := GatewayMessage{
		Type:      "suricata_install_progress",
		AgentID:   "agent-install-1",
		Timestamp: UcSuriEventsRecentTS(),
		Data:      nil,
	}
	g.handleSuricataInstallProgress(agent, msg)
}

func TestUcSuriEventsInstallProgressInvalidStep(t *testing.T) {
	g := UcSuriEventsNewGateway()
	agent := &AgentConnection{ID: "agent-install-2"}
	// Unknown step -> validated message but step rejected -> early return.
	msg := GatewayMessage{
		Type:      "suricata_install_progress",
		AgentID:   "agent-install-2",
		Timestamp: UcSuriEventsRecentTS(),
		Data:      map[string]interface{}{"step": "bogus", "progress": float64(10)},
	}
	g.handleSuricataInstallProgress(agent, msg)
}

func TestUcSuriEventsInstallProgressValidStepInProgress(t *testing.T) {
	g := UcSuriEventsNewGateway()
	agent := &AgentConnection{ID: "agent-install-3"}
	// Valid step, non-completion -> broadcasts + session broadcast (no session
	// mapped -> returns nil); does NOT touch the DB. Must not panic.
	msg := GatewayMessage{
		Type:      "suricata_install_progress",
		AgentID:   "agent-install-3",
		Timestamp: UcSuriEventsRecentTS(),
		Data: map[string]interface{}{
			"step":     "packages",
			"progress": float64(45),
			"log":      "installing packages",
			"status":   "in_progress",
		},
	}
	g.handleSuricataInstallProgress(agent, msg)
}

func TestUcSuriEventsInstallProgressErrorStatus(t *testing.T) {
	g := UcSuriEventsNewGateway()
	agent := &AgentConnection{ID: "agent-install-4"}
	// Error status branch on a valid step.
	msg := GatewayMessage{
		Type:      "suricata_install_progress",
		AgentID:   "agent-install-4",
		Timestamp: UcSuriEventsRecentTS(),
		Data: map[string]interface{}{
			"step":     "rules",
			"progress": float64(60),
			"status":   "error",
			"error":    "download failed",
		},
	}
	g.handleSuricataInstallProgress(agent, msg)
}

func TestUcSuriEventsInstallProgressVerifySuccess(t *testing.T) {
	g := UcSuriEventsNewGateway()
	// verify+success calls updateAgentSuricataInstalled -> needs a DB manager.
	// With sqlmock and no registered expectation the update errors and is
	// logged; the handler must not panic.
	g.dbManager = newSQLMockDBManager(t)
	agent := &AgentConnection{ID: "agent-install-5"}
	msg := GatewayMessage{
		Type:      "suricata_install_progress",
		AgentID:   "agent-install-5",
		Timestamp: UcSuriEventsRecentTS(),
		Data: map[string]interface{}{
			"step":     "verify",
			"progress": float64(100),
			"status":   "success",
		},
	}
	g.handleSuricataInstallProgress(agent, msg)
}

func TestUcSuriEventsStatusUpdateInvalidMessage(t *testing.T) {
	g := UcSuriEventsNewGateway()
	agent := &AgentConnection{ID: "agent-status-1"}
	// Timestamp far in the past -> validateSuricataMessage fails -> early return,
	// so no DB access happens.
	msg := GatewayMessage{
		Type:      "suricata_status_update",
		AgentID:   "agent-status-1",
		Timestamp: time.Now().Add(-10 * time.Minute),
		Data:      map[string]interface{}{"installed": true},
	}
	g.handleSuricataStatusUpdate(agent, msg)
}

func TestUcSuriEventsStatusUpdateStoreFails(t *testing.T) {
	g := UcSuriEventsNewGateway()
	g.dbManager = newSQLMockDBManager(t)
	agent := &AgentConnection{ID: "agent-status-2"}
	// Valid message -> fields extracted -> RecordStatus errors (no sqlmock
	// expectation) -> handler logs and returns. Exercises the parse path.
	msg := GatewayMessage{
		Type:      "suricata_status_update",
		AgentID:   "agent-status-2",
		Timestamp: UcSuriEventsRecentTS(),
		Data: map[string]interface{}{
			"installed":          true,
			"service_running":    true,
			"interface":          "eth0",
			"home_net":           "10.0.0.0/8",
			"mode":               "ids",
			"packets_per_second": float64(1000),
			"drop_rate":          float64(0.5),
		},
	}
	g.handleSuricataStatusUpdate(agent, msg)
}

func TestUcSuriEventsAlertEventInvalidMessage(t *testing.T) {
	g := UcSuriEventsNewGateway()
	agent := &AgentConnection{ID: "agent-alert-1"}
	// AgentID too short in the message -> validation fails -> early return.
	msg := GatewayMessage{
		Type:      "suricata_alert",
		AgentID:   "ab",
		Timestamp: UcSuriEventsRecentTS(),
		Data:      map[string]interface{}{"src_ip": "1.2.3.4", "signature": "x"},
	}
	g.handleSuricataAlertEvent(agent, msg)
}

func TestUcSuriEventsAlertEventMissingSrcIP(t *testing.T) {
	g := UcSuriEventsNewGateway()
	agent := &AgentConnection{ID: "agent-alert-2"}
	// Valid message but no src_ip -> handler logs and returns before any DB.
	msg := GatewayMessage{
		Type:      "suricata_alert",
		AgentID:   "agent-alert-2",
		Timestamp: UcSuriEventsRecentTS(),
		Data:      map[string]interface{}{"signature": "ET SCAN test"},
	}
	g.handleSuricataAlertEvent(agent, msg)
}

func TestUcSuriEventsAlertEventMissingSignature(t *testing.T) {
	g := UcSuriEventsNewGateway()
	agent := &AgentConnection{ID: "agent-alert-3"}
	// src_ip present but signature missing -> handler logs and returns.
	msg := GatewayMessage{
		Type:      "suricata_alert",
		AgentID:   "agent-alert-3",
		Timestamp: UcSuriEventsRecentTS(),
		Data:      map[string]interface{}{"src_ip": "203.0.113.9"},
	}
	g.handleSuricataAlertEvent(agent, msg)
}

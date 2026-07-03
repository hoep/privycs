package main

import (
	"testing"
	"time"
)

// p1crowapiwebsGateway builds a minimal *Gateway backed by a sqlmock DB with no
// expectations registered (any query errors out, exercising the error-handling
// branches of the WebSocket handlers under test without touching a real DB).
func p1crowapiwebsGateway(t *testing.T) *Gateway {
	t.Helper()
	return &Gateway{dbManager: newSQLMockDBManager(t)}
}

// TestP1CrowApiWebsHandleCrowdSecStatusUpdate verifies the handler runs to
// completion (logs the DB error) without panicking.
func TestP1CrowApiWebsHandleCrowdSecStatusUpdate(t *testing.T) {
	g := p1crowapiwebsGateway(t)
	agent := &AgentConnection{ID: "agent-1"}
	msg := GatewayMessage{
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"action":          "start",
			"service_running": true,
			"bouncer_mode":    "iptables",
		},
	}

	g.handleCrowdSecStatusUpdate(agent, msg)
}

// TestP1CrowApiWebsHandleCrowdSecMetrics verifies metrics extraction and the
// (erroring) DB store path run without panicking.
func TestP1CrowApiWebsHandleCrowdSecMetrics(t *testing.T) {
	g := p1crowapiwebsGateway(t)
	agent := &AgentConnection{ID: "agent-1"}
	msg := GatewayMessage{
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"service_running":   true,
			"bouncer_installed": true,
			"bouncer_mode":      "iptables",
			"total_decisions":   float64(10),
			"active_bans":       float64(5),
			"collections_count": float64(3),
			"scenarios_count":   float64(7),
			"collections_list":  []interface{}{"crowdsecurity/linux"},
			"scenarios_list":    []interface{}{"crowdsecurity/ssh-bf"},
			"ipset_size_v4":     float64(100),
			"ipset_size_v6":     float64(2),
		},
	}

	g.handleCrowdSecMetrics(agent, msg)
}

// TestP1CrowApiWebsHandleCrowdSecAlert verifies alert parsing + (erroring) DB
// store path run without panicking.
func TestP1CrowApiWebsHandleCrowdSecAlert(t *testing.T) {
	g := p1crowapiwebsGateway(t)
	agent := &AgentConnection{ID: "agent-1"}
	msg := GatewayMessage{
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"scenario":     "crowdsecurity/ssh-bf",
			"message":      "test alert",
			"events_count": float64(3),
		},
	}

	g.handleCrowdSecAlert(agent, msg)
}

// TestP1CrowApiWebsHandleCrowdSecDecision verifies decision parsing + (erroring)
// DB store path run without panicking, including the isIPAlreadyBanned +
// LogSystemEvent downstream calls in broadcastSecurityBanCreated.
func TestP1CrowApiWebsHandleCrowdSecDecision(t *testing.T) {
	g := p1crowapiwebsGateway(t)
	agent := &AgentConnection{ID: "agent-1"}
	msg := GatewayMessage{
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"decision_id":   "dec-1",
			"ip_address":    "10.0.0.5",
			"decision_type": "ban",
			"origin":        "crowdsec",
			"scenario":      "crowdsecurity/ssh-bf",
			"scope":         "ip",
			"value":         "10.0.0.5",
			"duration":      "4h",
		},
	}

	g.handleCrowdSecDecision(agent, msg)
}

// TestP1CrowApiWebsHandleCrowdSecDecisionsFullSyncMissingDecisions verifies the
// handler returns early (no DB call) when the "decisions" key is absent.
func TestP1CrowApiWebsHandleCrowdSecDecisionsFullSyncMissingDecisions(t *testing.T) {
	g := &Gateway{} // no DB manager at all -- must not be touched on this path
	agent := &AgentConnection{ID: "agent-1"}
	msg := GatewayMessage{Data: map[string]interface{}{}}

	g.handleCrowdSecDecisionsFullSync(agent, msg)
}

// TestP1CrowApiWebsHandleCrowdSecDecisionsFullSyncInvalidType verifies the
// handler returns early (no DB call) when "decisions" is not an array.
func TestP1CrowApiWebsHandleCrowdSecDecisionsFullSyncInvalidType(t *testing.T) {
	g := &Gateway{} // no DB manager at all -- must not be touched on this path
	agent := &AgentConnection{ID: "agent-1"}
	msg := GatewayMessage{Data: map[string]interface{}{
		"decisions": "not-an-array",
	}}

	g.handleCrowdSecDecisionsFullSync(agent, msg)
}

// TestP1CrowApiWebsHandleCrowdSecDecisionsFullSyncEmptyArray verifies the
// handler proceeds through the (erroring) batch-upsert DB path without
// panicking when given an empty decisions array.
func TestP1CrowApiWebsHandleCrowdSecDecisionsFullSyncEmptyArray(t *testing.T) {
	g := p1crowapiwebsGateway(t)
	agent := &AgentConnection{ID: "agent-1"}
	msg := GatewayMessage{Data: map[string]interface{}{
		"decisions": []interface{}{},
	}}

	g.handleCrowdSecDecisionsFullSync(agent, msg)
}

package main

import (
	"testing"
	"time"
)

// TestP1SuriActiBroaBroadcastSuricataAlertActivityNil verifies a nil alert is a no-op
// (does not panic).
func TestP1SuriActiBroaBroadcastSuricataAlertActivityNil(t *testing.T) {
	g := &Gateway{}
	g.broadcastSuricataAlertActivity(nil)
}

// TestP1SuriActiBroaBroadcastSuricataAlertActivity verifies a populated alert can be
// broadcast without panicking when there are no connected frontend clients.
func TestP1SuriActiBroaBroadcastSuricataAlertActivity(t *testing.T) {
	g := &Gateway{}
	alert := &SuricataAlertEvent{
		AlertID:     "alert-1",
		AgentID:     "agent-1",
		Timestamp:   time.Now(),
		Severity:    "high",
		Signature:   "ET TEST signature",
		SignatureID: 12345,
		Category:    "Test",
		SrcIP:       "10.0.0.1",
		SrcPort:     1234,
		DestIP:      "10.0.0.2",
		DestPort:    443,
		Proto:       "TCP",
	}
	g.broadcastSuricataAlertActivity(alert)
}

// TestP1SuriActiBroaBroadcastSuricataAutoBanActivity verifies the auto-ban broadcast
// path does not panic with no connected frontend clients.
func TestP1SuriActiBroaBroadcastSuricataAutoBanActivity(t *testing.T) {
	g := &Gateway{}
	g.broadcastSuricataAutoBanActivity("agent-1", "10.0.0.1", "ET TEST signature", "high", "alert-1", time.Now())
}

// TestP1SuriActiBroaBroadcastSuricataAlertToActivityFeedNil verifies a nil alert is a no-op.
func TestP1SuriActiBroaBroadcastSuricataAlertToActivityFeedNil(t *testing.T) {
	g := &Gateway{}
	g.broadcastSuricataAlertToActivityFeed(nil)
}

// TestP1SuriActiBroaBroadcastSuricataAlertToActivityFeedDropSkipped verifies alerts
// whose signature contains "ET DROP" are skipped (still must not panic).
func TestP1SuriActiBroaBroadcastSuricataAlertToActivityFeedDropSkipped(t *testing.T) {
	g := &Gateway{}
	alert := &SuricataAlert{
		AlertID:   "alert-2",
		AgentID:   "agent-1",
		Timestamp: time.Now(),
		Severity:  "low",
		Signature: "ET DROP Spamhaus block",
		SrcIP:     "10.0.0.1",
	}
	g.broadcastSuricataAlertToActivityFeed(alert)
}

// TestP1SuriActiBroaBroadcastSuricataAlertToActivityFeed verifies a normal (non-DROP)
// alert can be broadcast without panicking.
func TestP1SuriActiBroaBroadcastSuricataAlertToActivityFeed(t *testing.T) {
	g := &Gateway{}
	alert := &SuricataAlert{
		AlertID:     "alert-3",
		AgentID:     "agent-1",
		Timestamp:   time.Now(),
		Severity:    "critical",
		Signature:   "ET TEST alert signature",
		SignatureID: 5555,
		Category:    "Test",
		SrcIP:       "10.0.0.1",
		SrcPort:     80,
		DestIP:      "10.0.0.2",
		DestPort:    443,
		Proto:       "TCP",
	}
	g.broadcastSuricataAlertToActivityFeed(alert)
}

// TestP1SuriActiBroaLogAndBroadcastSuricataAlert verifies the combined log+broadcast
// helper runs without panicking.
func TestP1SuriActiBroaLogAndBroadcastSuricataAlert(t *testing.T) {
	g := &Gateway{}
	alert := &SuricataAlertEvent{
		AlertID:     "alert-4",
		AgentID:     "agent-1",
		Timestamp:   time.Now(),
		Severity:    "medium",
		Signature:   "ET TEST alert signature",
		SignatureID: 42,
		Category:    "Test",
		SrcIP:       "10.0.0.1",
		SrcPort:     80,
		DestIP:      "10.0.0.2",
		DestPort:    443,
		Proto:       "UDP",
	}
	g.LogAndBroadcastSuricataAlert(alert)
}

// TestP1SuriActiBroaLogAndBroadcastSuricataAutoBan verifies the combined
// log+broadcast auto-ban helper runs without panicking.
func TestP1SuriActiBroaLogAndBroadcastSuricataAutoBan(t *testing.T) {
	g := &Gateway{}
	g.LogAndBroadcastSuricataAutoBan("agent-1", "10.0.0.1", "ET TEST signature", "high", "alert-5")
}

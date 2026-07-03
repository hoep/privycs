package main

import (
	"testing"
	"time"
)

func TestP3CompMoniNewComplianceMonitor(t *testing.T) {
	gw := &Gateway{}
	m := NewComplianceMonitor(gw)

	if m == nil {
		t.Fatal("expected non-nil ComplianceMonitor")
	}
	if m.gateway != gw {
		t.Error("expected gateway to be the same instance passed in")
	}
	if m.enforcer == nil {
		t.Error("expected a non-nil enforcer")
	}
	if m.interval != 1*time.Hour {
		t.Errorf("expected default interval of 1h, got %v", m.interval)
	}
}

// auditAllAgents with zero connected agents must return immediately without
// touching the database.
func TestP3CompMoniAuditAllAgents_NoAgents(t *testing.T) {
	gw := &Gateway{}
	m := NewComplianceMonitor(gw)

	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("auditAllAgents panicked: %v", r)
		}
	}()

	m.auditAllAgents()
}

// auditAllAgents with a connected (but not yet code-fetchable) agent drives
// the failure branch: fetchAgentCode is a not-yet-implemented placeholder
// that always errors, so auditAgent fails and recordComplianceViolation
// records it via the (mocked) DB.
func TestP3CompMoniAuditAllAgents_WithAgentRecordsViolation(t *testing.T) {
	gw := &Gateway{
		dbManager: newSQLMockDBManager(t),
		agents: map[string]*AgentConnection{
			"agent-1": {ID: "agent-1"},
		},
	}
	m := NewComplianceMonitor(gw)

	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("auditAllAgents panicked: %v", r)
		}
	}()

	m.auditAllAgents()
}

// auditAgent always fails today because fetchAgentCode is an unimplemented
// placeholder that unconditionally returns an error.
func TestP3CompMoniAuditAgent_FetchNotImplemented(t *testing.T) {
	gw := &Gateway{}
	m := NewComplianceMonitor(gw)

	err := m.auditAgent("agent-1")
	if err == nil {
		t.Fatal("expected error since fetchAgentCode is not yet implemented")
	}
}

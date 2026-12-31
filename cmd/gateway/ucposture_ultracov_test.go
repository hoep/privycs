package main

import (
	"testing"
)

// UcPostureNewHandler builds a PostureReportHandler wired to a bare Gateway
// (nil connectionPool + nil notificationDispatcher). The pure evaluation
// helpers and the enforcement/notification paths tolerate these nils without
// panicking, which lets us exercise them without a live database or WebSocket.
func UcPostureNewHandler() *PostureReportHandler {
	return NewPostureReportHandler(&Gateway{})
}

func TestUcPostureNewPostureReportHandler(t *testing.T) {
	g := &Gateway{}
	h := NewPostureReportHandler(g)
	if h == nil {
		t.Fatal("NewPostureReportHandler returned nil")
	}
	if h.gateway != g {
		t.Fatal("gateway not wired through")
	}
	if h.cacheRefresh == 0 {
		t.Fatal("cacheRefresh should be initialised")
	}
}

func TestUcPostureExtractValue(t *testing.T) {
	h := UcPostureNewHandler()

	tests := []struct {
		name   string
		report map[string]interface{}
		key    string
		want   string
	}{
		{"string", map[string]interface{}{"os": "linux"}, "os", "linux"},
		{"bool_true", map[string]interface{}{"fw": true}, "fw", "true"},
		{"bool_false", map[string]interface{}{"fw": false}, "fw", "false"},
		{"float_int", map[string]interface{}{"n": float64(5)}, "n", "5"},
		{"float_frac", map[string]interface{}{"n": float64(1.5)}, "n", "1.5"},
		{"unsupported_type", map[string]interface{}{"x": []int{1}}, "x", ""},
		{"missing_key", map[string]interface{}{"os": "linux"}, "absent", ""},
	}

	for _, tc := range tests {
		if got := h.extractValue(tc.report, tc.key); got != tc.want {
			t.Errorf("%s: extractValue = %q, want %q", tc.name, got, tc.want)
		}
	}
}

func TestUcPostureMatchOperator(t *testing.T) {
	h := UcPostureNewHandler()

	tests := []struct {
		actual, operator, expected string
		want                       bool
	}{
		{"Linux", "equals", "linux", true},
		{"linux", "equals", "windows", false},
		{"linux", "not_equals", "windows", true},
		{"linux", "not_equals", "LINUX", false},
		{"5", "gte", "3", true},
		{"2", "gte", "3", false},
		{"2", "lte", "3", true},
		{"5", "lte", "3", false},
		// non-numeric operands fall back to string comparison
		{"bbb", "gte", "aaa", true},
		{"aaa", "lte", "bbb", true},
		{"OpenSSL 3.0", "contains", "openssl", true},
		{"nothing", "contains", "openssl", false},
		{"v1.2.3", "regex", `v\d+\.\d+\.\d+`, true},
		{"broken", "regex", `v\d+`, false},
		// invalid regex compiles to false, never panics
		{"anything", "regex", "([", false},
		{"x", "unknown_operator", "y", false},
	}

	for _, tc := range tests {
		if got := h.matchOperator(tc.actual, tc.operator, tc.expected); got != tc.want {
			t.Errorf("matchOperator(%q,%q,%q) = %v, want %v",
				tc.actual, tc.operator, tc.expected, got, tc.want)
		}
	}
}

func TestUcPostureEvaluateRulesViolation(t *testing.T) {
	h := UcPostureNewHandler()

	rules := []postureRuleEntry{
		{PolicyID: 1, PolicyName: "FW", PolicyAction: "block", CheckType: "firewall", Operator: "equals", ExpectedValue: "true"},
		{PolicyID: 2, PolicyName: "OS", PolicyAction: "warn", CheckType: "os", Operator: "equals", ExpectedValue: "linux"},
	}
	report := map[string]interface{}{
		"firewall": false,   // violates rule 1 (got "false" != "true")
		"os":       "linux", // satisfies rule 2
	}

	violations := h.evaluateRules(report, rules)
	if len(violations) != 1 {
		t.Fatalf("expected 1 violation, got %d: %v", len(violations), violations)
	}
	if violations[0]["policy_id"] != 1 {
		t.Errorf("wrong violating policy: %v", violations[0])
	}
}

func TestUcPostureEvaluateRulesMissingValueSkipped(t *testing.T) {
	h := UcPostureNewHandler()

	rules := []postureRuleEntry{
		{PolicyID: 3, PolicyName: "AV", PolicyAction: "warn", CheckType: "antivirus", Operator: "equals", ExpectedValue: "true"},
	}
	// antivirus key missing AND flagged as a per-field collection error -->
	// treated as a gap, not a violation.
	report := map[string]interface{}{
		"_errors": map[string]interface{}{"antivirus": "probe timed out"},
	}

	violations := h.evaluateRules(report, rules)
	if len(violations) != 0 {
		t.Fatalf("missing value must not count as a violation, got %v", violations)
	}
}

func TestUcPostureEvaluateRulesAllCompliant(t *testing.T) {
	h := UcPostureNewHandler()

	rules := []postureRuleEntry{
		{PolicyID: 4, PolicyName: "OS", PolicyAction: "warn", CheckType: "os", Operator: "equals", ExpectedValue: "linux"},
	}
	report := map[string]interface{}{"os": "linux"}

	if v := h.evaluateRules(report, rules); len(v) != 0 {
		t.Fatalf("expected no violations, got %v", v)
	}
}

func TestUcPostureEnforceViolationsPriority(t *testing.T) {
	h := UcPostureNewHandler()
	agent := NewAgentConnection(nil, "127.0.0.1:1")
	agent.ID = "agent-x"

	// warn only
	warnOnly := []map[string]interface{}{
		{"policy_action": "warn", "policy_name": "P1", "check_type": "os", "actual_value": "windows", "expected_value": "linux"},
	}
	if got, _ := h.enforceViolations(agent, warnOnly, false); got != "warn" {
		t.Errorf("warn-only: got %q, want warn", got)
	}

	// A stored quarantine policy counts as block (quarantine was removed as a
	// separate action; it dropped the same traffic).
	quarantine := []map[string]interface{}{
		{"policy_action": "warn", "policy_name": "P1", "check_type": "a", "actual_value": "x", "expected_value": "y"},
		{"policy_action": "quarantine", "policy_name": "P2", "check_type": "b", "actual_value": "x", "expected_value": "y"},
	}
	if got, _ := h.enforceViolations(agent, quarantine, false); got != "block" {
		t.Errorf("quarantine: got %q, want block", got)
	}

	// block outranks everything (also exercises the >2 summary-truncation path)
	block := []map[string]interface{}{
		{"policy_action": "warn", "policy_name": "P1", "check_type": "a", "actual_value": "x", "expected_value": "y"},
		{"policy_action": "quarantine", "policy_name": "P2", "check_type": "b", "actual_value": "x", "expected_value": "y"},
		{"policy_action": "block", "policy_name": "P3", "check_type": "c", "actual_value": "x", "expected_value": "y"},
		{"policy_action": "warn", "policy_name": "P4", "check_type": "d", "actual_value": "x", "expected_value": "y"},
	}
	if got, _ := h.enforceViolations(agent, block, false); got != "block" {
		t.Errorf("block: got %q, want block", got)
	}
}

func TestUcPostureLiftAndSendEnforcement(t *testing.T) {
	h := UcPostureNewHandler()
	agent := NewAgentConnection(nil, "127.0.0.1:1")
	agent.ID = "agent-y"
	agent.Hostname = "host-y"

	// nil Conn -> SendMessage returns an error which is logged; must not panic.
	h.sendEnforcementToAgent(agent, "none")
	h.sendEnforcementToAgent(agent, "block")
	h.liftEnforcement(agent)
}

func TestUcPostureSendNotificationNilDispatcher(t *testing.T) {
	h := UcPostureNewHandler()
	agent := NewAgentConnection(nil, "127.0.0.1:1")
	agent.ID = "agent-z"
	agent.Hostname = "host-z"

	// notificationDispatcher is nil -> every action must early-return silently.
	for _, action := range []string{"warn", "quarantine", "block", "compliant", "bogus"} {
		h.sendPostureNotification(agent, action, "policy", "details", 1)
	}
}

func TestUcPostureHandleReportEarlyReturns(t *testing.T) {
	agent := NewAgentConnection(nil, "127.0.0.1:1")
	agent.ID = "agent-early"

	// nil connectionPool -> return before touching the DB.
	h := NewPostureReportHandler(&Gateway{})
	h.HandlePostureReport(agent, GatewayMessage{Type: "posture_report", Data: map[string]interface{}{"os": "linux"}})

	// Also cover the nil-Data guard (still nil connectionPool, guard order does
	// not matter for the no-panic assertion).
	h.HandlePostureReport(agent, GatewayMessage{Type: "posture_report", Data: nil})
}

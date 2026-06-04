package main

import (
	"database/sql"
	"errors"
	"testing"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
)

// Characterization tests for cmd/gateway/agent_config_agent_api_handlers.go.
//
// NOTE: Despite the "api_handlers" filename, every exported function in the
// target file is a WebSocket message handler with signature
//   func (g *Gateway) handleXxx(agent *AgentConnection, msg GatewayMessage)
// (plus a few internal DB/parse helpers). None of them are HTTP handlers, so
// there are no HTTP status codes to assert. These tests instead pin the
// CURRENT observable behavior through two channels:
//   1. the database side-effects (verified with go-sqlmock expectations), and
//   2. the response-channel delivery / return values of the dispatch handlers.
//
// go-sqlmock matches SQL with regexp by default, so we only assert on stable
// substrings of the inline SQL the handlers run.

// newConfigAgentAPITestGateway builds a Gateway backed by sqlmock. Uniquely
// named to avoid collisions with other test files in package main.
func newConfigAgentAPITestGateway(t *testing.T) (*Gateway, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return &Gateway{
		dbManager:            &DatabaseManager{connectionPool: &ConnectionPoolManager{currentDB: db}},
		agents:               map[string]*AgentConnection{},
		pendingCommands:      map[string]chan *GatewayMessage{},
		pendingConfigUpdates: map[string]*ConfigUpdateContext{},
	}, mock
}

// -----------------------------------------------------------------------------
// Pure helpers: getString / parseDriftItems / parseActualState
// -----------------------------------------------------------------------------

func TestConfigAgentAPI_GetString(t *testing.T) {
	m := map[string]interface{}{"a": "hello", "b": 7}
	if got := getString(m, "a"); got != "hello" {
		t.Errorf("getString(a) = %q, want %q", got, "hello")
	}
	// Non-string value yields empty string.
	if got := getString(m, "b"); got != "" {
		t.Errorf("getString(b) = %q, want empty", got)
	}
	// Missing key yields empty string.
	if got := getString(m, "missing"); got != "" {
		t.Errorf("getString(missing) = %q, want empty", got)
	}
}

func TestConfigAgentAPI_ParseDriftItems(t *testing.T) {
	raw := []interface{}{
		map[string]interface{}{
			"drift_type":     "added",
			"resource_type":  "rule",
			"resource_path":  "/foo",
			"expected_value": "x",
			"actual_value":   "y",
		},
		"not-a-map", // skipped: not a map[string]interface{}
	}
	items := parseDriftItems(raw)
	if len(items) != 1 {
		t.Fatalf("parseDriftItems len = %d, want 1", len(items))
	}
	got := items[0]
	if got.DriftType != "added" || got.ResourceType != "rule" || got.ResourcePath != "/foo" {
		t.Errorf("parseDriftItems item = %+v", got)
	}
	if got.ExpectedValue != "x" || got.ActualValue != "y" {
		t.Errorf("parseDriftItems values = %v / %v", got.ExpectedValue, got.ActualValue)
	}
}

func TestConfigAgentAPI_ParseDriftItems_Empty(t *testing.T) {
	if items := parseDriftItems(nil); items != nil {
		t.Errorf("parseDriftItems(nil) = %v, want nil", items)
	}
}

func TestConfigAgentAPI_ParseActualState_Present(t *testing.T) {
	out := parseActualState(map[string]interface{}{"actual_state": map[string]interface{}{"k": "v"}})
	if out == nil {
		t.Fatalf("parseActualState returned nil for present state")
	}
	if string(out) != `{"k":"v"}` {
		t.Errorf("parseActualState = %s, want {\"k\":\"v\"}", string(out))
	}
}

func TestConfigAgentAPI_ParseActualState_Absent(t *testing.T) {
	if out := parseActualState(map[string]interface{}{}); out != nil {
		t.Errorf("parseActualState(absent) = %v, want nil", out)
	}
	if out := parseActualState(map[string]interface{}{"actual_state": nil}); out != nil {
		t.Errorf("parseActualState(nil value) = %v, want nil", out)
	}
}

// -----------------------------------------------------------------------------
// upsertDriftItem: SELECT-then-INSERT / SELECT-then-UPDATE / error
// -----------------------------------------------------------------------------

func TestConfigAgentAPI_UpsertDriftItem_NotExisting_Inserts(t *testing.T) {
	g, mock := newConfigAgentAPITestGateway(t)
	db := g.dbManager.GetDB()

	mock.ExpectQuery("SELECT id FROM agent_config_drift").
		WillReturnError(sql.ErrNoRows)
	mock.ExpectExec("INSERT INTO agent_config_drift").
		WillReturnResult(sqlmock.NewResult(1, 1))

	g.upsertDriftItem(db, "agent-1", "firewall", "2026-01-01T00:00:00Z", DriftItemType{
		DriftType: "added", ResourceType: "rule", ResourcePath: "/p",
		ExpectedValue: "e", ActualValue: "a",
	})

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestConfigAgentAPI_UpsertDriftItem_Existing_Updates(t *testing.T) {
	g, mock := newConfigAgentAPITestGateway(t)
	db := g.dbManager.GetDB()

	mock.ExpectQuery("SELECT id FROM agent_config_drift").
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(int64(42)))
	mock.ExpectExec("UPDATE agent_config_drift").
		WillReturnResult(sqlmock.NewResult(0, 1))

	g.upsertDriftItem(db, "agent-1", "firewall", "2026-01-01T00:00:00Z", DriftItemType{
		DriftType: "changed", ResourceType: "rule", ResourcePath: "/p",
	})

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestConfigAgentAPI_UpsertDriftItem_SelectError_NoWrite(t *testing.T) {
	g, mock := newConfigAgentAPITestGateway(t)
	db := g.dbManager.GetDB()

	// Non-ErrNoRows error -> logs and returns; NO insert/update is attempted.
	mock.ExpectQuery("SELECT id FROM agent_config_drift").
		WillReturnError(errors.New("boom"))

	g.upsertDriftItem(db, "agent-1", "firewall", "now", DriftItemType{DriftType: "x"})

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// -----------------------------------------------------------------------------
// handleDriftDetected
// -----------------------------------------------------------------------------

func TestConfigAgentAPI_HandleDriftDetected_MissingModuleName_NoDB(t *testing.T) {
	g, mock := newConfigAgentAPITestGateway(t)
	agent := &AgentConnection{ID: "agent-1"}

	// module_name missing -> early return, zero DB activity.
	g.handleDriftDetected(agent, GatewayMessage{Data: map[string]interface{}{}})

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expected no DB calls: %v", err)
	}
}

func TestConfigAgentAPI_HandleDriftDetected_NoItems(t *testing.T) {
	g, mock := newConfigAgentAPITestGateway(t)
	agent := &AgentConnection{ID: "agent-1"}

	// With a module name but no drift_items: mark-checking UPDATE, then
	// resolve UPDATE. The final modules UPDATE is gated on len(items) > 0,
	// so it is NOT run here.
	mock.ExpectExec("UPDATE agent_config_drift SET status = 'checking'").
		WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectExec("UPDATE agent_config_drift SET resolved_at = NOW").
		WillReturnResult(sqlmock.NewResult(0, 2))

	g.handleDriftDetected(agent, GatewayMessage{Data: map[string]interface{}{
		"module_name": "firewall",
		"detected_at": "2026-01-01T00:00:00Z",
	}})

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestConfigAgentAPI_HandleDriftDetected_WithItems(t *testing.T) {
	g, mock := newConfigAgentAPITestGateway(t)
	agent := &AgentConnection{ID: "agent-1"}

	// 1) mark for checking
	mock.ExpectExec("UPDATE agent_config_drift SET status = 'checking'").
		WillReturnResult(sqlmock.NewResult(0, 1))
	// 2) per-item upsert: SELECT existence (not found) -> INSERT
	mock.ExpectQuery("SELECT id FROM agent_config_drift").
		WillReturnError(sql.ErrNoRows)
	mock.ExpectExec("INSERT INTO agent_config_drift").
		WillReturnResult(sqlmock.NewResult(1, 1))
	// 3) resolve any still-checking
	mock.ExpectExec("UPDATE agent_config_drift SET resolved_at = NOW").
		WillReturnResult(sqlmock.NewResult(0, 0))
	// 4) len(items) > 0 -> module status update
	mock.ExpectExec("UPDATE agent_config_modules SET status = 'drift_detected'").
		WillReturnResult(sqlmock.NewResult(0, 1))

	g.handleDriftDetected(agent, GatewayMessage{Data: map[string]interface{}{
		"module_name": "firewall",
		"detected_at": "2026-01-01T00:00:00Z",
		"drift_items": []interface{}{
			map[string]interface{}{
				"drift_type":    "added",
				"resource_type": "rule",
				"resource_path": "/p",
			},
		},
	}})

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// -----------------------------------------------------------------------------
// handleActiveFirewallRulesResponse
// -----------------------------------------------------------------------------

func TestConfigAgentAPI_ActiveFirewallRulesResponse_MissingRequestID(t *testing.T) {
	g, _ := newConfigAgentAPITestGateway(t)
	agent := &AgentConnection{ID: "agent-1"}
	// request_id missing -> early return, nothing observable to assert beyond
	// not panicking.
	g.handleActiveFirewallRulesResponse(agent, GatewayMessage{Data: map[string]interface{}{}})
}

func TestConfigAgentAPI_ActiveFirewallRulesResponse_UnknownRequestID(t *testing.T) {
	g, _ := newConfigAgentAPITestGateway(t)
	agent := &AgentConnection{ID: "agent-1"}
	// Unknown request_id -> logged warning, no delivery, no panic.
	g.handleActiveFirewallRulesResponse(agent, GatewayMessage{Data: map[string]interface{}{
		"request_id": "does-not-exist",
	}})
}

func TestConfigAgentAPI_ActiveFirewallRulesResponse_Delivered(t *testing.T) {
	g, _ := newConfigAgentAPITestGateway(t)
	agent := &AgentConnection{ID: "agent-1"}
	ch := make(chan *GatewayMessage, 1)
	g.pendingCommands["req-1"] = ch

	msg := GatewayMessage{Type: "active_firewall_rules_response", Data: map[string]interface{}{
		"request_id": "req-1",
	}}
	g.handleActiveFirewallRulesResponse(agent, msg)

	select {
	case got := <-ch:
		if got.Data["request_id"] != "req-1" {
			t.Errorf("delivered msg request_id = %v", got.Data["request_id"])
		}
	default:
		t.Fatalf("expected message delivered to pending command channel")
	}
}

// -----------------------------------------------------------------------------
// handleRemoveFirewallRuleResponse
// -----------------------------------------------------------------------------

func TestConfigAgentAPI_RemoveFirewallRuleResponse_MissingRequestID(t *testing.T) {
	g, _ := newConfigAgentAPITestGateway(t)
	agent := &AgentConnection{ID: "agent-1"}
	g.handleRemoveFirewallRuleResponse(agent, GatewayMessage{Data: map[string]interface{}{}})
}

func TestConfigAgentAPI_RemoveFirewallRuleResponse_UnknownRequestID(t *testing.T) {
	g, _ := newConfigAgentAPITestGateway(t)
	agent := &AgentConnection{ID: "agent-1"}
	g.handleRemoveFirewallRuleResponse(agent, GatewayMessage{Data: map[string]interface{}{
		"request_id": "nope",
	}})
}

func TestConfigAgentAPI_RemoveFirewallRuleResponse_Delivered(t *testing.T) {
	g, _ := newConfigAgentAPITestGateway(t)
	agent := &AgentConnection{ID: "agent-1"}
	ch := make(chan *GatewayMessage, 1)
	g.pendingCommands["req-2"] = ch

	g.handleRemoveFirewallRuleResponse(agent, GatewayMessage{Data: map[string]interface{}{
		"request_id": "req-2",
	}})

	select {
	case got := <-ch:
		if got.Data["request_id"] != "req-2" {
			t.Errorf("delivered msg request_id = %v", got.Data["request_id"])
		}
	default:
		t.Fatalf("expected message delivered to pending command channel")
	}
}

// -----------------------------------------------------------------------------
// handleTwoPhaseCommit
// -----------------------------------------------------------------------------

func TestConfigAgentAPI_HandleTwoPhaseCommit_UnknownPendingID(t *testing.T) {
	g, _ := newConfigAgentAPITestGateway(t)
	if ok := g.handleTwoPhaseCommit("nope", "success", "", nil, nil, 0); ok {
		t.Errorf("handleTwoPhaseCommit(unknown) = true, want false")
	}
}

func TestConfigAgentAPI_HandleTwoPhaseCommit_Delivered(t *testing.T) {
	g, _ := newConfigAgentAPITestGateway(t)
	respCh := make(chan *ConfigUpdateResponse, 1)
	g.pendingConfigUpdates["pid-1"] = &ConfigUpdateContext{ResponseChan: respCh}

	ok := g.handleTwoPhaseCommit("pid-1", "success", "", nil,
		map[string]interface{}{"k": "v"}, 123.0)
	if !ok {
		t.Fatalf("handleTwoPhaseCommit(known) = false, want true")
	}

	select {
	case resp := <-respCh:
		if !resp.Success {
			t.Errorf("resp.Success = false, want true for apply_status=success")
		}
		if resp.ApplyStatus != "success" {
			t.Errorf("resp.ApplyStatus = %q", resp.ApplyStatus)
		}
		if resp.DurationMS != 123 {
			t.Errorf("resp.DurationMS = %d, want 123", resp.DurationMS)
		}
	default:
		t.Fatalf("expected response delivered to ResponseChan")
	}
}

func TestConfigAgentAPI_HandleTwoPhaseCommit_NonSuccessStatus(t *testing.T) {
	g, _ := newConfigAgentAPITestGateway(t)
	respCh := make(chan *ConfigUpdateResponse, 1)
	g.pendingConfigUpdates["pid-2"] = &ConfigUpdateContext{ResponseChan: respCh}

	ok := g.handleTwoPhaseCommit("pid-2", "failed", "explode", nil, nil, 5.0)
	if !ok {
		t.Fatalf("handleTwoPhaseCommit returned false")
	}
	resp := <-respCh
	if resp.Success {
		t.Errorf("resp.Success = true, want false for apply_status=failed")
	}
	if resp.Error != "explode" {
		t.Errorf("resp.Error = %q, want explode", resp.Error)
	}
}

// -----------------------------------------------------------------------------
// writeConfigAppliedToDB
// -----------------------------------------------------------------------------

func TestConfigAgentAPI_WriteConfigAppliedToDB_Success(t *testing.T) {
	g, mock := newConfigAgentAPITestGateway(t)

	// UPDATE modules succeeds -> proceed to INSERT apply_actions.
	mock.ExpectExec("UPDATE agent_config_modules SET applied_state").
		WillReturnResult(sqlmock.NewResult(0, 1))
	// The audit row is now stamped with the looked-up integer module version.
	mock.ExpectQuery("SELECT module_version FROM agent_config_modules").
		WillReturnRows(sqlmock.NewRows([]string{"module_version"}).AddRow(3))
	mock.ExpectExec("INSERT INTO agent_apply_actions").
		WillReturnResult(sqlmock.NewResult(1, 1))

	g.writeConfigAppliedToDB(configAppliedData{
		agentID:         "agent-1",
		moduleName:      "firewall",
		applyStatus:     "success",
		changesMadeStr:  "{}",
		applyDurationMS: 10,
	})

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestConfigAgentAPI_WriteConfigAppliedToDB_UpdateError_NoInsert(t *testing.T) {
	g, mock := newConfigAgentAPITestGateway(t)

	// UPDATE modules fails -> logs and returns; INSERT is NOT attempted.
	mock.ExpectExec("UPDATE agent_config_modules SET applied_state").
		WillReturnError(errors.New("db down"))

	g.writeConfigAppliedToDB(configAppliedData{
		agentID:    "agent-1",
		moduleName: "firewall",
	})

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// -----------------------------------------------------------------------------
// handleConfigApplied
// -----------------------------------------------------------------------------

func TestConfigAgentAPI_HandleConfigApplied_MissingModuleName_NoDB(t *testing.T) {
	g, mock := newConfigAgentAPITestGateway(t)
	agent := &AgentConnection{ID: "agent-1"}

	// module_name not a string -> early return, no DB activity.
	g.handleConfigApplied(agent, GatewayMessage{Data: map[string]interface{}{}})

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expected no DB calls: %v", err)
	}
}

func TestConfigAgentAPI_HandleConfigApplied_NoPendingID_WritesDB(t *testing.T) {
	g, mock := newConfigAgentAPITestGateway(t)
	agent := &AgentConnection{ID: "agent-1"}

	// No pending_id -> goes straight to writeConfigAppliedToDB.
	mock.ExpectExec("UPDATE agent_config_modules SET applied_state").
		WillReturnResult(sqlmock.NewResult(0, 1))
	// The audit row is now stamped with the looked-up integer module version.
	mock.ExpectQuery("SELECT module_version FROM agent_config_modules").
		WillReturnRows(sqlmock.NewRows([]string{"module_version"}).AddRow(3))
	mock.ExpectExec("INSERT INTO agent_apply_actions").
		WillReturnResult(sqlmock.NewResult(1, 1))

	g.handleConfigApplied(agent, GatewayMessage{Data: map[string]interface{}{
		"module_name":  "firewall",
		"apply_status": "success",
	}})

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestConfigAgentAPI_HandleConfigApplied_PendingID_TwoPhaseShortCircuits(t *testing.T) {
	g, mock := newConfigAgentAPITestGateway(t)
	agent := &AgentConnection{ID: "agent-1"}

	// Registered pending update: two-phase commit delivers to channel and
	// returns true, so handleConfigApplied returns WITHOUT touching the DB.
	respCh := make(chan *ConfigUpdateResponse, 1)
	g.pendingConfigUpdates["pid-cfg"] = &ConfigUpdateContext{ResponseChan: respCh}

	g.handleConfigApplied(agent, GatewayMessage{Data: map[string]interface{}{
		"module_name":  "firewall",
		"apply_status": "success",
		"pending_id":   "pid-cfg",
	}})

	select {
	case resp := <-respCh:
		if !resp.Success {
			t.Errorf("resp.Success = false, want true")
		}
	default:
		t.Fatalf("expected two-phase commit to deliver a response")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expected no DB calls on two-phase short-circuit: %v", err)
	}
}

func TestConfigAgentAPI_HandleConfigApplied_PendingID_Unknown_FallsThroughToDB(t *testing.T) {
	g, mock := newConfigAgentAPITestGateway(t)
	agent := &AgentConnection{ID: "agent-1"}

	// pending_id present but NOT registered: handleTwoPhaseCommit returns
	// false, so handleConfigApplied falls through to the DB write path.
	mock.ExpectExec("UPDATE agent_config_modules SET applied_state").
		WillReturnResult(sqlmock.NewResult(0, 1))
	// The audit row is now stamped with the looked-up integer module version.
	mock.ExpectQuery("SELECT module_version FROM agent_config_modules").
		WillReturnRows(sqlmock.NewRows([]string{"module_version"}).AddRow(3))
	mock.ExpectExec("INSERT INTO agent_apply_actions").
		WillReturnResult(sqlmock.NewResult(1, 1))

	g.handleConfigApplied(agent, GatewayMessage{Data: map[string]interface{}{
		"module_name":  "firewall",
		"apply_status": "success",
		"pending_id":   "expired-id",
		"actual_state": map[string]interface{}{"k": "v"},
	}})

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

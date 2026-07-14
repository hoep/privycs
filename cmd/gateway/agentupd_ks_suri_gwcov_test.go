package main

// Additional hermetic coverage tests for:
//   - agent_updates_api.go
//   - killswitch_api.go
//   - suricata_api_query_handlers.go (non-stream handlers only)
//
// The bulk of these three files already has dedicated coverage in
// agent_updates_api_test.go, agent_updates_api_characterization_test.go,
// killswitch_api_coverage_test.go, killswitch_api_validation_test.go and
// handler_coverage_backup_suricata_test.go. This file fills the remaining
// gaps: killswitch happy-path (200) branches that reach a connected agent
// and/or the DB update path, RegisterKillSwitchRoutes route attachment, and
// the suricata alert / alert-statistics happy-path (200, populated rows)
// branches that were previously only exercised via their error paths.
//
// All tests are driven via httptest + sqlmock; no real network, exec, or
// WebSocket upgrade occurs. Helpers from the existing test files in this
// package (bksNewGateway, bksWithClaims, walkRoutes, suricataAlertRow,
// suricataAlertCols) are reused directly since this file lives in the same
// package.

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
	"github.com/gorilla/mux"
)

// ===========================================================================
// killswitch_api.go -- helpers
// ===========================================================================

// gwcovKSGatewayWithAgent builds a Gateway with one connected agent and a
// sqlmock-backed DB for the user_settings update path.
//
// NOTE ON WHAT THESE TESTS USED TO ASSERT. Every kill-switch test in this file
// used to hand the handler an agent whose commandChannel was a one-slot buffer
// that NOBODY EVER READ, and then asserted 200. That is not a passing kill
// switch -- it is a command sitting in a queue. The handler now waits for the
// agent's killswitch_status reply (or, failing that, reads the agent's live
// iptables rules) before it reports success, so a test that wants a 200 must
// supply an agent that actually CONFIRMS. gwcovKSRunAgent below is that agent.
func gwcovKSGatewayWithAgent(t *testing.T, agentID string) (*Gateway, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	pool := &ConnectionPoolManager{currentDB: db}
	gw := &Gateway{
		connectionPool: pool,
		agents: map[string]*AgentConnection{
			agentID: {ID: agentID, commandChannel: make(chan GatewayMessage, 4)},
		},
	}
	return gw, mock
}

// gwcovKSMode is how the fake agent answers a kill-switch command.
type gwcovKSMode int

const (
	// gwcovKSConfirm: the agent applies the command and reports the state it
	// was asked for. This is the only mode that may yield a 200.
	gwcovKSConfirm gwcovKSMode = iota
	// gwcovKSReportError: the agent tried and failed (iptables-restore blew up).
	gwcovKSReportError
	// gwcovKSSilent: the agent never answers -- offline, wedged, or mid-restart.
	gwcovKSSilent
)

// gwcovKSProbe is how the fake agent answers the fallback firewall probe
// (get_active_firewall_rules) that the handler falls back to when no
// killswitch_status arrives.
type gwcovKSProbe int

const (
	gwcovKSProbeSilent      gwcovKSProbe = iota // no answer either -> outcome stays unknown
	gwcovKSProbeChainActive                     // live rules show PRIVYCS-KILLSWITCH
	gwcovKSProbeChainAbsent                     // live rules show it is not there
)

// gwcovKSRunAgent runs a fake agent that drains the command channel and answers
// on the same paths the real agent uses: DeliverKillSwitchStatus for
// killswitch_status, and the pendingCommands request_id channel for the
// firewall probe. It is stopped and joined by t.Cleanup.
func gwcovKSRunAgent(t *testing.T, gw *Gateway, agentID string, mode gwcovKSMode, probe gwcovKSProbe) {
	t.Helper()

	agent := gw.agents[agentID]
	stop := make(chan struct{})
	done := make(chan struct{})

	go func() {
		defer close(done)
		for {
			select {
			case <-stop:
				return
			case msg := <-agent.commandChannel:
				switch msg.Type {
				case string(CommandTypeKillSwitchEnable), string(CommandTypeKillSwitchDisable):
					gwcovKSAnswerCommand(gw, agentID, msg.Type, mode)
				case killSwitchFirewallProbeType:
					gwcovKSAnswerProbe(gw, msg.RequestID, probe)
				}
			}
		}
	}()

	t.Cleanup(func() {
		close(stop)
		<-done
	})
}

// gwcovKSAnswerCommand sends the agent's killswitch_status reply.
func gwcovKSAnswerCommand(gw *Gateway, agentID, msgType string, mode gwcovKSMode) {
	switch mode {
	case gwcovKSSilent:
		return
	case gwcovKSReportError:
		gw.DeliverKillSwitchStatus(agentID, "error", "iptables-restore failed")
	case gwcovKSConfirm:
		state := "disabled"
		if msgType == string(CommandTypeKillSwitchEnable) {
			state = "enabled"
		}
		gw.DeliverKillSwitchStatus(agentID, state, "applied")
	}
}

// gwcovKSAnswerProbe delivers a get_active_firewall_rules response into the
// pendingCommands channel the handler registered under this request_id, exactly
// as handleActiveFirewallRulesResponse does for a real agent.
func gwcovKSAnswerProbe(gw *Gateway, requestID string, probe gwcovKSProbe) {
	if probe == gwcovKSProbeSilent {
		return
	}

	rules := []interface{}{}
	if probe == gwcovKSProbeChainActive {
		rules = append(rules, map[string]interface{}{
			"chain":  killSwitchChainName,
			"action": "DROP",
			"rule":   "-A " + killSwitchChainName + " -j DROP",
		})
	} else {
		rules = append(rules, map[string]interface{}{
			"chain":  "OUTPUT",
			"action": "ACCEPT",
			"rule":   "-A OUTPUT -j ACCEPT",
		})
	}

	gw.pendingCommandsMutex.Lock()
	ch := gw.pendingCommands[requestID]
	gw.pendingCommandsMutex.Unlock()
	if ch == nil {
		return
	}
	select {
	case ch <- &GatewayMessage{Type: "active_firewall_rules", Data: map[string]interface{}{"ipv4_rules": rules}}:
	default:
	}
}

// gwcovKSFastConfirmation shortens the confirmation budgets so the "agent never
// answers" paths do not cost 12 real seconds.
//
// The kill-switch tests in this file are deliberately NOT t.Parallel(): they are
// the only tests in the package that read or write these two package vars, and
// keeping them sequential means there is no concurrent access to them at all,
// rather than an ordering argument about when parallel tests resume.
func gwcovKSFastConfirmation(t *testing.T) {
	t.Helper()
	confirm, probe := killSwitchConfirmTimeout, killSwitchProbeTimeout
	killSwitchConfirmTimeout = 150 * time.Millisecond
	killSwitchProbeTimeout = 150 * time.Millisecond
	t.Cleanup(func() {
		killSwitchConfirmTimeout = confirm
		killSwitchProbeTimeout = probe
	})
}

// gwcovKSExpectPersist mocks the write AND the read-back that
// persistKillSwitchSetting performs (the UPDATE touches zero rows for a user
// with no user_settings row, and database/sql reports no error for that, so the
// handler reads the value back to prove it landed).
func gwcovKSExpectPersist(mock sqlmock.Sqlmock, userID string, enabled bool) {
	mock.ExpectExec(`UPDATE user_settings SET kill_switch`).
		WithArgs(enabled, userID).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectQuery(`SELECT COALESCE\(kill_switch, false\)`).
		WithArgs(userID).
		WillReturnRows(sqlmock.NewRows([]string{"kill_switch"}).AddRow(enabled))
}

func gwcovBody(t *testing.T, v interface{}) *bytes.Buffer {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	return bytes.NewBuffer(b)
}

// ===========================================================================
// HandleEnableKillSwitch -- happy paths
// ===========================================================================

func TestGwcovKS_EnableKillSwitch_Happy_NoUserID_200(t *testing.T) {
	gwcovKSFastConfirmation(t)
	gw, _ := gwcovKSGatewayWithAgent(t, "agent-ok")
	gwcovKSRunAgent(t, gw, "agent-ok", gwcovKSConfirm, gwcovKSProbeSilent)
	h := NewKillSwitchHandler(gw)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/killswitch/enable",
		gwcovBody(t, KillSwitchRequest{AgentID: "agent-ok", ServerIP: "10.0.0.1"}))
	w := httptest.NewRecorder()
	h.HandleEnableKillSwitch(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), `"success":true`) {
		t.Errorf("expected success flag: %s", w.Body.String())
	}
	// A 200 must mean the agent said so, not that the command was queued.
	if !strings.Contains(w.Body.String(), `"confirmed":true`) {
		t.Errorf("a kill-switch 200 must be an agent-confirmed 200: %s", w.Body.String())
	}
}

func TestGwcovKS_EnableKillSwitch_Happy_WithUserID_UpdatesDB_200(t *testing.T) {
	gwcovKSFastConfirmation(t)
	gw, mock := gwcovKSGatewayWithAgent(t, "agent-ok")
	gwcovKSRunAgent(t, gw, "agent-ok", gwcovKSConfirm, gwcovKSProbeSilent)
	h := NewKillSwitchHandler(gw)

	gwcovKSExpectPersist(mock, "user-1", true)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/killswitch/enable",
		gwcovBody(t, KillSwitchRequest{AgentID: "agent-ok", UserID: "user-1", AllowedIPs: []string{"1.2.3.4/32"}}))
	w := httptest.NewRecorder()
	h.HandleEnableKillSwitch(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("the confirmed state must be persisted: %v", err)
	}
}

// TestGwcovKS_EnableKillSwitch_WithUserID_DBError_Returns500 replaces a test
// that was called ..._DBError_StillReturns200 and whose comment read: "it never
// affects the HTTP response, so this pins that the enable call still succeeds".
//
// That is the lie, written down as an assertion. The agent has the kill switch
// ON and the database failed to record it: the device and the database now
// disagree, and the caller is the only one who can do anything about it. It must
// be told.
func TestGwcovKS_EnableKillSwitch_WithUserID_DBError_Returns500(t *testing.T) {
	gwcovKSFastConfirmation(t)
	gw, mock := gwcovKSGatewayWithAgent(t, "agent-ok")
	gwcovKSRunAgent(t, gw, "agent-ok", gwcovKSConfirm, gwcovKSProbeSilent)
	h := NewKillSwitchHandler(gw)

	mock.ExpectExec(`UPDATE user_settings SET kill_switch`).
		WillReturnError(sqlmock.ErrCancelled)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/killswitch/enable",
		gwcovBody(t, KillSwitchRequest{AgentID: "agent-ok", UserID: "user-1"}))
	w := httptest.NewRecorder()
	h.HandleEnableKillSwitch(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500 when the confirmed state cannot be stored, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), `"success":false`) {
		t.Errorf("a failed persist must not report success: %s", w.Body.String())
	}
}

// ===========================================================================
// HandleEnableKillSwitch -- the failure paths that never used to exist
//
// The kill switch has never worked and has always reported that it did. These
// are the tests that make that impossible to reintroduce.
// ===========================================================================

// TestGwcovKS_EnableKillSwitch_AgentReportsError_502_NoDBWrite is the one that
// matters most: the agent tried to install the chain and FAILED. The operator
// must learn that the device is unprotected, and the database must not record a
// kill switch that is not there.
//
// The DB write is proven absent by construction: the sqlmock has no expectation
// registered, and persistKillSwitchSetting is only reached on a confirmed
// outcome -- an attempted UPDATE here would surface as an unexpected-call error
// and a 500 instead of the 502 we assert.
func TestGwcovKS_EnableKillSwitch_AgentReportsError_502_NoDBWrite(t *testing.T) {
	gwcovKSFastConfirmation(t)
	gw, mock := gwcovKSGatewayWithAgent(t, "agent-bad")
	gwcovKSRunAgent(t, gw, "agent-bad", gwcovKSReportError, gwcovKSProbeSilent)
	h := NewKillSwitchHandler(gw)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/killswitch/enable",
		gwcovBody(t, KillSwitchRequest{AgentID: "agent-bad", UserID: "user-1"}))
	w := httptest.NewRecorder()
	h.HandleEnableKillSwitch(w, req)

	if w.Code != http.StatusBadGateway {
		t.Fatalf("want 502 when the agent cannot apply the kill switch, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "iptables-restore failed") {
		t.Errorf("the agent's reason must reach the caller: %s", w.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("no DB write may be attempted for a kill switch that was not applied: %v", err)
	}
}

// TestGwcovKS_EnableKillSwitch_SilentAgent_Unconfirmed_504_NoDBWrite: the agent
// answers neither the command nor the firewall probe. The gateway does not know
// the state, so it says exactly that -- it does not guess "on".
func TestGwcovKS_EnableKillSwitch_SilentAgent_Unconfirmed_504_NoDBWrite(t *testing.T) {
	gwcovKSFastConfirmation(t)
	gw, mock := gwcovKSGatewayWithAgent(t, "agent-mute")
	gwcovKSRunAgent(t, gw, "agent-mute", gwcovKSSilent, gwcovKSProbeSilent)
	h := NewKillSwitchHandler(gw)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/killswitch/enable",
		gwcovBody(t, KillSwitchRequest{AgentID: "agent-mute", UserID: "user-1"}))
	w := httptest.NewRecorder()
	h.HandleEnableKillSwitch(w, req)

	if w.Code != http.StatusGatewayTimeout {
		t.Fatalf("want 504 for an unconfirmed kill switch, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "left unchanged") {
		t.Errorf("the caller must be told the stored setting was not changed: %s", w.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("no DB write may be attempted for an unconfirmed kill switch: %v", err)
	}
}

// TestGwcovKS_EnableKillSwitch_SilentAgent_ProbeShowsChain_200: the agent applied
// the chain but its confirmation never made it back. The kernel is the truth, and
// the live iptables rules show the chain -- so this IS a success, and calling it a
// failure would be a false alarm.
func TestGwcovKS_EnableKillSwitch_SilentAgent_ProbeShowsChain_200(t *testing.T) {
	gwcovKSFastConfirmation(t)
	gw, mock := gwcovKSGatewayWithAgent(t, "agent-quiet")
	gwcovKSRunAgent(t, gw, "agent-quiet", gwcovKSSilent, gwcovKSProbeChainActive)
	h := NewKillSwitchHandler(gw)

	gwcovKSExpectPersist(mock, "user-1", true)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/killswitch/enable",
		gwcovBody(t, KillSwitchRequest{AgentID: "agent-quiet", UserID: "user-1"}))
	w := httptest.NewRecorder()
	h.HandleEnableKillSwitch(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200 when the live firewall rules show the chain, got %d (%s)", w.Code, w.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("a chain proven present in the kernel must be persisted: %v", err)
	}
}

// TestGwcovKS_EnableKillSwitch_SilentAgent_ProbeShowsChainAbsent_502: no
// confirmation, and the kernel proves the chain is NOT installed. That is a
// failure, not an unknown.
func TestGwcovKS_EnableKillSwitch_SilentAgent_ProbeShowsChainAbsent_502(t *testing.T) {
	gwcovKSFastConfirmation(t)
	gw, _ := gwcovKSGatewayWithAgent(t, "agent-empty")
	gwcovKSRunAgent(t, gw, "agent-empty", gwcovKSSilent, gwcovKSProbeChainAbsent)
	h := NewKillSwitchHandler(gw)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/killswitch/enable",
		gwcovBody(t, KillSwitchRequest{AgentID: "agent-empty", UserID: "user-1"}))
	w := httptest.NewRecorder()
	h.HandleEnableKillSwitch(w, req)

	if w.Code != http.StatusBadGateway {
		t.Fatalf("want 502 when the kernel proves the chain is absent, got %d (%s)", w.Code, w.Body.String())
	}
}

// ===========================================================================
// HandleDisableKillSwitch -- happy paths
// ===========================================================================

func TestGwcovKS_DisableKillSwitch_Happy_NoUserID_200(t *testing.T) {
	gwcovKSFastConfirmation(t)
	gw, _ := gwcovKSGatewayWithAgent(t, "agent-ok")
	gwcovKSRunAgent(t, gw, "agent-ok", gwcovKSConfirm, gwcovKSProbeSilent)
	h := NewKillSwitchHandler(gw)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/killswitch/disable",
		gwcovBody(t, KillSwitchRequest{AgentID: "agent-ok"}))
	w := httptest.NewRecorder()
	h.HandleDisableKillSwitch(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), `"success":true`) {
		t.Errorf("expected success flag: %s", w.Body.String())
	}
}

func TestGwcovKS_DisableKillSwitch_Happy_WithUserID_UpdatesDB_200(t *testing.T) {
	gwcovKSFastConfirmation(t)
	gw, mock := gwcovKSGatewayWithAgent(t, "agent-ok")
	gwcovKSRunAgent(t, gw, "agent-ok", gwcovKSConfirm, gwcovKSProbeSilent)
	h := NewKillSwitchHandler(gw)

	gwcovKSExpectPersist(mock, "user-1", false)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/killswitch/disable",
		gwcovBody(t, KillSwitchRequest{AgentID: "agent-ok", UserID: "user-1"}))
	w := httptest.NewRecorder()
	h.HandleDisableKillSwitch(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("the confirmed state must be persisted: %v", err)
	}
}

// TestGwcovKS_DisableKillSwitch_ChainAlreadyGone_IdempotentNoOp_200 guards the
// OTHER failure mode of this repair: a false alarm.
//
// Disabling a kill switch whose chain was never installed is a benign no-op --
// the agent ignores the "No chain/target/match" error and answers "disabled",
// which IS the requested state. That must stay a 200. An operator who is warned
// about successful no-ops learns to ignore the warnings, and then misses the
// real one.
func TestGwcovKS_DisableKillSwitch_ChainAlreadyGone_IdempotentNoOp_200(t *testing.T) {
	gwcovKSFastConfirmation(t)
	gw, _ := gwcovKSGatewayWithAgent(t, "agent-noop")
	h := NewKillSwitchHandler(gw)

	// The agent reports the end state it was asked for, with the no-op reason.
	agent := gw.agents["agent-noop"]
	stop := make(chan struct{})
	done := make(chan struct{})
	go func() {
		defer close(done)
		for {
			select {
			case <-stop:
				return
			case msg := <-agent.commandChannel:
				if msg.Type == string(CommandTypeKillSwitchDisable) {
					gw.DeliverKillSwitchStatus("agent-noop", "disabled", "chain was not present, nothing to remove")
				}
			}
		}
	}()
	t.Cleanup(func() { close(stop); <-done })

	req := httptest.NewRequest(http.MethodPost, "/api/v1/killswitch/disable",
		gwcovBody(t, KillSwitchRequest{AgentID: "agent-noop"}))
	w := httptest.NewRecorder()
	h.HandleDisableKillSwitch(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("an idempotent no-op disable must be a success, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), `"confirmed":true`) {
		t.Errorf("expected a confirmed no-op: %s", w.Body.String())
	}
}

// ===========================================================================
// HandleToggleKillSwitch -- happy paths (Enabled=true / Enabled=false)
// ===========================================================================

func TestGwcovKS_ToggleKillSwitch_Happy_Enable_200(t *testing.T) {
	gwcovKSFastConfirmation(t)
	gw, mock := gwcovKSGatewayWithAgent(t, "agent-ok")
	gwcovKSRunAgent(t, gw, "agent-ok", gwcovKSConfirm, gwcovKSProbeSilent)
	h := NewKillSwitchHandler(gw)

	gwcovKSExpectPersist(mock, "user-1", true)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/killswitch/toggle",
		gwcovBody(t, KillSwitchToggleRequest{UserID: "user-1", Enabled: true}))
	w := httptest.NewRecorder()
	h.HandleToggleKillSwitch(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "enabled") {
		t.Errorf("expected 'enabled' in message: %s", w.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("the confirmed state must be persisted: %v", err)
	}
}

func TestGwcovKS_ToggleKillSwitch_Happy_Disable_200(t *testing.T) {
	gwcovKSFastConfirmation(t)
	gw, mock := gwcovKSGatewayWithAgent(t, "agent-ok")
	gwcovKSRunAgent(t, gw, "agent-ok", gwcovKSConfirm, gwcovKSProbeSilent)
	h := NewKillSwitchHandler(gw)

	gwcovKSExpectPersist(mock, "user-1", false)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/killswitch/toggle",
		gwcovBody(t, KillSwitchToggleRequest{UserID: "user-1", Enabled: false}))
	w := httptest.NewRecorder()
	h.HandleToggleKillSwitch(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "disabled") {
		t.Errorf("expected 'disabled' in message: %s", w.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("the confirmed state must be persisted: %v", err)
	}
}

// TestGwcovKS_ToggleKillSwitch_AgentReportsError_502 pins that the UI toggle --
// the path an admin actually clicks -- reports the failure too. A synchronous
// wait is the right call here: a human is watching the spinner, and they must
// learn immediately that the device is not protected.
func TestGwcovKS_ToggleKillSwitch_AgentReportsError_502(t *testing.T) {
	gwcovKSFastConfirmation(t)
	gw, mock := gwcovKSGatewayWithAgent(t, "agent-bad")
	gwcovKSRunAgent(t, gw, "agent-bad", gwcovKSReportError, gwcovKSProbeSilent)
	h := NewKillSwitchHandler(gw)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/killswitch/toggle",
		gwcovBody(t, KillSwitchToggleRequest{UserID: "user-1", Enabled: true}))
	w := httptest.NewRecorder()
	h.HandleToggleKillSwitch(w, req)

	if w.Code != http.StatusBadGateway {
		t.Fatalf("want 502 when the agent cannot apply the kill switch, got %d (%s)", w.Code, w.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("no DB write may be attempted for a kill switch that was not applied: %v", err)
	}
}

// ===========================================================================
// updateKillSwitchSetting -- direct call, DB-nil branch (log-only, no panic)
// ===========================================================================

func TestGwcovKS_UpdateKillSwitchSetting_NilDB_NoPanic(t *testing.T) {
	t.Parallel()
	gw := &Gateway{connectionPool: &ConnectionPoolManager{currentDB: nil}}
	h := NewKillSwitchHandler(gw)
	// Must not panic even though the DB is unavailable.
	h.updateKillSwitchSetting(nil, "", false) //nolint:staticcheck // exercising nil-safety of the guard
}

// ===========================================================================
// GetFirstConnectedAgentID -- direct coverage of the iteration helper
// ===========================================================================

func TestGwcovKS_GetFirstConnectedAgentID_EmptyMap(t *testing.T) {
	t.Parallel()
	gw := &Gateway{agents: map[string]*AgentConnection{}}
	if got := gw.GetFirstConnectedAgentID(); got != "" {
		t.Errorf("want empty string, got %q", got)
	}
}

func TestGwcovKS_GetFirstConnectedAgentID_ReturnsAgent(t *testing.T) {
	t.Parallel()
	gw := &Gateway{agents: map[string]*AgentConnection{
		"agent-only": {ID: "agent-only"},
	}}
	if got := gw.GetFirstConnectedAgentID(); got != "agent-only" {
		t.Errorf("want agent-only, got %q", got)
	}
}

// ===========================================================================
// RegisterKillSwitchRoutes -- route attachment
// ===========================================================================

func TestGwcovKS_RegisterKillSwitchRoutes_Attaches(t *testing.T) {
	t.Parallel()
	gw := &Gateway{}
	h := NewKillSwitchHandler(gw)
	am := &AuthMiddleware{gateway: gw}
	router := mux.NewRouter()

	h.RegisterKillSwitchRoutes(router, am)

	paths := walkRoutes(t, router)
	if len(paths) == 0 {
		t.Fatal("RegisterKillSwitchRoutes attached zero routes")
	}
	found := false
	for _, p := range paths {
		if strings.Contains(p, "/killswitch/") {
			found = true
			break
		}
	}
	if !found {
		t.Errorf("expected a /killswitch/ route, got %v", paths)
	}
}

// ===========================================================================
// suricata_api_query_handlers.go -- HandleGetAlerts happy path (populated)
// ===========================================================================

func TestGwcovSuri_HandleGetAlerts_Happy_PopulatedRows_200(t *testing.T) {
	t.Parallel()
	g, mock := bksNewGateway(t)

	mock.ExpectQuery(`FROM suricata_alerts`).WillReturnRows(suricataAlertRow())

	req := httptest.NewRequest(http.MethodGet, "/api/v1/admin/suricata/alerts?agent_id=agent-1&time_range=24h&severity=high", nil)
	req = bksWithClaims(req)
	w := httptest.NewRecorder()
	g.HandleGetAlerts(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), `"status":"success"`) {
		t.Errorf("expected success status: %s", w.Body.String())
	}
	if !strings.Contains(w.Body.String(), `"count":1`) {
		t.Errorf("expected count=1: %s", w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "ET TROJAN Bot") {
		t.Errorf("expected alert signature in body: %s", w.Body.String())
	}
}

func TestGwcovSuri_HandleGetAlerts_Happy_EmptyResult_200(t *testing.T) {
	t.Parallel()
	g, mock := bksNewGateway(t)

	mock.ExpectQuery(`FROM suricata_alerts`).WillReturnRows(sqlmock.NewRows(suricataAlertCols))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/admin/suricata/alerts?agent_id=agent-1", nil)
	req = bksWithClaims(req)
	w := httptest.NewRecorder()
	g.HandleGetAlerts(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), `"count":0`) {
		t.Errorf("expected count=0: %s", w.Body.String())
	}
}

// ===========================================================================
// suricata_api_query_handlers.go -- HandleGetAlertStatistics happy path
// ===========================================================================

func TestGwcovSuri_HandleGetAlertStatistics_Happy_200(t *testing.T) {
	t.Parallel()
	g, mock := bksNewGateway(t)

	mock.ExpectQuery(`FROM suricata_alerts`).
		WillReturnRows(sqlmock.NewRows([]string{"total_count", "critical_count", "high_count", "medium_count", "low_count"}).
			AddRow(42, 2, 10, 20, 10))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/admin/suricata/alert-statistics?agent_id=agent-1&time_range=7d", nil)
	req = bksWithClaims(req)
	w := httptest.NewRecorder()
	g.HandleGetAlertStatistics(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), `"status":"success"`) {
		t.Errorf("expected success status: %s", w.Body.String())
	}
	if !strings.Contains(w.Body.String(), `"total_count":42`) {
		t.Errorf("expected total_count=42: %s", w.Body.String())
	}
}

func TestGwcovSuri_HandleGetAlertStatistics_Happy_NoTimeRange_200(t *testing.T) {
	t.Parallel()
	g, mock := bksNewGateway(t)

	mock.ExpectQuery(`FROM suricata_alerts`).
		WillReturnRows(sqlmock.NewRows([]string{"total_count", "critical_count", "high_count", "medium_count", "low_count"}).
			AddRow(0, 0, 0, 0, 0))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/admin/suricata/alert-statistics?agent_id=agent-1", nil)
	req = bksWithClaims(req)
	w := httptest.NewRecorder()
	g.HandleGetAlertStatistics(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
}

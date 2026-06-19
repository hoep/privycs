package main

// Tests for cmd/gateway/crowdsec_settings_api.go.
//
// Covers the two HTTP handlers that touch the per-agent CrowdSec auto-ban
// settings (security-critical: these knobs control how long abusive IPs stay
// banned and whether banning escalates):
//
//   - handleGetCrowdSecSettings   -- reads crowdsec_settings, falls back to
//     hard-coded defaults on any DB error (incl. row-not-found).
//   - handleUpdateCrowdSecSettings -- validates input, upserts, then notifies
//     the agent via WebSocket.
//
// Strategy: httptest + go-sqlmock (testutil.NewSQLMock). For the UPDATE handler
// the happy path requires a live agent WebSocket, which is out of reach for a
// pure unit test. We instead drive it to the "DB persisted, agent not
// reachable" branch (HTTP 500) so that the SQL UPSERT still executes and its
// argument values can be asserted -- proving the right values are persisted --
// without needing a wired *AgentConnection writer.
//
// Validation is the security boundary here, so the bad-input cases assert BOTH
// the 400 status AND that NO DB write was issued (sqlmock has no queued Exec, so
// any stray write fails ExpectationsWereMet).

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
	"github.com/gorilla/mux"
	"github.com/hoep/privycs/pkg/testutil"
)

// newCrowdSecTestGateway builds a Gateway whose dbManager is backed by sqlmock.
// agents is empty by default; individual tests register a connection when the
// "agent reachable" path matters.
func newCrowdSecTestGateway(t *testing.T) (*Gateway, sqlmock.Sqlmock) {
	t.Helper()
	db, mock := testutil.NewSQLMock(t)
	return &Gateway{
		dbManager: &DatabaseManager{connectionPool: &ConnectionPoolManager{currentDB: db}},
		agents:    map[string]*AgentConnection{},
	}, mock
}

func crowdsecBodyContains(w *httptest.ResponseRecorder, substr string) bool {
	return bytes.Contains(w.Body.Bytes(), []byte(substr))
}

// getSettingsQuery is the substring the GET handler's SELECT matches against.
const getSettingsQuery = `SELECT agent_id, ban_duration, progressive_ban, progressive_multiplier, debug_mode, updated_at`

// upsertSettingsQuery is the substring the UPDATE handler's INSERT matches.
const upsertSettingsQuery = `INSERT INTO crowdsec_settings`

// ---------------------------------------------------------------------------
// handleGetCrowdSecSettings
// ---------------------------------------------------------------------------

// Happy path: a stored row is returned verbatim.
func TestCrowdSecGetSettings_StoredRow_200(t *testing.T) {
	g, mock := newCrowdSecTestGateway(t)
	updated := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
	mock.ExpectQuery(getSettingsQuery).WithArgs("a1").
		WillReturnRows(sqlmock.NewRows([]string{
			"agent_id", "ban_duration", "progressive_ban",
			"progressive_multiplier", "debug_mode", "updated_at",
		}).AddRow("a1", "24h", true, 4, true, updated))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/agents/a1/crowdsec/settings", nil)
	req = mux.SetURLVars(req, map[string]string{"agent_id": "a1"})
	w := httptest.NewRecorder()

	g.handleGetCrowdSecSettings(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d (body=%s)", w.Code, w.Body.String())
	}
	// Real persisted values must round-trip into the JSON response.
	for _, want := range []string{
		`"ban_duration":"24h"`,
		`"progressive_ban":true`,
		`"progressive_multiplier":4`,
		`"debug_mode":true`,
		`"success":true`,
	} {
		if !crowdsecBodyContains(w, want) {
			t.Errorf("expected body to contain %q, got %s", want, w.Body.String())
		}
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

// No row / DB error: handler returns 200 with the hard-coded defaults.
// This pins the documented "return default settings if not found" behavior.
func TestCrowdSecGetSettings_NotFound_DefaultsReturned(t *testing.T) {
	g, mock := newCrowdSecTestGateway(t)
	mock.ExpectQuery(getSettingsQuery).WithArgs("ghost").
		WillReturnError(http.ErrNoCookie) // any error triggers the fallback

	req := httptest.NewRequest(http.MethodGet, "/api/v1/agents/ghost/crowdsec/settings", nil)
	req = mux.SetURLVars(req, map[string]string{"agent_id": "ghost"})
	w := httptest.NewRecorder()

	g.handleGetCrowdSecSettings(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 (defaults), got %d (body=%s)", w.Code, w.Body.String())
	}
	for _, want := range []string{
		`"agent_id":"ghost"`,
		`"ban_duration":"4h"`, // default ban duration
		`"progressive_ban":false`,
		`"progressive_multiplier":3`, // default multiplier
		`"debug_mode":false`,
		`"success":true`,
	} {
		if !crowdsecBodyContains(w, want) {
			t.Errorf("expected default %q, got %s", want, w.Body.String())
		}
	}
}

// ---------------------------------------------------------------------------
// handleUpdateCrowdSecSettings -- input validation (security boundary)
// ---------------------------------------------------------------------------

// updateReq builds an UPDATE request with the given JSON body.
func updateReq(t *testing.T, agentID, body string) (*http.Request, *httptest.ResponseRecorder) {
	t.Helper()
	req := httptest.NewRequest(http.MethodPut,
		"/api/v1/agents/"+agentID+"/crowdsec/settings",
		strings.NewReader(body))
	req = mux.SetURLVars(req, map[string]string{"agent_id": agentID})
	return req, httptest.NewRecorder()
}

func TestCrowdSecUpdate_MalformedJSON_400_NoWrite(t *testing.T) {
	g, mock := newCrowdSecTestGateway(t)
	// No DB expectations queued: a stray write would fail ExpectationsWereMet.
	req, w := updateReq(t, "a1", `{not json`)

	g.handleUpdateCrowdSecSettings(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d (body=%s)", w.Code, w.Body.String())
	}
	if !crowdsecBodyContains(w, `"success":false`) {
		t.Errorf("expected success=false, got %s", w.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("malformed body must not touch the DB: %v", err)
	}
}

// A bad ban_duration must be rejected and must NOT be persisted. Persisting an
// arbitrary duration string would let a caller set a 0-second / nonsense ban,
// effectively disabling auto-ban -- so this is the security-critical case.
func TestCrowdSecUpdate_InvalidBanDuration_400_NoWrite(t *testing.T) {
	cases := []string{
		`{"ban_duration":"0h","progressive_multiplier":3}`,   // would disable banning
		`{"ban_duration":"999h","progressive_multiplier":3}`, // not in whitelist
		`{"ban_duration":"forever","progressive_multiplier":3}`,
		`{"ban_duration":"","progressive_multiplier":3}`,
		`{"ban_duration":"4h ","progressive_multiplier":3}`, // trailing space, exact-match whitelist
	}
	for _, body := range cases {
		t.Run(body, func(t *testing.T) {
			g, mock := newCrowdSecTestGateway(t)
			req, w := updateReq(t, "a1", body)

			g.handleUpdateCrowdSecSettings(w, req)

			if w.Code != http.StatusBadRequest {
				t.Fatalf("expected 400 for %s, got %d (body=%s)", body, w.Code, w.Body.String())
			}
			if !crowdsecBodyContains(w, "Invalid ban_duration") {
				t.Errorf("expected ban_duration error message, got %s", w.Body.String())
			}
			if err := mock.ExpectationsWereMet(); err != nil {
				t.Errorf("rejected input must not touch the DB: %v", err)
			}
		})
	}
}

// progressive_multiplier outside [2,4] must be rejected with no write.
func TestCrowdSecUpdate_InvalidMultiplier_400_NoWrite(t *testing.T) {
	cases := []string{
		`{"ban_duration":"4h","progressive_multiplier":0}`,
		`{"ban_duration":"4h","progressive_multiplier":1}`,
		`{"ban_duration":"4h","progressive_multiplier":5}`,
		`{"ban_duration":"4h","progressive_multiplier":-1}`,
	}
	for _, body := range cases {
		t.Run(body, func(t *testing.T) {
			g, mock := newCrowdSecTestGateway(t)
			req, w := updateReq(t, "a1", body)

			g.handleUpdateCrowdSecSettings(w, req)

			if w.Code != http.StatusBadRequest {
				t.Fatalf("expected 400 for %s, got %d (body=%s)", body, w.Code, w.Body.String())
			}
			if !crowdsecBodyContains(w, "Invalid progressive_multiplier") {
				t.Errorf("expected multiplier error message, got %s", w.Body.String())
			}
			if err := mock.ExpectationsWereMet(); err != nil {
				t.Errorf("rejected input must not touch the DB: %v", err)
			}
		})
	}
}

// ---------------------------------------------------------------------------
// handleUpdateCrowdSecSettings -- valid input persists the right values
// ---------------------------------------------------------------------------

// Valid input must reach the UPSERT with EXACTLY the request's values. The
// agent is not registered, so the handler returns 500 ("Agent may be offline")
// AFTER the write -- which is precisely what lets us assert the persisted args
// without a wired WebSocket. The 500 here is a notify failure, not a validation
// or persistence failure.
func TestCrowdSecUpdate_Valid_PersistsExactValues(t *testing.T) {
	g, mock := newCrowdSecTestGateway(t)
	// agent "a1" deliberately NOT in g.agents -> notify fails after the write.
	mock.ExpectExec(upsertSettingsQuery).
		WithArgs("a1", "168h", true, 2, true).
		WillReturnResult(sqlmock.NewResult(1, 1))

	body := `{"ban_duration":"168h","progressive_ban":true,"progressive_multiplier":2,"debug_mode":true}`
	req, w := updateReq(t, "a1", body)

	g.handleUpdateCrowdSecSettings(w, req)

	// DB write happened with the exact values, then WS notify failed -> 500.
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500 (saved but agent offline), got %d (body=%s)", w.Code, w.Body.String())
	}
	if !crowdsecBodyContains(w, "failed to notify agent") {
		t.Errorf("expected 'agent offline' notify message, got %s", w.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("UPSERT must run with the exact request values: %v", err)
	}
}

// When the agent IS registered (but its WebSocket Conn is nil), SendMessage
// fails -> sendCrowdSecSettingsUpdate returns false -> still 500, but again the
// write must have happened first with the right values. This exercises the
// "exists==true" branch of sendCrowdSecSettingsUpdate.
func TestCrowdSecUpdate_AgentRegisteredButNilConn_500_AfterWrite(t *testing.T) {
	g, mock := newCrowdSecTestGateway(t)
	g.agents["a1"] = &AgentConnection{ID: "a1"} // Conn == nil -> SendMessage errors
	mock.ExpectExec(upsertSettingsQuery).
		WithArgs("a1", "4h", false, 3, false).
		WillReturnResult(sqlmock.NewResult(1, 1))

	body := `{"ban_duration":"4h","progressive_ban":false,"progressive_multiplier":3,"debug_mode":false}`
	req, w := updateReq(t, "a1", body)

	g.handleUpdateCrowdSecSettings(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d (body=%s)", w.Code, w.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("UPSERT must run with the exact request values: %v", err)
	}
}

// A DB failure during the UPSERT returns 500 with the "Failed to save" message
// and never reaches the WebSocket notify step.
func TestCrowdSecUpdate_DBError_500(t *testing.T) {
	g, mock := newCrowdSecTestGateway(t)
	mock.ExpectExec(upsertSettingsQuery).
		WithArgs("a1", "12h", false, 3, false).
		WillReturnError(http.ErrServerClosed)

	body := `{"ban_duration":"12h","progressive_ban":false,"progressive_multiplier":3,"debug_mode":false}`
	req, w := updateReq(t, "a1", body)

	g.handleUpdateCrowdSecSettings(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d (body=%s)", w.Code, w.Body.String())
	}
	if !crowdsecBodyContains(w, "Failed to save settings") {
		t.Errorf("expected save-failure message, got %s", w.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

// ---------------------------------------------------------------------------
// Round-trip consistency: every ban_duration the UPDATE handler accepts is a
// value the GET handler can read back unchanged. This pins the contract that
// the whitelist and the storage/read path agree.
// ---------------------------------------------------------------------------

func TestCrowdSecRoundTrip_AcceptedDurationsReadBack(t *testing.T) {
	accepted := []string{"1h", "2h", "4h", "8h", "12h", "24h", "48h", "72h", "168h"}
	for _, dur := range accepted {
		t.Run(dur, func(t *testing.T) {
			// 1) UPDATE accepts and persists this duration.
			gU, mockU := newCrowdSecTestGateway(t)
			mockU.ExpectExec(upsertSettingsQuery).
				WithArgs("a1", dur, false, 3, false).
				WillReturnResult(sqlmock.NewResult(1, 1))
			body := `{"ban_duration":"` + dur + `","progressive_ban":false,"progressive_multiplier":3,"debug_mode":false}`
			reqU, wU := updateReq(t, "a1", body)
			gU.handleUpdateCrowdSecSettings(wU, reqU)
			// 500 = saved-but-agent-offline; the persist itself succeeded.
			if wU.Code != http.StatusInternalServerError {
				t.Fatalf("UPDATE rejected accepted duration %q: %d (body=%s)", dur, wU.Code, wU.Body.String())
			}
			if err := mockU.ExpectationsWereMet(); err != nil {
				t.Fatalf("UPSERT for %q did not run: %v", dur, err)
			}

			// 2) GET reads the same duration back unchanged.
			gG, mockG := newCrowdSecTestGateway(t)
			mockG.ExpectQuery(getSettingsQuery).WithArgs("a1").
				WillReturnRows(sqlmock.NewRows([]string{
					"agent_id", "ban_duration", "progressive_ban",
					"progressive_multiplier", "debug_mode", "updated_at",
				}).AddRow("a1", dur, false, 3, false, time.Now()))
			reqG := httptest.NewRequest(http.MethodGet, "/api/v1/agents/a1/crowdsec/settings", nil)
			reqG = mux.SetURLVars(reqG, map[string]string{"agent_id": "a1"})
			wG := httptest.NewRecorder()
			gG.handleGetCrowdSecSettings(wG, reqG)
			if wG.Code != http.StatusOK {
				t.Fatalf("GET for %q: %d", dur, wG.Code)
			}
			if !crowdsecBodyContains(wG, `"ban_duration":"`+dur+`"`) {
				t.Errorf("GET did not read back %q: %s", dur, wG.Body.String())
			}
		})
	}
}

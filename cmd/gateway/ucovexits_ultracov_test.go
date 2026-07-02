package main

// Coverage tests for cmd/gateway/openvpn_overlay_exits_api.go.
//
// These focus on the robust, low-effort surfaces of the OpenVPN overlay exit
// handlers: input-validation branches (bad path id -> 400), malformed JSON
// (400), missing/invalid required fields (400), multi-delete guard rails, and
// the two DB-driven read handlers exercised against a go-sqlmock DB with no
// registered expectations so they take their documented 500 error paths.
//
// Also covers the two pure helpers formatExitResponse (JSON shaping) and
// lookupProviderInterfaceName (empty-base short-circuit).
//
// All top-level identifiers are prefixed with UcOvExits to guarantee collision-
// free merging with sibling test files. No existing helper is redeclared; the
// shared newSQLMockDBManager helper (test_db_helper_test.go) is reused.

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gorilla/mux"

	"github.com/hoep/privycs/internal/overlay-service/domain/entities"
)

// UcOvExitsNewGateway returns a Gateway wired with a sqlmock-backed
// DatabaseManager so handlers that reach the DB get a non-nil *sql.DB and take
// their error path instead of panicking on a nil pool.
func UcOvExitsNewGateway(t *testing.T) *Gateway {
	t.Helper()
	return &Gateway{
		dbManager: newSQLMockDBManager(t),
		agents:    map[string]*AgentConnection{},
	}
}

// UcOvExitsBareGateway returns a Gateway with no DB. Safe only for handlers
// whose tested branch returns before any DB access (bad-id / bad-JSON / pure
// validation paths).
func UcOvExitsBareGateway() *Gateway {
	return &Gateway{agents: map[string]*AgentConnection{}}
}

// ---------------------------------------------------------------------------
// List / Get / Activate / Deactivate / Status / Delete: bad path id -> 400
// ---------------------------------------------------------------------------

func TestUcOvExitsListBadProviderID(t *testing.T) {
	t.Parallel()
	g := UcOvExitsBareGateway()
	req := httptest.NewRequest(http.MethodGet, "/exits", nil)
	req = mux.SetURLVars(req, map[string]string{"provider_id": "not-a-number"})
	w := httptest.NewRecorder()
	g.HandleListOpenVPNOverlayExits(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "Invalid provider ID") {
		t.Errorf("unexpected body: %s", w.Body.String())
	}
}

func TestUcOvExitsGetBadID(t *testing.T) {
	t.Parallel()
	g := UcOvExitsBareGateway()
	req := httptest.NewRequest(http.MethodGet, "/exits/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "x"})
	w := httptest.NewRecorder()
	g.HandleGetOpenVPNOverlayExit(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", w.Code)
	}
}

func TestUcOvExitsUpdateBadID(t *testing.T) {
	t.Parallel()
	g := UcOvExitsBareGateway()
	req := httptest.NewRequest(http.MethodPut, "/exits/x", bytes.NewBufferString("{}"))
	req = mux.SetURLVars(req, map[string]string{"id": "x"})
	w := httptest.NewRecorder()
	g.HandleUpdateOpenVPNOverlayExit(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", w.Code)
	}
}

func TestUcOvExitsDeleteBadID(t *testing.T) {
	t.Parallel()
	g := UcOvExitsBareGateway()
	req := httptest.NewRequest(http.MethodDelete, "/exits/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "x"})
	w := httptest.NewRecorder()
	g.HandleDeleteOpenVPNOverlayExit(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", w.Code)
	}
}

func TestUcOvExitsActivateBadID(t *testing.T) {
	t.Parallel()
	g := UcOvExitsBareGateway()
	req := httptest.NewRequest(http.MethodPost, "/exits/x/activate", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "x"})
	w := httptest.NewRecorder()
	g.HandleActivateOpenVPNOverlayExit(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", w.Code)
	}
}

func TestUcOvExitsDeactivateBadID(t *testing.T) {
	t.Parallel()
	g := UcOvExitsBareGateway()
	req := httptest.NewRequest(http.MethodPost, "/exits/x/deactivate", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "x"})
	w := httptest.NewRecorder()
	g.HandleDeactivateOpenVPNOverlayExit(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", w.Code)
	}
}

func TestUcOvExitsStatusBadID(t *testing.T) {
	t.Parallel()
	g := UcOvExitsBareGateway()
	req := httptest.NewRequest(http.MethodGet, "/exits/x/status", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "x"})
	w := httptest.NewRecorder()
	g.HandleGetOpenVPNOverlayExitStatus(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", w.Code)
	}
}

func TestUcOvExitsRenameBadID(t *testing.T) {
	t.Parallel()
	g := UcOvExitsBareGateway()
	req := httptest.NewRequest(http.MethodPost, "/exits/x/rename", bytes.NewBufferString("{}"))
	req = mux.SetURLVars(req, map[string]string{"id": "x"})
	w := httptest.NewRecorder()
	g.HandleRenameOpenVPNOverlayExit(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", w.Code)
	}
}

// ---------------------------------------------------------------------------
// Malformed JSON bodies -> 400
// ---------------------------------------------------------------------------

func TestUcOvExitsCreateBadJSON(t *testing.T) {
	t.Parallel()
	g := UcOvExitsBareGateway()
	req := httptest.NewRequest(http.MethodPost, "/exits", bytes.NewBufferString("{not-json"))
	w := httptest.NewRecorder()
	g.HandleCreateOpenVPNOverlayExit(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "Invalid request body") {
		t.Errorf("unexpected body: %s", w.Body.String())
	}
}

func TestUcOvExitsUpdateBadJSON(t *testing.T) {
	t.Parallel()
	g := UcOvExitsBareGateway()
	req := httptest.NewRequest(http.MethodPut, "/exits/5", bytes.NewBufferString("{not-json"))
	req = mux.SetURLVars(req, map[string]string{"id": "5"})
	w := httptest.NewRecorder()
	g.HandleUpdateOpenVPNOverlayExit(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", w.Code)
	}
}

func TestUcOvExitsRenameBadJSON(t *testing.T) {
	t.Parallel()
	g := UcOvExitsBareGateway()
	req := httptest.NewRequest(http.MethodPost, "/exits/5/rename", bytes.NewBufferString("{not-json"))
	req = mux.SetURLVars(req, map[string]string{"id": "5"})
	w := httptest.NewRecorder()
	g.HandleRenameOpenVPNOverlayExit(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", w.Code)
	}
}

func TestUcOvExitsMultiDeleteBadJSON(t *testing.T) {
	t.Parallel()
	g := UcOvExitsBareGateway()
	req := httptest.NewRequest(http.MethodPost, "/exits/multi-delete", bytes.NewBufferString("{not-json"))
	w := httptest.NewRecorder()
	g.HandleMultiDeleteOpenVPNOverlayExits(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", w.Code)
	}
}

// ---------------------------------------------------------------------------
// Create: missing required fields and invalid exit name -> 400
// ---------------------------------------------------------------------------

func TestUcOvExitsCreateMissingRequired(t *testing.T) {
	t.Parallel()
	g := UcOvExitsBareGateway()
	// Valid JSON but no provider_id / exit_name / server_hostname.
	req := httptest.NewRequest(http.MethodPost, "/exits", bytes.NewBufferString(`{"protocol":"udp"}`))
	w := httptest.NewRecorder()
	g.HandleCreateOpenVPNOverlayExit(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "are required") {
		t.Errorf("unexpected body: %s", w.Body.String())
	}
}

func TestUcOvExitsCreateInvalidExitName(t *testing.T) {
	t.Parallel()
	g := UcOvExitsBareGateway()
	// All required present, but exit_name contains a space -> validation 400
	// before any DB access.
	body := `{"provider_id":1,"exit_name":"bad name","server_hostname":"vpn.example.com"}`
	req := httptest.NewRequest(http.MethodPost, "/exits", bytes.NewBufferString(body))
	w := httptest.NewRecorder()
	g.HandleCreateOpenVPNOverlayExit(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "invalid characters") {
		t.Errorf("unexpected body: %s", w.Body.String())
	}
}

// remote_host is accepted as an alias for server_hostname; a placeholder
// exit_name must still be rejected by the strict validator.
func TestUcOvExitsCreatePlaceholderExitName(t *testing.T) {
	t.Parallel()
	g := UcOvExitsBareGateway()
	body := `{"provider_id":1,"exit_name":"your-exit","remote_host":"vpn.example.com"}`
	req := httptest.NewRequest(http.MethodPost, "/exits", bytes.NewBufferString(body))
	w := httptest.NewRecorder()
	g.HandleCreateOpenVPNOverlayExit(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "placeholder") {
		t.Errorf("unexpected body: %s", w.Body.String())
	}
}

// ---------------------------------------------------------------------------
// Rename: new_exit_name validation -> 400
// ---------------------------------------------------------------------------

func TestUcOvExitsRenameEmptyNewName(t *testing.T) {
	t.Parallel()
	g := UcOvExitsBareGateway()
	req := httptest.NewRequest(http.MethodPost, "/exits/5/rename", bytes.NewBufferString(`{"new_exit_name":""}`))
	req = mux.SetURLVars(req, map[string]string{"id": "5"})
	w := httptest.NewRecorder()
	g.HandleRenameOpenVPNOverlayExit(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "new_exit_name is required") {
		t.Errorf("unexpected body: %s", w.Body.String())
	}
}

func TestUcOvExitsRenameUnsafeNewName(t *testing.T) {
	t.Parallel()
	g := UcOvExitsBareGateway()
	req := httptest.NewRequest(http.MethodPost, "/exits/5/rename", bytes.NewBufferString(`{"new_exit_name":"bad name"}`))
	req = mux.SetURLVars(req, map[string]string{"id": "5"})
	w := httptest.NewRecorder()
	g.HandleRenameOpenVPNOverlayExit(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "invalid characters") {
		t.Errorf("unexpected body: %s", w.Body.String())
	}
}

// ---------------------------------------------------------------------------
// Multi-delete guard rails: empty list and over-limit -> 400
// ---------------------------------------------------------------------------

func TestUcOvExitsMultiDeleteEmptyList(t *testing.T) {
	t.Parallel()
	g := UcOvExitsBareGateway()
	req := httptest.NewRequest(http.MethodPost, "/exits/multi-delete", bytes.NewBufferString(`{"exit_ids":[]}`))
	w := httptest.NewRecorder()
	g.HandleMultiDeleteOpenVPNOverlayExits(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "No exit IDs provided") {
		t.Errorf("unexpected body: %s", w.Body.String())
	}
}

func TestUcOvExitsMultiDeleteTooMany(t *testing.T) {
	t.Parallel()
	g := UcOvExitsBareGateway()
	ids := make([]string, 0, 101)
	for i := 0; i < 101; i++ {
		ids = append(ids, "1")
	}
	body := `{"exit_ids":[` + strings.Join(ids, ",") + `]}`
	req := httptest.NewRequest(http.MethodPost, "/exits/multi-delete", bytes.NewBufferString(body))
	w := httptest.NewRecorder()
	g.HandleMultiDeleteOpenVPNOverlayExits(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "more than 100") {
		t.Errorf("unexpected body: %s", w.Body.String())
	}
}

// ---------------------------------------------------------------------------
// DB-driven error paths (sqlmock with no expectations -> 500)
// ---------------------------------------------------------------------------

func TestUcOvExitsListDBError(t *testing.T) {
	t.Parallel()
	g := UcOvExitsNewGateway(t)
	req := httptest.NewRequest(http.MethodGet, "/exits", nil)
	req = mux.SetURLVars(req, map[string]string{"provider_id": "1"})
	w := httptest.NewRecorder()
	g.HandleListOpenVPNOverlayExits(w, req)
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d (%s)", w.Code, w.Body.String())
	}
}

func TestUcOvExitsGetDBError(t *testing.T) {
	t.Parallel()
	g := UcOvExitsNewGateway(t)
	req := httptest.NewRequest(http.MethodGet, "/exits/1", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	w := httptest.NewRecorder()
	g.HandleGetOpenVPNOverlayExit(w, req)
	// GetByID against an unexpecting mock returns a generic error (not the
	// literal "exit not found"), so the handler takes the 500 branch.
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d (%s)", w.Code, w.Body.String())
	}
}

func TestUcOvExitsHistoryDBError(t *testing.T) {
	t.Parallel()
	g := UcOvExitsNewGateway(t)
	req := httptest.NewRequest(http.MethodGet, "/exits/history?hours=12&event_type=health_change", nil)
	w := httptest.NewRecorder()
	g.HandleGetOpenVPNOverlayExitHistory(w, req)
	// ListAll fails against the unexpecting mock -> 500.
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d (%s)", w.Code, w.Body.String())
	}
}

// ---------------------------------------------------------------------------
// Pure helpers
// ---------------------------------------------------------------------------

func TestUcOvExitsFormatExitResponse(t *testing.T) {
	t.Parallel()
	exit, err := entities.NewOpenVPNOverlayExit(7, "myexit", "vpn.example.com", 1194, "udp")
	if err != nil {
		t.Fatalf("NewOpenVPNOverlayExit: %v", err)
	}
	g := UcOvExitsBareGateway()
	resp := g.formatExitResponse(exit)

	if resp["provider_id"] != 7 {
		t.Errorf("provider_id: got %v", resp["provider_id"])
	}
	if resp["exit_name"] != "myexit" {
		t.Errorf("exit_name: got %v", resp["exit_name"])
	}
	if resp["port"] != 1194 {
		t.Errorf("port: got %v", resp["port"])
	}
	if resp["protocol"] != "udp" {
		t.Errorf("protocol: got %v", resp["protocol"])
	}
	// has_auth_password must be false when no encrypted password is set.
	if resp["has_auth_password"] != false {
		t.Errorf("has_auth_password: got %v", resp["has_auth_password"])
	}
	// health_status must be the string form of the value object, never nil.
	if _, ok := resp["health_status"].(string); !ok {
		t.Errorf("health_status not a string: %v", resp["health_status"])
	}
}

func TestUcOvExitsLookupProviderInterfaceNameEmpty(t *testing.T) {
	t.Parallel()
	g := UcOvExitsBareGateway()
	// A provider name of just " Provider" trims to empty base and must
	// short-circuit to "" WITHOUT touching the (nil) DB.
	if got := g.lookupProviderInterfaceName(nil, " Provider"); got != "" {
		t.Errorf("want empty string, got %q", got)
	}
	if got := g.lookupProviderInterfaceName(nil, "   "); got != "" {
		t.Errorf("want empty string for whitespace-only name, got %q", got)
	}
}

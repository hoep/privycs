package main

// WS5 (batch D) coverage for additional SIMPLE read-only HTTP handlers in the
// VPN / overlay area route files (openvpn_*, ipsec_*, overlay_*). Same approach
// as the earlier WS5/WS5b/WS5c batches: httptest + a sqlmock-backed database,
// asserting the documented status code and response-body shape on happy /
// empty / DB-error paths.
//
// Query regexps are byte-faithful to the source SQL (anchored on a stable
// fragment) so a query-text change surfaces as a test failure rather than
// silently passing.
//
// Handlers covered here (all previously 0% in cmd/gateway):
//   Gateway.HandleGetOpenVPNInterfaces           (openvpn_interfaces_api.go) -- empty + DB-error
//   Gateway.HandleGetOpenVPNMetrics              (openvpn_analytics_api.go)  -- empty + DB-error
//   Gateway.HandleListOpenVPNOverlayProviders    (openvpn_overlay_api_handlers.go) -- empty + DB-error
//   Gateway.HandleGetAvailableExits              (overlay_exit_assignment_api.go)  -- happy (wireguard) + empty + DB-error
//   OverlayHistoryAPIHandler.HandleGetOverlayEndpointHistory (overlay_history_api.go) -- happy + empty + DB-error
//   Gateway.HandleListIPSecEAPUsers              (ipsec_eap_users_api.go) -- bad interface ID guard
//
// SKIPPED (and why), encountered while sweeping VPN/overlay GET handlers:
//   HandleListIPSecEAPUsers (happy / not-found) -- after the ID guard it runs
//                              getIPSecInterfaceByID, a single SELECT scanned
//                              into 60+ IPSecInterface columns (incl. several
//                              pq.Array / EncryptedString fields). Building a
//                              byte-faithful 60+ column mock row is the kind of
//                              entangled precheck the WS5 brief says to skip;
//                              only the pre-DB bad-ID 400 guard is covered.
//   HandleGetOpenVPNInterfaces / HandleGetOpenVPNMetrics /
//   HandleListOpenVPNOverlayProviders (happy, with rows) -- each enriches every
//                              listed row with N extra per-row SELECTs (public
//                              endpoint resolution, per-interface analytics
//                              stats, per-provider exit counts). The empty and
//                              DB-error paths exercise the route file's own
//                              branching without that fan-out; the row-level
//                              enrichment lives in other repositories already
//                              under their own tests.

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/gorilla/mux"
)

// --- Gateway.HandleGetOpenVPNInterfaces -------------------------------------
//
// GetAll runs a COUNT(*) FROM openvpn_interfaces oi followed by the paginated
// fetch. With no rows the public-endpoint enrichment short-circuits (empty
// agent-id set), so the empty path is just those two SELECTs.

func TestWS5DVpn_HandleGetOpenVPNInterfaces_Empty(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	mock.ExpectQuery("SELECT COUNT\\(\\*\\) FROM openvpn_interfaces oi").
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))
	mock.ExpectQuery("FROM openvpn_interfaces oi").
		WillReturnRows(sqlmock.NewRows([]string{"id"}))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/openvpn/interfaces", nil)
	w := httptest.NewRecorder()
	g.HandleGetOpenVPNInterfaces(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
	var resp struct {
		Total      int               `json:"total"`
		Limit      int               `json:"limit"`
		Offset     int               `json:"offset"`
		Interfaces []json.RawMessage `json:"interfaces"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if resp.Total != 0 || len(resp.Interfaces) != 0 || resp.Limit != 100 || resp.Offset != 0 {
		t.Errorf("unexpected empty body: %+v", resp)
	}
}

func TestWS5DVpn_HandleGetOpenVPNInterfaces_DBError_500(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	mock.ExpectQuery("SELECT COUNT\\(\\*\\) FROM openvpn_interfaces oi").
		WillReturnError(sql.ErrConnDone)

	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	w := httptest.NewRecorder()
	g.HandleGetOpenVPNInterfaces(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("want 500, got %d", w.Code)
	}
}

// --- Gateway.HandleGetOpenVPNMetrics ----------------------------------------
//
// Lists interfaces (GetAll -> COUNT + fetch); with no interfaces it returns a
// 200 with an empty metrics list and a zeroed summary, no per-interface stats
// query.

func TestWS5DVpn_HandleGetOpenVPNMetrics_Empty(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	mock.ExpectQuery("SELECT COUNT\\(\\*\\) FROM openvpn_interfaces oi").
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))
	mock.ExpectQuery("FROM openvpn_interfaces oi").
		WillReturnRows(sqlmock.NewRows([]string{"id"}))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/openvpn/metrics", nil)
	w := httptest.NewRecorder()
	g.HandleGetOpenVPNMetrics(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
	var resp struct {
		Interfaces []json.RawMessage `json:"interfaces"`
		Summary    struct {
			TotalInterfaces int `json:"total_interfaces"`
			TotalClients    int `json:"total_clients"`
		} `json:"summary"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(resp.Interfaces) != 0 || resp.Summary.TotalInterfaces != 0 || resp.Summary.TotalClients != 0 {
		t.Errorf("unexpected empty metrics body: %+v", resp)
	}
}

func TestWS5DVpn_HandleGetOpenVPNMetrics_DBError_500(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	mock.ExpectQuery("SELECT COUNT\\(\\*\\) FROM openvpn_interfaces oi").
		WillReturnError(sql.ErrConnDone)

	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	w := httptest.NewRecorder()
	g.HandleGetOpenVPNMetrics(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("want 500, got %d", w.Code)
	}
}

// --- Gateway.HandleListOpenVPNOverlayProviders ------------------------------
//
// With no agent_id query param it runs the provider repository's ListAll. An
// empty result returns a 200 with an empty providers array (the per-provider
// exit-count enrichment loop does not run); a query error returns 500.

func TestWS5DVpn_HandleListOpenVPNOverlayProviders_Empty(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	mock.ExpectQuery("FROM openvpn_overlay_providers").
		WillReturnRows(sqlmock.NewRows([]string{"id"}))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/openvpn/overlay/providers", nil)
	w := httptest.NewRecorder()
	g.HandleListOpenVPNOverlayProviders(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
	var resp struct {
		Total     int               `json:"total"`
		Providers []json.RawMessage `json:"providers"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if resp.Total != 0 || len(resp.Providers) != 0 {
		t.Errorf("expected empty providers, got %+v", resp)
	}
}

func TestWS5DVpn_HandleListOpenVPNOverlayProviders_DBError_500(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	mock.ExpectQuery("FROM openvpn_overlay_providers").
		WillReturnError(sql.ErrConnDone)

	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	w := httptest.NewRecorder()
	g.HandleListOpenVPNOverlayProviders(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("want 500, got %d", w.Code)
	}
}

// --- Gateway.HandleGetAvailableExits ----------------------------------------
//
// vpn_type=wireguard restricts the handler to a single SELECT (WireGuard exits
// = wireguard_peers JOIN wireguard_interfaces with interface_role
// 'overlay_providers'). The 8 projected columns include several nullable ones.
// A query error is logged but not fatal: the handler still returns 200 with an
// empty exits array.

func ws5dWGExitCols() []string {
	return []string{
		"id", "peer_name", "country_code", "city", "endpoint",
		"health_status", "latency_ms", "interface_id",
	}
}

func TestWS5DVpn_HandleGetAvailableExits_WireGuardHappy(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	rows := sqlmock.NewRows(ws5dWGExitCols()).AddRow(
		"42", "de-fra", "de", "Frankfurt", "1.2.3.4:51820",
		"healthy", 11, 3,
	)
	mock.ExpectQuery("FROM wireguard_peers p").WillReturnRows(rows)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/overlay/available-exits?vpn_type=wireguard", nil)
	w := httptest.NewRecorder()
	g.HandleGetAvailableExits(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
	var resp struct {
		Total int `json:"total"`
		Exits []struct {
			ExitID      string `json:"exit_id"`
			ExitVPNType string `json:"exit_vpn_type"`
			ExitName    string `json:"exit_name"`
			CountryCode string `json:"country_code"`
		} `json:"exits"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if resp.Total != 1 || len(resp.Exits) != 1 ||
		resp.Exits[0].ExitID != "42" || resp.Exits[0].ExitVPNType != "wireguard" ||
		resp.Exits[0].ExitName != "de-fra" || resp.Exits[0].CountryCode != "de" {
		t.Errorf("unexpected exits body: %+v", resp)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestWS5DVpn_HandleGetAvailableExits_WireGuardEmpty(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	mock.ExpectQuery("FROM wireguard_peers p").
		WillReturnRows(sqlmock.NewRows(ws5dWGExitCols()))

	req := httptest.NewRequest(http.MethodGet, "/x?vpn_type=wireguard", nil)
	w := httptest.NewRecorder()
	g.HandleGetAvailableExits(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d", w.Code)
	}
	if body := w.Body.String(); !contains(body, `"total":0`) || !contains(body, `"exits":[]`) {
		t.Errorf("expected empty exits array + total 0, got %s", body)
	}
}

func TestWS5DVpn_HandleGetAvailableExits_DBErrorStill200(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	// A query error on the WireGuard branch is logged but not fatal; the
	// handler still responds 200 with an empty exits list.
	mock.ExpectQuery("FROM wireguard_peers p").WillReturnError(sql.ErrConnDone)

	req := httptest.NewRequest(http.MethodGet, "/x?vpn_type=wireguard", nil)
	w := httptest.NewRecorder()
	g.HandleGetAvailableExits(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("query error should still be 200, got %d (%s)", w.Code, w.Body.String())
	}
	if body := w.Body.String(); !contains(body, `"total":0`) {
		t.Errorf("expected total 0 on query error, got %s", body)
	}
}

// --- OverlayHistoryAPIHandler.HandleGetOverlayEndpointHistory ----------------
//
// Three SELECTs against the same db: a COUNT(*) FROM overlay_endpoint_history,
// the paginated entry list (LEFT JOIN wireguard_peers), and an aggregate stats
// query. The count and stats queries tolerate errors (logged, then zeroed);
// only a failed entry-list query is fatal (500).

func ws5dNewHistoryHandler(db *sql.DB) *OverlayHistoryAPIHandler {
	return &OverlayHistoryAPIHandler{db: db}
}

func ws5dHistoryEntryCols() []string {
	return []string{
		"id", "event_type", "created_at", "peer_id", "peer_name",
		"peer_country", "old_status", "new_status", "exit_peer_id",
		"exit_peer_name", "exit_endpoint", "exit_country", "latency_ms",
		"routing_policy", "trigger_reason", "agent_id", "event_summary",
	}
}

func TestWS5DVpn_HandleGetOverlayEndpointHistory_Happy(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer db.Close()
	now := time.Now()

	mock.ExpectQuery("SELECT COUNT\\(\\*\\) FROM overlay_endpoint_history h").
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))
	mock.ExpectQuery("FROM overlay_endpoint_history h").
		WillReturnRows(sqlmock.NewRows(ws5dHistoryEntryCols()).AddRow(
			7, "client_assignment", now, int64(11), "client-a",
			"de", "", "", int64(21),
			"us-east", "5.6.7.8:51820", "us", 12.5,
			"latency", "reason", "agent-1", "client-a -> us-east (us)",
		))
	mock.ExpectQuery("FROM overlay_endpoint_history").
		WillReturnRows(sqlmock.NewRows([]string{"health", "reroute", "assignment"}).
			AddRow(0, 0, 1))

	h := ws5dNewHistoryHandler(db)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/overlay/history", nil)
	w := httptest.NewRecorder()
	h.HandleGetOverlayEndpointHistory(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
	var resp struct {
		TotalCount int `json:"total_count"`
		History    []struct {
			ID        int    `json:"id"`
			EventType string `json:"event_type"`
			PeerName  string `json:"peer_name"`
		} `json:"history"`
		Stats struct {
			ClientAssignments int `json:"client_assignments"`
		} `json:"stats"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if resp.TotalCount != 1 || len(resp.History) != 1 ||
		resp.History[0].ID != 7 || resp.History[0].EventType != "client_assignment" ||
		resp.History[0].PeerName != "client-a" || resp.Stats.ClientAssignments != 1 {
		t.Errorf("unexpected history body: %+v", resp)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestWS5DVpn_HandleGetOverlayEndpointHistory_Empty(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer db.Close()

	mock.ExpectQuery("SELECT COUNT\\(\\*\\) FROM overlay_endpoint_history h").
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))
	mock.ExpectQuery("FROM overlay_endpoint_history h").
		WillReturnRows(sqlmock.NewRows(ws5dHistoryEntryCols()))
	mock.ExpectQuery("FROM overlay_endpoint_history").
		WillReturnRows(sqlmock.NewRows([]string{"health", "reroute", "assignment"}).
			AddRow(0, 0, 0))

	h := ws5dNewHistoryHandler(db)
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	w := httptest.NewRecorder()
	h.HandleGetOverlayEndpointHistory(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d", w.Code)
	}
	// history must serialize as [] (not null) and total_count 0.
	if body := w.Body.String(); !contains(body, `"history":[]`) || !contains(body, `"total_count":0`) {
		t.Errorf("expected empty history array + total_count 0, got %s", body)
	}
}

func TestWS5DVpn_HandleGetOverlayEndpointHistory_ListError_500(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer db.Close()

	// Count tolerates the error (logged, zeroed); the entry-list query is the
	// one that drives the 500.
	mock.ExpectQuery("SELECT COUNT\\(\\*\\) FROM overlay_endpoint_history h").
		WillReturnError(sql.ErrConnDone)
	mock.ExpectQuery("FROM overlay_endpoint_history h").
		WillReturnError(sql.ErrConnDone)

	h := ws5dNewHistoryHandler(db)
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	w := httptest.NewRecorder()
	h.HandleGetOverlayEndpointHistory(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("want 500, got %d", w.Code)
	}
}

// --- Gateway.HandleListIPSecEAPUsers (pre-DB guard) -------------------------
//
// The success / not-found paths run getIPSecInterfaceByID, a single SELECT
// scanned into 60+ IPSecInterface columns (see file header SKIP note). Only the
// pre-DB bad-interface-ID guard is unit-testable cheaply.

func TestWS5DVpn_HandleListIPSecEAPUsers_BadInterfaceID_400(t *testing.T) {
	g, _ := newReadHandlerGateway(t)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/ipsec/interfaces/notanumber/eap-users", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "notanumber"})
	w := httptest.NewRecorder()
	g.HandleListIPSecEAPUsers(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("non-numeric interface id should be 400, got %d", w.Code)
	}
}

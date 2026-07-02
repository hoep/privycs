package main

// Additional coverage for ipsec_overlay_api.go focused on the *happy-path* DB
// round-trips and the pure conversion helpers that the existing
// ipsec_overlay_api_coverage_test.go / _characterization_test.go files leave on
// their error branches. All tests drive the handlers via httptest + sqlmock;
// no real database or network is touched. The shared Gateway is built via
// newHandlerCovGateway (handler_coverage_ipsec_openvpn_test.go, same package).
//
// Every top-level identifier is prefixed UcIpsecOverlay so this file can be
// merged alongside any other *_test.go in package main without collision.

import (
	"database/sql"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
	"github.com/gorilla/mux"
)

// UcIpsecOverlayProviderColumns mirrors the 19-column SELECT in
// ListOverlayProvidersRows / GetOverlayProviderByIDRow.
var UcIpsecOverlayProviderColumns = []string{
	"id", "agent_id", "name", "provider_type", "description", "auth_method",
	"username_encrypted", "password_encrypted", "psk_encrypted",
	"certificate_encrypted", "private_key_encrypted", "ca_certificate",
	"ike_proposals", "esp_proposals", "enabled", "created_at", "updated_at",
	"exit_count", "active_exit_count",
}

// UcIpsecOverlayExitColumns mirrors the 23-column SELECT in
// ListOverlayExitsRows / GetOverlayExitByIDRow.
var UcIpsecOverlayExitColumns = []string{
	"id", "provider_id", "exit_name", "server_hostname", "server_port",
	"country_code", "city", "remote_id", "local_ts", "remote_ts",
	"weight", "is_active", "health_status", "latency_ms",
	"last_health_check", "last_connected_at",
	"network_namespace", "veth_host_ip", "veth_ns_ip",
	"created_at", "updated_at",
	"provider_name", "agent_id",
}

// UcIpsecOverlayProviderRow returns one populated provider row. Credential and
// certificate columns are non-empty so the convert helper reports
// HasCredentials/HasCertificate = true. text[] columns use a Postgres array
// literal so pq.Array can parse them.
func UcIpsecOverlayProviderRow(now time.Time) *sqlmock.Rows {
	return sqlmock.NewRows(UcIpsecOverlayProviderColumns).AddRow(
		9, "agent-1", "nord", "nordvpn", "desc", "psk",
		"user-enc", "pass-enc", "psk-enc",
		"cert-enc", "key-enc", "ca-cert",
		"{aes256-sha256-modp2048}", "{aes256gcm16}", true, now, now,
		3, 1,
	)
}

// UcIpsecOverlayExitRow returns one populated exit row.
func UcIpsecOverlayExitRow(now time.Time) *sqlmock.Rows {
	return sqlmock.NewRows(UcIpsecOverlayExitColumns).AddRow(
		5, 9, "us-1", "us1.example.com", 500,
		"US", "New York", "remote@id", "{10.0.0.0/24}", "{0.0.0.0/0}",
		10, true, "healthy", 42,
		now, now,
		"ns-us-1", "10.200.0.1", "10.200.0.2",
		now, now,
		"nord", "agent-1",
	)
}

// ===========================================================================
// Pure conversion helpers (no mocking)
// ===========================================================================

func TestUcIpsecOverlayConvertProviderToResponse_Credentials(t *testing.T) {
	t.Parallel()
	user := "enc-user"
	cert := "enc-cert"
	p := IPSecOverlayProvider{
		ID: 1, AgentID: "a", Name: "n", ProviderType: "nordvpn", AuthMethod: "psk",
		UsernameEncrypted: &user, CertificateEncrypted: &cert, Enabled: true,
	}
	got := convertIPSecOverlayProviderToResponse(p)
	if !got.HasCredentials {
		t.Errorf("expected HasCredentials=true")
	}
	if !got.HasCertificate {
		t.Errorf("expected HasCertificate=true")
	}
	if got.ID != 1 || got.Name != "n" {
		t.Errorf("field passthrough wrong: %+v", got)
	}
}

func TestUcIpsecOverlayConvertProviderToResponse_NoCredentials(t *testing.T) {
	t.Parallel()
	empty := ""
	p := IPSecOverlayProvider{
		ID: 2, Name: "bare", ProviderType: "custom", AuthMethod: "psk",
		// nil pointers + one empty-string pointer -> both false.
		UsernameEncrypted: &empty,
	}
	got := convertIPSecOverlayProviderToResponse(p)
	if got.HasCredentials {
		t.Errorf("expected HasCredentials=false for empty/nil creds")
	}
	if got.HasCertificate {
		t.Errorf("expected HasCertificate=false for nil cert")
	}
}

func TestUcIpsecOverlayConvertProviderToResponse_PSKOnly(t *testing.T) {
	t.Parallel()
	psk := "psk-value"
	p := IPSecOverlayProvider{Name: "n", PSKEncrypted: &psk}
	got := convertIPSecOverlayProviderToResponse(p)
	if !got.HasCredentials {
		t.Errorf("expected HasCredentials=true when only PSK is set")
	}
}

func TestUcIpsecOverlayConvertExitToResponse(t *testing.T) {
	t.Parallel()
	ns := "ns-1"
	e := IPSecOverlayExit{
		ID: 7, ProviderID: 3, ExitName: "ex", ServerHostname: "h", ServerPort: 500,
		IsActive: true, HealthStatus: "healthy", NetworkNamespace: &ns, ProviderName: "prov",
	}
	got := convertIPSecOverlayExitToResponse(e)
	if got.ID != 7 || got.ExitName != "ex" || got.ServerPort != 500 {
		t.Errorf("field passthrough wrong: %+v", got)
	}
	if got.NetworkNamespace == nil || *got.NetworkNamespace != "ns-1" {
		t.Errorf("namespace passthrough wrong: %+v", got.NetworkNamespace)
	}
	if got.ProviderName != "prov" {
		t.Errorf("provider name passthrough wrong: %q", got.ProviderName)
	}
}

// ===========================================================================
// HandleGetIPSecOverlayProviders -- list happy path (with a data row)
// ===========================================================================

func TestUcIpsecOverlayGetProviders_WithRow_200(t *testing.T) {
	g, mock := newHandlerCovGateway(t)
	now := time.Now().Truncate(time.Second)
	mock.ExpectQuery(`SELECT COUNT\(\*\) FROM ipsec_overlay_providers`).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))
	mock.ExpectQuery(`FROM ipsec_overlay_providers p`).
		WillReturnRows(UcIpsecOverlayProviderRow(now))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/ipsec/overlay/providers?agent_id=agent-1&type=nordvpn", nil)
	w := httptest.NewRecorder()
	g.HandleGetIPSecOverlayProviders(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d body=%s", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), `"total":1`) {
		t.Errorf("expected total=1 in body: %s", w.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

// ===========================================================================
// HandleGetIPSecOverlayProvider -- single happy path
// ===========================================================================

func TestUcIpsecOverlayGetProvider_Found_200(t *testing.T) {
	g, mock := newHandlerCovGateway(t)
	now := time.Now().Truncate(time.Second)
	mock.ExpectQuery(`FROM ipsec_overlay_providers p`).
		WithArgs(9).
		WillReturnRows(UcIpsecOverlayProviderRow(now))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/ipsec/overlay/providers/9", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "9"})
	w := httptest.NewRecorder()
	g.HandleGetIPSecOverlayProvider(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d body=%s", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), `"id":9`) {
		t.Errorf("expected id=9 in body: %s", w.Body.String())
	}
}

// ===========================================================================
// HandleUpdateIPSecOverlayProvider -- full success round-trip
// ===========================================================================

func TestUcIpsecOverlayUpdateProvider_Success_200(t *testing.T) {
	g, mock := newHandlerCovGateway(t)
	now := time.Now().Truncate(time.Second)
	// 1) fetch existing provider
	mock.ExpectQuery(`FROM ipsec_overlay_providers p`).
		WithArgs(9).
		WillReturnRows(UcIpsecOverlayProviderRow(now))
	// 2) UPDATE
	mock.ExpectExec(`UPDATE ipsec_overlay_providers`).
		WillReturnResult(sqlmock.NewResult(0, 1))
	// 3) re-fetch updated provider
	mock.ExpectQuery(`FROM ipsec_overlay_providers p`).
		WithArgs(9).
		WillReturnRows(UcIpsecOverlayProviderRow(now))

	body := `{"name":"renamed","provider_type":"nordvpn","auth_method":"psk"}`
	req := httptest.NewRequest(http.MethodPut, "/api/v1/ipsec/overlay/providers/9", strings.NewReader(body))
	req = mux.SetURLVars(req, map[string]string{"id": "9"})
	w := httptest.NewRecorder()
	g.HandleUpdateIPSecOverlayProvider(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d body=%s", w.Code, w.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestUcIpsecOverlayUpdateProvider_BadJSON_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPut, "/x", strings.NewReader(`{bad`))
	req = mux.SetURLVars(req, map[string]string{"id": "9"})
	w := httptest.NewRecorder()
	g.HandleUpdateIPSecOverlayProvider(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", w.Code)
	}
}

func TestUcIpsecOverlayUpdateProvider_UpdateDBError_500(t *testing.T) {
	g, mock := newHandlerCovGateway(t)
	now := time.Now().Truncate(time.Second)
	mock.ExpectQuery(`FROM ipsec_overlay_providers p`).
		WithArgs(9).
		WillReturnRows(UcIpsecOverlayProviderRow(now))
	mock.ExpectExec(`UPDATE ipsec_overlay_providers`).
		WillReturnError(sqlmock.ErrCancelled)

	body := `{"name":"renamed"}`
	req := httptest.NewRequest(http.MethodPut, "/x", strings.NewReader(body))
	req = mux.SetURLVars(req, map[string]string{"id": "9"})
	w := httptest.NewRecorder()
	g.HandleUpdateIPSecOverlayProvider(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d body=%s", w.Code, w.Body.String())
	}
}

// ===========================================================================
// HandleDeleteIPSecOverlayProvider -- full success round-trip
// ===========================================================================

func TestUcIpsecOverlayDeleteProvider_Success_204(t *testing.T) {
	g, mock := newHandlerCovGateway(t)
	now := time.Now().Truncate(time.Second)
	// 1) fetch existing provider
	mock.ExpectQuery(`FROM ipsec_overlay_providers p`).
		WithArgs(9).
		WillReturnRows(UcIpsecOverlayProviderRow(now))
	// 2) delete dependent exits
	mock.ExpectExec(`DELETE FROM ipsec_overlay_exits`).
		WillReturnResult(sqlmock.NewResult(0, 2))
	// 3) delete the provider
	mock.ExpectExec(`DELETE FROM ipsec_overlay_providers`).
		WillReturnResult(sqlmock.NewResult(0, 1))

	req := httptest.NewRequest(http.MethodDelete, "/api/v1/ipsec/overlay/providers/9", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "9"})
	w := httptest.NewRecorder()
	g.HandleDeleteIPSecOverlayProvider(w, req)

	if w.Code != http.StatusNoContent {
		t.Fatalf("want 204, got %d body=%s", w.Code, w.Body.String())
	}
}

func TestUcIpsecOverlayDeleteProvider_DBError_500(t *testing.T) {
	g, mock := newHandlerCovGateway(t)
	now := time.Now().Truncate(time.Second)
	mock.ExpectQuery(`FROM ipsec_overlay_providers p`).
		WithArgs(9).
		WillReturnRows(UcIpsecOverlayProviderRow(now))
	// exit delete logs a warning and continues; provider delete then errors -> 500.
	mock.ExpectExec(`DELETE FROM ipsec_overlay_exits`).
		WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectExec(`DELETE FROM ipsec_overlay_providers`).
		WillReturnError(sqlmock.ErrCancelled)

	req := httptest.NewRequest(http.MethodDelete, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "9"})
	w := httptest.NewRecorder()
	g.HandleDeleteIPSecOverlayProvider(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d body=%s", w.Code, w.Body.String())
	}
}

// ===========================================================================
// HandleGetIPSecOverlayExits -- list happy path (with a data row)
// ===========================================================================

func TestUcIpsecOverlayGetExits_WithRow_200(t *testing.T) {
	g, mock := newHandlerCovGateway(t)
	now := time.Now().Truncate(time.Second)
	mock.ExpectQuery(`SELECT COUNT\(\*\) FROM ipsec_overlay_exits`).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))
	mock.ExpectQuery(`FROM ipsec_overlay_exits e`).
		WillReturnRows(UcIpsecOverlayExitRow(now))

	req := httptest.NewRequest(http.MethodGet,
		"/api/v1/ipsec/overlay/exits?provider_id=9&country_code=US&is_active=false&health_status=healthy&limit=25&offset=0", nil)
	w := httptest.NewRecorder()
	g.HandleGetIPSecOverlayExits(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d body=%s", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), `"total":1`) {
		t.Errorf("expected total=1 in body: %s", w.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

// ===========================================================================
// HandleGetIPSecOverlayExit -- single happy path
// ===========================================================================

func TestUcIpsecOverlayGetExit_Found_200(t *testing.T) {
	g, mock := newHandlerCovGateway(t)
	now := time.Now().Truncate(time.Second)
	mock.ExpectQuery(`FROM ipsec_overlay_exits e`).
		WithArgs(5).
		WillReturnRows(UcIpsecOverlayExitRow(now))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/ipsec/overlay/exits/5", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "5"})
	w := httptest.NewRecorder()
	g.HandleGetIPSecOverlayExit(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d body=%s", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), `"exit_name":"us-1"`) {
		t.Errorf("expected exit_name in body: %s", w.Body.String())
	}
}

// ===========================================================================
// HandleDeleteIPSecOverlayExit -- provider-lookup miss still deletes (204)
// ===========================================================================

// When the exit exists but its provider lookup returns sql.ErrNoRows, the
// handler skips the agent command and proceeds to delete from the DB.
func TestUcIpsecOverlayDeleteExit_ProviderMissing_StillDeletes_204(t *testing.T) {
	g, mock := newHandlerCovGateway(t)
	now := time.Now().Truncate(time.Second)
	// 1) fetch the exit
	mock.ExpectQuery(`FROM ipsec_overlay_exits e`).
		WithArgs(5).
		WillReturnRows(UcIpsecOverlayExitRow(now))
	// 2) provider lookup misses -> agent command skipped
	mock.ExpectQuery(`FROM ipsec_overlay_providers p`).
		WithArgs(9).
		WillReturnError(sql.ErrNoRows)
	// 3) delete the exit from DB
	mock.ExpectExec(`DELETE FROM ipsec_overlay_exits`).
		WillReturnResult(sqlmock.NewResult(0, 1))

	req := httptest.NewRequest(http.MethodDelete, "/api/v1/ipsec/overlay/exits/5", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "5"})
	w := httptest.NewRecorder()
	g.HandleDeleteIPSecOverlayExit(w, req)

	if w.Code != http.StatusNoContent {
		t.Fatalf("want 204, got %d body=%s", w.Code, w.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestUcIpsecOverlayDeleteExit_DeleteDBError_500(t *testing.T) {
	g, mock := newHandlerCovGateway(t)
	now := time.Now().Truncate(time.Second)
	mock.ExpectQuery(`FROM ipsec_overlay_exits e`).
		WithArgs(5).
		WillReturnRows(UcIpsecOverlayExitRow(now))
	mock.ExpectQuery(`FROM ipsec_overlay_providers p`).
		WithArgs(9).
		WillReturnError(sql.ErrNoRows)
	mock.ExpectExec(`DELETE FROM ipsec_overlay_exits`).
		WillReturnError(sqlmock.ErrCancelled)

	req := httptest.NewRequest(http.MethodDelete, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "5"})
	w := httptest.NewRecorder()
	g.HandleDeleteIPSecOverlayExit(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d body=%s", w.Code, w.Body.String())
	}
}

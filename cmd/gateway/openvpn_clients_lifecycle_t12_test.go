package main

// Coverage additions for cmd/gateway/openvpn_clients_lifecycle.go (batch T12C).
//
// Covers:
//   - readRedirectGatewayFromConfig: pure file-read + directive-parse helper.
//     Exercised by redirecting the hardcoded "/etc/openvpn/server/%s.conf"
//     prefix into a t.TempDir() fixture via a relative interfaceName computed
//     with filepath.Rel. os.ReadFile then succeeds directly against our own
//     fixture file, so the sudo-cat fallback (a real exec.Command) is never
//     reached and no host path is written.
//   - HandleCreateOpenVPNClient: the "interface not found" (404) and
//     "interface lookup DB error" (500) branches reached AFTER client-name
//     validation passes. openvpn_clients_api_validation_test.go only drives
//     the pre-validation 400s with a bare &Gateway{}; the success path needs
//     a live agent and is out of scope for unit tests.
//
// Reuses the existing gwCovLdapOvpnGateway helper (ldap_ovpnif_gwcov_test.go)
// for DB wiring -- not redeclared here.

import (
	"bytes"
	"database/sql"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
	"github.com/gorilla/mux"
)

// ===========================================================================
// readRedirectGatewayFromConfig
// ===========================================================================

func TestT12C1ReadRedirectGatewayFromConfig_FindsDirective(t *testing.T) {
	tmpDir := t.TempDir()
	confBase := filepath.Join(tmpDir, "t12ovpn-iface")
	content := "verb 3\npush \"redirect-gateway def1 bypass-dhcp\"\nkeepalive 10 60\n"
	if err := os.WriteFile(confBase+".conf", []byte(content), 0o600); err != nil {
		t.Fatalf("write tmp conf: %v", err)
	}

	// readRedirectGatewayFromConfig hardcodes the "/etc/openvpn/server/%s.conf"
	// prefix; a relative interfaceName computed via filepath.Rel redirects the
	// read into our tmp fixture instead of any real host path.
	rel, err := filepath.Rel("/etc/openvpn/server", confBase)
	if err != nil {
		t.Fatalf("filepath.Rel: %v", err)
	}

	got := readRedirectGatewayFromConfig(rel)
	want := "redirect-gateway def1 bypass-dhcp"
	if got != want {
		t.Fatalf("want %q, got %q", want, got)
	}
}

func TestT12C1ReadRedirectGatewayFromConfig_NoDirectiveReturnsEmpty(t *testing.T) {
	tmpDir := t.TempDir()
	confBase := filepath.Join(tmpDir, "t12ovpn-iface-nodir")
	content := "verb 3\nkeepalive 10 60\n"
	if err := os.WriteFile(confBase+".conf", []byte(content), 0o600); err != nil {
		t.Fatalf("write tmp conf: %v", err)
	}

	rel, err := filepath.Rel("/etc/openvpn/server", confBase)
	if err != nil {
		t.Fatalf("filepath.Rel: %v", err)
	}

	got := readRedirectGatewayFromConfig(rel)
	if got != "" {
		t.Fatalf("want empty string when no push redirect-gateway line present, got %q", got)
	}
}

func TestT12C1ReadRedirectGatewayFromConfig_MissingFileReturnsEmpty(t *testing.T) {
	tmpDir := t.TempDir()
	// Never written -- os.ReadFile fails; the sudo-cat fallback then also
	// fails (no such file via sudo either), so the function returns "".
	missingBase := filepath.Join(tmpDir, "does-not-exist")

	rel, err := filepath.Rel("/etc/openvpn/server", missingBase)
	if err != nil {
		t.Fatalf("filepath.Rel: %v", err)
	}

	got := readRedirectGatewayFromConfig(rel)
	if got != "" {
		t.Fatalf("want empty string for missing file, got %q", got)
	}
}

// ===========================================================================
// HandleCreateOpenVPNClient -- interface lookup 404 / 500 (post-validation)
// ===========================================================================

func TestT12C1HandleCreateOpenVPNClient_InterfaceNotFound_404(t *testing.T) {
	g, mock := gwCovLdapOvpnGateway(t)
	mock.ExpectQuery(`FROM openvpn_interfaces oi`).
		WillReturnError(sql.ErrNoRows)

	body := `{"client_name":"t12client1"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/openvpn/interfaces/5/clients",
		bytes.NewBufferString(body))
	req = mux.SetURLVars(req, map[string]string{"id": "5"})
	w := httptest.NewRecorder()

	g.HandleCreateOpenVPNClient(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("want 404, got %d body=%s", w.Code, w.Body.String())
	}
}

func TestT12C1HandleCreateOpenVPNClient_InterfaceLookupDBError_500(t *testing.T) {
	g, mock := gwCovLdapOvpnGateway(t)
	mock.ExpectQuery(`FROM openvpn_interfaces oi`).
		WillReturnError(sqlmock.ErrCancelled)

	body := `{"client_name":"t12client2"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/openvpn/interfaces/5/clients",
		bytes.NewBufferString(body))
	req = mux.SetURLVars(req, map[string]string{"id": "5"})
	w := httptest.NewRecorder()

	g.HandleCreateOpenVPNClient(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d body=%s", w.Code, w.Body.String())
	}
}

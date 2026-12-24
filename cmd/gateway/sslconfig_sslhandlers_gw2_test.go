package main

// Coverage tests for cmd/gateway/ssl_config.go and
// cmd/gateway/ssl_certificate_handlers.go (Phase gw2 batch). Prefix: TestGw2Ssl.
//
// These target branches not already exercised by ssl_config_coverage_test.go,
// p2sslconf_p2_test.go, ws5e_websec_handlers_test.go, and
// ssl_certificate_handlers_test.go:
//
//   - getHostname()'s execCommand("hostname") fallback branch (existing coverage
//     only exercises the PRIVYCS_HOSTNAME env-var short-circuit).
//   - discoverCertificateDomains() (execCommand-based "sudo ls"/"sudo test -f"
//     directory scan), explicitly skipped by ws5e_websec_handlers_test.go.
//   - GetDefaultConfiguration's happy paths (sql.ErrNoRows-defaults and a found
//     row), which both fall through to discoverCertificateDomains and so were
//     skipped for the same reason; only the DB-error branch was covered.
//   - GenerateCertificate's actual certbot exec success/failure branches (prior
//     coverage stopped at the validation branches before exec.Command ran).
//   - DeployCertificate's hot-reload success branch (tls.LoadX509KeyPair
//     succeeding and updating gateway.tlsConfig.Certificates), which prior
//     coverage never exercised because no real cert/key pair was on disk.
//
// All subprocess execution goes through the package-level execCommand seam
// (exec_helper.go) and is swapped to mocked *exec.Cmd values built from
// coreutils (true/false/printf) - no real iptables/ip/certbot/bash scripts are
// invoked. sqlmock backs every *sql.DB; where a handler issues secondary
// logging queries (getConfigID/logDeployment/logEvent) that we don't bother
// expecting, those calls error against the mock and the handler swallows the
// error (see ssl_events.go) - this is deliberate, not an oversight.
//
// No t.Parallel: execCommand is a shared package-level var and sqlmock/env
// vars are process-global, so these tests run sequentially like their sibling
// gw-seam test files.

import (
	"bytes"
	"crypto/rand"
	"crypto/rsa"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"database/sql"
	"encoding/json"
	"encoding/pem"
	"math/big"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/gorilla/mux"
)

// gw2SslSetExec swaps execCommand for the duration of the test and restores
// the original on cleanup.
func gw2SslSetExec(t *testing.T, fn func(name string, arg ...string) *exec.Cmd) {
	t.Helper()
	old := execCommand
	execCommand = fn
	t.Cleanup(func() { execCommand = old })
}

// --- getHostname() execCommand fallback -------------------------------------

func TestGw2Ssl_GetHostname_ExecCommandSuccess(t *testing.T) {
	if err := os.Unsetenv("PRIVYCS_HOSTNAME"); err != nil {
		t.Fatalf("unsetenv: %v", err)
	}
	gw2SslSetExec(t, func(name string, arg ...string) *exec.Cmd {
		if name == "hostname" {
			return exec.Command("printf", "%s", "gw2-mock-host\n")
		}
		return exec.Command("true")
	})

	if got := getHostname(); got != "gw2-mock-host" {
		t.Errorf("getHostname() = %q, want %q", got, "gw2-mock-host")
	}
}

func TestGw2Ssl_GetHostname_ExecCommandFailureFallsBackToLocalhost(t *testing.T) {
	if err := os.Unsetenv("PRIVYCS_HOSTNAME"); err != nil {
		t.Fatalf("unsetenv: %v", err)
	}
	gw2SslSetExec(t, func(name string, arg ...string) *exec.Cmd {
		if name == "hostname" {
			return exec.Command("false")
		}
		return exec.Command("true")
	})

	if got := getHostname(); got != "localhost" {
		t.Errorf("getHostname() = %q, want %q on exec failure", got, "localhost")
	}
}

// --- discoverCertificateDomains() -------------------------------------------

// gw2SslDiscoverExec builds an execCommand mock that answers "sudo ls -1 <dir>"
// with lsOutput (or a failing command when lsFail is true) and "sudo test -f
// <path>" by checking whether the path contains one of the domains marked true
// in certOK (default: fail, i.e. no cert.pem).
func gw2SslDiscoverExec(lsOutput string, lsFail bool, certOK map[string]bool) func(name string, arg ...string) *exec.Cmd {
	return func(name string, arg ...string) *exec.Cmd {
		if name == "sudo" && len(arg) > 0 {
			switch arg[0] {
			case "ls":
				if lsFail {
					return exec.Command("false")
				}
				return exec.Command("printf", "%s", lsOutput)
			case "test":
				path := arg[len(arg)-1]
				for domain, ok := range certOK {
					if strings.Contains(path, domain) && ok {
						return exec.Command("true")
					}
				}
				return exec.Command("false")
			}
		}
		return exec.Command("true")
	}
}

func TestGw2Ssl_DiscoverCertificateDomains_MixedResults(t *testing.T) {
	gw2SslSetExec(t, gw2SslDiscoverExec(
		"domainA.com\nREADME\n.hidden\nnotadomain\ndomainB.com",
		false,
		map[string]bool{"domainA.com": true, "domainB.com": false},
	))

	h := &SSLAPIHandler{}
	got := h.discoverCertificateDomains()

	if len(got) != 1 || got[0] != "domainA.com" {
		t.Errorf("discoverCertificateDomains() = %v, want [domainA.com] (README/.hidden/notadomain skipped, domainB.com has no cert.pem)", got)
	}
}

func TestGw2Ssl_DiscoverCertificateDomains_LsFails(t *testing.T) {
	gw2SslSetExec(t, gw2SslDiscoverExec("", true, nil))

	h := &SSLAPIHandler{}
	got := h.discoverCertificateDomains()

	if len(got) != 0 {
		t.Errorf("discoverCertificateDomains() = %v, want empty slice when the ls command fails", got)
	}
}

func TestGw2Ssl_DiscoverCertificateDomains_EmptyDirectory(t *testing.T) {
	gw2SslSetExec(t, gw2SslDiscoverExec("", false, nil))

	h := &SSLAPIHandler{}
	got := h.discoverCertificateDomains()

	if len(got) != 0 {
		t.Errorf("discoverCertificateDomains() = %v, want empty slice for an empty live dir", got)
	}
}

// --- GetDefaultConfiguration happy paths (skipped by ws5e for shelling out) ---

func gw2SslNewHandler(t *testing.T) (*SSLAPIHandler, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return &SSLAPIHandler{getDB: func() *sql.DB { return db }}, mock
}

func TestGw2Ssl_GetDefaultConfiguration_NoRows_UsesDefaultsAndDiscoversDomains(t *testing.T) {
	h, mock := gw2SslNewHandler(t)
	mock.ExpectQuery(sslCredExprRe + `.*ORDER BY updated_at DESC\s+LIMIT 1`).
		WillReturnError(sql.ErrNoRows)

	gw2SslSetExec(t, gw2SslDiscoverExec(
		"noconfig.example",
		false,
		map[string]bool{"noconfig.example": true},
	))

	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	w := httptest.NewRecorder()
	h.GetDefaultConfiguration(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d: %s", w.Code, w.Body.String())
	}

	var body struct {
		Success bool `json:"success"`
		Config  struct {
			DNSProvider string `json:"dnsProvider"`
			AutoRenewal bool   `json:"autoRenewal"`
			KeySize     int    `json:"keySize"`
		} `json:"config"`
		CertificateDomains []string `json:"certificate_domains"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if !body.Success {
		t.Errorf("success = false, want true")
	}
	if body.Config.DNSProvider != "cloudflare" {
		t.Errorf("Config.DNSProvider = %q, want default %q", body.Config.DNSProvider, "cloudflare")
	}
	if !body.Config.AutoRenewal || body.Config.KeySize != 2048 {
		t.Errorf("Config defaults not applied: %+v", body.Config)
	}
	if len(body.CertificateDomains) != 1 || body.CertificateDomains[0] != "noconfig.example" {
		t.Errorf("CertificateDomains = %v, want [noconfig.example]", body.CertificateDomains)
	}
}

func TestGw2Ssl_GetDefaultConfiguration_FoundRow_ReturnsStoredConfig(t *testing.T) {
	h, mock := gw2SslNewHandler(t)
	// One credentials column instead of the api_token/account_id pair: SQL can
	// no longer project out of the value, so the handler decodes it. Plaintext
	// JSON here exercises the legacy fallback in decodeDNSCredentials, which is
	// what a row looks like between migration and backfill.
	rows := sqlmock.NewRows([]string{
		"domain", "email", "dns_provider", "credentials",
		"auto_renewal", "wildcard", "certificate_type", "key_size",
	}).AddRow("gw2.example.com", "admin@gw2.example.com", "route53",
		`{"apiToken":"tok-xyz","accountId":"acc-1"}`, true, true, "ecdsa", 4096)
	mock.ExpectQuery(sslCredExprRe + `.*ORDER BY updated_at DESC\s+LIMIT 1`).
		WillReturnRows(rows)

	// No certificates present on disk for this domain.
	gw2SslSetExec(t, gw2SslDiscoverExec("", false, nil))

	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	w := httptest.NewRecorder()
	h.GetDefaultConfiguration(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d: %s", w.Code, w.Body.String())
	}

	var body struct {
		Config struct {
			Domain   string `json:"domain"`
			Wildcard bool   `json:"wildcard"`
			KeySize  int    `json:"keySize"`
		} `json:"config"`
		CertificateDomains []string `json:"certificate_domains"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if body.Config.Domain != "gw2.example.com" {
		t.Errorf("Config.Domain = %q, want gw2.example.com", body.Config.Domain)
	}
	if !body.Config.Wildcard || body.Config.KeySize != 4096 {
		t.Errorf("Config row values not scanned through: %+v", body.Config)
	}
	if len(body.CertificateDomains) != 0 {
		t.Errorf("CertificateDomains = %v, want empty (no cert.pem on disk)", body.CertificateDomains)
	}
}

// --- GenerateCertificate exec success/failure --------------------------------

// gw2SslPrepareCertbotEnv points every path GenerateCertificate's helpers
// resolve through loadPrivycsConfig() at a writable temp dir, so
// it needs no root.
func gw2SslPrepareCertbotEnv(t *testing.T) {
	t.Helper()
	tempDir := t.TempDir()
	t.Setenv("PRIVYCS_HOSTNAME", "gw2-test-host")
	t.Setenv("PRIVYCS_CERTBOT_WORK_DIR", filepath.Join(tempDir, "work"))
	t.Setenv("PRIVYCS_CERTBOT_CONFIG_DIR", filepath.Join(tempDir, "letsencrypt"))
	t.Setenv("PRIVYCS_CERTBOT_LOGS_DIR", filepath.Join(tempDir, "logs"))
	t.Setenv("PRIVYCS_SSL_CONFIG_PATH", filepath.Join(tempDir, "sslconfig"))
}

func TestGw2Ssl_GenerateCertificate_ExecSuccess(t *testing.T) {
	gw2SslPrepareCertbotEnv(t)
	h, mock := gw2SslNewHandler(t)

	creds, _ := json.Marshal(map[string]string{"apiToken": "gw2-valid-token"})
	mock.ExpectQuery("SELECT email, dns_provider, " + sslCredExprRe).
		WithArgs("gw2success.example").
		WillReturnRows(sqlmock.NewRows([]string{"email", "dns_provider", "credentials", "wildcard", "key_size", "auto_renewal"}).
			AddRow("admin@gw2success.example", "cloudflare", creds, true, 2048, true))

	gw2SslSetExec(t, func(name string, arg ...string) *exec.Cmd {
		if name == "sudo" {
			return exec.Command("true")
		}
		return exec.Command("true")
	})

	body, _ := json.Marshal(map[string]interface{}{"force": false, "dryRun": true})
	req := httptest.NewRequest(http.MethodPost, "/x", bytes.NewReader(body))
	req = mux.SetURLVars(req, map[string]string{"domain": "gw2success.example"})
	w := httptest.NewRecorder()

	h.GenerateCertificate(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200 on certbot exec success, got %d: %s", w.Code, w.Body.String())
	}
	var resp struct {
		Success bool `json:"success"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if !resp.Success {
		t.Errorf("success = false, want true")
	}
}

func TestGw2Ssl_GenerateCertificate_ExecFailure(t *testing.T) {
	gw2SslPrepareCertbotEnv(t)
	h, mock := gw2SslNewHandler(t)

	creds, _ := json.Marshal(map[string]string{"apiToken": "gw2-valid-token"})
	mock.ExpectQuery("SELECT email, dns_provider, " + sslCredExprRe).
		WithArgs("gw2fail.example").
		WillReturnRows(sqlmock.NewRows([]string{"email", "dns_provider", "credentials", "wildcard", "key_size", "auto_renewal"}).
			AddRow("admin@gw2fail.example", "cloudflare", creds, true, 2048, true))

	gw2SslSetExec(t, func(name string, arg ...string) *exec.Cmd {
		if name == "sudo" {
			return exec.Command("false")
		}
		return exec.Command("true")
	})

	body, _ := json.Marshal(map[string]interface{}{"force": false, "dryRun": true})
	req := httptest.NewRequest(http.MethodPost, "/x", bytes.NewReader(body))
	req = mux.SetURLVars(req, map[string]string{"domain": "gw2fail.example"})
	w := httptest.NewRecorder()

	h.GenerateCertificate(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500 on certbot exec failure, got %d: %s", w.Code, w.Body.String())
	}
	var resp struct {
		Success bool `json:"success"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if resp.Success {
		t.Errorf("success = true, want false on exec failure")
	}
}

// --- DeployCertificate hot-reload success branch -----------------------------

// gw2SslWriteSelfSignedCert writes a minimal self-signed cert/key PEM pair to
// certPath/keyPath so tls.LoadX509KeyPair succeeds inside DeployCertificate's
// hot-reload branch.
func gw2SslWriteSelfSignedCert(t *testing.T, certPath, keyPath string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(certPath), 0750); err != nil {
		t.Fatalf("mkdir cert dir: %v", err)
	}

	priv, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("generate key: %v", err)
	}
	tmpl := &x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject:      pkix.Name{CommonName: "gw2-test-cert"},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(time.Hour),
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &priv.PublicKey, priv)
	if err != nil {
		t.Fatalf("create certificate: %v", err)
	}

	certPEM := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
	if err := os.WriteFile(certPath, certPEM, 0600); err != nil {
		t.Fatalf("write cert file: %v", err)
	}
	keyPEM := pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(priv)})
	if err := os.WriteFile(keyPath, keyPEM, 0600); err != nil {
		t.Fatalf("write key file: %v", err)
	}
}

func TestGw2Ssl_DeployCertificate_HotReloadSuccess_UpdatesTLSConfig(t *testing.T) {
	tempDir := t.TempDir()
	t.Setenv("PRIVYCS_HOSTNAME", "gw2-test-host")
	t.Setenv("PRIVYCS_SSL_SCRIPTS_PATH", filepath.Join(tempDir, "scripts"))
	t.Setenv("PRIVYCS_DEPLOY_CERTIFICATES_SCRIPT", filepath.Join(tempDir, "scripts", "deploy.sh"))

	certPath := filepath.Join(tempDir, "ssl", "privycs.crt")
	keyPath := filepath.Join(tempDir, "ssl", "privycs.key")
	gw2SslWriteSelfSignedCert(t, certPath, keyPath)

	db, _, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	gateway := &Gateway{
		config: &GatewayConfig{
			CertFile: certPath,
			KeyFile:  keyPath,
		},
		tlsConfig: &tls.Config{},
	}
	h := &SSLAPIHandler{gateway: gateway, getDB: func() *sql.DB { return db }}

	gw2SslSetExec(t, func(name string, arg ...string) *exec.Cmd {
		if name == "bash" {
			return exec.Command("true")
		}
		return exec.Command("true")
	})

	reqBody, _ := json.Marshal(map[string]interface{}{
		"targetServices": []string{"gateway"},
		"hotReload":      true,
		"createBackup":   false,
	})
	req := httptest.NewRequest(http.MethodPost, "/x", bytes.NewReader(reqBody))
	req = mux.SetURLVars(req, map[string]string{"domain": "gw2deploy.example"})
	w := httptest.NewRecorder()

	h.DeployCertificate(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200 on deploy exec success, got %d: %s", w.Code, w.Body.String())
	}
	if len(gateway.tlsConfig.Certificates) != 1 {
		t.Errorf("gateway.tlsConfig.Certificates length = %d, want 1 after successful hot reload", len(gateway.tlsConfig.Certificates))
	}
}

func TestGw2Ssl_DeployCertificate_ExecFailure(t *testing.T) {
	tempDir := t.TempDir()
	t.Setenv("PRIVYCS_HOSTNAME", "gw2-test-host")
	t.Setenv("PRIVYCS_SSL_SCRIPTS_PATH", filepath.Join(tempDir, "scripts"))
	t.Setenv("PRIVYCS_DEPLOY_CERTIFICATES_SCRIPT", filepath.Join(tempDir, "scripts", "deploy.sh"))

	db, _, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	gateway := &Gateway{
		config: &GatewayConfig{
			CertFile: filepath.Join(tempDir, "ssl", "privycs.crt"),
			KeyFile:  filepath.Join(tempDir, "ssl", "privycs.key"),
		},
	}
	h := &SSLAPIHandler{gateway: gateway, getDB: func() *sql.DB { return db }}

	gw2SslSetExec(t, func(name string, arg ...string) *exec.Cmd {
		if name == "bash" {
			return exec.Command("false")
		}
		return exec.Command("true")
	})

	reqBody, _ := json.Marshal(map[string]interface{}{
		"targetServices": []string{"gateway"},
		"hotReload":      false,
	})
	req := httptest.NewRequest(http.MethodPost, "/x", bytes.NewReader(reqBody))
	req = mux.SetURLVars(req, map[string]string{"domain": "gw2deployfail.example"})
	w := httptest.NewRecorder()

	h.DeployCertificate(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500 on deploy exec failure, got %d: %s", w.Code, w.Body.String())
	}
}

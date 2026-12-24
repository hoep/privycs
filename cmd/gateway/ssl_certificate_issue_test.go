package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
	"github.com/gorilla/mux"
)

// fakeCertHost plays a server with certbot and nginx: root files live in a map
// of backing files, every other command is recorded and answered by answer.
type fakeCertHost struct {
	files map[string]string // real path -> backing file
	ran   []string
	fail  string            // a command containing this fails
	out   map[string]string // a command containing the key prints the value
}

func newFakeCertHost(t *testing.T, files map[string]string) *fakeCertHost {
	t.Helper()
	t.Setenv("PRIVYCS_CERTBOT_CONFIG_DIR", "/etc/letsencrypt")
	t.Setenv("PRIVYCS_CERTBOT_LIVE_DIR", "/etc/letsencrypt/live")
	t.Setenv("PRIVYCS_CLOUDFLARE_INI", filepath.Join(t.TempDir(), "cloudflare.ini"))
	f := &fakeCertHost{files: map[string]string{}, out: map[string]string{}}
	dir := t.TempDir()
	for path, content := range files {
		b := filepath.Join(dir, strings.ReplaceAll(path, "/", "_"))
		if err := os.WriteFile(b, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
		f.files[path] = b
	}
	webAccessRootIOAllowed = true
	t.Cleanup(func() { webAccessRootIOAllowed = false })
	gw2wnSwapExec(t, func(name string, args []string) *exec.Cmd {
		line := strings.Join(append([]string{name}, args...), " ")
		if name == "sudo" && len(args) >= 2 {
			b, known := f.files[args[len(args)-1]]
			switch args[0] {
			case "cat":
				if known {
					return exec.Command("cat", b)
				}
				return exec.Command("false")
			case "test":
				if known {
					return exec.Command("true")
				}
				return exec.Command("false")
			case "tee":
				if !known {
					t.Errorf("unexpected write to %s", args[1])
					return exec.Command("false")
				}
				return exec.Command("sh", "-c", `cat > "$0"`, b)
			}
		}
		f.ran = append(f.ran, line)
		if f.fail != "" && strings.Contains(line, f.fail) {
			return exec.Command("false")
		}
		for key, text := range f.out {
			if strings.Contains(line, key) {
				return exec.Command("printf", "%s", text)
			}
		}
		return exec.Command("true")
	})
	return f
}

func (f *fakeCertHost) did(part string) bool {
	return strings.Contains(strings.Join(f.ran, "\n"), part)
}

func sslIssueHandler(t *testing.T) (*SSLAPIHandler, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	mock.MatchExpectationsInOrder(false)
	return &SSLAPIHandler{gateway: &Gateway{}, getDB: func() *sql.DB { return db }}, mock
}

func sslCall(t *testing.T, handler http.HandlerFunc, body string) (int, map[string]interface{}) {
	t.Helper()
	req := mux.SetURLVars(httptest.NewRequest(http.MethodPost, "/x", strings.NewReader(body)),
		map[string]string{"domain": "example.com"})
	rr := httptest.NewRecorder()
	handler(rr, req)
	out := map[string]interface{}{}
	_ = json.Unmarshal(rr.Body.Bytes(), &out)
	return rr.Code, out
}

const renewalPath = "/etc/letsencrypt/renewal/example.com.conf"

func TestAutoRenewal_SwitchChangesCertbotAndTheStoredValue(t *testing.T) {
	host := newFakeCertHost(t, map[string]string{renewalPath: renewalSample})
	h, mock := sslIssueHandler(t)
	mock.ExpectExec(`UPDATE ssl_configurations SET auto_renewal`).
		WithArgs("example.com", false).WillReturnResult(sqlmock.NewResult(0, 1))

	code, out := sslCall(t, h.ConfigureAutoRenewal, `{"domain":"example.com","enabled":false}`)
	if code != http.StatusOK || out["success"] != true {
		t.Fatalf("%d %v", code, out)
	}
	if renewalAutoRenew(readBacking(t, host.files[renewalPath])) {
		t.Error("certbot still renews the certificate")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Error(err)
	}

	// The status is what certbot does, whatever was stored.
	code, out = sslCall(t, h.GetAutoRenewalStatus, "")
	if code != http.StatusOK || out["enabled"] != false || out["certificate"] != true {
		t.Fatalf("status %d %v", code, out)
	}
}

// RHEL ships the timer switched off: without one nothing renews.
func TestAutoRenewal_EnablesTheTimer(t *testing.T) {
	host := newFakeCertHost(t, map[string]string{renewalPath: renewalSample})
	host.fail = "is-active"
	h, mock := sslIssueHandler(t)
	mock.ExpectExec(`UPDATE ssl_configurations`).WillReturnResult(sqlmock.NewResult(0, 1))
	if code, out := sslCall(t, h.ConfigureAutoRenewal, `{"domain":"example.com","enabled":true}`); code != http.StatusOK {
		t.Fatalf("%d %v", code, out)
	}
	if !host.did("systemctl enable --now certbot.timer") {
		t.Errorf("timer not enabled: %v", host.ran)
	}

	host.fail = "systemctl"
	if code, _ := sslCall(t, h.ConfigureAutoRenewal, `{"domain":"example.com","enabled":true}`); code != http.StatusInternalServerError {
		t.Errorf("no timer available: got %d, want 500", code)
	}
	if code, out := sslCall(t, h.GetAutoRenewalStatus, ""); code != http.StatusOK || out["enabled"] != false {
		t.Errorf("without a timer nothing is renewed: %d %v", code, out)
	}
}

func TestAutoRenewal_WithoutCertificateOrConfiguration(t *testing.T) {
	newFakeCertHost(t, nil)
	h, mock := sslIssueHandler(t)
	mock.ExpectExec(`UPDATE ssl_configurations`).WillReturnResult(sqlmock.NewResult(0, 1))
	code, out := sslCall(t, h.ConfigureAutoRenewal, `{"domain":"example.com","enabled":true}`)
	if code != http.StatusOK || !strings.Contains(out["message"].(string), "when the certificate has been issued") {
		t.Fatalf("%d %v", code, out)
	}
	mock.ExpectExec(`UPDATE ssl_configurations`).WillReturnResult(sqlmock.NewResult(0, 0))
	if code, _ := sslCall(t, h.ConfigureAutoRenewal, `{"domain":"example.com","enabled":true}`); code != http.StatusNotFound {
		t.Errorf("unknown domain: got %d, want 404", code)
	}
	if code, _ := sslCall(t, h.ConfigureAutoRenewal, `{"domain":"../../x","enabled":true}`); code != http.StatusBadRequest {
		t.Errorf("bad domain: got %d, want 400", code)
	}
}

func TestWithoutLegacyRenewalJob(t *testing.T) {
	const tab = "MAILTO=x\n\n# Privycs SSL Auto-Renewal for example.com\n0 2 * * * /opt/p/scripts/ssl/auto-renew.sh example.com\n" +
		"0 2 * * * /opt/p/scripts/ssl/auto-renew.sh example.com.au\n"
	rest, removed := withoutLegacyRenewalJob(tab, "example.com")
	if !removed || rest != "MAILTO=x\n\n0 2 * * * /opt/p/scripts/ssl/auto-renew.sh example.com.au\n" {
		t.Errorf("%v %q", removed, rest)
	}
	if rest, removed := withoutLegacyRenewalJob(tab, "ample.com"); removed || rest != tab {
		t.Errorf("a part of a name must not match: %q", rest)
	}
}

func expectIssueConfig(mock sqlmock.Sqlmock, provider string, wildcard, renew bool) {
	mock.ExpectQuery(`SELECT email, dns_provider`).WithArgs("example.com").WillReturnRows(
		sqlmock.NewRows([]string{"email", "dns_provider", "c", "wildcard", "key_size", "auto_renewal"}).
			AddRow("admin@example.com", provider, `{"apiToken":"tok"}`, wildcard, 4096, renew))
}

const consoleSite = "server {\n    listen 443 ssl;\n    server_name console.example.com;\n" +
	"    ssl_certificate " + placeholderCertPath + ";\n    ssl_certificate_key " + placeholderKeyPath + ";\n}\n"

func TestGenerateCertificate_PutsTheCertificateToUse(t *testing.T) {
	site := filepath.Join(t.TempDir(), "privycs.conf")
	if err := os.WriteFile(site, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	saved := consoleNginxSites
	consoleNginxSites = []string{site}
	t.Cleanup(func() { consoleNginxSites = saved })

	host := newFakeCertHost(t, map[string]string{renewalPath: renewalSample, site: consoleSite})
	live := t.TempDir()
	t.Setenv("PRIVYCS_CERTBOT_LIVE_DIR", live)
	if err := os.MkdirAll(filepath.Join(live, "example.com"), 0o700); err != nil {
		t.Fatal(err)
	}
	cert := generateTestCertificate(t, []string{"example.com", "*.example.com"}, time.Now().Add(-time.Hour), time.Now().AddDate(0, 0, 90))
	writeCertificateToFile(t, cert, filepath.Join(live, "example.com", "cert.pem"))

	h, mock := sslIssueHandler(t)
	expectIssueConfig(mock, "cloudflare", true, false)
	code, out := sslCall(t, h.GenerateCertificate, `{"force":false,"dryRun":false}`)
	if code != http.StatusOK || out["warning"] != nil {
		t.Fatalf("%d %v", code, out)
	}
	if !host.did("certbot certonly") || !host.did("--rsa-key-size 4096") || !host.did("systemctl reload nginx") {
		t.Errorf("commands: %v", host.ran)
	}
	got := readBacking(t, host.files[site])
	if strings.Contains(got, "snakeoil") || !strings.Contains(got, live+"/example.com/fullchain.pem") {
		t.Errorf("console still on the placeholder:\n%s", got)
	}
	if renewalAutoRenew(readBacking(t, host.files[renewalPath])) {
		t.Error("the auto-renewal switch was off")
	}
	if s, _ := out["notAfter"].(string); s == "" {
		t.Error("the real expiry is missing")
	}

	// nginx refuses: the site file must be as before, the answer a warning.
	if err := os.WriteFile(host.files[site], []byte(consoleSite), 0o600); err != nil {
		t.Fatal(err)
	}
	host.fail = "nginx -t"
	expectIssueConfig(mock, "cloudflare", true, true)
	code, out = sslCall(t, h.GenerateCertificate, `{}`)
	if w, _ := out["warning"].(string); code != http.StatusOK || !strings.Contains(w, "nginx rejected") {
		t.Errorf("%d %v", code, out)
	}
	if readBacking(t, host.files[site]) != consoleSite {
		t.Error("the site file was not restored")
	}
}

func TestGenerateCertificate_DryRunNotDueAndFailure(t *testing.T) {
	host := newFakeCertHost(t, map[string]string{renewalPath: renewalSample})
	saved := consoleNginxSites
	consoleNginxSites = nil
	t.Cleanup(func() { consoleNginxSites = saved })
	h, mock := sslIssueHandler(t)

	expectIssueConfig(mock, "cloudflare", false, true)
	code, out := sslCall(t, h.GenerateCertificate, `{"dryRun":true}`)
	if code != http.StatusOK || !host.did("--dry-run") || host.did("*.example.com") || host.did("reload nginx") {
		t.Errorf("dry run: %d %v %v", code, out, host.ran)
	}

	host.out["certbot"] = "Certificate not yet due for renewal; no action taken."
	expectIssueConfig(mock, "cloudflare", true, true)
	if code, out = sslCall(t, h.GenerateCertificate, `{}`); code != http.StatusOK || out["type"] != "info" {
		t.Errorf("not due: %d %v", code, out)
	}

	host.fail = "certbot"
	expectIssueConfig(mock, "cloudflare", true, true)
	if code, out = sslCall(t, h.GenerateCertificate, `{}`); code != http.StatusInternalServerError || out["success"] != false {
		t.Errorf("failure: %d %v", code, out)
	}

	expectIssueConfig(mock, "route53", true, true)
	if code, out = sslCall(t, h.GenerateCertificate, `{}`); code != http.StatusBadRequest {
		t.Errorf("route53: %d %v", code, out)
	}
}

func TestCloudflareTest_NeedsTheZone(t *testing.T) {
	zones := map[string]bool{"example.com": true}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasSuffix(r.URL.Path, "/tokens/verify"):
			_, _ = w.Write([]byte(`{"success":true,"result":{"id":"1","status":"active"}}`))
		case strings.HasSuffix(r.URL.Path, "/zones"):
			if name := r.URL.Query().Get("name"); zones[name] {
				_, _ = w.Write([]byte(`{"success":true,"result":[{"name":"` + name + `"}]}`))
				return
			}
			_, _ = w.Write([]byte(`{"success":true,"result":[]}`))
		default:
			_, _ = w.Write([]byte(`{"success":true,"result":{"email":"x@example.com"}}`))
		}
	}))
	defer srv.Close()
	saved := cloudflareAPIBase
	cloudflareAPIBase = srv.URL
	t.Cleanup(func() { cloudflareAPIBase = saved })

	h := &SSLAPIHandler{}
	creds := json.RawMessage(`{"apiToken":"tok"}`)
	if ok, msg := h.testCloudflareConfig(context.Background(), "*.vpn.example.com", creds); !ok || !strings.Contains(msg, "Zone: example.com") {
		t.Errorf("%v %s", ok, msg)
	}
	if ok, msg := h.testCloudflareConfig(context.Background(), "vpn.example.org", creds); ok || !strings.Contains(msg, "no access") {
		t.Errorf("a token without the zone passed: %s", msg)
	}
}

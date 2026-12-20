package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hoep/privycs/internal/gateway/repository"
)

func TestValidateWebAccessBaseDomain(t *testing.T) {
	for _, ok := range []string{"example.com", "zerotrust.privycs.com", "a-b.example.org"} {
		if err := validateWebAccessBaseDomain(ok); err != nil {
			t.Errorf("%q rejected: %v", ok, err)
		}
	}
	for _, bad := range []string{"", "localhost", "Example.com", " example.com", "*.example.com",
		"../../../etc/cron.d/x", "example.com/../../x", "example.com\nlocation / {", "example.com;", "exa mple.com"} {
		if err := validateWebAccessBaseDomain(bad); err == nil {
			t.Errorf("%q accepted", bad)
		}
	}
}

// Nothing may run as root for a name that could leave the nginx directory.
func TestNginxHelpers_RejectBadDomainBeforeAnyCommand(t *testing.T) {
	ran := false
	gw2wnSwapExec(t, func(string, []string) *exec.Cmd { ran = true; return exec.Command("true") })
	if err := removeNginxWebAccessConfig("../../../etc/x"); err == nil {
		t.Error("remove accepted a traversal name")
	}
	if err := generateNginxWebAccessConfig("x.com\n}", "/c", "/k"); err == nil {
		t.Error("generate accepted a newline")
	}
	if ran {
		t.Error("a command ran for an invalid domain")
	}
}

const renewalSample = `# renew_before_expiry = 30 days
version = 4.0.0
cert = /etc/letsencrypt/live/example.com/cert.pem

# Options used in the renewal process
[renewalparams]
account = abc
authenticator = dns-cloudflare
server = https://acme-v02.api.letsencrypt.org/directory
`

func TestRenewalAutoRenewEdit(t *testing.T) {
	if !renewalAutoRenew(renewalSample) {
		t.Fatal("no autorenew key = renewed")
	}
	off, err := withRenewalAutoRenew(renewalSample, false)
	if err != nil {
		t.Fatal(err)
	}
	if renewalAutoRenew(off) || strings.Count(off, "autorenew") != 1 {
		t.Fatalf("off not applied once:\n%s", off)
	}
	offAgain, _ := withRenewalAutoRenew(off, false)
	if offAgain != off {
		t.Error("switching off twice changed the file")
	}
	on, _ := withRenewalAutoRenew(off, true)
	if !renewalAutoRenew(on) || strings.Contains(on, "autorenew") || on != renewalSample {
		t.Fatalf("on must restore the original:\n%s", on)
	}
	// A key outside [renewalparams] is not certbot's switch.
	if !renewalAutoRenew("autorenew = False\n[renewalparams]\naccount = x\n") {
		t.Error("autorenew outside [renewalparams] must not count")
	}
	if _, err := withRenewalAutoRenew("version = 1\n", false); err == nil {
		t.Error("a file without [renewalparams] must be refused")
	}
}

func TestLineageOf(t *testing.T) {
	t.Setenv("PRIVYCS_CERTBOT_LIVE_DIR", "/etc/letsencrypt/live")
	if l, err := lineageOf("/etc/letsencrypt/live/zerotrust.privycs.com/fullchain.pem"); err != nil || l != "zerotrust.privycs.com" {
		t.Errorf("got %q %v", l, err)
	}
	for _, bad := range []string{"/tmp/x/fullchain.pem", "/etc/letsencrypt/live/../x/fullchain.pem", "/etc/letsencrypt/live/a b/fullchain.pem"} {
		if _, err := lineageOf(bad); err == nil {
			t.Errorf("%q accepted", bad)
		}
	}
}

func TestRootIO_RefusedUnderTestWithoutStub(t *testing.T) {
	if _, err := rootReadFile("/etc/letsencrypt/renewal/x.conf"); err == nil {
		t.Fatal("must refuse under go test")
	}
}

// fakeRootFS stands in for "sudo cat" / "sudo tee" on one root file: both
// work on a backing file in a temp dir, whose path is returned.
func fakeRootFS(t *testing.T, path, content string) string {
	t.Helper()
	backing := filepath.Join(t.TempDir(), "root-file")
	if err := os.WriteFile(backing, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	webAccessRootIOAllowed = true
	t.Cleanup(func() { webAccessRootIOAllowed = false })
	gw2wnSwapExec(t, func(name string, args []string) *exec.Cmd {
		if name != "sudo" || len(args) != 2 {
			t.Errorf("unexpected command %s %v", name, args)
			return exec.Command("false")
		}
		if args[1] != path {
			// Reading another root file (the certificate) may fail here;
			// writing one must never happen.
			if args[0] != "cat" {
				t.Errorf("unexpected write to %s", args[1])
			}
			return exec.Command("false")
		}
		switch args[0] {
		case "cat":
			return exec.Command("cat", backing)
		case "tee":
			return exec.Command("sh", "-c", `cat > "$0"`, backing)
		}
		t.Errorf("unexpected sudo %v", args)
		return exec.Command("false")
	})
	return backing
}

func readBacking(t *testing.T, p string) string {
	t.Helper()
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestSetLineageAutoRenew_ThroughSudo(t *testing.T) {
	t.Setenv("PRIVYCS_CERTBOT_CONFIG_DIR", "/etc/letsencrypt")
	path := "/etc/letsencrypt/renewal/example.com.conf"
	backing := fakeRootFS(t, path, renewalSample)

	if err := setLineageAutoRenew("example.com", false); err != nil {
		t.Fatal(err)
	}
	if got := readBacking(t, backing); renewalAutoRenew(got) {
		t.Fatalf("renewal not switched off:\n%s", got)
	}
	if err := setLineageAutoRenew("example.com", true); err != nil {
		t.Fatal(err)
	}
	if got := readBacking(t, backing); got != renewalSample {
		t.Fatalf("switching on must restore the file:\n%s", got)
	}
}

func TestWebAcc_UpdateDomain_AutoRenewChangesCertbot(t *testing.T) {
	t.Setenv("PRIVYCS_CERTBOT_CONFIG_DIR", "/etc/letsencrypt")
	t.Setenv("PRIVYCS_CERTBOT_LIVE_DIR", "/etc/letsencrypt/live")
	path := "/etc/letsencrypt/renewal/y.com.conf"
	backing := fakeRootFS(t, path, renewalSample)

	h := newWebAccHandler(&waCovStore{getDom: &repository.WebAccessDomain{
		ID: 6, BaseDomain: "y.com", AutoRenew: true,
		WildcardCertPath: "/etc/letsencrypt/live/y.com/fullchain.pem",
	}})
	rr := httptest.NewRecorder()
	h.HandleUpdateDomain(rr, waCovReq(http.MethodPut, `{"base_domain":"y.com","auto_renew":false}`, map[string]string{"id": "6"}))
	if rr.Code != http.StatusOK {
		t.Fatalf("status %d: %s", rr.Code, rr.Body.String())
	}
	if renewalAutoRenew(readBacking(t, backing)) {
		t.Error("switching auto renew off did not reach certbot's renewal configuration")
	}
}

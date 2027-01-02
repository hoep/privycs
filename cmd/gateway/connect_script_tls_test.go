package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// fakeConnectBinary stands in for privycs-connect: it reports an old version
// and writes the arguments of an enroll next to itself.
const fakeConnectBinary = `#!/bin/sh
case "$1" in
  --version|version) echo "Privycs Connect 0.0.1" ;;
  service) exit 1 ;;
  *) echo "$*" > "$(dirname "$0")/enroll-args" ;;
esac
`

// connectScriptGateway serves what the connect scripts fetch, over TLS with a
// certificate no system trusts. checksum is the one the version check reports.
func connectScriptGateway(t *testing.T, checksum string) *httptest.Server {
	t.Helper()
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/api/v1/connect/version-check":
			_ = json.NewEncoder(w).Encode(map[string]string{"gateway_version": "9.9.9.9", "checksum": checksum})
		case strings.HasPrefix(r.URL.Path, "/api/v1/connect/download/"):
			_, _ = w.Write([]byte(fakeConnectBinary))
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)
	return srv
}

func goodConnectChecksum() string {
	sum := sha256.Sum256([]byte(fakeConnectBinary))
	return "sha256:" + hex.EncodeToString(sum[:])
}

type connectScriptRun struct {
	out string
	err error
	dir string // stands in for / in the paths the scripts write to
}

func (r connectScriptRun) installed() bool {
	_, err := os.Stat(filepath.Join(r.dir, "bin", "privycs-connect"))
	return err == nil
}

// runConnectScript runs a connect script with every path it writes to moved
// into a temporary directory. The commands that would change the host (or ask
// for root) are replaced. tool is the download program the script finds;
// trusted makes the gateway's certificate a known one.
func runConnectScript(t *testing.T, script string, srv *httptest.Server, tool string, trusted bool, args ...string) connectScriptRun {
	t.Helper()
	bash, err := exec.LookPath("bash")
	if err != nil {
		t.Skip("bash not available")
	}
	dir := t.TempDir()
	cmds := filepath.Join(dir, "cmds")
	for _, d := range []string{cmds, filepath.Join(dir, "bin")} {
		if err := os.MkdirAll(d, 0o750); err != nil {
			t.Fatal(err)
		}
	}
	for name, body := range map[string]string{
		"id": "echo 0", "wg": "exit 0", "resolvconf": "exit 0", "systemctl": "exit 1",
	} {
		if err := os.WriteFile(filepath.Join(cmds, name), []byte("#!/bin/sh\n"+body+"\n"), 0o700); err != nil { // #nosec G306 -- test helper must be executable
			t.Fatal(err)
		}
	}
	for _, name := range []string{tool, "uname", "tr", "mktemp", "rm", "mkdir", "chmod", "mv", "cp", "head", "cut",
		"grep", "sed", "sha256sum", "dirname", "cat", "printf", "sh"} {
		path, err := exec.LookPath(name)
		if err != nil {
			if name == tool {
				t.Skipf("%s not available", tool)
			}
			continue
		}
		if err := os.Symlink(path, filepath.Join(cmds, name)); err != nil {
			t.Fatal(err)
		}
	}
	for _, p := range []string{"/usr/local/bin", "/usr/local/share", "/etc/privycs"} {
		script = strings.ReplaceAll(script, p, filepath.Join(dir, filepath.Base(p)))
	}

	cmd := exec.Command(bash, append([]string{"-s", "--"}, args...)...) // #nosec G204 -- fixed shell, test input
	cmd.Stdin = strings.NewReader(script)
	cmd.Env = []string{"PATH=" + cmds, "HOME=" + dir, "TMPDIR=" + dir}
	if trusted {
		ca := filepath.Join(dir, "ca.pem")
		block := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: srv.Certificate().Raw})
		if err := os.WriteFile(ca, block, 0o600); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, ".wgetrc"), []byte("ca_certificate="+ca+"\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		cmd.Env = append(cmd.Env, "CURL_CA_BUNDLE="+ca)
	}
	out, err := cmd.CombinedOutput()
	return connectScriptRun{out: string(out), err: err, dir: dir}
}

func connectUpdaterFor(t *testing.T, srv *httptest.Server, tool string, trusted bool, args ...string) connectScriptRun {
	t.Helper()
	script, err := os.ReadFile("update-connect.sh")
	if err != nil {
		t.Fatal(err)
	}
	// The updater replaces an installed client: put one where it looks.
	prepared := strings.Replace(string(script), "set -eu\n",
		"set -eu\nprintf '#!/bin/sh\\necho 0.0.1\\n' > /usr/local/bin/privycs-connect; chmod 700 /usr/local/bin/privycs-connect\n", 1)
	return runConnectScript(t, prepared, srv, tool, trusted, append([]string{"--gateway", srv.URL}, args...)...)
}

// The updater refuses a gateway whose certificate cannot be verified and names
// the way out; --insecure is that way, a trusted certificate needs nothing.
func TestConnectUpdateScript_VerifiesCertificate(t *testing.T) {
	srv := connectScriptGateway(t, goodConnectChecksum())
	for _, tool := range []string{"curl", "wget"} {
		t.Run(tool, func(t *testing.T) {
			run := connectUpdaterFor(t, srv, tool, false, "--check")
			if run.err == nil {
				t.Fatalf("an unverifiable certificate was accepted:\n%s", run.out)
			}
			if !strings.Contains(run.out, "certificate") || !strings.Contains(run.out, "--insecure") {
				t.Errorf("the message does not name the cause and the way out:\n%s", run.out)
			}
			if run := connectUpdaterFor(t, srv, tool, false, "--check", "--insecure"); run.err != nil || !strings.Contains(run.out, "Update available") {
				t.Errorf("--insecure: %v\n%s", run.err, run.out)
			}
			if run := connectUpdaterFor(t, srv, tool, true, "--check"); run.err != nil || !strings.Contains(run.out, "Update available") {
				t.Errorf("trusted certificate: %v\n%s", run.err, run.out)
			}
		})
	}
}

// Like `privycs-connect update`, the script installs nothing it cannot check.
func TestConnectUpdateScript_Checksum(t *testing.T) {
	if run := connectUpdaterFor(t, connectScriptGateway(t, goodConnectChecksum()), "curl", true); run.err != nil || !strings.Contains(run.out, "Checksum verified") {
		t.Errorf("good checksum: %v\n%s", run.err, run.out)
	}
	for name, sum := range map[string]string{"wrong": "sha256:" + strings.Repeat("0", 64), "missing": ""} {
		if run := connectUpdaterFor(t, connectScriptGateway(t, sum), "curl", true); run.err == nil || strings.Contains(run.out, "Installed v") {
			t.Errorf("%s checksum was installed:\n%s", name, run.out)
		}
	}
}

func TestConnectInstallScript_VerifiesCertificate(t *testing.T) {
	srv := connectScriptGateway(t, goodConnectChecksum())
	script := generateConnectInstallScript(srv.URL)
	for _, tool := range []string{"curl", "wget"} {
		t.Run(tool, func(t *testing.T) {
			run := runConnectScript(t, script, srv, tool, false, "token-1")
			if run.err == nil || run.installed() {
				t.Fatalf("installed from a gateway whose certificate cannot be verified:\n%s", run.out)
			}
			if !strings.Contains(run.out, "certificate") || !strings.Contains(run.out, "--insecure") {
				t.Errorf("the message does not name the cause and the way out:\n%s", run.out)
			}
			if run := runConnectScript(t, script, srv, tool, true); run.err != nil || !run.installed() {
				t.Errorf("trusted certificate: %v\n%s", run.err, run.out)
			}
		})
	}
}

// --insecure works before and after the token and reaches the enrollment,
// which checks the certificate as well.
func TestConnectInstallScript_InsecureReachesEnroll(t *testing.T) {
	srv := connectScriptGateway(t, goodConnectChecksum())
	script := generateConnectInstallScript(srv.URL)
	for _, args := range [][]string{{"--insecure", "token-1"}, {"token-1", "--insecure"}} {
		run := runConnectScript(t, script, srv, "curl", false, args...)
		if run.err != nil {
			t.Fatalf("%v: %v\n%s", args, run.err, run.out)
		}
		got, _ := os.ReadFile(filepath.Join(run.dir, "bin", "enroll-args"))
		if want := "--insecure enroll " + srv.URL + " token-1"; strings.TrimSpace(string(got)) != want {
			t.Errorf("%v: enroll got %q, want %q", args, got, want)
		}
	}
	run := runConnectScript(t, script, srv, "curl", true, "token-1")
	got, _ := os.ReadFile(filepath.Join(run.dir, "bin", "enroll-args"))
	if want := "enroll " + srv.URL + " token-1"; strings.TrimSpace(string(got)) != want {
		t.Errorf("without the option: enroll got %q, want %q", got, want)
	}
}

func TestConnectInstallScript_Checksum(t *testing.T) {
	for name, sum := range map[string]string{"wrong": "sha256:" + strings.Repeat("0", 64), "missing": ""} {
		srv := connectScriptGateway(t, sum)
		run := runConnectScript(t, generateConnectInstallScript(srv.URL), srv, "curl", true)
		if run.err == nil || run.installed() {
			t.Errorf("%s checksum was installed:\n%s", name, run.out)
		}
	}
}

package main

// Coverage tests for web_access_nginx.go and web_pki_nginx.go targeting the
// execCommand seam (nginx -t / systemctl reload / sudo tee / sudo ln / sudo
// mkdir / sudo chmod). execCommand is process-global (exec_helper.go), so
// none of these tests call t.Parallel(); every swap is restored via
// t.Cleanup so the global state never leaks across tests.
//
// generateNginxWebAccessConfig / removeNginxWebAccessConfig exclusively
// shell out via execCommand (no direct os.WriteFile/os.MkdirAll), so they
// are fully safe to exercise end-to-end against real-looking paths: the
// mocked execCommand never actually invokes tee/ln/nginx/systemctl.
//
// mkdirWithSudo / writeFileWithSudo attempt a real os.MkdirAll/os.WriteFile
// FIRST, falling back to the (mocked) sudo exec only on failure. Those are
// exercised here against t.TempDir() paths only, so the "happy path, no
// sudo needed" branch never touches anything outside the test's temp dir.
//
// DeployWebPKINginx's own exec calls (ln -sf / nginx -t / systemctl reload)
// write to real, non-overridable system paths (nginxSitesAvail is a const)
// once past the "no suffixes configured" short-circuit, so this file only
// exercises DeployWebPKINginx's cheap DB-error early-return branches --
// never the point where it would touch /etc/nginx for real.
//
// Unique prefix: Gw2WebNginx

import (
	"context"
	"database/sql"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
	"github.com/hoep/privycs/pkg/testutil"
)

// ---------------------------------------------------------------------------
// exec mocking helpers
// ---------------------------------------------------------------------------

// gw2wnSwapExec installs handler as the package-level execCommand var and
// restores the original on test cleanup.
func gw2wnSwapExec(t *testing.T, handler func(name string, args []string) *exec.Cmd) {
	t.Helper()
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = func(name string, arg ...string) *exec.Cmd { return handler(name, arg) }
}

// gw2wnOK always succeeds regardless of args.
func gw2wnOK(string, []string) *exec.Cmd { return exec.Command("true") }

// gw2wnFail always fails regardless of args.
func gw2wnFail(string, []string) *exec.Cmd { return exec.Command("false") }

// gw2wnFailOnArg0 fails whenever the first argument equals target, and
// succeeds for every other invocation. Used to make exactly one sub-step of
// a multi-exec function (e.g. "nginx" for "nginx -t") fail in isolation.
func gw2wnFailOnArg0(target string) func(string, []string) *exec.Cmd {
	return func(_ string, args []string) *exec.Cmd {
		if len(args) > 0 && args[0] == target {
			return exec.Command("false")
		}
		return exec.Command("true")
	}
}

// ---------------------------------------------------------------------------
// generateNginxWebAccessConfig
// ---------------------------------------------------------------------------

func TestGw2WebNginxGenerateConfig_AllStepsSucceed(t *testing.T) {
	gw2wnSwapExec(t, gw2wnOK)

	err := generateNginxWebAccessConfig("example.test", "/certs/fullchain.pem", "/certs/privkey.pem")
	if err != nil {
		t.Fatalf("expected nil error when every exec step succeeds, got: %v", err)
	}
}

func TestGw2WebNginxGenerateConfig_WriteConfigFails(t *testing.T) {
	// "tee" is the first sub-step (writing the sites-available file).
	gw2wnSwapExec(t, gw2wnFailOnArg0("tee"))

	err := generateNginxWebAccessConfig("example.test", "/certs/fullchain.pem", "/certs/privkey.pem")
	if err == nil {
		t.Fatal("expected an error when writing the nginx config fails")
	}
}

func TestGw2WebNginxGenerateConfig_SymlinkFails(t *testing.T) {
	// "ln" is the symlink creation step; "rm" (cleanup before it) still
	// succeeds so the failure is isolated to the symlink step itself.
	gw2wnSwapExec(t, gw2wnFailOnArg0("ln"))

	err := generateNginxWebAccessConfig("example.test", "/certs/fullchain.pem", "/certs/privkey.pem")
	if err == nil {
		t.Fatal("expected an error when creating the sites-enabled symlink fails")
	}
}

func TestGw2WebNginxGenerateConfig_NginxTestFails(t *testing.T) {
	// "nginx -t" fails -> the function must clean up the symlink (an rm
	// call, which succeeds) and return an error.
	gw2wnSwapExec(t, gw2wnFailOnArg0("nginx"))

	err := generateNginxWebAccessConfig("example.test", "/certs/fullchain.pem", "/certs/privkey.pem")
	if err == nil {
		t.Fatal("expected an error when `nginx -t` fails")
	}
}

// CONTRACT PIN: a reload failure is logged as a warning only -- it does NOT
// fail the overall operation (the config is already valid and active via
// the symlink; only the running nginx process wasn't told to pick it up).
func TestGw2WebNginxGenerateConfig_ReloadFailsIsNonFatal(t *testing.T) {
	gw2wnSwapExec(t, gw2wnFailOnArg0("systemctl"))

	err := generateNginxWebAccessConfig("example.test", "/certs/fullchain.pem", "/certs/privkey.pem")
	if err != nil {
		t.Fatalf("expected nil error when only the reload step fails, got: %v", err)
	}
}

// ---------------------------------------------------------------------------
// removeNginxWebAccessConfig
// ---------------------------------------------------------------------------

func TestGw2WebNginxRemoveConfig_Success(t *testing.T) {
	gw2wnSwapExec(t, gw2wnOK)

	if err := removeNginxWebAccessConfig("example.test"); err != nil {
		t.Fatalf("expected nil error, got: %v", err)
	}
}

// CONTRACT PIN: same as the generate path -- reload failure is a warning,
// not a returned error, since the files were already removed successfully.
func TestGw2WebNginxRemoveConfig_ReloadFailsIsNonFatal(t *testing.T) {
	gw2wnSwapExec(t, gw2wnFailOnArg0("systemctl"))

	if err := removeNginxWebAccessConfig("example.test"); err != nil {
		t.Fatalf("expected nil error when only reload fails, got: %v", err)
	}
}

func TestGw2WebNginxRemoveConfig_RmFailuresAreIgnored(t *testing.T) {
	// removeNginxWebAccessConfig discards the `rm -f` errors entirely
	// (best-effort cleanup); only the reload's error/output is inspected.
	gw2wnSwapExec(t, gw2wnFailOnArg0("rm"))

	if err := removeNginxWebAccessConfig("example.test"); err != nil {
		t.Fatalf("expected nil error even when rm steps fail, got: %v", err)
	}
}

// ---------------------------------------------------------------------------
// mkdirWithSudo
// ---------------------------------------------------------------------------

func TestGw2WebNginxMkdirWithSudo_DirectSucceeds(t *testing.T) {
	// No exec mock installed at all: if mkdirWithSudo's direct os.MkdirAll
	// branch were broken it would try to invoke the real "sudo" binary and
	// this test would hang/fail in CI, so this also pins that the sudo
	// fallback is never reached when MkdirAll succeeds outright.
	dir := filepath.Join(t.TempDir(), "sub", "nested")

	if err := mkdirWithSudo(dir); err != nil {
		t.Fatalf("expected nil error for a normal writable path, got: %v", err)
	}
	if info, statErr := os.Stat(dir); statErr != nil || !info.IsDir() {
		t.Fatalf("expected directory to exist after mkdirWithSudo, stat err=%v", statErr)
	}
}

func TestGw2WebNginxMkdirWithSudo_FallsBackToSudoOnFailure_Success(t *testing.T) {
	// Force the direct os.MkdirAll to fail deterministically: create a
	// regular file and then ask mkdirWithSudo to create a directory
	// "underneath" it, which always fails with ENOTDIR.
	blocker := filepath.Join(t.TempDir(), "blocker-file")
	if err := os.WriteFile(blocker, []byte("x"), 0o600); err != nil {
		t.Fatalf("failed to create blocker file: %v", err)
	}
	target := filepath.Join(blocker, "child")

	gw2wnSwapExec(t, gw2wnOK)

	if err := mkdirWithSudo(target); err != nil {
		t.Fatalf("expected nil error when the sudo mkdir fallback succeeds, got: %v", err)
	}
}

func TestGw2WebNginxMkdirWithSudo_FallsBackToSudoOnFailure_Failure(t *testing.T) {
	blocker := filepath.Join(t.TempDir(), "blocker-file")
	if err := os.WriteFile(blocker, []byte("x"), 0o600); err != nil {
		t.Fatalf("failed to create blocker file: %v", err)
	}
	target := filepath.Join(blocker, "child")

	gw2wnSwapExec(t, gw2wnFail)

	if err := mkdirWithSudo(target); err == nil {
		t.Fatal("expected an error when both direct MkdirAll and the sudo fallback fail")
	}
}

// ---------------------------------------------------------------------------
// writeFileWithSudo
// ---------------------------------------------------------------------------

func TestGw2WebNginxWriteFileWithSudo_DirectSucceeds(t *testing.T) {
	path := filepath.Join(t.TempDir(), "file.conf")

	if err := writeFileWithSudo(path, "hello", 0o644); err != nil {
		t.Fatalf("expected nil error for a normal writable path, got: %v", err)
	}
	data, readErr := os.ReadFile(path)
	if readErr != nil || string(data) != "hello" {
		t.Fatalf("expected file content %q, got %q (err=%v)", "hello", string(data), readErr)
	}
}

func TestGw2WebNginxWriteFileWithSudo_FallsBackToSudoOnFailure_Success(t *testing.T) {
	// Force the direct os.WriteFile to fail: the parent directory does not
	// exist, so the plain os.WriteFile call errors with ENOENT and the
	// function falls back to the (mocked) `sudo tee` + `sudo chmod` path.
	target := filepath.Join(t.TempDir(), "does-not-exist", "file.conf")

	gw2wnSwapExec(t, gw2wnOK)

	if err := writeFileWithSudo(target, "hello", 0o644); err != nil {
		t.Fatalf("expected nil error when the sudo tee fallback succeeds, got: %v", err)
	}
}

func TestGw2WebNginxWriteFileWithSudo_FallsBackToSudoOnFailure_TeeFails(t *testing.T) {
	target := filepath.Join(t.TempDir(), "does-not-exist", "file.conf")

	// "tee" fails; "chmod" (best-effort, error discarded) would succeed if
	// reached, but tee failing must short-circuit with a wrapped error.
	gw2wnSwapExec(t, gw2wnFailOnArg0("tee"))

	err := writeFileWithSudo(target, "hello", 0o644)
	if err == nil {
		t.Fatal("expected an error when the sudo tee fallback fails")
	}
}

func TestGw2WebNginxWriteFileWithSudo_ChmodFailureIsIgnored(t *testing.T) {
	// CONTRACT PIN: chmod is applied "best effort" -- its error is silently
	// discarded, so the overall call still succeeds even if chmod fails.
	target := filepath.Join(t.TempDir(), "does-not-exist", "file.conf")

	gw2wnSwapExec(t, gw2wnFailOnArg0("chmod"))

	if err := writeFileWithSudo(target, "hello", 0o644); err != nil {
		t.Fatalf("expected nil error even when the chmod fallback fails, got: %v", err)
	}
}

// ---------------------------------------------------------------------------
// DeployWebPKINginx -- cheap DB-error early-return branches only.
//
// DeployWebPKINginx writes its final Nginx config to a real, non-overridable
// system path (nginxSitesAvail/nginxConfigName are consts) once suffixCerts
// is non-empty, so these tests deliberately stop short of that point and
// only cover the early DB-driven return paths, never reaching the
// ln -sf / nginx -t / systemctl reload exec calls inside it.
// ---------------------------------------------------------------------------

func TestGw2WebNginxDeployWebPKINginx_WebCAQueryError(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectQuery(`FROM web_pki_ca`).WillReturnError(sql.ErrConnDone)

	err := DeployWebPKINginx(context.Background(), db)
	if err == nil {
		t.Fatal("expected an error when the Web CA query fails")
	}
}

func TestGw2WebNginxDeployWebPKINginx_DNSSettingsQueryError(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	now := time.Now()
	mock.ExpectQuery(`FROM web_pki_ca`).WillReturnRows(
		sqlmock.NewRows([]string{
			"id", "common_name", "ca_cert_pem", "ca_key_pem", "key_type",
			"serial_counter", "created_at", "expires_at", "fingerprint_sha256",
		}).AddRow(1, "Privycs Web CA", "CERTPEM", "KEYPEM", "ecdsa", int64(1),
			now, now, "AA:BB"),
	)
	mock.ExpectQuery(`FROM global_dns_settings`).WillReturnError(sql.ErrConnDone)

	err := DeployWebPKINginx(context.Background(), db)
	if err == nil {
		t.Fatal("expected an error when the global DNS settings query fails")
	}
}

// The generated server block must only use variables nginx defines itself.
// $connection_upgrade needs a map in the http block that a standard install
// does not have; with it nginx -t rejected the file and Web Access never came
// up on a fresh server.
func TestGw2WebNginxGenerateConfig_UsesNoUndefinedVariables(t *testing.T) {
	captured := filepath.Join(t.TempDir(), "conf")
	gw2wnSwapExec(t, func(_ string, args []string) *exec.Cmd {
		if len(args) > 0 && args[0] == "tee" {
			return exec.Command("sh", "-c", `cat > "$1"`, "sh", captured)
		}
		return exec.Command("true")
	})
	if err := generateNginxWebAccessConfig("example.test", "/certs/fullchain.pem", "/certs/privkey.pem"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	raw, err := os.ReadFile(captured)
	if err != nil {
		t.Fatalf("config was not written via tee: %v", err)
	}
	conf := string(raw)
	if strings.Contains(conf, "$connection_upgrade") {
		t.Fatal("config uses $connection_upgrade, which a standard nginx install does not define")
	}
	if !strings.Contains(conf, "proxy_set_header Connection $http_connection;") ||
		!strings.Contains(conf, "server_name *.example.test;") {
		t.Fatalf("unexpected config:\n%s", conf)
	}
}

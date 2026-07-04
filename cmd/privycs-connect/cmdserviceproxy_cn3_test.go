package main

import (
	"bytes"
	"io"
	"os"
	"os/exec"
	"strings"
	"testing"
)

// cn3CaptureStderr captures os.Stderr for the duration of fn. It MUST be the OUTER
// wrapper around cn3RunExpectExit: fn then returns normally (the osExit panic is
// recovered inside cn3RunExpectExit), so this helper's cleanup (Close + Copy) runs
// and the captured text is returned. (The reverse nesting loses the output because
// the panic escapes before the copy.)
func cn3CaptureStderr(t *testing.T, fn func()) string {
	t.Helper()
	orig := os.Stderr
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("pipe: %v", err)
	}
	os.Stderr = w
	defer func() { os.Stderr = orig }()
	fn()
	_ = w.Close()
	var buf bytes.Buffer
	_, _ = io.Copy(&buf, r)
	return buf.String()
}

func cn3MockExec(t *testing.T, argv ...string) {
	t.Helper()
	old := execCommand
	t.Cleanup(func() { execCommand = old })
	execCommand = func(name string, args ...string) *exec.Cmd { return exec.Command(argv[0], argv[1:]...) }
}

func TestCN3CmdServiceNoArgs(t *testing.T) {
	var code int
	out := cn3CaptureStderr(t, func() { code = cn3RunExpectExit(t, func() { cmdService(nil) }) })
	if code != 1 {
		t.Errorf("exit = %d, want 1", code)
	}
	if !strings.Contains(out, "Usage: sudo privycs-connect service") {
		t.Errorf("no usage in stderr: %q", out)
	}
}

func TestCN3CmdServiceUnknownAction(t *testing.T) {
	var code int
	out := cn3CaptureStderr(t, func() { code = cn3RunExpectExit(t, func() { cmdService([]string{"bogus"}) }) })
	if code != 1 {
		t.Errorf("exit = %d, want 1", code)
	}
	if !strings.Contains(out, "Unknown service action") {
		t.Errorf("no unknown-action msg: %q", out)
	}
}

func TestCN3CmdServiceStatusNoExit(t *testing.T) {
	cn3MockExec(t, "true") // systemctl status -> no-op
	code := cn3RunExpectExit(t, func() { cmdService([]string{"status"}) })
	if code != -1 {
		t.Errorf("status exited with %d, want no exit (-1)", code)
	}
}

func TestCN3CmdServiceInstallNotRootExits(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("running as root; this test relies on the non-root serviceInstall failure")
	}
	cn3MockExec(t, "true")
	code := cn3RunExpectExit(t, func() { cmdService([]string{"install"}) })
	if code != 1 {
		t.Errorf("exit = %d, want 1 (install fails without root)", code)
	}
}

func TestCN3CmdProxyNoArgs(t *testing.T) {
	var code int
	out := cn3CaptureStderr(t, func() { code = cn3RunExpectExit(t, func() { cmdProxy(nil) }) })
	if code != 1 {
		t.Errorf("exit = %d, want 1", code)
	}
	if !strings.Contains(out, "Usage") && !strings.Contains(out, "proxy") {
		t.Errorf("no proxy usage in stderr: %q", out)
	}
}

func TestCN3CmdProxyBadConfigNoAPIExits(t *testing.T) {
	// -config points at a nonexistent file and no enrollment/gateway is reachable,
	// so cmdProxy loads no config -> "No valid configuration loaded" -> exit 1.
	_ = ClearState()
	t.Cleanup(func() { _ = ClearState() })
	code := cn3RunExpectExit(t, func() {
		cmdProxy([]string{"-config", "/nonexistent/privycs.conf"})
	})
	if code != 1 {
		t.Errorf("exit = %d, want 1", code)
	}
}

package main

import (
	"os/exec"
	"strings"
	"sync"
	"testing"
)

// Activation contract for deployOpenVPNPKICommand.
//
// Writing the PKI to disk is NOT the same as putting it into effect: OpenVPN reads
// its key material exactly once, at process start, and never re-reads it. A deploy
// that leaves a RUNNING server on the superseded material reports success for work
// with no effect -- and the resulting failure is deceptive, because every on-disk
// and database check passes while freshly issued client profiles cannot complete
// the tls-auth handshake and stale cached profiles keep working. That is exactly
// how ovnShield3 sat broken: the process was two days older than its own ta.key.
//
// IPSec already honours this contract (ipsecLoadCertCommand runs
// `swanctl --load-creds` and fails loudly); charon reloads credentials live,
// OpenVPN cannot, so here it takes a restart.

type ovpnPkiActRecorder struct {
	mu       sync.Mutex
	restarts []string
}

func (r *ovpnPkiActRecorder) got() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]string(nil), r.restarts...)
}

// ovpnPkiActInstallExec makes `systemctl is-active` report the requested state and
// `systemctl restart` succeed or fail on demand, recording every restart target.
func ovpnPkiActInstallExec(t *testing.T, active, restartFails bool) *ovpnPkiActRecorder {
	t.Helper()
	rec := &ovpnPkiActRecorder{}
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = func(name string, args ...string) *exec.Cmd {
		if name == "systemctl" && len(args) >= 2 {
			switch args[0] {
			case "is-active":
				if active {
					return exec.Command("printf", "active")
				}
				return exec.Command("printf", "inactive")
			case "restart":
				rec.mu.Lock()
				rec.restarts = append(rec.restarts, args[1])
				rec.mu.Unlock()
				if restartFails {
					return exec.Command("sh", "-c", "echo 'Job for openvpn-server failed'; exit 1")
				}
				return exec.Command("true")
			}
		}
		return exec.Command("true")
	}
	return rec
}

func ovpnPkiActArgs() map[string]interface{} {
	return map[string]interface{}{
		"interface_name": "tun0",
		"ca_cert":        "CACERT",
		"server_cert":    "SRVCERT",
		"server_key":     "SRVKEY",
		"dh_params":      "DH",
		"tls_auth_key":   "TA",
		"crl":            "CRLDATA", // supplied -> CRL generation path skipped
	}
}

// THE REGRESSION GUARD. A running server must be restarted, or the material it was
// just handed stays inert and only stale client profiles keep working.
func TestDeployOpenVPNPKIRestartsARunningService(t *testing.T) {
	rec := ovpnPkiActInstallExec(t, true, false)
	uc2OvPkiWsSwapWriteFile(t, nil)

	w := &WebSocketAgent{}
	res := w.deployOpenVPNPKICommand(ovpnPkiActArgs())

	if !res.Success {
		t.Fatalf("expected success, got %+v", res)
	}
	got := rec.got()
	if len(got) != 1 || got[0] != "openvpn-server@tun0" {
		t.Fatalf("PKI was written without activating it: restarts=%v, want [openvpn-server@tun0]", got)
	}
	if m := uc2OvPkiWsResult(t, res); m["restarted"] != true {
		t.Errorf("restarted=%v, want true -- the caller must be able to tell live material from disk-only", m["restarted"])
	}
}

// A stopped service needs no restart: it reads the new material when next started.
// Restarting it here would silently START a service the operator had stopped.
func TestDeployOpenVPNPKIDoesNotRestartAStoppedService(t *testing.T) {
	rec := ovpnPkiActInstallExec(t, false, false)
	uc2OvPkiWsSwapWriteFile(t, nil)

	w := &WebSocketAgent{}
	res := w.deployOpenVPNPKICommand(ovpnPkiActArgs())

	if !res.Success {
		t.Fatalf("expected success, got %+v", res)
	}
	if got := rec.got(); len(got) != 0 {
		t.Fatalf("a stopped service must not be started by a PKI deploy: restarts=%v", got)
	}
	if m := uc2OvPkiWsResult(t, res); m["restarted"] != false {
		t.Errorf("restarted=%v, want false", m["restarted"])
	}
}

// FAIL LOUDLY. If the restart fails the server keeps serving the previous material,
// so reporting success would be a handler reporting success for work it did not do.
func TestDeployOpenVPNPKIFailsLoudlyWhenRestartFails(t *testing.T) {
	ovpnPkiActInstallExec(t, true, true)
	uc2OvPkiWsSwapWriteFile(t, nil)

	w := &WebSocketAgent{}
	res := w.deployOpenVPNPKICommand(ovpnPkiActArgs())

	if res.Success {
		t.Fatal("a failed restart must NOT report success: the new PKI is on disk but inert")
	}
	if !strings.Contains(res.Error, "PREVIOUS key material") {
		t.Errorf("error must say the old material is still live, got %q", res.Error)
	}
}

// The args gate must still bail before any host I/O, so the shared hermetic
// bridge-liveness test stays safe: no is-active probe, no restart, on empty args.
func TestDeployOpenVPNPKIEmptyArgsTouchesNothing(t *testing.T) {
	rec := ovpnPkiActInstallExec(t, true, false)

	w := &WebSocketAgent{}
	res := w.deployOpenVPNPKICommand(map[string]interface{}{})

	if res.Success || !strings.Contains(res.Error, "interface_name is required") {
		t.Fatalf("expected the args gate to reject, got %+v", res)
	}
	if got := rec.got(); len(got) != 0 {
		t.Fatalf("empty args must not reach systemctl: restarts=%v", got)
	}
}

package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"strings"
	"testing"
)

// ----------------------------------------------------------------------------
// Shared exit-capturing helper
// ----------------------------------------------------------------------------

// cn3Exit is the sentinel panic value used by the osExit swap below, so a
// test can recover it and read the code that would have been passed to
// os.Exit without actually terminating the test binary.
type cn3Exit struct{ code int }

// cn3RunExpectExit swaps osExit for a panic-based sentinel, invokes fn, and
// returns the exit code the handler attempted to use. If fn returns normally
// without calling osExit, the returned code is -1.
func cn3RunExpectExit(t *testing.T, fn func()) int {
	t.Helper()
	old := osExit
	t.Cleanup(func() { osExit = old })
	osExit = func(code int) { panic(cn3Exit{code}) }

	got := -1
	func() {
		defer func() {
			if r := recover(); r != nil {
				if e, ok := r.(cn3Exit); ok {
					got = e.code
				} else {
					panic(r)
				}
			}
		}()
		fn()
	}()
	return got
}

// ----------------------------------------------------------------------------
// cmdDaemonStart (daemon_cmd.go)
// ----------------------------------------------------------------------------
// The only branch of cmdDaemonStart that is safe to exercise from a test is
// the "not root" guard -- the root branch calls the blocking RunDaemon()
// accept loop, which must never run inside a test process. This test only
// runs when the test binary is genuinely non-root (true in normal CI/dev
// environments); it skips itself out if ever run as root instead of risking
// the blocking branch.

func TestCN3DaemonStartNotRoot(t *testing.T) {
	if isRoot() {
		t.Skip("running as root: cmdDaemonStart's root branch blocks in RunDaemon, skipping")
	}

	code := cn3RunExpectExit(t, func() {
		cmdDaemonStart(nil)
	})
	if code != 1 {
		t.Fatalf("cmdDaemonStart() exit code = %d, want 1 (not root)", code)
	}
}

// ----------------------------------------------------------------------------
// cmdIPC (daemon_cmd.go)
// ----------------------------------------------------------------------------

func TestCN3CmdIPCNoArgs(t *testing.T) {
	code := cn3RunExpectExit(t, func() {
		cmdIPC(nil)
	})
	if code != 1 {
		t.Fatalf("cmdIPC(nil) exit code = %d, want 1 (usage)", code)
	}
}

func TestCN3CmdIPCDialFails(t *testing.T) {
	// No daemon is listening on unixSocketPath in the test environment, so
	// connectToDaemon() inside cmdIPC must fail and exit(1).
	code := cn3RunExpectExit(t, func() {
		cmdIPC([]string{"status"})
	})
	if code != 1 {
		t.Fatalf("cmdIPC([status]) exit code = %d, want 1 (dial failure)", code)
	}
}

// ----------------------------------------------------------------------------
// connectToDaemon (daemon_cmd.go)
// ----------------------------------------------------------------------------

func TestCN3ConnectToDaemonDialError(t *testing.T) {
	conn, err := connectToDaemon()
	if err == nil {
		if conn != nil {
			_ = conn.Close()
		}
		t.Fatal("expected dial error when no daemon is running")
	}
	if conn != nil {
		t.Errorf("expected nil conn on error, got %v", conn)
	}
}

// ----------------------------------------------------------------------------
// (DaemonState).cmdEnrollV2 (daemon.go)
// ----------------------------------------------------------------------------

func TestCN3DaemonCmdEnrollV2BadJSON(t *testing.T) {
	d := cn1daemNewDaemon()
	resp := d.cmdEnrollV2(context.Background(), json.RawMessage(`not-json`))
	if resp.Success {
		t.Fatal("expected failure for invalid params JSON")
	}
	if resp.Error == "" {
		t.Error("expected non-empty error message")
	}
}

func TestCN3DaemonCmdEnrollV2MissingFields(t *testing.T) {
	d := cn1daemNewDaemon()

	resp := d.cmdEnrollV2(context.Background(), json.RawMessage(`{}`))
	if resp.Success {
		t.Fatal("expected failure when gateway_url and token are both missing")
	}

	resp = d.cmdEnrollV2(context.Background(), json.RawMessage(`{"gateway_url":"https://gw.example.com"}`))
	if resp.Success {
		t.Fatal("expected failure when token is missing")
	}

	resp = d.cmdEnrollV2(context.Background(), json.RawMessage(`{"token":"abc"}`))
	if resp.Success {
		t.Fatal("expected failure when gateway_url is missing")
	}
}

// A refusal is the answer. Only a gateway that does not know the request is
// asked the old way: trying that after any refusal used to enroll the device
// with WireGuard alone and hide why.
func TestCN3DaemonCmdEnrollV2Refused(t *testing.T) {
	for _, tc := range []struct {
		status int
		body   string
		want   string
		asked  []string
	}{
		{http.StatusInternalServerError, `{"success":false,"error":"the site is offline"}`, "the site is offline", []string{"/api/v1/connect/enroll/v2"}},
		{http.StatusNotFound, "404 page not found", "enrollment failed", []string{"/api/v1/connect/enroll/v2", "/api/v1/connect/enroll"}},
	} {
		var asked []string
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			asked = append(asked, r.URL.Path)
			w.WriteHeader(tc.status)
			_, _ = w.Write([]byte(tc.body))
		}))
		resp := cn1daemNewDaemon().cmdEnrollV2(context.Background(), json.RawMessage(`{"gateway_url":"`+srv.URL+`","token":"tok"}`))
		srv.Close()
		if resp.Success || !strings.Contains(resp.Error, tc.want) {
			t.Errorf("%d: success %v, error %q", tc.status, resp.Success, resp.Error)
		}
		if !reflect.DeepEqual(asked, tc.asked) {
			t.Errorf("%d: asked %v", tc.status, asked)
		}
	}
}

func TestCN3DaemonCmdEnrollV2SuccessV2(t *testing.T) {
	t.Cleanup(func() {
		_ = os.Remove(statePath("connect.json"))
		_ = os.Remove(statePath("privycs0.conf"))
		_ = os.Remove(statePath("wg-config.json"))
		_ = os.Remove(statePath("active-protocol"))
	})

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/connect/enroll/v2" {
			t.Errorf("unexpected request path: %s", r.URL.Path)
		}
		var reqBody map[string]interface{}
		_ = json.NewDecoder(r.Body).Decode(&reqBody)
		if reqBody["token"] != "v2-good-tok" {
			t.Errorf("unexpected token sent: %v", reqBody["token"])
		}

		w.WriteHeader(http.StatusCreated)
		// Split-tunnel AllowedIPs so WriteWireGuardConf never invokes
		// generateRoutePreservation (which would shell out via execCommand).
		_, _ = w.Write([]byte(`{
			"success": true,
			"peer_id": 42,
			"agent_id": "agent-cn3",
			"available_protocols": ["wireguard"],
			"default_protocol": "wireguard",
			"connect_token": "jwt-cn3",
			"wireguard": {
				"interface": {"private_key": "pk", "address": "10.8.0.9/32", "dns": "10.8.0.1"},
				"peer": {"public_key": "pub", "endpoint": "vpn.example.com:51820", "allowed_ips": "10.8.0.0/24"}
			}
		}`))
	}))
	defer srv.Close()

	d := cn1daemNewDaemon()
	params := json.RawMessage(`{"gateway_url":"` + srv.URL + `","token":"v2-good-tok"}`)
	resp := d.cmdEnrollV2(context.Background(), params)
	if !resp.Success {
		t.Fatalf("expected success, got error %q", resp.Error)
	}

	if d.enrollment == nil {
		t.Fatal("expected daemon enrollment state to be reloaded")
	}
	if d.enrollment.AgentID != "agent-cn3" || d.enrollment.PeerID != 42 {
		t.Errorf("unexpected reloaded enrollment: %+v", d.enrollment)
	}
	if d.enrolledConfig == nil {
		t.Error("expected daemon enrolledConfig to be reloaded")
	}
}

package main

import (
	"errors"
	"os/exec"
	"strings"
	"testing"
)

// These tests target cleanly reachable code in vpn_software_commands.go:
//   - kernelHeadersErrorHint: a pure string builder (no I/O).
//   - findBinary: uses exec.LookPath + os.Stat on fixed absolute paths; the
//     "definitely-missing binary" case is deterministic, and the positive case
//     is asserted only relative to what exec.LookPath itself finds.
//   - the vpnSoftware{Install,Enable,Disable}Command dispatch branches that
//     return WITHOUT shelling out (wireguard/amneziawg per-interface early
//     returns and the "unknown software" error paths).
//
// Everything that calls runCommand()/exec.Command directly (install*, status
// probes, runtimeUname, systemd unit helpers) is intentionally NOT exercised:
// those globals are not dependency-injected and would require a live system.

func TestUcAgVpnSwKernelHeadersErrorHint(t *testing.T) {
	cause := errors.New("exit status 100")

	cases := []struct {
		name       string
		kernel     string
		headersPkg string
		wantSubs   []string
	}{
		{
			name:       "proxmox pve kernel",
			kernel:     "6.8.12-4-pve",
			headersPkg: "proxmox-headers-6.8.12-4-pve",
			wantSubs: []string{
				"Proxmox kernel headers",
				"proxmox-headers-6.8.12-4-pve",
				"6.8.12-4-pve",
				"exit status 100",
			},
		},
		{
			name:       "cloud kernel",
			kernel:     "6.1.0-21-cloud-amd64",
			headersPkg: "linux-headers-6.1.0-21-cloud-amd64",
			wantSubs: []string{
				"cloud images",
				"linux-headers-6.1.0-21-cloud-amd64",
				"linux-image-cloud-amd64",
				"linux-headers-cloud-amd64",
				"exit status 100",
			},
		},
		{
			name:       "generic kernel",
			kernel:     "6.1.0-21-amd64",
			headersPkg: "linux-headers-6.1.0-21-amd64",
			wantSubs: []string{
				"Align the running kernel",
				"linux-headers-6.1.0-21-amd64",
				"linux-image-amd64",
				"exit status 100",
			},
		},
		{
			name:       "arm64 arch derivation",
			kernel:     "6.5.0-15-arm64",
			headersPkg: "linux-headers-6.5.0-15-arm64",
			wantSubs: []string{
				"linux-headers-arm64",
				"linux-image-arm64",
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := kernelHeadersErrorHint(tc.kernel, tc.headersPkg, cause)
			if got == "" {
				t.Fatalf("expected non-empty hint")
			}
			for _, sub := range tc.wantSubs {
				if !strings.Contains(got, sub) {
					t.Errorf("hint missing %q\nfull hint: %s", sub, got)
				}
			}
		})
	}
}

func TestUcAgVpnSwFindBinaryNotFound(t *testing.T) {
	// A name that cannot exist as a binary on PATH or in binarySearchPaths.
	if got := findBinary("ucagvpnsw-definitely-not-a-real-binary-zzz"); got != "" {
		t.Errorf("findBinary(nonexistent) = %q, want empty string", got)
	}
}

func TestUcAgVpnSwFindBinaryMatchesLookPath(t *testing.T) {
	// findBinary tries exec.LookPath first, so for anything LookPath resolves
	// it must return exactly that path. Guard on LookPath so the test stays
	// green regardless of which binaries the host actually ships.
	for _, name := range []string{"sh", "ls", "env", "cat"} {
		want, err := exec.LookPath(name)
		if err != nil {
			continue
		}
		if got := findBinary(name); got != want {
			t.Errorf("findBinary(%q) = %q, want %q", name, got, want)
		}
		return
	}
	t.Skip("no probe binary resolvable via exec.LookPath on this host")
}

func TestUcAgVpnSwEnableCommandPerInterface(t *testing.T) {
	w := &WebSocketAgent{}

	for _, sw := range []string{"wireguard", "amneziawg"} {
		res := w.vpnSoftwareEnableCommand(map[string]interface{}{"software": sw})
		if res == nil || !res.Success {
			t.Fatalf("enable %s: expected success, got %+v", sw, res)
		}
		m, ok := res.Result.(map[string]interface{})
		if !ok {
			t.Fatalf("enable %s: Result not a map: %T", sw, res.Result)
		}
		msg, _ := m["message"].(string)
		if !strings.Contains(msg, "per-interface") {
			t.Errorf("enable %s: message = %q, want per-interface note", sw, msg)
		}
	}
}

func TestUcAgVpnSwEnableCommandUnknown(t *testing.T) {
	w := &WebSocketAgent{}
	res := w.vpnSoftwareEnableCommand(map[string]interface{}{"software": "totally-unknown"})
	if res == nil || res.Success {
		t.Fatalf("enable unknown: expected failure, got %+v", res)
	}
	if !strings.Contains(res.Error, "Unknown software") {
		t.Errorf("enable unknown: Error = %q, want Unknown software", res.Error)
	}
}

func TestUcAgVpnSwDisableCommandPerInterface(t *testing.T) {
	w := &WebSocketAgent{}

	for _, sw := range []string{"wireguard", "amneziawg"} {
		res := w.vpnSoftwareDisableCommand(map[string]interface{}{"software": sw})
		if res == nil || !res.Success {
			t.Fatalf("disable %s: expected success, got %+v", sw, res)
		}
		m, ok := res.Result.(map[string]interface{})
		if !ok {
			t.Fatalf("disable %s: Result not a map: %T", sw, res.Result)
		}
		msg, _ := m["message"].(string)
		if !strings.Contains(msg, "per-interface") {
			t.Errorf("disable %s: message = %q, want per-interface note", sw, msg)
		}
	}
}

func TestUcAgVpnSwDisableCommandUnknown(t *testing.T) {
	w := &WebSocketAgent{}
	res := w.vpnSoftwareDisableCommand(map[string]interface{}{"software": ""})
	if res == nil || res.Success {
		t.Fatalf("disable empty: expected failure, got %+v", res)
	}
	if !strings.Contains(res.Error, "Unknown software") {
		t.Errorf("disable empty: Error = %q, want Unknown software", res.Error)
	}
}

func TestUcAgVpnSwInstallCommandUnknown(t *testing.T) {
	w := &WebSocketAgent{}
	res := w.vpnSoftwareInstallCommand(map[string]interface{}{"software": "not-a-vpn"})
	if res == nil || res.Success {
		t.Fatalf("install unknown: expected failure, got %+v", res)
	}
	if !strings.Contains(res.Error, "Unknown software") {
		t.Errorf("install unknown: Error = %q, want Unknown software", res.Error)
	}
	// Also verify the empty-software path (no "software" key) is the unknown branch.
	res2 := w.vpnSoftwareInstallCommand(map[string]interface{}{})
	if res2 == nil || res2.Success {
		t.Fatalf("install missing software: expected failure, got %+v", res2)
	}
}

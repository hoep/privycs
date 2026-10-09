package main

import (
	"os"
	"os/exec"
	"strings"
	"testing"
)

// Start/stop of AmneziaWG interfaces.
//
// Both commands were hardwired to wg-quick and /etc/wireguard, and the gateway
// sent only the interface name. An AmneziaWG interface could be restarted from
// the UI but never started or stopped: `wg-quick up awgShield2` found no conf
// and the UI got "failed to start interface: exit status 1", with no reason.

// confAt returns a readFileWithSudo fake that knows only the given paths.
func confAt(files map[string]string) func(string) ([]byte, error) {
	return func(path string) ([]byte, error) {
		if c, ok := files[path]; ok {
			return []byte(c), nil
		}
		return nil, os.ErrNotExist
	}
}

// recordQuick swaps execCommand for one that records the binary it was given.
func recordQuick(t *testing.T, cmd func() *exec.Cmd) *[]string {
	t.Helper()
	var bins []string
	uc3WgHandlersSwapExec(t, func(name string, _ ...string) *exec.Cmd {
		bins = append(bins, name)
		return cmd()
	})
	return &bins
}

func TestVariantForInterfaceCommand(t *testing.T) {
	const awgConf = "/etc/amnezia/amneziawg/awgShield2.conf"
	const wgConf = "/etc/wireguard/awgShield2.conf"

	cases := []struct {
		name  string
		args  map[string]interface{}
		files map[string]string
		want  InterfaceVariant
	}{
		{"explicit true wins over a missing conf", map[string]interface{}{"obfuscation_enabled": true}, nil, VariantAmneziaWG},
		{"explicit false wins over an awg conf", map[string]interface{}{"obfuscation_enabled": false}, map[string]string{awgConf: "x"}, VariantWireGuard},
		{"absent: awg conf only", map[string]interface{}{}, map[string]string{awgConf: "x"}, VariantAmneziaWG},
		{"absent: wg conf only", map[string]interface{}{}, map[string]string{wgConf: "x"}, VariantWireGuard},
		{"absent: no conf at all", map[string]interface{}{}, nil, VariantWireGuard},
		{"absent: both confs is ambiguous, legacy wins", map[string]interface{}{}, map[string]string{awgConf: "x", wgConf: "x"}, VariantWireGuard},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			uc3WgHandlersSwapReadFile(t, confAt(c.files))
			if got := variantForInterfaceCommand(c.args, "awgShield2"); got != c.want {
				t.Errorf("variant = %s, want %s", got, c.want)
			}
		})
	}
}

// The case from production: the gateway sends only the name, the conf lives in
// the AmneziaWG directory.
func TestStartWireguardInterface_AmneziaWGWithoutArgUsesAwgQuick(t *testing.T) {
	w := &WebSocketAgent{}
	uc3WgHandlersSwapReadFile(t, confAt(map[string]string{
		"/etc/amnezia/amneziawg/awgShield2.conf": "[Interface]\nJc = 4\n",
	}))
	bins := recordQuick(t, uc3WgHandlersTrue)

	r := w.startWireguardInterface(map[string]interface{}{"interface_name": "awgShield2"})
	if !r.Success {
		t.Fatalf("expected success, got: %s", r.Error)
	}
	if len(*bins) != 1 || (*bins)[0] != "awg-quick" {
		t.Errorf("ran %v, want exactly [awg-quick]", *bins)
	}
}

func TestStartWireguardInterface_ExplicitArgUsesAwgQuick(t *testing.T) {
	w := &WebSocketAgent{}
	uc3WgHandlersSwapReadFile(t, confAt(nil))
	bins := recordQuick(t, uc3WgHandlersTrue)

	r := w.startWireguardInterface(map[string]interface{}{"interface_name": "awgShield2", "obfuscation_enabled": true})
	if !r.Success {
		t.Fatalf("expected success, got: %s", r.Error)
	}
	if len(*bins) != 1 || (*bins)[0] != "awg-quick" {
		t.Errorf("ran %v, want exactly [awg-quick]", *bins)
	}
}

func TestStartWireguardInterface_VanillaStillUsesWgQuick(t *testing.T) {
	w := &WebSocketAgent{}
	uc3WgHandlersSwapReadFile(t, confAt(map[string]string{"/etc/wireguard/wg0.conf": "[Interface]\n"}))
	bins := recordQuick(t, uc3WgHandlersTrue)

	if r := w.startWireguardInterface(map[string]interface{}{"interface": "wg0"}); !r.Success {
		t.Fatalf("expected success, got: %s", r.Error)
	}
	if len(*bins) != 1 || (*bins)[0] != "wg-quick" {
		t.Errorf("ran %v, want exactly [wg-quick]", *bins)
	}
}

// The default-route safety guard must read the conf of the variant it starts,
// or an AmneziaWG conf that hijacks the host default route slips past it.
func TestStartWireguardInterface_SafetyGuardReadsTheAwgConf(t *testing.T) {
	w := &WebSocketAgent{}
	uc3WgHandlersSwapReadFile(t, confAt(map[string]string{
		"/etc/amnezia/amneziawg/awgExit1.conf": "PostUp = ip route replace default dev awgExit1\n",
	}))
	bins := recordQuick(t, uc3WgHandlersTrue)

	r := w.startWireguardInterface(map[string]interface{}{"interface_name": "awgExit1"})
	if r.Success {
		t.Fatal("expected the guard to refuse a conf that installs a host default route")
	}
	if len(*bins) != 0 {
		t.Errorf("nothing may run when the guard refuses, ran %v", *bins)
	}
}

func TestStartWireguardInterface_ErrorCarriesTheToolOutput(t *testing.T) {
	w := &WebSocketAgent{}
	uc3WgHandlersSwapReadFile(t, confAt(map[string]string{"/etc/amnezia/amneziawg/awgShield2.conf": "x"}))
	uc3WgHandlersSwapExec(t, func(_ string, _ ...string) *exec.Cmd {
		return exec.Command("sh", "-c", "echo 'Error: Unknown device type.' >&2; exit 1")
	})

	r := w.startWireguardInterface(map[string]interface{}{"interface_name": "awgShield2"})
	if r.Success {
		t.Fatal("expected failure")
	}
	if !strings.Contains(r.Error, "Unknown device type") || !strings.Contains(r.Error, "awg-quick") {
		t.Errorf("error must name the tool and carry its output, got: %q", r.Error)
	}
}

func TestStopWireguardInterface_AmneziaWGWithoutArgUsesAwgQuick(t *testing.T) {
	w := &WebSocketAgent{}
	uc3WgHandlersSwapReadFile(t, confAt(map[string]string{"/etc/amnezia/amneziawg/awgShield2.conf": "x"}))
	bins := recordQuick(t, uc3WgHandlersTrue)

	if r := w.stopWireguardInterface(map[string]interface{}{"interface_name": "awgShield2"}); !r.Success {
		t.Fatalf("expected success, got: %s", r.Error)
	}
	if len(*bins) != 1 || (*bins)[0] != "awg-quick" {
		t.Errorf("ran %v, want exactly [awg-quick]", *bins)
	}
}

func TestStopWireguardInterface_ErrorCarriesTheToolOutput(t *testing.T) {
	w := &WebSocketAgent{}
	uc3WgHandlersSwapReadFile(t, confAt(nil))
	uc3WgHandlersSwapExec(t, func(_ string, _ ...string) *exec.Cmd {
		return exec.Command("sh", "-c", "echo 'is not a WireGuard interface' >&2; exit 1")
	})

	r := w.stopWireguardInterface(map[string]interface{}{"interface": "wg0"})
	if r.Success {
		t.Fatal("expected failure")
	}
	if !strings.Contains(r.Error, "is not a WireGuard interface") {
		t.Errorf("error must carry the tool output, got: %q", r.Error)
	}
}

package main

import (
	"errors"
	"os/exec"
	"strings"
	"sync"
	"testing"
)

// A vanilla WireGuard config sent for an interface that runs as AmneziaWG
// used to be applied: the agent brought the interface up with wg-quick and
// deleted /etc/amnezia/amneziawg/<if>.conf, the only copy of the obfuscation
// parameters. These tests pin: the agent refuses that switch unless the
// gateway confirms it, and the other variant's conf is moved, never deleted.

const awgGuardConf = "[Interface]\nPrivateKey = x\nJc = 15\n"

type awgGuardRecorder struct {
	mu    sync.Mutex
	calls []string
}

func (r *awgGuardRecorder) swap(t *testing.T) {
	uc3WgHandlersSwapExec(t, func(name string, args ...string) *exec.Cmd {
		r.mu.Lock()
		r.calls = append(r.calls, name+" "+strings.Join(args, " "))
		r.mu.Unlock()
		return uc3WgHandlersTrue()
	})
}

func (r *awgGuardRecorder) has(prefix string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, c := range r.calls {
		if strings.HasPrefix(c, prefix) {
			return true
		}
	}
	return false
}

func awgGuardReadFile(t *testing.T, awgExists bool) {
	uc3WgHandlersSwapReadFile(t, func(path string) ([]byte, error) {
		if awgExists && path == VariantAmneziaWG.ConfigPath("awgShieldT") {
			return []byte(awgGuardConf), nil
		}
		return nil, errors.New("no such file")
	})
}

// GUARANTEE: vanilla config for an AmneziaWG interface without confirmation
// is refused before anything is torn down, moved or written.
func TestUpdateWireguardConfig_RefusesUnconfirmedAWGDowngrade(t *testing.T) {
	w := &WebSocketAgent{}
	rec := &awgGuardRecorder{}
	rec.swap(t)
	awgGuardReadFile(t, true)

	r := w.updateWireguardConfig(map[string]interface{}{
		"interface":           "awgShieldT",
		"config":              "[Interface]\nPrivateKey = x\n",
		"obfuscation_enabled": false,
	})
	if r.Success || !strings.Contains(r.Error, "refusing") {
		t.Fatalf("want refusal, got success=%v err=%q", r.Success, r.Error)
	}
	for _, p := range []string{"awg-quick down", "wg-quick down", "mv ", "rm ", "tee "} {
		if rec.has(p) {
			t.Errorf("nothing may be touched on refusal, saw %q in %v", p, rec.calls)
		}
	}
}

// GUARANTEE: with explicit confirmation the switch proceeds, and the AmneziaWG
// conf is moved aside, not deleted.
func TestUpdateWireguardConfig_ConfirmedAWGDowngradeMovesConf(t *testing.T) {
	w := &WebSocketAgent{}
	rec := &awgGuardRecorder{}
	rec.swap(t)
	awgGuardReadFile(t, true)

	r := w.updateWireguardConfig(map[string]interface{}{
		"interface":                 "awgShieldT",
		"config":                    "[Interface]\nPrivateKey = x\n",
		"obfuscation_enabled":       false,
		"allow_obfuscation_removal": true,
	})
	if !r.Success {
		t.Fatalf("confirmed switch must succeed: %s", r.Error)
	}
	awgPath := VariantAmneziaWG.ConfigPath("awgShieldT")
	if !rec.has("mv -f " + awgPath + " " + awgPath + ".pre-variant-switch") {
		t.Errorf("AmneziaWG conf must be moved aside, calls: %v", rec.calls)
	}
	if rec.has("rm -f " + awgPath) {
		t.Errorf("AmneziaWG conf must never be deleted, calls: %v", rec.calls)
	}
}

// GUARANTEE: an AmneziaWG config for an AmneziaWG interface is applied as usual.
func TestUpdateWireguardConfig_AWGConfigForAWGInterfaceApplies(t *testing.T) {
	w := &WebSocketAgent{}
	rec := &awgGuardRecorder{}
	rec.swap(t)
	awgGuardReadFile(t, true)

	r := w.updateWireguardConfig(map[string]interface{}{
		"interface":           "awgShieldT",
		"config":              awgGuardConf,
		"obfuscation_enabled": true,
	})
	if !r.Success {
		t.Fatalf("AmneziaWG update must succeed: %s", r.Error)
	}
	if !rec.has("awg-quick up awgShieldT") {
		t.Errorf("expected awg-quick up, calls: %v", rec.calls)
	}
}

// GUARANTEE: a vanilla interface without an AmneziaWG conf is unaffected.
func TestUpdateWireguardConfig_VanillaWithoutAWGConfApplies(t *testing.T) {
	w := &WebSocketAgent{}
	rec := &awgGuardRecorder{}
	rec.swap(t)
	awgGuardReadFile(t, false)

	r := w.updateWireguardConfig(map[string]interface{}{
		"interface": "awgShieldT",
		"config":    "[Interface]\nPrivateKey = x\n",
	})
	if !r.Success {
		t.Fatalf("vanilla update must succeed: %s", r.Error)
	}
}

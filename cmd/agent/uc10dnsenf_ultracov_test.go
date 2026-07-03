package main

import (
	"net"
	"os/exec"
	"strings"
	"testing"
)

// ---------------------------------------------------------------------------
// Test helpers (all prefixed Uc10DnsEnf to avoid collisions with the many
// other *_ultracov_test.go files in this package).
//
// Every function under test in dns_enforcement.go shells out exclusively
// through the swappable package-level var execCommand, so we drive all
// branches by swapping it for a stub that returns `true`(exit 0) or
// `false`(exit 1) commands. NEVER t.Parallel() — the swap is process-global.
// ---------------------------------------------------------------------------

func uc10DnsEnfSwapExec(t *testing.T, fn func(name string, args ...string) *exec.Cmd) {
	t.Helper()
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = fn
}

// uc10DnsEnfOK: every invocation exits 0.
func uc10DnsEnfOK(name string, args ...string) *exec.Cmd { return exec.Command("true") }

// uc10DnsEnfFail: every invocation exits non-zero.
func uc10DnsEnfFail(name string, args ...string) *exec.Cmd { return exec.Command("false") }

// uc10DnsEnfFailWhenArg: exits non-zero only when the given flag appears in
// the args, otherwise exits 0. Lets us drive per-command branches (e.g. make
// the `-C` existence probe fail while the `-I` insert succeeds).
func uc10DnsEnfFailWhenArg(failFlag string) func(string, ...string) *exec.Cmd {
	return func(name string, args ...string) *exec.Cmd {
		for _, a := range args {
			if a == failFlag {
				return exec.Command("false")
			}
		}
		return exec.Command("true")
	}
}

func uc10DnsEnfAgent() *WebSocketAgent { return &WebSocketAgent{} }

// ---------------------------------------------------------------------------
// Pure data validation — no swaps needed.
// ---------------------------------------------------------------------------

func TestUc10DnsEnfPublicIPListsAreValid(t *testing.T) {
	if len(publicDoHIPv4s) == 0 {
		t.Fatal("publicDoHIPv4s must not be empty")
	}
	if len(publicDoHIPv6s) == 0 {
		t.Fatal("publicDoHIPv6s must not be empty")
	}
	for _, s := range publicDoHIPv4s {
		ip := net.ParseIP(s)
		if ip == nil {
			t.Errorf("publicDoHIPv4s: %q is not a valid IP", s)
			continue
		}
		if ip.To4() == nil {
			t.Errorf("publicDoHIPv4s: %q is not IPv4", s)
		}
	}
	for _, s := range publicDoHIPv6s {
		ip := net.ParseIP(s)
		if ip == nil {
			t.Errorf("publicDoHIPv6s: %q is not a valid IP", s)
			continue
		}
		if ip.To4() != nil {
			t.Errorf("publicDoHIPv6s: %q is not IPv6", s)
		}
	}
}

func TestUc10DnsEnfConstants(t *testing.T) {
	if dnsEnforceChain == "" || dnsEnforceIPSetV4 == "" || dnsEnforceIPSetV6 == "" {
		t.Fatal("enforcement chain / ipset name constants must be non-empty")
	}
	if dnsEnforceIPSetV4 == dnsEnforceIPSetV6 {
		t.Error("v4 and v6 ipset names must differ")
	}
}

// ---------------------------------------------------------------------------
// applyDNSEnforcement — mode dispatch.
// ---------------------------------------------------------------------------

func TestUc10DnsEnfApplyOffModes(t *testing.T) {
	uc10DnsEnfSwapExec(t, uc10DnsEnfOK)
	w := uc10DnsEnfAgent()
	for _, mode := range []string{"off", "", "  OFF  ", "Off"} {
		if err := w.applyDNSEnforcement(mode, "10.0.0.53", "fd00::53"); err != nil {
			t.Errorf("applyDNSEnforcement(%q) = %v, want nil (tear-down path)", mode, err)
		}
	}
}

func TestUc10DnsEnfApplyUnknownMode(t *testing.T) {
	uc10DnsEnfSwapExec(t, uc10DnsEnfOK)
	w := uc10DnsEnfAgent()
	err := w.applyDNSEnforcement("banana", "", "")
	if err == nil {
		t.Fatal("applyDNSEnforcement with unknown mode should error")
	}
	if !strings.Contains(err.Error(), "unknown mode") {
		t.Errorf("error = %v, want it to mention 'unknown mode'", err)
	}
}

func TestUc10DnsEnfApplyBlockBypassSuccess(t *testing.T) {
	uc10DnsEnfSwapExec(t, uc10DnsEnfOK)
	w := uc10DnsEnfAgent()
	// Mixed case + whitespace exercises ToLower/TrimSpace normalisation.
	if err := w.applyDNSEnforcement("  Block_Bypass  ", "", ""); err != nil {
		t.Errorf("applyDNSEnforcement(block_bypass) = %v, want nil", err)
	}
}

func TestUc10DnsEnfApplyForceViaRedirectSuccess(t *testing.T) {
	uc10DnsEnfSwapExec(t, uc10DnsEnfOK)
	w := uc10DnsEnfAgent()
	if err := w.applyDNSEnforcement("force_via_redirect", "10.0.0.53", "fd00::53"); err != nil {
		t.Errorf("applyDNSEnforcement(force_via_redirect) = %v, want nil", err)
	}
}

func TestUc10DnsEnfApplyChainFailurePropagates(t *testing.T) {
	// Everything fails: ipset setup is non-fatal (warning), but the v4 chain
	// flush error must bubble up as a fatal error from applyDNSEnforcement.
	uc10DnsEnfSwapExec(t, uc10DnsEnfFail)
	w := uc10DnsEnfAgent()
	err := w.applyDNSEnforcement("block_bypass", "", "")
	if err == nil {
		t.Fatal("expected error when v4 chain rebuild fails")
	}
	if !strings.Contains(err.Error(), "DNS enforcement v4") {
		t.Errorf("error = %v, want it to mention 'DNS enforcement v4'", err)
	}
}

// ---------------------------------------------------------------------------
// tearDownDNSEnforcement — always nil (all exec errors deliberately ignored).
// ---------------------------------------------------------------------------

func TestUc10DnsEnfTearDown(t *testing.T) {
	w := uc10DnsEnfAgent()

	uc10DnsEnfSwapExec(t, uc10DnsEnfOK)
	if err := w.tearDownDNSEnforcement(); err != nil {
		t.Errorf("tearDownDNSEnforcement (ok) = %v, want nil", err)
	}

	uc10DnsEnfSwapExec(t, uc10DnsEnfFail)
	if err := w.tearDownDNSEnforcement(); err != nil {
		t.Errorf("tearDownDNSEnforcement (fail exec, still swallowed) = %v, want nil", err)
	}
}

// ---------------------------------------------------------------------------
// ensureDoHIPSet — ipset restore path.
// ---------------------------------------------------------------------------

func TestUc10DnsEnfEnsureDoHIPSetSuccess(t *testing.T) {
	uc10DnsEnfSwapExec(t, uc10DnsEnfOK)
	w := uc10DnsEnfAgent()
	if err := w.ensureDoHIPSet(false); err != nil {
		t.Errorf("ensureDoHIPSet(v4) = %v, want nil", err)
	}
	if err := w.ensureDoHIPSet(true); err != nil {
		t.Errorf("ensureDoHIPSet(v6) = %v, want nil", err)
	}
}

func TestUc10DnsEnfEnsureDoHIPSetFailure(t *testing.T) {
	uc10DnsEnfSwapExec(t, uc10DnsEnfFail)
	w := uc10DnsEnfAgent()

	err := w.ensureDoHIPSet(false)
	if err == nil {
		t.Fatal("ensureDoHIPSet(v4) should error when ipset restore fails")
	}
	if !strings.Contains(err.Error(), dnsEnforceIPSetV4) {
		t.Errorf("v4 error = %v, want it to mention %q", err, dnsEnforceIPSetV4)
	}

	err = w.ensureDoHIPSet(true)
	if err == nil {
		t.Fatal("ensureDoHIPSet(v6) should error when ipset restore fails")
	}
	if !strings.Contains(err.Error(), dnsEnforceIPSetV6) {
		t.Errorf("v6 error = %v, want it to mention %q", err, dnsEnforceIPSetV6)
	}
}

// ---------------------------------------------------------------------------
// rebuildDNSEnforceChain — create/flush/fill.
// ---------------------------------------------------------------------------

func TestUc10DnsEnfRebuildChainSuccess(t *testing.T) {
	uc10DnsEnfSwapExec(t, uc10DnsEnfOK)
	w := uc10DnsEnfAgent()
	if err := w.rebuildDNSEnforceChain(false); err != nil {
		t.Errorf("rebuildDNSEnforceChain(v4) = %v, want nil", err)
	}
	if err := w.rebuildDNSEnforceChain(true); err != nil {
		t.Errorf("rebuildDNSEnforceChain(v6) = %v, want nil", err)
	}
}

func TestUc10DnsEnfRebuildChainFlushFailure(t *testing.T) {
	// -N is ignored; the -F flush is the first CombinedOutput call that can
	// surface an error.
	uc10DnsEnfSwapExec(t, uc10DnsEnfFailWhenArg("-F"))
	w := uc10DnsEnfAgent()
	err := w.rebuildDNSEnforceChain(false)
	if err == nil {
		t.Fatal("rebuildDNSEnforceChain should error when flush fails")
	}
	if !strings.Contains(err.Error(), "flush") {
		t.Errorf("error = %v, want it to mention 'flush'", err)
	}
}

func TestUc10DnsEnfRebuildChainRuleFailure(t *testing.T) {
	// Flush succeeds, first append (-A) fails.
	uc10DnsEnfSwapExec(t, uc10DnsEnfFailWhenArg("-A"))
	w := uc10DnsEnfAgent()
	if err := w.rebuildDNSEnforceChain(false); err == nil {
		t.Fatal("rebuildDNSEnforceChain should error when a rule append fails")
	}
}

// ---------------------------------------------------------------------------
// ensureDNSEnforceJump — idempotent FORWARD jump.
// ---------------------------------------------------------------------------

func TestUc10DnsEnfEnsureJumpAlreadyPresent(t *testing.T) {
	// -C succeeds -> jump already present -> early nil, no insert.
	uc10DnsEnfSwapExec(t, uc10DnsEnfOK)
	w := uc10DnsEnfAgent()
	if err := w.ensureDNSEnforceJump(false); err != nil {
		t.Errorf("ensureDNSEnforceJump(v4, present) = %v, want nil", err)
	}
	if err := w.ensureDNSEnforceJump(true); err != nil {
		t.Errorf("ensureDNSEnforceJump(v6, present) = %v, want nil", err)
	}
}

func TestUc10DnsEnfEnsureJumpInsert(t *testing.T) {
	// -C fails (not present) but -I insert succeeds -> nil.
	uc10DnsEnfSwapExec(t, uc10DnsEnfFailWhenArg("-C"))
	w := uc10DnsEnfAgent()
	if err := w.ensureDNSEnforceJump(false); err != nil {
		t.Errorf("ensureDNSEnforceJump(v4, insert) = %v, want nil", err)
	}
}

func TestUc10DnsEnfEnsureJumpInsertFailure(t *testing.T) {
	// -C fails AND -I fails -> error.
	uc10DnsEnfSwapExec(t, uc10DnsEnfFail)
	w := uc10DnsEnfAgent()
	err := w.ensureDNSEnforceJump(false)
	if err == nil {
		t.Fatal("ensureDNSEnforceJump should error when insert fails")
	}
	if !strings.Contains(err.Error(), "jump") {
		t.Errorf("error = %v, want it to mention 'jump'", err)
	}
}

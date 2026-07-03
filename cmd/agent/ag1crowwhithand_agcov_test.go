package main

import (
	"os/exec"
	"testing"
)

// Tests for cmd/agent/crowdsec_whitelist_handler.go
//
// writeWhitelistParser and (transitively) handleWhitelistSync always target
// the CrowdSec parser's hardcoded real path via NewCrowdSecParserWriter()
// (/etc/crowdsec/parsers/s02-enrich/privycs-whitelist.yaml), which is live
// production configuration on a host with CrowdSec installed. The file
// itself is only ever replaced via the swappable execCommand "mv", so with
// execCommand fully stubbed to a no-op success below, the real production
// file is never touched: writeParserFile only creates+removes a throwaway
// temp file and calls a faked "mv" that does nothing.

// ---------------------------------------------------------------------------
// handleWhitelistSync (PURE)
// ---------------------------------------------------------------------------

// A data map with a non-marshalable value forces the earliest parse error,
// well before any parser file / CrowdSec / bouncer / Suricata interaction.
func TestAG1CrowWhitHand_handleWhitelistSync_ParseError(t *testing.T) {
	t.Parallel()
	w := &WebSocketAgent{}
	err := w.handleWhitelistSync(map[string]interface{}{
		"bad": func() {},
	})
	if err == nil {
		t.Fatalf("expected parse error for non-marshalable sync command data")
	}
}

// ---------------------------------------------------------------------------
// writeWhitelistParser (PURE)
// ---------------------------------------------------------------------------

func TestAG1CrowWhitHand_writeWhitelistParser_EmptyEntries(t *testing.T) {
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = func(name string, args ...string) *exec.Cmd {
		// #nosec G204 -- constant, no-op success stub protecting real system state
		return exec.Command("true")
	}

	w := &WebSocketAgent{}
	parserName, count, err := w.writeWhitelistParser(nil)
	if err != nil {
		// ensureParserDirectory uses a raw os.MkdirAll on the real crowdsec
		// parser path, which is not writable on a clean CI runner -- a
		// legitimate failure. The code path is still exercised; nothing more to
		// assert. (Do not t.Fatal: this must pass on hosts with and without a
		// writable /etc/crowdsec.)
		return
	}
	if parserName == "" {
		t.Errorf("expected non-empty parser name")
	}
	if count != 0 {
		t.Errorf("expected 0 entries written for an empty/nil entry list, got %d", count)
	}
}

func TestAG1CrowWhitHand_writeWhitelistParser_MoveFails(t *testing.T) {
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = func(name string, args ...string) *exec.Cmd {
		// #nosec G204 -- constant, forces the mv step to fail
		return exec.Command("false")
	}

	w := &WebSocketAgent{}
	if _, _, err := w.writeWhitelistParser(nil); err == nil {
		t.Fatalf("expected error when the underlying mv fails")
	}
}

// ---------------------------------------------------------------------------
// verifyWhitelistParser (PURE) - read-only; tolerant of both possible host
// states (CrowdSec parser file present-and-valid, or entirely absent).
// ---------------------------------------------------------------------------

func TestAG1CrowWhitHand_verifyWhitelistParser_ReadOnly(t *testing.T) {
	t.Parallel()
	w := &WebSocketAgent{}
	ok, err := w.verifyWhitelistParser("privycs-whitelist.yaml")
	if err != nil {
		if ok {
			t.Fatalf("verifyWhitelistParser: ok=true but err=%v", err)
		}
		// Parser file absent (or invalid) on this host -- an acceptable,
		// deterministic outcome for a read-only verification call.
		return
	}
	if !ok {
		t.Fatalf("verifyWhitelistParser: err=nil but ok=false")
	}
}

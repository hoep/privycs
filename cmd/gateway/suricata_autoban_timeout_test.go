package main

// Tests for how an unanswered ban is recorded.
//
// On 2026-09-05 the operator was flooded with CRITICAL alerts saying
// "Suricata decided to ban X ... the agent did not apply it: command timeout
// after 30s. The IP is NOT blocked." Every sampled IP WAS blocked. CrowdSec was
// starved by a CPUQuota=15% drop-in -- 99.96% of its CPU periods throttled --
// so any cscli call touching the database took 30-45s, past the agent's 30s
// timeout. cscli had already applied the ban; only the answer was late.
//
// The gateway turned that silence into two false statements: a database row
// saying the ban failed, and an alert saying the IP is unprotected. 143602 rows
// carried that marking, and a direct read of CrowdSec's own SQLite found half
// the sampled ones actually banned.

import (
	"strings"
	"testing"
)

// A timeout must be retried. It says "no reply yet", never "rejected", and the
// retry costs one more command.
func TestIsTransientBanError_TimeoutIsRetried(t *testing.T) {
	for _, msg := range []string{
		"command timeout after 30s",
		"Command timeout after 30s",
		"agent did not respond: timeout after 30s",
		"context deadline exceeded",
		"i/o timeout",
	} {
		if !isTransientBanError(msg) {
			t.Errorf("%q is not treated as transient -- a ban that merely took too long is discarded without a retry", msg)
		}
	}
}

// A real rejection must still fail fast, or a genuine misconfiguration hides
// behind a minute of pointless retries.
func TestIsTransientBanError_RealRejectionsStillFailFast(t *testing.T) {
	for _, msg := range []string{
		"crowdsec is not installed",
		"invalid ip address",
		"agent not connected",
		"unknown command",
	} {
		if isTransientBanError(msg) {
			t.Errorf("%q is treated as transient -- a real misconfiguration would be retried instead of surfaced", msg)
		}
	}
}

// The distinction the whole fix rests on: an unanswered command is UNOBSERVED,
// not failed.
func TestIsUnobservedBanOutcome(t *testing.T) {
	unobserved := []string{
		"command timeout after 30s",
		"timeout after 30s",
		"context deadline exceeded",
		"i/o timeout",
	}
	for _, msg := range unobserved {
		if !isUnobservedBanOutcome(msg) {
			t.Errorf("%q should be unobserved -- claiming the IP is unblocked here is a statement nobody checked", msg)
		}
	}

	observed := []string{
		"crowdsec is not installed",
		"cscli returned exit status 1: invalid decision",
		"agent not connected",
	}
	for _, msg := range observed {
		if isUnobservedBanOutcome(msg) {
			t.Errorf("%q is an actual answer from the agent and must be recorded as a failure, not hidden as unknown", msg)
		}
	}
}

// The two sets are not interchangeable: everything unobserved must also be
// retried, but not everything retried is unobserved (a closed database IS an
// answer).
func TestUnobservedIsSubsetOfTransient(t *testing.T) {
	for _, marker := range unobservedBanOutcomeMarkers {
		if !isTransientBanError(marker) {
			t.Errorf("%q is unobserved but not retried -- it would be recorded as unknown without ever being tried again", marker)
		}
	}
	if isUnobservedBanOutcome("database is closed") {
		t.Error("\"database is closed\" is an answer from CrowdSec, not silence -- it must not be filed as unknown")
	}
}

// The unknown path must not raise the critical alert, and must not mark the row
// inactive. Both were the false statements this fixes.
func TestUnknownPath_MakesNoClaimAboutTheIP(t *testing.T) {
	src := readGatewaySource(t, "suricata_autoban_service.go")

	start := strings.Index(src, "func (s *SuricataAutoBanService) markBanEnforcementUnknown(")
	if start < 0 {
		t.Fatal("markBanEnforcementUnknown is gone -- a timeout would be reported as a failed ban again")
	}
	body := src[start:]
	if end := strings.Index(body, "\n}\n"); end > 0 {
		body = body[:end]
	}

	if strings.Contains(body, "is_active = FALSE") {
		t.Error("the unknown path deactivates the row -- an applied ban would be shown as unprotected")
	}
	if strings.Contains(body, "notifyBanEnforcementFailed") {
		t.Error("the unknown path raises the failure alert -- this is the false CRITICAL the fix removes")
	}
	if !strings.Contains(body, "banEnforcementStateUnknown") {
		t.Error("the unknown path does not record the unknown state")
	}
	// The row has to say why it is uncertain, or a reader months later cannot
	// tell it apart from a confirmed ban.
	if !strings.Contains(body, "enforcement_note") {
		t.Error("nothing explains the uncertainty in the row")
	}
}

// The dispatcher must route a timeout to the unknown path, not the failed one.
func TestEnforceBan_TimeoutRoutesToUnknown(t *testing.T) {
	src := readGatewaySource(t, "suricata_autoban_service.go")

	unknownAt := strings.Index(src, "s.markBanEnforcementUnknown(agentID, ipAddress, decisionID, lastErr.Error())")
	failedAt := strings.Index(src, "s.markBanEnforcementFailed(agentID, ipAddress, decisionID, lastErr.Error())")
	if unknownAt < 0 {
		t.Fatal("the enforcement path never records an unknown outcome")
	}
	if failedAt < 0 {
		t.Fatal("the enforcement path no longer records real failures")
	}
	if unknownAt > failedAt {
		t.Error("the unknown check comes after the failure marking -- a timeout would be filed as a failure first")
	}
	if !strings.Contains(src, "isUnobservedBanOutcome(lastErr.Error())") {
		t.Error("the outcome is never tested for being unobserved")
	}
}

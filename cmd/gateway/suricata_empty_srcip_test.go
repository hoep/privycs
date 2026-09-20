package main

import (
	"os"
	"strings"
	"testing"
)

// A Suricata alert with no source address used to be logged as an ERROR claiming a
// MISSING field. On 2026-09-20 that single branch produced 965182 of 966891 error
// lines in one day -- 99.8% -- and two lines in every five that the gateway wrote
// were marked as errors.
//
// It was wrong twice over. The field is not missing: the agent always sets the key
// (extractString yields "" when the EVE entry has no src_ip), so the value is empty
// and the key is present -- the message printed a key list containing src_ip while
// asserting src_ip was absent. And it is not an error: signature IDs 2200000-2299999
// are Suricata's engine events, which report on the engine rather than on a flow and
// therefore have no source address at all. Measured in eve.json: 9648 of 9728 alerts
// carried none.
//
// Dropping such an alert is still right, because suricata_alerts is keyed on the
// source address. Only the severity and the wording were wrong.

// TestEmptySrcIPIsNotLoggedAsError pins the severity of that one branch.
//
// A source-level assertion rather than a behavioural one: the handler needs a live
// AgentConnection and gateway, and what needs pinning is a property of the code --
// that this branch does not shout. Losing it again would not fail any behavioural
// test; it would just quietly fill the log.
func TestEmptySrcIPIsNotLoggedAsError(t *testing.T) {
	t.Parallel()

	src, err := os.ReadFile("suricata_websocket_events.go")
	if err != nil {
		t.Fatalf("read source: %v", err)
	}
	text := string(src)

	i := strings.Index(text, `if alert.SrcIP == "" {`)
	if i < 0 {
		t.Fatal(`the empty-src_ip guard is gone; if the check moved, move this test with it`)
	}
	// The branch body up to its closing brace.
	end := strings.Index(text[i:], "\n\t}")
	if end < 0 {
		t.Fatal("could not delimit the branch body")
	}
	branch := text[i : i+end]

	if strings.Contains(branch, "logger.Error") {
		t.Error("the empty-src_ip branch logs at Error again. Engine events have no " +
			"source address by construction; on 2026-09-20 this produced 965182 error " +
			"lines in a day, 99.8% of all of them.")
	}
	if strings.Contains(branch, "missing src_ip") {
		t.Error(`the message says "missing src_ip" again. The key is present and the ` +
			`value is empty -- the old message printed a key list containing src_ip ` +
			`while claiming it was absent.`)
	}
	if !strings.Contains(branch, "logger.Debug") {
		t.Error("the branch no longer logs at all; the drop should stay observable " +
			"for anyone diagnosing why alerts do not appear")
	}
}

// TestEmptySignatureStaysAnError pins the neighbouring branch as UNCHANGED. A real
// alert always carries a signature, and that branch fired zero times on the day the
// src_ip branch fired 965182 times -- so it is a genuine anomaly and must keep
// shouting. Downgrading it along with its neighbour would have been the easy
// over-correction.
func TestEmptySignatureStaysAnError(t *testing.T) {
	t.Parallel()

	src, err := os.ReadFile("suricata_websocket_events.go")
	if err != nil {
		t.Fatalf("read source: %v", err)
	}
	text := string(src)

	i := strings.Index(text, `if alert.Signature == "" {`)
	if i < 0 {
		t.Fatal("the empty-signature guard is gone")
	}
	end := strings.Index(text[i:], "\n\t}")
	if end < 0 {
		t.Fatal("could not delimit the branch body")
	}
	if !strings.Contains(text[i:i+end], "logger.Error") {
		t.Error("the empty-signature branch no longer logs at Error. Unlike src_ip " +
			"this one is a real anomaly: it fired 0 times in a day where the src_ip " +
			"branch fired 965182 times.")
	}
}

package main

import "testing"

// Two syncs handled in parallel may arrive at the lock in reverse order; the
// older one must not overwrite the newer rules.
func TestNetworkAccessApplyState_SkipsOlderSync(t *testing.T) {
	var s networkAccessApplyState
	if s.isStale(100, true) {
		t.Fatal("first numbered sync must be applied")
	}
	s.lastSequence = 200
	if !s.isStale(150, true) {
		t.Error("a sync older than the applied one must be skipped")
	}
	if !s.isStale(200, true) {
		t.Error("the same sync twice must be skipped")
	}
	if s.isStale(201, true) {
		t.Error("a newer sync must be applied")
	}
	if s.isStale(0, false) {
		t.Error("a sync from an older gateway (no number) must be applied")
	}
}

func TestNetnsListed_ExactName(t *testing.T) {
	out := "ns-DE-10 (id: 3)\nns-FR-2\n"
	if netnsListed(out, "ns-DE-1") {
		t.Error("ns-DE-1 must not match ns-DE-10")
	}
	if !netnsListed(out, "ns-DE-10") || !netnsListed(out, "ns-FR-2") {
		t.Error("exact names must match")
	}
}

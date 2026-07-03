package main

import "testing"

// ---------------------------------------------------------------------------
// collectAndSendUpdatesSummary -- performs only read-only system probes
// (detectPackageManager, isCrowdSecInstalled, isSuricataInstalled, apt-cache
// lookups) and finally calls w.sendUpdateResult, which enqueues onto
// w.prioritySendCh via w.sendMessage. On a zero-value WebSocketAgent{} that
// channel is nil, so the enqueue select immediately takes its `default:`
// branch -- no panic, no block.
// ---------------------------------------------------------------------------

func TestAG1UpdaSummCollCollectAndSendUpdatesSummary(t *testing.T) {
	w := &WebSocketAgent{}
	w.collectAndSendUpdatesSummary()

	updatesSummaryCache.RLock()
	summary := updatesSummaryCache.summary
	updatesSummaryCache.RUnlock()

	if summary == nil {
		t.Fatal("expected updatesSummaryCache.summary to be populated after collectAndSendUpdatesSummary")
	}
	if summary.LastChecked == "" {
		t.Error("expected LastChecked to be set")
	}
}

// ---------------------------------------------------------------------------
// countAvailableUpdates -- default branch (unknown package manager) never
// shells out and always returns 0.
// ---------------------------------------------------------------------------

func TestAG1UpdaSummCollCountAvailableUpdatesUnknown(t *testing.T) {
	if got := countAvailableUpdates(PackageManagerUnknown); got != 0 {
		t.Errorf("countAvailableUpdates(unknown) = %d, want 0", got)
	}
}

// The APT/DNF/Pacman branches shell out to real binaries via a raw
// exec.Command (not the swappable execCommand var), so we only assert the
// non-negative, non-panicking contract rather than a specific count -- the
// actual availability/output of apt, dnf, or pacman varies by host.
func TestAG1UpdaSummCollCountAvailableUpdatesRealDispatch(t *testing.T) {
	for _, pm := range []PackageManager{PackageManagerAPT, PackageManagerDNF, PackageManagerPacman} {
		got := countAvailableUpdates(pm)
		if got < 0 {
			t.Errorf("countAvailableUpdates(%v) = %d, want >= 0", pm, got)
		}
	}
}

// ---------------------------------------------------------------------------
// getAptInstalledAndCandidate -- real apt-cache policy dispatch (raw
// exec.Command). A nonexistent package name is a safe, deterministic input:
// either apt-cache is unavailable (both return values empty) or it runs and
// reports no installed/candidate version for an unknown package.
// ---------------------------------------------------------------------------

func TestAG1UpdaSummCollGetAptInstalledAndCandidate(t *testing.T) {
	installed, candidate := getAptInstalledAndCandidate("ag1-nonexistent-package-xyz123")
	// No hard assertion on values (host-dependent apt-cache availability);
	// the call must simply not panic and must return plain strings.
	_ = installed
	_ = candidate
}

// ---------------------------------------------------------------------------
// isSuricataRulesetStale -- real `stat` dispatch on a path that will not
// exist unless Suricata is actually installed with rules deployed.
// ---------------------------------------------------------------------------

func TestAG1UpdaSummCollIsSuricataRulesetStale(t *testing.T) {
	// Must not panic; result is host-dependent (true only if Suricata rules
	// are installed and older than 24h).
	_ = isSuricataRulesetStale()
}

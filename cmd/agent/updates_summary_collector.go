package main

import (
	"os/exec"
	"strings"
	"sync"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// UpdatesSummary holds cached update counts for dashboard display
type UpdatesSummary struct {
	SystemUpdates   int    `json:"system_updates"`
	PackageManager  string `json:"package_manager"`
	CrowdSecUpdate  bool   `json:"crowdsec_update"`
	CrowdSecVersion string `json:"crowdsec_version,omitempty"`
	SuricataUpdate  bool   `json:"suricata_update"`
	SuricataVersion string `json:"suricata_version,omitempty"`
	RulesetStale    bool   `json:"ruleset_stale"`
	LastChecked     string `json:"last_checked"`
}

// updatesSummaryCache holds the cached summary with thread safety
var updatesSummaryCache struct {
	sync.RWMutex
	summary  *UpdatesSummary
	lastScan time.Time
	// lastAptRefresh is when this process last ran `apt-get update`. Tracked
	// in-process rather than sniffed from apt's own files because those are not
	// reliable "last refreshed" markers: update-success-stamp is written only by
	// the apt-daily timer (not a plain apt-get update), and the lists directory
	// mtime changes only when the file SET changes, not on a refresh. Zero after a
	// restart, so the first collection refreshes and gets fresh data.
	lastAptRefresh time.Time
}

// startUpdatesSummaryCollector runs hourly update checks and sends summary to gateway
func (w *WebSocketAgent) startUpdatesSummaryCollector() {
	// Initial delay to let agent fully connect
	time.Sleep(30 * time.Second)

	// First check
	w.collectAndSendUpdatesSummary()

	ticker := time.NewTicker(1 * time.Hour)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			w.collectAndSendUpdatesSummary()
		case <-w.stopCh:
			return
		}
	}
}

// collectAndSendUpdatesSummary gathers update counts and sends to gateway
func (w *WebSocketAgent) collectAndSendUpdatesSummary() {
	logger.Info("[UPDATES] Starting hourly update summary check")

	summary := &UpdatesSummary{
		LastChecked: time.Now().Format(time.RFC3339),
	}

	// 1. System package updates (lightweight count only)
	pm := detectPackageManager()
	summary.PackageManager = string(pm)
	if pm != PackageManagerUnknown {
		// Refresh the package database first when it has gone stale. countAvailable-
		// Updates and the crowdsec/suricata candidate lookups all read the LOCAL apt
		// cache without refreshing it, so if nothing else keeps it current (a broken
		// apt-daily timer, an offline window) they silently under-report -- typically
		// 0 while real updates are pending. That is exactly the gap the on-demand
		// check does not have, because it runs apt-get update first, and it made the
		// dashboard show "no updates" while a manual check found them. Refresh here
		// too, but only when actually stale, so a healthy system timer is not doubled
		// by an hourly apt-get update.
		if pm == PackageManagerAPT {
			updatesSummaryCache.RLock()
			due := shouldRefreshAptCache(updatesSummaryCache.lastAptRefresh, time.Now(), 3*time.Hour)
			updatesSummaryCache.RUnlock()
			if due {
				if err := updatePackageDatabase(pm); err != nil {
					logger.Warning("[UPDATES] apt cache refresh failed (%v); counting against the existing cache", err)
				} else {
					logger.Info("[UPDATES] Refreshed stale apt package database before counting")
					updatesSummaryCache.Lock()
					updatesSummaryCache.lastAptRefresh = time.Now()
					updatesSummaryCache.Unlock()
				}
			}
		}
		count := countAvailableUpdates(pm)
		summary.SystemUpdates = count
		logger.Info("[UPDATES] System updates available: %d (%s)", count, pm)
	}

	// 2. CrowdSec update check (use apt-cache for consistent version comparison)
	if isCrowdSecInstalled() {
		installed, candidate := getAptInstalledAndCandidate("crowdsec")
		if installed != "" {
			summary.CrowdSecVersion = installed
			if candidate != "" && candidate != installed {
				summary.CrowdSecUpdate = true
				logger.Info("[UPDATES] CrowdSec update available: %s -> %s", installed, candidate)
			}
		}
	}

	// 3. Suricata update check (use apt-cache for consistent version comparison)
	if isSuricataInstalled() {
		installed, candidate := getAptInstalledAndCandidate("suricata")
		if installed != "" {
			summary.SuricataVersion = installed
			if candidate != "" && candidate != installed {
				summary.SuricataUpdate = true
				logger.Info("[UPDATES] Suricata update available: %s -> %s", installed, candidate)
			}
		}
		// Check ruleset age
		summary.RulesetStale = isSuricataRulesetStale()
	}

	// Cache result
	updatesSummaryCache.Lock()
	updatesSummaryCache.summary = summary
	updatesSummaryCache.lastScan = time.Now()
	updatesSummaryCache.Unlock()

	// Send to gateway
	w.sendUpdateResult("updates_summary", map[string]interface{}{
		"summary": summary,
	})

	logger.Info("[UPDATES] Summary sent: %d system, crowdsec=%v, suricata=%v, ruleset_stale=%v",
		summary.SystemUpdates, summary.CrowdSecUpdate, summary.SuricataUpdate, summary.RulesetStale)
}

// aptPackageDBStale reports whether the apt package lists are older than maxAge,
// i.e. whether a refresh is due before counting upgradable packages.
//
// update-success-stamp is touched by apt after a successful `apt-get update`, so
// it is the truest "last refreshed" marker; the lists directory mtime is the
// fallback when the stamp is absent. If neither exists we cannot tell, and the
// safe answer is "stale" so the caller refreshes rather than trusting an unknown
// cache.
// shouldRefreshAptCache decides whether to run apt-get update before counting.
// It refreshes when this process has never refreshed (lastRefresh zero -> fresh
// data right after a restart) or when the last refresh is older than maxAge, so a
// healthy cache is not re-fetched every hour.
func shouldRefreshAptCache(lastRefresh, now time.Time, maxAge time.Duration) bool {
	return lastRefresh.IsZero() || now.Sub(lastRefresh) > maxAge
}

// countAvailableUpdates counts upgradable packages without full parsing
func countAvailableUpdates(pm PackageManager) int {
	switch pm {
	case PackageManagerAPT:
		// apt list --upgradable is lightweight
		cmd := exec.Command("apt", "list", "--upgradable")
		output, err := cmd.CombinedOutput()
		if err != nil {
			return 0
		}
		lines := strings.Split(strings.TrimSpace(string(output)), "\n")
		count := 0
		for _, line := range lines {
			if strings.Contains(line, "upgradable") {
				count++
			}
		}
		return count

	case PackageManagerDNF:
		cmd := exec.Command("dnf", "check-update", "--quiet")
		output, _ := cmd.CombinedOutput()
		lines := strings.Split(strings.TrimSpace(string(output)), "\n")
		count := 0
		for _, line := range lines {
			if strings.TrimSpace(line) != "" && !strings.HasPrefix(line, "Last metadata") {
				count++
			}
		}
		return count

	case PackageManagerPacman:
		cmd := exec.Command("pacman", "-Qu")
		output, _ := cmd.CombinedOutput()
		lines := strings.Split(strings.TrimSpace(string(output)), "\n")
		if len(lines) == 1 && lines[0] == "" {
			return 0
		}
		return len(lines)

	default:
		return 0
	}
}

// getAptInstalledAndCandidate returns installed and candidate versions from apt-cache policy
// This ensures consistent comparison (both from apt, same format)
func getAptInstalledAndCandidate(pkg string) (installed, candidate string) {
	// #nosec G204 -- command name is a constant; arguments are validated or internally-derived identifiers (interface/namespace/path/service/table), not unsanitized end-user input
	cmd := exec.Command("apt-cache", "policy", pkg)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return "", ""
	}
	for _, line := range strings.Split(string(output), "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "Installed:") {
			v := strings.TrimSpace(strings.TrimPrefix(line, "Installed:"))
			if v != "(none)" {
				installed = v
			}
		}
		if strings.HasPrefix(line, "Candidate:") {
			candidate = strings.TrimSpace(strings.TrimPrefix(line, "Candidate:"))
		}
	}
	return
}

// isSuricataRulesetStale checks if rules are older than 24 hours
func isSuricataRulesetStale() bool {
	info, err := exec.Command("stat", "-c", "%Y", "/var/lib/suricata/rules/suricata.rules").Output()
	if err != nil {
		return false
	}
	// Parse modification time
	modTimeStr := strings.TrimSpace(string(info))
	var modTime int64
	for _, c := range modTimeStr {
		if c >= '0' && c <= '9' {
			modTime = modTime*10 + int64(c-'0')
		}
	}
	if modTime == 0 {
		return false
	}
	return time.Since(time.Unix(modTime, 0)) > 24*time.Hour
}

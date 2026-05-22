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

// getCachedUpdatesSummary returns the cached summary (for immediate access)
func getCachedUpdatesSummary() *UpdatesSummary {
	updatesSummaryCache.RLock()
	defer updatesSummaryCache.RUnlock()
	return updatesSummaryCache.summary
}

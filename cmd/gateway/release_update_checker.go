package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/hoep/privycs/internal/version"
	"github.com/hoep/privycs/pkg/logger"
)

// release_update_checker.go -- surfaces "a newer Privycs release is available in
// the downloads folder" to the dashboard. The gateway runs on the same host that
// serves /var/www/privycs/downloads, so this is a cheap LOCAL read of release.json
// (published by `make publish-downloads` via scripts/gen_release_manifest.sh) plus
// a version compare against the running binary. No network, no auth.

// releaseUpdateCheckInterval is how often the manifest is re-read after startup.
const releaseUpdateCheckInterval = 6 * time.Hour

// ReleaseChange is one version's changelog entry (Conventional-Commit subjects).
type ReleaseChange struct {
	Version string   `json:"version"`
	Date    string   `json:"date"`
	Notes   []string `json:"notes"`
}

// ReleaseManifest mirrors downloads/release.json.
type ReleaseManifest struct {
	Version  string          `json:"version"`
	Build    string          `json:"build"`
	Released string          `json:"released"`
	Changes  []ReleaseChange `json:"changes"`
}

// ReleaseUpdateState is the dashboard-facing view of the release check.
type ReleaseUpdateState struct {
	Available      bool            `json:"available"`
	CurrentVersion string          `json:"currentVersion"`
	CurrentBuild   string          `json:"currentBuild"`
	LatestVersion  string          `json:"latestVersion"`
	LatestBuild    string          `json:"latestBuild"`
	Released       string          `json:"released"`
	Changes        []ReleaseChange `json:"changes"`
	CheckedAt      time.Time       `json:"checkedAt"`
}

var (
	releaseUpdateMu    sync.RWMutex
	releaseUpdateState = ReleaseUpdateState{
		CurrentVersion: version.Version,
		CurrentBuild:   version.BuildNumber,
	}
)

// compareVersion compares two dotted numeric versions (e.g. "0.9.4.66").
// Returns -1 if a < b, 0 if equal, 1 if a > b. Missing segments count as 0;
// non-numeric segments compare as 0 (so a "dev" build never reads as newer).
func compareVersion(a, b string) int {
	as := strings.Split(a, ".")
	bs := strings.Split(b, ".")
	n := len(as)
	if len(bs) > n {
		n = len(bs)
	}
	for i := 0; i < n; i++ {
		var ai, bi int
		if i < len(as) {
			ai, _ = strconv.Atoi(strings.TrimSpace(as[i]))
		}
		if i < len(bs) {
			bi, _ = strconv.Atoi(strings.TrimSpace(bs[i]))
		}
		if ai != bi {
			if ai < bi {
				return -1
			}
			return 1
		}
	}
	return 0
}

// buildIsNewer reports whether build b is a higher numeric build than a. Used as
// a tie-breaker when the dotted versions are equal. Non-numeric builds (e.g.
// "dev") never count as newer, avoiding false "update available" on dev boxes.
func buildIsNewer(a, b string) bool {
	ai, errA := strconv.Atoi(strings.TrimSpace(a))
	bi, errB := strconv.Atoi(strings.TrimSpace(b))
	if errA != nil || errB != nil {
		return false
	}
	return bi > ai
}

// releaseManifestURL is the vendor's public release manifest. Fixed for every
// install (the download host is the same for all customers), so hardcoding it is
// correct -- it is a vendor endpoint, not deployment-specific config. Served
// without auth (see the nginx download vhost) so any gateway can read it.
// A var (not const) solely so unit tests can point the network fallback at an
// unreachable URL to stay hermetic -- production never reassigns it.
var releaseManifestURL = "https://www.privycs.com/downloads/release.json"

// readReleaseManifest returns the release manifest. On the build/download host it
// is a cheap local read of the freshest self-published file; on every normal
// install (which does not serve its own downloads) it falls back to fetching the
// vendor's public manifest over HTTP -- otherwise the update notification never
// fired anywhere but the dev host.
func readReleaseManifest() (*ReleaseManifest, error) {
	path := filepath.Join(agentDownloadsDir, "release.json")
	data, err := os.ReadFile(path) // #nosec G304 -- agentDownloadsDir is a fixed config dir, not user input
	if err == nil {
		var m ReleaseManifest
		if jerr := json.Unmarshal(data, &m); jerr == nil {
			return &m, nil
		}
	}
	return fetchReleaseManifest(releaseManifestURL)
}

// fetchReleaseManifest fetches and parses the vendor release manifest over HTTP.
func fetchReleaseManifest(url string) (*ReleaseManifest, error) {
	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Get(url)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("release manifest fetch %s: HTTP %d", url, resp.StatusCode)
	}
	var m ReleaseManifest
	if err := json.NewDecoder(resp.Body).Decode(&m); err != nil {
		return nil, err
	}
	return &m, nil
}

// runReleaseUpdateCheck reads the manifest once and updates the shared state.
func runReleaseUpdateCheck() {
	m, err := readReleaseManifest()
	if err != nil {
		// Missing/unreadable manifest is normal on installs that never published
		// one; record the check time and leave "available" false.
		releaseUpdateMu.Lock()
		releaseUpdateState.CheckedAt = time.Now()
		releaseUpdateMu.Unlock()
		return
	}

	cur := version.Version
	curBuild := version.BuildNumber
	verCmp := compareVersion(cur, m.Version)
	available := verCmp < 0 || (verCmp == 0 && buildIsNewer(curBuild, m.Build))

	releaseUpdateMu.Lock()
	releaseUpdateState = ReleaseUpdateState{
		Available:      available,
		CurrentVersion: cur,
		CurrentBuild:   curBuild,
		LatestVersion:  m.Version,
		LatestBuild:    m.Build,
		Released:       m.Released,
		Changes:        m.Changes,
		CheckedAt:      time.Now(),
	}
	releaseUpdateMu.Unlock()

	if available {
		logger.Info("[ReleaseUpdate] newer release available: %s (build %s) -- running %s (build %s)",
			m.Version, m.Build, cur, curBuild)
	}
}

// getReleaseUpdateState returns a copy of the current release-update state.
func getReleaseUpdateState() ReleaseUpdateState {
	releaseUpdateMu.RLock()
	defer releaseUpdateMu.RUnlock()
	return releaseUpdateState
}

// releaseManifestPollInterval is how often the local release.json is stat'ed.
// On the build/download host a new manifest is published shortly before the
// gateway is restarted; with only the 6-hour check the banner never appeared
// in between.
const releaseManifestPollInterval = time.Minute

// localManifestModTime returns the modification time of the local
// release.json, or the zero time when there is none.
func localManifestModTime() time.Time {
	info, err := os.Stat(filepath.Join(agentDownloadsDir, "release.json"))
	if err != nil {
		return time.Time{}
	}
	return info.ModTime()
}

// startReleaseUpdateChecker runs the check on startup, then every
// releaseUpdateCheckInterval until shutdown, and additionally right after the
// local release.json changes (checked every releaseManifestPollInterval with a
// stat only).
func startReleaseUpdateChecker(shutdownCh <-chan struct{}) {
	runReleaseUpdateCheck()
	lastLocal := localManifestModTime()
	ticker := time.NewTicker(releaseUpdateCheckInterval)
	defer ticker.Stop()
	poll := time.NewTicker(releaseManifestPollInterval)
	defer poll.Stop()
	for {
		select {
		case <-shutdownCh:
			return
		case <-ticker.C:
			runReleaseUpdateCheck()
			lastLocal = localManifestModTime()
		case <-poll.C:
			if mt := localManifestModTime(); !mt.Equal(lastLocal) {
				lastLocal = mt
				runReleaseUpdateCheck()
			}
		}
	}
}

// HandleReleaseUpdate returns whether a newer Privycs release is available in the
// downloads folder, plus the changelog. Admin-only; read by the dashboard banner.
func (g *Gateway) HandleReleaseUpdate(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(getReleaseUpdateState()); err != nil {
		logger.Warning("[ReleaseUpdate] failed to encode state: %v", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
	}
}

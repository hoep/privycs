package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/hoep/privycs/pkg/logger"

	"github.com/hoep/privycs/pkg/security"
)

// GeolocationStatus represents the status of the geolocation databases
type GeolocationStatus struct {
	// City database
	Installed  bool   `json:"installed"`
	Version    string `json:"version"`
	LastUpdate string `json:"last_update"`
	FileSize   int64  `json:"file_size"`

	// ASN database
	ASNInstalled  bool   `json:"asn_installed"`
	ASNVersion    string `json:"asn_version"`
	ASNLastUpdate string `json:"asn_last_update"`
	ASNFileSize   int64  `json:"asn_file_size"`
}

// GitHubRelease represents a GitHub release
type GitHubRelease struct {
	TagName     string `json:"tag_name"`
	Name        string `json:"name"`
	PublishedAt string `json:"published_at"`
	Assets      []struct {
		Name               string `json:"name"`
		BrowserDownloadURL string `json:"browser_download_url"`
		Size               int    `json:"size"`
	} `json:"assets"`
}

const githubAPIURL = "https://api.github.com/repos/P3TERX/GeoLite.mmdb/releases/latest"

// Geolocation DB paths derive from the install base (PRIVYCS_BASE_PATH env /
// os.Executable derivation), never a hardcoded /opt/privycs. Go resolves the
// var dependency order (geolocationDir first), so declaration order is fine.
var (
	geolocationDir    = filepath.Join(privycsBasePath(), "data", "geolocation")
	geolocationDBPath = filepath.Join(geolocationDir, "GeoLite2-City.mmdb")
	asnDBPath         = filepath.Join(geolocationDir, "GeoLite2-ASN.mmdb")
	versionFile       = filepath.Join(geolocationDir, ".version")
	asnVersionFile    = filepath.Join(geolocationDir, ".version-asn")
)

// geoReadFile wraps os.ReadFile for the geolocation dir. The path always derives
// from privycsBasePath() (a fixed config dir), never user input; the #nosec sits
// on the call's own line so gosec honours it (it does not on an if-init line).
func geoReadFile(p string) ([]byte, error) {
	return os.ReadFile(p) // #nosec G304 -- geolocation path derives from privycsBasePath()
}

// handleGetGeolocationStatus returns the current status of the geolocation database

func (g *Gateway) handleGetGeolocationStatus(w http.ResponseWriter, r *http.Request) {
	status := g.getGeolocationStatus()

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, map[string]interface{}{
		"success": true,
		"status":  status,
	})
}

// handleDeployGeolocation downloads and installs the geolocation database
func (g *Gateway) handleDeployGeolocation(w http.ResponseWriter, r *http.Request) {
	logger.Info("Starting geolocation database deployment")

	// Create directory if not exists
	// Standard directory permissions - owner + group access
	if err := os.MkdirAll(geolocationDir, 0750); err != nil {
		logger.Error("Failed to create geolocation directory: %v", err)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		g.respondJSON(w, map[string]interface{}{
			"success": false,
			"message": fmt.Sprintf("Failed to create directory: %v", err),
		})
		return
	}

	// Fetch latest release info from GitHub
	release, err := g.fetchLatestRelease()
	if err != nil {
		logger.Error("Failed to fetch latest release: %v", err)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		g.respondJSON(w, map[string]interface{}{
			"success": false,
			"message": fmt.Sprintf("Failed to fetch latest release: %v", err),
		})
		return
	}

	// Find GeoLite2-City.mmdb and GeoLite2-ASN.mmdb assets
	var cityDownloadURL, asnDownloadURL string
	for _, asset := range release.Assets {
		if strings.Contains(asset.Name, "GeoLite2-City.mmdb") {
			cityDownloadURL = asset.BrowserDownloadURL
		}
		if strings.Contains(asset.Name, "GeoLite2-ASN.mmdb") {
			asnDownloadURL = asset.BrowserDownloadURL
		}
	}

	if cityDownloadURL == "" {
		logger.Error("GeoLite2-City.mmdb not found in release assets")
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		g.respondJSON(w, map[string]interface{}{
			"success": false,
			"message": "GeoLite2-City.mmdb not found in latest release",
		})
		return
	}

	if asnDownloadURL == "" {
		logger.Error("GeoLite2-ASN.mmdb not found in release assets")
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		g.respondJSON(w, map[string]interface{}{
			"success": false,
			"message": "GeoLite2-ASN.mmdb not found in latest release",
		})
		return
	}

	// Download City database
	logger.Info("Downloading GeoLite2-City.mmdb from: %s", cityDownloadURL)
	tmpCityFile := geolocationDBPath + ".tmp"
	if err := g.downloadFile(cityDownloadURL, tmpCityFile); err != nil {
		logger.Error("Failed to download City database: %v", err)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		g.respondJSON(w, map[string]interface{}{
			"success": false,
			"message": fmt.Sprintf("Failed to download City database: %v", err),
		})
		return
	}

	// Download ASN database
	logger.Info("Downloading GeoLite2-ASN.mmdb from: %s", asnDownloadURL)
	tmpASNFile := asnDBPath + ".tmp"
	if err := g.downloadFile(asnDownloadURL, tmpASNFile); err != nil {
		logger.Error("Failed to download ASN database: %v", err)
		_ = os.Remove(tmpCityFile) // Cleanup City temp file
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		g.respondJSON(w, map[string]interface{}{
			"success": false,
			"message": fmt.Sprintf("Failed to download ASN database: %v", err),
		})
		return
	}

	// Atomic move (rename) for City database
	if err := os.Rename(tmpCityFile, geolocationDBPath); err != nil {
		logger.Error("Failed to install City database: %v", err)
		_ = os.Remove(tmpCityFile) // Best-effort cleanup
		_ = os.Remove(tmpASNFile)  // Best-effort cleanup
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		g.respondJSON(w, map[string]interface{}{
			"success": false,
			"message": fmt.Sprintf("Failed to install City database: %v", err),
		})
		return
	}

	// Atomic move (rename) for ASN database
	if err := os.Rename(tmpASNFile, asnDBPath); err != nil {
		logger.Error("Failed to install ASN database: %v", err)
		_ = os.Remove(tmpASNFile) // Best-effort cleanup
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		g.respondJSON(w, map[string]interface{}{
			"success": false,
			"message": fmt.Sprintf("Failed to install ASN database: %v", err),
		})
		return
	}

	// Save version info for both databases
	// Version tracking file - owner only for security
	if err := os.WriteFile(versionFile, []byte(release.TagName), 0600); err != nil {
		logger.Warning("Failed to save City version file: %v", err)
	}
	if err := os.WriteFile(asnVersionFile, []byte(release.TagName), 0600); err != nil {
		logger.Warning("Failed to save ASN version file: %v", err)
	}

	logger.Info("[SUCCESS] Geolocation databases deployed successfully (version: %s)", release.TagName)

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, map[string]interface{}{
		"success": true,
		"message": fmt.Sprintf("Geolocation databases (City + ASN) deployed successfully (version: %s)", release.TagName),
		"version": release.TagName,
	})
}

// handleCheckGeolocationUpdate checks if a newer version is available
func (g *Gateway) handleCheckGeolocationUpdate(w http.ResponseWriter, r *http.Request) {
	logger.Info("Checking for geolocation database updates")

	// Get current version
	currentVersion := ""
	if data, err := geoReadFile(versionFile); err == nil {
		currentVersion = strings.TrimSpace(string(data))
	}

	// Fetch latest release
	release, err := g.fetchLatestRelease()
	if err != nil {
		logger.Error("Failed to fetch latest release: %v", err)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		g.respondJSON(w, map[string]interface{}{
			"success": false,
			"message": fmt.Sprintf("Failed to check for updates: %v", err),
		})
		return
	}

	updateAvailable := currentVersion != release.TagName

	// Find GeoLite2-City.mmdb asset download URL
	var downloadURL string
	for _, asset := range release.Assets {
		if strings.Contains(asset.Name, "GeoLite2-City.mmdb") {
			downloadURL = asset.BrowserDownloadURL
			break
		}
	}

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, map[string]interface{}{
		"success":          true,
		"update_available": updateAvailable,
		"current_version":  currentVersion,
		"latest_version":   release.TagName,
		"download_url":     downloadURL,
	})
}

// handleDownloadGeolocationUpdate downloads and installs the latest database version
func (g *Gateway) handleDownloadGeolocationUpdate(w http.ResponseWriter, r *http.Request) {
	logger.Info("Starting geolocation database update download")

	// Get current version
	currentVersion := ""
	if data, err := geoReadFile(versionFile); err == nil {
		currentVersion = strings.TrimSpace(string(data))
	}

	// Fetch latest release
	release, err := g.fetchLatestRelease()
	if err != nil {
		logger.Error("Failed to fetch latest release: %v", err)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		g.respondJSON(w, map[string]interface{}{
			"success": false,
			"message": fmt.Sprintf("Failed to fetch latest release: %v", err),
		})
		return
	}

	// Check if update is actually available
	if currentVersion == release.TagName {
		w.Header().Set("Content-Type", "application/json")
		g.respondJSON(w, map[string]interface{}{
			"success": false,
			"message": "Already have the latest version",
		})
		return
	}

	// Find GeoLite2-City.mmdb and GeoLite2-ASN.mmdb assets
	var cityDownloadURL, asnDownloadURL string
	for _, asset := range release.Assets {
		if strings.Contains(asset.Name, "GeoLite2-City.mmdb") {
			cityDownloadURL = asset.BrowserDownloadURL
		}
		if strings.Contains(asset.Name, "GeoLite2-ASN.mmdb") {
			asnDownloadURL = asset.BrowserDownloadURL
		}
	}

	if cityDownloadURL == "" {
		logger.Error("GeoLite2-City.mmdb not found in release assets")
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		g.respondJSON(w, map[string]interface{}{
			"success": false,
			"message": "GeoLite2-City.mmdb not found in latest release",
		})
		return
	}

	if asnDownloadURL == "" {
		logger.Error("GeoLite2-ASN.mmdb not found in release assets")
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		g.respondJSON(w, map[string]interface{}{
			"success": false,
			"message": "GeoLite2-ASN.mmdb not found in latest release",
		})
		return
	}

	// Download City database update
	logger.Info("Downloading GeoLite2-City.mmdb update from: %s", cityDownloadURL)
	tmpCityFile := geolocationDBPath + ".tmp"
	if err := g.downloadFile(cityDownloadURL, tmpCityFile); err != nil {
		logger.Error("Failed to download City database update: %v", err)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		g.respondJSON(w, map[string]interface{}{
			"success": false,
			"message": fmt.Sprintf("Failed to download City database update: %v", err),
		})
		return
	}

	// Download ASN database update
	logger.Info("Downloading GeoLite2-ASN.mmdb update from: %s", asnDownloadURL)
	tmpASNFile := asnDBPath + ".tmp"
	if err := g.downloadFile(asnDownloadURL, tmpASNFile); err != nil {
		logger.Error("Failed to download ASN database update: %v", err)
		_ = os.Remove(tmpCityFile) // Cleanup City temp file
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		g.respondJSON(w, map[string]interface{}{
			"success": false,
			"message": fmt.Sprintf("Failed to download ASN database update: %v", err),
		})
		return
	}

	// Atomic move (rename) - replaces old City database
	if err := os.Rename(tmpCityFile, geolocationDBPath); err != nil {
		logger.Error("Failed to install City database update: %v", err)
		_ = os.Remove(tmpCityFile) // Best-effort cleanup
		_ = os.Remove(tmpASNFile)  // Best-effort cleanup
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		g.respondJSON(w, map[string]interface{}{
			"success": false,
			"message": fmt.Sprintf("Failed to install City database update: %v", err),
		})
		return
	}

	// Atomic move (rename) - replaces old ASN database
	if err := os.Rename(tmpASNFile, asnDBPath); err != nil {
		logger.Error("Failed to install ASN database update: %v", err)
		_ = os.Remove(tmpASNFile) // Best-effort cleanup
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		g.respondJSON(w, map[string]interface{}{
			"success": false,
			"message": fmt.Sprintf("Failed to install ASN database update: %v", err),
		})
		return
	}

	// Save new version info for both databases
	// Version tracking file - owner only for security
	if err := os.WriteFile(versionFile, []byte(release.TagName), 0600); err != nil {
		logger.Warning("Failed to save City version file: %v", err)
	}
	if err := os.WriteFile(asnVersionFile, []byte(release.TagName), 0600); err != nil {
		logger.Warning("Failed to save ASN version file: %v", err)
	}

	logger.Info("[SUCCESS] Geolocation databases updated successfully (%s → %s)", currentVersion, release.TagName)

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, map[string]interface{}{
		"success":          true,
		"message":          fmt.Sprintf("Databases (City + ASN) updated successfully from %s to %s", currentVersion, release.TagName),
		"previous_version": currentVersion,
		"new_version":      release.TagName,
	})
}

// getGeolocationStatus returns the current installation status
func (g *Gateway) getGeolocationStatus() GeolocationStatus {
	status := GeolocationStatus{
		Installed:    false,
		ASNInstalled: false,
	}

	// Check if City database file exists
	if info, err := os.Stat(geolocationDBPath); err == nil {
		status.Installed = true
		status.FileSize = info.Size()
		status.LastUpdate = info.ModTime().Format(time.RFC3339)

		// Read version if available
		if data, err := geoReadFile(versionFile); err == nil {
			status.Version = strings.TrimSpace(string(data))
		}
	}

	// Check if ASN database file exists
	if info, err := os.Stat(asnDBPath); err == nil {
		status.ASNInstalled = true
		status.ASNFileSize = info.Size()
		status.ASNLastUpdate = info.ModTime().Format(time.RFC3339)

		// Read ASN version if available
		if data, err := geoReadFile(asnVersionFile); err == nil {
			status.ASNVersion = strings.TrimSpace(string(data))
		}
	}

	return status
}

// fetchLatestRelease fetches the latest release info from GitHub
func (g *Gateway) fetchLatestRelease() (*GitHubRelease, error) {
	resp, err := http.Get(githubAPIURL)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch GitHub API: %w", err)
	}
	defer func() {
		_ = resp.Body.Close()
	}()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GitHub API returned status: %d", resp.StatusCode)
	}

	var release GitHubRelease
	if err := json.NewDecoder(resp.Body).Decode(&release); err != nil {
		return nil, fmt.Errorf("failed to decode GitHub response: %w", err)
	}

	return &release, nil
}

// downloadFile downloads a file from URL to destination
func (g *Gateway) downloadFile(url, dest string) error {
	// Create HTTP client with timeout
	client := &http.Client{
		Timeout: 5 * time.Minute,
	}

	resp, err := client.Get(url)
	if err != nil {
		return fmt.Errorf("failed to download: %w", err)
	}
	defer func() {
		_ = resp.Body.Close()
	}()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("download failed with status: %d", resp.StatusCode)
	}

	// Validate destination path to prevent directory traversal
	if err := security.ValidatePath(dest); err != nil {
		return fmt.Errorf("destination path validation failed for '%s': %w", dest, err)
	}

	// Create destination file
	out, err := os.Create(dest) // #nosec G304 -- path validated by security.ValidatePath above
	if err != nil {
		return fmt.Errorf("failed to create file: %w", err)
	}
	defer func() {
		_ = out.Close()
	}()

	// Copy with progress (we could add progress reporting here later)
	_, err = io.Copy(out, resp.Body)
	if err != nil {
		return fmt.Errorf("failed to write file: %w", err)
	}

	return nil
}

// ensureGeolocationDirectory creates the geolocation directory if it doesn't exist
func ensureGeolocationDirectory() error {
	// Check if directory exists
	if _, err := os.Stat(geolocationDir); os.IsNotExist(err) {
		logger.Info("Creating geolocation directory: %s", geolocationDir)

		// Try a plain mkdir first. It succeeds whenever the base dir is writable
		// by the current user -- a user-owned install, or a temp dir under
		// `go test` (geolocationDir derives from the test binary's location via
		// privycsBasePath()). In that case we are done and must NOT shell out to
		// sudo: creating root-owned files inside the go build cache breaks its
		// cleanup and fails `go test` with "unlinkat ... permission denied".
		// #nosec G301 -- 0755 so the service user and nginx can traverse; matches mkdirWithSudo
		if err := os.MkdirAll(geolocationDir, 0o755); err == nil {
			return nil
		}

		// Root-owned system install (e.g. /opt/privycs owned by root): create
		// the directory and hand ownership to the service user via sudo.
		cmd := exec.Command("sudo", "mkdir", "-p", geolocationDir) // #nosec G204 -- fixed argv; only geolocationDir (config-derived) varies
		if output, err := cmd.CombinedOutput(); err != nil {
			return fmt.Errorf("failed to create directory: %v - %s", err, string(output))
		}

		// Set permissions
		cmd = exec.Command("sudo", "chmod", "755", geolocationDir) // #nosec G204 -- fixed argv; only geolocationDir (config-derived) varies
		if output, err := cmd.CombinedOutput(); err != nil {
			logger.Warning("Failed to set directory permissions: %v - %s", err, string(output))
		}

		// Set ownership to privycs user
		cmd = exec.Command("sudo", "chown", "-R", "privycs:privycs", geolocationDir) // #nosec G204 -- fixed argv; only geolocationDir (config-derived) varies
		if output, err := cmd.CombinedOutput(); err != nil {
			logger.Warning("Failed to set directory ownership: %v - %s", err, string(output))
		}
	}

	return nil
}

// init function to ensure directory exists on startup
func init() {
	if err := ensureGeolocationDirectory(); err != nil {
		logger.Error("Failed to ensure geolocation directory: %v", err)
	}
}

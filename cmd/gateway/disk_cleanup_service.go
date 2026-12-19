package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// DiskCleanupConfig holds the disk cleanup configuration
type DiskCleanupConfig struct {
	SuricataDays       int     `json:"suricata_days"`
	OpenVPNDays        int     `json:"openvpn_days"`
	PostgreSQLDays     int     `json:"postgresql_days"`
	WebBackupsKeep     int     `json:"web_backups_keep"`
	SuricataStatsMaxMB int     `json:"suricata_stats_max_mb"`
	PostgreSQLMaxMB    int     `json:"postgresql_max_mb"`
	OpenVPNMaxMB       int     `json:"openvpn_max_mb"`
	JournalMaxMB       int     `json:"journal_max_mb"`
	DiskWarningPercent int     `json:"disk_warning_percent"`
	AutoEnabled        bool    `json:"auto_enabled"`
	AutoHour           int     `json:"auto_hour"`
	LastRun            *string `json:"last_run"`
	LastResult         *string `json:"last_result"`
}

// DiskUsageInfo holds disk usage information
type DiskUsageInfo struct {
	TotalGB     int `json:"total_gb"`
	UsedGB      int `json:"used_gb"`
	FreeGB      int `json:"free_gb"`
	UsedPercent int `json:"used_percent"`
}

// CleanupResult holds the result of a cleanup operation
type CleanupResult struct {
	SuricataFiles       int      `json:"suricata_files"`
	OpenVPNFiles        int      `json:"openvpn_files"`
	PostgreSQLFiles     int      `json:"postgresql_files"`
	WebBackups          int      `json:"web_backups_removed"`
	StatsTruncated      bool     `json:"stats_truncated"`
	PostgreSQLTruncated bool     `json:"postgresql_truncated"`
	OpenVPNTruncated    bool     `json:"openvpn_truncated"`
	JournalVacuumed     bool     `json:"journal_vacuumed"`
	DiskWarning         bool     `json:"disk_warning"`
	DiskUsedPercent     int      `json:"disk_used_percent"`
	Errors              []string `json:"errors,omitempty"`
}

// diskCleanupHostApplyEnabled is false under go test. The cleanup deletes and
// truncates real files under /var/log and /var/www and vacuums the journal;
// a test must never do that to the host it runs on.
var diskCleanupHostApplyEnabled = !testing.Testing()

// errDiskCleanupRefusedInTest is returned instead of touching a host path
// from a test binary.
var errDiskCleanupRefusedInTest = fmt.Errorf("disk cleanup refused: host paths are not touched under go test")

// diskCleanupMayTouch reports whether path may be deleted or truncated: always
// in production, and under go test only inside the temp directory.
func diskCleanupMayTouch(path string) bool {
	if diskCleanupHostApplyEnabled {
		return true
	}
	tmp := filepath.Clean(os.TempDir()) + string(os.PathSeparator)
	return strings.HasPrefix(filepath.Clean(path)+string(os.PathSeparator), tmp)
}

// runDiskCleanup executes the disk cleanup based on configuration
func runDiskCleanup(config DiskCleanupConfig) CleanupResult {
	result := CleanupResult{}
	start := time.Now()

	logger.Info("[DiskCleanup] Starting cleanup (suricata=%dd, openvpn=%dd, postgresql=%dd, webbackups_keep=%d)",
		config.SuricataDays, config.OpenVPNDays, config.PostgreSQLDays, config.WebBackupsKeep)

	// 1. Suricata log cleanup
	suricataCount, err := cleanLogDirectory("/var/log/suricata/", "*.json", config.SuricataDays)
	if err != nil {
		result.Errors = append(result.Errors, fmt.Sprintf("suricata json: %v", err))
	}
	suricataLogCount, err := cleanLogDirectory("/var/log/suricata/", "*.log", config.SuricataDays)
	if err != nil {
		result.Errors = append(result.Errors, fmt.Sprintf("suricata log: %v", err))
	}
	result.SuricataFiles = suricataCount + suricataLogCount
	// Rotated/compressed copies (never the active *.log / *.eve.json themselves)
	result.SuricataFiles += cleanRotatedCopies(&result, "/var/log/suricata/", config.SuricataDays, "suricata")

	// Truncate suricata stats.log if over max size
	if config.SuricataStatsMaxMB > 0 {
		truncated, err := truncateFileIfOverSize("/var/log/suricata/stats.log", int64(config.SuricataStatsMaxMB)*1024*1024)
		if err != nil {
			result.Errors = append(result.Errors, fmt.Sprintf("suricata stats truncate: %v", err))
		}
		result.StatsTruncated = truncated
	}

	// 2. OpenVPN log cleanup
	openvpnCount, err := cleanLogDirectory("/var/log/openvpn/", "*.log", config.OpenVPNDays)
	if err != nil {
		result.Errors = append(result.Errors, fmt.Sprintf("openvpn: %v", err))
	}
	result.OpenVPNFiles = openvpnCount
	// Rotated/compressed copies (never the active openvpn.log itself)
	result.OpenVPNFiles += cleanRotatedCopies(&result, "/var/log/openvpn/", config.OpenVPNDays, "openvpn")

	// Truncate openvpn.log if over max size
	if config.OpenVPNMaxMB > 0 {
		truncated, err := truncateFileIfOverSize("/var/log/openvpn/openvpn.log", int64(config.OpenVPNMaxMB)*1024*1024)
		if err != nil {
			result.Errors = append(result.Errors, fmt.Sprintf("openvpn truncate: %v", err))
		}
		result.OpenVPNTruncated = truncated
	}

	// 3. PostgreSQL log cleanup
	pgCount, err := cleanLogDirectory("/var/log/postgresql/", "*.log", config.PostgreSQLDays)
	if err != nil {
		result.Errors = append(result.Errors, fmt.Sprintf("postgresql: %v", err))
	}
	result.PostgreSQLFiles = pgCount
	// Rotated/compressed copies (never the active postgresql-*-main.log itself)
	result.PostgreSQLFiles += cleanRotatedCopies(&result, "/var/log/postgresql/", config.PostgreSQLDays, "postgresql")

	// Truncate active PostgreSQL / pgbouncer logs if over max size
	if config.PostgreSQLMaxMB > 0 {
		pgLogs, _ := filepath.Glob("/var/log/postgresql/postgresql-*-main.log")
		pgLogs = append(pgLogs, "/var/log/postgresql/pgbouncer.log")
		for _, path := range pgLogs {
			truncated, err := truncateFileIfOverSize(path, int64(config.PostgreSQLMaxMB)*1024*1024)
			if err != nil {
				result.Errors = append(result.Errors, fmt.Sprintf("postgresql truncate (%s): %v", path, err))
			}
			if truncated {
				result.PostgreSQLTruncated = true
			}
		}
	}

	// Vacuum the systemd journal if over max size
	if config.JournalMaxMB > 0 {
		vacuumed, err := vacuumJournal(config.JournalMaxMB)
		if err != nil {
			result.Errors = append(result.Errors, fmt.Sprintf("journal vacuum: %v", err))
		}
		result.JournalVacuumed = vacuumed
	}

	// 4. Web deploy backups cleanup
	webBackupsRemoved, err := cleanWebDeployBackups(config.WebBackupsKeep)
	if err != nil {
		result.Errors = append(result.Errors, fmt.Sprintf("web backups: %v", err))
	}
	result.WebBackups = webBackupsRemoved

	// 5. Check disk usage
	diskInfo := getDiskUsage()
	result.DiskUsedPercent = diskInfo.UsedPercent
	if config.DiskWarningPercent > 0 && diskInfo.UsedPercent >= config.DiskWarningPercent {
		result.DiskWarning = true
		logger.Info("[DiskCleanup] WARNING: Disk usage %d%% exceeds threshold %d%%",
			diskInfo.UsedPercent, config.DiskWarningPercent)
	}

	duration := time.Since(start)
	logger.Info("[DiskCleanup] Completed in %s (suricata=%d, openvpn=%d, postgresql=%d, webbackups=%d, errors=%d)",
		duration.Round(time.Millisecond), result.SuricataFiles, result.OpenVPNFiles,
		result.PostgreSQLFiles, result.WebBackups, len(result.Errors))

	return result
}

// cleanLogDirectory removes log files older than the specified days
func cleanLogDirectory(directory, pattern string, days int) (int, error) {
	if days <= 0 {
		return 0, nil
	}

	// Check if directory exists
	if _, err := os.Stat(directory); os.IsNotExist(err) {
		return 0, nil // Directory does not exist, nothing to clean
	}

	// Count the matching files BEFORE deletion so the run summary can
	// report the real number of files removed (find -delete emits no count).
	// #nosec G204 -- command name is a constant; arguments are validated or internally-derived identifiers (interface/namespace/path/service/table), not unsanitized end-user input
	countCmd := exec.Command("sudo", "find", directory, "-name", pattern, "-mtime", fmt.Sprintf("+%d", days), "-type", "f")
	countOutput, _ := countCmd.CombinedOutput()
	count := 0
	for _, line := range strings.Split(strings.TrimSpace(string(countOutput)), "\n") {
		if strings.TrimSpace(line) != "" {
			count++
		}
	}

	if !diskCleanupMayTouch(directory) {
		return 0, errDiskCleanupRefusedInTest
	}
	// #nosec G204 -- command name is a constant; arguments are validated or internally-derived identifiers (interface/namespace/path/service/table), not unsanitized end-user input
	cmd := exec.Command("sudo", "find", directory, "-name", pattern, "-mtime", fmt.Sprintf("+%d", days), "-type", "f", "-delete")
	output, err := cmd.CombinedOutput()
	if err != nil {
		return 0, fmt.Errorf("find/delete in %s failed: %v: %s", directory, err, strings.TrimSpace(string(output)))
	}

	return count, nil
}

// cleanRotatedCopies deletes logrotate's rotated/compressed copies older than
// the given number of days. It matches ONLY suffixed globs ("*.log.*",
// "*.json.*", "*.gz") so the active/open log files (openvpn.log,
// postgresql-*-main.log, *.eve.json, *.log) are never touched -- deleting an
// open file would not free any space. Errors are appended to result; the
// number of files removed is returned.
func cleanRotatedCopies(result *CleanupResult, directory string, days int, label string) int {
	total := 0
	for _, pattern := range []string{"*.log.*", "*.json.*", "*.gz"} {
		n, err := cleanLogDirectory(directory, pattern, days)
		if err != nil {
			result.Errors = append(result.Errors, fmt.Sprintf("%s rotated %s: %v", label, pattern, err))
		}
		total += n
	}
	return total
}

// vacuumJournal shrinks the systemd journal to at most maxMB megabytes.
func vacuumJournal(maxMB int) (bool, error) {
	if !diskCleanupHostApplyEnabled {
		return false, errDiskCleanupRefusedInTest
	}
	// #nosec G204 -- command name is a constant; arguments are validated or internally-derived identifiers (interface/namespace/path/service/table), not unsanitized end-user input
	cmd := exec.Command("sudo", "journalctl", "--vacuum-size", fmt.Sprintf("%dM", maxMB))
	if output, err := cmd.CombinedOutput(); err != nil {
		return false, fmt.Errorf("journalctl vacuum failed: %v: %s", err, strings.TrimSpace(string(output)))
	}
	return true, nil
}

// truncateFileIfOverSize truncates a file if it exceeds the maximum size
func truncateFileIfOverSize(filePath string, maxBytes int64) (bool, error) {
	// Check if file exists using sudo stat
	// #nosec G204 -- command name is a constant; arguments are validated or internally-derived identifiers (interface/namespace/path/service/table), not unsanitized end-user input
	cmd := exec.Command("sudo", "stat", "--format=%s", filePath)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return false, nil // File does not exist or not accessible
	}

	sizeStr := strings.TrimSpace(string(output))
	size, err := strconv.ParseInt(sizeStr, 10, 64)
	if err != nil {
		return false, fmt.Errorf("failed to parse file size: %v", err)
	}

	if size <= maxBytes {
		return false, nil
	}

	logger.Info("[DiskCleanup] Truncating %s (%.1f MB > %d MB limit)",
		filePath, float64(size)/(1024*1024), maxBytes/(1024*1024))

	if !diskCleanupMayTouch(filePath) {
		return false, errDiskCleanupRefusedInTest
	}
	// #nosec G204 -- command name is a constant; arguments are validated or internally-derived identifiers (interface/namespace/path/service/table), not unsanitized end-user input
	truncCmd := exec.Command("sudo", "truncate", "-s", "0", filePath)
	if output, err := truncCmd.CombinedOutput(); err != nil {
		return false, fmt.Errorf("truncate failed: %v: %s", err, strings.TrimSpace(string(output)))
	}

	return true, nil
}

// cleanWebDeployBackups keeps only the N newest web deploy backups
func cleanWebDeployBackups(keepCount int) (int, error) {
	if keepCount <= 0 {
		return 0, nil
	}

	// Find all web deploy backup directories
	matches, err := filepath.Glob("/var/www/privycs.backup.*")
	if err != nil {
		return 0, fmt.Errorf("glob failed: %v", err)
	}

	if len(matches) <= keepCount {
		return 0, nil // Nothing to delete
	}

	// Sort by modification time (newest first)
	type fileEntry struct {
		path    string
		modTime time.Time
	}

	entries := make([]fileEntry, 0, len(matches))
	for _, m := range matches {
		info, err := os.Stat(m)
		if err != nil {
			continue
		}
		entries = append(entries, fileEntry{path: m, modTime: info.ModTime()})
	}

	sort.Slice(entries, func(i, j int) bool {
		return entries[i].modTime.After(entries[j].modTime)
	})

	// Delete everything beyond the keep count
	deleted := 0
	for i := keepCount; i < len(entries); i++ {
		if !diskCleanupMayTouch(entries[i].path) {
			return deleted, errDiskCleanupRefusedInTest
		}
		// #nosec G204 -- command name is a constant; arguments are validated or internally-derived identifiers (interface/namespace/path/service/table), not unsanitized end-user input
		cmd := exec.Command("sudo", "rm", "-rf", entries[i].path)
		if output, err := cmd.CombinedOutput(); err != nil {
			logger.Info("[DiskCleanup] Failed to remove %s: %v: %s", entries[i].path, err, strings.TrimSpace(string(output)))
		} else {
			deleted++
			logger.Info("[DiskCleanup] Removed old web backup: %s", filepath.Base(entries[i].path))
		}
	}

	return deleted, nil
}

// getDiskUsage returns current disk usage for the root filesystem
func getDiskUsage() DiskUsageInfo {
	info := DiskUsageInfo{}

	cmd := exec.Command("df", "--output=size,used,avail,pcent", "/")
	output, err := cmd.CombinedOutput()
	if err != nil {
		logger.Info("[DiskCleanup] Failed to get disk usage: %v", err)
		return info
	}

	lines := strings.Split(strings.TrimSpace(string(output)), "\n")
	if len(lines) < 2 {
		return info
	}

	// Parse the second line (first is header)
	fields := strings.Fields(lines[1])
	if len(fields) < 4 {
		return info
	}

	// Values are in 1K blocks
	if total, err := strconv.ParseInt(fields[0], 10, 64); err == nil {
		info.TotalGB = int(total / (1024 * 1024))
	}
	if used, err := strconv.ParseInt(fields[1], 10, 64); err == nil {
		info.UsedGB = int(used / (1024 * 1024))
	}
	if avail, err := strconv.ParseInt(fields[2], 10, 64); err == nil {
		info.FreeGB = int(avail / (1024 * 1024))
	}

	// Parse percentage (e.g., "46%")
	pctStr := strings.TrimSuffix(fields[3], "%")
	if pct, err := strconv.Atoi(pctStr); err == nil {
		info.UsedPercent = pct
	}

	return info
}

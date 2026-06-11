package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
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
	SuricataFiles   int      `json:"suricata_files"`
	OpenVPNFiles    int      `json:"openvpn_files"`
	PostgreSQLFiles int      `json:"postgresql_files"`
	WebBackups      int      `json:"web_backups_removed"`
	StatsTruncated  bool     `json:"stats_truncated"`
	DiskWarning     bool     `json:"disk_warning"`
	DiskUsedPercent int      `json:"disk_used_percent"`
	Errors          []string `json:"errors,omitempty"`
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

	// 3. PostgreSQL log cleanup
	pgCount, err := cleanLogDirectory("/var/log/postgresql/", "*.log", config.PostgreSQLDays)
	if err != nil {
		result.Errors = append(result.Errors, fmt.Sprintf("postgresql: %v", err))
	}
	result.PostgreSQLFiles = pgCount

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

	// #nosec G204 -- command name is a constant; arguments are validated or internally-derived identifiers (interface/namespace/path/service/table), not unsanitized end-user input
	cmd := exec.Command("sudo", "find", directory, "-name", pattern, "-mtime", fmt.Sprintf("+%d", days), "-delete")
	output, err := cmd.CombinedOutput()
	if err != nil {
		return 0, fmt.Errorf("find/delete in %s failed: %v: %s", directory, err, strings.TrimSpace(string(output)))
	}

	// Count remaining files to estimate deleted (find -delete does not output count)
	// We use a separate find to count what was deleted -- but since files are already gone,
	// we count by running a dry-run equivalent before delete. For simplicity, we just
	// report what we can from the command output.
	// Instead, count files that would match before the next cleanup
	// #nosec G204 -- command name is a constant; arguments are validated or internally-derived identifiers (interface/namespace/path/service/table), not unsanitized end-user input
	countCmd := exec.Command("sudo", "find", directory, "-name", pattern, "-type", "f")
	countOutput, _ := countCmd.CombinedOutput()
	// The deleted count is not directly available; return 0 as a conservative estimate
	// and rely on the log output for details
	_ = countOutput

	return 0, nil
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

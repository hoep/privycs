package main

import (
	"encoding/base64"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// ============================================================================
// AGENT CONFIG BACKUP / RESTORE
// ============================================================================
//
// Collects VPN and system configuration files into a tar.gz archive stored
// locally under /var/backups/privycs/. The gateway triggers operations via
// WebSocket messages; the agent responds with status/data messages.
//
// All file operations use execCommand() which auto-prepends sudo, so root-owned
// config files (e.g. /etc/wireguard/*.conf with 0600 perms) are fully accessible.
//
// Backed-up directories and paths:
//   - /etc/wireguard/, /etc/amnezia/amneziawg/
//   - /etc/swanctl/conf.d/, /etc/swanctl/x509/, /etc/swanctl/x509ca/, /etc/swanctl/private/
//   - /etc/openvpn/server/, /etc/openvpn/client/, /etc/openvpn/scripts/, /etc/openvpn/pki/
//   - /etc/iptables/
//   - /etc/sysctl.d/ (99-privycs* only)
//   - /etc/coredns/
//   - /etc/dnsmasq.d/ (all .conf files)
//   - /var/lib/privycs/ (runtime state)
//   - the autostart links of WireGuard, AmneziaWG and OpenVPN interfaces

// agentBackupDir is the local backup root; PRIVYCS_BACKUP_DIR relocates it
// (parity with the gateway side).
var agentBackupDir = func() string {
	if d := os.Getenv("PRIVYCS_BACKUP_DIR"); d != "" {
		return d
	}
	return "/var/backups/privycs"
}()

// agentBackupDirs are directories to include entirely in backups.
// The tar command will skip non-existent directories gracefully.
var agentBackupDirs = []string{
	"/etc/wireguard",
	"/etc/amnezia/amneziawg",
	"/etc/swanctl/conf.d",
	"/etc/swanctl/x509",
	"/etc/swanctl/x509ca",
	"/etc/swanctl/private",
	"/etc/openvpn/server",
	"/etc/openvpn/client",
	"/etc/openvpn/scripts",
	"/etc/openvpn/pki",
	"/etc/openvpn/overlays",
	"/etc/iptables",
	"/etc/coredns",
	"/var/lib/privycs",
}

// agentBackupGlobs are glob patterns for files in shared directories where we
// only want specific files (not the entire directory).
var agentBackupGlobs = []string{
	"/etc/sysctl.d/99-privycs*.conf",
	"/etc/dnsmasq.d/*.conf",
	"/etc/swanctl/swanctl.conf",
	"/etc/openvpn/update-resolv-conf",
	// Which interfaces start at boot: the links "systemctl enable" creates.
	systemdMultiUserWants + "wg-quick@*.service",
	systemdMultiUserWants + "awg-quick@*.service",
	systemdMultiUserWants + "openvpn-server@*.service",
}

const systemdMultiUserWants = "/etc/systemd/system/multi-user.target.wants/"

// handleAgentBackupCreate collects config files and creates a tar.gz archive.
// Uses sudo tar to read root-owned config files (WireGuard, StrongSwan, etc.).
func (w *WebSocketAgent) handleAgentBackupCreate(data map[string]interface{}) {
	logger.Info("[AgentBackup] Received create command")

	// Ensure backup directory exists
	mkdirCmd := execCommand("mkdir", "-p", agentBackupDir)
	if output, err := mkdirCmd.CombinedOutput(); err != nil {
		logger.Error("[AgentBackup] Failed to create backup dir: %v - %s", err, output)
		w.sendAgentBackupStatus("create", "error", "Failed to create backup directory", nil)
		return
	}

	// Generate filename with hostname for multi-agent identification
	hostname, _ := os.Hostname()
	if hostname == "" {
		hostname = w.config.AgentID
	}
	// Sanitize hostname for use in filename
	hostname = strings.Map(func(r rune) rune {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '-' || r == '_' {
			return r
		}
		return '_'
	}, hostname)
	timestamp := time.Now().Format("20060102_150405")
	filename := fmt.Sprintf("agent_backup_%s_%s.tar.gz", hostname, timestamp)
	archivePath := filepath.Join(agentBackupDir, filename)

	// Build list of existing paths to include
	var tarPaths []string
	for _, dir := range agentBackupDirs {
		// Check if directory exists (using sudo stat)
		checkCmd := execCommand("stat", dir)
		if _, err := checkCmd.CombinedOutput(); err == nil {
			tarPaths = append(tarPaths, dir)
		}
	}

	// Expand glob patterns using filepath.Glob (no shell injection risk)
	for _, pattern := range agentBackupGlobs {
		matches, err := filepath.Glob(pattern)
		if err == nil {
			tarPaths = append(tarPaths, matches...)
		}
	}

	if len(tarPaths) == 0 {
		logger.Info("[AgentBackup] No config files found to back up")
		w.sendAgentBackupStatus("create", "completed", "No config files found to back up", map[string]interface{}{
			"file_count": 0,
		})
		return
	}

	// Create tar.gz archive using sudo tar (handles root-owned files)
	tarArgs := append([]string{"tar", "czf", archivePath, "--ignore-failed-read"}, tarPaths...)
	tarCmd := execCommand(tarArgs[0], tarArgs[1:]...)
	tarOutput, err := tarCmd.CombinedOutput()
	if err != nil {
		// tar returns exit code 1 for "file changed as we read it" warnings,
		// which is non-fatal. Only fail on exit code 2 (fatal errors).
		outputStr := string(tarOutput)
		if !strings.Contains(outputStr, "Exiting with failure status") {
			logger.Debug("[AgentBackup] tar warnings (non-fatal): %s", outputStr)
		} else {
			logger.Error("[AgentBackup] tar failed: %v - %s", err, outputStr)
			_ = execCommand("rm", "-f", archivePath).Run()
			w.sendAgentBackupStatus("create", "error", fmt.Sprintf("Failed to create archive: %v", err), nil)
			return
		}
	}

	// The archive holds the private keys of the site.
	if output, err := execCommand("chmod", "600", archivePath).CombinedOutput(); err != nil {
		logger.Warning("[AgentBackup] Could not restrict access to %s: %v - %s", archivePath, err, output)
	}

	// List what was backed up using tar tzf
	listCmd := execCommand("tar", "tzf", archivePath)
	listOutput, _ := listCmd.CombinedOutput()
	backedUpFiles := []string{}
	for _, line := range strings.Split(strings.TrimSpace(string(listOutput)), "\n") {
		line = strings.TrimSpace(line)
		if line != "" && !strings.HasSuffix(line, "/") {
			backedUpFiles = append(backedUpFiles, "/"+line)
		}
	}

	// Get archive size
	statCmd := execCommand("stat", "--printf=%s", archivePath)
	statOutput, _ := statCmd.CombinedOutput()
	var sizeBytes int64
	_, _ = fmt.Sscanf(strings.TrimSpace(string(statOutput)), "%d", &sizeBytes)

	logger.Info("[AgentBackup] Created %s with %d files (%d bytes)", filename, len(backedUpFiles), sizeBytes)

	w.sendAgentBackupStatus("create", "completed", fmt.Sprintf("Backup created: %s", filename), map[string]interface{}{
		"filename":   filename,
		"file_count": len(backedUpFiles),
		"files":      backedUpFiles,
		"size_bytes": sizeBytes,
		"size_human": formatBackupSize(sizeBytes),
		"created_at": time.Now().Format(time.RFC3339),
	})
}

// handleAgentBackupList lists local backup archives.
func (w *WebSocketAgent) handleAgentBackupList(data map[string]interface{}) {
	logger.Info("[AgentBackup] Received list command")

	requestID, _ := data["request_id"].(string)

	// Use sudo ls to list backup directory (handles permission issues)
	lsCmd := execCommand("ls", "-1", agentBackupDir)
	output, err := lsCmd.CombinedOutput()
	if err != nil {
		// Directory might not exist yet
		w.sendAgentBackupResponse(requestID, "agent_backup_list", true, "No backups found", map[string]interface{}{
			"backups": []interface{}{},
			"count":   0,
		})
		return
	}

	var backups []map[string]interface{}
	for _, name := range strings.Split(strings.TrimSpace(string(output)), "\n") {
		name = strings.TrimSpace(name)
		if name == "" {
			continue
		}
		if !strings.HasPrefix(name, "agent_backup_") || !strings.HasSuffix(name, ".tar.gz") {
			continue
		}

		fullPath := filepath.Join(agentBackupDir, name)

		// Get file info using sudo stat
		statCmd := execCommand("stat", "--printf=%s\n%Y", fullPath)
		statOutput, statErr := statCmd.CombinedOutput()
		if statErr != nil {
			continue
		}

		lines := strings.Split(strings.TrimSpace(string(statOutput)), "\n")
		if len(lines) < 2 {
			continue
		}

		var sizeBytes int64
		var modEpoch int64
		_, _ = fmt.Sscanf(lines[0], "%d", &sizeBytes)
		_, _ = fmt.Sscanf(lines[1], "%d", &modEpoch)

		createdAt := time.Unix(modEpoch, 0)

		backups = append(backups, map[string]interface{}{
			"name":       name,
			"size_bytes": sizeBytes,
			"size_human": formatBackupSize(sizeBytes),
			"created_at": createdAt.Format(time.RFC3339),
		})
	}

	// Sort newest first
	sort.Slice(backups, func(i, j int) bool {
		return backups[i]["created_at"].(string) > backups[j]["created_at"].(string)
	})

	w.sendAgentBackupResponse(requestID, "agent_backup_list", true, "", map[string]interface{}{
		"backups": backups,
		"count":   len(backups),
	})
}

// handleAgentBackupDownload reads a backup archive and sends it base64-encoded via WebSocket.
func (w *WebSocketAgent) handleAgentBackupDownload(data map[string]interface{}) {
	logger.Info("[AgentBackup] Received download command")

	requestID, _ := data["request_id"].(string)
	filename, _ := data["filename"].(string)

	if filename == "" {
		w.sendAgentBackupResponse(requestID, "agent_backup_data", false, "Missing filename", nil)
		return
	}

	// Sanitize filename to prevent path traversal
	filename = filepath.Base(filename)
	if !strings.HasPrefix(filename, "agent_backup_") || !strings.HasSuffix(filename, ".tar.gz") {
		w.sendAgentBackupResponse(requestID, "agent_backup_data", false, "Invalid backup filename", nil)
		return
	}

	archivePath := filepath.Join(agentBackupDir, filename)

	// Read file using sudo cat (handles root-owned backup dir)
	catCmd := execCommand("cat", archivePath)
	fileData, err := catCmd.Output()
	if err != nil {
		w.sendAgentBackupResponse(requestID, "agent_backup_data", false, fmt.Sprintf("Failed to read backup: %v", err), nil)
		return
	}

	encoded := base64.StdEncoding.EncodeToString(fileData)

	logger.Info("[AgentBackup] Sending %s (%d bytes, %d encoded)", filename, len(fileData), len(encoded))

	w.sendAgentBackupResponse(requestID, "agent_backup_data", true, "", map[string]interface{}{
		"filename":   filename,
		"data":       encoded,
		"size_bytes": len(fileData),
	})
}

// handleAgentBackupRestore extracts a backup archive and restores config files.
// Uses sudo tar to extract with proper permissions, then restarts affected services.
func (w *WebSocketAgent) handleAgentBackupRestore(data map[string]interface{}) {
	logger.Info("[AgentBackup] Received restore command")

	filename, _ := data["filename"].(string)

	if filename == "" {
		w.sendAgentBackupStatus("restore", "error", "Missing filename for restore", nil)
		return
	}

	// Sanitize
	filename = filepath.Base(filename)
	if !strings.HasPrefix(filename, "agent_backup_") || !strings.HasSuffix(filename, ".tar.gz") {
		w.sendAgentBackupStatus("restore", "error", "Invalid backup filename", nil)
		return
	}

	archivePath := filepath.Join(agentBackupDir, filename)

	// Check file exists
	checkCmd := execCommand("stat", archivePath)
	if _, err := checkCmd.CombinedOutput(); err != nil {
		w.sendAgentBackupStatus("restore", "error", "Backup file not found", nil)
		return
	}

	// First, list archive contents to validate paths
	listCmd := execCommand("tar", "tzf", archivePath)
	listOutput, err := listCmd.CombinedOutput()
	if err != nil {
		w.sendAgentBackupStatus("restore", "error", fmt.Sprintf("Failed to read archive: %v", err), nil)
		return
	}

	var allowedFiles []string
	var skippedFiles []string
	for _, line := range strings.Split(strings.TrimSpace(string(listOutput)), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasSuffix(line, "/") {
			continue
		}
		targetPath := "/" + line
		if isAllowedRestorePath(targetPath) {
			allowedFiles = append(allowedFiles, line)
		} else {
			skippedFiles = append(skippedFiles, targetPath)
			logger.Debug("[AgentBackup] Skipping disallowed path: %s", targetPath)
		}
	}

	if len(allowedFiles) == 0 {
		w.sendAgentBackupStatus("restore", "error", "No restorable files found in archive", nil)
		return
	}

	// Extract archive to root using sudo tar
	// -C / means extract relative to root, restoring files to their original absolute paths
	// Only the allowed files: the list goes in by standard input, the skipped
	// ones used to be extracted all the same.
	extractCmd := execCommand("tar", "xzf", archivePath, "-C", "/", "--overwrite",
		"--verbatim-files-from", "--files-from=-")
	extractCmd.Stdin = strings.NewReader(strings.Join(allowedFiles, "\n") + "\n")
	extractOutput, err := extractCmd.CombinedOutput()
	var errors []string
	if err != nil {
		outputStr := strings.TrimSpace(string(extractOutput))
		if outputStr != "" {
			errors = append(errors, outputStr)
		}
		logger.Error("[AgentBackup] tar extract error: %v - %s", err, extractOutput)
	}

	restoredFiles := make([]string, 0, len(allowedFiles))
	for _, f := range allowedFiles {
		restoredFiles = append(restoredFiles, "/"+f)
	}

	logger.Info("[AgentBackup] Extracted %d files from %s", len(restoredFiles), filename)

	// Restart affected services
	restartResults := w.restartAffectedServices(restoredFiles)

	// Files on disk change nothing until the services have read them.
	services := make([]string, 0, len(restartResults))
	for service, result := range restartResults {
		if strings.HasPrefix(result, "failed") {
			services = append(services, service)
		}
	}
	sort.Strings(services)
	for _, service := range services {
		errors = append(errors, service+" "+restartResults[service])
	}

	status := "completed"
	message := fmt.Sprintf("Restored %d files from %s", len(restoredFiles), filename)
	if len(errors) > 0 {
		status = "completed_with_errors"
		message = fmt.Sprintf("Restored %d files with %d error(s): %s",
			len(restoredFiles), len(errors), strings.Join(errors, "; "))
	}
	if len(skippedFiles) > 0 {
		message += fmt.Sprintf(" (%d files skipped - disallowed paths)", len(skippedFiles))
	}

	logger.Info("[AgentBackup] Restore %s: %d files, %d errors", status, len(restoredFiles), len(errors))

	w.sendAgentBackupStatus("restore", status, message, map[string]interface{}{
		"filename":        filename,
		"restored_files":  restoredFiles,
		"file_count":      len(restoredFiles),
		"errors":          errors,
		"skipped_files":   skippedFiles,
		"service_restart": restartResults,
	})
}

// handleAgentBackupDelete deletes a local backup archive.
func (w *WebSocketAgent) handleAgentBackupDelete(data map[string]interface{}) {
	logger.Info("[AgentBackup] Received delete command")

	requestID, _ := data["request_id"].(string)
	filename, _ := data["filename"].(string)

	if filename == "" {
		w.sendAgentBackupResponse(requestID, "agent_backup_delete_result", false, "Missing filename", nil)
		return
	}

	filename = filepath.Base(filename)
	if !strings.HasPrefix(filename, "agent_backup_") || !strings.HasSuffix(filename, ".tar.gz") {
		w.sendAgentBackupResponse(requestID, "agent_backup_delete_result", false, "Invalid backup filename", nil)
		return
	}

	archivePath := filepath.Join(agentBackupDir, filename)

	rmCmd := execCommand("rm", "-f", archivePath)
	if output, err := rmCmd.CombinedOutput(); err != nil {
		w.sendAgentBackupResponse(requestID, "agent_backup_delete_result", false, fmt.Sprintf("Failed to delete: %v - %s", err, output), nil)
		return
	}

	logger.Info("[AgentBackup] Deleted %s", filename)
	w.sendAgentBackupResponse(requestID, "agent_backup_delete_result", true, fmt.Sprintf("Deleted %s", filename), nil)
}

// isAllowedRestorePath checks that a restore target is within expected config directories.
func isAllowedRestorePath(path string) bool {
	path = filepath.Clean(path)
	allowedPrefixes := []string{
		"/etc/wireguard/",
		"/etc/amnezia/amneziawg/",
		"/etc/swanctl/",
		"/etc/openvpn/",
		"/etc/iptables/",
		"/etc/sysctl.d/",
		"/etc/coredns/",
		"/etc/dnsmasq.d/",
		"/var/lib/privycs/",
		systemdMultiUserWants + "wg-quick@",
		systemdMultiUserWants + "awg-quick@",
		systemdMultiUserWants + "openvpn-server@",
	}
	for _, prefix := range allowedPrefixes {
		if strings.HasPrefix(path, prefix) {
			return true
		}
	}
	return false
}

// restartAffectedServices restarts services whose config files were restored.
func (w *WebSocketAgent) restartAffectedServices(restoredFiles []string) map[string]string {
	results := make(map[string]string)

	// Determine which services need restarting based on restored file paths
	wgUnits := map[string]string{} // unit -> name in the result
	needsStrongSwan := false
	openVPNUnits := map[string]string{}
	needsIptables, needsIP6tables := false, false
	needsSysctl := false

	for _, f := range restoredFiles {
		switch {
		case filepath.Dir(f) == "/etc/wireguard" && strings.HasSuffix(f, ".conf"):
			name := strings.TrimSuffix(filepath.Base(f), ".conf")
			wgUnits[VariantWireGuard.SystemdUnitName(name)] = "wireguard-" + name
		case filepath.Dir(f) == "/etc/amnezia/amneziawg" && strings.HasSuffix(f, ".conf"):
			name := strings.TrimSuffix(filepath.Base(f), ".conf")
			wgUnits[VariantAmneziaWG.SystemdUnitName(name)] = "amneziawg-" + name
		case strings.HasPrefix(f, "/etc/swanctl/"):
			needsStrongSwan = true
		case filepath.Dir(f) == "/etc/openvpn/server" && strings.HasSuffix(f, ".conf"):
			name := strings.TrimSuffix(filepath.Base(f), ".conf")
			openVPNUnits["openvpn-server@"+name] = "openvpn-" + name
		case f == "/etc/iptables/rules.v4":
			needsIptables = true
		case f == "/etc/iptables/rules.v6":
			needsIP6tables = true
		case strings.HasPrefix(f, "/etc/sysctl.d/"):
			needsSysctl = true
		}
	}

	if needsSysctl {
		cmd := execCommand("sysctl", "--system")
		if output, err := cmd.CombinedOutput(); err != nil {
			results["sysctl"] = fmt.Sprintf("failed: %v - %s", err, output)
		} else {
			results["sysctl"] = "reloaded"
		}
	}

	if needsIptables {
		cmd := execCommand("iptables-restore", "/etc/iptables/rules.v4")
		if output, err := cmd.CombinedOutput(); err != nil {
			results["iptables"] = fmt.Sprintf("failed: %v - %s", err, output)
		} else {
			results["iptables"] = "restored"
		}
	}

	if needsIP6tables {
		if output, err := execCommand("ip6tables-restore", "/etc/iptables/rules.v6").CombinedOutput(); err != nil {
			results["ip6tables"] = fmt.Sprintf("failed: %v - %s", err, output)
		} else {
			results["ip6tables"] = "restored"
		}
	}

	restartRestoredUnits(wgUnits, results)
	restartRestoredUnits(openVPNUnits, results)

	if needsStrongSwan {
		// The restored files are swanctl config, served by the swanctl
		// charon ("strongswan", named "strongswan-swanctl" on older Debian).
		// Never start the legacy strongswan-starter: a second charon splits
		// the UDP 500/4500 sockets from the loaded connections. Stop it
		// first so the restarted charon can bind the IKE ports.
		ensureSingleStrongSwanDaemon()
		cmd := execCommand("systemctl", "restart", "strongswan")
		if output, err := cmd.CombinedOutput(); err != nil {
			cmd2 := execCommand("systemctl", "restart", "strongswan-swanctl")
			if output2, err2 := cmd2.CombinedOutput(); err2 != nil {
				results["strongswan"] = fmt.Sprintf("failed: %v - %s / %v - %s", err, output, err2, output2)
			} else {
				results["strongswan"] = "restarted"
			}
		} else {
			results["strongswan"] = "restarted"
		}
	}

	return results
}

// restartRestoredUnits restarts the units whose configuration was restored. An
// interface that is switched off stays off: only enabled or running units are
// touched. "openvpn" and "wg-quick@*" did not reach the instances at all.
func restartRestoredUnits(units, results map[string]string) {
	names := make([]string, 0, len(units))
	for unit := range units {
		names = append(names, unit)
	}
	sort.Strings(names)
	for _, unit := range names {
		if execCommand("systemctl", "is-enabled", "--quiet", unit).Run() != nil &&
			execCommand("systemctl", "is-active", "--quiet", unit).Run() != nil {
			results[units[unit]] = "not active, left as it is"
			continue
		}
		if output, err := execCommand("systemctl", "restart", unit).CombinedOutput(); err != nil {
			results[units[unit]] = fmt.Sprintf("failed: %v - %s", err, strings.TrimSpace(string(output)))
		} else {
			results[units[unit]] = "restarted"
		}
	}
}

// sendAgentBackupStatus sends an async status update back to the gateway.
// operation is "create" or "restore": both report the same way, and a finished
// backup could end a restore that was still running.
func (w *WebSocketAgent) sendAgentBackupStatus(operation, status, message string, metadata map[string]interface{}) {
	data := map[string]interface{}{
		"operation": operation,
		"status":    status,
		"message":   message,
	}
	for k, v := range metadata {
		data[k] = v
	}

	_ = w.sendMessage(GatewayMessage{
		Type:      "agent_backup_status",
		AgentID:   w.config.AgentID,
		Timestamp: time.Now(),
		Data:      data,
	})
}

// sendAgentBackupResponse sends a request-response style message back to the gateway.
func (w *WebSocketAgent) sendAgentBackupResponse(requestID, msgType string, success bool, message string, data map[string]interface{}) {
	respData := map[string]interface{}{
		"success": success,
		"message": message,
	}
	for k, v := range data {
		respData[k] = v
	}

	_ = w.sendMessage(GatewayMessage{
		Type:      msgType,
		AgentID:   w.config.AgentID,
		Timestamp: time.Now(),
		RequestID: requestID,
		Data:      respData,
	})
}

// formatBackupSize returns a human-readable file size string.
func formatBackupSize(size int64) string {
	const (
		KB = 1024
		MB = KB * 1024
		GB = MB * 1024
	)
	switch {
	case size >= GB:
		return fmt.Sprintf("%.1f GB", float64(size)/float64(GB))
	case size >= MB:
		return fmt.Sprintf("%.1f MB", float64(size)/float64(MB))
	case size >= KB:
		return fmt.Sprintf("%.1f KB", float64(size)/float64(KB))
	default:
		return fmt.Sprintf("%d B", size)
	}
}

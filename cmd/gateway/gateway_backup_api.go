package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"

	"github.com/gorilla/mux"
)

// ============================================================================
// GATEWAY CONFIG BACKUP API
// ============================================================================
//
// Creates tar.gz archives of gateway-level configuration files that are NOT
// covered by the agent backup (which handles VPN configs) or the database
// backup (which handles PostgreSQL dumps).
//
// Gateway backup includes:
//   - NGINX reverse proxy configs
//   - Let's Encrypt SSL certificates + renewal configs
//   - Privycs application secrets (JWT keys, signing certs, agent mTLS, DKIM, Web PKI)
//   - DNS configs (CoreDNS, dnsmasq)
//   - Firewall rules (iptables v4/v6)
//   - Sysctl tuning (privycs-specific)
//   - Security tools (CrowdSec, Suricata)
//   - PostgreSQL server configuration (not data)
//   - Systemd service units (privycs-specific)
//   - Application env/config files
//
// All operations run locally on the gateway server (no WebSocket needed).
// Uses sudo for reading root-owned files (Let's Encrypt, PostgreSQL configs).

// gatewayBackupDir is the local backup root; PRIVYCS_BACKUP_DIR relocates it
// (e.g. onto a mounted volume). Single source for every gateway backup path.
var gatewayBackupDir = getEnvOrDefault("PRIVYCS_BACKUP_DIR", "/var/backups/privycs")

const gatewayBackupPrefix = "gateway_backup_"

// gatewayBackupDirs are directories to include entirely in backups.
var gatewayBackupDirs = []string{
	// NGINX reverse proxy
	"/etc/nginx/sites-available",
	"/etc/nginx/conf.d",
	// Let's Encrypt SSL (live certs, renewal configs, account keys)
	"/etc/letsencrypt/live",
	"/etc/letsencrypt/renewal",
	"/etc/letsencrypt/accounts",
	// Privycs application secrets
	privycsConfigDir + "/keys",
	privycsConfigDir + "/certs",
	signingCertDir,
	privycsConfigDir + "/web-pki",
	privycsConfigDir + "/openvpn",
	privycsConfigDir + "/ca",
	// DNS configuration
	"/etc/coredns",
	"/etc/dnsmasq.d",
	// Firewall
	"/etc/iptables",
	// Security tools
	"/etc/crowdsec",
	"/etc/suricata",
	// PostgreSQL server config (not data)
	"/etc/postgresql",
}

// gatewayBackupFiles are individual files to include.
var gatewayBackupFiles = []string{
	// NGINX main config
	"/etc/nginx/nginx.conf",
	// Privycs application config + secrets
	privycsConfigDir + "/agent-config.json",
	privycsConfigDir + "/dkim-private.key",
	// Sysctl tuning
	"/etc/sysctl.d/99-zz-privycs-agent.conf",
	"/etc/sysctl.d/99-privycs-agent.conf", // written by agents before 0.9.6.41
	"/etc/sysctl.d/99-privycs-ipv4-forward.conf",
	"/etc/sysctl.d/99-privycs-ipv6-forward.conf",
	// Systemd services
	"/etc/systemd/system/privycs-doh-proxy.service",
	"/etc/systemd/system/privycs-domain-routing-refresh.service",
	"/etc/systemd/system/privycs-domain-routing-refresh.timer",
}

// GatewayBackupHandler handles gateway config backup API requests
type GatewayBackupHandler struct {
	gateway *Gateway
}

// NewGatewayBackupHandler creates a new gateway backup handler
func NewGatewayBackupHandler(gateway *Gateway) *GatewayBackupHandler {
	return &GatewayBackupHandler{gateway: gateway}
}

// RegisterGatewayBackupRoutes registers gateway backup API routes
func (h *GatewayBackupHandler) RegisterGatewayBackupRoutes(router *mux.Router, auth *AuthMiddleware) {
	router.HandleFunc("/api/v1/backup/gateway/create", auth.RequireAdmin(h.HandleCreateGatewayBackup)).Methods("POST")
	router.HandleFunc("/api/v1/backup/gateway/list", auth.RequireAdmin(h.HandleListGatewayBackups)).Methods("GET")
	router.HandleFunc("/api/v1/backup/gateway/download/{name}", auth.RequireAdmin(h.HandleDownloadGatewayBackup)).Methods("GET")
	router.HandleFunc("/api/v1/backup/gateway/{name}", auth.RequireAdmin(h.HandleDeleteGatewayBackup)).Methods("DELETE")
}

// HandleCreateGatewayBackup creates a tar.gz archive of all gateway configs (async).
func (h *GatewayBackupHandler) HandleCreateGatewayBackup(w http.ResponseWriter, r *http.Request) {
	// Check if backup is already running
	operationsMutex.RLock()
	if op, exists := runningOperations["gateway_backup_create"]; exists && op.Status == "running" {
		operationsMutex.RUnlock()
		respondWithJSON(w, http.StatusConflict, map[string]interface{}{
			"success": false,
			"message": "A gateway backup operation is already running",
		})
		return
	}
	operationsMutex.RUnlock()

	opID := setOperationRunning("gateway_backup_create", "")

	go func() {
		// Use active backup location (local or remote mount)
		backupDir := h.getActiveBackupDir(r.Context())

		// Ensure backup directory exists
		// The archive is written with sudo tar, so the directory only has to
		// exist; the repair also lets the gateway's own database dump write here.
		if err := ensureBackupDirWritable(backupDir); err != nil {
			logger.Info("[GatewayBackup] %v", err)
		}
		if st, err := os.Stat(backupDir); err != nil || !st.IsDir() {
			setOperationCompleted("gateway_backup_create", false, "", fmt.Sprintf("Failed to create backup dir: %v", err))
			return
		}

		// Generate filename with hostname
		hostname, _ := os.Hostname()
		if hostname == "" {
			hostname = "gateway"
		}
		timestamp := time.Now().Format("20060102_150405")
		filename := fmt.Sprintf("%s%s_%s.tar.gz", gatewayBackupPrefix, hostname, timestamp)
		archivePath := filepath.Join(backupDir, filename)

		// Build list of existing paths to include
		var tarPaths []string
		for _, dir := range gatewayBackupDirs {
			if info, err := os.Stat(dir); err == nil && info.IsDir() {
				tarPaths = append(tarPaths, dir)
			}
		}
		for _, file := range gatewayBackupFiles {
			if _, err := os.Stat(file); err == nil {
				tarPaths = append(tarPaths, file)
			}
		}

		// Also capture .env.database from the project directory
		projectDir := getProjectDir()
		envDBFile := filepath.Join(projectDir, ".env.database")
		if _, err := os.Stat(envDBFile); err == nil {
			tarPaths = append(tarPaths, envDBFile)
		}

		// Capture user crontab
		crontabPath := ""
		crontabCmd := exec.Command("crontab", "-l")
		if crontabOutput, err := crontabCmd.Output(); err == nil && len(crontabOutput) > 0 {
			tmpCrontab := filepath.Join(os.TempDir(), "privycs_crontab_backup")
			if err := os.WriteFile(tmpCrontab, crontabOutput, 0600); err == nil {
				tarPaths = append(tarPaths, tmpCrontab)
				crontabPath = tmpCrontab
			}
		}

		if len(tarPaths) == 0 {
			setOperationCompleted("gateway_backup_create", false, "", "No config files found to back up")
			return
		}

		// Create tar.gz archive using sudo tar (handles root-owned files like letsencrypt)
		tarArgs := []string{"tar", "czf", archivePath, "--ignore-failed-read", "--warning=no-file-changed"}
		tarArgs = append(tarArgs, tarPaths...)
		// #nosec G204 -- command name is a constant; arguments are validated or internally-derived identifiers (interface/namespace/path/service/table), not unsanitized end-user input
		tarCmd := exec.Command("sudo", tarArgs...)

		tarOutput, err := tarCmd.CombinedOutput()
		if err != nil {
			outputStr := string(tarOutput)
			// tar exit code 1 = warnings (non-fatal), exit code 2 = fatal
			if strings.Contains(outputStr, "Exiting with failure status") {
				setOperationCompleted("gateway_backup_create", false, "", fmt.Sprintf("tar failed: %v - %s", err, outputStr))
				_ = os.Remove(archivePath)
				if crontabPath != "" {
					_ = os.Remove(crontabPath)
				}
				return
			}
			logger.Info("[GatewayBackup] tar warnings (non-fatal): %s", outputStr)
		}

		// Clean up temp crontab file
		if crontabPath != "" {
			_ = os.Remove(crontabPath)
		}

		// Get archive info
		info, _ := os.Stat(archivePath)
		sizeStr := ""
		if info != nil {
			sizeStr = formatFileSize(info.Size())
		}

		// Count files in archive
		// #nosec G204 -- command name is a constant; arguments are validated or internally-derived identifiers (interface/namespace/path/service/table), not unsanitized end-user input
		listCmd := exec.Command("sudo", "tar", "tzf", archivePath)
		listOutput, _ := listCmd.CombinedOutput()
		fileCount := 0
		for _, line := range strings.Split(string(listOutput), "\n") {
			line = strings.TrimSpace(line)
			if line != "" && !strings.HasSuffix(line, "/") {
				fileCount++
			}
		}

		logger.Info("[GatewayBackup] Created %s with %d files (%s)", filename, fileCount, sizeStr)
		setOperationCompleted("gateway_backup_create", true,
			fmt.Sprintf("Gateway backup created: %s (%d files, %s)", filename, fileCount, sizeStr), "")
	}()

	respondWithJSON(w, http.StatusAccepted, map[string]interface{}{
		"success":      true,
		"message":      "Gateway backup operation started",
		"operation_id": opID,
	})
}

// getActiveBackupDir returns the current backup location from DB or default
func (h *GatewayBackupHandler) getActiveBackupDir(ctx context.Context) string {
	loc, err := repository.NewServerSettingsSQL(h.gateway.connectionPool.GetDB()).GetBackupLocationOrDefault(ctx)
	if err != nil || loc == "" {
		return gatewayBackupDir
	}
	return loc
}

// findGatewayBackupFile searches both active and local dirs for a gateway backup
func (h *GatewayBackupHandler) findGatewayBackupFile(ctx context.Context, name string) string {
	activeDir := h.getActiveBackupDir(ctx)
	path := filepath.Join(activeDir, name)
	if _, err := os.Stat(path); err == nil {
		return path
	}
	if activeDir != gatewayBackupDir {
		path = filepath.Join(gatewayBackupDir, name)
		if _, err := os.Stat(path); err == nil {
			return path
		}
	}
	return ""
}

// HandleListGatewayBackups returns a list of available gateway backups.
func (h *GatewayBackupHandler) HandleListGatewayBackups(w http.ResponseWriter, r *http.Request) {
	activeDir := h.getActiveBackupDir(r.Context())

	// Scan both local and remote (if different)
	dirs := []struct {
		path     string
		location string
	}{
		{activeDir, "remote"},
	}
	if activeDir != gatewayBackupDir {
		dirs = append(dirs, struct {
			path     string
			location string
		}{gatewayBackupDir, "local"})
	} else {
		dirs[0].location = "local"
	}

	var backups []BackupInfo
	seen := map[string]bool{}

	for _, d := range dirs {
		entries, err := os.ReadDir(d.path)
		if err != nil {
			continue
		}
		for _, entry := range entries {
			if entry.IsDir() {
				continue
			}
			name := entry.Name()
			if !strings.HasPrefix(name, gatewayBackupPrefix) || !strings.HasSuffix(name, ".tar.gz") {
				continue
			}
			if seen[name] {
				continue
			}
			seen[name] = true

			info, err := entry.Info()
			if err != nil {
				continue
			}

			backups = append(backups, BackupInfo{
				Name:      name,
				Size:      info.Size(),
				SizeHuman: formatFileSize(info.Size()),
				CreatedAt: info.ModTime(),
				Location:  d.location,
				Path:      d.path,
			})
		}
	}

	// Sort newest first
	sort.Slice(backups, func(i, j int) bool {
		return backups[i].CreatedAt.After(backups[j].CreatedAt)
	})

	respondWithJSON(w, http.StatusOK, map[string]interface{}{
		"success":         true,
		"data":            backups,
		"count":           len(backups),
		"backup_location": activeDir,
	})
}

// HandleDownloadGatewayBackup serves a gateway backup file for download.
func (h *GatewayBackupHandler) HandleDownloadGatewayBackup(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	name := filepath.Base(vars["name"])

	if !strings.HasPrefix(name, gatewayBackupPrefix) || !strings.HasSuffix(name, ".tar.gz") {
		respondWithError(w, http.StatusBadRequest, "Invalid backup filename", nil)
		return
	}

	backupPath := h.findGatewayBackupFile(r.Context(), name)
	if backupPath == "" {
		respondWithError(w, http.StatusNotFound, "Backup file not found", nil)
		return
	}

	info, err := os.Stat(backupPath)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to access backup file", err)
		return
	}

	w.Header().Set("Content-Type", "application/gzip")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%s", name))
	w.Header().Set("Content-Length", fmt.Sprintf("%d", info.Size()))

	http.ServeFile(w, r, backupPath)
}

// HandleDeleteGatewayBackup deletes a gateway backup file.
func (h *GatewayBackupHandler) HandleDeleteGatewayBackup(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	name := filepath.Base(vars["name"])

	if !strings.HasPrefix(name, gatewayBackupPrefix) || !strings.HasSuffix(name, ".tar.gz") {
		respondWithError(w, http.StatusBadRequest, "Invalid backup filename", nil)
		return
	}

	backupPath := h.findGatewayBackupFile(r.Context(), name)
	if backupPath == "" {
		respondWithError(w, http.StatusNotFound, "Backup file not found", nil)
		return
	}

	if err := os.Remove(backupPath); err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to delete backup file", err)
		return
	}

	logger.Info("[GatewayBackup] Deleted backup: %s", name)

	respondWithJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"message": fmt.Sprintf("Backup %s deleted", name),
	})
}

// getProjectDir returns the project working directory.
func getProjectDir() string {
	dir, err := os.Getwd()
	if err != nil {
		return "/opt/privycs"
	}
	return dir
}

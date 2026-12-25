package main

import (
	"context"
	"errors"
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

// gatewayBackupPaths are the files, directories and patterns in a gateway
// configuration backup, manual and scheduled alike. They used to be two lists:
// the manual one had no /etc/privycs/secrets.env, the scheduled one only the
// links of sites-enabled, and both had the links in letsencrypt/live without
// the certificates in letsencrypt/archive they point to.
var gatewayBackupPaths = []string{
	"/etc/nginx/nginx.conf",
	"/etc/nginx/sites-available",
	"/etc/nginx/sites-enabled",
	"/etc/nginx/conf.d",
	"/etc/letsencrypt",
	// Application configuration, keys, certificates and secrets
	privycsConfigDir,
	signingCertDir,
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
	"/etc/sysctl.d/99-*privycs*.conf",
	"/etc/systemd/system/privycs*",
}

// configFileOutsideConfigDir returns privycs.json, which holds the domain of the
// gateway and the identity of the agent on this server, unless the archive has it
// with privycsConfigDir. The path can be relative and contain a link; restoring
// needs the real one.
func configFileOutsideConfigDir() string {
	path, err := filepath.Abs(privycsConfigPath())
	if err != nil {
		return ""
	}
	if path, err = filepath.EvalSymlinks(path); err != nil || strings.HasPrefix(path, privycsConfigDir+"/") {
		return ""
	}
	return path
}

func isRegularFile(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.Mode().IsRegular()
}

// writeGatewayArchive stores the gateway configuration as a tar.gz in dir and
// returns its name and the number of files. An archive that failed is removed.
func writeGatewayArchive(dir string) (filename string, files int, err error) {
	hostname, _ := os.Hostname()
	if hostname == "" {
		hostname = "gateway"
	}
	filename = fmt.Sprintf("%s%s_%s.tar.gz", gatewayBackupPrefix, hostname, time.Now().Format("20060102_150405"))
	archive := filepath.Join(dir, filename)

	var paths []string
	for _, pattern := range gatewayBackupPaths {
		matches, _ := filepath.Glob(pattern)
		paths = append(paths, matches...)
	}
	envFile := filepath.Join(getProjectDir(), ".env.database")
	if _, err := os.Stat(envFile); err == nil {
		paths = append(paths, envFile)
	}
	if config := configFileOutsideConfigDir(); config != "" {
		paths = append(paths, config)
		// The signing key the agent on this server expects from the gateway.
		if pinned := filepath.Join(filepath.Dir(config), "gateway_signing_pub.key"); isRegularFile(pinned) {
			paths = append(paths, pinned)
		}
	}
	if crontab, err := exec.Command("crontab", "-l").Output(); err == nil && len(crontab) > 0 {
		tmpDir, err := os.MkdirTemp("", "privycs_crontab_*")
		if err == nil {
			defer func() { _ = os.RemoveAll(tmpDir) }()
			tmp := filepath.Join(tmpDir, "privycs_crontab_backup")
			if os.WriteFile(tmp, crontab, 0600) == nil {
				paths = append(paths, tmp)
			}
		}
	}
	if len(paths) == 0 {
		return "", 0, fmt.Errorf("no configuration files found to back up")
	}

	// The archive holds private keys. Created here, it belongs to the gateway
	// user and nobody else can read it; tar, which runs as root, only fills it.
	// #nosec G304 -- the name is built above, not user input
	if f, err := os.OpenFile(archive, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0600); err == nil {
		_ = f.Close()
	}
	args := append([]string{"tar", "czf", archive, "--ignore-failed-read", "--warning=no-file-changed"}, paths...)
	// Exit code 1 only means that a file changed while it was read.
	out, err := execCommand("sudo", args...).CombinedOutput()
	if exit := (*exec.ExitError)(nil); err != nil && (!errors.As(err, &exit) || exit.ExitCode() != 1) {
		_ = os.Remove(archive)
		return "", 0, fmt.Errorf("tar failed: %w: %s", err, strings.TrimSpace(string(out)))
	}

	// A stream that ends early lists fewer files and fails here.
	list, err := execCommand("sudo", "tar", "tzf", archive).Output()
	if err != nil {
		_ = os.Remove(archive)
		return "", 0, fmt.Errorf("the archive cannot be read back: %w", err)
	}
	for _, line := range strings.Split(string(list), "\n") {
		if line != "" && !strings.HasSuffix(line, "/") {
			files++
		}
	}
	return filename, files, nil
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
		// Not the request's context: that one has ended with the answer.
		backupDir := usableBackupDir(h.getActiveBackupDir(context.Background()))

		// The archive is written with sudo tar, so the directory only has to
		// exist; the repair also lets the gateway's own database dump write here.
		if err := ensureBackupDirWritable(backupDir); err != nil {
			logger.Info("[GatewayBackup] %v", err)
		}
		filename, files, err := writeGatewayArchive(backupDir)
		if err != nil {
			setOperationCompleted("gateway_backup_create", false, "", err.Error())
			return
		}
		sizeStr := ""
		if info, err := os.Stat(filepath.Join(backupDir, filename)); err == nil {
			sizeStr = ", " + formatFileSize(info.Size())
		}
		logger.Info("[GatewayBackup] Created %s with %d files%s", filename, files, sizeStr)
		setOperationCompleted("gateway_backup_create", true,
			fmt.Sprintf("Gateway backup created: %s (%d files%s)", filename, files, sizeStr), "")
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

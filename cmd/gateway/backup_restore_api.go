package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"time"

	"github.com/gorilla/mux"
	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"
)

// BackupRestoreHandler handles backup and restore API requests
type BackupRestoreHandler struct {
	gateway *Gateway
	db      *sql.DB
}

// NewBackupRestoreHandler creates a new backup/restore handler
func NewBackupRestoreHandler(gateway *Gateway) *BackupRestoreHandler {
	return &BackupRestoreHandler{
		gateway: gateway,
		db:      gateway.connectionPool.GetDB(),
	}
}

// RegisterBackupRestoreRoutes registers backup/restore API routes with authentication
func (h *BackupRestoreHandler) RegisterBackupRestoreRoutes(router *mux.Router, auth *AuthMiddleware) {
	router.HandleFunc("/api/v1/backup/create", auth.RequireAdmin(h.HandleCreateBackup)).Methods("POST")
	router.HandleFunc("/api/v1/backup/list", auth.RequireAdmin(h.HandleListBackups)).Methods("GET")
	router.HandleFunc("/api/v1/backup/download/{name}", auth.RequireAdmin(h.HandleDownloadBackup)).Methods("GET")
	router.HandleFunc("/api/v1/backup/restore", auth.RequireAdmin(h.HandleRestoreBackup)).Methods("POST")
	router.HandleFunc("/api/v1/backup/{name}", auth.RequireAdmin(h.HandleDeleteBackup)).Methods("DELETE")
}

// BackupInfo represents metadata about a backup file
type BackupInfo struct {
	Name      string    `json:"name"`
	Size      int64     `json:"size"`
	SizeHuman string    `json:"size_human"`
	CreatedAt time.Time `json:"created_at"`
	Location  string    `json:"location,omitempty"` // "local" or "remote"
	Path      string    `json:"path,omitempty"`     // full directory path
}

// getBackupLocation reads the backup location from server_settings or returns default
func (h *BackupRestoreHandler) getBackupLocation(ctx context.Context) string {
	var location sql.NullString
	err := repository.NewServerSettingsSQL(h.db).GetBackupLocationRow(ctx).Scan(&location)
	if err != nil || !location.Valid || location.String == "" {
		return gatewayBackupDir
	}
	return location.String
}

// findBackupFile searches both active and local directories for a backup file
func (h *BackupRestoreHandler) findBackupFile(ctx context.Context, name string) string {
	activeDir := h.getBackupLocation(ctx)
	localDir := gatewayBackupDir

	// Check active location first
	path := filepath.Join(activeDir, name)
	if _, err := os.Stat(path); err == nil {
		return path
	}
	// Check local fallback
	if activeDir != localDir {
		path = filepath.Join(localDir, name)
		if _, err := os.Stat(path); err == nil {
			return path
		}
	}
	return ""
}

// getDBConfig reads database configuration from privycs.json
func getDBConfig() (host string, port int, user, password, dbname string, err error) {
	configData, err := os.ReadFile(privycsConfigPath())
	if err != nil {
		return "", 0, "", "", "", fmt.Errorf("failed to read config file: %w", err)
	}

	var config map[string]interface{}
	if err := json.Unmarshal(configData, &config); err != nil {
		return "", 0, "", "", "", fmt.Errorf("failed to parse config: %w", err)
	}

	dbConfig, ok := config["database"].(map[string]interface{})
	if !ok {
		return "", 0, "", "", "", fmt.Errorf("database section not found in config")
	}

	host, _ = dbConfig["host"].(string)
	portFloat, _ := dbConfig["port"].(float64)
	port = int(portFloat)
	user, _ = dbConfig["username"].(string)
	password, _ = dbConfig["password"].(string)
	dbname, _ = dbConfig["name"].(string)

	if host == "" || port == 0 || user == "" || dbname == "" {
		return "", 0, "", "", "", fmt.Errorf("incomplete database configuration")
	}

	return host, port, user, password, dbname, nil
}

// formatFileSize returns a human-readable file size
func formatFileSize(size int64) string {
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

// HandleCreateBackup creates a database backup (async operation)
func (h *BackupRestoreHandler) HandleCreateBackup(w http.ResponseWriter, r *http.Request) {
	// Check if backup is already running
	operationsMutex.RLock()
	if op, exists := runningOperations["backup_create"]; exists && op.Status == "running" {
		operationsMutex.RUnlock()
		respondWithJSON(w, http.StatusConflict, map[string]interface{}{
			"success": false,
			"message": "A backup operation is already running",
		})
		return
	}
	operationsMutex.RUnlock()

	backupDir := usableBackupDir(h.getBackupLocation(r.Context()))

	// Ensure backup directory exists
	if err := ensureBackupDirWritable(backupDir); err != nil {
		respondWithError(w, http.StatusInternalServerError, "Backup directory is not writable", err)
		return
	}

	// Backup scope: optional ?scope= override, else the persisted config.
	db := h.gateway.connectionPool.GetDB()
	scope := r.URL.Query().Get("scope")
	if !isValidBackupScope(scope) {
		scope = configuredBackupScope(r.Context(), db)
	}

	// Generate filename with timestamp + scope (scope is parsed back out of the
	// filename by the list/UI; legacy files without a suffix read as "full").
	timestamp := time.Now().Format("20060102_150405")
	filename := fmt.Sprintf("privycs_backup_%s_%s.sql.gz", timestamp, scope)
	backupPath := filepath.Join(backupDir, filename)

	// Start async backup operation
	opID := setOperationRunning("backup_create", filename)

	go func() {
		// Decoupled context -- the HTTP request returns 202 immediately while
		// this runs; generous timeout for a full-DB dump.
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Minute)
		defer cancel()

		logger.Info("[Backup] Starting %s backup to %s", scope, backupPath)
		size, err := h.gateway.dumpDatabase(ctx, scope, backupPath)
		if err != nil {
			setOperationCompleted("backup_create", false, "", err.Error())
			return
		}
		sizeStr := formatFileSize(size)

		logger.Info("[Backup] Backup completed: %s (%s)", filename, sizeStr)
		setOperationCompleted("backup_create", true, fmt.Sprintf("Backup created: %s (%s)", filename, sizeStr), "")
	}()

	respondWithJSON(w, http.StatusAccepted, map[string]interface{}{
		"success":      true,
		"message":      "Backup operation started",
		"operation_id": opID,
		"filename":     filename,
	})
}

// HandleListBackups returns a list of available backups
func (h *BackupRestoreHandler) HandleListBackups(w http.ResponseWriter, r *http.Request) {
	activeDir := h.getBackupLocation(r.Context())
	localDir := gatewayBackupDir

	// Scan both local and remote (if different) for a consolidated view
	dirs := []struct {
		path     string
		location string
	}{
		{activeDir, "remote"},
	}
	if activeDir != localDir {
		dirs = append(dirs, struct {
			path     string
			location string
		}{localDir, "local"})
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
			if !isDatabaseBackupName(name) {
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

	// Sort by creation date, newest first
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

// HandleDownloadBackup serves a backup file for download
func (h *BackupRestoreHandler) HandleDownloadBackup(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	name := vars["name"]

	// Sanitize filename to prevent path traversal
	name = filepath.Base(name)
	if !isDatabaseBackupName(name) {
		respondWithError(w, http.StatusBadRequest, "Invalid backup filename", nil)
		return
	}

	backupPath := h.findBackupFile(r.Context(), name)
	if backupPath == "" {
		respondWithError(w, http.StatusNotFound, "Backup file not found", nil)
		return
	}

	info, err := os.Stat(backupPath)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to access backup file", err)
		return
	}

	// Set headers for file download
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%s", name))
	w.Header().Set("Content-Length", fmt.Sprintf("%d", info.Size()))

	http.ServeFile(w, r, backupPath)
}

// HandleDeleteBackup deletes a backup file
func (h *BackupRestoreHandler) HandleDeleteBackup(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	name := vars["name"]

	// Sanitize filename to prevent path traversal
	name = filepath.Base(name)
	if !isDatabaseBackupName(name) {
		respondWithError(w, http.StatusBadRequest, "Invalid backup filename", nil)
		return
	}

	backupPath := h.findBackupFile(r.Context(), name)
	if backupPath == "" {
		respondWithError(w, http.StatusNotFound, "Backup file not found", nil)
		return
	}

	if err := os.Remove(backupPath); err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to delete backup file", err)
		return
	}

	logger.Info("[Backup] Deleted backup: %s", name)

	respondWithJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"message": fmt.Sprintf("Backup %s deleted", name),
	})
}

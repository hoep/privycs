package main

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"
)

// HandleGetBackupMount returns the current remote mount configuration
func (g *Gateway) HandleGetBackupMount(w http.ResponseWriter, r *http.Request) {
	config := g.readMountConfig(r.Context())

	// Check live mount status
	mounted, freeSpace, _ := g.checkMountStatus(config.MountPoint)
	if mounted {
		config.Status = "mounted"
	} else if config.Status == "mounted" {
		config.Status = "unmounted"
	}

	// Full disk usage (total/used/percent) for the storage donut; zero when unmounted
	totalSpace, usedSpace, _, usedPercent := g.getMountUsage(config.MountPoint)

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"config": map[string]interface{}{
			"enabled":      config.Enabled,
			"type":         config.Type,
			"server":       config.Server,
			"username":     config.Username,
			"share":        config.Share,
			"has_password": config.PasswordEncrypted != "",
			"has_ssh_key":  config.SSHKeyEncrypted != "",
			"options":      config.Options,
			"mount_point":  config.MountPoint,
			"status":       config.Status,
			"last_error":   config.LastError,
			"free_space":   freeSpace,
			"total_space":  totalSpace,
			"used_space":   usedSpace,
			"used_percent": usedPercent,
			"mounted":      mounted,
		},
	})
}

// HandleUpdateBackupMount saves the remote mount configuration
func (g *Gateway) HandleUpdateBackupMount(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Enabled    *bool   `json:"enabled"`
		Type       *string `json:"type"`
		Server     *string `json:"server"`
		Share      *string `json:"share"`
		Username   *string `json:"username"`
		Password   *string `json:"password"`
		SSHKey     *string `json:"ssh_key"`
		Options    *string `json:"options"`
		MountPoint *string `json:"mount_point"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request", nil)
		return
	}

	if req.Type != nil && *req.Type != "smb" && *req.Type != "nfs" && *req.Type != "sftp" {
		respondWithError(w, http.StatusBadRequest, "Invalid mount type. Must be smb, nfs, or sftp", nil)
		return
	}

	repo := repository.NewServerSettingsSQL(g.connectionPool.GetDB())
	var saveErr error
	save := func(column string, value interface{}) {
		if saveErr == nil {
			saveErr = repo.UpdateBackupMountField(r.Context(), column, value)
		}
	}

	if req.Enabled != nil {
		save("backup_mount_enabled", *req.Enabled)
	}
	if req.Type != nil {
		save("backup_mount_type", *req.Type)
	}
	if req.Server != nil {
		save("backup_mount_server", *req.Server)
	}
	if req.Share != nil {
		save("backup_mount_share", *req.Share)
	}
	if req.Username != nil {
		save("backup_mount_username", *req.Username)
	}
	if req.Password != nil && *req.Password != "" {
		encrypted, err := g.agentKeyManager.EncryptKey(*req.Password)
		if err != nil {
			logger.Info("[BackupMount] Failed to encrypt password: %v", err)
			respondWithError(w, http.StatusInternalServerError, "Encryption failed", nil)
			return
		}
		save("backup_mount_password_encrypted", encrypted)
	}
	if req.SSHKey != nil && *req.SSHKey != "" {
		encrypted, err := g.agentKeyManager.EncryptKey(*req.SSHKey)
		if err != nil {
			logger.Info("[BackupMount] Failed to encrypt SSH key: %v", err)
			respondWithError(w, http.StatusInternalServerError, "Encryption failed", nil)
			return
		}
		save("backup_mount_ssh_key_encrypted", encrypted)
	}
	if req.Options != nil {
		save("backup_mount_options", *req.Options)
	}
	if req.MountPoint != nil {
		mp := *req.MountPoint
		if mp == "" {
			mp = "/mnt/privycs-backup"
		}
		save("backup_mount_point", mp)
	}

	if saveErr != nil {
		logger.Error("[BackupMount] Saving the configuration failed: %v", saveErr)
		respondWithError(w, http.StatusInternalServerError, "Failed to save the remote storage settings", nil)
		return
	}

	logger.Info("[BackupMount] Configuration updated")

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{"success": true})
}

// HandleTestBackupMount tests the mount configuration without persisting
func (g *Gateway) HandleTestBackupMount(w http.ResponseWriter, r *http.Request) {
	config := g.readMountConfig(r.Context())

	if config.Type == "" || config.Server == "" || config.Share == "" {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"message": "Incomplete configuration: type, server, and share are required",
		})
		return
	}

	// Decrypt credentials
	if config.PasswordEncrypted != "" {
		decrypted, err := g.agentKeyManager.decryptKey(config.PasswordEncrypted)
		if err != nil {
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"success": false,
				"message": "Failed to decrypt password: " + err.Error(),
			})
			return
		}
		config.Password = decrypted
	}
	if config.SSHKeyEncrypted != "" {
		decrypted, err := g.agentKeyManager.decryptKey(config.SSHKeyEncrypted)
		if err != nil {
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"success": false,
				"message": "Failed to decrypt SSH key: " + err.Error(),
			})
			return
		}
		config.SSHKey = decrypted
	}

	// Create temp mount point
	tmpDir, err := os.MkdirTemp("", "privycs-mount-test-")
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"message": "Failed to create temp directory: " + err.Error(),
		})
		return
	}
	defer func() { _ = os.RemoveAll(tmpDir) }()

	// Use temp dir as mount point for test
	testConfig := config
	testConfig.MountPoint = tmpDir

	// Mount
	if err := g.mountRemoteStorage(testConfig); err != nil {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"message": "Mount failed: " + err.Error(),
		})
		return
	}

	// Test write access
	testFile := tmpDir + "/.privycs-mount-test"
	// #nosec G204 -- command name is a constant; arguments are validated or internally-derived identifiers (interface/namespace/path/service/table), not unsanitized end-user input
	writeErr := execCommand("sudo", "bash", "-c",
		fmt.Sprintf("echo test > %s && rm -f %s", testFile, testFile)).Run()

	// Unmount
	_ = g.unmountRemoteStorage(tmpDir)

	if writeErr != nil {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"message": "Mount succeeded but write test failed: " + writeErr.Error(),
		})
		return
	}

	// Get free space from actual mount point
	_, freeSpace, _ := g.checkMountStatus(config.MountPoint)

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"success":    true,
		"message":    "Connection test successful: mount, write, and unmount all passed",
		"free_space": freeSpace,
	})
}

// HandleMountBackup mounts the configured remote share
func (g *Gateway) HandleMountBackup(w http.ResponseWriter, r *http.Request) {
	config := g.readMountConfig(r.Context())

	// Check if already mounted
	mounted, freeSpace, _ := g.checkMountStatus(config.MountPoint)
	if mounted {
		// Already mounted -- update status and return success
		g.updateMountStatus(r.Context(), "mounted", "")
		_ = repository.NewServerSettingsSQL(g.connectionPool.GetDB()).SetBackupLocation(r.Context(), config.MountPoint)
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"success":    true,
			"message":    fmt.Sprintf("Already mounted at %s", config.MountPoint),
			"free_space": freeSpace,
		})
		return
	}

	if config.Type == "" || config.Server == "" {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"message": "Mount configuration incomplete",
		})
		return
	}

	// Decrypt credentials
	if config.PasswordEncrypted != "" {
		decrypted, err := g.agentKeyManager.decryptKey(config.PasswordEncrypted)
		if err != nil {
			g.updateMountStatus(r.Context(), "error", "Failed to decrypt password")
			respondWithError(w, http.StatusInternalServerError, "Failed to decrypt credentials", nil)
			return
		}
		config.Password = decrypted
	}
	if config.SSHKeyEncrypted != "" {
		decrypted, err := g.agentKeyManager.decryptKey(config.SSHKeyEncrypted)
		if err != nil {
			g.updateMountStatus(r.Context(), "error", "Failed to decrypt SSH key")
			respondWithError(w, http.StatusInternalServerError, "Failed to decrypt credentials", nil)
			return
		}
		config.SSHKey = decrypted
	}

	// Mount
	if err := g.mountRemoteStorage(config); err != nil {
		g.updateMountStatus(r.Context(), "error", err.Error())
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"message": err.Error(),
		})
		return
	}

	// Write fstab/systemd entry for persistence
	if err := g.writeFstabEntry(config); err != nil {
		logger.Info("[BackupMount] Warning: fstab write failed (mount is active but won't persist): %v", err)
	}

	// Update backup_location to mounted path
	_ = repository.NewServerSettingsSQL(g.connectionPool.GetDB()).SetBackupLocation(r.Context(), config.MountPoint)
	g.updateMountStatus(r.Context(), "mounted", "")

	// Get free space
	_, freeSpace, _ = g.checkMountStatus(config.MountPoint)

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"success":    true,
		"message":    fmt.Sprintf("Mounted %s share at %s", strings.ToUpper(config.Type), config.MountPoint),
		"free_space": freeSpace,
	})
}

// HandleUnmountBackup unmounts the remote share
func (g *Gateway) HandleUnmountBackup(w http.ResponseWriter, r *http.Request) {
	config := g.readMountConfig(r.Context())

	if err := g.unmountRemoteStorage(config.MountPoint); err != nil {
		g.updateMountStatus(r.Context(), "error", err.Error())
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"message": err.Error(),
		})
		return
	}

	// Remove fstab entry
	if err := g.removeFstabEntry(config.MountPoint); err != nil {
		logger.Info("[BackupMount] Warning: fstab cleanup failed: %v", err)
	}

	// Reset backup_location to default
	_ = repository.NewServerSettingsSQL(g.connectionPool.GetDB()).SetBackupLocation(r.Context(), gatewayBackupDir)
	g.updateMountStatus(r.Context(), "unmounted", "")

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Remote storage unmounted. Backups will use local storage.",
	})
}

// HandleGetMountStatus returns live mount status
func (g *Gateway) HandleGetMountStatus(w http.ResponseWriter, r *http.Request) {
	config := g.readMountConfig(r.Context())
	mounted, freeSpace, _ := g.checkMountStatus(config.MountPoint)

	status := "unmounted"
	if mounted {
		status = "mounted"
	}

	// Update DB status if it changed
	if config.Status != status {
		g.updateMountStatus(r.Context(), status, "")
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"success":     true,
		"mounted":     mounted,
		"status":      status,
		"free_space":  freeSpace,
		"mount_point": config.MountPoint,
		"type":        config.Type,
		"server":      config.Server,
	})
}

// HandleMigrateBackups copies or moves local backups to the remote mount
func (g *Gateway) HandleMigrateBackups(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Mode string `json:"mode"` // "copy" (default) or "move"
	}
	_ = json.NewDecoder(r.Body).Decode(&req)
	if req.Mode == "" {
		req.Mode = "copy"
	}
	deleteSource := req.Mode == "move"

	config := g.readMountConfig(r.Context())

	mounted, _, _ := g.checkMountStatus(config.MountPoint)
	if !mounted {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"message": "Remote storage is not mounted",
		})
		return
	}

	localDir := gatewayBackupDir
	if config.MountPoint == localDir {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"message": "No remote mount configured",
		})
		return
	}

	// Find local backup files to migrate
	entries, err := os.ReadDir(localDir)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"message": "Failed to read local backup directory: " + err.Error(),
		})
		return
	}

	var migrated, skipped, failed int

	// 1. Migrate local backup files (DB + gateway + local agent backups)
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		isDBBackup := isDatabaseBackupName(name) && strings.HasSuffix(name, ".sql.gz")
		isGWBackup := strings.HasPrefix(name, "gateway_backup_") && strings.HasSuffix(name, ".tar.gz")
		isAgentBackup := strings.HasPrefix(name, "agent_backup_") && strings.HasSuffix(name, ".tar.gz")
		if !isDBBackup && !isGWBackup && !isAgentBackup {
			continue
		}

		dst := filepath.Join(config.MountPoint, name)
		src := filepath.Join(localDir, name)
		if _, err := os.Stat(dst); err == nil {
			// Already on remote -- for move, delete the local copy
			if deleteSource && sameFileSize(src, dst) {
				// #nosec G204 -- command name is a constant; arguments are validated or internally-derived identifiers (interface/namespace/path/service/table), not unsanitized end-user input
				_ = execCommand("sudo", "rm", "-f", src).Run()
			}
			skipped++
			continue
		}
		// #nosec G204 -- command name is a constant; arguments are validated or internally-derived identifiers (interface/namespace/path/service/table), not unsanitized end-user input
		output, err := execCommand("cp", "-p", src, dst).CombinedOutput()
		if err != nil {
			// A part of the file would count as "already on remote" next time.
			_ = os.Remove(dst)
			logger.Info("[BackupMount] Failed to migrate %s: %v: %s", name, err, string(output))
			failed++
			continue
		}
		migrated++
		if deleteSource {
			// #nosec G204 -- command name is a constant; arguments are validated or internally-derived identifiers (interface/namespace/path/service/table), not unsanitized end-user input
			if err := execCommand("sudo", "rm", "-f", src).Run(); err != nil {
				logger.Info("[BackupMount] Copied %s but failed to delete source: %v", name, err)
			} else {
				logger.Info("[BackupMount] Moved %s to remote storage", name)
			}
		} else {
			logger.Info("[BackupMount] Copied %s to remote storage", name)
		}
	}

	// 2. Sync agent backups from remote agents via WebSocket
	g.agentsMutex.RLock()
	agents := make([]*AgentConnection, 0, len(g.agents))
	for _, agent := range g.agents {
		agents = append(agents, agent)
	}
	g.agentsMutex.RUnlock()

	agentBackupCacheMutex.RLock()
	caches := make(map[string]*perAgentBackupCache)
	for k, v := range agentBackupCaches {
		caches[k] = v
	}
	agentBackupCacheMutex.RUnlock()

	for _, agent := range agents {
		cache, exists := caches[agent.ID]
		if !exists || cache == nil {
			continue
		}
		for _, raw := range cache.Backups {
			backup, ok := raw.(map[string]interface{})
			if !ok {
				continue
			}
			name, _ := backup["name"].(string)
			if name == "" {
				continue
			}

			dst := filepath.Join(config.MountPoint, name)
			if _, err := os.Stat(dst); err == nil {
				skipped++
				continue
			}

			// Download from agent via WebSocket
			fileData := g.downloadAgentBackupSync(agent, name)
			if fileData == nil {
				logger.Info("[BackupMount] Failed to download %s from agent %s", name, agent.ID)
				failed++
				continue
			}

			if err := os.WriteFile(dst, fileData, 0600); err != nil {
				logger.Info("[BackupMount] Failed to write %s to remote: %v", name, err)
				failed++
				continue
			}
			migrated++
			logger.Info("[BackupMount] Synced agent backup %s from %s to remote", name, agent.ID)
		}
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": fmt.Sprintf("%s complete: %d transferred, %d already on remote, %d failed",
			map[bool]string{true: "Move", false: "Copy"}[deleteSource], migrated, skipped, failed),
		"migrated": migrated,
		"skipped":  skipped,
		"failed":   failed,
	})
}

// sameFileSize reports whether the copy is as large as its source.
func sameFileSize(a, b string) bool {
	ai, err := os.Stat(a)
	if err != nil {
		return false
	}
	bi, err := os.Stat(b)
	return err == nil && ai.Size() == bi.Size()
}

// HandleListRemoteBackups lists all backup files on the remote mount
func (g *Gateway) HandleListRemoteBackups(w http.ResponseWriter, r *http.Request) {
	config := g.readMountConfig(r.Context())
	mounted, _, _ := g.checkMountStatus(config.MountPoint)

	files := map[string]bool{}
	if mounted {
		entries, err := os.ReadDir(config.MountPoint)
		if err == nil {
			for _, e := range entries {
				if !e.IsDir() {
					files[e.Name()] = true
				}
			}
		}
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"mounted": mounted,
		"files":   files,
	})
}

// downloadAgentBackupSync downloads a backup file from an agent synchronously
func (g *Gateway) downloadAgentBackupSync(agent *AgentConnection, filename string) []byte {
	requestID := fmt.Sprintf("migrate-download-%s-%d", agent.ID, time.Now().UnixNano())

	responseChan := make(chan *GatewayMessage, 1)
	g.pendingCommandsMutex.Lock()
	if g.pendingCommands == nil {
		g.pendingCommands = make(map[string]chan *GatewayMessage)
	}
	g.pendingCommands[requestID] = responseChan
	g.pendingCommandsMutex.Unlock()

	defer func() {
		g.pendingCommandsMutex.Lock()
		delete(g.pendingCommands, requestID)
		g.pendingCommandsMutex.Unlock()
	}()

	msg := GatewayMessage{
		Type:      "agent_backup.download",
		AgentID:   agent.ID,
		Timestamp: time.Now(),
		RequestID: requestID,
		Data: map[string]interface{}{
			"request_id": requestID,
			"filename":   filename,
		},
	}

	if err := agent.SendMessage(msg); err != nil {
		return nil
	}

	select {
	case resp := <-responseChan:
		success, _ := resp.Data["success"].(bool)
		if !success {
			return nil
		}
		encoded, _ := resp.Data["data"].(string)
		if encoded == "" {
			return nil
		}
		data, err := base64.StdEncoding.DecodeString(encoded)
		if err != nil {
			return nil
		}
		return data
	case <-time.After(120 * time.Second):
		return nil
	}
}

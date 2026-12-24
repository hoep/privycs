package main

// Coverage tests for cmd/gateway/backup_mount_api.go and
// cmd/gateway/ssl_certificate_autorenewal.go (Phase gw2 batch).
// Prefix: TestGw2Backup (backup mount handlers) / TestGw2AutoRenew (SSL
// cron-based auto-renewal).
//
// backup_mount_api.go: prior coverage (ucbkmount_ultracov_test.go,
// p3backmounapi_p3_test.go) intentionally stopped short of the execCommand
// seam, documenting the "mounted" / successful-mount / unmount / migrate
// branches as unsafe to drive without mocking. Since execCommand is a
// package-level DI seam (exec_helper.go), we swap it here to mock
// mountpoint/df/mount/umount/cp/rm/tee and exercise those branches without
// touching the real filesystem or system mount table.
//
// ssl_certificate_autorenewal.go: addAutoRenewalCronJob / removeAutoRenewalCronJob
// / checkAutoRenewalStatus all shell out to `crontab -l` / `crontab -` via the
// same execCommand seam; mocked here with coreutils (true/false/printf).
//
// No t.Parallel(): execCommand is a shared package-level var and sqlmock is
// process-global, matching every sibling gw-seam test file in this package.

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/gorilla/mux"
)

// gw2WriteFile writes content to path, failing the test on error.
func gw2WriteFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}

// ============================================================================
// backup_mount_api.go
// ============================================================================

// --- HandleGetBackupMount: live mountpoint check reports "mounted" ---------

func TestGw2BackupGetBackupMount_MountedBranch(t *testing.T) {
	g, mock := ucBkMountGateway(t)
	mock.ExpectQuery(ucBkMountConfigQuery).
		WillReturnRows(sqlmock.NewRows(ucBkMountConfigCols).AddRow(
			true, "nfs", "srv", "/share", "",
			"", "", "", "/mnt/gw2-mounted", "unmounted", "",
		))

	gw2SslSetExec(t, func(name string, arg ...string) *exec.Cmd {
		if name == "mountpoint" {
			return exec.Command("true")
		}
		if name == "df" {
			return exec.Command("printf", "%s", "Avail\n5.0G\n")
		}
		return exec.Command("true")
	})

	req := httptest.NewRequest(http.MethodGet, "/api/backup/mount", nil)
	rr := httptest.NewRecorder()
	g.HandleGetBackupMount(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200 (body=%q)", rr.Code, rr.Body.String())
	}
	body := ucBkMountDecodeBody(t, rr)
	cfg, ok := body["config"].(map[string]interface{})
	if !ok {
		t.Fatalf("config missing/not object: %v", body["config"])
	}
	if cfg["status"] != "mounted" {
		t.Fatalf("status = %v, want mounted", cfg["status"])
	}
	if cfg["mounted"] != true {
		t.Fatalf("mounted = %v, want true", cfg["mounted"])
	}
}

// --- HandleTestBackupMount: full happy path (mount, write, unmount) -------

func TestGw2BackupTestBackupMount_HappyPath(t *testing.T) {
	g, mock := ucBkMountGateway(t)
	mock.ExpectQuery(ucBkMountConfigQuery).
		WillReturnRows(sqlmock.NewRows(ucBkMountConfigCols).AddRow(
			true, "nfs", "srv", "/share", "",
			"", "", "", "/mnt/gw2-test-happy", "", "",
		))

	gw2SslSetExec(t, func(name string, arg ...string) *exec.Cmd {
		return exec.Command("true")
	})

	req := httptest.NewRequest(http.MethodPost, "/api/backup/mount/test", nil)
	rr := httptest.NewRecorder()
	g.HandleTestBackupMount(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200 (body=%q)", rr.Code, rr.Body.String())
	}
	body := ucBkMountDecodeBody(t, rr)
	if body["success"] != true {
		t.Fatalf("success = %v, want true (body=%q)", body["success"], rr.Body.String())
	}
	if msg, _ := body["message"].(string); !strings.Contains(msg, "Connection test successful") {
		t.Fatalf("message = %q, want Connection test successful", msg)
	}
}

// --- HandleTestBackupMount: SSH key decrypt failure ------------------------

func TestGw2BackupTestBackupMount_SSHKeyDecryptFailure(t *testing.T) {
	g, mock := ucBkMountGateway(t)
	mock.ExpectQuery(ucBkMountConfigQuery).
		WillReturnRows(sqlmock.NewRows(ucBkMountConfigCols).AddRow(
			true, "sftp", "srv", "/share", "user",
			"", "!!!not-base64!!!", "", "/mnt/gw2-test-sshfail", "", "",
		))

	req := httptest.NewRequest(http.MethodPost, "/api/backup/mount/test", nil)
	rr := httptest.NewRecorder()
	g.HandleTestBackupMount(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rr.Code)
	}
	body := ucBkMountDecodeBody(t, rr)
	if body["success"] != false {
		t.Fatalf("success = %v, want false", body["success"])
	}
	if msg, _ := body["message"].(string); !strings.Contains(msg, "decrypt SSH key") {
		t.Fatalf("message = %q, want decrypt SSH key failure", msg)
	}
}

// --- HandleTestBackupMount: mount command fails -----------------------------

func TestGw2BackupTestBackupMount_MountFails(t *testing.T) {
	g, mock := ucBkMountGateway(t)
	mock.ExpectQuery(ucBkMountConfigQuery).
		WillReturnRows(sqlmock.NewRows(ucBkMountConfigCols).AddRow(
			true, "nfs", "srv", "/share", "",
			"", "", "", "/mnt/gw2-test-mountfail", "", "",
		))

	gw2SslSetExec(t, func(name string, arg ...string) *exec.Cmd {
		if name == "sudo" && len(arg) > 0 && arg[0] == "mount" {
			return exec.Command("false")
		}
		return exec.Command("true")
	})

	req := httptest.NewRequest(http.MethodPost, "/api/backup/mount/test", nil)
	rr := httptest.NewRecorder()
	g.HandleTestBackupMount(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rr.Code)
	}
	body := ucBkMountDecodeBody(t, rr)
	if body["success"] != false {
		t.Fatalf("success = %v, want false", body["success"])
	}
	if msg, _ := body["message"].(string); !strings.Contains(msg, "Mount failed") {
		t.Fatalf("message = %q, want Mount failed", msg)
	}
}

// --- HandleTestBackupMount: write test fails (mount succeeded) -------------

func TestGw2BackupTestBackupMount_WriteTestFails(t *testing.T) {
	g, mock := ucBkMountGateway(t)
	mock.ExpectQuery(ucBkMountConfigQuery).
		WillReturnRows(sqlmock.NewRows(ucBkMountConfigCols).AddRow(
			true, "nfs", "srv", "/share", "",
			"", "", "", "/mnt/gw2-test-writefail", "", "",
		))

	gw2SslSetExec(t, func(name string, arg ...string) *exec.Cmd {
		if name == "sudo" && len(arg) > 0 && arg[0] == "bash" {
			return exec.Command("false")
		}
		return exec.Command("true")
	})

	req := httptest.NewRequest(http.MethodPost, "/api/backup/mount/test", nil)
	rr := httptest.NewRecorder()
	g.HandleTestBackupMount(rr, req)

	body := ucBkMountDecodeBody(t, rr)
	if body["success"] != false {
		t.Fatalf("success = %v, want false", body["success"])
	}
	if msg, _ := body["message"].(string); !strings.Contains(msg, "write test failed") {
		t.Fatalf("message = %q, want write test failed", msg)
	}
}

// --- HandleMountBackup: already mounted -------------------------------------

func TestGw2BackupMountBackup_AlreadyMounted(t *testing.T) {
	g, mock := ucBkMountGateway(t)
	mock.ExpectQuery(ucBkMountConfigQuery).
		WillReturnRows(sqlmock.NewRows(ucBkMountConfigCols).AddRow(
			true, "nfs", "srv", "/share", "",
			"", "", "", "/mnt/gw2-already", "unmounted", "",
		))

	gw2SslSetExec(t, func(name string, arg ...string) *exec.Cmd { return exec.Command("true") })

	req := httptest.NewRequest(http.MethodPost, "/api/backup/mount/mount", nil)
	rr := httptest.NewRecorder()
	g.HandleMountBackup(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200 (body=%q)", rr.Code, rr.Body.String())
	}
	body := ucBkMountDecodeBody(t, rr)
	if body["success"] != true {
		t.Fatalf("success = %v, want true", body["success"])
	}
	if msg, _ := body["message"].(string); !strings.Contains(msg, "Already mounted at") {
		t.Fatalf("message = %q, want Already mounted at", msg)
	}
}

// --- HandleMountBackup: password decrypt failure -> 500 ---------------------

func TestGw2BackupMountBackup_PasswordDecryptFailure(t *testing.T) {
	g, mock := ucBkMountGateway(t)
	mock.ExpectQuery(ucBkMountConfigQuery).
		WillReturnRows(sqlmock.NewRows(ucBkMountConfigCols).AddRow(
			true, "smb", "srv", "/share", "user",
			"!!!bad!!!", "", "", "/mnt/gw2-pwfail", "", "",
		))

	gw2SslSetExec(t, func(name string, arg ...string) *exec.Cmd { return exec.Command("false") })

	req := httptest.NewRequest(http.MethodPost, "/api/backup/mount/mount", nil)
	rr := httptest.NewRecorder()
	g.HandleMountBackup(rr, req)

	if rr.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500 (body=%q)", rr.Code, rr.Body.String())
	}
}

// --- HandleMountBackup: SSH key decrypt failure -> 500 ----------------------

func TestGw2BackupMountBackup_SSHKeyDecryptFailure(t *testing.T) {
	g, mock := ucBkMountGateway(t)
	mock.ExpectQuery(ucBkMountConfigQuery).
		WillReturnRows(sqlmock.NewRows(ucBkMountConfigCols).AddRow(
			true, "sftp", "srv", "/share", "user",
			"", "!!!bad!!!", "", "/mnt/gw2-sshfail", "", "",
		))

	gw2SslSetExec(t, func(name string, arg ...string) *exec.Cmd { return exec.Command("false") })

	req := httptest.NewRequest(http.MethodPost, "/api/backup/mount/mount", nil)
	rr := httptest.NewRecorder()
	g.HandleMountBackup(rr, req)

	if rr.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500 (body=%q)", rr.Code, rr.Body.String())
	}
}

// --- HandleMountBackup: mount command fails ---------------------------------

func TestGw2BackupMountBackup_MountCommandFails(t *testing.T) {
	g, mock := ucBkMountGateway(t)
	mock.ExpectQuery(ucBkMountConfigQuery).
		WillReturnRows(sqlmock.NewRows(ucBkMountConfigCols).AddRow(
			true, "nfs", "srv", "/share", "",
			"", "", "", "/mnt/gw2-mountcmdfail", "", "",
		))

	gw2SslSetExec(t, func(name string, arg ...string) *exec.Cmd {
		if name == "mountpoint" {
			return exec.Command("false")
		}
		if name == "sudo" && len(arg) > 0 && arg[0] == "mount" {
			return exec.Command("false")
		}
		return exec.Command("true")
	})

	req := httptest.NewRequest(http.MethodPost, "/api/backup/mount/mount", nil)
	rr := httptest.NewRecorder()
	g.HandleMountBackup(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200 (body=%q)", rr.Code, rr.Body.String())
	}
	body := ucBkMountDecodeBody(t, rr)
	if body["success"] != false {
		t.Fatalf("success = %v, want false", body["success"])
	}
}

// --- HandleMountBackup: full success (mount + fstab persistence) -----------

func TestGw2BackupMountBackup_FullSuccess(t *testing.T) {
	g, mock := ucBkMountGateway(t)
	mock.ExpectQuery(ucBkMountConfigQuery).
		WillReturnRows(sqlmock.NewRows(ucBkMountConfigCols).AddRow(
			true, "nfs", "srv", "/share", "",
			"", "", "", "/mnt/gw2-mountsuccess", "", "",
		))

	gw2SslSetExec(t, func(name string, arg ...string) *exec.Cmd {
		if name == "mountpoint" {
			return exec.Command("false") // never "already mounted"
		}
		return exec.Command("true")
	})

	req := httptest.NewRequest(http.MethodPost, "/api/backup/mount/mount", nil)
	rr := httptest.NewRecorder()
	g.HandleMountBackup(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200 (body=%q)", rr.Code, rr.Body.String())
	}
	body := ucBkMountDecodeBody(t, rr)
	if body["success"] != true {
		t.Fatalf("success = %v, want true (body=%q)", body["success"], rr.Body.String())
	}
	if msg, _ := body["message"].(string); !strings.Contains(msg, "Mounted NFS share at") {
		t.Fatalf("message = %q, want Mounted NFS share at", msg)
	}
}

// --- HandleUnmountBackup: success --------------------------------------------

func TestGw2BackupUnmountBackup_Success(t *testing.T) {
	g, mock := ucBkMountGateway(t)
	mock.ExpectQuery(ucBkMountConfigQuery).
		WillReturnRows(sqlmock.NewRows(ucBkMountConfigCols).AddRow(
			true, "nfs", "srv", "/share", "",
			"", "", "", "/mnt/gw2-unmount-ok", "mounted", "",
		))

	gw2SslSetExec(t, func(name string, arg ...string) *exec.Cmd { return exec.Command("true") })

	req := httptest.NewRequest(http.MethodPost, "/api/backup/mount/unmount", nil)
	rr := httptest.NewRecorder()
	g.HandleUnmountBackup(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200 (body=%q)", rr.Code, rr.Body.String())
	}
	body := ucBkMountDecodeBody(t, rr)
	if body["success"] != true {
		t.Fatalf("success = %v, want true", body["success"])
	}
	if msg, _ := body["message"].(string); !strings.Contains(msg, "unmounted") {
		t.Fatalf("message = %q, want unmounted", msg)
	}
}

// --- HandleUnmountBackup: umount + lazy umount both fail --------------------

func TestGw2BackupUnmountBackup_BothFail(t *testing.T) {
	g, mock := ucBkMountGateway(t)
	mock.ExpectQuery(ucBkMountConfigQuery).
		WillReturnRows(sqlmock.NewRows(ucBkMountConfigCols).AddRow(
			true, "nfs", "srv", "/share", "",
			"", "", "", "/mnt/gw2-unmount-fail", "mounted", "",
		))

	gw2SslSetExec(t, func(name string, arg ...string) *exec.Cmd {
		if name == "sudo" && len(arg) > 0 && arg[0] == "umount" {
			return exec.Command("false")
		}
		return exec.Command("true")
	})

	req := httptest.NewRequest(http.MethodPost, "/api/backup/mount/unmount", nil)
	rr := httptest.NewRecorder()
	g.HandleUnmountBackup(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200 (body=%q)", rr.Code, rr.Body.String())
	}
	body := ucBkMountDecodeBody(t, rr)
	if body["success"] != false {
		t.Fatalf("success = %v, want false", body["success"])
	}
	if msg, _ := body["message"].(string); !strings.Contains(msg, "umount failed") {
		t.Fatalf("message = %q, want umount failed", msg)
	}
}

// --- HandleMigrateBackups: full flow (migrate/skip/fail, agent loop) -------

func TestGw2BackupMigrateBackups_FullFlow(t *testing.T) {
	resetBackupGlobals(t)
	g, mock := ucBkMountGateway(t)
	g.agents = make(map[string]*AgentConnection)

	localDir := t.TempDir()
	remoteDir := t.TempDir()

	origBackupDir := gatewayBackupDir
	gatewayBackupDir = localDir
	t.Cleanup(func() { gatewayBackupDir = origBackupDir })

	// Local files to migrate.
	gw2WriteFile(t, filepath.Join(localDir, "privycs_backup_1.sql.gz"), "db-backup")
	gw2WriteFile(t, filepath.Join(localDir, "gateway_backup_1.tar.gz"), "gw-backup-existing")
	gw2WriteFile(t, filepath.Join(localDir, "agent_backup_1.tar.gz"), "agent-backup-copyfail")
	gw2WriteFile(t, filepath.Join(localDir, "ignored.txt"), "not a backup pattern")

	// Already present on remote -> triggers the skip branch.
	gw2WriteFile(t, filepath.Join(remoteDir, "gateway_backup_1.tar.gz"), "already-there")

	mock.ExpectQuery(ucBkMountConfigQuery).
		WillReturnRows(sqlmock.NewRows(ucBkMountConfigCols).AddRow(
			true, "nfs", "srv", "/share", "",
			"", "", "", remoteDir, "mounted", "",
		))

	gw2SslSetExec(t, func(name string, arg ...string) *exec.Cmd {
		if name == "mountpoint" {
			return exec.Command("true")
		}
		if name == "cp" {
			for _, a := range arg {
				if strings.Contains(a, "agent_backup_1.tar.gz") {
					return exec.Command("false")
				}
			}
			return exec.Command("true")
		}
		return exec.Command("true")
	})

	// One connected-but-closed agent with a cached backup entry not present
	// on the remote -> downloadAgentBackupSync fails synchronously -> failed++.
	agent := &AgentConnection{ID: "gw2-migrate-agent"}
	agent.closed.Store(true)
	g.agentsMutex.Lock()
	g.agents["gw2-migrate-agent"] = agent
	g.agentsMutex.Unlock()

	agentBackupCacheMutex.Lock()
	agentBackupCaches["gw2-migrate-agent"] = &perAgentBackupCache{
		Backups: []interface{}{
			map[string]interface{}{"name": "remote-agent-backup.tar.gz"},
		},
	}
	agentBackupCacheMutex.Unlock()

	req := httptest.NewRequest(http.MethodPost, "/api/backup/mount/migrate",
		strings.NewReader(`{"mode":"copy"}`))
	rr := httptest.NewRecorder()
	g.HandleMigrateBackups(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200 (body=%q)", rr.Code, rr.Body.String())
	}
	body := ucBkMountDecodeBody(t, rr)
	if body["success"] != true {
		t.Fatalf("success = %v, want true (body=%q)", body["success"], rr.Body.String())
	}
	migrated, _ := body["migrated"].(float64)
	skipped, _ := body["skipped"].(float64)
	failed, _ := body["failed"].(float64)
	if migrated != 1 {
		t.Errorf("migrated = %v, want 1", migrated)
	}
	if skipped != 1 {
		t.Errorf("skipped = %v, want 1", skipped)
	}
	if failed != 2 {
		t.Errorf("failed = %v, want 2 (cp failure + agent download failure)", failed)
	}
}

// --- HandleMigrateBackups: move mode deletes already-synced local source --

func TestGw2BackupMigrateBackups_MoveModeDeletesSource(t *testing.T) {
	resetBackupGlobals(t)
	g, mock := ucBkMountGateway(t)
	g.agents = make(map[string]*AgentConnection)

	localDir := t.TempDir()
	remoteDir := t.TempDir()

	origBackupDir := gatewayBackupDir
	gatewayBackupDir = localDir
	t.Cleanup(func() { gatewayBackupDir = origBackupDir })

	gw2WriteFile(t, filepath.Join(localDir, "privycs_backup_2.sql.gz"), "already-there")
	gw2WriteFile(t, filepath.Join(remoteDir, "privycs_backup_2.sql.gz"), "already-there")

	mock.ExpectQuery(ucBkMountConfigQuery).
		WillReturnRows(sqlmock.NewRows(ucBkMountConfigCols).AddRow(
			true, "nfs", "srv", "/share", "",
			"", "", "", remoteDir, "mounted", "",
		))

	var rmCalled bool
	gw2SslSetExec(t, func(name string, arg ...string) *exec.Cmd {
		if name == "mountpoint" {
			return exec.Command("true")
		}
		if name == "sudo" && len(arg) >= 2 && arg[0] == "rm" {
			rmCalled = true
		}
		return exec.Command("true")
	})

	req := httptest.NewRequest(http.MethodPost, "/api/backup/mount/migrate",
		strings.NewReader(`{"mode":"move"}`))
	rr := httptest.NewRecorder()
	g.HandleMigrateBackups(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200 (body=%q)", rr.Code, rr.Body.String())
	}
	body := ucBkMountDecodeBody(t, rr)
	if body["success"] != true {
		t.Fatalf("success = %v, want true (body=%q)", body["success"], rr.Body.String())
	}
	if !rmCalled {
		t.Errorf("expected sudo rm -f on the already-synced local source (move mode)")
	}
}

// --- HandleListRemoteBackups: mounted -> lists files -------------------------

func TestGw2BackupListRemoteBackups_MountedListsFiles(t *testing.T) {
	g, mock := ucBkMountGateway(t)
	remoteDir := t.TempDir()
	gw2WriteFile(t, filepath.Join(remoteDir, "file-a.tar.gz"), "a")
	gw2WriteFile(t, filepath.Join(remoteDir, "file-b.tar.gz"), "b")

	mock.ExpectQuery(ucBkMountConfigQuery).
		WillReturnRows(sqlmock.NewRows(ucBkMountConfigCols).AddRow(
			true, "nfs", "srv", "/share", "",
			"", "", "", remoteDir, "mounted", "",
		))

	gw2SslSetExec(t, func(name string, arg ...string) *exec.Cmd { return exec.Command("true") })

	req := httptest.NewRequest(http.MethodGet, "/api/backup/mount/remote", nil)
	rr := httptest.NewRecorder()
	g.HandleListRemoteBackups(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200 (body=%q)", rr.Code, rr.Body.String())
	}
	body := ucBkMountDecodeBody(t, rr)
	if body["mounted"] != true {
		t.Fatalf("mounted = %v, want true", body["mounted"])
	}
	files, ok := body["files"].(map[string]interface{})
	if !ok {
		t.Fatalf("files not an object: %v", body["files"])
	}
	if len(files) != 2 {
		t.Fatalf("files = %v, want 2 entries", files)
	}
}

// ============================================================================
// ssl_certificate_autorenewal.go
// ============================================================================

// gw2AutoRenewHandler builds an SSLAPIHandler backed by a sqlmock DB with no
// registered expectations, so logEvent's getConfigID/INSERT calls error and
// are silently swallowed (see ssl_events.go) -- Strategy 1.
func gw2AutoRenewHandler(t *testing.T) *SSLAPIHandler {
	t.Helper()
	return NewSSLAPIHandler(&Gateway{dbManager: newSQLMockDBManager(t)})
}

// --- addAutoRenewalCronJob ---------------------------------------------------

func TestGw2AutoRenewAddCronJob_Success(t *testing.T) {
	gw2SslSetExec(t, func(name string, arg ...string) *exec.Cmd {
		if name == "crontab" && len(arg) == 1 && arg[0] == "-l" {
			return exec.Command("false") // no crontab yet
		}
		return exec.Command("true")
	})
	h := &SSLAPIHandler{}
	if err := h.addAutoRenewalCronJob("example.com", "0 2 * * *"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestGw2AutoRenewAddCronJob_AlreadyConfigured(t *testing.T) {
	gw2SslSetExec(t, func(name string, arg ...string) *exec.Cmd {
		if name == "crontab" && len(arg) == 1 && arg[0] == "-l" {
			return exec.Command("printf", "%s", "0 2 * * * /x/auto-renew.sh example.com\n")
		}
		return exec.Command("true")
	})
	h := &SSLAPIHandler{}
	err := h.addAutoRenewalCronJob("example.com", "0 2 * * *")
	if err == nil || !strings.Contains(err.Error(), "already configured") {
		t.Fatalf("err = %v, want already configured", err)
	}
}

func TestGw2AutoRenewAddCronJob_WriteFails(t *testing.T) {
	gw2SslSetExec(t, func(name string, arg ...string) *exec.Cmd {
		if name == "crontab" && len(arg) == 1 && arg[0] == "-l" {
			return exec.Command("false")
		}
		if name == "crontab" && len(arg) == 1 && arg[0] == "-" {
			return exec.Command("false")
		}
		return exec.Command("true")
	})
	h := &SSLAPIHandler{}
	if err := h.addAutoRenewalCronJob("example.com", "0 2 * * *"); err == nil {
		t.Fatalf("expected error when crontab write fails")
	}
}

// --- removeAutoRenewalCronJob -------------------------------------------------

func TestGw2AutoRenewRemoveCronJob_NoCrontab(t *testing.T) {
	gw2SslSetExec(t, func(name string, arg ...string) *exec.Cmd { return exec.Command("false") })
	h := &SSLAPIHandler{}
	err := h.removeAutoRenewalCronJob("example.com")
	if err == nil || !strings.Contains(err.Error(), "no crontab found") {
		t.Fatalf("err = %v, want no crontab found", err)
	}
}

func TestGw2AutoRenewRemoveCronJob_Success(t *testing.T) {
	content := "# Privycs SSL Auto-Renewal for example.com\n0 2 * * * /x/auto-renew.sh example.com\nother-line\n"
	gw2SslSetExec(t, func(name string, arg ...string) *exec.Cmd {
		if name == "crontab" && len(arg) == 1 && arg[0] == "-l" {
			return exec.Command("printf", "%s", content)
		}
		return exec.Command("true")
	})
	h := &SSLAPIHandler{}
	if err := h.removeAutoRenewalCronJob("example.com"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestGw2AutoRenewRemoveCronJob_WriteFails(t *testing.T) {
	content := "0 2 * * * /x/auto-renew.sh example.com\n"
	gw2SslSetExec(t, func(name string, arg ...string) *exec.Cmd {
		if name == "crontab" && len(arg) == 1 && arg[0] == "-l" {
			return exec.Command("printf", "%s", content)
		}
		if name == "crontab" && len(arg) == 1 && arg[0] == "-" {
			return exec.Command("false")
		}
		return exec.Command("true")
	})
	h := &SSLAPIHandler{}
	if err := h.removeAutoRenewalCronJob("example.com"); err == nil {
		t.Fatalf("expected error when crontab write fails")
	}
}

// --- checkAutoRenewalStatus ---------------------------------------------------

func TestGw2AutoRenewCheckStatus_NoCrontab(t *testing.T) {
	gw2SslSetExec(t, func(name string, arg ...string) *exec.Cmd { return exec.Command("false") })
	h := &SSLAPIHandler{}
	enabled, schedule, err := h.checkAutoRenewalStatus("example.com")
	if err != nil || enabled || schedule != "" {
		t.Fatalf("got enabled=%v schedule=%q err=%v, want false/empty/nil", enabled, schedule, err)
	}
}

func TestGw2AutoRenewCheckStatus_Found(t *testing.T) {
	content := "0 2 * * * /x/scripts/ssl/auto-renew.sh example.com\n"
	gw2SslSetExec(t, func(name string, arg ...string) *exec.Cmd {
		return exec.Command("printf", "%s", content)
	})
	h := &SSLAPIHandler{}
	enabled, schedule, err := h.checkAutoRenewalStatus("example.com")
	if err != nil || !enabled || schedule != "0 2 * * *" {
		t.Fatalf("got enabled=%v schedule=%q err=%v", enabled, schedule, err)
	}
}

func TestGw2AutoRenewCheckStatus_NotFound(t *testing.T) {
	content := "0 3 * * * /x/auto-renew.sh other-domain.com\n"
	gw2SslSetExec(t, func(name string, arg ...string) *exec.Cmd {
		return exec.Command("printf", "%s", content)
	})
	h := &SSLAPIHandler{}
	enabled, _, err := h.checkAutoRenewalStatus("example.com")
	if err != nil || enabled {
		t.Fatalf("got enabled=%v err=%v, want false/nil", enabled, err)
	}
}

// --- ConfigureAutoRenewal handler ---------------------------------------------

func TestGw2AutoRenewConfigureAutoRenewal_EnableSuccess(t *testing.T) {
	gw2SslSetExec(t, func(name string, arg ...string) *exec.Cmd {
		if name == "crontab" && len(arg) == 1 && arg[0] == "-l" {
			return exec.Command("false")
		}
		return exec.Command("true")
	})
	h := gw2AutoRenewHandler(t)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/ssl/auto-renewal",
		strings.NewReader(`{"domain":"example.com","enabled":true}`))
	rr := httptest.NewRecorder()
	h.ConfigureAutoRenewal(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200 (body=%q)", rr.Code, rr.Body.String())
	}
	var resp map[string]interface{}
	if err := json.NewDecoder(rr.Body).Decode(&resp); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if resp["success"] != true {
		t.Fatalf("success = %v, want true", resp["success"])
	}
	if msg, _ := resp["message"].(string); !strings.Contains(msg, "enabled successfully") {
		t.Fatalf("message = %q, want enabled successfully", msg)
	}
}

func TestGw2AutoRenewConfigureAutoRenewal_EnableFails(t *testing.T) {
	gw2SslSetExec(t, func(name string, arg ...string) *exec.Cmd { return exec.Command("false") })
	h := gw2AutoRenewHandler(t)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/ssl/auto-renewal",
		strings.NewReader(`{"domain":"example.com","enabled":true}`))
	rr := httptest.NewRecorder()
	h.ConfigureAutoRenewal(rr, req)

	if rr.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500 (body=%q)", rr.Code, rr.Body.String())
	}
	var resp map[string]interface{}
	_ = json.NewDecoder(rr.Body).Decode(&resp)
	if resp["success"] != false {
		t.Fatalf("success = %v, want false", resp["success"])
	}
}

func TestGw2AutoRenewConfigureAutoRenewal_DisableSuccess(t *testing.T) {
	content := "0 2 * * * /x/auto-renew.sh example.com\n"
	gw2SslSetExec(t, func(name string, arg ...string) *exec.Cmd {
		if name == "crontab" && len(arg) == 1 && arg[0] == "-l" {
			return exec.Command("printf", "%s", content)
		}
		return exec.Command("true")
	})
	h := gw2AutoRenewHandler(t)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/ssl/auto-renewal",
		strings.NewReader(`{"domain":"example.com","enabled":false}`))
	rr := httptest.NewRecorder()
	h.ConfigureAutoRenewal(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200 (body=%q)", rr.Code, rr.Body.String())
	}
	var resp map[string]interface{}
	_ = json.NewDecoder(rr.Body).Decode(&resp)
	if resp["success"] != true {
		t.Fatalf("success = %v, want true", resp["success"])
	}
	if msg, _ := resp["message"].(string); !strings.Contains(msg, "disabled successfully") {
		t.Fatalf("message = %q, want disabled successfully", msg)
	}
}

func TestGw2AutoRenewConfigureAutoRenewal_DisableFails(t *testing.T) {
	gw2SslSetExec(t, func(name string, arg ...string) *exec.Cmd { return exec.Command("false") })
	h := gw2AutoRenewHandler(t)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/ssl/auto-renewal",
		strings.NewReader(`{"domain":"example.com","enabled":false}`))
	rr := httptest.NewRecorder()
	h.ConfigureAutoRenewal(rr, req)

	if rr.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500 (body=%q)", rr.Code, rr.Body.String())
	}
}

// --- GetAutoRenewalStatus handler ----------------------------------------------

func TestGw2AutoRenewGetAutoRenewalStatus_Success(t *testing.T) {
	content := "0 2 * * * /x/auto-renew.sh example.com\n"
	gw2SslSetExec(t, func(name string, arg ...string) *exec.Cmd {
		return exec.Command("printf", "%s", content)
	})
	h := &SSLAPIHandler{}

	req := httptest.NewRequest(http.MethodGet, "/api/v1/ssl/auto-renewal/example.com", nil)
	req = mux.SetURLVars(req, map[string]string{"domain": "example.com"})
	rr := httptest.NewRecorder()
	h.GetAutoRenewalStatus(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200 (body=%q)", rr.Code, rr.Body.String())
	}
	var resp map[string]interface{}
	if err := json.NewDecoder(rr.Body).Decode(&resp); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if resp["success"] != true {
		t.Fatalf("success = %v, want true", resp["success"])
	}
	if resp["enabled"] != true {
		t.Fatalf("enabled = %v, want true", resp["enabled"])
	}
	if resp["schedule"] != "0 2 * * *" {
		t.Fatalf("schedule = %v, want '0 2 * * *'", resp["schedule"])
	}
}

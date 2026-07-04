package main

// Coverage tests for backup_mount_service.go: the mount/umount/CIFS/SFTP/fstab
// helpers that shell out via the package-level execCommand DI seam (25 call
// sites). All exec calls are mocked with exec.Command("true")/("false") (or a
// "printf" stdout stub for df/mountpoint output parsing) -- no real mount,
// umount, sshfs, systemctl, or filesystem write happens. /etc/fstab is read
// (real, read-only) but never written: the "tee /etc/fstab" write step goes
// through the mocked execCommand.
//
// t.Parallel() is deliberately never used: execCommand and sqlmock state are
// process-global per existing project convention for this test group.

import (
	"context"
	"os/exec"
	"strings"
	"testing"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
)

// ---------------------------------------------------------------------------
// shared helpers
// ---------------------------------------------------------------------------

// bmGateway builds a *Gateway wired to a sqlmock-backed ConnectionPoolManager
// (no expectations registered -- any query/exec errors, matching the
// project's "Strategy 1" pattern) and a real, DB-less AgentKeyManager.
func bmGateway(t *testing.T) (*Gateway, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return &Gateway{
		connectionPool:  &ConnectionPoolManager{currentDB: db},
		agentKeyManager: NewAgentKeyManager(nil, "gwcov-test-master-key"),
	}, mock
}

// bmSwapExec swaps the package-level execCommand for the duration of the
// test and restores it in t.Cleanup.
func bmSwapExec(t *testing.T, fn func(name string, arg ...string) *exec.Cmd) {
	t.Helper()
	old := execCommand
	t.Cleanup(func() { execCommand = old })
	execCommand = fn
}

// bmAlwaysOK returns an execCommand stub whose every invocation succeeds.
func bmAlwaysOK() func(name string, arg ...string) *exec.Cmd {
	return func(name string, arg ...string) *exec.Cmd {
		return exec.Command("true")
	}
}

// bmAlwaysFail returns an execCommand stub whose every invocation fails.
func bmAlwaysFail() func(name string, arg ...string) *exec.Cmd {
	return func(name string, arg ...string) *exec.Cmd {
		return exec.Command("false")
	}
}

// bmFailWhen returns an execCommand stub that fails only when the joined
// name+args contains needle, and succeeds otherwise.
func bmFailWhen(needle string) func(name string, arg ...string) *exec.Cmd {
	return func(name string, arg ...string) *exec.Cmd {
		joined := name + " " + strings.Join(arg, " ")
		if strings.Contains(joined, needle) {
			return exec.Command("false")
		}
		return exec.Command("true")
	}
}

// bmStdout returns an execCommand stub that always succeeds and writes out
// verbatim to stdout (used for df/mountpoint output-parsing branches).
func bmStdout(out string) func(name string, arg ...string) *exec.Cmd {
	return func(name string, arg ...string) *exec.Cmd {
		return exec.Command("printf", "%s", out)
	}
}

// ---------------------------------------------------------------------------
// mountRemoteStorage
// ---------------------------------------------------------------------------

func TestGwcovMountRemoteStorage_InvalidOptions(t *testing.T) {
	bmSwapExec(t, bmAlwaysOK())
	g, _ := bmGateway(t)
	cfg := BackupMountConfig{
		Type: "nfs", Server: "nas.local", Share: "/export/backup",
		MountPoint: "/mnt/privycs-backup", Options: "rw;`evil`",
	}
	err := g.mountRemoteStorage(cfg)
	if err == nil || !strings.Contains(err.Error(), "invalid mount options") {
		t.Fatalf("expected invalid mount options error, got %v", err)
	}
}

func TestGwcovMountRemoteStorage_PathTraversal(t *testing.T) {
	bmSwapExec(t, bmAlwaysOK())
	g, _ := bmGateway(t)
	cfg := BackupMountConfig{
		Type: "nfs", Server: "nas.local", Share: "/export/backup",
		MountPoint: "/mnt/../etc",
	}
	err := g.mountRemoteStorage(cfg)
	if err == nil || !strings.Contains(err.Error(), "path traversal") {
		t.Fatalf("expected path traversal error, got %v", err)
	}
}

func TestGwcovMountRemoteStorage_MkdirFails(t *testing.T) {
	bmSwapExec(t, bmAlwaysFail())
	g, _ := bmGateway(t)
	cfg := BackupMountConfig{Type: "nfs", Server: "nas.local", Share: "/export", MountPoint: "/mnt/privycs-backup"}
	err := g.mountRemoteStorage(cfg)
	if err == nil || !strings.Contains(err.Error(), "failed to create mount point") {
		t.Fatalf("expected mkdir failure error, got %v", err)
	}
}

func TestGwcovMountRemoteStorage_UnsupportedType(t *testing.T) {
	bmSwapExec(t, bmAlwaysOK())
	g, _ := bmGateway(t)
	cfg := BackupMountConfig{Type: "ftp", Server: "nas.local", Share: "/export", MountPoint: "/mnt/privycs-backup"}
	err := g.mountRemoteStorage(cfg)
	if err == nil || !strings.Contains(err.Error(), "unsupported mount type") {
		t.Fatalf("expected unsupported mount type error, got %v", err)
	}
}

func TestGwcovMountRemoteStorage_SMB_Success(t *testing.T) {
	bmSwapExec(t, bmAlwaysOK())
	g, _ := bmGateway(t)
	cfg := BackupMountConfig{
		Type: "smb", Server: "nas.local", Share: "/backup", Username: "u", Password: "p",
		MountPoint: "/mnt/privycs-backup", Options: "vers=3.0",
	}
	if err := g.mountRemoteStorage(cfg); err != nil {
		t.Fatalf("expected success, got %v", err)
	}
}

func TestGwcovMountRemoteStorage_SMB_CredentialsWriteFails(t *testing.T) {
	bmSwapExec(t, bmFailWhen("tee "+cifsCredentialsPath))
	g, _ := bmGateway(t)
	cfg := BackupMountConfig{
		Type: "smb", Server: "nas.local", Share: "/backup", Username: "u", Password: "p",
		MountPoint: "/mnt/privycs-backup",
	}
	err := g.mountRemoteStorage(cfg)
	if err == nil || !strings.Contains(err.Error(), "failed to write CIFS credentials") {
		t.Fatalf("expected CIFS credentials write failure, got %v", err)
	}
}

func TestGwcovMountRemoteStorage_SMB_MountCommandFails(t *testing.T) {
	bmSwapExec(t, bmFailWhen("mount -t cifs"))
	g, _ := bmGateway(t)
	cfg := BackupMountConfig{
		Type: "smb", Server: "nas.local", Share: "/backup", Username: "u", Password: "p",
		MountPoint: "/mnt/privycs-backup",
	}
	err := g.mountRemoteStorage(cfg)
	if err == nil || !strings.Contains(err.Error(), "mount failed") {
		t.Fatalf("expected mount failed error, got %v", err)
	}
}

func TestGwcovMountRemoteStorage_NFS_Success(t *testing.T) {
	bmSwapExec(t, bmAlwaysOK())
	g, _ := bmGateway(t)
	cfg := BackupMountConfig{
		Type: "nfs", Server: "nas.local", Share: "/export/backup",
		MountPoint: "/mnt/privycs-backup", Options: "ro",
	}
	if err := g.mountRemoteStorage(cfg); err != nil {
		t.Fatalf("expected success, got %v", err)
	}
}

func TestGwcovMountRemoteStorage_NFS_MountCommandFails(t *testing.T) {
	bmSwapExec(t, bmFailWhen("mount -t nfs"))
	g, _ := bmGateway(t)
	cfg := BackupMountConfig{Type: "nfs", Server: "nas.local", Share: "/export/backup", MountPoint: "/mnt/privycs-backup"}
	err := g.mountRemoteStorage(cfg)
	if err == nil || !strings.Contains(err.Error(), "mount failed") {
		t.Fatalf("expected mount failed error, got %v", err)
	}
}

func TestGwcovMountRemoteStorage_SFTP_Success(t *testing.T) {
	bmSwapExec(t, bmAlwaysOK())
	g, _ := bmGateway(t)
	cfg := BackupMountConfig{
		Type: "sftp", Server: "nas.local", Share: "/backup", Username: "u", SSHKey: "keydata",
		MountPoint: "/mnt/privycs-backup",
	}
	if err := g.mountRemoteStorage(cfg); err != nil {
		t.Fatalf("expected success, got %v", err)
	}
}

func TestGwcovMountRemoteStorage_SFTP_KeyWriteFails(t *testing.T) {
	bmSwapExec(t, bmFailWhen("tee "+sftpKeyPath))
	g, _ := bmGateway(t)
	cfg := BackupMountConfig{Type: "sftp", Server: "nas.local", Share: "/backup", Username: "u", SSHKey: "keydata", MountPoint: "/mnt/privycs-backup"}
	err := g.mountRemoteStorage(cfg)
	if err == nil || !strings.Contains(err.Error(), "failed to write SFTP key") {
		t.Fatalf("expected SFTP key write failure, got %v", err)
	}
}

func TestGwcovMountRemoteStorage_SFTP_MountCommandFails(t *testing.T) {
	bmSwapExec(t, bmFailWhen("sshfs"))
	g, _ := bmGateway(t)
	cfg := BackupMountConfig{Type: "sftp", Server: "nas.local", Share: "/backup", Username: "u", SSHKey: "keydata", MountPoint: "/mnt/privycs-backup"}
	err := g.mountRemoteStorage(cfg)
	if err == nil || !strings.Contains(err.Error(), "mount failed") {
		t.Fatalf("expected mount failed error, got %v", err)
	}
}

// ---------------------------------------------------------------------------
// unmountRemoteStorage
// ---------------------------------------------------------------------------

func TestGwcovUnmountRemoteStorage_Success(t *testing.T) {
	bmSwapExec(t, bmAlwaysOK())
	g, _ := bmGateway(t)
	if err := g.unmountRemoteStorage("/mnt/privycs-backup"); err != nil {
		t.Fatalf("expected success, got %v", err)
	}
}

func TestGwcovUnmountRemoteStorage_LazyFallbackSucceeds(t *testing.T) {
	bmSwapExec(t, bmFailWhen("umount /mnt/privycs-backup")) // first plain umount fails; "-l" variant not matched -> succeeds
	g, _ := bmGateway(t)
	if err := g.unmountRemoteStorage("/mnt/privycs-backup"); err != nil {
		t.Fatalf("expected lazy-unmount success, got %v", err)
	}
}

func TestGwcovUnmountRemoteStorage_BothFail(t *testing.T) {
	bmSwapExec(t, bmAlwaysFail())
	g, _ := bmGateway(t)
	err := g.unmountRemoteStorage("/mnt/privycs-backup")
	if err == nil || !strings.Contains(err.Error(), "umount failed") {
		t.Fatalf("expected umount failed error, got %v", err)
	}
}

// ---------------------------------------------------------------------------
// writeCIFSCredentials / writeSFTPKey
// ---------------------------------------------------------------------------

func TestGwcovWriteCIFSCredentials_Success(t *testing.T) {
	bmSwapExec(t, bmAlwaysOK())
	g, _ := bmGateway(t)
	if err := g.writeCIFSCredentials("user", "pass"); err != nil {
		t.Fatalf("expected success, got %v", err)
	}
}

func TestGwcovWriteCIFSCredentials_TeeFails(t *testing.T) {
	bmSwapExec(t, bmFailWhen("tee"))
	g, _ := bmGateway(t)
	err := g.writeCIFSCredentials("user", "pass")
	if err == nil || !strings.Contains(err.Error(), "failed to write credentials") {
		t.Fatalf("expected write credentials failure, got %v", err)
	}
}

func TestGwcovWriteCIFSCredentials_ChmodFails(t *testing.T) {
	bmSwapExec(t, bmFailWhen("chmod"))
	g, _ := bmGateway(t)
	err := g.writeCIFSCredentials("user", "pass")
	if err == nil || !strings.Contains(err.Error(), "failed to set credentials permissions") {
		t.Fatalf("expected chmod failure, got %v", err)
	}
}

func TestGwcovWriteSFTPKey_Success(t *testing.T) {
	bmSwapExec(t, bmAlwaysOK())
	g, _ := bmGateway(t)
	if err := g.writeSFTPKey("keydata"); err != nil {
		t.Fatalf("expected success, got %v", err)
	}
}

func TestGwcovWriteSFTPKey_TeeFails(t *testing.T) {
	bmSwapExec(t, bmFailWhen("tee"))
	g, _ := bmGateway(t)
	err := g.writeSFTPKey("keydata")
	if err == nil || !strings.Contains(err.Error(), "failed to write SSH key") {
		t.Fatalf("expected write SSH key failure, got %v", err)
	}
}

func TestGwcovWriteSFTPKey_ChmodFails(t *testing.T) {
	bmSwapExec(t, bmFailWhen("chmod"))
	g, _ := bmGateway(t)
	err := g.writeSFTPKey("keydata")
	if err == nil || !strings.Contains(err.Error(), "failed to set key permissions") {
		t.Fatalf("expected chmod failure, got %v", err)
	}
}

// ---------------------------------------------------------------------------
// writeFstabEntry / writeSFTPSystemdMount / removeFstabEntry
// ---------------------------------------------------------------------------

func TestGwcovWriteFstabEntry_SMB_Success(t *testing.T) {
	bmSwapExec(t, bmAlwaysOK())
	g, _ := bmGateway(t)
	cfg := BackupMountConfig{Type: "smb", Server: "nas.local", Share: "/backup", MountPoint: "/mnt/privycs-backup"}
	if err := g.writeFstabEntry(cfg); err != nil {
		t.Fatalf("expected success, got %v", err)
	}
}

func TestGwcovWriteFstabEntry_NFS_Success(t *testing.T) {
	bmSwapExec(t, bmAlwaysOK())
	g, _ := bmGateway(t)
	cfg := BackupMountConfig{Type: "nfs", Server: "nas.local", Share: "/export/backup", MountPoint: "/mnt/privycs-backup", Options: "ro"}
	if err := g.writeFstabEntry(cfg); err != nil {
		t.Fatalf("expected success, got %v", err)
	}
}

func TestGwcovWriteFstabEntry_TeeFails(t *testing.T) {
	bmSwapExec(t, bmAlwaysFail())
	g, _ := bmGateway(t)
	cfg := BackupMountConfig{Type: "smb", Server: "nas.local", Share: "/backup", MountPoint: "/mnt/privycs-backup"}
	err := g.writeFstabEntry(cfg)
	if err == nil || !strings.Contains(err.Error(), "failed to write fstab") {
		t.Fatalf("expected fstab write failure, got %v", err)
	}
}

func TestGwcovWriteFstabEntry_SFTP_DelegatesToSystemdMount(t *testing.T) {
	bmSwapExec(t, bmAlwaysOK())
	g, _ := bmGateway(t)
	cfg := BackupMountConfig{Type: "sftp", Server: "nas.local", Share: "/backup", Username: "u", MountPoint: "/mnt/privycs-backup"}
	if err := g.writeFstabEntry(cfg); err != nil {
		t.Fatalf("expected success (systemd mount unit), got %v", err)
	}
}

func TestGwcovWriteSFTPSystemdMount_TeeFails(t *testing.T) {
	bmSwapExec(t, bmAlwaysFail())
	g, _ := bmGateway(t)
	cfg := BackupMountConfig{Type: "sftp", Server: "nas.local", Share: "/backup", Username: "u", MountPoint: "/mnt/privycs-backup"}
	err := g.writeSFTPSystemdMount(cfg)
	if err == nil || !strings.Contains(err.Error(), "failed to write systemd mount unit") {
		t.Fatalf("expected systemd mount unit write failure, got %v", err)
	}
}

func TestGwcovRemoveFstabEntry_Success(t *testing.T) {
	bmSwapExec(t, bmAlwaysOK())
	g, _ := bmGateway(t)
	if err := g.removeFstabEntry("/mnt/privycs-backup"); err != nil {
		t.Fatalf("expected success, got %v", err)
	}
}

func TestGwcovRemoveFstabEntry_TeeFails(t *testing.T) {
	bmSwapExec(t, bmAlwaysFail())
	g, _ := bmGateway(t)
	err := g.removeFstabEntry("/mnt/privycs-backup")
	if err == nil || !strings.Contains(err.Error(), "failed to write fstab") {
		t.Fatalf("expected fstab write failure, got %v", err)
	}
}

// ---------------------------------------------------------------------------
// systemdMountUnitName (pure)
// ---------------------------------------------------------------------------

func TestGwcovSystemdMountUnitName(t *testing.T) {
	got := systemdMountUnitName("/mnt/privycs-backup")
	want := "mnt-privycs-backup.mount"
	if got != want {
		t.Fatalf("systemdMountUnitName() = %q, want %q", got, want)
	}
}

// ---------------------------------------------------------------------------
// checkMountStatus / getMountUsage
// ---------------------------------------------------------------------------

func TestGwcovCheckMountStatus_NotMounted(t *testing.T) {
	bmSwapExec(t, bmAlwaysFail()) // "mountpoint -q" fails -> not mounted
	g, _ := bmGateway(t)
	mounted, free, err := g.checkMountStatus("/mnt/privycs-backup")
	if err != nil || mounted || free != "" {
		t.Fatalf("expected (false, \"\", nil), got (%v, %q, %v)", mounted, free, err)
	}
}

func TestGwcovCheckMountStatus_MountedDFFails(t *testing.T) {
	bmSwapExec(t, bmFailWhen("df"))
	g, _ := bmGateway(t)
	mounted, free, err := g.checkMountStatus("/mnt/privycs-backup")
	if err != nil || !mounted || free != "unknown" {
		t.Fatalf("expected (true, \"unknown\", nil), got (%v, %q, %v)", mounted, free, err)
	}
}

func TestGwcovCheckMountStatus_MountedDFSucceeds(t *testing.T) {
	bmSwapExec(t, bmStdout("Avail\n10G\n"))
	g, _ := bmGateway(t)
	mounted, free, err := g.checkMountStatus("/mnt/privycs-backup")
	if err != nil || !mounted || free != "10G" {
		t.Fatalf("expected (true, \"10G\", nil), got (%v, %q, %v)", mounted, free, err)
	}
}

func TestGwcovGetMountUsage_NotMounted(t *testing.T) {
	bmSwapExec(t, bmAlwaysFail())
	g, _ := bmGateway(t)
	total, used, avail, pct := g.getMountUsage("/mnt/privycs-backup")
	if total != "" || used != "" || avail != "" || pct != 0 {
		t.Fatalf("expected zero values, got (%q, %q, %q, %d)", total, used, avail, pct)
	}
}

func TestGwcovGetMountUsage_DFFails(t *testing.T) {
	bmSwapExec(t, bmFailWhen("df"))
	g, _ := bmGateway(t)
	total, used, avail, pct := g.getMountUsage("/mnt/privycs-backup")
	if total != "" || used != "" || avail != "" || pct != 0 {
		t.Fatalf("expected zero values, got (%q, %q, %q, %d)", total, used, avail, pct)
	}
}

func TestGwcovGetMountUsage_Success(t *testing.T) {
	bmSwapExec(t, bmStdout("Size Used Avail Use%\n10G 5G 5G 50%\n"))
	g, _ := bmGateway(t)
	total, used, avail, pct := g.getMountUsage("/mnt/privycs-backup")
	if total != "10G" || used != "5G" || avail != "5G" || pct != 50 {
		t.Fatalf("expected (10G, 5G, 5G, 50), got (%q, %q, %q, %d)", total, used, avail, pct)
	}
}

func TestGwcovGetMountUsage_ShortOutputLine(t *testing.T) {
	bmSwapExec(t, bmStdout("Size Used Avail Use%\n\n"))
	g, _ := bmGateway(t)
	total, used, avail, pct := g.getMountUsage("/mnt/privycs-backup")
	if total != "" || used != "" || avail != "" || pct != 0 {
		t.Fatalf("expected zero values for short output line, got (%q, %q, %q, %d)", total, used, avail, pct)
	}
}

// ---------------------------------------------------------------------------
// readMountConfig / updateMountStatus (DB, no expectations registered)
// ---------------------------------------------------------------------------

func TestGwcovReadMountConfig_NoExpectations(t *testing.T) {
	g, _ := bmGateway(t)
	cfg := g.readMountConfig(context.Background())
	if cfg.MountPoint == "" {
		t.Fatalf("expected default MountPoint to be set, got empty")
	}
}

func TestGwcovUpdateMountStatus_NoExpectations(t *testing.T) {
	g, _ := bmGateway(t)
	// Should not panic even though the underlying Exec has no matching
	// expectation and therefore errors internally (error is swallowed).
	g.updateMountStatus(context.Background(), "error", "boom")
}

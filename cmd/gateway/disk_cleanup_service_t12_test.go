package main

// Coverage tests for disk_cleanup_service.go (batch T12F).
//
// disk_cleanup_service.go calls exec.Command(...) DIRECTLY (not through the
// package-level execCommand/execCommandContext DI vars from exec_helper.go),
// so there is no seam to swap here. On this host the real target directories
// (/var/log/suricata, /var/log/openvpn, /var/log/postgresql) contain REAL
// production log files, and cleanLogDirectory's populated-directory branch
// runs `sudo find ... -delete` -- so these tests are deliberately restricted
// to the early-return branches that provably never reach that exec call
// (days<=0, or a directory that does not exist), plus the read-only helpers
// (sudo stat / df) which cannot mutate anything.
//
// truncateFileIfOverSize is only exercised via a nonexistent file path, so
// the "sudo stat" lookup fails and the function returns before ever reaching
// the destructive "sudo truncate" call.
//
// cleanWebDeployBackups(0) short-circuits before any I/O. The real-glob
// variant is guarded: it only proceeds if the glob pattern currently matches
// nothing on this host, so cleanWebDeployBackups can never delete a real
// backup directory.
//
// getDiskUsage() shells out to `df` (read-only) directly -- safe to call for
// real.

import (
	"os"
	"path/filepath"
	"testing"
)

func TestT12F_CleanLogDirectory_DaysZeroReturnsImmediately(t *testing.T) {
	t.Parallel()

	// days <= 0 short-circuits before the os.Stat/exec calls, so passing a
	// directory that may or may not exist is irrelevant here.
	count, err := cleanLogDirectory("/var/log/suricata/", "*.json", 0)
	if err != nil {
		t.Fatalf("expected nil error for days<=0, got %v", err)
	}
	if count != 0 {
		t.Errorf("expected count=0, got %d", count)
	}

	count, err = cleanLogDirectory("/var/log/suricata/", "*.json", -5)
	if err != nil {
		t.Fatalf("expected nil error for negative days, got %v", err)
	}
	if count != 0 {
		t.Errorf("expected count=0, got %d", count)
	}
}

func TestT12F_CleanLogDirectory_NonexistentDirectoryReturnsImmediately(t *testing.T) {
	t.Parallel()

	dir := "/nonexistent-t12f-disk-cleanup-dir/"
	if _, err := os.Stat(dir); err == nil {
		t.Skip("unexpectedly exists -- refusing to run to avoid real deletes")
	}

	count, err := cleanLogDirectory(dir, "*.log", 30)
	if err != nil {
		t.Fatalf("expected nil error for a nonexistent directory, got %v", err)
	}
	if count != 0 {
		t.Errorf("expected count=0 for a nonexistent directory, got %d", count)
	}
}

func TestT12F_TruncateFileIfOverSize_NonexistentFileReturnsFalse(t *testing.T) {
	t.Parallel()

	path := "/nonexistent-t12f-disk-cleanup-file.log"
	if _, err := os.Stat(path); err == nil {
		t.Skip("unexpectedly exists -- refusing to run")
	}

	truncated, err := truncateFileIfOverSize(path, 1024*1024)
	if err != nil {
		t.Fatalf("expected nil error when the file does not exist, got %v", err)
	}
	if truncated {
		t.Error("expected truncated=false when the file does not exist")
	}
}

func TestT12F_CleanWebDeployBackups_KeepCountZeroReturnsImmediately(t *testing.T) {
	t.Parallel()

	deleted, err := cleanWebDeployBackups(0)
	if err != nil {
		t.Fatalf("expected nil error for keepCount<=0, got %v", err)
	}
	if deleted != 0 {
		t.Errorf("expected deleted=0, got %d", deleted)
	}

	deleted, err = cleanWebDeployBackups(-1)
	if err != nil {
		t.Fatalf("expected nil error for negative keepCount, got %v", err)
	}
	if deleted != 0 {
		t.Errorf("expected deleted=0, got %d", deleted)
	}
}

func TestT12F_CleanWebDeployBackups_NoMatchesReturnsZero(t *testing.T) {
	t.Parallel()

	// Guard: only proceed if the real glob pattern currently has no matches
	// on this host, so the "len(matches) <= keepCount -> nothing to delete"
	// branch is reached and no real backup directory is ever at risk.
	matches, err := filepath.Glob("/var/www/privycs.backup.*")
	if err != nil {
		t.Fatalf("glob failed: %v", err)
	}
	if len(matches) > 0 {
		t.Skip("real web deploy backups present on this host -- refusing to run")
	}

	deleted, err := cleanWebDeployBackups(1000000)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if deleted != 0 {
		t.Errorf("expected deleted=0 when there are no matches, got %d", deleted)
	}
}

func TestT12F_GetDiskUsage_ReturnsRealReadOnlyStats(t *testing.T) {
	t.Parallel()

	info := getDiskUsage()
	if info.TotalGB <= 0 {
		t.Errorf("expected TotalGB > 0 on a real host, got %d", info.TotalGB)
	}
	if info.UsedPercent < 0 || info.UsedPercent > 100 {
		t.Errorf("expected UsedPercent in [0,100], got %d", info.UsedPercent)
	}
}

// runDiskCleanup with an all-zero config makes every sub-step a no-op except
// the (read-only) disk usage check, so it is safe to run end-to-end. A very
// low DiskWarningPercent also exercises the warning-triggered branch.
func TestT12F_RunDiskCleanup_NoOpConfigStillChecksDiskUsage(t *testing.T) {
	t.Parallel()

	config := DiskCleanupConfig{
		SuricataDays:       0,
		OpenVPNDays:        0,
		PostgreSQLDays:     0,
		WebBackupsKeep:     0,
		SuricataStatsMaxMB: 0,
		DiskWarningPercent: 1,
	}

	result := runDiskCleanup(config)

	if result.SuricataFiles != 0 {
		t.Errorf("expected SuricataFiles=0 for a no-op config, got %d", result.SuricataFiles)
	}
	if result.OpenVPNFiles != 0 {
		t.Errorf("expected OpenVPNFiles=0 for a no-op config, got %d", result.OpenVPNFiles)
	}
	if result.PostgreSQLFiles != 0 {
		t.Errorf("expected PostgreSQLFiles=0 for a no-op config, got %d", result.PostgreSQLFiles)
	}
	if result.WebBackups != 0 {
		t.Errorf("expected WebBackups=0 for a no-op config, got %d", result.WebBackups)
	}
	if result.StatsTruncated {
		t.Error("expected StatsTruncated=false when SuricataStatsMaxMB<=0 (truncate check skipped)")
	}
	if result.DiskUsedPercent <= 0 {
		t.Errorf("expected DiskUsedPercent > 0 from the real disk usage check, got %d", result.DiskUsedPercent)
	}
	// DiskWarningPercent=1 should trigger the warning on any real host with
	// more than 1%% disk usage.
	if !result.DiskWarning {
		t.Error("expected DiskWarning=true with DiskWarningPercent=1 on a real host")
	}
}

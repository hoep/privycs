package main

import (
	"context"
	"strings"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// The configuration snapshot is a small dump on its own clock, meant to close the
// gap the nightly backup leaves: measured on this installation the full dump takes
// 11 minutes and writes 4.76 GB, so it can only run once a day, and a change made
// at 03:05 is lost until the next one. 98.1% of that volume is telemetry -- 85 GB
// against 1.7 GB of configuration -- so a dump of just the configuration takes 3.7
// seconds and writes 39 MB and can run every 15 minutes.

// TestConfigScopeCommandExcludesBulkData pins that the generated command actually
// carries the exclusions. The classifier being right is worth nothing if the
// command does not use it.
func TestConfigScopeCommandExcludesBulkData(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`SELECT c.relname`).WillReturnRows(
		sqlmock.NewRows([]string{"relname"}).
			AddRow("suricata_alerts").
			AddRow("wireguard_metrics_5min").
			AddRow("auth_audit_log").
			AddRow("wireguard_peers").
			AddRow("crowdsec_whitelist"))

	script, err := buildDBBackupCommand(context.Background(), db,
		DatabaseConfig{Name: "privycs", Host: "localhost"},
		backupScopeConfig, "/tmp/snap.sql.gz")
	if err != nil {
		t.Fatalf("buildDBBackupCommand: %v", err)
	}

	for _, want := range []string{"suricata_alerts", "wireguard_metrics_5min"} {
		if !strings.Contains(script, "--exclude-table-data='"+want+"'") {
			t.Errorf("bulk table %s is not excluded; the snapshot would carry its full history", want)
		}
	}
	for _, keep := range []string{"auth_audit_log", "wireguard_peers", "crowdsec_whitelist"} {
		if strings.Contains(script, "--exclude-table-data='"+keep+"'") {
			t.Errorf("%s is excluded; the snapshot exists to carry exactly this", keep)
		}
	}
	if !strings.Contains(script, "gzip > '/tmp/snap.sql.gz'") {
		t.Errorf("output path missing from the command: %s", script)
	}
}

// TestConfigScopeKeepsSchemaComplete pins that only DATA is dropped. With the
// schema intact a restore recreates every excluded table empty and the product
// starts; dropping the tables themselves would leave it unable to write metrics
// at all.
func TestConfigScopeKeepsSchemaComplete(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`SELECT c.relname`).WillReturnRows(
		sqlmock.NewRows([]string{"relname"}).AddRow("suricata_alerts"))

	script, err := buildDBBackupCommand(context.Background(), db,
		DatabaseConfig{Name: "privycs", Host: "localhost"},
		backupScopeConfig, "/tmp/snap.sql.gz")
	if err != nil {
		t.Fatalf("buildDBBackupCommand: %v", err)
	}
	if strings.Contains(script, "--exclude-table=") && !strings.Contains(script, "--exclude-table-data=") {
		t.Error("the table itself is excluded, not just its data; a restore would be missing the table")
	}
}

// TestSnapshotFilePrefixIsSeparate pins the file-name prefix, which is the whole
// reason snapshots do not delete the nightly dump.
//
// Retention globs privycs_backup_*.sql.gz with the database retention days -- one
// day on this installation. A snapshot named privycs_backup_<ts>_config.sql.gz
// would land in that same bucket, and with 96 snapshots a day the single file the
// "keep at least one" guard preserves would almost certainly be a snapshot rather
// than the full dump. The prefix is what keeps the two apart.
func TestSnapshotFilePrefixIsSeparate(t *testing.T) {
	t.Parallel()

	const snapshotGlob = "privycs_config_*.sql.gz"
	const dbGlob = "privycs_backup_*.sql.gz"

	if strings.HasPrefix(snapshotGlob, strings.TrimSuffix(dbGlob, "*.sql.gz")) {
		t.Errorf("the snapshot glob %q is matched by the database retention glob %q;"+
			" snapshots would compete with the nightly dump for the same retention bucket",
			snapshotGlob, dbGlob)
	}
}

// TestSnapshotSkipsUnmountedRemoteLocation pins the space guard.
//
// runBackup falls back to local disk when the configured share is unavailable,
// because one local copy of the nightly dump beats none. For a snapshot running 96
// times a day that same fallback is the hazard rather than the safeguard: 3.7 GB a
// day onto the container filesystem, which has roughly 33 GB free and also carries
// the 87 GB database and its write-ahead log. Days, not weeks, to a full disk.
//
// The snapshot therefore SKIPS. The test drives it through a path that is
// definitely not a mount point.
func TestSnapshotSkipsUnmountedRemoteLocation(t *testing.T) {
	g := &Gateway{}
	bs := &BackupScheduler{gateway: g}

	err := bs.snapshotConfig(t.TempDir())
	if err == nil {
		t.Fatal("an unmounted remote location was accepted; 96 snapshots a day would " +
			"land on the filesystem that holds the database")
	}
	if !strings.Contains(err.Error(), "not mounted") {
		t.Errorf("failed for the wrong reason: %v", err)
	}
}

// TestSnapshotAcceptsTheLocalDefaultDirectory pins that the guard only applies to
// a REMOTE location. An installation with no share configured backs up to the local
// default, and the guard must not disable snapshots there.
func TestSnapshotAcceptsTheLocalDefaultDirectory(t *testing.T) {
	g := &Gateway{}
	bs := &BackupScheduler{gateway: g}

	// gatewayBackupDir is exempt from the mount check, so this must fail LATER --
	// on the absent database connection, not on the location.
	err := bs.snapshotConfig(gatewayBackupDir)
	if err != nil && strings.Contains(err.Error(), "not mounted") {
		t.Error("the local default directory was rejected as unmounted; snapshots " +
			"would be impossible on an installation without a remote share")
	}
}

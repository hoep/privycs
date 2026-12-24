//go:build integration

package main

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/hoep/privycs/internal/gateway/repository"
)

// TestFlowBackup drives the DB-backed backup *schedule* (auto-backup config)
// critical flow end-to-end against a REAL PostgreSQL container (no sqlmock).
//
// Scope note -- which backup slice this covers and why:
//
// The gateway exposes several "backup" surfaces. The create/list endpoints for
// gateway-config and agent backups (HandleCreateGatewayBackup /
// HandleListGatewayBackups) are filesystem/exec driven: they shell out to
// `sudo tar`, write tar.gz archives under /var/backups/privycs, and enumerate
// backups with os.ReadDir -- there is no DB row to assert against, so they are
// NOT meaningful integration targets here. Likewise HandleTriggerBackupNow /
// HandleRunRetentionNow only spawn the scheduler goroutine (pg_dump / tar /
// file retention) and need a wired backupScheduler.
//
// The genuinely DB-backed backup slice is the auto-backup *schedule*, persisted
// as the server_settings singleton row (id = 1). That is what this test drives:
//
//  1. GET SCHEDULE  -- via the real handler HandleGetBackupSchedule
//     (repository.ServerSettingsSQL.GetBackupScheduleRow -> SELECT ... FROM
//     server_settings WHERE id = 1), asserting the install defaults.
//  2. UPDATE/CREATE -- via the real handler HandleUpdateBackupSchedule
//     (UpdateBackupScheduleField -> UPDATE server_settings, one allow-listed
//     column per supplied field), persisting a new schedule.
//  3. ASSERT        -- query the real DB directly AND re-run the GET handler to
//     confirm the persisted schedule round-trips through the real SQL path.
//  4. GUARD         -- confirm the allow-list rejects a non-updatable column
//     (UpdateBackupScheduleField never interpolates caller-supplied identifiers).
//
// Filesystem/exec parts deliberately SKIPPED (no DB state): tar archive
// creation, os.ReadDir listing, pg_dump, retention file deletion, NFS/SMB mount.
func TestFlowBackup(t *testing.T) {
	g, db := newIntegrationGateway(t)
	ctx := context.Background()

	// The backup-schedule handlers read g.connectionPool.GetDB() (the Gateway's
	// own pool field), whereas the harness wires g.dbManager.connectionPool.
	// Point the Gateway pool at the same live container pool -- test-side wiring
	// only, no source change. Both resolve to the same *sql.DB.
	g.connectionPool = g.dbManager.connectionPool

	// ---- Setup: seed the server_settings singleton (id = 1) ------------------
	// The migration baseline creates the table (CHECK (id = 1), column DEFAULTs)
	// but ships no seed row; production seeds it at install time. The schedule
	// handlers query WHERE id = 1, so insert the singleton, letting every column
	// fall back to its schema DEFAULT (enabled=true, hour=3, minute=0, retention
	// '30', includes=true).
	if _, err := db.ExecContext(ctx, `INSERT INTO server_settings (id) VALUES (1)`); err != nil {
		t.Fatalf("seed server_settings singleton: %v", err)
	}

	// ---- Step 1: read the freshly-seeded schedule via the real handler -------
	getSchedule := func() bkFlowScheduleConfig {
		t.Helper()
		req := httptest.NewRequest(http.MethodGet, "/api/v1/backup/schedule", nil)
		rr := httptest.NewRecorder()
		g.HandleGetBackupSchedule(rr, req)
		if rr.Code != http.StatusOK {
			t.Fatalf("get schedule: expected status %d, got %d (body: %s)", http.StatusOK, rr.Code, rr.Body.String())
		}
		var resp struct {
			Success bool                 `json:"success"`
			Config  bkFlowScheduleConfig `json:"config"`
		}
		if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
			t.Fatalf("decode schedule response: %v (body: %s)", err, rr.Body.String())
		}
		if !resp.Success {
			t.Fatalf("get schedule: success=false (body: %s)", rr.Body.String())
		}
		return resp.Config
	}

	initial := getSchedule()
	if !initial.Enabled {
		t.Fatalf("default schedule should be enabled, got enabled=%v", initial.Enabled)
	}
	if initial.Hour != 3 || initial.Minute != 0 {
		t.Fatalf("default schedule time: expected 03:00, got %02d:%02d", initial.Hour, initial.Minute)
	}
	if initial.RetentionDB != "30" || initial.RetentionGateway != "30" || initial.RetentionAgents != "30" {
		t.Fatalf("default retention: expected all '30', got db=%q gw=%q agents=%q",
			initial.RetentionDB, initial.RetentionGateway, initial.RetentionAgents)
	}
	if initial.Location != "/var/backups/privycs" {
		t.Fatalf("default location: expected %q, got %q", "/var/backups/privycs", initial.Location)
	}
	if initial.LastRun != nil || initial.LastStatus != nil || initial.LastError != nil {
		t.Fatalf("fresh schedule should have no last-run state: run=%v status=%v err=%v",
			initial.LastRun, initial.LastStatus, initial.LastError)
	}

	// ---- Step 2: update (the "create"/persist side) via the real handler -----
	enabled := false
	hour := 2
	minute := 15
	retDB := "14"
	retGW := "21"
	retAgents := "7"
	includeAgents := false
	location := g.readMountConfig(ctx).MountPoint // the only other destination the handler accepts
	updateBody, err := json.Marshal(map[string]interface{}{
		"enabled":           enabled,
		"schedule_hour":     hour,
		"schedule_minute":   minute,
		"retention_db":      retDB,
		"retention_gateway": retGW,
		"retention_agents":  retAgents,
		"include_agents":    includeAgents,
		"backup_location":   location,
	})
	if err != nil {
		t.Fatalf("marshal update request: %v", err)
	}

	req := httptest.NewRequest(http.MethodPut, "/api/v1/backup/schedule", bytes.NewReader(updateBody))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()
	g.HandleUpdateBackupSchedule(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("update schedule: expected status %d, got %d (body: %s)", http.StatusOK, rr.Code, rr.Body.String())
	}

	// ---- Step 3a: assert the real DB row reflects every updated column -------
	var (
		dbEnabled                                 bool
		dbHour, dbMinute                          int
		dbRetDB, dbRetGW, dbRetAgents, dbLocation string
		dbIncludeAgents, dbIncludeDB              bool
	)
	if err := db.QueryRowContext(ctx, `
		SELECT backup_automatic_backups, backup_schedule_hour, backup_schedule_minute,
		       backup_retention_db, backup_retention_gateway, backup_retention_agents,
		       backup_location, backup_include_agents, backup_include_db
		  FROM server_settings WHERE id = 1`,
	).Scan(&dbEnabled, &dbHour, &dbMinute, &dbRetDB, &dbRetGW, &dbRetAgents,
		&dbLocation, &dbIncludeAgents, &dbIncludeDB); err != nil {
		t.Fatalf("read updated schedule from DB: %v", err)
	}
	if dbEnabled != enabled {
		t.Fatalf("DB backup_automatic_backups: expected %v, got %v", enabled, dbEnabled)
	}
	if dbHour != hour || dbMinute != minute {
		t.Fatalf("DB schedule time: expected %02d:%02d, got %02d:%02d", hour, minute, dbHour, dbMinute)
	}
	if dbRetDB != retDB || dbRetGW != retGW || dbRetAgents != retAgents {
		t.Fatalf("DB retention: expected db=%q gw=%q agents=%q, got db=%q gw=%q agents=%q",
			retDB, retGW, retAgents, dbRetDB, dbRetGW, dbRetAgents)
	}
	if dbLocation != location {
		t.Fatalf("DB backup_location: expected %q, got %q", location, dbLocation)
	}
	if dbIncludeAgents != includeAgents {
		t.Fatalf("DB backup_include_agents: expected %v, got %v", includeAgents, dbIncludeAgents)
	}
	// include_db was NOT in the request, so it must remain at its seeded default.
	if !dbIncludeDB {
		t.Fatalf("DB backup_include_db: untouched field should stay true, got %v", dbIncludeDB)
	}

	// ---- Step 3b: re-read through the real GET handler to confirm round-trip -
	after := getSchedule()
	if after.Enabled != enabled {
		t.Fatalf("re-read enabled: expected %v, got %v", enabled, after.Enabled)
	}
	if after.Hour != hour || after.Minute != minute {
		t.Fatalf("re-read schedule time: expected %02d:%02d, got %02d:%02d", hour, minute, after.Hour, after.Minute)
	}
	if after.RetentionDB != retDB || after.RetentionGateway != retGW || after.RetentionAgents != retAgents {
		t.Fatalf("re-read retention: expected db=%q gw=%q agents=%q, got db=%q gw=%q agents=%q",
			retDB, retGW, retAgents, after.RetentionDB, after.RetentionGateway, after.RetentionAgents)
	}
	if after.Location != location {
		t.Fatalf("re-read location: expected %q, got %q", location, after.Location)
	}
	if after.IncludeAgents != includeAgents {
		t.Fatalf("re-read include_agents: expected %v, got %v", includeAgents, after.IncludeAgents)
	}

	// ---- Step 4: the allow-list guards the interpolated column name ----------
	// UpdateBackupScheduleField must reject any column outside its fixed
	// allow-list, so no caller-supplied identifier can reach the formatted SQL.
	repo := repository.NewServerSettingsSQL(db)
	if err := repo.UpdateBackupScheduleField(ctx, "backup_schedule_hour", 5); err != nil {
		t.Fatalf("allow-listed column update should succeed: %v", err)
	}
	if err := repo.UpdateBackupScheduleField(ctx, "id = 1; DROP TABLE server_settings; --", 0); err == nil {
		t.Fatal("expected non-allow-listed column to be rejected, got nil error")
	}
	// The legitimate update above must still be observable, and the table intact.
	var guardHour int
	if err := db.QueryRowContext(ctx,
		`SELECT backup_schedule_hour FROM server_settings WHERE id = 1`,
	).Scan(&guardHour); err != nil {
		t.Fatalf("server_settings must still exist after rejected update: %v", err)
	}
	if guardHour != 5 {
		t.Fatalf("allow-listed update not persisted: expected hour 5, got %d", guardHour)
	}
}

// bkFlowScheduleConfig mirrors the anonymous JSON struct emitted by
// HandleGetBackupSchedule's "config" object. Kept test-local with the bkFlow*
// prefix to avoid clashing with any production type.
type bkFlowScheduleConfig struct {
	Enabled          bool    `json:"enabled"`
	RetentionDB      string  `json:"retention_db"`
	RetentionGateway string  `json:"retention_gateway"`
	RetentionAgents  string  `json:"retention_agents"`
	Location         string  `json:"location"`
	Hour             int     `json:"schedule_hour"`
	Minute           int     `json:"schedule_minute"`
	IncludeDB        bool    `json:"include_db"`
	IncludeGateway   bool    `json:"include_gateway"`
	IncludeAgents    bool    `json:"include_agents"`
	LastRun          *string `json:"last_run"`
	LastStatus       *string `json:"last_status"`
	LastError        *string `json:"last_error"`
}

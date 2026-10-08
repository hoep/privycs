package main

// Sqlmock-based tests for suricata_repository.go.
//
// The existing suricata_repository_test.go in this package uses a real Postgres
// connection and skips when one isn't available -- those tests don't contribute
// to coverage in CI. This file replicates the same surface with sqlmock so the
// coverage actually moves.
//
// We cover:
//   - NewSuricataRepository (constructor)
//   - RecordStatus (Happy + validation + DBError)
//   - GetLatestStatus (Happy + NotFound + DBError + validation)
//   - UpdateAlertAutoBan (Happy + NotFound + DBError + validation)
//   - GetConfig (Happy + NotFound + DBError + validation)
//   - UpsertConfig (Happy + validation + bad JSON + DBError)
//
// RecordAlert and GetAlerts are deferred: RecordAlert instantiates a
// TaxonomyRepository which would need its own ExpectQuery scaffolding;
// GetAlerts has dynamic-filter code paths that warrant their own focused
// file.

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/hoep/privycs/pkg/testutil"
)

func newSuricataRepoForTest(t *testing.T) (*SuricataRepository, sqlmock.Sqlmock) {
	t.Helper()
	db, mock := testutil.NewSQLMock(t)
	return NewSuricataRepository(func() *sql.DB { return db }), mock
}

// ===== NewSuricataRepository =====

func TestNewSuricataRepository_Sqlmock(t *testing.T) {
	t.Parallel()
	db, _ := testutil.NewSQLMock(t)
	r := NewSuricataRepository(func() *sql.DB { return db })
	if r == nil {
		t.Fatal("nil")
	}
}

// ===== RecordStatus =====

func TestSuricataRepo_RecordStatus_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newSuricataRepoForTest(t)
	mock.ExpectExec(`INSERT INTO suricata_status`).
		WillReturnResult(sqlmock.NewResult(1, 1))
	s := &SuricataStatus{AgentID: "a-1", Installed: true, Version: "7.0.0", Timestamp: time.Now()}
	if err := r.RecordStatus(context.Background(), s); err != nil {
		t.Fatal(err)
	}
}

func TestSuricataRepo_RecordStatus_MissingAgentID(t *testing.T) {
	t.Parallel()
	r, _ := newSuricataRepoForTest(t)
	if err := r.RecordStatus(context.Background(), &SuricataStatus{}); err == nil {
		t.Fatal("expected validation error")
	}
}

func TestSuricataRepo_RecordStatus_DBError(t *testing.T) {
	t.Parallel()
	r, mock := newSuricataRepoForTest(t)
	mock.ExpectExec(`INSERT INTO suricata_status`).
		WillReturnError(errors.New("boom"))
	if err := r.RecordStatus(context.Background(), &SuricataStatus{AgentID: "a"}); err == nil {
		t.Fatal("expected error")
	}
}

// ===== GetLatestStatus =====

var suricataStatusColumns = []string{
	"id", "agent_id", "installed", "service_running", "version", "ruleset_version",
	"interface", "home_net", "mode", "packets_per_second", "drop_rate",
	"cpu_usage", "memory_usage_mb", "rules_loaded", "rules_enabled",
	"alerts_critical", "alerts_high", "alerts_medium", "alerts_low", "timestamp",
}

func TestSuricataRepo_GetLatestStatus_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newSuricataRepoForTest(t)
	mock.ExpectQuery(`FROM suricata_status\s+WHERE agent_id = \$1\s+ORDER BY timestamp DESC\s+LIMIT 1`).
		WithArgs("a-1").
		WillReturnRows(sqlmock.NewRows(suricataStatusColumns).AddRow(
			1, "a-1", true, true, "7.0.0", "1.0",
			"eth0", "10.0.0.0/8", "ids", 1000.0, 0.1,
			25.5, int64(512), 10000, 9500,
			5, 10, 20, 100, time.Now(),
		))
	got, err := r.GetLatestStatus(context.Background(), "a-1")
	if err != nil {
		t.Fatal(err)
	}
	if got.AgentID != "a-1" || got.Version != "7.0.0" {
		t.Errorf("got %+v", got)
	}
}

func TestSuricataRepo_GetLatestStatus_NotFound(t *testing.T) {
	t.Parallel()
	r, mock := newSuricataRepoForTest(t)
	mock.ExpectQuery(`FROM suricata_status`).
		WithArgs("a-1").
		WillReturnError(sql.ErrNoRows)
	if _, err := r.GetLatestStatus(context.Background(), "a-1"); err == nil {
		t.Fatal("expected error")
	}
}

func TestSuricataRepo_GetLatestStatus_MissingAgentID(t *testing.T) {
	t.Parallel()
	r, _ := newSuricataRepoForTest(t)
	if _, err := r.GetLatestStatus(context.Background(), ""); err == nil {
		t.Fatal("expected validation error")
	}
}

func TestSuricataRepo_GetLatestStatus_DBError(t *testing.T) {
	t.Parallel()
	r, mock := newSuricataRepoForTest(t)
	mock.ExpectQuery(`FROM suricata_status`).WillReturnError(errors.New("boom"))
	if _, err := r.GetLatestStatus(context.Background(), "a"); err == nil {
		t.Fatal("expected error")
	}
}

// ===== UpdateAlertAutoBan =====

func TestSuricataRepo_UpdateAlertAutoBan_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newSuricataRepoForTest(t)
	mock.ExpectExec(`UPDATE suricata_alerts\s+SET auto_ban_triggered = true`).
		WithArgs(42, "alert-1").
		WillReturnResult(sqlmock.NewResult(0, 1))
	if err := r.UpdateAlertAutoBan(context.Background(), "alert-1", 42); err != nil {
		t.Fatal(err)
	}
}

func TestSuricataRepo_UpdateAlertAutoBan_MissingID(t *testing.T) {
	t.Parallel()
	r, _ := newSuricataRepoForTest(t)
	if err := r.UpdateAlertAutoBan(context.Background(), "", 1); err == nil {
		t.Fatal("expected validation error")
	}
}

func TestSuricataRepo_UpdateAlertAutoBan_NotFound(t *testing.T) {
	t.Parallel()
	r, mock := newSuricataRepoForTest(t)
	mock.ExpectExec(`UPDATE suricata_alerts`).
		WillReturnResult(sqlmock.NewResult(0, 0))
	if err := r.UpdateAlertAutoBan(context.Background(), "alert-1", 42); err == nil {
		t.Fatal("expected error")
	}
}

func TestSuricataRepo_UpdateAlertAutoBan_DBError(t *testing.T) {
	t.Parallel()
	r, mock := newSuricataRepoForTest(t)
	mock.ExpectExec(`UPDATE suricata_alerts`).WillReturnError(errors.New("boom"))
	if err := r.UpdateAlertAutoBan(context.Background(), "alert-1", 42); err == nil {
		t.Fatal("expected error")
	}
}

// ===== GetConfig =====

var suricataConfigColumns = []string{
	"id", "agent_id", "interface", "home_net", "external_net", "mode",
	"threads", "ring_size", "use_mmap",
	"auto_ban_enabled", "auto_ban_critical", "auto_ban_high",
	"auto_ban_medium", "auto_ban_low",
	"ban_duration_critical", "ban_duration_high",
	"ban_duration_medium", "ban_duration_low",
	"auto_ban_categories", "threshold_count", "threshold_window",
	"respect_crowdsec_whitelist",
	"enable_et_open", "enable_et_pro", "enable_custom_rules",
	"eve_log_path", "auto_update_enabled", "auto_update_frequency",
	"auto_update_hour", "auto_update_minute", "created_at", "updated_at",
	"auto_ban_excluded_categories",
}

func TestSuricataRepo_GetConfig_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newSuricataRepoForTest(t)
	now := time.Now().Truncate(time.Second)
	mock.ExpectQuery(`FROM suricata_config\s+WHERE agent_id = \$1`).
		WithArgs("a-1").
		WillReturnRows(sqlmock.NewRows(suricataConfigColumns).AddRow(
			1, "a-1", "eth0", "10.0.0.0/8", "any", "ids",
			4, 4096, true,
			true, true, true,
			false, false,
			3600, 1800,
			600, 300,
			"[]", 10, 60,
			true,
			true, false, false,
			"/var/log/suricata/eve.json", true, "1d", 3, 0, now, now,
			`["Misc activity"]`,
		))
	got, err := r.GetConfig(context.Background(), "a-1")
	if err != nil {
		t.Fatal(err)
	}
	if got.AgentID != "a-1" || got.Interface != "eth0" {
		t.Errorf("got %+v", got)
	}
	if got.AutoBanExcludedCategories != `["Misc activity"]` {
		t.Errorf("excluded categories not read back: %q", got.AutoBanExcludedCategories)
	}
}

func TestSuricataRepo_GetConfig_NotFound(t *testing.T) {
	t.Parallel()
	r, mock := newSuricataRepoForTest(t)
	mock.ExpectQuery(`FROM suricata_config`).WillReturnError(sql.ErrNoRows)
	if _, err := r.GetConfig(context.Background(), "a"); err == nil {
		t.Fatal("expected error")
	}
}

func TestSuricataRepo_GetConfig_MissingAgentID(t *testing.T) {
	t.Parallel()
	r, _ := newSuricataRepoForTest(t)
	if _, err := r.GetConfig(context.Background(), ""); err == nil {
		t.Fatal("expected validation error")
	}
}

func TestSuricataRepo_GetConfig_DBError(t *testing.T) {
	t.Parallel()
	r, mock := newSuricataRepoForTest(t)
	mock.ExpectQuery(`FROM suricata_config`).WillReturnError(errors.New("boom"))
	if _, err := r.GetConfig(context.Background(), "a"); err == nil {
		t.Fatal("expected error")
	}
}

// ===== UpsertConfig =====

func TestSuricataRepo_UpsertConfig_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newSuricataRepoForTest(t)
	mock.ExpectExec(`INSERT INTO suricata_config`).
		WillReturnResult(sqlmock.NewResult(1, 1))
	c := &SuricataConfig{
		AgentID:           "a-1",
		Interface:         "eth0",
		AutoBanCategories: `["malware","intrusion"]`,
	}
	if err := r.UpsertConfig(context.Background(), c); err != nil {
		t.Fatal(err)
	}
}

func TestSuricataRepo_UpsertConfig_MissingAgentID(t *testing.T) {
	t.Parallel()
	r, _ := newSuricataRepoForTest(t)
	if err := r.UpsertConfig(context.Background(), &SuricataConfig{Interface: "eth0"}); err == nil {
		t.Fatal("expected validation error")
	}
}

func TestSuricataRepo_UpsertConfig_MissingInterface(t *testing.T) {
	t.Parallel()
	r, _ := newSuricataRepoForTest(t)
	if err := r.UpsertConfig(context.Background(), &SuricataConfig{AgentID: "a"}); err == nil {
		t.Fatal("expected validation error")
	}
}

func TestSuricataRepo_UpsertConfig_BadJSON(t *testing.T) {
	t.Parallel()
	r, _ := newSuricataRepoForTest(t)
	c := &SuricataConfig{AgentID: "a", Interface: "eth0", AutoBanCategories: `!!not json!!`}
	if err := r.UpsertConfig(context.Background(), c); err == nil {
		t.Fatal("expected JSON validation error")
	}
}

func TestSuricataRepo_UpsertConfig_DBError(t *testing.T) {
	t.Parallel()
	r, mock := newSuricataRepoForTest(t)
	mock.ExpectExec(`INSERT INTO suricata_config`).WillReturnError(errors.New("boom"))
	c := &SuricataConfig{AgentID: "a", Interface: "eth0"}
	if err := r.UpsertConfig(context.Background(), c); err == nil {
		t.Fatal("expected error")
	}
}

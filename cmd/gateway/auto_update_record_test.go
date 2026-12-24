package main

import (
	"context"
	"database/sql/driver"
	"encoding/json"
	"testing"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
)

type savedAutoUpdateConfig struct{ got *AutoUpdateConfig }

func (s savedAutoUpdateConfig) Match(v driver.Value) bool {
	text, ok := v.(string)
	return ok && json.Unmarshal([]byte(text), s.got) == nil
}

// Settings changed while a rollout ran must survive its end.
func TestRecordRollout_KeepsChangedSettings(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	stored := `{"enabled":false,"canary_agent_id":"site-b","canary_timeout_seconds":90,"stagger_seconds":5,` +
		`"interval_seconds":300,"last_rollout_version":"1","last_rollout_succeeded":4,"last_skipped_agent_ids":["x"]}`
	expectLoad := func() {
		mock.ExpectQuery(`system_config`).WithArgs(autoUpdateConfigKey).
			WillReturnRows(sqlmock.NewRows([]string{"value"}).AddRow(stored))
	}

	saved := &AutoUpdateConfig{}
	expectLoad()
	mock.ExpectExec(`system_config`).WithArgs(autoUpdateConfigKey, savedAutoUpdateConfig{saved}).
		WillReturnResult(sqlmock.NewResult(0, 1))
	if err := recordRollout(context.Background(), db, "2", 3, 1, nil, false); err != nil {
		t.Fatal(err)
	}
	if saved.Enabled || saved.CanaryAgentID != "site-b" || saved.StaggerSeconds != 5 {
		t.Errorf("settings overwritten: %+v", saved)
	}
	if saved.LastRolloutVersion != "2" || saved.LastRolloutSucceeded != 3 || saved.LastRolloutFailed != 1 || saved.LastRolloutAt == nil {
		t.Errorf("outcome missing: %+v", saved)
	}

	// Nothing to push and nothing new to say: no write at all.
	expectLoad()
	if err := recordRollout(context.Background(), db, "2", 0, 0, []string{"x"}, false); err != nil {
		t.Fatal(err)
	}
	// Only the skipped sites changed: the last real outcome stays.
	*saved = AutoUpdateConfig{}
	expectLoad()
	mock.ExpectExec(`system_config`).WithArgs(autoUpdateConfigKey, savedAutoUpdateConfig{saved}).
		WillReturnResult(sqlmock.NewResult(0, 1))
	if err := recordRollout(context.Background(), db, "2", 0, 0, []string{"x", "y"}, false); err != nil {
		t.Fatal(err)
	}
	if saved.LastRolloutSucceeded != 4 || saved.LastRolloutVersion != "1" || saved.LastRolloutSkipped != 2 {
		t.Errorf("last outcome lost: %+v", saved)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Error(err)
	}
}

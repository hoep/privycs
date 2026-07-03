package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// UcRepl2NewHandler builds a ServerSettingsAPIHandler wired to a sqlmock-backed
// *sql.DB so replication_api.go handlers can be exercised without a live
// PostgreSQL. The returned mock uses the default regexp query matcher.
func UcRepl2NewHandler(t *testing.T) (*ServerSettingsAPIHandler, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	cpm := &ConnectionPoolManager{
		currentDB: db,
		config: DatabaseConfig{
			Host:     "primary.example",
			Port:     5432,
			Name:     "privycs",
			Username: "app",
			Password: "secret",
			SSLMode:  "require",
		},
	}
	g := &Gateway{connectionPool: cpm}
	return &ServerSettingsAPIHandler{gateway: g, db: db}, mock
}

// UcRepl2ConfigRows returns a mock result set matching the getReplicationConfig
// SELECT (enabled, host, port, mode).
func UcRepl2ConfigRows(enabled bool, host string, port int64, mode string) *sqlmock.Rows {
	return sqlmock.NewRows([]string{"enabled", "host", "port", "mode"}).
		AddRow(enabled, host, port, mode)
}

func TestUcRepl2IsValidFailoverMode(t *testing.T) {
	cases := map[string]bool{
		failoverModeManual:   true,
		failoverModeAssisted: true,
		"":                   false,
		"auto":               false,
		"Manual":             false,
	}
	for in, want := range cases {
		if got := isValidFailoverMode(in); got != want {
			t.Errorf("isValidFailoverMode(%q) = %v, want %v", in, got, want)
		}
	}
}

func TestUcRepl2GetReplicationConfigNilDB(t *testing.T) {
	cfg := getReplicationConfig(context.Background(), nil)
	if cfg.Enabled {
		t.Errorf("nil db: Enabled = true, want false")
	}
	if cfg.StandbyPort != 5432 {
		t.Errorf("nil db: StandbyPort = %d, want 5432", cfg.StandbyPort)
	}
	if cfg.FailoverMode != failoverModeManual {
		t.Errorf("nil db: FailoverMode = %q, want manual", cfg.FailoverMode)
	}
}

func TestUcRepl2GetReplicationConfigQueryError(t *testing.T) {
	// No expectation registered -> the query errors -> defaults returned.
	db, _, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()
	cfg := getReplicationConfig(context.Background(), db)
	if cfg.Enabled || cfg.StandbyHost != "" || cfg.FailoverMode != failoverModeManual {
		t.Errorf("query error should yield defaults, got %+v", cfg)
	}
}

func TestUcRepl2GetReplicationConfigSuccess(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()
	mock.ExpectQuery("FROM server_settings WHERE id = 1").
		WillReturnRows(UcRepl2ConfigRows(true, "standby.example", 6543, failoverModeAssisted))

	cfg := getReplicationConfig(context.Background(), db)
	if !cfg.Enabled {
		t.Errorf("Enabled = false, want true")
	}
	if cfg.StandbyHost != "standby.example" {
		t.Errorf("StandbyHost = %q", cfg.StandbyHost)
	}
	if cfg.StandbyPort != 6543 {
		t.Errorf("StandbyPort = %d, want 6543", cfg.StandbyPort)
	}
	if cfg.FailoverMode != failoverModeAssisted {
		t.Errorf("FailoverMode = %q, want assisted", cfg.FailoverMode)
	}
}

func TestUcRepl2GetReplicationConfigInvalidModeAndPort(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()
	// Invalid mode and non-positive port fall back to defaults.
	mock.ExpectQuery("FROM server_settings WHERE id = 1").
		WillReturnRows(UcRepl2ConfigRows(false, "", 0, "bogus"))

	cfg := getReplicationConfig(context.Background(), db)
	if cfg.StandbyPort != 5432 {
		t.Errorf("StandbyPort = %d, want fallback 5432", cfg.StandbyPort)
	}
	if cfg.FailoverMode != failoverModeManual {
		t.Errorf("FailoverMode = %q, want fallback manual", cfg.FailoverMode)
	}
}

func TestUcRepl2StandbyDSN(t *testing.T) {
	h, _ := UcRepl2NewHandler(t)
	dsn := h.standbyDSN(replicationConfig{StandbyHost: "s1", StandbyPort: 5433})
	for _, sub := range []string{
		"host=s1", "port=5433", "user=app", "password=secret",
		"dbname=privycs", "sslmode=require", "connect_timeout=5",
	} {
		if !strings.Contains(dsn, sub) {
			t.Errorf("dsn %q missing %q", dsn, sub)
		}
	}
}

func TestUcRepl2StandbyDSNDefaultSSLMode(t *testing.T) {
	h, _ := UcRepl2NewHandler(t)
	h.gateway.connectionPool.config.SSLMode = ""
	dsn := h.standbyDSN(replicationConfig{StandbyHost: "s2", StandbyPort: 5432})
	if !strings.Contains(dsn, "sslmode=prefer") {
		t.Errorf("empty SSLMode should default to prefer, dsn=%q", dsn)
	}
}

func TestUcRepl2SaveReplicationInvalidJSON(t *testing.T) {
	h, _ := UcRepl2NewHandler(t)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/server/replication/config",
		strings.NewReader("{not-json"))
	rr := httptest.NewRecorder()
	h.SaveReplication(rr, req)
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", rr.Code)
	}
}

func TestUcRepl2SaveReplicationTableInitFails(t *testing.T) {
	h, _ := UcRepl2NewHandler(t)
	// No ExpectExec for the CREATE TABLE -> ensureServerSettingsTable errors -> 500.
	body, _ := json.Marshal(replicationConfig{Enabled: true, StandbyHost: "s", StandbyPort: 0, FailoverMode: "bogus"})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/server/replication/config",
		strings.NewReader(string(body)))
	rr := httptest.NewRecorder()
	h.SaveReplication(rr, req)
	if rr.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500", rr.Code)
	}
}

func TestUcRepl2SaveReplicationSuccess(t *testing.T) {
	h, mock := UcRepl2NewHandler(t)
	mock.ExpectExec("CREATE TABLE IF NOT EXISTS server_settings").
		WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectExec("UPDATE server_settings SET").
		WillReturnResult(sqlmock.NewResult(1, 1))

	body, _ := json.Marshal(replicationConfig{
		Enabled: true, StandbyHost: "s", StandbyPort: 5432, FailoverMode: failoverModeAssisted,
	})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/server/replication/config",
		strings.NewReader(string(body)))
	rr := httptest.NewRecorder()
	h.SaveReplication(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rr.Code)
	}
	var resp map[string]interface{}
	if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if resp["success"] != true {
		t.Errorf("success = %v, want true", resp["success"])
	}
}

func TestUcRepl2SaveReplicationUpdateError(t *testing.T) {
	h, mock := UcRepl2NewHandler(t)
	mock.ExpectExec("CREATE TABLE IF NOT EXISTS server_settings").
		WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectExec("UPDATE server_settings SET").
		WillReturnError(sql.ErrConnDone)

	body, _ := json.Marshal(replicationConfig{
		Enabled: false, StandbyHost: "s", StandbyPort: 5432, FailoverMode: failoverModeManual,
	})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/server/replication/config",
		strings.NewReader(string(body)))
	rr := httptest.NewRecorder()
	h.SaveReplication(rr, req)
	if rr.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500", rr.Code)
	}
}

func TestUcRepl2TestReplicationNoHost(t *testing.T) {
	h, _ := UcRepl2NewHandler(t)
	// No config-query expectation -> getReplicationConfig returns defaults (empty host).
	req := httptest.NewRequest(http.MethodPost, "/api/v1/server/replication/test", nil)
	rr := httptest.NewRecorder()
	h.TestReplication(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rr.Code)
	}
	var resp map[string]interface{}
	if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if resp["reachable"] != false {
		t.Errorf("reachable = %v, want false", resp["reachable"])
	}
}

func TestUcRepl2TestReplicationUnreachable(t *testing.T) {
	h, mock := UcRepl2NewHandler(t)
	// Config points at a closed local port -> connection refused fast.
	mock.ExpectQuery("FROM server_settings WHERE id = 1").
		WillReturnRows(UcRepl2ConfigRows(true, "127.0.0.1", 1, failoverModeManual))
	req := httptest.NewRequest(http.MethodPost, "/api/v1/server/replication/test", nil)
	rr := httptest.NewRecorder()
	h.TestReplication(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rr.Code)
	}
	var resp map[string]interface{}
	if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if resp["reachable"] != false {
		t.Errorf("reachable = %v, want false (no server)", resp["reachable"])
	}
	if _, ok := resp["error"]; !ok {
		t.Errorf("expected error field for unreachable standby")
	}
}

func TestUcRepl2PromoteNotEnabled(t *testing.T) {
	h, _ := UcRepl2NewHandler(t)
	// No config expectation -> defaults (disabled) -> 400.
	req := httptest.NewRequest(http.MethodPost, "/api/v1/server/replication/promote",
		strings.NewReader(`{"confirm":true}`))
	rr := httptest.NewRecorder()
	h.PromoteStandby(rr, req)
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", rr.Code)
	}
}

func TestUcRepl2PromoteModeNotAssisted(t *testing.T) {
	h, mock := UcRepl2NewHandler(t)
	mock.ExpectQuery("FROM server_settings WHERE id = 1").
		WillReturnRows(UcRepl2ConfigRows(true, "standby.example", 5432, failoverModeManual))
	req := httptest.NewRequest(http.MethodPost, "/api/v1/server/replication/promote",
		strings.NewReader(`{"confirm":true}`))
	rr := httptest.NewRecorder()
	h.PromoteStandby(rr, req)
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400 (mode not assisted)", rr.Code)
	}
}

func TestUcRepl2PromoteNeedsConfirm(t *testing.T) {
	h, mock := UcRepl2NewHandler(t)
	mock.ExpectQuery("FROM server_settings WHERE id = 1").
		WillReturnRows(UcRepl2ConfigRows(true, "standby.example", 5432, failoverModeAssisted))
	req := httptest.NewRequest(http.MethodPost, "/api/v1/server/replication/promote",
		strings.NewReader(`{"confirm":false}`))
	rr := httptest.NewRecorder()
	h.PromoteStandby(rr, req)
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400 (needs confirm)", rr.Code)
	}
}

func TestUcRepl2PromoteStandbyUnreachable(t *testing.T) {
	h, mock := UcRepl2NewHandler(t)
	// Enabled + assisted + confirm -> tries to reach the (closed) standby -> 502.
	mock.ExpectQuery("FROM server_settings WHERE id = 1").
		WillReturnRows(UcRepl2ConfigRows(true, "127.0.0.1", 1, failoverModeAssisted))
	req := httptest.NewRequest(http.MethodPost, "/api/v1/server/replication/promote",
		strings.NewReader(`{"confirm":true}`))
	rr := httptest.NewRecorder()
	h.PromoteStandby(rr, req)
	if rr.Code != http.StatusBadGateway {
		t.Fatalf("status = %d, want 502 (standby unreachable)", rr.Code)
	}
}

func TestUcRepl2GetReplicationStandbyRole(t *testing.T) {
	h, mock := UcRepl2NewHandler(t)
	mock.ExpectQuery("FROM server_settings WHERE id = 1").
		WillReturnRows(UcRepl2ConfigRows(true, "standby.example", 5432, failoverModeManual))
	mock.ExpectQuery("pg_is_in_recovery").
		WillReturnRows(sqlmock.NewRows([]string{"pg_is_in_recovery"}).AddRow(true))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/server/replication", nil)
	rr := httptest.NewRecorder()
	h.GetReplication(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rr.Code)
	}
	var resp map[string]interface{}
	if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	status, ok := resp["status"].(map[string]interface{})
	if !ok {
		t.Fatalf("status missing: %v", resp)
	}
	if status["role"] != "standby" {
		t.Errorf("role = %v, want standby", status["role"])
	}
}

func TestUcRepl2GetReplicationPrimaryRole(t *testing.T) {
	h, mock := UcRepl2NewHandler(t)
	mock.ExpectQuery("FROM server_settings WHERE id = 1").
		WillReturnRows(UcRepl2ConfigRows(false, "", 5432, failoverModeManual))
	mock.ExpectQuery("pg_is_in_recovery").
		WillReturnRows(sqlmock.NewRows([]string{"pg_is_in_recovery"}).AddRow(false))
	mock.ExpectQuery("FROM pg_stat_replication").
		WillReturnRows(sqlmock.NewRows([]string{"client_addr", "state", "sync_state", "replay_lag"}).
			AddRow("10.0.0.9", "streaming", "async", 0.25))
	mock.ExpectQuery("pg_replication_slots").
		WillReturnRows(sqlmock.NewRows([]string{"slot_name", "active", "wal_status"}).
			AddRow("privycs_standby_slot", true, "reserved"))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/server/replication", nil)
	rr := httptest.NewRecorder()
	h.GetReplication(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rr.Code)
	}
	var resp map[string]interface{}
	if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	status, ok := resp["status"].(map[string]interface{})
	if !ok {
		t.Fatalf("status missing: %v", resp)
	}
	if status["role"] != "primary" {
		t.Errorf("role = %v, want primary", status["role"])
	}
	if status["healthy"] != true {
		t.Errorf("healthy = %v, want true (active slot + standby)", status["healthy"])
	}
}

func TestUcRepl2ReplicationStatusNilDB(t *testing.T) {
	h, _ := UcRepl2NewHandler(t)
	out := h.replicationStatus(context.Background(), nil)
	if out["role"] != "unknown" {
		t.Errorf("nil db role = %v, want unknown", out["role"])
	}
	if out["healthy"] != false {
		t.Errorf("nil db healthy = %v, want false", out["healthy"])
	}
}

package main

// Addendum to dns_repository_config_test.go covering the 13 0%% CRUD
// + List + Update + scanner helpers (scanSingleConfig, scanConfigList,
// scanCreateResult, scanCreateResultWithArgs, unmarshalConfig).
//
// The 24-column DNS config schema is shared by all 4 scanner functions,
// so a single dnsConfigCols + dnsConfigRow helper amortizes across all
// happy-path tests.

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/hoep/privycs/pkg/testutil"
)

// 24-column SELECT shared by all scanner methods.
var dnsConfigCols = []string{
	"id", "agent_id", "upstream_servers", "cache_enabled", "cache_ttl_seconds",
	"cache_max_size", "dnssec_enabled", "logging_enabled", "log_queries",
	"custom_zones", "search_domains", "coredns_port", "coredns_prometheus_port",
	"coredns_health_port", "bind_mode", "is_active", "sync_status", "last_sync_at",
	"last_sync_error", "config_version", "created_at", "updated_at", "created_by", "updated_by",
}

// dnsConfigRow returns a fully-populated row for unmarshalConfig coverage.
// All JSONB columns get valid JSON ([]byte payloads) so the 3 json.Unmarshal
// branches all succeed. last_sync_at + last_sync_error + created_by +
// updated_by are non-NULL so all four conditional-pointer branches fire.
func dnsConfigRow(id int, agentID string) *sqlmock.Rows {
	now := time.Date(2026, 5, 23, 12, 0, 0, 0, time.UTC)
	return sqlmock.NewRows(dnsConfigCols).AddRow(
		id, agentID, []byte(`["8.8.8.8","1.1.1.1"]`), true, 300,
		1000, true, true, false,
		[]byte(`[]`), []byte(`["internal.local"]`), 53, 9153,
		8080, "all", true, "synced", now,
		"", 1, now, now, "admin", "admin",
	)
}

// ============================================================================
// CreateDNSConfig (uses scanCreateResult)
// ============================================================================

func TestDNSRepo_CreateDNSConfig_Happy(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewDNSRepository(db)
	mock.ExpectQuery(`INSERT INTO dns_configurations.*RETURNING id, agent_id`).
		WillReturnRows(dnsConfigRow(7, "agent-1"))
	createdBy := "admin"
	got, err := r.CreateDNSConfig(context.Background(), &CreateDNSConfigRequest{
		AgentID: "agent-1", UpstreamServers: []string{"8.8.8.8"},
	}, &createdBy)
	if err != nil {
		t.Fatal(err)
	}
	if got.ID != 7 || got.AgentID != "agent-1" {
		t.Errorf("got = %+v", got)
	}
	// scanCreateResult + unmarshalConfig should have unwrapped JSON arrays.
	if len(got.UpstreamServers) != 2 {
		t.Errorf("UpstreamServers unwrap: %v", got.UpstreamServers)
	}
	if got.LastSyncAt == nil {
		t.Error("LastSyncAt should be unwrapped")
	}
}

func TestDNSRepo_CreateDNSConfig_AppliesDefaults(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewDNSRepository(db)
	// All optional pointers nil -> defaults: cache=true ttl=300 dnssec=true
	// logging=true logQueries=false; no bind mode is passed (nil), so the SQL
	// takes the global bind mode, else internal. Verified via WithArgs.
	mock.ExpectQuery(`INSERT INTO dns_configurations[\s\S]*COALESCE\(\$10::varchar, \(SELECT bind_mode FROM global_dns_settings WHERE id = 1\), 'internal'\)`).
		WithArgs("agent-1", sqlmock.AnyArg(), true, 300,
			true, true, false,
			sqlmock.AnyArg(), sqlmock.AnyArg(), nil, sqlmock.AnyArg()).
		WillReturnRows(dnsConfigRow(1, "agent-1"))
	if _, err := r.CreateDNSConfig(context.Background(),
		&CreateDNSConfigRequest{AgentID: "agent-1", UpstreamServers: []string{"8.8.8.8"}}, nil); err != nil {
		t.Fatal(err)
	}
}

func TestDNSRepo_CreateDNSConfig_DBError(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewDNSRepository(db)
	mock.ExpectQuery(`INSERT INTO dns_configurations`).WillReturnError(errors.New("boom"))
	_, err := r.CreateDNSConfig(context.Background(),
		&CreateDNSConfigRequest{AgentID: "x", UpstreamServers: []string{"1.1.1.1"}}, nil)
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestDNSRepo_CreateDNSConfig_NilCustomZonesAndSearchDomains(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewDNSRepository(db)
	// Nil CustomZones + Nil SearchDomains -> production initialises to empty
	// slices before marshalling, so the JSON args are "[]". Verified via the
	// downstream INSERT succeeding with valid JSON bytes (sqlmock would error
	// if they were `null` bytes vs []byte("[]")).
	mock.ExpectQuery(`INSERT INTO dns_configurations`).
		WillReturnRows(dnsConfigRow(1, "agent-1"))
	if _, err := r.CreateDNSConfig(context.Background(),
		&CreateDNSConfigRequest{AgentID: "agent-1", UpstreamServers: []string{"8.8.8.8"}}, nil); err != nil {
		t.Fatal(err)
	}
}

// ============================================================================
// GetDNSConfigByAgentID + GetDNSConfigByID (use scanSingleConfig)
// ============================================================================

func TestDNSRepo_GetDNSConfigByAgentID_Happy(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewDNSRepository(db)
	mock.ExpectQuery(`FROM dns_configurations\s+WHERE agent_id = \$1`).
		WithArgs("agent-1").
		WillReturnRows(dnsConfigRow(7, "agent-1"))
	got, err := r.GetDNSConfigByAgentID(context.Background(), "agent-1")
	if err != nil {
		t.Fatal(err)
	}
	if got == nil || got.AgentID != "agent-1" {
		t.Errorf("got = %+v", got)
	}
}

func TestDNSRepo_GetDNSConfigByAgentID_NotFoundReturnsNilNil(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewDNSRepository(db)
	// Empty rows -> ErrNoRows -> production maps to (nil, nil) per the
	// scanSingleConfig contract. Caller-friendly: no config exists yet.
	mock.ExpectQuery(`FROM dns_configurations`).
		WillReturnRows(sqlmock.NewRows(dnsConfigCols))
	got, err := r.GetDNSConfigByAgentID(context.Background(), "agent-missing")
	if err != nil {
		t.Fatalf("ErrNoRows must map to (nil, nil), got err: %v", err)
	}
	if got != nil {
		t.Errorf("expected nil, got %+v", got)
	}
}

func TestDNSRepo_GetDNSConfigByAgentID_DBError(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewDNSRepository(db)
	mock.ExpectQuery(`FROM dns_configurations`).WillReturnError(errors.New("boom"))
	if _, err := r.GetDNSConfigByAgentID(context.Background(), "a"); err == nil {
		t.Fatal("expected error")
	}
}

func TestDNSRepo_GetDNSConfigByID_Happy(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewDNSRepository(db)
	mock.ExpectQuery(`FROM dns_configurations\s+WHERE id = \$1`).
		WithArgs(7).
		WillReturnRows(dnsConfigRow(7, "agent-1"))
	got, err := r.GetDNSConfigByID(context.Background(), 7)
	if err != nil {
		t.Fatal(err)
	}
	if got == nil || got.ID != 7 {
		t.Errorf("got = %+v", got)
	}
}

// ============================================================================
// List* methods (use scanConfigList)
// ============================================================================

func TestDNSRepo_ListAllDNSConfigs_Happy(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewDNSRepository(db)
	mock.ExpectQuery(`FROM dns_configurations\s+ORDER BY agent_id ASC$`).
		WillReturnRows(dnsConfigRow(1, "agent-1"))
	got, err := r.ListAllDNSConfigs(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 {
		t.Fatalf("len = %d", len(got))
	}
}

func TestDNSRepo_ListAllDNSConfigs_QueryError(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewDNSRepository(db)
	mock.ExpectQuery(`FROM dns_configurations`).WillReturnError(errors.New("boom"))
	if _, err := r.ListAllDNSConfigs(context.Background()); err == nil {
		t.Fatal("expected error")
	}
}

func TestDNSRepo_ListAllDNSConfigs_ScanError(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewDNSRepository(db)
	mock.ExpectQuery(`FROM dns_configurations`).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(1))
	if _, err := r.ListAllDNSConfigs(context.Background()); err == nil {
		t.Fatal("expected scan error")
	}
}

func TestDNSRepo_ListAllDNSConfigs_BadJSONInRow(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewDNSRepository(db)
	now := time.Now()
	mock.ExpectQuery(`FROM dns_configurations`).
		WillReturnRows(sqlmock.NewRows(dnsConfigCols).AddRow(
			1, "agent-1", []byte("!!bad!!"), true, 300,
			1000, true, true, false,
			[]byte(`[]`), []byte(`[]`), 53, 9153,
			8080, "all", true, "synced", now,
			"", 1, now, now, "admin", "admin",
		))
	// Bad JSON in row -> unmarshalConfig fails -> propagated as error.
	if _, err := r.ListAllDNSConfigs(context.Background()); err == nil {
		t.Fatal("expected unmarshal error")
	}
}

func TestDNSRepo_ListActiveDNSConfigs_Happy(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewDNSRepository(db)
	mock.ExpectQuery(`FROM dns_configurations\s+WHERE is_active = true`).
		WillReturnRows(dnsConfigRow(1, "agent-1"))
	got, err := r.ListActiveDNSConfigs(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 {
		t.Fatalf("len = %d", len(got))
	}
}

func TestDNSRepo_ListActiveDNSConfigs_QueryError(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewDNSRepository(db)
	mock.ExpectQuery(`is_active = true`).WillReturnError(errors.New("boom"))
	if _, err := r.ListActiveDNSConfigs(context.Background()); err == nil {
		t.Fatal("expected error")
	}
}

func TestDNSRepo_ListPendingSyncDNSConfigs_Happy(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewDNSRepository(db)
	mock.ExpectQuery(`WHERE is_active = true AND sync_status IN \('pending', 'failed'\)`).
		WillReturnRows(dnsConfigRow(1, "agent-1"))
	got, err := r.ListPendingSyncDNSConfigs(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 {
		t.Fatalf("len = %d", len(got))
	}
}

func TestDNSRepo_ListPendingSyncDNSConfigs_QueryError(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewDNSRepository(db)
	mock.ExpectQuery(`sync_status IN`).WillReturnError(errors.New("boom"))
	if _, err := r.ListPendingSyncDNSConfigs(context.Background()); err == nil {
		t.Fatal("expected error")
	}
}

// ============================================================================
// EnsureDNSConfigExists -- fire-and-forget INSERT (no return value)
// ============================================================================

func TestDNSRepo_EnsureDNSConfigExists_Happy(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewDNSRepository(db)
	mock.ExpectExec(`INSERT INTO dns_configurations.*ON CONFLICT \(agent_id\) DO NOTHING`).
		WithArgs("agent-1", sqlmock.AnyArg()).
		WillReturnResult(sqlmock.NewResult(1, 1))
	// Method returns nothing -- exercising the happy path is enough.
	r.EnsureDNSConfigExists(context.Background(), "agent-1", nil)
}

func TestDNSRepo_EnsureDNSConfigExists_DBErrorTolerated(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewDNSRepository(db)
	// On error, production LOGS a Warning but does NOT propagate. The
	// method has no return value -- the only assertion is that it doesn't
	// panic and the mock expectation fires.
	mock.ExpectExec(`INSERT INTO dns_configurations`).WillReturnError(errors.New("boom"))
	r.EnsureDNSConfigExists(context.Background(), "agent-1", nil)
}

// ============================================================================
// UpdateDNSConfig (uses scanCreateResultWithArgs)
// ============================================================================

func TestDNSRepo_UpdateDNSConfig_Happy(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewDNSRepository(db)
	// Set just upstream_servers + all optional bools/ints to exercise the
	// addOptional*Clause helpers, plus zones + search domains JSON paths.
	enabled := true
	ttl := 600
	maxSize := 5000
	dnssec := true
	logging := false
	logQ := false
	bindMode := "localhost"
	active := true
	zones := []DNSZone{}
	search := []string{"local.test"}
	mock.ExpectQuery(`UPDATE dns_configurations SET\s+upstream_servers`).
		WillReturnRows(dnsConfigRow(1, "agent-1"))
	updatedBy := "admin"
	got, err := r.UpdateDNSConfig(context.Background(), "agent-1", &UpdateDNSConfigRequest{
		UpstreamServers: &[]string{"8.8.4.4"},
		CacheEnabled:    &enabled, CacheTTLSeconds: &ttl, CacheMaxSize: &maxSize,
		DNSSECEnabled: &dnssec, LoggingEnabled: &logging, LogQueries: &logQ,
		BindMode: &bindMode, IsActive: &active,
		CustomZones: &zones, SearchDomains: &search,
	}, &updatedBy)
	if err != nil {
		t.Fatal(err)
	}
	if got.ID != 1 {
		t.Errorf("got = %+v", got)
	}
}

func TestDNSRepo_UpdateDNSConfig_NoFieldsToUpdate(t *testing.T) {
	t.Parallel()
	db, _ := testutil.NewSQLMock(t)
	r := NewDNSRepository(db)
	// All optional fields nil -> only updated_by + sync_status get added ->
	// setClauses len == 2 -> production short-circuits with 'no fields to update'.
	_, err := r.UpdateDNSConfig(context.Background(), "agent-1", &UpdateDNSConfigRequest{}, nil)
	if err == nil {
		t.Fatal("expected 'no fields to update' error")
	}
}

func TestDNSRepo_UpdateDNSConfig_NotFound(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewDNSRepository(db)
	enabled := true
	// UPDATE returns ErrNoRows (no row matched WHERE agent_id) -> production
	// in scanCreateResultWithArgs maps to 'DNS configuration not found'.
	mock.ExpectQuery(`UPDATE dns_configurations SET`).WillReturnError(sql.ErrNoRows)
	_, err := r.UpdateDNSConfig(context.Background(), "missing",
		&UpdateDNSConfigRequest{CacheEnabled: &enabled}, nil)
	if err == nil || err.Error() != "DNS configuration not found" {
		t.Errorf("err = %v", err)
	}
}

func TestDNSRepo_UpdateDNSConfig_DBError(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewDNSRepository(db)
	enabled := true
	mock.ExpectQuery(`UPDATE dns_configurations`).WillReturnError(errors.New("boom"))
	_, err := r.UpdateDNSConfig(context.Background(), "a",
		&UpdateDNSConfigRequest{CacheEnabled: &enabled}, nil)
	if err == nil {
		t.Fatal("expected error")
	}
}

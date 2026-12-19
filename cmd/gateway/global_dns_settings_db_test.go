package main

// Coverage tests for global_dns_settings_db.go (Phase F-120).
//
// Covers:
//   GetGlobalDNSSettings    -- defaults path + happy SELECT path
//   UpdateGlobalDNSSettings -- every validation branch + happy upsert
//
// These functions are the singleton DB layer for system-wide DNS.
// The validation gate is what protects the cluster from a busted
// CoreDNS config rollout, so the contract pins are dense here.

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/hoep/privycs/pkg/testutil"
)

// ============================================================================
// GetGlobalDNSSettings
// ============================================================================

// CONTRACT PIN: when the singleton row is missing, the function MUST
// return a populated defaults struct, never an error. This is the
// fresh-install path -- gateway code calls this on first boot before
// any admin has touched the DNS settings page.
func TestGetGlobalDNSSettings_ReturnsDefaultsOnEmptyTable(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectQuery("SELECT id, domain_suffix").
		WillReturnError(sql.ErrNoRows)

	got, err := GetGlobalDNSSettings(context.Background(), db)
	if err != nil {
		t.Fatalf("expected nil err on empty table, got %v", err)
	}
	if got == nil {
		t.Fatal("defaults struct must not be nil")
	}
	if got.DomainSuffix != "privycs.internal" {
		t.Errorf("default suffix: got %q want privycs.internal", got.DomainSuffix)
	}
	if got.CoreDNSPort != 5353 {
		t.Errorf("default port: got %d want 5353", got.CoreDNSPort)
	}
	if got.BindMode != "internal" {
		t.Errorf("default bind: got %q want internal", got.BindMode)
	}
	if !got.UpstreamForwardEnabled {
		t.Error("UpstreamForwardEnabled should default to true")
	}
}

// CONTRACT PIN: a happy SELECT with valid JSONB columns deserializes
// into the right Go shape. Includes the backward-compat invariant
// that DomainSuffix == DomainSuffixes[0].
func TestGetGlobalDNSSettings_HappyDeserialization(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	rows := sqlmock.NewRows([]string{
		"id", "domain_suffix", "domain_suffixes", "internal_dns_records",
		"coredns_port", "bind_mode", "upstream_forward_enabled",
		"upstream_forward_servers", "created_at", "updated_at",
	}).AddRow(
		1, "primary.vpn",
		[]byte(`["primary.vpn","secondary.vpn"]`),
		[]byte(`[{"hostname":"router","ip":"10.0.0.1","type":"A","domain":"primary.vpn"}]`),
		5353, "veth", true,
		[]byte(`["1.1.1.1","9.9.9.9"]`),
		time.Now(), time.Now(),
	)
	mock.ExpectQuery("SELECT id, domain_suffix").WillReturnRows(rows)

	got, err := GetGlobalDNSSettings(context.Background(), db)
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	// Backward-compat invariant: DomainSuffix == DomainSuffixes[0].
	if got.DomainSuffix != "primary.vpn" {
		t.Errorf("DomainSuffix not synced to first suffix: got %q", got.DomainSuffix)
	}
	if len(got.DomainSuffixes) != 2 {
		t.Fatalf("want 2 suffixes, got %d", len(got.DomainSuffixes))
	}
	if len(got.InternalDNSRecords) != 1 || got.InternalDNSRecords[0].Hostname != "router" {
		t.Errorf("DNS record not parsed: %+v", got.InternalDNSRecords)
	}
	if len(got.UpstreamForwardServers) != 2 {
		t.Errorf("forwarders not parsed: %v", got.UpstreamForwardServers)
	}
}

// CONTRACT PIN: malformed JSONB in internal_dns_records must NOT
// crash the function. It falls back to an empty slice and logs a
// warning. The DNS settings page must remain reachable even when a
// bad migration left garbage in the JSONB column.
func TestGetGlobalDNSSettings_MalformedJSONBFallsBackToEmpty(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	rows := sqlmock.NewRows([]string{
		"id", "domain_suffix", "domain_suffixes", "internal_dns_records",
		"coredns_port", "bind_mode", "upstream_forward_enabled",
		"upstream_forward_servers", "created_at", "updated_at",
	}).AddRow(
		1, "x.vpn",
		[]byte(`not-valid-json`),
		[]byte(`also-broken`),
		53, "internal", true,
		[]byte(`{"not":"an array"}`),
		time.Now(), time.Now(),
	)
	mock.ExpectQuery("SELECT id, domain_suffix").WillReturnRows(rows)

	got, err := GetGlobalDNSSettings(context.Background(), db)
	if err != nil {
		t.Fatalf("malformed JSONB must not fail the read: %v", err)
	}
	if len(got.InternalDNSRecords) != 0 {
		t.Errorf("malformed records JSON must yield empty slice, got %v", got.InternalDNSRecords)
	}
	if len(got.UpstreamForwardServers) != 0 {
		t.Errorf("malformed forwarders JSON must yield empty slice, got %v", got.UpstreamForwardServers)
	}
	// Domain suffix fallback: when DomainSuffixes failed to parse,
	// it should fall back to the single DomainSuffix value.
	if len(got.DomainSuffixes) != 1 || got.DomainSuffixes[0] != "x.vpn" {
		t.Errorf("suffix fallback failed: %v", got.DomainSuffixes)
	}
}

// CONTRACT PIN: a DB-level error (not "no rows") propagates wrapped.
// We don't want callers to silently treat an outage as "fresh install
// defaults" -- that would mask DB-level problems.
func TestGetGlobalDNSSettings_DBErrorPropagates(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectQuery("SELECT id, domain_suffix").
		WillReturnError(errors.New("connection refused"))

	_, err := GetGlobalDNSSettings(context.Background(), db)
	if err == nil {
		t.Fatal("expected error from DB outage")
	}
	if !strings.Contains(err.Error(), "failed to get global DNS settings") {
		t.Errorf("error must be wrapped: %v", err)
	}
}

// ============================================================================
// UpdateGlobalDNSSettings -- validation gate
// ============================================================================

// REGRESSION GUARD: zero suffixes is a deploy-killer (CoreDNS won't
// serve anything). The validation MUST reject before the DB write.
func TestUpdateGlobalDNSSettings_RejectsEmptySuffixes(t *testing.T) {
	t.Parallel()
	settings := &GlobalDNSSettings{
		DomainSuffixes: nil,
		DomainSuffix:   "",
		CoreDNSPort:    5353,
		BindMode:       "internal",
	}
	err := UpdateGlobalDNSSettings(context.Background(), nil, settings)
	if err == nil || !strings.Contains(err.Error(), "at least one domain suffix") {
		t.Errorf("expected suffix-required error, got %v", err)
	}
}

// CONTRACT PIN: when DomainSuffixes is empty but DomainSuffix is
// set, the function MUST normalize (use DomainSuffix as the sole
// suffix). This is the legacy single-suffix call site path.
func TestUpdateGlobalDNSSettings_NormalizesLegacySingleSuffix(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectQuery("SELECT agent_id FROM dns_configurations").WillReturnError(sql.ErrNoRows)
	mock.ExpectExec("INSERT INTO global_dns_settings").
		WillReturnResult(sqlmock.NewResult(1, 1))

	settings := &GlobalDNSSettings{
		DomainSuffixes: nil,
		DomainSuffix:   "legacy.vpn",
		CoreDNSPort:    5353,
		BindMode:       "internal",
	}
	if err := UpdateGlobalDNSSettings(context.Background(), db, settings); err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if len(settings.DomainSuffixes) != 1 || settings.DomainSuffixes[0] != "legacy.vpn" {
		t.Errorf("DomainSuffixes was not normalized: %v", settings.DomainSuffixes)
	}
}

func TestUpdateGlobalDNSSettings_RejectsInvalidPort(t *testing.T) {
	t.Parallel()
	cases := []int{0, -1, 65536, 99999}
	for _, port := range cases {
		settings := &GlobalDNSSettings{
			DomainSuffixes: []string{"x.vpn"},
			CoreDNSPort:    port,
			BindMode:       "internal",
		}
		err := UpdateGlobalDNSSettings(context.Background(), nil, settings)
		if err == nil || !strings.Contains(err.Error(), "coredns_port must be between") {
			t.Errorf("port %d: expected range error, got %v", port, err)
		}
	}
}

func TestUpdateGlobalDNSSettings_RejectsInvalidBindMode(t *testing.T) {
	t.Parallel()
	settings := &GlobalDNSSettings{
		DomainSuffixes: []string{"x.vpn"},
		CoreDNSPort:    5353,
		BindMode:       "wildcard", // not a valid mode
	}
	err := UpdateGlobalDNSSettings(context.Background(), nil, settings)
	if err == nil || !strings.Contains(err.Error(), "invalid bind_mode") {
		t.Errorf("expected bind_mode error, got %v", err)
	}
}

func TestUpdateGlobalDNSSettings_RejectsRecordValidation(t *testing.T) {
	t.Parallel()
	base := func() *GlobalDNSSettings {
		return &GlobalDNSSettings{
			DomainSuffixes: []string{"primary.vpn"},
			CoreDNSPort:    5353,
			BindMode:       "internal",
		}
	}
	cases := []struct {
		name    string
		records []InternalDNSRecord
		wantSub string
	}{
		{
			"empty hostname",
			[]InternalDNSRecord{{IP: "10.0.0.1", Type: "A"}},
			"hostname cannot be empty",
		},
		{
			"empty ip",
			[]InternalDNSRecord{{Hostname: "router", Type: "A"}},
			"ip cannot be empty",
		},
		{
			"bad type",
			[]InternalDNSRecord{{Hostname: "router", IP: "10.0.0.1", Type: "CNAME"}},
			"type must be A or AAAA",
		},
		{
			"domain not configured",
			[]InternalDNSRecord{{Hostname: "router", IP: "10.0.0.1", Type: "A", Domain: "rogue.vpn"}},
			"is not a configured domain suffix",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := base()
			s.InternalDNSRecords = c.records
			err := UpdateGlobalDNSSettings(context.Background(), nil, s)
			if err == nil || !strings.Contains(err.Error(), c.wantSub) {
				t.Errorf("expected substring %q in error, got %v", c.wantSub, err)
			}
		})
	}
}

// CONTRACT PIN: when record.Domain is empty, the function defaults
// it to the primary suffix instead of rejecting. This is the
// backward-compat path: older records didn't carry a domain field.
func TestUpdateGlobalDNSSettings_RecordEmptyDomainDefaultsToPrimary(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectQuery("SELECT agent_id FROM dns_configurations").WillReturnError(sql.ErrNoRows)
	mock.ExpectExec("INSERT INTO global_dns_settings").
		WillReturnResult(sqlmock.NewResult(1, 1))

	settings := &GlobalDNSSettings{
		DomainSuffixes:     []string{"primary.vpn", "secondary.vpn"},
		CoreDNSPort:        5353,
		BindMode:           "internal",
		InternalDNSRecords: []InternalDNSRecord{{Hostname: "router", IP: "10.0.0.1", Type: "A", Domain: ""}},
	}
	if err := UpdateGlobalDNSSettings(context.Background(), db, settings); err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if settings.InternalDNSRecords[0].Domain != "primary.vpn" {
		t.Errorf("empty domain not defaulted to primary, got %q",
			settings.InternalDNSRecords[0].Domain)
	}
}

// CONTRACT PIN: a fully valid payload reaches the INSERT and returns
// nil. We don't assert the INSERT params byte-for-byte because the
// JSONB column ordering is brittle; we trust sqlmock's expectation
// matcher to verify the call shape.
func TestUpdateGlobalDNSSettings_HappyUpsert(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectQuery("SELECT agent_id FROM dns_configurations").WillReturnError(sql.ErrNoRows)
	mock.ExpectExec("INSERT INTO global_dns_settings").
		WillReturnResult(sqlmock.NewResult(1, 1))

	settings := &GlobalDNSSettings{
		DomainSuffixes:         []string{"primary.vpn"},
		CoreDNSPort:            5353,
		BindMode:               "veth",
		UpstreamForwardEnabled: true,
		UpstreamForwardServers: nil, // exercise nil -> []string{} normalization
		InternalDNSRecords:     []InternalDNSRecord{},
	}
	if err := UpdateGlobalDNSSettings(context.Background(), db, settings); err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if settings.UpstreamForwardServers == nil {
		t.Error("nil UpstreamForwardServers must be normalized to empty slice")
	}
}

func TestUpdateGlobalDNSSettings_DBErrorPropagates(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectQuery("SELECT agent_id FROM dns_configurations").WillReturnError(sql.ErrNoRows)
	mock.ExpectExec("INSERT INTO global_dns_settings").
		WillReturnError(errors.New("dial tcp: connection refused"))

	settings := &GlobalDNSSettings{
		DomainSuffixes: []string{"x.vpn"},
		CoreDNSPort:    5353,
		BindMode:       "internal",
	}
	err := UpdateGlobalDNSSettings(context.Background(), db, settings)
	if err == nil || !strings.Contains(err.Error(), "failed to update global DNS settings") {
		t.Errorf("expected wrapped DB error, got %v", err)
	}
}

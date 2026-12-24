package main

// Addendum to service_discovery_repository_test.go — covers the 7 funcs
// the original file explicitly skipped:
//   CreateService, GetAllActiveServicesForNginx, GetServicesForHealthCheck,
//   getNetworkName (via CreateService chain), plus the three pure helpers
//   generateDNSName / generateDNSNameWithSuffix / sanitizeDNSLabel.

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/hoep/privycs/pkg/testutil"
)

// ============================================================================
// CreateService — happy-path with caller-provided DNS (skips lookup chain)
// ============================================================================

func TestServiceDiscovery_CreateService_PreSetDNS(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewServiceDiscoveryRepository(db)
	mock.ExpectQuery(`INSERT INTO services`).
		WithArgs("net-1", "myservice", "desc", "http", 8080, "10.0.0.1",
			"http", "/health", false, 30, 5,
			"pre.set.dns", true, sqlmock.AnyArg(), (*int)(nil), false,
		).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(7))
	svc := &Service{
		NetworkID: "net-1", ServiceName: "myservice", Description: "desc",
		Protocol: "http", Port: 8080, InternalIP: "10.0.0.1",
		HealthCheckType: "http", HealthCheckPath: "/health",
		HealthCheckIntervalSecs: 30, HealthCheckTimeoutSecs: 5,
		DNSName: "pre.set.dns", IsActive: true,
	}
	id, err := r.CreateService(context.Background(), svc)
	if err != nil {
		t.Fatal(err)
	}
	if id != 7 {
		t.Errorf("id = %d", id)
	}
}

// ============================================================================
// CreateService — auto-generated DNS via getNetworkName + GetGlobalDNSSettings
// Exercise: getNetworkName lookup -> GetGlobalDNSSettings (defaults via
// ErrNoRows) -> generateDNSNameWithSuffix("MyService","main-net","privycs.internal")
// -> INSERT with the computed DNS name.
// ============================================================================

func TestServiceDiscovery_CreateService_AutoGenDNS(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewServiceDiscoveryRepository(db)

	mock.ExpectQuery(`SELECT network_name FROM networks WHERE id = \$1`).
		WithArgs("net-1").
		WillReturnRows(sqlmock.NewRows([]string{"network_name"}).AddRow("main-net"))

	// GetGlobalDNSSettings returns hardcoded defaults on ErrNoRows; DomainSuffixes[0] = "privycs.internal".
	mock.ExpectQuery(`FROM global_dns_settings\s+WHERE id = 1`).
		WillReturnError(sql.ErrNoRows)

	mock.ExpectQuery(`INSERT INTO services`).
		WithArgs("net-1", "MyService", "", "http", 80, "10.0.0.1",
			"none", "", false, 30, 5,
			"myservice.main-net.privycs.internal", true, sqlmock.AnyArg(), (*int)(nil), false,
		).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(8))

	svc := &Service{
		NetworkID: "net-1", ServiceName: "MyService",
		Protocol: "http", Port: 80, InternalIP: "10.0.0.1",
		HealthCheckType:         "none",
		HealthCheckIntervalSecs: 30, HealthCheckTimeoutSecs: 5,
		IsActive: true,
	}
	id, err := r.CreateService(context.Background(), svc)
	if err != nil {
		t.Fatal(err)
	}
	if id != 8 {
		t.Errorf("id = %d", id)
	}
	if svc.DNSName != "myservice.main-net.privycs.internal" {
		t.Errorf("DNSName auto-gen = %q", svc.DNSName)
	}
}

// CreateService: getNetworkName lookup fails -> network name falls back to
// "default", suffix still defaults to "privycs.internal" -> "myservice.default.privycs.internal".
func TestServiceDiscovery_CreateService_AutoGenDNS_NetworkLookupFails(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewServiceDiscoveryRepository(db)

	mock.ExpectQuery(`SELECT network_name FROM networks`).
		WillReturnError(errors.New("not found"))
	mock.ExpectQuery(`FROM global_dns_settings`).WillReturnError(sql.ErrNoRows)
	mock.ExpectQuery(`INSERT INTO services`).
		WithArgs("net-1", "myservice", "", "http", 80, "10.0.0.1",
			"none", "", false, 30, 5,
			"myservice.default.privycs.internal", true, sqlmock.AnyArg(), (*int)(nil), false,
		).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(9))

	svc := &Service{
		NetworkID: "net-1", ServiceName: "myservice",
		Protocol: "http", Port: 80, InternalIP: "10.0.0.1",
		HealthCheckType:         "none",
		HealthCheckIntervalSecs: 30, HealthCheckTimeoutSecs: 5,
		IsActive: true,
	}
	if _, err := r.CreateService(context.Background(), svc); err != nil {
		t.Fatal(err)
	}
}

func TestServiceDiscovery_CreateService_DBError(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewServiceDiscoveryRepository(db)
	mock.ExpectQuery(`INSERT INTO services`).WillReturnError(errors.New("boom"))
	_, err := r.CreateService(context.Background(), &Service{DNSName: "x"})
	if err == nil {
		t.Fatal("expected error")
	}
}

// ============================================================================
// GetAllActiveServicesForNginx
// ============================================================================

func TestServiceDiscovery_GetAllActiveServicesForNginx_Happy(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewServiceDiscoveryRepository(db)
	mock.ExpectQuery(`s\.network_id::text`).
		WillReturnRows(sqlmock.NewRows([]string{"id", "dns_name", "internal_ip", "port", "protocol", "service_name", "network_id"}).
			AddRow(1, "a.x", "10.0.0.1", 80, "http", "svc-a", "net-1").
			AddRow(2, "b.x", "10.0.0.2", 443, "https", "svc-b", "net-1"))
	got, err := r.GetAllActiveServicesForNginx(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].Port != 80 || got[1].Protocol != "https" {
		t.Errorf("got = %+v", got)
	}
}

func TestServiceDiscovery_GetAllActiveServicesForNginx_DBError(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewServiceDiscoveryRepository(db)
	mock.ExpectQuery(`s\.network_id::text`).WillReturnError(errors.New("boom"))
	if _, err := r.GetAllActiveServicesForNginx(context.Background()); err == nil {
		t.Fatal("expected error")
	}
}

func TestServiceDiscovery_GetAllActiveServicesForNginx_EmptyReturnsNonNil(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewServiceDiscoveryRepository(db)
	mock.ExpectQuery(`s\.network_id::text`).
		WillReturnRows(sqlmock.NewRows([]string{"id", "dns_name", "internal_ip", "port", "protocol", "service_name", "network_id"}))
	got, err := r.GetAllActiveServicesForNginx(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if got == nil {
		t.Error("expected non-nil empty slice")
	}
}

// ============================================================================
// GetServicesForHealthCheck
// ============================================================================

func TestServiceDiscovery_GetServicesForHealthCheck_Happy(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewServiceDiscoveryRepository(db)
	mock.ExpectQuery(`health_check_type != 'none'`).
		WillReturnRows(sqlmock.NewRows([]string{"id", "internal_ip", "port", "health_check_type", "health_check_path", "health_check_timeout_seconds", "protocol", "health_check_skip_tls", "interval"}).
			AddRow(1, "10.0.0.1", 80, "http", "/health", 5, "http", false, 30))
	got, err := r.GetServicesForHealthCheck(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].HealthCheckType != "http" {
		t.Errorf("got = %+v", got)
	}
}

func TestServiceDiscovery_GetServicesForHealthCheck_DBError(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewServiceDiscoveryRepository(db)
	mock.ExpectQuery(`health_check_type != 'none'`).WillReturnError(errors.New("boom"))
	if _, err := r.GetServicesForHealthCheck(context.Background()); err == nil {
		t.Fatal("expected error")
	}
}

func TestServiceDiscovery_GetServicesForHealthCheck_EmptyReturnsNonNil(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewServiceDiscoveryRepository(db)
	mock.ExpectQuery(`health_check_type != 'none'`).
		WillReturnRows(sqlmock.NewRows([]string{"id", "internal_ip", "port", "health_check_type", "health_check_path", "health_check_timeout_seconds", "protocol"}))
	got, err := r.GetServicesForHealthCheck(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if got == nil {
		t.Error("expected non-nil empty slice")
	}
}

// ============================================================================
// Pure helpers
// ============================================================================

func TestGenerateDNSName(t *testing.T) {
	t.Parallel()
	got := generateDNSName("My Service", "Main Net")
	want := "my-service.main-net.privycs.internal"
	if got != want {
		t.Errorf("got %q want %q", got, want)
	}
}

func TestGenerateDNSNameWithSuffix(t *testing.T) {
	t.Parallel()
	if got := generateDNSNameWithSuffix("svc", "net", "vpn.lan"); got != "svc.net.vpn.lan" {
		t.Errorf("explicit suffix: got %q", got)
	}
	if got := generateDNSNameWithSuffix("svc", "net", ""); got != "svc.net.privycs.internal" {
		t.Errorf("empty suffix fallback: got %q", got)
	}
}

func TestSanitizeDNSLabel(t *testing.T) {
	t.Parallel()
	cases := []struct{ in, want string }{
		{"MyService", "myservice"},           // lowercase
		{"My Service", "my-service"},         // space -> dash
		{"my_under_score", "my-under-score"}, // underscore -> dash
		{"foo!@#$bar", "foobar"},             // strip unsafe chars
		{"---only-dashes---", "only-dashes"}, // trim leading/trailing dashes
		{"!@#$", "unknown"},                  // empty after stripping -> "unknown"
		{"", "unknown"},                      // empty input -> "unknown"
	}
	for _, c := range cases {
		if got := sanitizeDNSLabel(c.in); got != c.want {
			t.Errorf("sanitize(%q) = %q want %q", c.in, got, c.want)
		}
	}
	// > 63 chars -> truncated to 63 (DNS label limit).
	got := sanitizeDNSLabel(strings.Repeat("a", 100))
	if len(got) != 63 {
		t.Errorf("expected 63 chars, got %d", len(got))
	}
}

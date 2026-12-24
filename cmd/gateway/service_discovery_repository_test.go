package main

// Sqlmock tests for service_discovery_repository.go.
// Skips CreateService (depends on GetGlobalDNSSettings + getNetworkName lookups
// that need their own scaffolding); covers the rest.

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/hoep/privycs/pkg/testutil"
)

func newServiceDiscoveryRepoForTest(t *testing.T) (*ServiceDiscoveryRepository, sqlmock.Sqlmock) {
	t.Helper()
	db, mock := testutil.NewSQLMock(t)
	return NewServiceDiscoveryRepository(db), mock
}

var serviceColumns = []string{
	"id", "network_id", "service_name", "description", "protocol", "port",
	"internal_ip", "health_check_type", "health_check_path", "health_check_skip_tls",
	"health_check_interval_seconds", "health_check_timeout_seconds",
	"health_status", "health_last_checked_at", "health_last_error",
	"health_consecutive_failures", "dns_name", "is_active", "tags",
	"created_at", "updated_at", "created_by", "open_without_rules",
	"network_name", "network_cidr",
}

// ===== GetService =====

func TestServiceDiscovery_GetService_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newServiceDiscoveryRepoForTest(t)
	now := time.Now().Truncate(time.Second)
	mock.ExpectQuery(`FROM services s\s+LEFT JOIN networks n.*WHERE s\.id = \$1`).
		WithArgs(5).
		WillReturnRows(sqlmock.NewRows(serviceColumns).AddRow(
			5, "net-1", "ssh", "SSH service", "tcp", 22,
			"10.0.0.5", "tcp", "", false,
			60, 5,
			"healthy", now, nil,
			0, "ssh.example.com", true, "{web,prod}",
			now, now, int64(1), true,
			"prod-net", "10.0.0.0/24",
		))
	got, err := r.GetService(context.Background(), 5)
	if err != nil {
		t.Fatal(err)
	}
	if got.ID != 5 || got.ServiceName != "ssh" || got.HealthStatus != "healthy" {
		t.Errorf("got %+v", got)
	}
	if got.NetworkName != "prod-net" || got.NetworkCIDR != "10.0.0.0/24" {
		t.Error("network joined fields not unwrapped")
	}
	if got.CreatedBy == nil || *got.CreatedBy != 1 {
		t.Error("CreatedBy not unwrapped")
	}
}

func TestServiceDiscovery_GetService_NotFound(t *testing.T) {
	t.Parallel()
	r, mock := newServiceDiscoveryRepoForTest(t)
	mock.ExpectQuery(`FROM services`).WithArgs(99).WillReturnError(sql.ErrNoRows)
	if _, err := r.GetService(context.Background(), 99); err == nil {
		t.Fatal("expected error")
	}
}

func TestServiceDiscovery_GetService_DBError(t *testing.T) {
	t.Parallel()
	r, mock := newServiceDiscoveryRepoForTest(t)
	mock.ExpectQuery(`FROM services`).WillReturnError(errors.New("boom"))
	if _, err := r.GetService(context.Background(), 5); err == nil {
		t.Fatal("expected error")
	}
}

// ===== ListServices =====

func TestServiceDiscovery_ListServices_NoFilters(t *testing.T) {
	t.Parallel()
	r, mock := newServiceDiscoveryRepoForTest(t)
	mock.ExpectQuery(`FROM services s\s+LEFT JOIN networks n.*WHERE s\.is_active = true`).
		WillReturnRows(sqlmock.NewRows(serviceColumns))
	got, err := r.ListServices(context.Background(), "", "", "")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 0 {
		t.Errorf("got %d", len(got))
	}
}

func TestServiceDiscovery_ListServices_AllFilters(t *testing.T) {
	t.Parallel()
	r, mock := newServiceDiscoveryRepoForTest(t)
	mock.ExpectQuery(`AND s\.network_id = \$1\s+AND s\.health_status = \$2`).
		WithArgs("net-1", "healthy", sqlmock.AnyArg()).
		WillReturnRows(sqlmock.NewRows(serviceColumns))
	if _, err := r.ListServices(context.Background(), "net-1", "healthy", "ssh"); err != nil {
		t.Fatal(err)
	}
}

func TestServiceDiscovery_ListServices_QueryError(t *testing.T) {
	t.Parallel()
	r, mock := newServiceDiscoveryRepoForTest(t)
	mock.ExpectQuery(`FROM services`).WillReturnError(errors.New("boom"))
	if _, err := r.ListServices(context.Background(), "", "", ""); err == nil {
		t.Fatal("expected error")
	}
}

// ===== UpdateService =====

func TestServiceDiscovery_UpdateService_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newServiceDiscoveryRepoForTest(t)
	mock.ExpectExec(`UPDATE services SET`).
		WillReturnResult(sqlmock.NewResult(0, 1))
	svc := &Service{ServiceName: "x", Protocol: "tcp", Port: 80, InternalIP: "10.0.0.1"}
	if err := r.UpdateService(context.Background(), 1, svc); err != nil {
		t.Fatal(err)
	}
}

func TestServiceDiscovery_UpdateService_NotFound(t *testing.T) {
	t.Parallel()
	r, mock := newServiceDiscoveryRepoForTest(t)
	mock.ExpectExec(`UPDATE services`).
		WillReturnResult(sqlmock.NewResult(0, 0))
	if err := r.UpdateService(context.Background(), 99, &Service{}); err == nil {
		t.Fatal("expected error")
	}
}

func TestServiceDiscovery_UpdateService_DBError(t *testing.T) {
	t.Parallel()
	r, mock := newServiceDiscoveryRepoForTest(t)
	mock.ExpectExec(`UPDATE services`).WillReturnError(errors.New("boom"))
	if err := r.UpdateService(context.Background(), 1, &Service{}); err == nil {
		t.Fatal("expected error")
	}
}

// ===== DeleteService =====

func TestServiceDiscovery_DeleteService_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newServiceDiscoveryRepoForTest(t)
	mock.ExpectExec(`UPDATE services SET is_active = false`).
		WithArgs(5).
		WillReturnResult(sqlmock.NewResult(0, 1))
	if err := r.DeleteService(context.Background(), 5); err != nil {
		t.Fatal(err)
	}
}

func TestServiceDiscovery_DeleteService_NotFound(t *testing.T) {
	t.Parallel()
	r, mock := newServiceDiscoveryRepoForTest(t)
	mock.ExpectExec(`UPDATE services`).
		WillReturnResult(sqlmock.NewResult(0, 0))
	if err := r.DeleteService(context.Background(), 99); err == nil {
		t.Fatal("expected error")
	}
}

func TestServiceDiscovery_DeleteService_DBError(t *testing.T) {
	t.Parallel()
	r, mock := newServiceDiscoveryRepoForTest(t)
	mock.ExpectExec(`UPDATE services`).WillReturnError(errors.New("boom"))
	if err := r.DeleteService(context.Background(), 5); err == nil {
		t.Fatal("expected error")
	}
}

// ===== GetDashboardStats =====

func TestServiceDiscovery_GetDashboardStats_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newServiceDiscoveryRepoForTest(t)
	mock.ExpectQuery(`FROM services\s+WHERE is_active = true`).
		WillReturnRows(sqlmock.NewRows([]string{"total", "healthy", "unhealthy", "degraded", "unknown", "networks"}).
			AddRow(20, 15, 2, 1, 2, 3))
	got, err := r.GetDashboardStats(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if got.TotalServices != 20 || got.HealthyCount != 15 {
		t.Errorf("got %+v", got)
	}
}

func TestServiceDiscovery_GetDashboardStats_DBError(t *testing.T) {
	t.Parallel()
	r, mock := newServiceDiscoveryRepoForTest(t)
	mock.ExpectQuery(`FROM services`).WillReturnError(errors.New("boom"))
	if _, err := r.GetDashboardStats(context.Background()); err == nil {
		t.Fatal("expected error")
	}
}

// ===== RecordHealthResult =====

func TestServiceDiscovery_RecordHealth_Healthy(t *testing.T) {
	t.Parallel()
	r, mock := newServiceDiscoveryRepoForTest(t)
	resp := 50
	mock.ExpectBegin()
	mock.ExpectQuery(`SELECT health_status.*FOR UPDATE`).
		WithArgs(1).
		WillReturnRows(sqlmock.NewRows([]string{"s", "e", "f", "i", "same"}).AddRow("degraded", "", 2, 30, false))
	mock.ExpectExec(`INSERT INTO service_health_history`).
		WithArgs(1, "agent-1", "healthy", &resp, "").
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectExec(`UPDATE services SET\s+health_status = \$2`).
		WithArgs(1, "healthy", sqlmock.AnyArg(), 0).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()
	if _, err := r.RecordHealthResult(context.Background(), 1, "agent-1", "healthy", &resp, ""); err != nil {
		t.Fatal(err)
	}
}

func TestServiceDiscovery_RecordHealth_Unhealthy_Increments(t *testing.T) {
	t.Parallel()
	r, mock := newServiceDiscoveryRepoForTest(t)
	mock.ExpectBegin()
	mock.ExpectQuery(`SELECT health_status.*FOR UPDATE`).
		WithArgs(1).
		WillReturnRows(sqlmock.NewRows([]string{"s", "e", "f", "i", "same"}).AddRow("degraded", "", 2, 30, false))
	mock.ExpectExec(`INSERT INTO service_health_history`).
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectQuery(`agent_id <> \$2 AND status = 'healthy'`).
		WithArgs(1, "agent-1", 30).
		WillReturnRows(sqlmock.NewRows([]string{"elsewhere"}).AddRow(false))
	// 2 + 1 = 3, status stays "unhealthy" (no degrade)
	mock.ExpectExec(`UPDATE services SET\s+health_status = \$2`).
		WithArgs(1, "unhealthy", sqlmock.AnyArg(), 3).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()
	if _, err := r.RecordHealthResult(context.Background(), 1, "agent-1", "unhealthy", nil, "timeout"); err != nil {
		t.Fatal(err)
	}
}

func TestServiceDiscovery_RecordHealth_Degraded(t *testing.T) {
	t.Parallel()
	r, mock := newServiceDiscoveryRepoForTest(t)
	mock.ExpectBegin()
	mock.ExpectQuery(`SELECT health_status.*FOR UPDATE`).
		WithArgs(1).
		WillReturnRows(sqlmock.NewRows([]string{"s", "e", "f", "i", "same"}).AddRow("degraded", "", 0, 30, false))
	mock.ExpectExec(`INSERT INTO service_health_history`).
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectQuery(`agent_id <> \$2 AND status = 'healthy'`).
		WithArgs(1, "agent-1", 30).
		WillReturnRows(sqlmock.NewRows([]string{"elsewhere"}).AddRow(false))
	// 0 + 1 = 1, status becomes "degraded" (< 3 failures)
	mock.ExpectExec(`UPDATE services SET\s+health_status = \$2`).
		WithArgs(1, "degraded", sqlmock.AnyArg(), 1).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()
	if _, err := r.RecordHealthResult(context.Background(), 1, "agent-1", "unhealthy", nil, "timeout"); err != nil {
		t.Fatal(err)
	}
}

func TestServiceDiscovery_RecordHealth_BeginError(t *testing.T) {
	t.Parallel()
	r, mock := newServiceDiscoveryRepoForTest(t)
	mock.ExpectBegin().WillReturnError(errors.New("tx failed"))
	if _, err := r.RecordHealthResult(context.Background(), 1, "a", "healthy", nil, ""); err == nil {
		t.Fatal("expected error")
	}
}

func TestServiceDiscovery_RecordHealth_InsertError(t *testing.T) {
	t.Parallel()
	r, mock := newServiceDiscoveryRepoForTest(t)
	mock.ExpectBegin()
	mock.ExpectQuery(`SELECT health_status.*FOR UPDATE`).
		WithArgs(1).
		WillReturnRows(sqlmock.NewRows([]string{"s", "e", "f", "i", "same"}).AddRow("degraded", "", 0, 30, false))
	mock.ExpectExec(`INSERT INTO service_health_history`).
		WillReturnError(errors.New("boom"))
	mock.ExpectRollback()
	if _, err := r.RecordHealthResult(context.Background(), 1, "a", "healthy", nil, ""); err == nil {
		t.Fatal("expected error")
	}
}

// ===== GetHealthHistory =====

func TestServiceDiscovery_GetHealthHistory_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newServiceDiscoveryRepoForTest(t)
	now := time.Now().Truncate(time.Second)
	rows := sqlmock.NewRows([]string{"id", "service_id", "agent_id", "status", "response_time_ms", "error_message", "checked_at"}).
		AddRow(int64(1), 1, "a", "healthy", int64(50), nil, now).
		AddRow(int64(2), 1, "a", "unhealthy", nil, "timeout", now.Add(-time.Minute))
	mock.ExpectQuery(`FROM service_health_history\s+WHERE service_id = \$1`).
		WithArgs(1, 50).
		WillReturnRows(rows)
	got, err := r.GetHealthHistory(context.Background(), 1, 0) // 0 -> default 50
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Errorf("got %d", len(got))
	}
	if got[0].ResponseTimeMs == nil || *got[0].ResponseTimeMs != 50 {
		t.Errorf("row0 response time not unwrapped")
	}
	if got[1].ErrorMessage != "timeout" {
		t.Errorf("row1 error not unwrapped")
	}
}

func TestServiceDiscovery_GetHealthHistory_EmptyDefault(t *testing.T) {
	t.Parallel()
	r, mock := newServiceDiscoveryRepoForTest(t)
	mock.ExpectQuery(`FROM service_health_history`).
		WithArgs(1, 100).
		WillReturnRows(sqlmock.NewRows([]string{"id", "service_id", "agent_id", "status", "response_time_ms", "error_message", "checked_at"}))
	got, err := r.GetHealthHistory(context.Background(), 1, 100)
	if err != nil {
		t.Fatal(err)
	}
	if got == nil {
		t.Fatal("expected non-nil empty slice")
	}
	if len(got) != 0 {
		t.Errorf("got %d", len(got))
	}
}

func TestServiceDiscovery_GetHealthHistory_QueryError(t *testing.T) {
	t.Parallel()
	r, mock := newServiceDiscoveryRepoForTest(t)
	mock.ExpectQuery(`FROM service_health_history`).WillReturnError(errors.New("boom"))
	if _, err := r.GetHealthHistory(context.Background(), 1, 50); err == nil {
		t.Fatal("expected error")
	}
}

// ===== GetAllActiveServicesForDNS =====

func TestServiceDiscovery_GetAllActiveServicesForDNS_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newServiceDiscoveryRepoForTest(t)
	rows := sqlmock.NewRows([]string{"id", "dns_name", "internal_ip", "health_status", "protocol"}).
		AddRow(1, "ssh.example.com", "10.0.0.1", "healthy", "tcp").
		AddRow(2, "web.example.com", "10.0.0.2", "degraded", "https")
	mock.ExpectQuery(`FROM services s\s+WHERE s\.is_active = true AND s\.dns_name IS NOT NULL`).
		WillReturnRows(rows)
	got, err := r.GetAllActiveServicesForDNS(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Errorf("got %d", len(got))
	}
}

func TestServiceDiscovery_GetAllActiveServicesForDNS_QueryError(t *testing.T) {
	t.Parallel()
	r, mock := newServiceDiscoveryRepoForTest(t)
	mock.ExpectQuery(`FROM services s\s+WHERE s\.is_active = true AND s\.dns_name`).WillReturnError(errors.New("boom"))
	if _, err := r.GetAllActiveServicesForDNS(context.Background()); err == nil {
		t.Fatal("expected error")
	}
}

// ===== GetServicesByNetwork (delegates to ListServices) =====

func TestServiceDiscovery_GetServicesByNetwork(t *testing.T) {
	t.Parallel()
	r, mock := newServiceDiscoveryRepoForTest(t)
	mock.ExpectQuery(`AND s\.network_id = \$1`).
		WithArgs("net-1").
		WillReturnRows(sqlmock.NewRows(serviceColumns))
	if _, err := r.GetServicesByNetwork(context.Background(), "net-1"); err != nil {
		t.Fatal(err)
	}
}

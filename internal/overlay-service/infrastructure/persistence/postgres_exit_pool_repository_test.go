package persistence

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/google/uuid"
	"github.com/hoep/privycs/internal/overlay-service/domain/entities"
	"github.com/hoep/privycs/internal/overlay-service/domain/repositories"
	"github.com/hoep/privycs/internal/overlay-service/domain/value_objects"
	"github.com/hoep/privycs/pkg/testutil"
)

func newValidExitPool() *entities.ExitPool {
	return &entities.ExitPool{
		ID:                  uuid.New(),
		PoolName:            "global-pool",
		Description:         "global exits",
		PoolType:            value_objects.PoolTypeGlobal,
		RoutingStrategy:     value_objects.PoolRoutingRoundRobin,
		RegionCodes:         []string{},
		MaxLatencyMs:        0,
		HealthCheckInterval: 60,
		EnableAutoFailover:  true,
		FailoverThresholdMs: 500,
		EnableLoadBalancing: false,
		MaxConcurrentExits:  0,
		Enabled:             true,
		CreatedAt:           time.Now(),
		UpdatedAt:           time.Now(),
	}
}

func exitPoolRows() *sqlmock.Rows {
	return sqlmock.NewRows([]string{
		"id", "pool_name", "description", "pool_type", "routing_strategy",
		"region_codes", "provider_interface_id", "provider_interface_type",
		"max_latency_ms", "health_check_interval", "enable_auto_failover",
		"failover_threshold_ms", "enable_load_balancing", "max_concurrent_exits",
		"enabled", "member_count", "total_traffic_bytes", "average_latency_ms",
		"healthy_exit_count", "degraded_exit_count", "offline_exit_count",
		"last_health_check_time", "created_at", "updated_at",
	}).AddRow(
		uuid.New(), "global-pool", "desc", "global", "round_robin",
		"{}", nil, nil,
		0, 60, true,
		500, false, 0,
		true, 0, int64(0), nil,
		0, 0, 0,
		nil, time.Now(), time.Now(),
	)
}

func newValidPoolMember() *entities.ExitPoolMember {
	return &entities.ExitPoolMember{
		ID:                    uuid.New(),
		PoolID:                uuid.New(),
		ExitID:                7,
		ExitVPNType:           "wireguard",
		ProviderInterfaceID:   3,
		ProviderInterfaceType: "wireguard",
		ExitName:              "exit-1",
		Endpoint:              "1.2.3.4:51820",
		HealthStatus:          value_objects.Healthy,
		Weight:                100,
		Priority:              1,
		Enabled:               true,
		CreatedAt:             time.Now(),
		UpdatedAt:             time.Now(),
	}
}

func poolMemberRows() *sqlmock.Rows {
	return sqlmock.NewRows([]string{
		"id", "pool_id", "exit_id", "exit_vpn_type",
		"provider_interface_id", "provider_interface_type",
		"exit_name", "country_code", "city", "endpoint",
		"latency_ms", "health_status", "last_handshake",
		"transfer_rx_bytes", "transfer_tx_bytes",
		"weight", "priority", "enabled",
		"selection_count", "last_selected_at", "total_traffic_bytes",
		"failure_count", "last_failure_at",
		"created_at", "updated_at",
	}).AddRow(
		uuid.New(), uuid.New(), 7, "wireguard",
		3, "wireguard",
		"exit-1", nil, nil, "1.2.3.4:51820",
		nil, "healthy", nil,
		int64(0), int64(0),
		100, 1, true,
		int64(0), nil, int64(0),
		0, nil,
		time.Now(), time.Now(),
	)
}

func newValidAssignment() *entities.InterfacePoolAssignment {
	return &entities.InterfacePoolAssignment{
		ID:               uuid.New(),
		InterfaceID:      4,
		InterfaceVPNType: "wireguard",
		PoolID:           uuid.New(),
		Priority:         1,
		Weight:           100,
		TrafficPercent:   100,
		Enabled:          true,
		MatchSourceNets:  []string{},
		MatchDestNets:    []string{},
		MatchProtocols:   []string{},
		CreatedAt:        time.Now(),
		UpdatedAt:        time.Now(),
	}
}

func assignmentRows() *sqlmock.Rows {
	return sqlmock.NewRows([]string{
		"id", "interface_id", "interface_vpn_type", "pool_id",
		"priority", "weight", "traffic_percent", "enabled",
		"match_source_nets", "match_dest_nets", "match_protocols", "match_description",
		"total_traffic_bytes", "selection_count", "last_used_at",
		"created_at", "updated_at",
	}).AddRow(
		uuid.New(), 4, "wireguard", uuid.New(),
		1, 100, 100.0, true,
		"{}", "{}", "{}", "",
		int64(0), int64(0), nil,
		time.Now(), time.Now(),
	)
}

// --- Pool CRUD ---

func TestExitPoolRepo_Create(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresExitPoolRepository(db)

	mock.ExpectExec(`INSERT INTO exit_pools`).
		WillReturnResult(sqlmock.NewResult(1, 1))

	if err := repo.Create(context.Background(), newValidExitPool()); err != nil {
		t.Fatalf("Create: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestExitPoolRepo_CreateError(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresExitPoolRepository(db)

	mock.ExpectExec(`INSERT INTO exit_pools`).
		WillReturnError(errors.New("boom"))

	if err := repo.Create(context.Background(), newValidExitPool()); err == nil {
		t.Fatalf("expected error")
	}
}

func TestExitPoolRepo_CreateValidationFails(t *testing.T) {
	db, _ := testutil.NewSQLMock(t)
	repo := NewPostgresExitPoolRepository(db)

	p := newValidExitPool()
	p.PoolName = ""
	if err := repo.Create(context.Background(), p); err == nil {
		t.Fatalf("expected validation error")
	}
}

func TestExitPoolRepo_GetByID(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresExitPoolRepository(db)

	id := uuid.New()
	mock.ExpectQuery(`FROM exit_pools\s+WHERE id = \$1`).
		WithArgs(id).
		WillReturnRows(exitPoolRows())

	pool, err := repo.GetByID(context.Background(), id)
	if err != nil {
		t.Fatalf("GetByID: %v", err)
	}
	if pool.PoolType != value_objects.PoolTypeGlobal {
		t.Fatalf("unexpected pool type: %s", pool.PoolType)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestExitPoolRepo_GetByName(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresExitPoolRepository(db)

	mock.ExpectQuery(`FROM exit_pools\s+WHERE pool_name = \$1`).
		WithArgs("global-pool").
		WillReturnRows(exitPoolRows())

	pool, err := repo.GetByName(context.Background(), "global-pool")
	if err != nil {
		t.Fatalf("GetByName: %v", err)
	}
	if pool == nil {
		t.Fatalf("expected pool")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestExitPoolRepo_Update(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresExitPoolRepository(db)

	mock.ExpectExec(`UPDATE exit_pools SET`).
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := repo.Update(context.Background(), newValidExitPool()); err != nil {
		t.Fatalf("Update: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestExitPoolRepo_UpdateNotFound(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresExitPoolRepository(db)

	mock.ExpectExec(`UPDATE exit_pools SET`).
		WillReturnResult(sqlmock.NewResult(0, 0))

	if err := repo.Update(context.Background(), newValidExitPool()); err == nil {
		t.Fatalf("expected not found error")
	}
}

func TestExitPoolRepo_Delete(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresExitPoolRepository(db)

	id := uuid.New()
	mock.ExpectExec(`DELETE FROM exit_pools WHERE id = \$1`).
		WithArgs(id).
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := repo.Delete(context.Background(), id); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestExitPoolRepo_ListAll(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresExitPoolRepository(db)

	mock.ExpectQuery(`FROM exit_pools\s+ORDER BY pool_name`).
		WillReturnRows(exitPoolRows())

	list, err := repo.ListAll(context.Background())
	if err != nil {
		t.Fatalf("ListAll: %v", err)
	}
	if len(list) != 1 {
		t.Fatalf("expected 1 pool, got %d", len(list))
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestExitPoolRepo_ListEnabled(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresExitPoolRepository(db)

	mock.ExpectQuery(`WHERE enabled = true\s+ORDER BY pool_name`).
		WillReturnRows(exitPoolRows())

	list, err := repo.ListEnabled(context.Background())
	if err != nil {
		t.Fatalf("ListEnabled: %v", err)
	}
	if len(list) != 1 {
		t.Fatalf("expected 1 pool, got %d", len(list))
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestExitPoolRepo_ListByType(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresExitPoolRepository(db)

	mock.ExpectQuery(`WHERE pool_type = \$1`).
		WithArgs("global").
		WillReturnRows(exitPoolRows())

	list, err := repo.ListByType(context.Background(), value_objects.PoolTypeGlobal)
	if err != nil {
		t.Fatalf("ListByType: %v", err)
	}
	if len(list) != 1 {
		t.Fatalf("expected 1 pool, got %d", len(list))
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestExitPoolRepo_ListByRegion(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresExitPoolRepository(db)

	mock.ExpectQuery(`WHERE \$1 = ANY\(region_codes\)`).
		WithArgs("DE").
		WillReturnRows(exitPoolRows())

	list, err := repo.ListByRegion(context.Background(), "DE")
	if err != nil {
		t.Fatalf("ListByRegion: %v", err)
	}
	if len(list) != 1 {
		t.Fatalf("expected 1 pool, got %d", len(list))
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestExitPoolRepo_UpdateHealthStats(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresExitPoolRepository(db)

	id := uuid.New()
	avg := 50
	mock.ExpectExec(`UPDATE exit_pools SET\s+healthy_exit_count = \$2`).
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := repo.UpdateHealthStats(context.Background(), id, 3, 1, 0, &avg); err != nil {
		t.Fatalf("UpdateHealthStats: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestExitPoolRepo_UpdateMemberCount(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresExitPoolRepository(db)

	mock.ExpectExec(`UPDATE exit_pools SET\s+member_count = \$2`).
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := repo.UpdateMemberCount(context.Background(), uuid.New(), 5); err != nil {
		t.Fatalf("UpdateMemberCount: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestExitPoolRepo_UpdateTrafficStats(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresExitPoolRepository(db)

	mock.ExpectExec(`UPDATE exit_pools SET\s+total_traffic_bytes = \$2`).
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := repo.UpdateTrafficStats(context.Background(), uuid.New(), 12345); err != nil {
		t.Fatalf("UpdateTrafficStats: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// --- Member CRUD ---

func TestExitPoolRepo_AddMember(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresExitPoolRepository(db)

	mock.ExpectExec(`INSERT INTO exit_pool_members`).
		WillReturnResult(sqlmock.NewResult(1, 1))

	if err := repo.AddMember(context.Background(), newValidPoolMember()); err != nil {
		t.Fatalf("AddMember: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestExitPoolRepo_GetMember(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresExitPoolRepository(db)

	id := uuid.New()
	mock.ExpectQuery(`FROM exit_pool_members\s+WHERE id = \$1`).
		WithArgs(id).
		WillReturnRows(poolMemberRows())

	m, err := repo.GetMember(context.Background(), id)
	if err != nil {
		t.Fatalf("GetMember: %v", err)
	}
	if m.HealthStatus != value_objects.Healthy {
		t.Fatalf("unexpected member: %+v", m)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestExitPoolRepo_GetMemberByExit(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresExitPoolRepository(db)

	pid := uuid.New()
	mock.ExpectQuery(`WHERE pool_id = \$1 AND exit_id = \$2 AND exit_vpn_type = \$3`).
		WithArgs(pid, 7, "wireguard").
		WillReturnRows(poolMemberRows())

	m, err := repo.GetMemberByExit(context.Background(), pid, 7, "wireguard")
	if err != nil {
		t.Fatalf("GetMemberByExit: %v", err)
	}
	if m == nil {
		t.Fatalf("expected member")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestExitPoolRepo_UpdateMember(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresExitPoolRepository(db)

	mock.ExpectExec(`UPDATE exit_pool_members SET`).
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := repo.UpdateMember(context.Background(), newValidPoolMember()); err != nil {
		t.Fatalf("UpdateMember: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestExitPoolRepo_RemoveMember(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresExitPoolRepository(db)

	id := uuid.New()
	mock.ExpectExec(`DELETE FROM exit_pool_members WHERE id = \$1`).
		WithArgs(id).
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := repo.RemoveMember(context.Background(), id); err != nil {
		t.Fatalf("RemoveMember: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestExitPoolRepo_RemoveMemberByExit(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresExitPoolRepository(db)

	pid := uuid.New()
	mock.ExpectExec(`DELETE FROM exit_pool_members WHERE pool_id = \$1 AND exit_id = \$2 AND exit_vpn_type = \$3`).
		WithArgs(pid, 7, "wireguard").
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := repo.RemoveMemberByExit(context.Background(), pid, 7, "wireguard"); err != nil {
		t.Fatalf("RemoveMemberByExit: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestExitPoolRepo_ListMembers(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresExitPoolRepository(db)

	pid := uuid.New()
	mock.ExpectQuery(`WHERE pool_id = \$1\s+ORDER BY priority, exit_name`).
		WithArgs(pid).
		WillReturnRows(poolMemberRows())

	list, err := repo.ListMembers(context.Background(), pid)
	if err != nil {
		t.Fatalf("ListMembers: %v", err)
	}
	if len(list) != 1 {
		t.Fatalf("expected 1 member, got %d", len(list))
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestExitPoolRepo_ListEnabledMembers(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresExitPoolRepository(db)

	pid := uuid.New()
	mock.ExpectQuery(`WHERE pool_id = \$1 AND enabled = true\s+ORDER BY priority`).
		WithArgs(pid).
		WillReturnRows(poolMemberRows())

	list, err := repo.ListEnabledMembers(context.Background(), pid)
	if err != nil {
		t.Fatalf("ListEnabledMembers: %v", err)
	}
	if len(list) != 1 {
		t.Fatalf("expected 1 member, got %d", len(list))
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestExitPoolRepo_ListHealthyMembers(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresExitPoolRepository(db)

	pid := uuid.New()
	mock.ExpectQuery(`health_status = 'healthy'`).
		WithArgs(pid).
		WillReturnRows(poolMemberRows())

	list, err := repo.ListHealthyMembers(context.Background(), pid)
	if err != nil {
		t.Fatalf("ListHealthyMembers: %v", err)
	}
	if len(list) != 1 {
		t.Fatalf("expected 1 member, got %d", len(list))
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestExitPoolRepo_ListMembersByCountry(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresExitPoolRepository(db)

	pid := uuid.New()
	mock.ExpectQuery(`WHERE pool_id = \$1 AND country_code = \$2`).
		WithArgs(pid, "DE").
		WillReturnRows(poolMemberRows())

	list, err := repo.ListMembersByCountry(context.Background(), pid, "DE")
	if err != nil {
		t.Fatalf("ListMembersByCountry: %v", err)
	}
	if len(list) != 1 {
		t.Fatalf("expected 1 member, got %d", len(list))
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestExitPoolRepo_ListMembersByProvider(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresExitPoolRepository(db)

	mock.ExpectQuery(`WHERE provider_interface_id = \$1 AND provider_interface_type = \$2`).
		WithArgs(3, "wireguard").
		WillReturnRows(poolMemberRows())

	list, err := repo.ListMembersByProvider(context.Background(), 3, "wireguard")
	if err != nil {
		t.Fatalf("ListMembersByProvider: %v", err)
	}
	if len(list) != 1 {
		t.Fatalf("expected 1 member, got %d", len(list))
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestExitPoolRepo_EnableAllMembers(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresExitPoolRepository(db)

	mock.ExpectExec(`UPDATE exit_pool_members SET enabled = true`).
		WillReturnResult(sqlmock.NewResult(0, 2))

	if err := repo.EnableAllMembers(context.Background(), uuid.New()); err != nil {
		t.Fatalf("EnableAllMembers: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestExitPoolRepo_DisableAllMembers(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresExitPoolRepository(db)

	mock.ExpectExec(`UPDATE exit_pool_members SET enabled = false`).
		WillReturnResult(sqlmock.NewResult(0, 2))

	if err := repo.DisableAllMembers(context.Background(), uuid.New()); err != nil {
		t.Fatalf("DisableAllMembers: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestExitPoolRepo_UpdateMemberHealth(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresExitPoolRepository(db)

	id := uuid.New()
	lat := 33
	mock.ExpectExec(`UPDATE exit_pool_members SET\s+health_status = \$2`).
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := repo.UpdateMemberHealth(context.Background(), id, value_objects.Degraded, &lat); err != nil {
		t.Fatalf("UpdateMemberHealth: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestExitPoolRepo_BulkUpdateMemberHealthEmpty(t *testing.T) {
	db, _ := testutil.NewSQLMock(t)
	repo := NewPostgresExitPoolRepository(db)

	if err := repo.BulkUpdateMemberHealth(context.Background(), uuid.New(), nil); err != nil {
		t.Fatalf("BulkUpdateMemberHealth empty: %v", err)
	}
}

func TestExitPoolRepo_BulkUpdateMemberHealth(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresExitPoolRepository(db)

	pid := uuid.New()
	lat := 20
	updates := []repositories.MemberHealthUpdate{
		{MemberID: uuid.New(), HealthStatus: value_objects.Healthy, LatencyMs: &lat},
	}

	mock.ExpectBegin()
	mock.ExpectPrepare(`UPDATE exit_pool_members SET`)
	mock.ExpectExec(`UPDATE exit_pool_members SET`).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()

	if err := repo.BulkUpdateMemberHealth(context.Background(), pid, updates); err != nil {
		t.Fatalf("BulkUpdateMemberHealth: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// --- Assignment CRUD ---

func TestExitPoolRepo_AssignInterface(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresExitPoolRepository(db)

	mock.ExpectExec(`INSERT INTO interface_pool_assignments`).
		WillReturnResult(sqlmock.NewResult(1, 1))

	if err := repo.AssignInterface(context.Background(), newValidAssignment()); err != nil {
		t.Fatalf("AssignInterface: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestExitPoolRepo_GetAssignment(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresExitPoolRepository(db)

	id := uuid.New()
	mock.ExpectQuery(`FROM interface_pool_assignments\s+WHERE id = \$1`).
		WithArgs(id).
		WillReturnRows(assignmentRows())

	a, err := repo.GetAssignment(context.Background(), id)
	if err != nil {
		t.Fatalf("GetAssignment: %v", err)
	}
	if a.InterfaceVPNType != "wireguard" {
		t.Fatalf("unexpected assignment: %+v", a)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestExitPoolRepo_GetAssignmentByInterfaceAndPool(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresExitPoolRepository(db)

	pid := uuid.New()
	mock.ExpectQuery(`WHERE interface_id = \$1 AND interface_vpn_type = \$2 AND pool_id = \$3`).
		WithArgs(4, "wireguard", pid).
		WillReturnRows(assignmentRows())

	a, err := repo.GetAssignmentByInterfaceAndPool(context.Background(), 4, "wireguard", pid)
	if err != nil {
		t.Fatalf("GetAssignmentByInterfaceAndPool: %v", err)
	}
	if a == nil {
		t.Fatalf("expected assignment")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestExitPoolRepo_UpdateAssignment(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresExitPoolRepository(db)

	mock.ExpectExec(`UPDATE interface_pool_assignments SET`).
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := repo.UpdateAssignment(context.Background(), newValidAssignment()); err != nil {
		t.Fatalf("UpdateAssignment: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestExitPoolRepo_RemoveAssignment(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresExitPoolRepository(db)

	id := uuid.New()
	mock.ExpectExec(`DELETE FROM interface_pool_assignments WHERE id = \$1`).
		WithArgs(id).
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := repo.RemoveAssignment(context.Background(), id); err != nil {
		t.Fatalf("RemoveAssignment: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestExitPoolRepo_ListAssignmentsByInterface(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresExitPoolRepository(db)

	mock.ExpectQuery(`WHERE interface_id = \$1 AND interface_vpn_type = \$2\s+ORDER BY priority`).
		WithArgs(4, "wireguard").
		WillReturnRows(assignmentRows())

	list, err := repo.ListAssignmentsByInterface(context.Background(), 4, "wireguard")
	if err != nil {
		t.Fatalf("ListAssignmentsByInterface: %v", err)
	}
	if len(list) != 1 {
		t.Fatalf("expected 1 assignment, got %d", len(list))
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestExitPoolRepo_ListAssignmentsByPool(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresExitPoolRepository(db)

	pid := uuid.New()
	mock.ExpectQuery(`WHERE pool_id = \$1\s+ORDER BY priority`).
		WithArgs(pid).
		WillReturnRows(assignmentRows())

	list, err := repo.ListAssignmentsByPool(context.Background(), pid)
	if err != nil {
		t.Fatalf("ListAssignmentsByPool: %v", err)
	}
	if len(list) != 1 {
		t.Fatalf("expected 1 assignment, got %d", len(list))
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestExitPoolRepo_ListEnabledAssignmentsByInterface(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresExitPoolRepository(db)

	mock.ExpectQuery(`AND enabled = true\s+ORDER BY priority`).
		WithArgs(4, "wireguard").
		WillReturnRows(assignmentRows())

	list, err := repo.ListEnabledAssignmentsByInterface(context.Background(), 4, "wireguard")
	if err != nil {
		t.Fatalf("ListEnabledAssignmentsByInterface: %v", err)
	}
	if len(list) != 1 {
		t.Fatalf("expected 1 assignment, got %d", len(list))
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestExitPoolRepo_GetPoolsForInterface(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresExitPoolRepository(db)

	mock.ExpectQuery(`INNER JOIN interface_pool_assignments ipa`).
		WithArgs(4, "wireguard").
		WillReturnRows(exitPoolRows())

	list, err := repo.GetPoolsForInterface(context.Background(), 4, "wireguard")
	if err != nil {
		t.Fatalf("GetPoolsForInterface: %v", err)
	}
	if len(list) != 1 {
		t.Fatalf("expected 1 pool, got %d", len(list))
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestExitPoolRepo_GetPrimaryPoolForInterface(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresExitPoolRepository(db)

	mock.ExpectQuery(`ipa.priority = 1\s+LIMIT 1`).
		WithArgs(4, "wireguard").
		WillReturnRows(exitPoolRows())

	pool, err := repo.GetPrimaryPoolForInterface(context.Background(), 4, "wireguard")
	if err != nil {
		t.Fatalf("GetPrimaryPoolForInterface: %v", err)
	}
	if pool == nil {
		t.Fatalf("expected pool")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// --- Auto-populate / sync no-ops ---

func TestExitPoolRepo_AutoPopulateAndSync(t *testing.T) {
	db, _ := testutil.NewSQLMock(t)
	repo := NewPostgresExitPoolRepository(db)

	id := uuid.New()
	if err := repo.AutoPopulateRegionalPool(context.Background(), id); err != nil {
		t.Fatalf("AutoPopulateRegionalPool: %v", err)
	}
	if err := repo.AutoPopulateGlobalPool(context.Background(), id); err != nil {
		t.Fatalf("AutoPopulateGlobalPool: %v", err)
	}
	if err := repo.SyncPoolMembers(context.Background(), id); err != nil {
		t.Fatalf("SyncPoolMembers: %v", err)
	}
}

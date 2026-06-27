package persistence

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/google/uuid"
	"github.com/hoep/privycs/internal/overlay-service/domain/entities"
	"github.com/hoep/privycs/pkg/testutil"
)

func newValidPeerRoutingRule() *entities.PeerRoutingRule {
	cc := "DE"
	return &entities.PeerRoutingRule{
		ID:                 1,
		ServerInterfaceID:  4,
		PeerCountryCode:    &cc,
		RoutingInterfaceID: uuid.New(),
		Priority:           0,
		Enabled:            true,
		CreatedAt:          time.Now(),
		UpdatedAt:          time.Now(),
	}
}

func peerRoutingRuleRows() *sqlmock.Rows {
	cc := "DE"
	return sqlmock.NewRows([]string{
		"id", "server_interface_id", "peer_country_code", "peer_id",
		"routing_interface_id", "priority", "enabled",
		"created_by", "created_at", "updated_at",
	}).AddRow(
		1, 4, cc, nil,
		uuid.New(), 0, true,
		nil, time.Now(), time.Now(),
	)
}

func TestPeerRoutingRuleRepo_Create(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresPeerRoutingRuleRepository(db)

	mock.ExpectQuery(`INSERT INTO peer_routing_rules`).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(99))

	rule := newValidPeerRoutingRule()
	if err := repo.Create(context.Background(), rule); err != nil {
		t.Fatalf("Create: %v", err)
	}
	if rule.ID != 99 {
		t.Fatalf("expected RETURNING id=99, got %d", rule.ID)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestPeerRoutingRuleRepo_CreateError(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresPeerRoutingRuleRepository(db)

	mock.ExpectQuery(`INSERT INTO peer_routing_rules`).
		WillReturnError(errors.New("boom"))

	if err := repo.Create(context.Background(), newValidPeerRoutingRule()); err == nil {
		t.Fatalf("expected error")
	}
}

func TestPeerRoutingRuleRepo_CreateValidationFails(t *testing.T) {
	db, _ := testutil.NewSQLMock(t)
	repo := NewPostgresPeerRoutingRuleRepository(db)

	rule := newValidPeerRoutingRule()
	rule.ServerInterfaceID = 0
	if err := repo.Create(context.Background(), rule); err == nil {
		t.Fatalf("expected validation error")
	}
}

func TestPeerRoutingRuleRepo_GetByID(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresPeerRoutingRuleRepository(db)

	mock.ExpectQuery(`FROM peer_routing_rules\s+WHERE id = \$1`).
		WithArgs(1).
		WillReturnRows(peerRoutingRuleRows())

	rule, err := repo.GetByID(context.Background(), 1)
	if err != nil {
		t.Fatalf("GetByID: %v", err)
	}
	if rule.ServerInterfaceID != 4 {
		t.Fatalf("unexpected rule: %+v", rule)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestPeerRoutingRuleRepo_GetByIDError(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresPeerRoutingRuleRepository(db)

	mock.ExpectQuery(`FROM peer_routing_rules\s+WHERE id = \$1`).
		WillReturnError(errors.New("boom"))

	if _, err := repo.GetByID(context.Background(), 1); err == nil {
		t.Fatalf("expected error")
	}
}

func TestPeerRoutingRuleRepo_GetByInterface(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresPeerRoutingRuleRepository(db)

	mock.ExpectQuery(`WHERE server_interface_id = \$1\s+ORDER BY priority ASC`).
		WithArgs(4).
		WillReturnRows(peerRoutingRuleRows())

	list, err := repo.GetByInterface(context.Background(), 4)
	if err != nil {
		t.Fatalf("GetByInterface: %v", err)
	}
	if len(list) != 1 {
		t.Fatalf("expected 1 rule, got %d", len(list))
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestPeerRoutingRuleRepo_GetByInterfaceAndCountry(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresPeerRoutingRuleRepository(db)

	mock.ExpectQuery(`peer_country_code = \$2\s+LIMIT 1`).
		WithArgs(4, "DE").
		WillReturnRows(peerRoutingRuleRows())

	rule, err := repo.GetByInterfaceAndCountry(context.Background(), 4, "DE")
	if err != nil {
		t.Fatalf("GetByInterfaceAndCountry: %v", err)
	}
	if rule == nil {
		t.Fatalf("expected rule")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestPeerRoutingRuleRepo_GetByInterfaceAndPeer(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresPeerRoutingRuleRepository(db)

	mock.ExpectQuery(`peer_id = \$2\s+LIMIT 1`).
		WithArgs(4, 12).
		WillReturnRows(peerRoutingRuleRows())

	rule, err := repo.GetByInterfaceAndPeer(context.Background(), 4, 12)
	if err != nil {
		t.Fatalf("GetByInterfaceAndPeer: %v", err)
	}
	if rule == nil {
		t.Fatalf("expected rule")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestPeerRoutingRuleRepo_GetActiveByCountry(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresPeerRoutingRuleRepository(db)

	mock.ExpectQuery(`peer_country_code = \$2\s+AND enabled = true`).
		WithArgs(4, "DE").
		WillReturnRows(peerRoutingRuleRows())

	rule, err := repo.GetActiveByCountry(context.Background(), 4, "DE")
	if err != nil {
		t.Fatalf("GetActiveByCountry: %v", err)
	}
	if rule == nil {
		t.Fatalf("expected rule")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestPeerRoutingRuleRepo_GetActiveByPeer(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresPeerRoutingRuleRepository(db)

	mock.ExpectQuery(`peer_id = \$2\s+AND enabled = true`).
		WithArgs(4, 12).
		WillReturnRows(peerRoutingRuleRows())

	rule, err := repo.GetActiveByPeer(context.Background(), 4, 12)
	if err != nil {
		t.Fatalf("GetActiveByPeer: %v", err)
	}
	if rule == nil {
		t.Fatalf("expected rule")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestPeerRoutingRuleRepo_Update(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresPeerRoutingRuleRepository(db)

	mock.ExpectExec(`UPDATE peer_routing_rules SET\s+peer_country_code = \$2`).
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := repo.Update(context.Background(), newValidPeerRoutingRule()); err != nil {
		t.Fatalf("Update: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestPeerRoutingRuleRepo_UpdateNotFound(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresPeerRoutingRuleRepository(db)

	mock.ExpectExec(`UPDATE peer_routing_rules SET`).
		WillReturnResult(sqlmock.NewResult(0, 0))

	if err := repo.Update(context.Background(), newValidPeerRoutingRule()); err == nil {
		t.Fatalf("expected not found error")
	}
}

func TestPeerRoutingRuleRepo_UpdatePriority(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresPeerRoutingRuleRepository(db)

	mock.ExpectExec(`UPDATE peer_routing_rules SET priority = \$2`).
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := repo.UpdatePriority(context.Background(), 1, 5); err != nil {
		t.Fatalf("UpdatePriority: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestPeerRoutingRuleRepo_Enable(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresPeerRoutingRuleRepository(db)

	mock.ExpectExec(`UPDATE peer_routing_rules SET enabled = true`).
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := repo.Enable(context.Background(), 1); err != nil {
		t.Fatalf("Enable: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestPeerRoutingRuleRepo_Disable(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresPeerRoutingRuleRepository(db)

	mock.ExpectExec(`UPDATE peer_routing_rules SET enabled = false`).
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := repo.Disable(context.Background(), 1); err != nil {
		t.Fatalf("Disable: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestPeerRoutingRuleRepo_Delete(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresPeerRoutingRuleRepository(db)

	mock.ExpectExec(`DELETE FROM peer_routing_rules WHERE id = \$1`).
		WithArgs(1).
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := repo.Delete(context.Background(), 1); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestPeerRoutingRuleRepo_DeleteNotFound(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresPeerRoutingRuleRepository(db)

	mock.ExpectExec(`DELETE FROM peer_routing_rules WHERE id = \$1`).
		WillReturnResult(sqlmock.NewResult(0, 0))

	if err := repo.Delete(context.Background(), 1); err == nil {
		t.Fatalf("expected not found error")
	}
}

func TestPeerRoutingRuleRepo_DeleteByInterfaceAndType(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresPeerRoutingRuleRepository(db)

	mock.ExpectExec(`DELETE FROM peer_routing_rules WHERE server_interface_id = \$1 AND peer_country_code IS NOT NULL`).
		WithArgs(4).
		WillReturnResult(sqlmock.NewResult(0, 3))

	n, err := repo.DeleteByInterfaceAndType(context.Background(), 4, "country")
	if err != nil {
		t.Fatalf("DeleteByInterfaceAndType: %v", err)
	}
	if n != 3 {
		t.Fatalf("got %d, want 3", n)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestPeerRoutingRuleRepo_DeleteByInterfaceAndTypeInvalid(t *testing.T) {
	db, _ := testutil.NewSQLMock(t)
	repo := NewPostgresPeerRoutingRuleRepository(db)

	if _, err := repo.DeleteByInterfaceAndType(context.Background(), 4, "bogus"); err == nil {
		t.Fatalf("expected invalid rule_type error")
	}
}

func TestPeerRoutingRuleRepo_DeleteByInterface(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresPeerRoutingRuleRepository(db)

	mock.ExpectExec(`DELETE FROM peer_routing_rules WHERE server_interface_id = \$1`).
		WithArgs(4).
		WillReturnResult(sqlmock.NewResult(0, 2))

	n, err := repo.DeleteByInterface(context.Background(), 4)
	if err != nil {
		t.Fatalf("DeleteByInterface: %v", err)
	}
	if n != 2 {
		t.Fatalf("got %d, want 2", n)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestPeerRoutingRuleRepo_CountByInterface(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresPeerRoutingRuleRepository(db)

	mock.ExpectQuery(`SELECT COUNT\(\*\) FROM peer_routing_rules WHERE server_interface_id = \$1`).
		WithArgs(4).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(6))

	n, err := repo.CountByInterface(context.Background(), 4)
	if err != nil {
		t.Fatalf("CountByInterface: %v", err)
	}
	if n != 6 {
		t.Fatalf("got %d, want 6", n)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestPeerRoutingRuleRepo_ListGeoRules(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresPeerRoutingRuleRepository(db)

	mock.ExpectQuery(`peer_country_code IS NOT NULL\s+ORDER BY priority ASC`).
		WithArgs(4).
		WillReturnRows(peerRoutingRuleRows())

	list, err := repo.ListGeoRules(context.Background(), 4)
	if err != nil {
		t.Fatalf("ListGeoRules: %v", err)
	}
	if len(list) != 1 {
		t.Fatalf("expected 1 rule, got %d", len(list))
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestPeerRoutingRuleRepo_ListPeerRules(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresPeerRoutingRuleRepository(db)

	mock.ExpectQuery(`peer_id IS NOT NULL\s+ORDER BY priority ASC`).
		WithArgs(4).
		WillReturnRows(peerRoutingRuleRows())

	list, err := repo.ListPeerRules(context.Background(), 4)
	if err != nil {
		t.Fatalf("ListPeerRules: %v", err)
	}
	if len(list) != 1 {
		t.Fatalf("expected 1 rule, got %d", len(list))
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

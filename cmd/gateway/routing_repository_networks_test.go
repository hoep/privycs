package main

// Tests for the Network CRUD methods on RoutingRepository (the Network
// half of routing_repository.go). The RouteTemplate / AgentGroup methods
// remain in a separate test file.

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/google/uuid"
)

var networkCols = []string{
	"id", "network_name", "network_cidr", "network_type", "location", "description",
	"tags", "is_active", "created_at", "updated_at", "created_by", "updated_by", "metadata", "vlan_id",
}

// ===== CreateNetwork =====

func TestRoutingRepo_CreateNetwork_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newRoutingRepoForTest(t)
	now := time.Now().Truncate(time.Second)
	mock.ExpectQuery(`INSERT INTO networks`).
		WillReturnRows(sqlmock.NewRows([]string{"id", "created_at", "updated_at"}).
			AddRow(uuid.New(), now, now))
	n := &Network{NetworkName: "dev", NetworkCIDR: "10.0.0.0/24", NetworkType: "vpn"}
	if err := r.CreateNetwork(context.Background(), n); err != nil {
		t.Fatal(err)
	}
	if n.ID == uuid.Nil {
		t.Error("ID not set")
	}
	if n.IsActive {
		t.Error("a network created as inactive was saved as active")
	}
	if n.Tags == nil {
		t.Error("Tags should be initialised")
	}
	if n.Metadata == nil {
		t.Error("Metadata should be initialised")
	}
}

func TestRoutingRepo_CreateNetwork_NilDB(t *testing.T) {
	t.Parallel()
	r := &RoutingRepository{connectionPool: &ConnectionPoolManager{currentDB: nil}}
	if err := r.CreateNetwork(context.Background(), &Network{}); err == nil {
		t.Fatal("nil DB should fail")
	}
}

func TestRoutingRepo_CreateNetwork_DBError(t *testing.T) {
	t.Parallel()
	r, mock := newRoutingRepoForTest(t)
	mock.ExpectQuery(`INSERT INTO networks`).WillReturnError(errors.New("boom"))
	if err := r.CreateNetwork(context.Background(), &Network{}); err == nil {
		t.Fatal("expected error")
	}
}

// ===== GetNetworkByID =====

func networkRow() *sqlmock.Rows {
	now := time.Now().Truncate(time.Second)
	return sqlmock.NewRows(networkCols).AddRow(
		uuid.New(), "dev", "10.0.0.0/24", "vpn", "Berlin", "Dev network",
		"{tag1,tag2}", true, now, now, nil, nil, []byte(`{"k":"v"}`), 20,
	)
}

func TestRoutingRepo_GetNetworkByID_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newRoutingRepoForTest(t)
	id := uuid.New()
	mock.ExpectQuery(`FROM networks\s+WHERE id = \$1`).
		WithArgs(id).
		WillReturnRows(networkRow())
	got, err := r.GetNetworkByID(context.Background(), id)
	if err != nil {
		t.Fatal(err)
	}
	if got.NetworkName != "dev" || got.Metadata["k"] != "v" {
		t.Errorf("got %+v", got)
	}
}

func TestRoutingRepo_GetNetworkByID_NotFound(t *testing.T) {
	t.Parallel()
	r, mock := newRoutingRepoForTest(t)
	mock.ExpectQuery(`FROM networks`).WillReturnError(sql.ErrNoRows)
	if _, err := r.GetNetworkByID(context.Background(), uuid.New()); err == nil {
		t.Fatal("expected error")
	}
}

func TestRoutingRepo_GetNetworkByID_BadMetadata(t *testing.T) {
	t.Parallel()
	r, mock := newRoutingRepoForTest(t)
	now := time.Now().Truncate(time.Second)
	mock.ExpectQuery(`FROM networks`).
		WillReturnRows(sqlmock.NewRows(networkCols).AddRow(
			uuid.New(), "x", "10.0.0.0/24", "vpn", nil, nil,
			"{}", true, now, now, nil, nil, []byte(`!!not json!!`), nil,
		))
	if _, err := r.GetNetworkByID(context.Background(), uuid.New()); err == nil {
		t.Fatal("expected unmarshal error")
	}
}

func TestRoutingRepo_GetNetworkByID_NilDB(t *testing.T) {
	t.Parallel()
	r := &RoutingRepository{connectionPool: &ConnectionPoolManager{currentDB: nil}}
	if _, err := r.GetNetworkByID(context.Background(), uuid.New()); err == nil {
		t.Fatal("nil DB should fail")
	}
}

func TestRoutingRepo_GetNetworkByID_DBError(t *testing.T) {
	t.Parallel()
	r, mock := newRoutingRepoForTest(t)
	mock.ExpectQuery(`FROM networks`).WillReturnError(errors.New("boom"))
	if _, err := r.GetNetworkByID(context.Background(), uuid.New()); err == nil {
		t.Fatal("expected error")
	}
}

// ===== GetNetworkByName =====

func TestRoutingRepo_GetNetworkByName_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newRoutingRepoForTest(t)
	mock.ExpectQuery(`FROM networks\s+WHERE network_name`).
		WithArgs("dev").
		WillReturnRows(networkRow())
	got, err := r.GetNetworkByName(context.Background(), "dev")
	if err != nil {
		t.Fatal(err)
	}
	if got.NetworkName != "dev" {
		t.Errorf("got %+v", got)
	}
}

func TestRoutingRepo_GetNetworkByName_NotFound(t *testing.T) {
	t.Parallel()
	r, mock := newRoutingRepoForTest(t)
	mock.ExpectQuery(`FROM networks`).WillReturnError(sql.ErrNoRows)
	if _, err := r.GetNetworkByName(context.Background(), "x"); err == nil {
		t.Fatal("expected error")
	}
}

func TestRoutingRepo_GetNetworkByName_NilDB(t *testing.T) {
	t.Parallel()
	r := &RoutingRepository{connectionPool: &ConnectionPoolManager{currentDB: nil}}
	if _, err := r.GetNetworkByName(context.Background(), "x"); err == nil {
		t.Fatal("nil DB should fail")
	}
}

// ===== UpdateNetwork =====

func TestRoutingRepo_UpdateNetwork_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newRoutingRepoForTest(t)
	now := time.Now().Truncate(time.Second)
	mock.ExpectQuery(`UPDATE networks SET\s+network_name`).
		WillReturnRows(sqlmock.NewRows([]string{"updated_at"}).AddRow(now))
	n := &Network{ID: uuid.New(), NetworkName: "dev2"}
	if err := r.UpdateNetwork(context.Background(), n); err != nil {
		t.Fatal(err)
	}
}

func TestRoutingRepo_UpdateNetwork_NotFound(t *testing.T) {
	t.Parallel()
	r, mock := newRoutingRepoForTest(t)
	mock.ExpectQuery(`UPDATE networks`).WillReturnError(sql.ErrNoRows)
	if err := r.UpdateNetwork(context.Background(), &Network{ID: uuid.New()}); err == nil {
		t.Fatal("expected error")
	}
}

func TestRoutingRepo_UpdateNetwork_DBError(t *testing.T) {
	t.Parallel()
	r, mock := newRoutingRepoForTest(t)
	mock.ExpectQuery(`UPDATE networks`).WillReturnError(errors.New("boom"))
	if err := r.UpdateNetwork(context.Background(), &Network{ID: uuid.New()}); err == nil {
		t.Fatal("expected error")
	}
}

func TestRoutingRepo_UpdateNetwork_NilDB(t *testing.T) {
	t.Parallel()
	r := &RoutingRepository{connectionPool: &ConnectionPoolManager{currentDB: nil}}
	if err := r.UpdateNetwork(context.Background(), &Network{}); err == nil {
		t.Fatal("nil DB should fail")
	}
}

// ===== DeleteNetwork =====

func TestRoutingRepo_DeleteNetwork_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newRoutingRepoForTest(t)
	id := uuid.New()
	mock.ExpectExec(`UPDATE networks SET\s+is_active = FALSE`).
		WithArgs(id).
		WillReturnResult(sqlmock.NewResult(0, 1))
	if err := r.DeleteNetwork(context.Background(), id); err != nil {
		t.Fatal(err)
	}
}

func TestRoutingRepo_DeleteNetwork_NotFound(t *testing.T) {
	t.Parallel()
	r, mock := newRoutingRepoForTest(t)
	mock.ExpectExec(`UPDATE networks`).
		WillReturnResult(sqlmock.NewResult(0, 0))
	if err := r.DeleteNetwork(context.Background(), uuid.New()); err == nil {
		t.Fatal("expected error")
	}
}

func TestRoutingRepo_DeleteNetwork_DBError(t *testing.T) {
	t.Parallel()
	r, mock := newRoutingRepoForTest(t)
	mock.ExpectExec(`UPDATE networks`).WillReturnError(errors.New("boom"))
	if err := r.DeleteNetwork(context.Background(), uuid.New()); err == nil {
		t.Fatal("expected error")
	}
}

func TestRoutingRepo_DeleteNetwork_NilDB(t *testing.T) {
	t.Parallel()
	r := &RoutingRepository{connectionPool: &ConnectionPoolManager{currentDB: nil}}
	if err := r.DeleteNetwork(context.Background(), uuid.New()); err == nil {
		t.Fatal("nil DB should fail")
	}
}

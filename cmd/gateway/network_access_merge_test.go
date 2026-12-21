package main

import (
	"context"
	"testing"
	"time"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
	"github.com/hoep/privycs/pkg/testutil"
)

// A deny from any source wins; before, the first entry won and a group's
// allow could hide a user's deny.
func TestMergeNetworkAccessEntries_DenyWins(t *testing.T) {
	direct := []NetworkAccessSyncEntry{{NetworkCIDR: "10.0.0.0/24", AccessType: "full"}}
	group := []NetworkAccessSyncEntry{{NetworkCIDR: "10.0.1.0/24", AccessType: "full"}}
	matrix := []NetworkAccessSyncEntry{
		{NetworkCIDR: "10.0.0.0/24", AccessType: "deny"},
		{NetworkCIDR: "10.0.1.0/24", AccessType: "ssh_only"},
	}
	got := mergeNetworkAccessEntries(direct, group, matrix)
	if len(got) != 2 {
		t.Fatalf("want 2 entries, got %+v", got)
	}
	if got[0].NetworkCIDR != "10.0.0.0/24" || got[0].AccessType != "deny" {
		t.Errorf("deny must win for 10.0.0.0/24, got %+v", got[0])
	}
	if got[1].AccessType != "full" {
		t.Errorf("among allows the first source wins, got %+v", got[1])
	}
	if out := mergeNetworkAccessEntries(); out == nil || len(out) != 0 {
		t.Errorf("no sources must give an empty, non-nil list, got %#v", out)
	}
}

// The schedule worker re-syncs only when a grant started or expired, and
// keeps its window when the check failed.
func TestGrantScheduleWorker_Check(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	g := &Gateway{dbManager: &DatabaseManager{connectionPool: &ConnectionPoolManager{currentDB: db}}}
	start := time.Now().Add(-time.Minute)
	w := &GrantScheduleWorker{gateway: g, last: start}

	mock.ExpectQuery(`SELECT EXISTS`).WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(false))
	now := time.Now()
	w.check(now)
	if !w.last.Equal(now) {
		t.Errorf("window not advanced after a successful check")
	}

	mock.ExpectQuery(`SELECT EXISTS`).WillReturnError(context.DeadlineExceeded)
	w.check(now.Add(time.Minute))
	if !w.last.Equal(now) {
		t.Errorf("window advanced although the check failed")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

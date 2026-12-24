package repository

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
)

func TestVPNPeerFilterWhere(t *testing.T) {
	t.Parallel()
	where, args := VPNPeerFilter{Since: time.Now(), PeerID: -3, AgentID: "a", InterfaceName: "wg0"}.where()
	if len(args) != 4 || args[1] != -3 || args[2] != "a" || args[3] != "wg0" {
		t.Errorf("%s %v", where, args)
	}
	if where, args := (VPNPeerFilter{}).where(); where != "v.time >= $1" || len(args) != 1 {
		t.Errorf("%s %v", where, args)
	}
}

// Every part reports a failed query and an unreadable row.
func TestVPNPeerQueriesReportErrors(t *testing.T) {
	t.Parallel()
	r, mock := newVPNAnalyticsRepoForTest(t)
	f, ctx := VPNPeerFilter{Tier: "1min"}, context.Background()
	for name, call := range map[string]func() error{
		"totals":  func() error { _, err := r.GetPeerTotals(ctx, f); return err },
		"traffic": func() error { _, err := r.ListPeerTraffic(ctx, f); return err },
		"states":  func() error { _, err := r.ListPeerStates(ctx, f); return err },
		"history": func() error { _, err := r.ListPeerConnections(ctx, f); return err },
	} {
		mock.ExpectQuery(`.`).WillReturnError(errors.New("boom"))
		if call() == nil {
			t.Errorf("%s: a failed query must be an error", name)
		}
		mock.ExpectQuery(`.`).WillReturnRows(sqlmock.NewRows([]string{"x"}).AddRow("y"))
		if call() == nil {
			t.Errorf("%s: an unreadable row must be an error", name)
		}
	}
}

func TestVPNPeerQueriesReadRows(t *testing.T) {
	t.Parallel()
	r, mock := newVPNAnalyticsRepoForTest(t)
	f, ctx, now := VPNPeerFilter{Tier: "1min"}, context.Background(), time.Now()
	mock.ExpectQuery(`.`).WillReturnRows(sqlmock.NewRows([]string{"a", "b", "c", "d", "e"}).AddRow(1, 2, 3, 4.0, 50.0))
	if got, err := r.GetPeerTotals(ctx, f); err != nil || got.TxBytes != 2 || got.ConnectedTimeShare != 50 {
		t.Errorf("%+v %v", got, err)
	}
	mock.ExpectQuery(`.`).WillReturnRows(sqlmock.NewRows([]string{"a", "b", "c"}).AddRow(now, 1, 2))
	if got, err := r.ListPeerTraffic(ctx, f); err != nil || len(got) != 1 || got[0].TxBytes != 2 {
		t.Errorf("%+v %v", got, err)
	}
	mock.ExpectQuery(`.`).WillReturnRows(sqlmock.NewRows([]string{"a", "b", "c", "d", "e", "f", "g", "h"}).AddRow(-7, "n", "tun0", "s", true, 1, 2, nil))
	if got, err := r.ListPeerStates(ctx, f); err != nil || len(got) != 1 || got[0].ID != -7 || got[0].LastSeen != nil {
		t.Errorf("%+v %v", got, err)
	}
	mock.ExpectQuery(`.`).WillReturnRows(sqlmock.NewRows([]string{"a", "b", "c", "d"}).AddRow(now, -7, "n", true))
	if got, err := r.ListPeerConnections(ctx, f); err != nil || len(got) != 1 || !got[0].Connected {
		t.Errorf("%+v %v", got, err)
	}
}

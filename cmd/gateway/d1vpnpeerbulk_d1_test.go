package main

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/hoep/privycs/internal/vpn-service/application/usecases"
)

func TestBulkKeepalives(t *testing.T) {
	if got, ok := bulkKeepalives([]byte(`{"peers":[{"id":1,"persistent_keepalive":0},{"id":2,"persistent_keepalive":25}]}`)); !ok || got[0] != 0 || got[1] != 25 {
		t.Errorf("got %v %v", got, ok)
	}
	for _, body := range []string{
		`{"peers":[]}`,
		`{"peers":[{"id":1}]}`,
		`{"peers":[{"id":1,"persistent_keepalive":25,"peer_name":"x"}]}`,
		`{"peers":[{"id":1,"persistent_keepalive":"x"}]}`,
	} {
		if _, ok := bulkKeepalives([]byte(body)); ok {
			t.Errorf("%s taken for a keepalive-only update", body)
		}
	}
}

func TestRunBulkPeers_ReportsEachFailure(t *testing.T) {
	db, _, err := sqlmock.New() // answers every query with an error
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	id := 1
	g := &Gateway{}
	res := runBulkPeers([]usecases.PeerOperationItem{{ID: &id}, {}}, func(_, peerID int) (string, error) {
		return g.bulkDeletePeer(context.Background(), db, peerID)
	})
	if res.TotalCount != 2 || res.FailureCount != 2 || res.SuccessCount != 0 || res.Results[0].Error == "" || res.Results[1].Error == "" {
		t.Errorf("got %+v", res)
	}
}

package main

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// Saving an OpenVPN source marks each of its twins for one clone redeploy:
// the clones are read-only and an unchanged save left them without what a
// regeneration brings (crl-verify).
func TestRequestOpenVPNTwinRedeploy(t *testing.T) {
	gw, mock := gwWithMockDB(t)
	cols := []string{"id", "source_interface_id", "clone_interface_id", "protocol", "autosync", "last_sync_at", "last_sync_status", "last_sync_detail"}
	mock.ExpectQuery(`FROM interface_twins WHERE protocol = \$1 AND source_interface_id = \$2`).
		WithArgs("openvpn", 20).
		WillReturnRows(sqlmock.NewRows(cols).
			AddRow(18, 20, 1086, "openvpn", true, nil, nil, nil).
			AddRow(26, 20, 2550, "openvpn", true, nil, nil, nil))

	gw.requestOpenVPNTwinRedeploy(context.Background(), 20)

	if !takeTwinRedeploy(18) || !takeTwinRedeploy(26) {
		t.Fatal("both twins of the saved source must be marked")
	}
	if takeTwinRedeploy(18) {
		t.Fatal("a mark is consumed once: one redeploy per save")
	}
	if takeTwinRedeploy(99) {
		t.Fatal("other twins must not be marked")
	}
}

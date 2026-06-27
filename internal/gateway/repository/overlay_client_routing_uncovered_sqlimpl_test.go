package repository

import (
	"context"
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/hoep/privycs/pkg/testutil"
)

// routingRuleCols mirrors the six-column SELECT shared by the per-client
// routing-rule readers in source order.
var routingRuleCols = []string{
	"routing_policy", "round_robin_region", "round_robin_interval_seconds",
	"round_robin_current_index", "routing_provider_peer_id", "peer_name",
}

func scanRoutingRule(row interface {
	Scan(...interface{}) error
}) error {
	var (
		policy, region, providerName string
		interval, idx, providerID    int
	)
	return row.Scan(&policy, &region, &interval, &idx, &providerID, &providerName)
}

// TestOverlayClientRoutingSQL_GetPeerRoutingRuleByOpenVPNRow verifies the
// OpenVPN branch scans the six routing columns.
func TestOverlayClientRoutingSQL_GetPeerRoutingRuleByOpenVPNRow(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	mock.ExpectQuery(`FROM peer_routing_rules prr\s+LEFT JOIN wireguard_peers ep.*WHERE prr.openvpn_client_id = \$1`).
		WithArgs(11).
		WillReturnRows(sqlmock.NewRows(routingRuleCols).
			AddRow("lowest_latency", "eu", 300, 0, 4, "exit-a"))

	if err := scanRoutingRule(NewOverlayClientRoutingSQL(db).GetPeerRoutingRuleByOpenVPNRow(context.Background(), 11)); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestOverlayClientRoutingSQL_GetPeerRoutingRuleByPeerRow verifies the
// WireGuard/default branch scans the six routing columns.
func TestOverlayClientRoutingSQL_GetPeerRoutingRuleByPeerRow(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	mock.ExpectQuery(`FROM peer_routing_rules prr\s+LEFT JOIN wireguard_peers ep.*WHERE prr.peer_id = \$1`).
		WithArgs(22).
		WillReturnRows(sqlmock.NewRows(routingRuleCols).
			AddRow("round_robin", "us", 600, 1, 5, "exit-b"))

	if err := scanRoutingRule(NewOverlayClientRoutingSQL(db).GetPeerRoutingRuleByPeerRow(context.Background(), 22)); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestOverlayClientRoutingSQL_GetBypassNetworkInterfaceIDRow_NoRows verifies the
// pre-delete lookup surfaces sql.ErrNoRows.
func TestOverlayClientRoutingSQL_GetBypassNetworkInterfaceIDRow_NoRows(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	mock.ExpectQuery(`SELECT interface_id FROM overlay_bypass_networks WHERE id = \$1`).
		WithArgs(99).
		WillReturnError(errors.New("no rows"))

	var ifaceID int
	if err := NewOverlayClientRoutingSQL(db).GetBypassNetworkInterfaceIDRow(context.Background(), 99).Scan(&ifaceID); err == nil {
		t.Fatal("expected error")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

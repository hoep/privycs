package main

import (
	"regexp"
	"testing"
	"time"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
)

// A site router can use ONE WireGuard key for its site-to-site tunnel AND for
// the overlay provider exits it serves. The status projection used to skip any
// peer whose key appeared on an overlay_providers interface anywhere, so the
// routing peer's row was never written again and showed "disconnected" while
// the tunnel carried traffic. These tests pin the interface-based decision.

const sharedKeyTestPubKey = "c2hhcmVkLXNpdGUtcm91dGVyLWtleS1mb3ItdGVzdHM9"

func sharedKeyMetric(interfaceName string) []GatewayMessage {
	return []GatewayMessage{{
		Type:      "metrics",
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"metric_type": "agent_metrics",
			"vpn": map[string]interface{}{
				"interfaces": []interface{}{
					map[string]interface{}{
						"name": interfaceName,
						"peers": []interface{}{
							map[string]interface{}{
								"peer_public_key": sharedKeyTestPubKey,
								"handshake_ago":   "54 seconds ago",
								"is_active":       true,
							},
						},
					},
				},
			},
		},
	}}
}

func sharedKeyExpectTimeseries(mock sqlmock.Sqlmock) {
	mock.ExpectBegin()
	mock.ExpectExec("SET LOCAL synchronous_commit").WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectExec("INSERT INTO wireguard_metrics_timeseries").WillReturnResult(sqlmock.NewResult(0, 2))
	mock.ExpectCommit()
}

func sharedKeyAllowS2SReconcile(mock sqlmock.Sqlmock) {
	mock.MatchExpectationsInOrder(false)
	for i := 0; i < 3; i++ {
		mock.ExpectExec("UPDATE site_to_site_links").WillReturnResult(sqlmock.NewResult(0, 0))
	}
}

// GUARANTEE: a routing peer whose key is ALSO the key of a provider exit is
// still updated, scoped to the reporting agent and with provider interfaces
// excluded in SQL. No key-based skip set exists any more; the exclusion lives
// in the interface check and in SQL.
func TestWriteAgentMetricsVPNData_SharedProviderKeyStillUpdatesRoutingPeer(t *testing.T) {
	const agentID = "shared-key-site-agent"
	dmw, mock := mzrWriter(t)

	sharedKeyExpectTimeseries(mock)
	mock.ExpectBegin()
	prep := mock.ExpectPrepare(regexp.QuoteMeta("interface_role IS DISTINCT FROM 'overlay_providers'"))
	prep.ExpectExec().
		WithArgs(true, sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(), sharedKeyTestPubKey, "wg0", agentID).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()
	sharedKeyAllowS2SReconcile(mock)

	if err := dmw.WriteVPNMetrics(agentID, sharedKeyMetric("wg0")); err != nil {
		t.Fatalf("WriteVPNMetrics: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("routing peer with a shared provider key was not updated: %v", err)
	}
}

// GUARANTEE (other direction): a peer on a known overlay provider interface is
// still not written by this projection; its health has its own owner.
func TestWriteAgentMetricsVPNData_OverlayInterfacePeerIsNotUpdated(t *testing.T) {
	const agentID = "shared-key-provider-agent"
	dmw, mock := mzrWriter(t)
	dmw.overlayInterfaceNames["wgVPNProviders1"] = true

	sharedKeyExpectTimeseries(mock)
	sharedKeyAllowS2SReconcile(mock)

	if err := dmw.WriteVPNMetrics(agentID, sharedKeyMetric("wgVPNProviders1")); err != nil {
		t.Fatalf("WriteVPNMetrics: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("expectations: %v", err)
	}
}

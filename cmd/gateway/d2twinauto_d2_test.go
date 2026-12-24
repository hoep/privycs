package main

import (
	"context"
	"testing"
)

// Tests in this file cover twin_autosync.go DB-backed propagation functions
// using Strategy 1 (DB-error path): a sqlmock-backed *DatabaseManager with no
// expectations registered means the first query fails. All four functions
// are void, best-effort, and wrapped in defer/recover, so a passing test
// simply asserts the call completes without panicking.

func D2TwinAutoNewGateway(t *testing.T) *Gateway {
	t.Helper()
	return &Gateway{
		dbManager: newSQLMockDBManager(t),
		agents:    map[string]*AgentConnection{},
	}
}

func TestD2TwinAutoPropagateOpenVPNRevokeToTwinsNoPanic(t *testing.T) {
	g := D2TwinAutoNewGateway(t)
	g.propagateOpenVPNRevokeToTwins(context.Background(), 1)
}

func TestD2TwinAutoPropagateOpenVPNRevokeToTwinsZeroIDNoop(t *testing.T) {
	g := D2TwinAutoNewGateway(t)
	// srcClientID == 0 -> early return before touching the DB.
	g.propagateOpenVPNRevokeToTwins(context.Background(), 0)
}

func TestD2TwinAutoPropagateOpenVPNCRLToTwinsNoPanic(t *testing.T) {
	g := D2TwinAutoNewGateway(t)
	g.propagateOpenVPNCRLToTwins(context.Background(), 1)
}

func TestD2TwinAutoPropagateIPSecCertRevocationToTwinsNoPanic(t *testing.T) {
	g := D2TwinAutoNewGateway(t)
	g.propagateIPSecCertRevocationToTwins(context.Background(), 1, "manual revoke")
}

func TestD2TwinAutoPropagateIPSecCertRegenToTwinsNoPanic(t *testing.T) {
	g := D2TwinAutoNewGateway(t)
	g.propagateIPSecCertRegenToTwins(context.Background(), 1, 1)
}

func TestD2TwinAutoPropagateFunctionsNilDBManagerNoop(t *testing.T) {
	g := &Gateway{agents: map[string]*AgentConnection{}}
	// dbManager is nil for all four -> each returns immediately.
	g.propagateOpenVPNRevokeToTwins(context.Background(), 1)
	g.propagateOpenVPNCRLToTwins(context.Background(), 1)
	g.propagateIPSecCertRevocationToTwins(context.Background(), 1, "reason")
	g.propagateIPSecCertRegenToTwins(context.Background(), 1, 1)
}

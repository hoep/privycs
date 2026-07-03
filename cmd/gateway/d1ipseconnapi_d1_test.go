package main

import (
	"context"
	"testing"
)

// Tests in this file cover ipsec_connections_api.go DB-backed functions using
// Strategy 1 (DB-error path): a sqlmock-backed *DatabaseManager with no
// expectations registered means the first query/exec fails, exercising the
// error-handling code paths.

func D1IpseConnApiNewGateway(t *testing.T) *Gateway {
	t.Helper()
	return &Gateway{dbManager: newSQLMockDBManager(t)}
}

func TestD1IpseConnApiCreateIPSecConnection(t *testing.T) {
	g := D1IpseConnApiNewGateway(t)

	req := &CreateIPSecConnectionRequest{
		InterfaceID:    1,
		ConnectionName: "conn-a",
	}

	conn, err := g.createIPSecConnection(context.Background(), req)
	if err == nil {
		t.Fatal("expected error from createIPSecConnection with no DB expectations, got nil")
	}
	if conn != nil {
		t.Fatalf("expected nil connection on error, got %+v", conn)
	}
}

func TestD1IpseConnApiDeleteIPSecConnection(t *testing.T) {
	g := D1IpseConnApiNewGateway(t)

	if err := g.deleteIPSecConnection(context.Background(), 1); err == nil {
		t.Fatal("expected error from deleteIPSecConnection with no DB expectations, got nil")
	}
}

func TestD1IpseConnApiUpdateIPSecConnectionStatusConnected(t *testing.T) {
	g := D1IpseConnApiNewGateway(t)

	if err := g.updateIPSecConnectionStatus(context.Background(), 1, true); err == nil {
		t.Fatal("expected error from updateIPSecConnectionStatus(connected=true) with no DB expectations, got nil")
	}
}

func TestD1IpseConnApiUpdateIPSecConnectionStatusDisconnected(t *testing.T) {
	g := D1IpseConnApiNewGateway(t)

	if err := g.updateIPSecConnectionStatus(context.Background(), 1, false); err == nil {
		t.Fatal("expected error from updateIPSecConnectionStatus(connected=false) with no DB expectations, got nil")
	}
}

func TestD1IpseConnApiAutoIssueClientCertNoCAID(t *testing.T) {
	g := D1IpseConnApiNewGateway(t)

	iface := &IPSecInterface{}
	conn := &IPSecConnection{ID: 1}

	// iface.CAID is nil -> function returns immediately, no DB access, no panic.
	g.autoIssueClientCert(context.Background(), iface, conn)
}

func TestD1IpseConnApiAutoIssueClientCertCADBError(t *testing.T) {
	g := D1IpseConnApiNewGateway(t)

	caID := 5
	iface := &IPSecInterface{}
	iface.CAID = &caID

	remoteID := "client@example.com"
	conn := &IPSecConnection{ID: 1, RemoteID: &remoteID}

	// caID > 0 and remote_id set -> proceeds to getIPSecCAByID, which fails
	// against the errored mock; function logs a warning and returns. No panic.
	g.autoIssueClientCert(context.Background(), iface, conn)
}

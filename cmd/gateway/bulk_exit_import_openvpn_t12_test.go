package main

// Coverage tests for bulk_exit_import_openvpn.go (Phase T12, batch D).
//
// bulkCreateOpenVPNExit itself needs a live agent WebSocket round-trip
// (SendCommandAndWait) and is left to integration tests; this file targets
// the two helpers it calls that can be driven standalone:
// resolveOpenVPNOverlayProviderID (DB lookup, via sqlmock) and
// buildBulkOpenVPNAuthContent (pure decrypt/fallback logic).

import (
	"context"
	"database/sql"
	"strings"
	"testing"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
	"github.com/hoep/privycs/internal/overlay-service/domain/entities"
)

func t12dBulkGateway(t *testing.T) (*Gateway, sqlmock.Sqlmock) {
	t.Helper()
	dbm, mock := gwcovDBManager(t)
	g := &Gateway{
		dbManager:       dbm,
		agentKeyManager: NewAgentKeyManager(nil, "t12d-bulk-master-key"),
	}
	return g, mock
}

func TestT12D_resolveOpenVPNOverlayProviderID_Success(t *testing.T) {
	t.Parallel()
	g, mock := t12dBulkGateway(t)
	rows := sqlmock.NewRows([]string{"id"}).AddRow(9)
	mock.ExpectQuery(".*").WillReturnRows(rows)

	id, err := g.resolveOpenVPNOverlayProviderID(context.Background(), 3, "agent-1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if id != 9 {
		t.Errorf("providerID = %d, want 9", id)
	}
}

func TestT12D_resolveOpenVPNOverlayProviderID_NoRows(t *testing.T) {
	t.Parallel()
	g, mock := t12dBulkGateway(t)
	mock.ExpectQuery(".*").WillReturnError(sql.ErrNoRows)

	_, err := g.resolveOpenVPNOverlayProviderID(context.Background(), 3, "agent-1")
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !strings.Contains(err.Error(), "no OpenVPN overlay provider found") {
		t.Errorf("error = %v, want it to contain %q", err, "no OpenVPN overlay provider found")
	}
}

func TestT12D_resolveOpenVPNOverlayProviderID_QueryError(t *testing.T) {
	t.Parallel()
	g, mock := t12dBulkGateway(t)
	mock.ExpectQuery(".*").WillReturnError(sql.ErrConnDone)

	_, err := g.resolveOpenVPNOverlayProviderID(context.Background(), 3, "agent-1")
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !strings.Contains(err.Error(), "resolve provider for interface") {
		t.Errorf("error = %v, want it to contain %q", err, "resolve provider for interface")
	}
}

func TestT12D_buildBulkOpenVPNAuthContent(t *testing.T) {
	t.Parallel()
	g, _ := t12dBulkGateway(t)

	encryptedGood, err := g.agentKeyManager.EncryptKey("s3cret")
	if err != nil {
		t.Fatalf("EncryptKey: %v", err)
	}

	cases := []struct {
		name     string
		exit     *entities.OpenVPNOverlayExit
		provider *entities.OpenVPNOverlayProvider
		want     string
	}{
		{
			name:     "exit credentials used when present",
			exit:     withExitAuth("exituser", encryptedGood),
			provider: &entities.OpenVPNOverlayProvider{},
			want:     "exituser\ns3cret\n",
		},
		{
			name:     "falls back to provider credentials",
			exit:     &entities.OpenVPNOverlayExit{},
			provider: withProviderAuth("provuser", encryptedGood),
			want:     "provuser\ns3cret\n",
		},
		{
			name:     "no credentials anywhere yields empty string",
			exit:     &entities.OpenVPNOverlayExit{},
			provider: &entities.OpenVPNOverlayProvider{},
			want:     "",
		},
		{
			name:     "undecryptable exit password yields empty string",
			exit:     withExitAuth("exituser", "not-a-valid-envelope"),
			provider: &entities.OpenVPNOverlayProvider{},
			want:     "",
		},
	}

	for _, c := range cases {
		c := c
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			got := g.buildBulkOpenVPNAuthContent(c.exit, c.provider)
			if got != c.want {
				t.Errorf("buildBulkOpenVPNAuthContent() = %q, want %q", got, c.want)
			}
		})
	}
}

func withExitAuth(user, encPass string) *entities.OpenVPNOverlayExit {
	return &entities.OpenVPNOverlayExit{
		AuthUsername:          &user,
		AuthPasswordEncrypted: &encPass,
	}
}

func withProviderAuth(user, encPass string) *entities.OpenVPNOverlayProvider {
	return &entities.OpenVPNOverlayProvider{
		AuthUsername:          &user,
		AuthPasswordEncrypted: &encPass,
	}
}

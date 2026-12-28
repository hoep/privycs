//go:build integration

package main

import (
	"context"
	"testing"
)

// The expert form's EAP user and actions reach the database, and the start
// command reads the password back.
func TestIPSecEAPAndActionsStored(t *testing.T) {
	g, db := newIntegrationGateway(t)
	ctx := context.Background()
	const agentID = "ipsec-eap-agent"
	if _, err := db.ExecContext(ctx, `INSERT INTO agent_configurations (agent_id, agent_hostname) VALUES ($1, 'eap-host')`, agentID); err != nil {
		t.Fatalf("seed site: %v", err)
	}
	req := eapRequest("roadwarrior", "eap-mschapv2", "device", "long-enough")
	req.AgentID, req.InterfaceName, req.IKEVersion, req.ListenPort = agentID, "ipsec-eap-0", 2, 500
	req.CloseAction = strPtr("trap")
	if err := req.prepareEAP(); err != nil {
		t.Fatalf("prepareEAP: %v", err)
	}
	created, err := g.createIPSecInterface(ctx, req)
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if warning := g.enableIPSecEAP(ctx, req, created); warning != "" {
		t.Fatalf("enableIPSecEAP: %s", warning)
	}
	stored, err := g.getIPSecInterfaceByID(ctx, created.ID)
	if err != nil {
		t.Fatalf("read back: %v", err)
	}
	if !stored.EAPEnabled || stored.AuthMethod != "pubkey" || ptrToString(stored.CloseAction) != "trap" ||
		ptrToString(stored.StartAction) != "none" || ptrToString(stored.DPDAction) != "restart" {
		t.Fatalf("stored eap=%v auth=%s close=%s start=%s dpd=%s", stored.EAPEnabled, stored.AuthMethod,
			ptrToString(stored.CloseAction), ptrToString(stored.StartAction), ptrToString(stored.DPDAction))
	}
	users, err := g.getIPSecEAPUsers(ctx, created.ID)
	if err != nil || len(users) != 1 || users[0].Username != "device" || users[0].PasswordEncrypted != "long-enough" {
		t.Fatalf("EAP users: %d, err=%v", len(users), err)
	}

	// Connections of the site belong to this interface.
	for connection, want := range map[string]string{
		"ipsec-eap-0": "ipsec-eap-0", "ipsec-eap-0-eap": "ipsec-eap-0", "ipsec-eap-0-bypass-x": "ipsec-eap-0",
	} {
		if got := g.ipsecInterfaceOfConnection(ctx, agentID, connection); got != want {
			t.Errorf("%s belongs to %s, want %s", connection, got, want)
		}
	}
	if _, err := db.ExecContext(ctx, `UPDATE ipsec_interfaces SET interface_name = 'office-eap' WHERE id = $1`, created.ID); err != nil {
		t.Fatal(err)
	}
	if got := g.ipsecInterfaceOfConnection(ctx, agentID, "office-eap"); got != "office-eap" {
		t.Errorf("interface office-eap resolved to %s", got)
	}
}

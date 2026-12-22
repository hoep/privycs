//go:build integration

package main

import (
	"context"
	"testing"
)

// A tracked command must persist on a real PostgreSQL. In 0.9.6.55 the INSERT
// column list read "COALESCE(initiated_by_user_id, ”)", a syntax error that
// sqlmock's pattern match accepted: every tracked command (adding a peer, ...)
// failed before it reached the agent.
func TestCommandInsert_PersistsOnRealDatabase(t *testing.T) {
	_, db := newIntegrationGateway(t)
	ct := NewCommandTracker(db)
	defer ct.Stop()

	cmd := NewCommand(CommandTypeInterfaceCreate, CommandPayload{"interface_name": "wg-it"}, "agent-it", "system", "system@privycs.com")
	if err := ct.insertCommandToDB(context.Background(), cmd); err != nil {
		t.Fatalf("insert tracked command: %v", err)
	}
	var user, state string
	if err := db.QueryRow(`SELECT initiated_by_user_id, state FROM commands WHERE id = $1`, cmd.ID).Scan(&user, &state); err != nil {
		t.Fatalf("read back: %v", err)
	}
	if user != "system" || state != string(cmd.State) {
		t.Fatalf("stored user %q state %q", user, state)
	}
}

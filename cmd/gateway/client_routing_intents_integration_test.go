//go:build integration

package main

import (
	"context"
	"testing"
)

func newIntentIntegrationGateway(t *testing.T) (*Gateway, *ClientRoutingIntentsRepository) {
	t.Helper()
	g, db := newIntegrationGateway(t)
	g.connectionPool = g.dbManager.connectionPool
	g.commandTracker = NewCommandTracker(db)
	t.Cleanup(g.commandTracker.Stop)
	repo := g.routingIntentsRepo()
	if repo == nil {
		t.Fatal("no routing intents repository")
	}
	return g, repo
}

func intentAttempts(t *testing.T, g *Gateway, clientID int) int {
	t.Helper()
	var n int
	if err := g.connectionPool.GetDB().QueryRow(
		`SELECT attempts FROM client_routing_intents WHERE client_id = $1`, clientID).Scan(&n); err != nil {
		t.Fatalf("read attempts: %v", err)
	}
	return n
}

// Attempts counts failed dispatches in a row. Before, every successful apply
// added one too, so an intent applied a few hundred times looked exhausted the
// next time it was outstanding and a reconnect dead-lettered it.
func TestRoutingIntentAttempts_SuccessResetsTheCount(t *testing.T) {
	g, repo := newIntentIntegrationGateway(t)
	ctx := context.Background()
	args := map[string]interface{}{"peer_id": 41, "networks": []string{"10.0.0.0/24"}}
	_, hash, _ := hashIntentArgs(args)
	const cmd = "update_peer_bypass_networks"

	for i := 0; i < routingIntentMaxAttempts+2; i++ {
		if err := repo.Record(ctx, "agent-it", 41, "wireguard", cmd, args); err != nil {
			t.Fatalf("record: %v", err)
		}
		if err := repo.MarkApplied(ctx, "agent-it", 41, "wireguard", cmd, hash); err != nil {
			t.Fatalf("applied: %v", err)
		}
	}
	if n := intentAttempts(t, g, 41); n != 0 {
		t.Fatalf("after successful applies attempts = %d, want 0", n)
	}

	// Failures still accumulate while the intent stays outstanding, also when
	// the same intent is recorded again.
	_ = repo.Record(ctx, "agent-it", 41, "wireguard", cmd, args)
	_ = repo.MarkFailed(ctx, "agent-it", 41, "wireguard", cmd, hash, "timed out")
	_ = repo.MarkFailed(ctx, "agent-it", 41, "wireguard", cmd, hash, "timed out")
	_ = repo.Record(ctx, "agent-it", 41, "wireguard", cmd, args)
	if n := intentAttempts(t, g, 41); n != 2 {
		t.Fatalf("outstanding intent attempts = %d, want 2", n)
	}
}

// The hand-over to the dead-letter queue failed on every call with
// dead_letter_queue_command_id_fkey: the entry pointed at a random command id.
func TestRoutingIntentDeadLetter_PersistsOnRealDatabase(t *testing.T) {
	g, repo := newIntentIntegrationGateway(t)
	ctx := context.Background()
	db := g.connectionPool.GetDB()
	args := map[string]interface{}{"peer_id": 42, "networks": []string{"10.0.1.0/24"}}
	_, hash, _ := hashIntentArgs(args)
	const cmd = "update_peer_bypass_networks"
	if err := repo.Record(ctx, "agent-it", 42, "wireguard", cmd, args); err != nil {
		t.Fatalf("record: %v", err)
	}
	for i := 0; i < routingIntentMaxAttempts; i++ {
		_ = repo.MarkFailed(ctx, "agent-it", 42, "wireguard", cmd, hash, "timed out")
	}
	out, err := repo.ListOutstandingForAgent(ctx, "agent-it")
	if err != nil || len(out) != 1 {
		t.Fatalf("outstanding: %v %d", err, len(out))
	}

	if !g.deadLetterRoutingIntent(out[0]) {
		t.Fatal("dead-letter hand-over failed")
	}
	g.markRoutingIntentDeadLettered(out[0])

	var cmdType, state, errMsg string
	if err := db.QueryRow(`SELECT c.command_type, c.state, coalesce(c.error_message, '')
		FROM dead_letter_queue d JOIN commands c ON c.id = d.command_id
		WHERE d.agent_id = 'agent-it'`).Scan(&cmdType, &state, &errMsg); err != nil {
		t.Fatalf("dead-letter entry with its command: %v", err)
	}
	if cmdType != cmd || state != string(CommandStateFailed) || errMsg == "" {
		t.Fatalf("command %q state %q error %q", cmdType, state, errMsg)
	}
	if n := intentAttempts(t, g, 42); n != routingIntentMaxAttempts+1 {
		t.Fatalf("attempts after hand-over = %d, want %d", n, routingIntentMaxAttempts+1)
	}
}

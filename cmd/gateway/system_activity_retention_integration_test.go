//go:build integration

package main

import (
	"context"
	"testing"
)

// Against a REAL PostgreSQL: system_activity_events never had a cleanup. The
// new function removes events older than the 90-day policy and keeps newer
// ones; the cleanup worker calls it as a TABLE-returning function.
func TestCleanupSystemActivityEvents(t *testing.T) {
	_, db := newIntegrationGateway(t)
	ctx := context.Background()
	for id, age := range map[string]string{"old-event": "200 days", "new-event": "10 days"} {
		if _, err := db.ExecContext(ctx, `INSERT INTO system_activity_events (event_id, event_type, event_category, event_timestamp)
			VALUES ($1, 'test', 'service', NOW() - $2::interval)`, id, age); err != nil {
			t.Fatalf("seed %s: %v", id, err)
		}
	}
	var deleted int
	var took string
	if err := db.QueryRowContext(ctx, `SELECT * FROM cleanup_system_activity_events()`).Scan(&deleted, &took); err != nil {
		t.Fatalf("cleanup: %v", err)
	}
	var left []string
	rows, err := db.QueryContext(ctx, `SELECT event_id FROM system_activity_events WHERE event_id IN ('old-event','new-event')`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	for rows.Next() {
		var id string
		_ = rows.Scan(&id)
		left = append(left, id)
	}
	if deleted < 1 || len(left) != 1 || left[0] != "new-event" {
		t.Fatalf("deleted=%d left=%v, want the 200-day event gone and the 10-day event kept", deleted, left)
	}
}

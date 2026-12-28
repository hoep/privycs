//go:build integration

package main

import (
	"context"
	"database/sql"
	"testing"
	"time"
)

// The ban curve has to end at the number of bans that are really running, and
// it can never drop below zero.
func TestDecisionsHistoryFollowsRealBans(t *testing.T) {
	_, db := newIntegrationGateway(t)
	repo := NewCrowdSecRepository(func() *sql.DB { return db })
	now := time.Now().UTC().Truncate(time.Second)
	from := now.Add(-24 * time.Hour)
	insert := func(ip string, active bool, start, expiry, touched time.Time) {
		t.Helper()
		if _, err := db.Exec(`INSERT INTO crowdsec_decisions
			(agent_id, ip_address, decision_type, origin, threat_domain, is_active, created_at, expires_at, updated_at)
			VALUES ('hist-agent', $1, 'ban', 'crowdsec', 'RECONNAISSANCE', $2, $3, $4, $5)`,
			ip, active, start, expiry, touched); err != nil {
			t.Fatalf("insert %s: %v", ip, err)
		}
	}
	old := now.Add(-72 * time.Hour)
	// three ran out during the range, one was lifted early, two are running,
	// one of them runs out right after the range
	insert("192.0.2.1", false, old, now.Add(-20*time.Hour), now.Add(-20*time.Hour))
	insert("192.0.2.2", false, old, now.Add(-12*time.Hour), now.Add(-12*time.Hour))
	insert("192.0.2.3", false, now.Add(-10*time.Hour), now.Add(-6*time.Hour), now.Add(-6*time.Hour))
	insert("192.0.2.4", false, old, now.Add(48*time.Hour), now.Add(-3*time.Hour))
	insert("192.0.2.5", true, old, now.Add(48*time.Hour), old)
	insert("192.0.2.6", true, now.Add(-2*time.Hour), now.Add(time.Minute), now)

	history, err := repo.GetDecisionsHistoryByOrigin(context.Background(), from, now, "1d", "", "hist-agent")
	if err != nil {
		t.Fatal(err)
	}
	if len(history) != 97 {
		t.Fatalf("points: %d", len(history))
	}
	at := func(ago time.Duration) int {
		i := int((24*time.Hour - ago) / (15 * time.Minute))
		return history[i]["active_bans"].(int)
	}
	for ago, want := range map[time.Duration]int{
		23 * time.Hour: 4, 15 * time.Hour: 3, 8 * time.Hour: 3, 4 * time.Hour: 2, 150 * time.Minute: 1, 0: 2,
	} {
		if got := at(ago); got != want {
			t.Errorf("%v ago: %d bans, want %d", ago, got, want)
		}
	}
	for _, point := range history {
		if point["active_bans"].(int) < 0 || point["reconnaissance"].(int) != point["active_bans"].(int) {
			t.Fatalf("inconsistent point: %v", point)
		}
	}
	if filtered, err := repo.GetDecisionsHistoryByOrigin(context.Background(), from, now, "1d", "suricata", ""); err != nil || filtered[0]["active_bans"] != 0 {
		t.Errorf("origin filter: %v %v", err, filtered[0])
	}
}

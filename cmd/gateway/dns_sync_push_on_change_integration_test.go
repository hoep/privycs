//go:build integration

package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/hoep/privycs/internal/gateway/repository"
)

// TestDNSSyncPullPushesOnlyOnChange pins against a REAL PostgreSQL (merged
// set via DISTINCT ON + domain-routing exclusion) that a source pull pushes
// the DNS config to the agent only when the merged record set changed. Every
// push rewrites the site's DNS config; an hourly AdGuard pull without changes
// used to restart CoreDNS and dnsmasq on every site each time.
func TestDNSSyncPullPushesOnlyOnChange(t *testing.T) {
	g, db := newIntegrationGateway(t)
	ctx := context.Background()
	const agentID = "dns-pull-agent-01"
	if _, err := db.ExecContext(ctx, `INSERT INTO agent_configurations (agent_id, agent_hostname) VALUES ($1, $2)`, agentID, "dns-pull-host"); err != nil {
		t.Fatalf("seed agent: %v", err)
	}

	var mu sync.Mutex
	rewrites := []map[string]string{{"domain": "nas.home.test", "answer": "192.0.2.10"}}
	adguard := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		_ = json.NewEncoder(w).Encode(rewrites)
	}))
	t.Cleanup(adguard.Close)

	var sourceID int
	if err := db.QueryRowContext(ctx, `INSERT INTO dns_sync_sources (agent_id, type, url) VALUES ($1, 'adguard', $2) RETURNING id`, agentID, adguard.URL).Scan(&sourceID); err != nil {
		t.Fatalf("seed source: %v", err)
	}

	var pushes atomic.Int32
	orig := pushDNSConfigAfterSourcePull
	t.Cleanup(func() { pushDNSConfigAfterSourcePull = orig })
	pushDNSConfigAfterSourcePull = func(*Gateway, string) error { pushes.Add(1); return nil }

	pull := func() {
		t.Helper()
		src := repository.DNSSyncSource{ID: sourceID, AgentID: agentID, Type: "adguard", URL: adguard.URL}
		if _, err := g.pullDNSSyncSource(ctx, src); err != nil {
			t.Fatalf("pull: %v", err)
		}
	}
	waitPushes := func(want int32) {
		t.Helper()
		deadline := time.Now().Add(2 * time.Second)
		for pushes.Load() < want && time.Now().Before(deadline) {
			time.Sleep(20 * time.Millisecond)
		}
		time.Sleep(100 * time.Millisecond) // a stray extra push would land here
		if got := pushes.Load(); got != want {
			t.Fatalf("pushes = %d, want %d", got, want)
		}
	}

	pull() // first pull: new record -> push
	waitPushes(1)
	pull() // same records -> no push
	waitPushes(1)

	mu.Lock()
	rewrites = []map[string]string{{"domain": "nas.home.test", "answer": "192.0.2.11"}}
	mu.Unlock()
	pull() // changed answer -> push
	waitPushes(2)
}

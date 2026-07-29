package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// A single dashboard opens several WebSocket streams from one IP, each its own
// BrowserClient. The endpoint must aggregate by IP so each dashboard appears
// once: authenticated if any stream is (with that email), earliest handshake as
// the session start.
func TestHandleListDashboardClients_DedupByIP(t *testing.T) {
	now := time.Now()
	g := &Gateway{
		browserClients: map[*BrowserClient]bool{
			// Three streams from one dashboard at 1.2.3.4: two authenticated,
			// one still handshaking. Earliest is -3m.
			{authenticated: true, clientID: "admin@example.com", ip: "1.2.3.4", connectedAt: now.Add(-3 * time.Minute)}: true,
			{authenticated: true, clientID: "admin@example.com", ip: "1.2.3.4", connectedAt: now.Add(-2 * time.Minute)}: true,
			{authenticated: false, clientID: "", ip: "1.2.3.4", connectedAt: now.Add(-1 * time.Minute)}:                 true,
			// A separate dashboard at another IP.
			{authenticated: true, clientID: "ops@example.com", ip: "5.6.7.8", connectedAt: now.Add(-90 * time.Second)}: true,
		},
	}

	req := httptest.NewRequest(http.MethodGet, "/api/v1/admin/dashboard-clients", nil)
	w := httptest.NewRecorder()
	g.handleListDashboardClients(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", w.Code)
	}
	var resp struct {
		Count         int                   `json:"count"`
		Authenticated int                   `json:"authenticated"`
		Clients       []DashboardClientInfo `json:"clients"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v (%s)", err, w.Body.String())
	}

	// Two IPs -> two rows, not four.
	if resp.Count != 2 || len(resp.Clients) != 2 {
		t.Fatalf("expected 2 deduped rows, got count=%d rows=%d", resp.Count, len(resp.Clients))
	}
	if resp.Authenticated != 2 {
		t.Errorf("authenticated = %d, want 2 (both IPs have an authenticated stream)", resp.Authenticated)
	}

	byIP := map[string]DashboardClientInfo{}
	for _, c := range resp.Clients {
		if _, dup := byIP[c.IP]; dup {
			t.Fatalf("IP %s appeared more than once", c.IP)
		}
		byIP[c.IP] = c
	}

	// 1.2.3.4 must be authenticated with the authed email and the EARLIEST time.
	row := byIP["1.2.3.4"]
	if !row.Authenticated || row.Email != "admin@example.com" {
		t.Errorf("1.2.3.4 row = %+v, want authenticated admin@example.com", row)
	}
	wantSince := now.Add(-3 * time.Minute).UTC().Format(time.RFC3339)
	if row.ConnectedSince != wantSince {
		t.Errorf("1.2.3.4 connected_since = %q, want earliest %q", row.ConnectedSince, wantSince)
	}
}

// An empty registry returns an empty list and zero counts (never null).
func TestHandleListDashboardClients_Empty(t *testing.T) {
	g := &Gateway{browserClients: map[*BrowserClient]bool{}}
	req := httptest.NewRequest(http.MethodGet, "/api/v1/admin/dashboard-clients", nil)
	w := httptest.NewRecorder()
	g.handleListDashboardClients(w, req)

	var resp struct {
		Count   int                   `json:"count"`
		Clients []DashboardClientInfo `json:"clients"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if resp.Count != 0 || len(resp.Clients) != 0 {
		t.Errorf("empty registry must yield 0 rows, got %d", resp.Count)
	}
}

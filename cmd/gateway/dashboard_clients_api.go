package main

import (
	"net/http"
	"sort"
	"time"
)

// DashboardClientInfo describes one connected browser (dashboard) WebSocket
// client, for the admin "who is receiving live updates" diagnostic.
type DashboardClientInfo struct {
	Email          string `json:"email"`
	Authenticated  bool   `json:"authenticated"`
	IP             string `json:"ip"`
	ConnectedSince string `json:"connected_since"`
}

// handleListDashboardClients returns the browser (dashboard) WebSocket clients
// currently connected to this gateway. Only authenticated clients receive live
// broadcasts; a client's email is known once it authenticates (via the httpOnly
// auth-token cookie carried on the same-origin upgrade). Admin-only.
func (g *Gateway) handleListDashboardClients(w http.ResponseWriter, r *http.Request) {
	// A single dashboard tab opens several WebSocket streams (metrics, activity,
	// ...), each registered as its own browserClient. Aggregate by source IP so
	// each dashboard appears once: authenticated if ANY of its streams is, using
	// that stream's email, and the EARLIEST handshake as the session start.
	type ipAgg struct {
		email         string
		authenticated bool
		connectedAt   time.Time
	}
	byIP := make(map[string]*ipAgg)

	g.browserClientsMutex.RLock()
	for c := range g.browserClients {
		a := byIP[c.ip]
		if a == nil {
			a = &ipAgg{}
			byIP[c.ip] = a
		}
		if c.authenticated {
			a.authenticated = true
			if a.email == "" {
				a.email = c.clientID
			}
		}
		if !c.connectedAt.IsZero() && (a.connectedAt.IsZero() || c.connectedAt.Before(a.connectedAt)) {
			a.connectedAt = c.connectedAt
		}
	}
	g.browserClientsMutex.RUnlock()

	clients := make([]DashboardClientInfo, 0, len(byIP))
	authed := 0
	for ip, a := range byIP {
		if a.authenticated {
			authed++
		}
		since := ""
		if !a.connectedAt.IsZero() {
			since = a.connectedAt.UTC().Format(time.RFC3339)
		}
		clients = append(clients, DashboardClientInfo{
			Email:          a.email,
			Authenticated:  a.authenticated,
			IP:             ip,
			ConnectedSince: since,
		})
	}

	// Newest session first, stable for a readable list.
	sort.Slice(clients, func(i, j int) bool {
		return clients[i].ConnectedSince > clients[j].ConnectedSince
	})

	respondWithJSON(w, http.StatusOK, map[string]interface{}{
		"count":         len(clients),
		"authenticated": authed,
		"clients":       clients,
	})
}

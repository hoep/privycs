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
	g.browserClientsMutex.RLock()
	clients := make([]DashboardClientInfo, 0, len(g.browserClients))
	authed := 0
	for c := range g.browserClients {
		email := ""
		if c.authenticated {
			email = c.clientID
			authed++
		}
		since := ""
		if !c.connectedAt.IsZero() {
			since = c.connectedAt.UTC().Format(time.RFC3339)
		}
		clients = append(clients, DashboardClientInfo{
			Email:          email,
			Authenticated:  c.authenticated,
			IP:             c.ip,
			ConnectedSince: since,
		})
	}
	g.browserClientsMutex.RUnlock()

	// Newest connection first, stable for a readable list.
	sort.Slice(clients, func(i, j int) bool {
		return clients[i].ConnectedSince > clients[j].ConnectedSince
	})

	respondWithJSON(w, http.StatusOK, map[string]interface{}{
		"count":         len(clients),
		"authenticated": authed,
		"clients":       clients,
	})
}

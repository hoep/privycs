package main

import (
	"context"
	"net/http"
	"time"

	"github.com/gorilla/mux"
)

// Operator view of clients that are not running the routing and access rules
// they were promised.
//
// A client with an outstanding intent looks perfectly healthy everywhere else:
// the tunnel is up, the session is listed, traffic flows. What it does NOT have
// is the bypass or access rules the gateway believes it has. That gap used to be
// invisible, which is why it could persist unnoticed after a restart.

// RoutingIntentView is one degraded client as the dashboard shows it.
type RoutingIntentView struct {
	AgentID     string    `json:"agent_id"`
	ClientID    int       `json:"client_id"`
	Protocol    string    `json:"protocol"`
	Command     string    `json:"command"`
	DesiredAt   time.Time `json:"desired_at"`
	Attempts    int       `json:"attempts"`
	LastError   string    `json:"last_error,omitempty"`
	AgentOnline bool      `json:"agent_online"`
}

// HandleGetOutstandingRoutingIntents answers with every client still owed its
// rules, newest information first.
//
// agent_online is included because it decides what an operator should do: an
// offline agent settles its debt by itself on reconnect, whereas an outstanding
// intent for a CONNECTED agent means delivery is genuinely stuck and needs
// looking at.
func (g *Gateway) HandleGetOutstandingRoutingIntents(w http.ResponseWriter, r *http.Request) {
	repo := g.routingIntentsRepo()
	if repo == nil {
		respondWithJSON(w, http.StatusOK, map[string]interface{}{
			"total": 0, "intents": []RoutingIntentView{},
		})
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	total, err := repo.CountOutstanding(ctx, "")
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to count outstanding routing intents", err)
		return
	}
	intents, err := repo.ListOutstandingAll(ctx, 50)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to list outstanding routing intents", err)
		return
	}

	views := make([]RoutingIntentView, 0, len(intents))
	for i := range intents {
		it := intents[i]
		views = append(views, RoutingIntentView{
			AgentID:     it.AgentID,
			ClientID:    it.ClientID,
			Protocol:    it.ClientProtocol,
			Command:     it.Command,
			DesiredAt:   it.DesiredAt,
			Attempts:    it.Attempts,
			LastError:   it.LastError,
			AgentOnline: g.GetAgentByID(it.AgentID) != nil,
		})
	}

	respondWithJSON(w, http.StatusOK, map[string]interface{}{
		"total":   total,
		"shown":   len(views),
		"intents": views,
	})
}

// RegisterRoutingIntentsRoutes exposes the operator view. Admin-only: it names
// clients and agents and quotes agent error text.
func (g *Gateway) RegisterRoutingIntentsRoutes(router *mux.Router, authMiddleware *AuthMiddleware) {
	router.HandleFunc("/api/v1/routing-intents/outstanding",
		authMiddleware.CORSMiddleware(
			authMiddleware.RequireAdmin(g.HandleGetOutstandingRoutingIntents)),
	).Methods("GET", "OPTIONS")
}

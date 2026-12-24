package main

import (
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/mux"

	"github.com/hoep/privycs/pkg/logger"
)

type linkedTV struct {
	ID         string     `json:"id"`
	Name       string     `json:"name"`
	LinkedAt   time.Time  `json:"linked_at"`
	LastUsedAt *time.Time `json:"last_used_at"`
}

// HandleSelfTVs lists the TVs the user has linked. Each has its own key.
func (g *Gateway) HandleSelfTVs(w http.ResponseWriter, r *http.Request) {
	claims, ok := GetUserClaims(r)
	if !ok {
		respondWithError(w, http.StatusUnauthorized, "Unauthorized", nil)
		return
	}
	tvs, err := g.linkedTVs(r, claims.UserID)
	if err != nil {
		logger.Error("TVs of user %s could not be read: %v", claims.UserID, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to load the linked TVs", nil)
		return
	}
	respondWithJSON(w, http.StatusOK, map[string]interface{}{"success": true, "tvs": tvs})
}

func (g *Gateway) linkedTVs(r *http.Request, userID string) ([]linkedTV, error) {
	keys, err := listAPIKeysByUser(r.Context(), g.connectionPool.GetDB(), userID)
	if err != nil {
		return nil, err
	}
	tvs := []linkedTV{}
	for _, key := range keys {
		if hasScope(key.Scopes, "tv") && key.RevokedAt == nil {
			tvs = append(tvs, linkedTV{ID: key.ID, Name: key.Name, LinkedAt: key.CreatedAt, LastUsedAt: key.LastUsedAt})
		}
	}
	return tvs, nil
}

// HandleSelfUnlinkTV takes the access of one of the user's own TVs away.
func (g *Gateway) HandleSelfUnlinkTV(w http.ResponseWriter, r *http.Request) {
	claims, ok := GetUserClaims(r)
	if !ok {
		respondWithError(w, http.StatusUnauthorized, "Unauthorized", nil)
		return
	}
	id := mux.Vars(r)["id"]
	if _, err := uuid.Parse(id); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid TV ID", nil)
		return
	}
	tvs, err := g.linkedTVs(r, claims.UserID)
	if err != nil {
		logger.Error("TVs of user %s could not be read: %v", claims.UserID, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to load the linked TVs", nil)
		return
	}
	for _, tv := range tvs {
		if tv.ID != id {
			continue
		}
		if err := revokeAPIKey(r.Context(), g.connectionPool.GetDB(), id, claims.UserID, false); err != nil {
			logger.Error("TV %s of user %s could not be unlinked: %v", id, claims.UserID, err)
			respondWithError(w, http.StatusInternalServerError, "Failed to unlink the TV", nil)
			return
		}
		logger.Info("[TVEnroll] user=%s unlinked %s", claims.UserID, tv.Name)
		respondWithJSON(w, http.StatusOK, map[string]interface{}{"success": true, "message": "TV unlinked"})
		return
	}
	respondWithError(w, http.StatusNotFound, "TV not found", nil)
}

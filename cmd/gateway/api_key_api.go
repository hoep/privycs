package main

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/gorilla/mux"
	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"
)

// HandleCreateAPIKey creates a new API key for the authenticated user
func (g *Gateway) HandleCreateAPIKey(w http.ResponseWriter, r *http.Request) {
	claims, ok := GetUserClaims(r)
	if !ok {
		respondWithError(w, http.StatusUnauthorized, "Authentication required", nil)
		return
	}

	var req APIKeyCreateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	// Validate name
	if req.Name == "" {
		respondWithError(w, http.StatusBadRequest, "API key name is required", nil)
		return
	}

	if len(req.Name) > 255 {
		respondWithError(w, http.StatusBadRequest, "API key name must not exceed 255 characters", nil)
		return
	}

	// A key must not mint keys: a leaked key could otherwise create a
	// stronger one that never expires and survives revoking the original.
	if claims.SecurityLevel == "api_key" {
		respondWithError(w, http.StatusForbidden, "API keys cannot create API keys; sign in to create one", nil)
		return
	}

	// Validate scopes
	validScopes := map[string]bool{"read": true, "write": true, "admin": true}
	for _, scope := range req.Scopes {
		if !validScopes[scope] {
			respondWithError(w, http.StatusBadRequest, "Invalid scope: "+scope+". Valid scopes: read, write, admin", nil)
			return
		}
	}

	// Only admin users can create keys with admin scope
	if claims.Role != "admin" {
		for _, scope := range req.Scopes {
			if scope == "admin" {
				respondWithError(w, http.StatusForbidden, "Only admin users can create API keys with admin scope", nil)
				return
			}
		}
	}

	// Default scopes to read if empty
	if len(req.Scopes) == 0 {
		req.Scopes = []string{"read"}
	}

	// Determine target user: admin can create keys for other users
	targetUserID := claims.UserID
	if req.UserID != "" && req.UserID != claims.UserID {
		if claims.Role != "admin" {
			respondWithError(w, http.StatusForbidden, "Only admin users can create API keys for other users", nil)
			return
		}
		// Verify target user exists
		exists, err := repository.NewUserSQL(g.connectionPool.GetDB()).ActiveUserExists(r.Context(), req.UserID)
		if err != nil || !exists {
			respondWithError(w, http.StatusBadRequest, "Target user not found or inactive", nil)
			return
		}
		targetUserID = req.UserID
	}

	// Calculate expiry
	var expiresAt *time.Time
	if req.ExpiresInDays != nil && *req.ExpiresInDays > 0 {
		t := time.Now().Add(time.Duration(*req.ExpiresInDays) * 24 * time.Hour)
		expiresAt = &t
	}

	// Generate API key
	plaintext, prefix, keyHash, err := generateAPIKey()
	if err != nil {
		logger.Info("[APIKeys] Failed to generate API key: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to generate API key", nil)
		return
	}

	// Store in database
	db := g.connectionPool.GetDB()
	apiKey, err := createAPIKey(r.Context(), db, targetUserID, req.Name, prefix, keyHash, req.Scopes, expiresAt)
	if err != nil {
		logger.Info("[APIKeys] Failed to create API key for user %s: %v", targetUserID, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to create API key", nil)
		return
	}

	logger.Info("[APIKeys] API key created: id=%s prefix=%s user=%s name=%s (by %s)", apiKey.ID, prefix, targetUserID, req.Name, claims.Email)

	// Return response with full key (only time the full key is shown)
	response := APIKeyCreateResponse{
		Success:   true,
		Key:       plaintext,
		ID:        apiKey.ID,
		Name:      apiKey.Name,
		Prefix:    apiKey.KeyPrefix,
		Scopes:    apiKey.Scopes,
		ExpiresAt: apiKey.ExpiresAt,
	}

	respondWithJSON(w, http.StatusCreated, response)
}

// HandleListAPIKeys lists API keys for the authenticated user (admin sees all)
func (g *Gateway) HandleListAPIKeys(w http.ResponseWriter, r *http.Request) {
	claims, ok := GetUserClaims(r)
	if !ok {
		respondWithError(w, http.StatusUnauthorized, "Authentication required", nil)
		return
	}

	db := g.connectionPool.GetDB()

	var keys []*APIKey
	var err error

	scopes, isKey := apiKeyScopesFromContext(r.Context())
	if claims.Role == "admin" && (!isKey || hasScope(scopes, apiKeyScopeAdmin)) {
		keys, err = listAllAPIKeys(r.Context(), db)
	} else {
		keys, err = listAPIKeysByUser(r.Context(), db, claims.UserID)
	}

	if err != nil {
		logger.Info("[APIKeys] Failed to list API keys for user %s: %v", claims.UserID, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to list API keys", nil)
		return
	}

	if keys == nil {
		keys = []*APIKey{}
	}

	respondWithJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"keys":    keys,
	})
}

// HandleRevokeAPIKey revokes (soft-deletes) an API key
func (g *Gateway) HandleRevokeAPIKey(w http.ResponseWriter, r *http.Request) {
	claims, ok := GetUserClaims(r)
	if !ok {
		respondWithError(w, http.StatusUnauthorized, "Authentication required", nil)
		return
	}

	vars := mux.Vars(r)
	keyID := vars["id"]
	if keyID == "" {
		respondWithError(w, http.StatusBadRequest, "API key ID is required", nil)
		return
	}

	db := g.connectionPool.GetDB()
	isAdmin := claims.Role == "admin"

	if err := revokeAPIKey(r.Context(), db, keyID, claims.UserID, isAdmin); err != nil {
		logger.Info("[APIKeys] Failed to revoke API key %s for user %s: %v", keyID, claims.UserID, err)
		respondWithError(w, http.StatusNotFound, "API key not found or already revoked", nil)
		return
	}

	logger.Info("[APIKeys] API key revoked: id=%s by user=%s", keyID, claims.UserID)

	respondWithJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"message": "API key revoked successfully",
	})
}

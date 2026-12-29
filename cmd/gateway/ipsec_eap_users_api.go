package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/gorilla/mux"
	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/internal/gateway/services"
	"github.com/hoep/privycs/pkg/logger"
	"github.com/lib/pq"
)

// IPSec EAP user management (Windows IKEv2 EAP-MSCHAPv2 clients), split out
// of ipsec_interfaces_api.go for cohesion. Pure relocation -- same package,
// no logic change.

// ============================================================================
// EAP User Management (for Windows IKEv2 EAP-MSCHAPv2 clients)
// ============================================================================

// getIPSecEAPUsers returns all enabled EAP users for a given interface.
// Used internally by Start/Restart handlers to include credentials in agent commands.
func (g *Gateway) getIPSecEAPUsers(ctx context.Context, interfaceID int) ([]IPSecEAPUser, error) {
	var users []IPSecEAPUser
	rows, err := repository.NewIPSecSQL(g.dbManager.GetDB()).QueryEAPUsersByInterfaceID(ctx, interfaceID)
	if err = readRows(rows, err, func() error {
		var u IPSecEAPUser
		var pw EncryptedString
		if err := rows.Scan(&u.ID, &u.InterfaceID, &u.Username, &pw, &u.Enabled, &u.CreatedAt, &u.UpdatedAt); err != nil {
			return err
		}
		// password_encrypted decrypted transparently (tolerant of legacy plaintext)
		u.PasswordEncrypted = pw.String()
		users = append(users, u)
		return nil
	}); err != nil {
		return nil, fmt.Errorf("EAP users of interface %d: %w", interfaceID, err)
	}
	return users, nil
}

// HandleListIPSecEAPUsers returns all EAP users for a given interface.
// GET /api/v1/ipsec/interfaces/{id}/eap-users
func (g *Gateway) HandleListIPSecEAPUsers(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	interfaceID, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid interface ID", nil)
		return
	}

	// Verify interface exists
	_, err = g.getIPSecInterfaceByID(r.Context(), interfaceID)
	if err == sql.ErrNoRows {
		respondWithError(w, http.StatusNotFound, "Interface not found", nil)
		return
	}
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to retrieve interface", nil)
		return
	}

	db := g.dbManager.GetDB()
	rows, err := db.QueryContext(r.Context(), `
		SELECT id, interface_id, username, enabled, created_at, updated_at
		FROM ipsec_eap_users
		WHERE interface_id = $1
		ORDER BY username
	`, interfaceID)
	if err != nil {
		logger.Error("Failed to list EAP users: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to list EAP users", nil)
		return
	}
	defer rows.Close()

	type eapUserResponse struct {
		ID          int       `json:"id"`
		InterfaceID int       `json:"interface_id"`
		Username    string    `json:"username"`
		Enabled     bool      `json:"enabled"`
		CreatedAt   time.Time `json:"created_at"`
		UpdatedAt   time.Time `json:"updated_at"`
	}

	var users []eapUserResponse
	for rows.Next() {
		var u eapUserResponse
		if err := rows.Scan(&u.ID, &u.InterfaceID, &u.Username, &u.Enabled, &u.CreatedAt, &u.UpdatedAt); err != nil {
			logger.Warning("Failed to scan EAP user: %v", err)
			continue
		}
		users = append(users, u)
	}
	if err := rows.Err(); err != nil {
		logger.Error("Failed to list EAP users: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to list EAP users", nil)
		return
	}

	if users == nil {
		users = []eapUserResponse{}
	}

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, map[string]interface{}{
		"users": users,
		"total": len(users),
	})
}

// HandleCreateIPSecEAPUser creates a new EAP user for a given interface.
// POST /api/v1/ipsec/interfaces/{id}/eap-users
func (g *Gateway) HandleCreateIPSecEAPUser(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	interfaceID, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid interface ID", nil)
		return
	}

	var req CreateIPSecEAPUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}

	// Validate
	if ve := services.ValidateIPSecEAPUserCreate(req.Username, req.Password); ve != nil {
		respondWithError(w, http.StatusBadRequest, ve.Msg, nil)
		return
	}

	// Verify interface exists
	existing, err := g.getIPSecInterfaceByID(r.Context(), interfaceID)
	if err == sql.ErrNoRows {
		respondWithError(w, http.StatusNotFound, "Interface not found", nil)
		return
	}
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to retrieve interface", nil)
		return
	}

	// Store password (EAP-MSCHAPv2 requires plaintext password for NTLM hash computation)
	userID, err := repository.NewIPSecSQL(g.dbManager.GetDB()).InsertEAPUser(r.Context(), interfaceID, req.Username, EncryptedString(req.Password))
	if err != nil {
		if pqErr, ok := err.(*pq.Error); ok && pqErr.Code == "23505" {
			respondWithError(w, http.StatusConflict, fmt.Sprintf("User '%s' already exists for this interface", req.Username), nil)
			return
		}
		logger.Error("Failed to create EAP user: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to create EAP user", nil)
		return
	}

	logger.Info("Created EAP user '%s' (id=%d) for IPSec interface %s (id=%d)", req.Username, userID, existing.InterfaceName, interfaceID)
	g.ensureEAPClients(r.Context(), interfaceID)
	message := "EAP user created."
	if err := g.applyEAPUserChange(r.Context(), interfaceID); err != nil {
		logger.Warning("EAP user '%s': the site does not know it yet: %v", req.Username, err)
		message = "EAP user created. Restart the interface to apply changes."
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	g.respondJSON(w, map[string]interface{}{
		"id":           userID,
		"interface_id": interfaceID,
		"username":     req.Username,
		"enabled":      true,
		"message":      message,
	})
}

// HandleDeleteIPSecEAPUser deletes an EAP user.
// DELETE /api/v1/ipsec/eap-users/{id}
func (g *Gateway) HandleDeleteIPSecEAPUser(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	userID, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid user ID", nil)
		return
	}

	db := g.dbManager.GetDB()

	// Check user exists and get interface info for logging
	var username string
	var interfaceID int
	err = db.QueryRowContext(r.Context(),
		"SELECT username, interface_id FROM ipsec_eap_users WHERE id = $1", userID,
	).Scan(&username, &interfaceID)
	if err == sql.ErrNoRows {
		respondWithError(w, http.StatusNotFound, "EAP user not found", nil)
		return
	}
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to retrieve EAP user", nil)
		return
	}

	repo := repository.NewIPSecSQL(db)
	connID, err := repo.FindClientOfEAPUser(r.Context(), userID)
	if err != nil {
		logger.Error("Failed to look up the client of EAP user %d: %v", userID, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to delete EAP user", nil)
		return
	}
	if connID != 0 {
		// The client signs in with this user only: both go, and its session ends.
		if err := g.removeIPSecClient(r.Context(), connID); err != nil {
			respondIPSecClientNotRemoved(w, connID, err)
			return
		}
	} else {
		if err := repo.DeleteEAPUser(r.Context(), userID); err != nil {
			logger.Error("Failed to delete EAP user %d: %v", userID, err)
			respondWithError(w, http.StatusInternalServerError, "Failed to delete EAP user", nil)
			return
		}
		if err := g.applyEAPUserChange(r.Context(), interfaceID); err != nil {
			logger.Warning("EAP user '%s' deleted, but the site still accepts it until the interface is deployed again: %v", username, err)
		}
	}

	logger.Info("Deleted EAP user '%s' (id=%d) from interface %d", username, userID, interfaceID)
	w.WriteHeader(http.StatusNoContent)
}

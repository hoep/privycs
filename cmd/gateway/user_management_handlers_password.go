package main

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"github.com/gorilla/mux"
	"github.com/hoep/privycs/pkg/logger"
)

// PasswordSetRequest is the body of PUT /api/v1/users/{id}/password.
type PasswordSetRequest struct {
	Password string `json:"password"`
}

// SetUserPassword handles PUT /api/v1/users/{id}/password -- an administrator
// setting another account's password.
//
// Every other password endpoint in this gateway is self-service and needs the
// current password or a mail round-trip, so a locked-out account could not be
// helped at all. The /users screen had a button for this that only raised a
// toast saying it was not implemented.
func (h *UserManagementHandlers) SetUserPassword(w http.ResponseWriter, r *http.Request) {
	userID := mux.Vars(r)["id"]

	var req PasswordSetRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.sendJSONError(w, "Invalid request body", http.StatusBadRequest)
		return
	}
	if req.Password == "" {
		h.sendJSONError(w, "Password is required", http.StatusBadRequest)
		return
	}

	claims, _ := GetUserClaims(r)

	err := h.service.SetUserPassword(r.Context(), userID, req.Password, claims.UserID)
	if err != nil {
		var policy *passwordPolicyError
		switch {
		case errors.Is(err, sql.ErrNoRows):
			h.sendJSONError(w, "User not found", http.StatusNotFound)
		case errors.Is(err, errLDAPManagedPassword):
			h.sendJSONError(w, err.Error(), http.StatusConflict)
		case errors.As(err, &policy):
			// The individual requirement failures go back verbatim. "Invalid
			// password" alone leaves the caller guessing which of five rules
			// it missed.
			h.sendJSONError(w, policy.Error(), http.StatusBadRequest)
		default:
			// The message is deliberately not echoed: it can carry database
			// detail, and this endpoint handles credentials.
			logger.Error("Failed to set password for user %s: %v", userID, err)
			h.sendJSONError(w, "Failed to set password", http.StatusInternalServerError)
		}
		return
	}

	// The audit entry never contains the password, only that it was set, by
	// whom and for whom.
	h.service.LogAuditEvent(r.Context(), claims.UserID, "USER_PASSWORD_SET_BY_ADMIN",
		fmt.Sprintf("Set password for user %s", userID))
	h.service.notifyPasswordSetByAdmin(r.Context(), userID)

	h.sendJSONSuccess(w, "Password updated. The user's existing sessions have been signed out.")
}

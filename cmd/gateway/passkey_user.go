package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
)

// CreateWebAuthnUser creates a WebAuthn user from our User struct
func (ps *PasskeyService) CreateWebAuthnUser(user *User) (*WebAuthnUser, error) {
	credentials, err := ps.GetUserCredentials(user.ID)
	if err != nil {
		return nil, fmt.Errorf("failed to get user credentials: %w", err)
	}

	displayName := user.FirstName + " " + user.LastName
	if displayName == " " {
		displayName = user.Email
	}

	webauthnUser := &WebAuthnUser{
		ID:          user.ID,
		Name:        user.Email,
		DisplayName: displayName,
		Credentials: credentials,
	}

	return webauthnUser, nil
}

// ListUserPasskeys returns all passkeys for a user
func (ps *PasskeyService) ListUserPasskeys(userID string) ([]PasskeyCredential, error) {
	query := `
		SELECT id, user_id, credential_id, name, aaguid, sign_count, created_at, last_used
		FROM user_passkeys
		WHERE user_id = $1
		ORDER BY created_at DESC
	`

	rows, err := ps.gateway.connectionPool.GetDB().QueryContext(context.Background(), query, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to query user passkeys: %w", err)
	}
	defer func() {
		if err := rows.Close(); err != nil {
			// Failed to close rows
		}
	}()

	var passkeys []PasskeyCredential
	for rows.Next() {
		var passkey PasskeyCredential
		var aaguidStr sql.NullString
		var lastUsed sql.NullTime

		err := rows.Scan(
			&passkey.ID, &passkey.UserID, &passkey.CredentialID,
			&passkey.Name, &aaguidStr, &passkey.SignCount,
			&passkey.CreatedAt, &lastUsed,
		)
		if err != nil {
			log.Printf("ERROR: Failed to scan passkey: %v", err)
			continue
		}

		if aaguidStr.Valid {
			passkey.AAGUID = aaguidStr.String
		}

		if lastUsed.Valid {
			passkey.LastUsed = &lastUsed.Time
		}

		passkeys = append(passkeys, passkey)
	}

	return passkeys, nil
}

// DeletePasskey removes a passkey credential
func (ps *PasskeyService) DeletePasskey(userID, passkeyID string) error {
	query := `DELETE FROM user_passkeys WHERE id = $1 AND user_id = $2`

	result, err := ps.gateway.connectionPool.GetDB().ExecContext(context.Background(), query, passkeyID, userID)
	if err != nil {
		return fmt.Errorf("failed to delete passkey: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get affected rows: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("passkey not found")
	}

	// Check if user has any remaining passkeys
	var count int
	countQuery := `SELECT COUNT(*) FROM user_passkeys WHERE user_id = $1`
	err = ps.gateway.connectionPool.GetDB().QueryRowContext(context.Background(), countQuery, userID).Scan(&count)
	if err != nil {
		log.Printf("WARNING: Failed to check remaining passkeys: %v", err)
	} else if count == 0 {
		// Disable passkey flag if no passkeys remain
		err = ps.updateUserPasskeyEnabled(userID, false)
		if err != nil {
			log.Printf("WARNING: Failed to disable passkey flag: %v", err)
		}
	}

	return nil
}

// updateUserPasskeyEnabled updates the passkey_enabled flag for a user
func (ps *PasskeyService) updateUserPasskeyEnabled(userID string, enabled bool) error {
	query := `UPDATE users SET passkey_enabled = $1, updated_at = CURRENT_TIMESTAMP WHERE id = $2`

	_, err := ps.gateway.connectionPool.GetDB().ExecContext(context.Background(), query, enabled, userID)
	if err != nil {
		return fmt.Errorf("failed to update user passkey enabled: %w", err)
	}

	return nil
}

package main

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"
)

// CreateWebAuthnUser creates a WebAuthn user from our User struct
func (ps *PasskeyService) CreateWebAuthnUser(ctx context.Context, user *User) (*WebAuthnUser, error) {
	credentials, err := ps.GetUserCredentials(ctx, user.ID)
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
func (ps *PasskeyService) ListUserPasskeys(ctx context.Context, userID string) ([]PasskeyCredential, error) {
	rows, err := repository.NewPasskeySQL(ps.gateway.connectionPool.GetDB()).ListUserPasskeyDetailsRows(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to query user passkeys: %w", err)
	}
	defer func() {
		_ = rows.Close()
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
			return nil, fmt.Errorf("failed to read a passkey: %w", err)
		}

		if aaguidStr.Valid {
			passkey.AAGUID = aaguidStr.String
		}

		if lastUsed.Valid {
			passkey.LastUsed = &lastUsed.Time
		}

		passkeys = append(passkeys, passkey)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to query user passkeys: %w", err)
	}

	return passkeys, nil
}

// DeletePasskey removes a passkey credential
func (ps *PasskeyService) DeletePasskey(ctx context.Context, userID, passkeyID string) error {
	passkeyRepo := repository.NewPasskeySQL(ps.gateway.connectionPool.GetDB())
	result, err := passkeyRepo.DeletePasskey(ctx, passkeyID, userID)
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
	err = passkeyRepo.CountUserPasskeysRow(ctx, userID).Scan(&count)
	if err != nil {
		logger.Warning("Failed to check remaining passkeys: %v", err)
	} else if count == 0 {
		// Disable passkey flag if no passkeys remain
		err = ps.updateUserPasskeyEnabled(ctx, userID, false)
		if err != nil {
			logger.Warning("Failed to disable passkey flag: %v", err)
		}
	}

	return nil
}

// updateUserPasskeyEnabled updates the passkey_enabled flag for a user
func (ps *PasskeyService) updateUserPasskeyEnabled(ctx context.Context, userID string, enabled bool) error {
	err := repository.NewPasskeySQL(ps.gateway.connectionPool.GetDB()).SetUserPasskeyEnabled(ctx, enabled, userID)
	if err != nil {
		return fmt.Errorf("failed to update user passkey enabled: %w", err)
	}

	return nil
}

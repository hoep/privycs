package main

import (
	"context"
	"database/sql"
	"encoding/base64"
	"fmt"
	"github.com/hoep/privycs/pkg/logger"
	"math"

	"github.com/go-webauthn/webauthn/webauthn"
	"github.com/google/uuid"
)

// safeInt64ToUint32 safely converts int64 to uint32 with validation
// Used for SignCount which should never exceed uint32 range
func safeInt64ToUint32(val int64) (uint32, error) {
	if val < 0 {
		return 0, fmt.Errorf("negative value %d cannot be converted to uint32", val)
	}
	if val > math.MaxUint32 {
		return 0, fmt.Errorf("value %d exceeds MaxUint32 (%d)", val, uint32(math.MaxUint32))
	}
	return uint32(val), nil
}

// GetUserCredentials retrieves all passkey credentials for a user
func (ps *PasskeyService) GetUserCredentials(ctx context.Context, userID string) ([]webauthn.Credential, error) {
	query := `
		SELECT credential_id, public_key, aaguid, sign_count
		FROM user_passkeys
		WHERE user_id = $1
		ORDER BY created_at ASC
	`

	rows, err := ps.gateway.connectionPool.GetDB().QueryContext(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to query user passkeys: %w", err)
	}
	defer func() {
		if err := rows.Close(); err != nil {
			// Failed to close rows
		}
	}()

	var credentials []webauthn.Credential
	for rows.Next() {
		var credentialID string
		var publicKey []byte
		var aaguidStr sql.NullString
		var signCount int64

		err := rows.Scan(&credentialID, &publicKey, &aaguidStr, &signCount)
		if err != nil {
			logger.Error("Failed to scan passkey credential: %v", err)
			continue
		}

		// Decode credential ID from base64
		credID, err := base64.URLEncoding.DecodeString(credentialID)
		if err != nil {
			logger.Error("Failed to decode credential ID: %v", err)
			continue
		}

		// Parse AAGUID if present
		var aaguid []byte
		if aaguidStr.Valid && aaguidStr.String != "" {
			if parsedUUID, err := uuid.Parse(aaguidStr.String); err == nil {
				aaguid = parsedUUID[:]
			}
		}

		// Safe conversion of sign count with validation
		signCountUint32, err := safeInt64ToUint32(signCount)
		if err != nil {
			logger.Error("Invalid sign count for credential: %v", err)
			continue
		}

		credential := webauthn.Credential{
			ID:              credID,
			PublicKey:       publicKey,
			AttestationType: "none",
			Authenticator: webauthn.Authenticator{
				AAGUID:    aaguid,
				SignCount: signCountUint32,
			},
		}

		credentials = append(credentials, credential)
	}

	return credentials, nil
}

// storeCredential stores a WebAuthn credential in the database
func (ps *PasskeyService) storeCredential(ctx context.Context, userID string, credential *webauthn.Credential, name string) error {
	credentialID := base64.URLEncoding.EncodeToString(credential.ID)

	var aaguidStr *string
	if len(credential.Authenticator.AAGUID) == 16 {
		aaguid := uuid.UUID(credential.Authenticator.AAGUID)
		aaguidString := aaguid.String()
		aaguidStr = &aaguidString
	}

	query := `
		INSERT INTO user_passkeys (user_id, credential_id, public_key, name, aaguid, sign_count)
		VALUES ($1, $2, $3, $4, $5, $6)
	`

	_, err := ps.gateway.connectionPool.GetDB().ExecContext(ctx,
		query, userID, credentialID, credential.PublicKey, name,
		aaguidStr, credential.Authenticator.SignCount,
	)
	if err != nil {
		return fmt.Errorf("failed to insert passkey credential: %w", err)
	}

	return nil
}

// updateCredentialSignCount updates the sign count for a credential
func (ps *PasskeyService) updateCredentialSignCount(ctx context.Context, credentialID string, signCount uint32) error {
	query := `UPDATE user_passkeys SET sign_count = $1 WHERE credential_id = $2`

	_, err := ps.gateway.connectionPool.GetDB().ExecContext(ctx, query, signCount, credentialID)
	if err != nil {
		return fmt.Errorf("failed to update credential sign count: %w", err)
	}

	return nil
}

// updateCredentialLastUsed updates the last used timestamp for a credential
func (ps *PasskeyService) updateCredentialLastUsed(ctx context.Context, credentialID string) error {
	query := `UPDATE user_passkeys SET last_used = CURRENT_TIMESTAMP WHERE credential_id = $1`

	_, err := ps.gateway.connectionPool.GetDB().ExecContext(ctx, query, credentialID)
	if err != nil {
		return fmt.Errorf("failed to update credential last used: %w", err)
	}

	return nil
}

// GetUserByCredentialID finds a user by their passkey credential ID (public method)
func (ps *PasskeyService) GetUserByCredentialID(ctx context.Context, credentialID string) (*User, error) {
	user, _, err := ps.getUserByCredentialID(ctx, credentialID)
	return user, err
}

// getUserByCredentialID finds a user by their passkey credential ID
func (ps *PasskeyService) getUserByCredentialID(ctx context.Context, credentialID string) (*User, *webauthn.Credential, error) {
	// Try both with and without padding for Base64 URL compatibility
	credentialIDWithPadding := credentialID
	// Add padding if missing
	switch len(credentialID) % 4 {
	case 2:
		credentialIDWithPadding = credentialID + "=="
	case 3:
		credentialIDWithPadding = credentialID + "="
	}

	query := `
		SELECT up.user_id, up.credential_id, up.public_key, up.aaguid, up.sign_count, up.name,
		       u.id, u.email, u.first_name, u.last_name, u.role, u.created_at, u.updated_at
		FROM user_passkeys up
		JOIN users u ON up.user_id = u.id
		WHERE up.credential_id = $1 OR up.credential_id = $2
	`

	var pc PasskeyCredential
	var user User

	err := ps.gateway.connectionPool.GetDB().QueryRowContext(ctx, query, credentialID, credentialIDWithPadding).Scan(
		&pc.UserID, &pc.CredentialID, &pc.PublicKey, &pc.AAGUID, &pc.SignCount, &pc.Name,
		&user.ID, &user.Email, &user.FirstName, &user.LastName, &user.Role, &user.CreatedAt, &user.UpdatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil, fmt.Errorf("credential not found")
		}
		return nil, nil, fmt.Errorf("failed to query credential: %w", err)
	}

	// No need to parse roles since User struct only has single Role field

	// Create WebAuthn credential - credential IDs are stored as URL-safe base64 with padding
	credentialIDBytes, err := base64.URLEncoding.DecodeString(pc.CredentialID)
	if err != nil {
		// Fallback: try without padding, then standard encoding
		credentialIDBytes, err = base64.RawURLEncoding.DecodeString(pc.CredentialID)
		if err != nil {
			credentialIDBytes, err = base64.StdEncoding.DecodeString(pc.CredentialID)
			if err != nil {
				return nil, nil, fmt.Errorf("failed to decode credential ID: %w", err)
			}
		}
	}

	// Safe conversion of sign count with validation
	signCountUint32, err := safeInt64ToUint32(pc.SignCount)
	if err != nil {
		return nil, nil, fmt.Errorf("invalid sign count: %w", err)
	}

	credential := &webauthn.Credential{
		ID:              credentialIDBytes,
		PublicKey:       pc.PublicKey,
		AttestationType: "",
		Authenticator: webauthn.Authenticator{
			AAGUID:    []byte(pc.AAGUID),
			SignCount: signCountUint32,
		},
	}

	return &user, credential, nil
}

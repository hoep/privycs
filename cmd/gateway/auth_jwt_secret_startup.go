package main

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"
)

// jwtSecretFingerprintKey holds, in system_config, the SHA-256 of the JWT
// secret the gateway last started with. Only the hash is stored; the secret
// itself stays in the config file.
const jwtSecretFingerprintKey = "auth.jwt_secret_fingerprint" // #nosec G101 -- settings key name, not a credential

// setJWTSecret sets the secret tokens are signed and checked with, without
// touching sessions.
func (am *AuthManager) setJWTSecret(secret string) {
	am.authService.secretMu.Lock()
	defer am.authService.secretMu.Unlock()
	am.authService.jwtSecret = []byte(secret)
	am.authService.config.JWTSecret = secret
}

func jwtSecretFingerprint(secret string) string {
	sum := sha256.Sum256([]byte(secret))
	return hex.EncodeToString(sum[:])
}

// revokeSessionsIfJWTSecretChanged revokes every session when the gateway
// starts with a different JWT secret than last time, which is how an
// operator rotates it through the config file. Access tokens signed with the
// old secret fail their signature check anyway; the refresh tokens are random
// values in user_sessions and would otherwise keep minting new tokens.
//
// A start with the same secret keeps every session. Before this, starting
// always called UpdateJWTSecret, whose revocation failed because it ran
// before the auth manager was initialized, while it logged that all sessions
// had been invalidated.
func (am *AuthManager) revokeSessionsIfJWTSecretChanged(ctx context.Context, secret string) {
	db := am.authService.getDB()
	if db == nil {
		return
	}
	kv := repository.NewSystemConfigKVSQL(db)
	current := jwtSecretFingerprint(secret)

	var stored string
	err := kv.GetValueRow(ctx, jwtSecretFingerprintKey).Scan(&stored)
	switch {
	case err == nil && stored == current:
		return
	case err == nil:
		if rerr := am.invalidateAllSessions("jwt_secret_changed"); rerr != nil {
			logger.Warning("JWT secret changed, but sessions could not be revoked: %v", rerr)
			return
		}
	case !errors.Is(err, sql.ErrNoRows):
		logger.Warning("Could not read the JWT secret fingerprint: %v", err)
		return
	}
	if err := kv.UpsertValue(ctx, jwtSecretFingerprintKey, current); err != nil {
		logger.Warning("Could not store the JWT secret fingerprint: %v", err)
	}
}

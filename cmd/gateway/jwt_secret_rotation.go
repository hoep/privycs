package main

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"os"
	"sync"
	"testing"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"
)

// jwtSecretEnv overrides security.jwt_secret of the config file at start.
const jwtSecretEnv = "PRIVYCS_JWT_SECRET" // #nosec G101 -- variable name, not a credential

// jwtRotationMu allows one JWT secret rotation at a time.
var jwtRotationMu sync.Mutex

// jwtSecretStore writes the secret to where the next start reads it from.
type jwtSecretStore interface {
	persist(secret string) error
}

// testJWTSecretStore replaces the real store in tests.
var testJWTSecretStore jwtSecretStore

// jwtStore picks the source the running gateway took its secret from:
// PRIVYCS_JWT_SECRET in secrets.env when set, otherwise the config file.
// Writing the other one would be lost at the next start.
func jwtStore() (jwtSecretStore, error) {
	if testJWTSecretStore != nil {
		return testJWTSecretStore, nil
	}
	if testing.Testing() {
		return nil, fmt.Errorf("JWT secret rotation refused under go test")
	}
	if os.Getenv(jwtSecretEnv) != "" {
		return secretsEnvJWTStore{secretsEnvPasswordStore{path: agentSecretsFile, key: jwtSecretEnv}}, nil
	}
	return configFileJWTStore{}, nil
}

type secretsEnvJWTStore struct{ s secretsEnvPasswordStore }

func (j secretsEnvJWTStore) persist(secret string) error {
	_, err := j.s.persist(secret)
	return err
}

type configFileJWTStore struct{}

func (configFileJWTStore) persist(secret string) error {
	return (&SecurityRotationAPI{}).updateConfigurationFile(secret)
}

// generateJWTSecret returns a random secret of 64 URL-safe characters.
func generateJWTSecret() (string, error) {
	b := make([]byte, 48)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

// applyJWTSecretRotation stores the new secret for the next start, then
// switches signing and checking to it and revokes every session. Nothing
// changes when storing fails; that is the only error returned. revoked is
// false when sessions could not be revoked: their access tokens fail the new
// signature anyway, but their refresh tokens would still work.
func (api *SecurityRotationAPI) applyJWTSecretRotation(ctx context.Context, secret string) (revoked bool, err error) {
	store, err := jwtStore()
	if err != nil {
		return false, err
	}
	jwtRotationMu.Lock()
	defer jwtRotationMu.Unlock()

	if err := store.persist(secret); err != nil {
		return false, fmt.Errorf("storing the new JWT secret: %w", err)
	}

	var am *AuthManager
	if api.gateway != nil {
		am = api.gateway.authManager
	}
	if am != nil {
		am.setJWTSecret(secret)
	}
	if api.jwtManager != nil {
		if err := api.jwtManager.ReplaceSecret(secret); err != nil {
			logger.Error("JWT manager kept its old secret: %v", err)
		}
	}
	if am == nil {
		logger.Error("JWT secret rotated, but no auth manager: sessions were not revoked")
		return false, nil
	}
	if err := am.invalidateAllSessions("jwt_secret_rotation"); err != nil {
		logger.Error("JWT secret rotated, but sessions were not revoked: %v", err)
		return false, nil
	}
	// The next start must not revoke the sessions created after this one.
	if db := am.authService.getDB(); db != nil {
		if err := repository.NewSystemConfigKVSQL(db).UpsertValue(ctx, jwtSecretFingerprintKey, jwtSecretFingerprint(secret)); err != nil {
			logger.Warning("Could not store the JWT secret fingerprint: %v", err)
		}
	}
	return true, nil
}

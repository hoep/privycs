package main

import (
	"context"
	"crypto/rand"
	"database/sql"
	"errors"
	"fmt"
	"math/big"
	"strings"
	"sync"
	"testing"

	"github.com/hoep/privycs/pkg/logger"
)

// dbPasswordUnsafeChars break the PostgreSQL connection string the pool
// builds: it inserts the password unquoted after url.QueryUnescape, so a
// space or quote splits it and "%" or "+" are decoded into other characters.
const dbPasswordUnsafeChars = " '\"\\%+"

// dbPasswordCharset is used for generated passwords; it avoids
// dbPasswordUnsafeChars.
const dbPasswordCharset = "ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnopqrstuvwxyz23456789-_.!@#^&*"

// validateRotatableDBPassword checks a new database password before the
// role is changed: strength, and no characters the pool cannot pass on.
func validateRotatableDBPassword(pw string) error {
	if strings.ContainsAny(pw, dbPasswordUnsafeChars) {
		return fmt.Errorf("the password must not contain spaces, quotes, backslash, %% or +")
	}
	result := NewPasswordValidator().ValidatePassword(pw)
	if !result.Valid {
		return fmt.Errorf("password too weak: %s", strings.Join(result.Errors, "; "))
	}
	return nil
}

// generateDBPassword returns a random password from dbPasswordCharset that
// passes validateRotatableDBPassword (drawn again until it does).
func generateDBPassword(length int) (string, error) {
	if length < 24 {
		length = 24
	}
	max := big.NewInt(int64(len(dbPasswordCharset)))
	for attempt := 0; attempt < 50; attempt++ {
		var b strings.Builder
		for i := 0; i < length; i++ {
			n, err := rand.Int(rand.Reader, max)
			if err != nil {
				return "", err
			}
			b.WriteByte(dbPasswordCharset[n.Int64()])
		}
		if pw := b.String(); validateRotatableDBPassword(pw) == nil {
			return pw, nil
		}
	}
	return "", fmt.Errorf("could not generate a valid password")
}

// rotationPool is what a rotation needs from the connection pool manager;
// tests replace it.
type rotationPool interface {
	CurrentConfig() DatabaseConfig
	TestConfig(DatabaseConfig) error
	RotatePassword(string) error
	GetDB() *sql.DB
	openPool(DatabaseConfig) (*sql.DB, error)
}

func (cpm *ConnectionPoolManager) openPool(cfg DatabaseConfig) (*sql.DB, error) {
	return cpm.createConnectionPool(cfg)
}

// rotationHooks replace the pool and the config-file write in tests. The
// real file write is refused under go test: it would change the database
// password in the configuration of the host running the tests.
type rotationHooks struct {
	pool        rotationPool
	writeConfig func(username, password string) error
}

var testRotationHooks *rotationHooks

func (api *SecurityRotationAPI) rotationDeps() (rotationPool, func(string, string) error, error) {
	if testRotationHooks != nil {
		return testRotationHooks.pool, testRotationHooks.writeConfig, nil
	}
	if testing.Testing() {
		return nil, nil, fmt.Errorf("database password rotation refused under go test")
	}
	if api.connectionPool == nil {
		return nil, nil, fmt.Errorf("no connection pool manager")
	}
	return api.connectionPool, api.updateDatabasePasswordInConfig, nil
}

// dbRotationMu allows one database password rotation at a time.
var dbRotationMu sync.Mutex

// errDBRotationRolledBack wraps a rotation failure after which the role was
// set back to its previous password: nothing changed.
var errDBRotationRolledBack = errors.New("database password unchanged (rolled back)")

// rotateDatabasePasswordSafely changes the PostgreSQL role password, the
// gateway's connection pool and config/privycs.json together, or none of
// them. Until 2026-12-19 the settings page wrote only the file, which left
// the role unchanged and the gateway without database on its next start.
//
// Order: test current connection, ALTER USER, open a fresh connection with
// the new password, swap the pool, write the configuration. A failure after
// ALTER USER sets the role back to the old password.
func (api *SecurityRotationAPI) rotateDatabasePasswordSafely(ctx context.Context, username, newPassword string) error {
	dbRotationMu.Lock()
	defer dbRotationMu.Unlock()
	pool, writeConfig, err := api.rotationDeps()
	if err != nil {
		return err
	}
	if err := validateRotatableDBPassword(newPassword); err != nil {
		return err
	}
	current := pool.CurrentConfig()
	if username == "" {
		username = current.Username
	}
	if username != current.Username {
		return fmt.Errorf("the gateway connects as %q; rotate that role", current.Username)
	}
	oldPassword := current.Password
	if newPassword == oldPassword {
		return nil
	}

	if err := pool.TestConfig(current); err != nil {
		return fmt.Errorf("current database connection is not healthy: %w", err)
	}
	if err := api.alterRoleOn(pool.GetDB(), username, newPassword); err != nil {
		return fmt.Errorf("ALTER USER failed: %w", err)
	}

	withNew := current
	withNew.Password = newPassword
	rollback := func(cause error) error {
		// Connect with the password now in force to set the old one back;
		// pooled connections of the old pool may already be gone.
		if err := api.alterRoleWithConfig(pool, withNew, username, oldPassword); err != nil {
			if err2 := api.alterRoleOn(pool.GetDB(), username, oldPassword); err2 != nil {
				logger.Error("CRITICAL: database password rotation failed (%v) and the rollback failed too (%v, %v); the role now has the NEW password while the configuration has the old one",
					cause, err, err2)
				return fmt.Errorf("rotation failed and rollback failed: %w", cause)
			}
		}
		logger.Warning("database password rotation rolled back: %v", cause)
		return fmt.Errorf("%w: %v", errDBRotationRolledBack, cause)
	}

	if err := pool.TestConfig(withNew); err != nil {
		return rollback(fmt.Errorf("new password does not connect: %w", err))
	}
	if err := pool.RotatePassword(newPassword); err != nil {
		return rollback(fmt.Errorf("connection pool switch failed: %w", err))
	}
	if err := writeConfig(username, newPassword); err != nil {
		cause := fmt.Errorf("configuration update failed: %w", err)
		if rerr := pool.RotatePassword(oldPassword); rerr != nil {
			logger.Error("database password rotation: pool switch back failed: %v", rerr)
		}
		return rollback(cause)
	}
	logger.Info("database password for role %s rotated", username)
	return nil
}

// alterRoleOn runs ALTER USER on db (the active pool; api.db is the pool
// from gateway start and is stale after any pool switch).
func (api *SecurityRotationAPI) alterRoleOn(db *sql.DB, username, password string) error {
	if db == nil {
		return fmt.Errorf("no database connection")
	}
	return alterDatabaseUserPasswordOn(db, username, password)
}

// alterRoleWithConfig runs ALTER USER over a fresh connection opened with cfg.
func (api *SecurityRotationAPI) alterRoleWithConfig(pool rotationPool, cfg DatabaseConfig, username, password string) error {
	cfg.MaxOpenConns, cfg.MaxIdleConns = 1, 0
	db, err := pool.openPool(cfg)
	if err != nil {
		return err
	}
	defer func() { _ = db.Close() }()
	return api.alterRoleOn(db, username, password)
}

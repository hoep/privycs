package main

import (
	"context"
	"crypto/rand"
	"database/sql"
	"errors"
	"fmt"
	"math/big"
	"net/url"
	"os"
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
	// startup checks and persists the password the gateway uses at its
	// next start (secrets.env); nil in tests means "nothing to persist".
	startup startupPasswordStore
}

// startupPasswordStore is where the gateway takes its database password from
// at start. PRIVYCS_DB_PASSWORD (secrets.env, loaded by systemd) overrides
// config/privycs.json and the password in DATABASE_URL, so a rotation that
// only writes the config file leaves the gateway without database after its
// next restart (found on the demo, 0.9.6.28).
type startupPasswordStore interface {
	// check fails if the next start would not use a rotated password.
	check() error
	// persist stores the new password and returns an undo function.
	persist(newPassword string) (undo func(), err error)
}

var testRotationHooks *rotationHooks

func (api *SecurityRotationAPI) rotationDeps() (rotationPool, func(string, string) error, startupPasswordStore, error) {
	if testRotationHooks != nil {
		return testRotationHooks.pool, testRotationHooks.writeConfig, testRotationHooks.startup, nil
	}
	if testing.Testing() {
		return nil, nil, nil, fmt.Errorf("database password rotation refused under go test")
	}
	if api.connectionPool == nil {
		return nil, nil, nil, fmt.Errorf("no connection pool manager")
	}
	return api.connectionPool, api.updateDatabasePasswordInConfig, secretsEnvPasswordStore{path: agentSecretsFile}, nil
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
	pool, writeConfig, startup, err := api.rotationDeps()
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
	if startup != nil {
		if err := startup.check(); err != nil {
			return fmt.Errorf("the gateway could not start with a new password: %w", err)
		}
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
	undoStartup := func() {}
	if startup != nil {
		undo, err := startup.persist(newPassword)
		if err != nil {
			cause := fmt.Errorf("startup password update failed: %w", err)
			if rerr := pool.RotatePassword(oldPassword); rerr != nil {
				logger.Error("database password rotation: pool switch back failed: %v", rerr)
			}
			return rollback(cause)
		}
		undoStartup = undo
	}
	if err := writeConfig(username, newPassword); err != nil {
		cause := fmt.Errorf("configuration update failed: %w", err)
		undoStartup()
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

// secretsEnvPasswordStore keeps one variable of secrets.env (by default
// PRIVYCS_DB_PASSWORD) in the file and in the process environment (a config
// reload re-applies the environment value).
type secretsEnvPasswordStore struct {
	path string
	key  string // "" = PRIVYCS_DB_PASSWORD
}

func (s secretsEnvPasswordStore) envKey() string {
	if s.key == "" {
		return dbPasswordEnv
	}
	return s.key
}

const dbPasswordEnv = "PRIVYCS_DB_PASSWORD" // #nosec G101 -- variable name, not a credential

func (s secretsEnvPasswordStore) check() error {
	if os.Getenv(dbPasswordEnv) == "" {
		// Without the override the password comes from DATABASE_URL or the
		// config file; only the config file is written by a rotation.
		if u, err := url.Parse(os.Getenv("DATABASE_URL")); err == nil && u.User != nil {
			if _, has := u.User.Password(); has {
				return fmt.Errorf("the password is set in DATABASE_URL of the service; change it there or set %s in %s", dbPasswordEnv, s.path)
			}
		}
		return nil
	}
	f, err := os.OpenFile(s.path, os.O_WRONLY, 0) // #nosec G304 -- fixed secrets path
	if err != nil {
		return fmt.Errorf("%s is not writable: %w", s.path, err)
	}
	return f.Close()
}

func (s secretsEnvPasswordStore) persist(newPassword string) (func(), error) {
	key := s.envKey()
	prevEnv, hadEnv := os.LookupEnv(key)
	if !hadEnv || prevEnv == "" {
		return func() {}, nil
	}
	backup, err := os.ReadFile(s.path) // #nosec G304 -- fixed secrets path
	if err != nil {
		return nil, err
	}
	lines := strings.Split(string(backup), "\n")
	found := false
	for i, line := range lines {
		if strings.HasPrefix(line, key+"=") {
			lines[i] = key + "=" + newPassword
			found = true
		}
	}
	if !found {
		lines = append(lines, key+"="+newPassword)
	}
	if err := writeFileAtomic(s.path, []byte(strings.Join(lines, "\n")), 0600); err != nil {
		return nil, err
	}
	_ = os.Setenv(key, newPassword)
	return func() {
		if err := writeFileAtomic(s.path, backup, 0600); err != nil {
			logger.Error("CRITICAL: could not restore %s after a failed rotation: %v", s.path, err)
		}
		_ = os.Setenv(key, prevEnv)
	}, nil
}

// writeFileAtomic writes data to a temp file next to path and renames it.
func writeFileAtomic(path string, data []byte, perm os.FileMode) error {
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, perm); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

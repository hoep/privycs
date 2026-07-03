package main

import (
	"testing"
	"time"
)

// p2ConnPoolManaUnreachableConfig returns a DatabaseConfig pointed at an
// address that refuses connections immediately (nothing listens on
// loopback:1), so DB-dependent methods fail fast without touching any real
// database.
func p2ConnPoolManaUnreachableConfig() DatabaseConfig {
	return DatabaseConfig{
		Host:            "127.0.0.1",
		Port:            1,
		Name:            "nonexistent_db_p2test",
		Username:        "nonexistent_user_p2test",
		Password:        "wrong",
		SSLMode:         "disable",
		ConnectTimeout:  2 * time.Second,
		MaxIdleConns:    1,
		MaxOpenConns:    1,
		ConnMaxLifetime: time.Minute,
	}
}

// TestP2ConnPoolManaCreateConnectionPoolFailsOnUnreachableHost verifies
// createConnectionPool surfaces a ping error instead of returning a
// seemingly-live pool when the target host refuses the connection.
func TestP2ConnPoolManaCreateConnectionPoolFailsOnUnreachableHost(t *testing.T) {
	cpm := &ConnectionPoolManager{}

	db, err := cpm.createConnectionPool(p2ConnPoolManaUnreachableConfig())
	if err == nil {
		if db != nil {
			_ = db.Close()
		}
		t.Fatal("expected an error connecting to an unreachable database")
	}
}

// TestP2ConnPoolManaForceConnectionTestFailsOnUnreachableHost verifies
// ForceConnectionTest propagates the connection failure.
func TestP2ConnPoolManaForceConnectionTestFailsOnUnreachableHost(t *testing.T) {
	cpm := &ConnectionPoolManager{config: p2ConnPoolManaUnreachableConfig()}

	if err := cpm.ForceConnectionTest(); err == nil {
		t.Fatal("expected an error from ForceConnectionTest against an unreachable database")
	}
}

// TestP2ConnPoolManaReloadConfigFromFileMissingConfigFile verifies
// ReloadConfigFromFile returns an error when the underlying config file
// cannot be read, without attempting any password rotation.
func TestP2ConnPoolManaReloadConfigFromFileMissingConfigFile(t *testing.T) {
	cpm := &ConnectionPoolManager{
		config:        DatabaseConfig{Password: "current-password"},
		configManager: NewConfigManager("/nonexistent/p2test/privycs.json"),
	}

	if err := cpm.ReloadConfigFromFile(); err == nil {
		t.Fatal("expected an error reloading config from a nonexistent file")
	}
}

// TestP2ConnPoolManaSaveConfigToFileMissingConfigFile verifies
// SaveConfigToFile surfaces the underlying read error when the config file
// does not exist.
func TestP2ConnPoolManaSaveConfigToFileMissingConfigFile(t *testing.T) {
	cpm := &ConnectionPoolManager{
		configManager: NewConfigManager("/nonexistent/p2test/privycs.json"),
	}

	if err := cpm.SaveConfigToFile("new-password"); err == nil {
		t.Fatal("expected an error saving to a nonexistent config file")
	}
}

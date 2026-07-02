package main

import (
	"context"
	"database/sql"
	"fmt"
	"net/url"
	"os"
	"strconv"
	"sync"
	"time"

	"github.com/hoep/privycs/pkg/logger"

	_ "github.com/lib/pq"
)

// defaultMaxOpenConns is the default upper bound on concurrent DB
// connections opened by the gateway process. Doubled from the old
// baseline of 25 to 50, chosen conservatively so a single privycs
// gateway cannot saturate a default-configured Postgres instance
// (max_connections=100) and leaves headroom for pg_cron, admin psql
// sessions, and backup jobs. For deployments that have tuned Postgres
// max_connections to 200 or more (plus PgBouncer in front), set the
// PRIVYCS_DB_MAX_OPEN_CONNS environment variable to a larger value.
const defaultMaxOpenConns = 50

// resolveMaxOpenConns reads PRIVYCS_DB_MAX_OPEN_CONNS from the
// environment and falls back to the compile-time default when unset
// or malformed. Kept as a helper so unit tests can exercise it and
// so the env-var contract is documented in one place.
func resolveMaxOpenConns() int {
	if v := os.Getenv("PRIVYCS_DB_MAX_OPEN_CONNS"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			return n
		}
		logger.Warning("PRIVYCS_DB_MAX_OPEN_CONNS is not a positive integer (got %q) — falling back to default %d", v, defaultMaxOpenConns)
	}
	return defaultMaxOpenConns
}

// ConnectionPoolManager manages database connection pools with hot-swap capability
type ConnectionPoolManager struct {
	mu               sync.RWMutex
	currentDB        *sql.DB
	config           DatabaseConfig
	healthChecker    *HealthChecker
	configReloadChan chan DatabaseConfig
	stopReloadChan   chan bool
	configManager    *ConfigManager
	configWatcher    *ConfigFileWatcher
}

// DatabaseConfig holds database connection configuration
type DatabaseConfig struct {
	Host            string
	Port            int
	Name            string
	Username        string
	Password        string
	SSLMode         string
	MaxConnections  int
	ConnectTimeout  time.Duration
	MaxIdleConns    int
	MaxOpenConns    int
	ConnMaxLifetime time.Duration
}

// NewConnectionPoolManager creates a new connection pool manager
func NewConnectionPoolManager(config DatabaseConfig, configPath string) (*ConnectionPoolManager, error) {
	// Use default config path if empty
	if configPath == "" {
		configPath = privycsConfigPath()
	}

	manager := &ConnectionPoolManager{
		config:           config,
		configReloadChan: make(chan DatabaseConfig, 1),
		stopReloadChan:   make(chan bool, 1),
		configManager:    NewConfigManager(configPath),
	}

	// Create initial connection pool
	db, err := manager.createConnectionPool(config)
	if err != nil {
		return nil, fmt.Errorf("failed to create initial connection pool: %w", err)
	}

	manager.currentDB = db

	// Initialize health checker
	manager.healthChecker = NewHealthChecker(db, 30*time.Second, 5*time.Second)
	manager.healthChecker.Start()

	// Initialize config file watcher
	configWatcher, err := NewConfigFileWatcher(configPath, manager)
	if err != nil {
		logger.Warning("Failed to initialize config file watcher: %v", err)
	} else {
		manager.configWatcher = configWatcher
		if err := configWatcher.Start(); err != nil {
			logger.Warning("Failed to start config file watcher: %v", err)
		}
	}

	logger.Info("Connection pool manager initialized successfully")
	return manager, nil
}

// GetDB returns the current database connection
func (cpm *ConnectionPoolManager) GetDB() *sql.DB {
	cpm.mu.RLock()
	defer cpm.mu.RUnlock()
	return cpm.currentDB
}

// GetConfig returns the current database connection configuration (host, port,
// name, user, password). Used e.g. by the backup path so a dump follows the
// primary the gateway is actually connected to after a failover repoint.
func (cpm *ConnectionPoolManager) GetConfig() DatabaseConfig {
	cpm.mu.RLock()
	defer cpm.mu.RUnlock()
	return cpm.config
}

// RotatePassword performs hot-swap of database connection with new password
func (cpm *ConnectionPoolManager) RotatePassword(newPassword string) error {
	cpm.mu.Lock()
	defer cpm.mu.Unlock()

	logger.Info("Starting database password rotation with hot-swap")

	// Create new configuration with updated password
	newConfig := cpm.config
	newConfig.Password = newPassword

	// Step 1: Create new connection pool with new password
	logger.Info("Creating new connection pool with updated password")
	newDB, err := cpm.createConnectionPool(newConfig)
	if err != nil {
		return fmt.Errorf("failed to create new connection pool: %w", err)
	}

	// Step 2: Test new connection pool
	err = cpm.testConnectionPool(newDB)
	if err != nil {
		_ = newDB.Close()
		return fmt.Errorf("new connection pool test failed: %w", err)
	}

	// Step 3: Stop health checker for old connection
	if cpm.healthChecker != nil {
		cpm.healthChecker.Stop()
	}

	// Step 4: Store reference to old connection for graceful shutdown
	oldDB := cpm.currentDB

	// Step 5: Hot-swap to new connection pool
	cpm.currentDB = newDB
	cpm.config = newConfig

	// Step 6: Start health checker for new connection
	cpm.healthChecker = NewHealthChecker(newDB, 30*time.Second, 5*time.Second)
	cpm.healthChecker.Start()

	// Step 7: Start configuration reload monitoring
	go cpm.startConfigReloadMonitor()

	// Step 8: Gracefully close old connection pool
	go cpm.gracefulShutdown(oldDB)

	logger.Info("Database connection pool hot-swap completed successfully")
	return nil
}

// SwapPrimary hot-swaps the pool to a new database host:port (same credentials
// and DB name) without restarting the gateway. Used by assisted failover: after
// the standby is promoted, the gateway is repointed live to the new primary.
// The new pool is created and TESTED before the swap; on failure the current
// connection is left untouched.
func (cpm *ConnectionPoolManager) SwapPrimary(host string, port int) error {
	cpm.mu.Lock()
	defer cpm.mu.Unlock()

	if host == "" {
		return fmt.Errorf("SwapPrimary: empty host")
	}
	if port <= 0 {
		port = 5432
	}
	if host == cpm.config.Host && port == cpm.config.Port {
		return fmt.Errorf("SwapPrimary: already connected to %s:%d", host, port)
	}

	logger.Info("Failover repoint: swapping DB connection to new primary %s:%d", host, port)

	newConfig := cpm.config
	newConfig.Host = host
	newConfig.Port = port

	newDB, err := cpm.createConnectionPool(newConfig)
	if err != nil {
		return fmt.Errorf("failed to create connection pool for %s:%d: %w", host, port, err)
	}
	if err := cpm.testConnectionPool(newDB); err != nil {
		_ = newDB.Close()
		return fmt.Errorf("new primary %s:%d connection test failed: %w", host, port, err)
	}

	if cpm.healthChecker != nil {
		cpm.healthChecker.Stop()
	}
	oldDB := cpm.currentDB
	cpm.currentDB = newDB
	cpm.config = newConfig
	cpm.healthChecker = NewHealthChecker(newDB, 30*time.Second, 5*time.Second)
	cpm.healthChecker.Start()
	go cpm.gracefulShutdown(oldDB)

	logger.Info("Failover repoint complete: gateway now uses primary %s:%d", host, port)
	return nil
}

// createConnectionPool creates a new database connection pool
func (cpm *ConnectionPoolManager) createConnectionPool(config DatabaseConfig) (*sql.DB, error) {
	// Password is already URL-encoded when coming from URL parsing,
	// but needs to be unescaped for direct PostgreSQL connection string
	unescapedPassword, err := url.QueryUnescape(config.Password)
	if err != nil {
		// If unescaping fails, use the password as-is (for backward compatibility)
		unescapedPassword = config.Password
	}

	// Build connection string
	connStr := fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=%s connect_timeout=%d",
		config.Host,
		config.Port,
		config.Username,
		unescapedPassword,
		config.Name,
		config.SSLMode,
		int(config.ConnectTimeout.Seconds()),
	)

	// Open database connection
	db, err := sql.Open("postgres", connStr)
	if err != nil {
		return nil, fmt.Errorf("failed to open database connection: %w", err)
	}

	// Configure connection pool settings
	db.SetMaxOpenConns(config.MaxOpenConns)
	db.SetMaxIdleConns(config.MaxIdleConns)
	db.SetConnMaxLifetime(config.ConnMaxLifetime)

	// Test the connection
	ctx, cancel := context.WithTimeout(context.Background(), config.ConnectTimeout)
	defer cancel()

	err = db.PingContext(ctx)
	if err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	logger.Info("Database connection pool created successfully")
	return db, nil
}

// testConnectionPool validates a connection pool
func (cpm *ConnectionPoolManager) testConnectionPool(db *sql.DB) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Test basic connectivity
	err := db.PingContext(ctx)
	if err != nil {
		return fmt.Errorf("connection pool ping failed: %w", err)
	}

	// Test query execution
	var result int
	err = db.QueryRowContext(ctx, "SELECT 1").Scan(&result)
	if err != nil {
		return fmt.Errorf("connection pool query test failed: %w", err)
	}

	// Test transaction capability
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("connection pool transaction test failed: %w", err)
	}
	defer func() {
		if err := tx.Rollback(); err != nil {
			logger.Warning("Failed to rollback transaction: %v", err)
		}
	}()

	err = tx.QueryRowContext(ctx, "SELECT 1").Scan(&result)
	if err != nil {
		return fmt.Errorf("connection pool transaction query test failed: %w", err)
	}

	logger.Info("Connection pool validation successful")
	return nil
}

// gracefulShutdown gracefully shuts down old connection pool
func (cpm *ConnectionPoolManager) gracefulShutdown(oldDB *sql.DB) {
	logger.Info("Starting graceful shutdown of old connection pool")

	// Wait for active connections to complete (with timeout)
	shutdownTimeout := 30 * time.Second
	timer := time.NewTimer(shutdownTimeout)
	defer timer.Stop()

	// Check connection stats periodically
	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-timer.C:
			logger.Warning("Graceful shutdown timeout reached, forcing close")
			_ = oldDB.Close()
			return

		case <-ticker.C:
			stats := oldDB.Stats()
			if stats.OpenConnections <= 0 {
				logger.Info("All connections closed, shutting down old pool")
				_ = oldDB.Close()
				return
			}
		}
	}
}

// GetConnectionStats returns current connection pool statistics
func (cpm *ConnectionPoolManager) GetConnectionStats() sql.DBStats {
	cpm.mu.RLock()
	defer cpm.mu.RUnlock()
	return cpm.currentDB.Stats()
}

// IsHealthy returns the current health status
func (cpm *ConnectionPoolManager) IsHealthy() bool {
	if cpm.healthChecker == nil {
		return false
	}
	return cpm.healthChecker.IsHealthy()
}

// ReloadConfigFromFile reloads database configuration from privycs.json
func (cpm *ConnectionPoolManager) ReloadConfigFromFile() error {
	config, err := cpm.configManager.LoadDatabaseConfig()
	if err != nil {
		return fmt.Errorf("failed to reload database config: %w", err)
	}

	// Check if password has changed
	if config.Password != cpm.config.Password {
		logger.Info("Database password changed detected, rotating connection pool")
		return cpm.RotatePassword(config.Password)
	}

	logger.Debug("Database configuration unchanged, no rotation needed")
	return nil
}

// startConfigReloadMonitor monitors for authentication failures and config changes
func (cpm *ConnectionPoolManager) startConfigReloadMonitor() {
	logger.Info("Starting database configuration reload monitor")

	ticker := time.NewTicker(10 * time.Second) // Check every 10 seconds
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			// Check if current connection is healthy
			if !cpm.IsHealthy() {
				logger.Warning("Database connection unhealthy, attempting config reload")
				if err := cpm.ReloadConfigFromFile(); err != nil {
					logger.Error("Config reload failed: %v", err)
				}
			}

		case newConfig := <-cpm.configReloadChan:
			logger.Info("Received config reload request")
			if newConfig.Password != cpm.config.Password {
				if err := cpm.RotatePassword(newConfig.Password); err != nil {
					logger.Error("Password rotation failed: %v", err)
				}
			}

		case <-cpm.stopReloadChan:
			logger.Info("Stopping configuration reload monitor")
			return
		}
	}
}

// TriggerConfigReload manually triggers a configuration reload
func (cpm *ConnectionPoolManager) TriggerConfigReload() {
	go func() {
		if err := cpm.ReloadConfigFromFile(); err != nil {
			logger.Error("Manual config reload failed: %v", err)
		}
	}()
}

// SaveConfigToFile saves database configuration reliably to privycs.json
func (cpm *ConnectionPoolManager) SaveConfigToFile(newPassword string) error {
	return cpm.configManager.SaveDatabasePassword(newPassword)
}

// ForceConnectionTest forces a new database connection to test current credentials
func (cpm *ConnectionPoolManager) ForceConnectionTest() error {
	// Create a temporary connection with current config to test credentials
	testDB, err := cpm.createConnectionPool(cpm.config)
	if err != nil {
		return fmt.Errorf("connection test failed: %w", err)
	}
	defer func() {
		_ = testDB.Close()
	}()

	// Test the connection
	if err := testDB.Ping(); err != nil {
		return fmt.Errorf("connection ping failed: %w", err)
	}

	return nil
}

// Close shuts down the connection pool manager
func (cpm *ConnectionPoolManager) Close() error {
	cpm.mu.Lock()
	defer cpm.mu.Unlock()

	// Stop config watcher
	if cpm.configWatcher != nil {
		cpm.configWatcher.Stop()
	}

	if cpm.healthChecker != nil {
		cpm.healthChecker.Stop()
	}

	if cpm.currentDB != nil {
		return cpm.currentDB.Close()
	}

	return nil
}

// GetDefaultDatabaseConfig returns default database configuration.
// MaxOpenConns and MaxIdleConns are resolved via resolveMaxOpenConns()
// so the PRIVYCS_DB_MAX_OPEN_CONNS env var can override the
// compile-time default without recompilation.
func GetDefaultDatabaseConfig() DatabaseConfig {
	maxOpen := resolveMaxOpenConns()
	return DatabaseConfig{
		Host:            "localhost",
		Port:            5432,
		Name:            "privycs",
		Username:        "privycs",
		Password:        "",
		SSLMode:         "disable",
		MaxConnections:  maxOpen,
		ConnectTimeout:  30 * time.Second,
		MaxIdleConns:    maxOpen / 5, // ~20% idle baseline
		MaxOpenConns:    maxOpen,
		ConnMaxLifetime: time.Hour,
	}
}

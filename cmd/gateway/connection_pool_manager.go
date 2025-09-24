package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"net/url"
	"sync"
	"time"

	_ "github.com/lib/pq"
)

// ConnectionPoolManager manages database connection pools with hot-swap capability
type ConnectionPoolManager struct {
	mu            sync.RWMutex
	currentDB     *sql.DB
	config        DatabaseConfig
	healthChecker *HealthChecker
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

// HealthChecker monitors database connection health
type HealthChecker struct {
	db            *sql.DB
	interval      time.Duration
	timeout       time.Duration
	isHealthy     bool
	lastCheck     time.Time
	mu            sync.RWMutex
	stopChan      chan bool
	healthyChan   chan bool
}

// NewConnectionPoolManager creates a new connection pool manager
func NewConnectionPoolManager(config DatabaseConfig) (*ConnectionPoolManager, error) {
	manager := &ConnectionPoolManager{
		config: config,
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

	log.Printf("INFO: Connection pool manager initialized successfully")
	return manager, nil
}

// GetDB returns the current database connection
func (cpm *ConnectionPoolManager) GetDB() *sql.DB {
	cpm.mu.RLock()
	defer cpm.mu.RUnlock()
	return cpm.currentDB
}

// RotatePassword performs hot-swap of database connection with new password
func (cpm *ConnectionPoolManager) RotatePassword(newPassword string) error {
	cpm.mu.Lock()
	defer cpm.mu.Unlock()

	log.Printf("INFO: Starting database password rotation with hot-swap")

	// Create new configuration with updated password
	newConfig := cpm.config
	newConfig.Password = newPassword

	// Step 1: Create new connection pool with new password
	log.Printf("INFO: Creating new connection pool with updated password")
	newDB, err := cpm.createConnectionPool(newConfig)
	if err != nil {
		return fmt.Errorf("failed to create new connection pool: %w", err)
	}

	// Step 2: Test new connection pool
	err = cpm.testConnectionPool(newDB)
	if err != nil {
		newDB.Close()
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

	// Step 7: Gracefully close old connection pool
	go cpm.gracefulShutdown(oldDB)

	log.Printf("SUCCESS: Database connection pool hot-swap completed successfully")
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
		db.Close()
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	log.Printf("INFO: Database connection pool created successfully")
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
	defer tx.Rollback()

	err = tx.QueryRowContext(ctx, "SELECT 1").Scan(&result)
	if err != nil {
		return fmt.Errorf("connection pool transaction query test failed: %w", err)
	}

	log.Printf("INFO: Connection pool validation successful")
	return nil
}

// gracefulShutdown gracefully shuts down old connection pool
func (cpm *ConnectionPoolManager) gracefulShutdown(oldDB *sql.DB) {
	log.Printf("INFO: Starting graceful shutdown of old connection pool")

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
			log.Printf("WARNING: Graceful shutdown timeout reached, forcing close")
			oldDB.Close()
			return

		case <-ticker.C:
			stats := oldDB.Stats()
			if stats.OpenConnections <= 0 {
				log.Printf("INFO: All connections closed, shutting down old pool")
				oldDB.Close()
				return
			}
			log.Printf("DEBUG: Waiting for %d connections to close", stats.OpenConnections)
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

// Close shuts down the connection pool manager
func (cpm *ConnectionPoolManager) Close() error {
	cpm.mu.Lock()
	defer cpm.mu.Unlock()

	if cpm.healthChecker != nil {
		cpm.healthChecker.Stop()
	}

	if cpm.currentDB != nil {
		return cpm.currentDB.Close()
	}

	return nil
}

// NewHealthChecker creates a new health checker
func NewHealthChecker(db *sql.DB, interval, timeout time.Duration) *HealthChecker {
	return &HealthChecker{
		db:          db,
		interval:    interval,
		timeout:     timeout,
		isHealthy:   false,
		stopChan:    make(chan bool),
		healthyChan: make(chan bool, 1),
	}
}

// Start begins health checking
func (hc *HealthChecker) Start() {
	go hc.healthCheckLoop()
}

// Stop stops health checking
func (hc *HealthChecker) Stop() {
	close(hc.stopChan)
}

// IsHealthy returns current health status
func (hc *HealthChecker) IsHealthy() bool {
	hc.mu.RLock()
	defer hc.mu.RUnlock()
	return hc.isHealthy
}

// GetLastCheck returns the last health check time
func (hc *HealthChecker) GetLastCheck() time.Time {
	hc.mu.RLock()
	defer hc.mu.RUnlock()
	return hc.lastCheck
}

// healthCheckLoop runs the health check loop
func (hc *HealthChecker) healthCheckLoop() {
	ticker := time.NewTicker(hc.interval)
	defer ticker.Stop()

	// Perform initial health check
	hc.performHealthCheck()

	for {
		select {
		case <-ticker.C:
			hc.performHealthCheck()
		case <-hc.stopChan:
			log.Printf("INFO: Health checker stopped")
			return
		}
	}
}

// performHealthCheck executes a health check
func (hc *HealthChecker) performHealthCheck() {
	ctx, cancel := context.WithTimeout(context.Background(), hc.timeout)
	defer cancel()

	healthy := true
	
	// Test database ping
	err := hc.db.PingContext(ctx)
	if err != nil {
		log.Printf("WARNING: Health check ping failed: %v", err)
		healthy = false
	}

	// Test simple query
	if healthy {
		var result int
		err = hc.db.QueryRowContext(ctx, "SELECT 1").Scan(&result)
		if err != nil {
			log.Printf("WARNING: Health check query failed: %v", err)
			healthy = false
		}
	}

	// Update health status
	hc.mu.Lock()
	previousHealth := hc.isHealthy
	hc.isHealthy = healthy
	hc.lastCheck = time.Now()
	hc.mu.Unlock()

	// Log health status changes
	if previousHealth != healthy {
		if healthy {
			log.Printf("INFO: Database connection health restored")
		} else {
			log.Printf("WARNING: Database connection health degraded")
		}
	}

	// Send health status to channel (non-blocking)
	select {
	case hc.healthyChan <- healthy:
	default:
	}
}

// GetDefaultDatabaseConfig returns default database configuration
func GetDefaultDatabaseConfig() DatabaseConfig {
	return DatabaseConfig{
		Host:            "localhost",
		Port:            5432,
		Name:            "privycs",
		Username:        "privycs",
		Password:        "",
		SSLMode:         "disable",
		MaxConnections:  25,
		ConnectTimeout:  30 * time.Second,
		MaxIdleConns:    10,
		MaxOpenConns:    25,
		ConnMaxLifetime: time.Hour,
	}
}
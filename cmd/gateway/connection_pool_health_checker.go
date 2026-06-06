package main

import (
	"context"
	"database/sql"
	"sync"
	"time"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"
)

// HealthChecker monitors database connection health
type HealthChecker struct {
	db          *sql.DB
	interval    time.Duration
	timeout     time.Duration
	isHealthy   bool
	lastCheck   time.Time
	mu          sync.RWMutex
	stopChan    chan bool
	healthyChan chan bool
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
			logger.Info("Health checker stopped")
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
		logger.Warning("Health check ping failed: %v", err)
		healthy = false
	}

	// Test simple query
	if healthy {
		_, err = repository.NewDBHealthSQL(hc.db).SelectOne(ctx)
		if err != nil {
			logger.Warning("Health check query failed: %v", err)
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
			logger.Info("Database connection health restored")
		} else {
			logger.Warning("Database connection health degraded")
		}
	}

	// Send health status to channel (non-blocking)
	select {
	case hc.healthyChan <- healthy:
	default:
	}
}

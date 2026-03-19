package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"time"
)

// WebAccessHealthChecker performs periodic health checks on all web access resources
type WebAccessHealthChecker struct {
	repo     *WebAccessRepository
	db       *sql.DB
	interval time.Duration
	stopCh   chan struct{}
}

// NewWebAccessHealthChecker creates a new health checker
func NewWebAccessHealthChecker(repo *WebAccessRepository, db *sql.DB) *WebAccessHealthChecker {
	return &WebAccessHealthChecker{
		repo:     repo,
		db:       db,
		interval: 30 * time.Second,
		stopCh:   make(chan struct{}),
	}
}

// Start begins the periodic health check loop
func (hc *WebAccessHealthChecker) Start() {
	log.Printf("[WebAccess] Health checker started (interval: %s)", hc.interval)

	ticker := time.NewTicker(hc.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			hc.checkAll()
		case <-hc.stopCh:
			log.Printf("[WebAccess] Health checker stopped")
			return
		}
	}
}

// Stop stops the health checker
func (hc *WebAccessHealthChecker) Stop() {
	close(hc.stopCh)
}

// checkAll runs health checks on all cached resources
func (hc *WebAccessHealthChecker) checkAll() {
	resources := hc.repo.GetAllCachedResources()
	if len(resources) == 0 {
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	for _, res := range resources {
		status, responseMs, errMsg := checkResourceHealthDetailed(res)
		if err := hc.repo.UpdateHealthStatus(ctx, res.ID, status); err != nil {
			log.Printf("[WebAccess] Failed to update health for %s: %v", res.Name, err)
		}
		// Record health history
		hc.recordHealthHistory(ctx, res.ID, status, responseMs, errMsg)
	}

	hc.repo.RefreshCache()
}

// recordHealthHistory saves a health check result to the history table
func (hc *WebAccessHealthChecker) recordHealthHistory(ctx context.Context, resourceID int, status string, responseMs int, errMsg string) {
	if hc.db == nil {
		return
	}
	_, err := hc.db.ExecContext(ctx, `
		INSERT INTO web_access_health_history (resource_id, status, response_ms, error_message)
		VALUES ($1, $2, $3, $4)
	`, resourceID, status, responseMs, errMsg)
	if err != nil {
		log.Printf("[WebAccess] Failed to record health history: %v", err)
	}
}

// checkResourceHealthDetailed performs a health check and returns status, response time, and error
func checkResourceHealthDetailed(res *WebAccessResource) (status string, responseMs int, errMsg string) {
	healthURL := fmt.Sprintf("%s://%s:%d%s", res.TargetProtocol, res.TargetHost, res.TargetPort, res.HealthCheckPath)

	client := &http.Client{
		Timeout: 5 * time.Second,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 3 {
				return fmt.Errorf("too many redirects")
			}
			return nil
		},
	}

	start := time.Now()
	resp, err := client.Get(healthURL)
	elapsed := time.Since(start)
	responseMs = int(elapsed.Milliseconds())

	if err != nil {
		return "unhealthy", responseMs, err.Error()
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 200 && resp.StatusCode < 500 {
		return "healthy", responseMs, ""
	}
	return "unhealthy", responseMs, fmt.Sprintf("HTTP %d", resp.StatusCode)
}

// checkResourceHealth is a simplified version for manual trigger (backwards compat)
func checkResourceHealth(res *WebAccessResource) string {
	status, _, _ := checkResourceHealthDetailed(res)
	return status
}

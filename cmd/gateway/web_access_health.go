package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"time"
)

// WebAccessHealthChecker performs periodic health checks on all web access resources
type WebAccessHealthChecker struct {
	repo     *WebAccessRepository
	interval time.Duration
	stopCh   chan struct{}
}

// NewWebAccessHealthChecker creates a new health checker
func NewWebAccessHealthChecker(repo *WebAccessRepository) *WebAccessHealthChecker {
	return &WebAccessHealthChecker{
		repo:     repo,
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
		status := checkResourceHealth(res)
		if err := hc.repo.UpdateHealthStatus(ctx, res.ID, status); err != nil {
			log.Printf("[WebAccess] Failed to update health for %s: %v", res.Name, err)
		}
	}

	// Also refresh cache to pick up any external changes
	hc.repo.RefreshCache()
}

// checkResourceHealth performs a single HTTP health check
func checkResourceHealth(res *WebAccessResource) string {
	healthURL := fmt.Sprintf("%s://%s:%d%s", res.TargetProtocol, res.TargetHost, res.TargetPort, res.HealthCheckPath)

	client := &http.Client{
		Timeout: 5 * time.Second,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			// Follow up to 3 redirects
			if len(via) >= 3 {
				return fmt.Errorf("too many redirects")
			}
			return nil
		},
	}

	resp, err := client.Get(healthURL)
	if err != nil {
		return "unhealthy"
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 200 && resp.StatusCode < 500 {
		return "healthy"
	}
	return "unhealthy"
}

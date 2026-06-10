package main

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"database/sql"
	"fmt"
	"net/http"
	"time"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"
)

// WebAccessHealthChecker performs periodic health checks on all web access resources
// respecting per-resource health_check_interval_seconds
type WebAccessHealthChecker struct {
	repo      *repository.WebAccessRepository
	db        *sql.DB
	stopCh    chan struct{}
	lastCheck map[int]time.Time // key: resource ID -> last check time
}

// NewWebAccessHealthChecker creates a new health checker
func NewWebAccessHealthChecker(repo *repository.WebAccessRepository, db *sql.DB) *WebAccessHealthChecker {
	return &WebAccessHealthChecker{
		repo:      repo,
		db:        db,
		stopCh:    make(chan struct{}),
		lastCheck: make(map[int]time.Time),
	}
}

// Start begins the periodic health check loop.
// Ticks every 5 seconds but only checks resources whose interval has elapsed.
func (hc *WebAccessHealthChecker) Start() {
	logger.Info("[WebAccess] Health checker started (per-resource intervals)")

	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			hc.checkDue()
		case <-hc.stopCh:
			logger.Info("[WebAccess] Health checker stopped")
			return
		}
	}
}

// Stop stops the health checker
func (hc *WebAccessHealthChecker) Stop() {
	close(hc.stopCh)
}

// checkDue runs health checks only on resources whose interval has elapsed
func (hc *WebAccessHealthChecker) checkDue() {
	resources := hc.repo.GetAllCachedResources()
	if len(resources) == 0 {
		return
	}

	now := time.Now()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	checked := 0
	for _, res := range resources {
		interval := time.Duration(res.HealthCheckIntervalSeconds) * time.Second
		if interval < 15*time.Second {
			interval = 30 * time.Second
		}

		last, exists := hc.lastCheck[res.ID]
		if exists && now.Sub(last) < interval {
			continue // not due yet
		}

		status, responseMs, errMsg := checkResourceHealthDetailed(res)
		if err := hc.repo.UpdateHealthStatus(ctx, res.ID, status); err != nil {
			logger.Info("[WebAccess] Failed to update health for %s: %v", res.Name, err)
		}
		hc.recordHealthHistory(ctx, res.ID, status, responseMs, errMsg)
		hc.lastCheck[res.ID] = now
		checked++
	}

	if checked > 0 {
		hc.repo.RefreshCache()
	}
}

// recordHealthHistory saves a health check result to the history table
func (hc *WebAccessHealthChecker) recordHealthHistory(ctx context.Context, resourceID int, status string, responseMs int, errMsg string) {
	if hc.db == nil {
		return
	}
	err := repository.NewWebAccessHealthSQL(hc.db).
		InsertHealthHistory(ctx, resourceID, status, responseMs, errMsg)
	if err != nil {
		logger.Info("[WebAccess] Failed to record health history: %v", err)
	}
}

// checkResourceHealthDetailed performs a health check and returns status, response time, and error
func checkResourceHealthDetailed(res *repository.WebAccessResource) (status string, responseMs int, errMsg string) {
	healthURL := fmt.Sprintf("%s://%s:%d%s", res.TargetProtocol, res.TargetHost, res.TargetPort, res.HealthCheckPath)

	client := &http.Client{
		Timeout: 5 * time.Second,
		// Don't follow redirects: a 3xx means the upstream is up and answering,
		// which is healthy. Following can hit redirect loops (controllers that
		// bounce / -> /login) or unreachable internal hostnames.
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}

	// For https targets honour the same per-resource TLS options the proxy uses
	// (self-signed internal certs / custom CA / SNI) -- otherwise a reachable
	// https backend such as a UniFi controller reports unhealthy on a
	// certificate error that the proxy itself skips.
	if res.TargetProtocol == "https" {
		// #nosec G402 -- mirrors the per-resource proxy transport; operator opt-in.
		tlsCfg := &tls.Config{InsecureSkipVerify: res.InsecureSkipVerify}
		if res.TLSServername != "" {
			tlsCfg.ServerName = res.TLSServername
		}
		if res.TargetCACert != "" {
			pool := x509.NewCertPool()
			if pool.AppendCertsFromPEM([]byte(res.TargetCACert)) {
				tlsCfg.RootCAs = pool
			}
		}
		client.Transport = &http.Transport{TLSClientConfig: tlsCfg}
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
func checkResourceHealth(res *repository.WebAccessResource) string {
	status, _, _ := checkResourceHealthDetailed(res)
	return status
}

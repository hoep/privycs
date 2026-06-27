package vpn

import (
	"context"
	"fmt"
	"time"
)

// NewHealthChecker creates a new health checker
func NewHealthChecker(interval time.Duration) *HealthChecker {
	return &HealthChecker{
		interval:    interval,
		enabled:     false,
		callbacks:   make([]HealthCallback, 0),
		lastResults: make(map[string]HealthResult),
	}
}

// Start starts the health checker
func (hc *HealthChecker) Start(ctx context.Context) error {
	hc.mutex.Lock()
	defer hc.mutex.Unlock()

	if hc.enabled {
		return fmt.Errorf("health checker is already running")
	}

	hc.ctx, hc.cancel = context.WithCancel(ctx)
	hc.enabled = true

	// Start health checking goroutine. Pass the ctx by value (read here under the
	// lock) so the loop never reads hc.ctx -- that would race a later Start().
	go hc.healthCheckLoop(hc.ctx)

	return nil
}

// Stop stops the health checker
func (hc *HealthChecker) Stop() error {
	hc.mutex.Lock()
	defer hc.mutex.Unlock()

	if !hc.enabled {
		return fmt.Errorf("health checker is not running")
	}

	hc.cancel()
	hc.enabled = false

	return nil
}

// AddCallback adds a health status change callback
func (hc *HealthChecker) AddCallback(callback HealthCallback) {
	hc.mutex.Lock()
	defer hc.mutex.Unlock()
	hc.callbacks = append(hc.callbacks, callback)
}

// GetResults returns the latest health check results
func (hc *HealthChecker) GetResults() map[string]HealthResult {
	// Proper mutex lock to prevent race conditions
	hc.mutex.RLock()
	defer hc.mutex.RUnlock()

	// Return a copy to prevent concurrent map access
	results := make(map[string]HealthResult)
	for k, v := range hc.lastResults {
		results[k] = v
	}

	return results
}

// healthCheckLoop runs the health check loop
func (hc *HealthChecker) healthCheckLoop(ctx context.Context) {
	ticker := time.NewTicker(hc.interval)
	defer ticker.Stop()

	// Run initial check
	hc.performHealthChecks()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			hc.performHealthChecks()
		}
	}
}

// performHealthChecks performs health checks on all services
func (hc *HealthChecker) performHealthChecks() {
	services := []string{
		"wireguard",
		"openvpn",
		"split_tunnel",
		"kill_switch",
		"performance",
		"system",
	}

	for _, service := range services {
		result := hc.checkServiceHealth(service)

		// Store result with proper mutex protection
		hc.mutex.Lock()
		oldResult, exists := hc.lastResults[service]
		hc.lastResults[service] = result
		hc.mutex.Unlock()

		// Notify callbacks if status changed. Snapshot under the lock so this does
		// not race AddCallback appending to hc.callbacks.
		if !exists || oldResult.Healthy != result.Healthy {
			hc.mutex.RLock()
			callbacks := append([]HealthCallback(nil), hc.callbacks...)
			hc.mutex.RUnlock()
			for _, callback := range callbacks {
				go callback(service, result)
			}
		}
	}
}

// checkServiceHealth checks the health of a specific service
func (hc *HealthChecker) checkServiceHealth(service string) HealthResult {
	start := time.Now()
	result := HealthResult{
		Service:   service,
		Timestamp: start,
		Healthy:   false,
		Metrics:   make(map[string]interface{}),
	}

	switch service {
	case "wireguard":
		result = hc.checkWireGuardHealth()
	case "openvpn":
		result = hc.checkOpenVPNHealth()
	case "split_tunnel":
		result = hc.checkSplitTunnelHealth()
	case "kill_switch":
		result = hc.checkKillSwitchHealth()
	case "performance":
		result = hc.checkPerformanceHealth()
	case "system":
		result = hc.checkSystemHealth()
	default:
		result.Error = fmt.Sprintf("unknown service: %s", service)
	}

	result.ResponseTime = time.Since(start)
	result.Timestamp = start

	return result
}

// Simplified health check methods for compilation
func (hc *HealthChecker) checkWireGuardHealth() HealthResult {
	result := HealthResult{
		Service: "wireguard",
		Healthy: true,
		Metrics: make(map[string]interface{}),
	}
	result.Metrics["status"] = "simulated"
	return result
}

func (hc *HealthChecker) checkOpenVPNHealth() HealthResult {
	result := HealthResult{
		Service: "openvpn",
		Healthy: true,
		Metrics: make(map[string]interface{}),
	}
	result.Metrics["status"] = "simulated"
	return result
}

func (hc *HealthChecker) checkSplitTunnelHealth() HealthResult {
	result := HealthResult{
		Service: "split_tunnel",
		Healthy: true,
		Metrics: make(map[string]interface{}),
	}
	result.Metrics["status"] = "simulated"
	return result
}

func (hc *HealthChecker) checkKillSwitchHealth() HealthResult {
	result := HealthResult{
		Service: "kill_switch",
		Healthy: true,
		Metrics: make(map[string]interface{}),
	}
	result.Metrics["status"] = "simulated"
	return result
}

func (hc *HealthChecker) checkPerformanceHealth() HealthResult {
	result := HealthResult{
		Service: "performance",
		Healthy: true,
		Metrics: make(map[string]interface{}),
	}
	result.Metrics["status"] = "simulated"
	return result
}

func (hc *HealthChecker) checkSystemHealth() HealthResult {
	result := HealthResult{
		Service: "system",
		Healthy: true,
		Metrics: make(map[string]interface{}),
	}
	result.Metrics["status"] = "simulated"
	return result
}

package main

import (
	"crypto/tls"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"os"
	"strconv"
	"sync"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// HealthCheckRequest represents a single health check to perform
type HealthCheckRequest struct {
	ServiceID      int    `json:"service_id"`
	InternalIP     string `json:"internal_ip"`
	Port           int    `json:"port"`
	CheckType      string `json:"check_type"`
	CheckPath      string `json:"check_path,omitempty"`
	TimeoutSeconds int    `json:"timeout_seconds"`
	Protocol       string `json:"protocol"`
	SkipTLS        bool   `json:"skip_tls,omitempty"`
}

// HealthCheckResult represents the result of a health check
type HealthCheckResult struct {
	ServiceID      int    `json:"service_id"`
	Status         string `json:"status"`
	ResponseTimeMs *int   `json:"response_time_ms,omitempty"`
	Error          string `json:"error,omitempty"`
}

// handleServiceHealthCheck processes health check requests from the gateway
func (w *WebSocketAgent) handleServiceHealthCheck(msg GatewayMessage) {
	checksRaw, ok := msg.Data["checks"]
	if !ok {
		logger.Error("Invalid service_health_check message - missing checks field")
		return
	}

	checksJSON, err := json.Marshal(checksRaw)
	if err != nil {
		logger.Error("Failed to marshal health checks: %v", err)
		return
	}

	var checks []HealthCheckRequest
	if err := json.Unmarshal(checksJSON, &checks); err != nil {
		logger.Error("Failed to unmarshal health checks: %v", err)
		return
	}

	logger.Info("Performing %d health checks", len(checks))

	// Run health checks (could be parallelized for large numbers)
	// Side by side: one after the other, a few services that do not answer took
	// longer than the interval between two rounds.
	results := make([]HealthCheckResult, len(checks))
	slots := make(chan struct{}, 10)
	var wg sync.WaitGroup
	for i, check := range checks {
		wg.Add(1)
		go func() {
			defer wg.Done()
			slots <- struct{}{}
			results[i] = performHealthCheck(check)
			<-slots
		}()
	}
	wg.Wait()

	// Send results back to gateway
	response := GatewayMessage{
		Type:      "service_health_result",
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"results": results,
		},
	}

	if err := w.sendMessage(response); err != nil {
		logger.Error("Failed to send health check results: %v", err)
	} else {
		logger.Debug("Sent %d health check results to gateway", len(results))
	}
}

// performHealthCheck executes a single health check based on its type
func performHealthCheck(check HealthCheckRequest) HealthCheckResult {
	timeout := time.Duration(check.TimeoutSeconds) * time.Second
	if timeout <= 0 {
		timeout = 5 * time.Second
	}

	start := time.Now()
	var err error

	switch check.CheckType {
	case "tcp_port":
		err = checkTCP(check.InternalIP, check.Port, timeout)
	case "http_get":
		err = checkHTTP("GET", check.InternalIP, check.Port, check.CheckPath, check.Protocol, timeout, check.SkipTLS)
	case "https_get":
		err = checkHTTP("GET", check.InternalIP, check.Port, check.CheckPath, "https", timeout, check.SkipTLS)
	case "http_head":
		err = checkHTTP("HEAD", check.InternalIP, check.Port, check.CheckPath, check.Protocol, timeout, check.SkipTLS)
	case "icmp_ping":
		err = checkICMP(check.InternalIP, timeout)
	default:
		return HealthCheckResult{
			ServiceID: check.ServiceID,
			Status:    "unknown",
			Error:     fmt.Sprintf("unsupported check type: %s", check.CheckType),
		}
	}

	elapsed := time.Since(start)
	responseMs := int(elapsed.Milliseconds())

	if err != nil {
		return HealthCheckResult{
			ServiceID:      check.ServiceID,
			Status:         "unhealthy",
			ResponseTimeMs: &responseMs,
			Error:          err.Error(),
		}
	}

	return HealthCheckResult{
		ServiceID:      check.ServiceID,
		Status:         "healthy",
		ResponseTimeMs: &responseMs,
	}
}

// checkTCP performs a TCP port connectivity check
func checkTCP(ip string, port int, timeout time.Duration) error {
	addr := net.JoinHostPort(ip, fmt.Sprintf("%d", port))
	conn, err := net.DialTimeout("tcp", addr, timeout)
	if err != nil {
		return fmt.Errorf("TCP connect failed: %w", err)
	}
	_ = conn.Close()
	return nil
}

// checkHTTP performs an HTTP(S) health check
func checkHTTP(method, ip string, port int, path, protocol string, timeout time.Duration, skipTLSPerService bool) error {
	scheme := "http"
	if protocol == "https" || port == 443 {
		scheme = "https"
	}

	if path == "" {
		path = "/"
	}

	url := fmt.Sprintf("%s://%s%s", scheme, net.JoinHostPort(ip, strconv.Itoa(port)), path)

	// TLS verification: skip per-service when the service opts in, or globally via env.
	// Per-service toggle (skipTLSPerService) covers internal hosts with self-signed certs
	// without weakening verification for every other service.
	skipTLS := skipTLSPerService || os.Getenv("PRIVYCS_SKIP_TLS_VERIFY") == "true"
	client := &http.Client{
		Timeout: timeout,
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{InsecureSkipVerify: skipTLS}, // #nosec G402 -- configurable for self-signed internal certs
		},
	}

	req, err := http.NewRequest(method, url, nil)
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("User-Agent", "Privycs-HealthCheck/1.0")

	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("HTTP request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 200 && resp.StatusCode < 400 {
		return nil
	}
	return fmt.Errorf("HTTP %d %s", resp.StatusCode, resp.Status)
}

// checkICMP performs a basic ICMP ping check using the system ping command
func checkICMP(ip string, timeout time.Duration) error {
	timeoutSecs := int(timeout.Seconds())
	if timeoutSecs < 1 {
		timeoutSecs = 1
	}

	cmd := execCommand("ping", "-c", "1", "-W", fmt.Sprintf("%d", timeoutSecs), ip)
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("ping failed: %w (output: %s)", err, string(output))
	}
	return nil
}

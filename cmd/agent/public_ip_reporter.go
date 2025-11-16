package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// PublicIPReporter reports public IPs to gateway
type PublicIPReporter struct {
	gatewayURL string
	agentID    string
	detector   *PublicIPDetector
}

// NewPublicIPReporter creates a new reporter
func NewPublicIPReporter(gatewayURL string, agentID string) *PublicIPReporter {
	return &PublicIPReporter{
		gatewayURL: gatewayURL,
		agentID:    agentID,
		detector:   NewPublicIPDetector(),
	}
}

// DetectAndReport detects public IPs and reports to gateway
func (r *PublicIPReporter) DetectAndReport() error {
	logger.Info("[INFO] Starting public IP detection...")

	// Detect IPs
	ipv4, ipv6, err := r.detector.DetectPublicIPs()
	if err != nil {
		logger.Error("Failed to detect public IPs: %v", err)
		return err
	}

	// Get hostname
	hostname, err := os.Hostname()
	if err != nil {
		logger.Warning("Failed to get hostname: %v", err)
		hostname = ""
	}

	// Report to gateway
	return r.reportToGateway(ipv4, ipv6, hostname)
}

// reportToGateway sends public IPs to gateway via HTTP API
func (r *PublicIPReporter) reportToGateway(ipv4, ipv6, hostname string) error {
	// First check if gateway already has endpoint configuration
	// This prevents auto-detection from overwriting manual admin configuration
	checkURL := fmt.Sprintf("%s/api/v1/agent/%s/config/endpoint", r.gatewayURL, r.agentID)
	checkReq, _ := http.NewRequest("GET", checkURL, nil)
	checkReq.Header.Set("User-Agent", "Privycs-Agent/2.0")

	client := &http.Client{Timeout: 10 * time.Second}
	checkResp, err := client.Do(checkReq)

	// If endpoint config exists and is managed by gateway, don't auto-report
	if err == nil && checkResp.StatusCode == http.StatusOK {
		defer func() {
			if err := checkResp.Body.Close(); err != nil {
				// Failed to close response body
			}
		}()
		var existingConfig map[string]interface{}
		if json.NewDecoder(checkResp.Body).Decode(&existingConfig) == nil {
			if managed, ok := existingConfig["managed_by_gateway"].(bool); ok && managed {
				logger.Info("[INFO] Endpoint configuration is managed by gateway - skipping auto-detection")
				return nil
			}
		}
	}

	payload := map[string]interface{}{
		"public_ipv4":        ipv4,
		"public_ipv6":        ipv6,
		"managed_by_gateway": false, // Auto-detected values
	}

	// Add hostname if available
	if hostname != "" {
		// Generate FQDN suggestion (hostname.vpn.privycs.local)
		fqdnSuggestion := fmt.Sprintf("%s.vpn.privycs.local", hostname)
		payload["public_fqdn"] = fqdnSuggestion
	}

	// Auto-select preference based on what we have
	if ipv4 != "" && ipv6 != "" {
		payload["endpoint_preference"] = "auto"
	} else if ipv4 != "" {
		payload["endpoint_preference"] = "ipv4"
	} else if ipv6 != "" {
		payload["endpoint_preference"] = "ipv6"
	}

	jsonData, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to marshal payload: %w", err)
	}

	url := fmt.Sprintf("%s/api/v1/agent/%s/endpoints", r.gatewayURL, r.agentID)
	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "Privycs-Agent/2.0")

	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send request: %w", err)
	}
	defer func() {
		if err := resp.Body.Close(); err != nil {
			// Failed to close response body
		}
	}()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("gateway returned status %d", resp.StatusCode)
	}

	logger.Info("Successfully reported public IPs to gateway - IPv4: %s, IPv6: %s", ipv4, ipv6)
	return nil
}

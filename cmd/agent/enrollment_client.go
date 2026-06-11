package main

import (
	"crypto/tls"
	"encoding/json"
	"fmt"
	"os"
	"runtime"
	"time"

	"github.com/gorilla/websocket"
	"github.com/hoep/privycs/internal/version"
	"github.com/hoep/privycs/pkg/logger"
)

// enrollWithGateway performs the enrollment handshake with the gateway
// It sends an enroll_auth message with the enrollment token and receives
// the permanent JWT token and agent configuration in return.
func enrollWithGateway(config *PrivycsConfig) error {
	gatewayURL := config.Agent.GatewayURL
	enrollmentToken := config.Agent.EnrollmentToken

	if gatewayURL == "" {
		return fmt.Errorf("gateway_url is required for enrollment")
	}
	if enrollmentToken == "" {
		return fmt.Errorf("enrollment_token is required for enrollment")
	}

	hostname, err := os.Hostname()
	if err != nil {
		hostname = "unknown"
	}

	logger.Info("Starting enrollment with gateway: %s", gatewayURL)

	// Connect to gateway WebSocket
	// TLS verification: skip only if explicitly configured via environment variable
	skipTLS := os.Getenv("PRIVYCS_SKIP_TLS_VERIFY") == "true"
	dialer := websocket.Dialer{
		TLSClientConfig:  &tls.Config{InsecureSkipVerify: skipTLS}, // #nosec G402 -- configurable for self-signed certs
		HandshakeTimeout: 10 * time.Second,
	}
	if skipTLS {
		logger.Warning("TLS verification disabled for enrollment (PRIVYCS_SKIP_TLS_VERIFY=true)")
	}

	conn, _, err := dialer.Dial(gatewayURL, nil)
	if err != nil {
		return fmt.Errorf("failed to connect to gateway for enrollment: %w", err)
	}
	defer func() { _ = conn.Close() }()

	// Send enrollment auth message
	enrollMsg := GatewayMessage{
		Type:      "enroll_auth",
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"enrollment_token":     enrollmentToken,
			"hostname":             hostname,
			"os":                   runtime.GOOS,
			"arch":                 runtime.GOARCH,
			"agent_version":        version.Version,
			"wireguard_public_key": "", // Will be generated after enrollment
		},
	}

	if err := conn.WriteJSON(enrollMsg); err != nil {
		return fmt.Errorf("failed to send enrollment message: %w", err)
	}

	logger.Info("Enrollment request sent, waiting for response...")

	// Wait for enrollment result
	_ = conn.SetReadDeadline(time.Now().Add(30 * time.Second))
	var response GatewayMessage
	if err := conn.ReadJSON(&response); err != nil {
		return fmt.Errorf("failed to read enrollment response: %w", err)
	}

	if response.Type != "enroll_result" {
		return fmt.Errorf("unexpected response type: %s", response.Type)
	}

	success, _ := response.Data["success"].(bool)
	if !success {
		errMsg, _ := response.Data["message"].(string)
		return fmt.Errorf("enrollment rejected: %s", errMsg)
	}

	agentID, _ := response.Data["agent_id"].(string)
	jwtToken, _ := response.Data["jwt_token"].(string)

	if agentID == "" || jwtToken == "" {
		return fmt.Errorf("enrollment response missing agent_id or jwt_token")
	}

	// Extract config from enrollment result
	enrollConfig, _ := response.Data["config"].(map[string]interface{})
	location := ""
	if enrollConfig != nil {
		if loc, ok := enrollConfig["location"].(string); ok {
			location = loc
		}
	}

	logger.Info("Enrollment successful: agent_id=%s location=%s", agentID, location)

	// Update the config with enrollment results
	config.Agent.ServerID = agentID
	config.Agent.Location = location
	config.Agent.EnrollmentToken = "" // Clear the one-time token
	config.Agent.JWTToken = jwtToken  // Store the permanent JWT

	// Write updated config back to disk
	if err := writeUpdatedConfig(config); err != nil {
		return fmt.Errorf("failed to write updated config after enrollment: %w", err)
	}

	// Clear the cached config so it gets reloaded
	privycsConfig = nil

	logger.Info("Configuration updated with enrollment results")
	return nil
}

// writeUpdatedConfig writes the updated configuration to the config file
func writeUpdatedConfig(config *PrivycsConfig) error {
	configPath := getConfigPath()

	data, err := json.MarshalIndent(config, "", "    ")
	if err != nil {
		return fmt.Errorf("failed to marshal config: %w", err)
	}

	if err := os.WriteFile(configPath, data, 0600); err != nil {
		return fmt.Errorf("failed to write config to %s: %w", configPath, err)
	}

	logger.Info("Updated config written to %s", configPath)
	return nil
}

package main

import (
	"bufio"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"
)

// ConnectionConfig holds all info needed to establish a proxied connection
type ConnectionConfig struct {
	ServerEndpoint string        // host:port of the WireGuard server
	ServerPort     int           // WireGuard listen port
	Timeout        time.Duration // Per-method timeout
	NATTraversal   *NATTraversalInfo
}

// NATTraversalInfo mirrors the gateway's ClientNATTraversalInfo
type NATTraversalInfo struct {
	STUNServer     string `json:"stun_server"`
	TURNServer     string `json:"turn_server"`
	TURNSServer    string `json:"turns_server"`
	TURNUsername   string `json:"turn_username"`
	TURNCredential string `json:"turn_credential"`
	ExpiresAt      int64  `json:"expires_at"`
	TCPTunnelHost  string `json:"tcp_tunnel_host"`
	TCPTunnelPort  int    `json:"tcp_tunnel_port"`
}

// LoadFromConfFile parses a WireGuard .conf file to extract the server endpoint
func LoadFromConfFile(path string) (*ConnectionConfig, error) {
	// #nosec G304 -- privycs-connect reads its own config/state/update file at an internal path
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("cannot open config file: %w", err)
	}
	defer f.Close()

	cfg := &ConnectionConfig{
		ServerPort: 51820,
		Timeout:    5 * time.Second,
	}

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			continue
		}

		key := strings.TrimSpace(parts[0])
		value := strings.TrimSpace(parts[1])

		switch key {
		case "Endpoint":
			cfg.ServerEndpoint = value
			// Extract port
			if colonIdx := strings.LastIndex(value, ":"); colonIdx != -1 {
				_, _ = fmt.Sscan(value[colonIdx+1:], &cfg.ServerPort)
			}
		}
	}

	if cfg.ServerEndpoint == "" {
		return nil, fmt.Errorf("no Endpoint found in config file")
	}

	return cfg, nil
}

// FetchFromAPI fetches peer client config and NAT traversal info from gateway API
func FetchFromAPI(gatewayURL, token, peerID string) (*ConnectionConfig, error) {
	url := fmt.Sprintf("%s/api/v1/wireguard/peers/%s/client-config", strings.TrimRight(gatewayURL, "/"), peerID)

	client := &http.Client{
		Timeout: 10 * time.Second,
		Transport: &http.Transport{
			// #nosec G402 -- insecureTLS is false by default; verification is skipped only when the user passes the explicit --insecure/-k flag (curl-style opt-out for self-signed gateways)
			TLSClientConfig: &tls.Config{InsecureSkipVerify: insecureTLS},
		},
	}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("API request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API returned status %d", resp.StatusCode)
	}

	var result struct {
		Success bool `json:"success"`
		Config  struct {
			ServerEndpoint string `json:"server_endpoint"`
			ServerPort     int    `json:"server_port"`
		} `json:"config"`
		NATTraversal *NATTraversalInfo `json:"nat_traversal"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode API response: %w", err)
	}

	if !result.Success {
		return nil, fmt.Errorf("API returned success=false")
	}

	endpoint := result.Config.ServerEndpoint
	if result.Config.ServerPort > 0 {
		endpoint = fmt.Sprintf("%s:%d", endpoint, result.Config.ServerPort)
	}

	return &ConnectionConfig{
		ServerEndpoint: endpoint,
		ServerPort:     result.Config.ServerPort,
		Timeout:        5 * time.Second,
		NATTraversal:   result.NATTraversal,
	}, nil
}

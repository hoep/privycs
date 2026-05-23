package main

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"github.com/hoep/privycs/pkg/logger"
	"io"
	"net"
	"net/http"
	"strings"
	"time"
)

// cloudflareAPI is the base URL for the Cloudflare API
const cloudflareAPI = "https://api.cloudflare.com/client/v4"

// CloudflareDNSManager handles automatic DNS record management for web access domains
type CloudflareDNSManager struct {
	apiToken string
	db       *sql.DB
}

// NewCloudflareDNSManager creates a manager by loading the API token from ssl_configurations
func NewCloudflareDNSManager(db *sql.DB, baseDomain string) (*CloudflareDNSManager, error) {
	apiToken, _, err := loadCloudflareCredentials(db, baseDomain)
	if err != nil {
		return nil, err
	}
	return &CloudflareDNSManager{apiToken: apiToken, db: db}, nil
}

// SetupWildcardDNS creates A and AAAA wildcard records for a web access domain.
// Records: *.baseDomain -> serverIPv4 (A) + serverIPv6 (AAAA)
func (m *CloudflareDNSManager) SetupWildcardDNS(ctx context.Context, baseDomain string) ([]string, error) {
	ipv4, ipv6, err := m.detectServerIPs()
	if err != nil {
		return nil, fmt.Errorf("failed to detect server IPs: %v", err)
	}

	zoneID, err := m.getZoneID(ctx, baseDomain)
	if err != nil {
		return nil, fmt.Errorf("failed to find Cloudflare zone: %v", err)
	}

	recordName := "*." + baseDomain
	var created []string

	// Create A record (IPv4)
	if ipv4 != "" {
		if err := m.upsertDNSRecord(ctx, zoneID, "A", recordName, ipv4); err != nil {
			return created, fmt.Errorf("failed to create A record: %v", err)
		}
		created = append(created, fmt.Sprintf("A %s -> %s", recordName, ipv4))
	}

	// Create AAAA record (IPv6)
	if ipv6 != "" {
		if err := m.upsertDNSRecord(ctx, zoneID, "AAAA", recordName, ipv6); err != nil {
			return created, fmt.Errorf("failed to create AAAA record: %v", err)
		}
		created = append(created, fmt.Sprintf("AAAA %s -> %s", recordName, ipv6))
	}

	// Also create records for the base domain itself (needed for cert validation)
	if ipv4 != "" {
		if err := m.upsertDNSRecord(ctx, zoneID, "A", baseDomain, ipv4); err != nil {
			logger.Info("[CloudflareDNS] Warning: failed to create base A record: %v", err)
		} else {
			created = append(created, fmt.Sprintf("A %s -> %s", baseDomain, ipv4))
		}
	}
	if ipv6 != "" {
		if err := m.upsertDNSRecord(ctx, zoneID, "AAAA", baseDomain, ipv6); err != nil {
			logger.Info("[CloudflareDNS] Warning: failed to create base AAAA record: %v", err)
		} else {
			created = append(created, fmt.Sprintf("AAAA %s -> %s", baseDomain, ipv6))
		}
	}

	logger.Info("[CloudflareDNS] Created %d DNS records for %s", len(created), baseDomain)
	return created, nil
}

// RemoveWildcardDNS removes A and AAAA wildcard records for a web access domain
func (m *CloudflareDNSManager) RemoveWildcardDNS(ctx context.Context, baseDomain string) (int, error) {
	zoneID, err := m.getZoneID(ctx, baseDomain)
	if err != nil {
		return 0, fmt.Errorf("failed to find Cloudflare zone: %v", err)
	}

	recordName := "*." + baseDomain
	removed := 0

	// Find and delete wildcard records
	for _, name := range []string{recordName, baseDomain} {
		for _, rtype := range []string{"A", "AAAA"} {
			ids, findErr := m.findDNSRecords(ctx, zoneID, rtype, name)
			if findErr != nil {
				continue
			}
			for _, id := range ids {
				if delErr := m.deleteDNSRecord(ctx, zoneID, id); delErr == nil {
					removed++
				}
			}
		}
	}

	logger.Info("[CloudflareDNS] Removed %d DNS records for %s", removed, baseDomain)
	return removed, nil
}

// detectServerIPs reads the server's public IPv4 and IPv6 from agent_configurations or network interfaces
func (m *CloudflareDNSManager) detectServerIPs() (ipv4, ipv6 string, err error) {
	// Try agent_configurations first
	row := m.db.QueryRowContext(context.Background(), `
		SELECT COALESCE(public_ipv4, ''), COALESCE(public_ipv6, '')
		FROM agent_configurations
		WHERE public_ipv4 IS NOT NULL AND public_ipv4 != ''
		ORDER BY agent_id ASC LIMIT 1
	`)
	_ = row.Scan(&ipv4, &ipv6)

	// Fallback to network interfaces if DB has no data
	if ipv4 == "" {
		if addrs, lookupErr := net.InterfaceAddrs(); lookupErr == nil {
			for _, addr := range addrs {
				if ipnet, ok := addr.(*net.IPNet); ok && !ipnet.IP.IsLoopback() && !ipnet.IP.IsPrivate() {
					if ipnet.IP.To4() != nil && ipv4 == "" {
						ipv4 = ipnet.IP.String()
					} else if ipnet.IP.To4() == nil && ipv6 == "" {
						ipv6 = ipnet.IP.String()
					}
				}
			}
		}
	}

	if ipv4 == "" {
		return "", "", fmt.Errorf("no public IPv4 address found")
	}
	return ipv4, ipv6, nil
}

// getZoneID finds the Cloudflare zone ID for a domain by walking up the hierarchy
func (m *CloudflareDNSManager) getZoneID(ctx context.Context, domain string) (string, error) {
	parts := strings.Split(domain, ".")
	for i := 0; i < len(parts)-1; i++ {
		candidate := strings.Join(parts[i:], ".")
		url := fmt.Sprintf("%s/zones?name=%s&status=active", cloudflareAPI, candidate)

		body, err := m.cfRequest(ctx, "GET", url, nil)
		if err != nil {
			continue
		}

		var resp struct {
			Result []struct {
				ID   string `json:"id"`
				Name string `json:"name"`
			} `json:"result"`
			Success bool `json:"success"`
		}
		if json.Unmarshal(body, &resp) == nil && resp.Success && len(resp.Result) > 0 {
			return resp.Result[0].ID, nil
		}
	}
	return "", fmt.Errorf("no Cloudflare zone found for %s", domain)
}

// upsertDNSRecord creates or updates a DNS record
func (m *CloudflareDNSManager) upsertDNSRecord(ctx context.Context, zoneID, rtype, name, content string) error {
	// Check if record already exists
	existingIDs, _ := m.findDNSRecords(ctx, zoneID, rtype, name)

	payload := map[string]interface{}{
		"type":    rtype,
		"name":    name,
		"content": content,
		"ttl":     300,
		"proxied": false,
	}
	payloadBytes, _ := json.Marshal(payload)

	if len(existingIDs) > 0 {
		// Update existing record
		url := fmt.Sprintf("%s/zones/%s/dns_records/%s", cloudflareAPI, zoneID, existingIDs[0])
		_, err := m.cfRequest(ctx, "PUT", url, payloadBytes)
		return err
	}

	// Create new record
	url := fmt.Sprintf("%s/zones/%s/dns_records", cloudflareAPI, zoneID)
	_, err := m.cfRequest(ctx, "POST", url, payloadBytes)
	return err
}

// findDNSRecords returns record IDs matching type and name
func (m *CloudflareDNSManager) findDNSRecords(ctx context.Context, zoneID, rtype, name string) ([]string, error) {
	url := fmt.Sprintf("%s/zones/%s/dns_records?type=%s&name=%s", cloudflareAPI, zoneID, rtype, name)
	body, err := m.cfRequest(ctx, "GET", url, nil)
	if err != nil {
		return nil, err
	}

	var resp struct {
		Result []struct {
			ID string `json:"id"`
		} `json:"result"`
		Success bool `json:"success"`
	}
	if json.Unmarshal(body, &resp) != nil || !resp.Success {
		return nil, fmt.Errorf("failed to parse response")
	}

	ids := make([]string, len(resp.Result))
	for i, r := range resp.Result {
		ids[i] = r.ID
	}
	return ids, nil
}

// deleteDNSRecord removes a DNS record by ID
func (m *CloudflareDNSManager) deleteDNSRecord(ctx context.Context, zoneID, recordID string) error {
	url := fmt.Sprintf("%s/zones/%s/dns_records/%s", cloudflareAPI, zoneID, recordID)
	_, err := m.cfRequest(ctx, "DELETE", url, nil)
	return err
}

// cfRequest makes an authenticated Cloudflare API request
func (m *CloudflareDNSManager) cfRequest(ctx context.Context, method, url string, body []byte) ([]byte, error) {
	var bodyReader io.Reader
	if body != nil {
		bodyReader = bytes.NewReader(body)
	}

	req, err := http.NewRequestWithContext(ctx, method, url, bodyReader)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+m.apiToken)
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 15 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("Cloudflare API %d: %s", resp.StatusCode, string(respBody))
	}
	return respBody, nil
}

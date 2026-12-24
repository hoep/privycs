package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net"
	"strings"
	"time"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/dnsname"
	"github.com/hoep/privycs/pkg/logger"
)

// ============================================================================
// GLOBAL DNS SETTINGS - DATABASE LAYER
// ============================================================================
//
// Singleton table (id=1) for system-wide DNS configuration.
// Controls domain suffix, internal DNS records, CoreDNS port, and bind mode.
//
// Used by:
// - service_discovery_sync.go: reads domain_suffix for service DNS entries
// - dns_websocket_handler.go: includes global settings in agent sync
// - global_dns_settings_api.go: REST API for admin UI

// GlobalDNSSettings represents the system-wide DNS configuration
type GlobalDNSSettings struct {
	ID                     int                 `json:"id"`
	DomainSuffix           string              `json:"domain_suffix"`
	DomainSuffixes         []string            `json:"domain_suffixes"`
	InternalDNSRecords     []InternalDNSRecord `json:"internal_dns_records"`
	CoreDNSPort            int                 `json:"coredns_port"`
	BindMode               string              `json:"bind_mode"`
	UpstreamForwardEnabled bool                `json:"upstream_forward_enabled"`
	UpstreamForwardServers []string            `json:"upstream_forward_servers"`
	CreatedAt              time.Time           `json:"created_at"`
	UpdatedAt              time.Time           `json:"updated_at"`
}

// InternalDNSRecord represents a custom internal DNS entry
type InternalDNSRecord struct {
	Hostname string `json:"hostname"`
	IP       string `json:"ip"`
	Type     string `json:"type"`   // "A" or "AAAA"
	Domain   string `json:"domain"` // target domain suffix (e.g., "privycs.internal")
}

const defaultGlobalCoreDNSPort = 5353

// GetGlobalDNSSettings retrieves the global DNS settings (singleton row)
func GetGlobalDNSSettings(ctx context.Context, db *sql.DB) (*GlobalDNSSettings, error) {
	var settings GlobalDNSSettings
	var recordsJSON []byte
	var suffixesJSON []byte
	var forwardersJSON []byte

	err := repository.NewGlobalDNSSettingsSQL(db).GetSettingsRow(ctx).Scan(
		&settings.ID,
		&settings.DomainSuffix,
		&suffixesJSON,
		&recordsJSON,
		&settings.CoreDNSPort,
		&settings.BindMode,
		&settings.UpstreamForwardEnabled,
		&forwardersJSON,
		&settings.CreatedAt,
		&settings.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		// Return defaults if table exists but row doesn't
		return &GlobalDNSSettings{
			ID:                     1,
			DomainSuffix:           "privycs.internal",
			DomainSuffixes:         []string{"privycs.internal"},
			InternalDNSRecords:     []InternalDNSRecord{},
			CoreDNSPort:            defaultGlobalCoreDNSPort,
			BindMode:               "internal",
			UpstreamForwardEnabled: true,
			UpstreamForwardServers: []string{},
		}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get global DNS settings: %w", err)
	}
	// 53 is the column default of a fresh installation. dnsmasq has that port on
	// every site, and saving the settings would be refused because of it.
	if settings.CoreDNSPort == dnsmasqListenPort {
		settings.CoreDNSPort = defaultGlobalCoreDNSPort
	}

	// Parse JSONB records
	if len(recordsJSON) > 0 {
		if err := json.Unmarshal(recordsJSON, &settings.InternalDNSRecords); err != nil {
			logger.Warning("Failed to parse internal_dns_records JSONB: %v", err)
			settings.InternalDNSRecords = []InternalDNSRecord{}
		}
	} else {
		settings.InternalDNSRecords = []InternalDNSRecord{}
	}

	// Parse domain suffixes
	if len(suffixesJSON) > 0 {
		if err := json.Unmarshal(suffixesJSON, &settings.DomainSuffixes); err != nil {
			logger.Warning("Failed to parse domain_suffixes JSONB: %v", err)
			settings.DomainSuffixes = []string{settings.DomainSuffix}
		}
	}
	if len(settings.DomainSuffixes) == 0 {
		settings.DomainSuffixes = []string{settings.DomainSuffix}
	}
	// Ensure backward compat: DomainSuffix = first suffix
	settings.DomainSuffix = settings.DomainSuffixes[0]

	// Parse upstream forward servers
	if len(forwardersJSON) > 0 {
		if err := json.Unmarshal(forwardersJSON, &settings.UpstreamForwardServers); err != nil {
			logger.Warning("Failed to parse upstream_forward_servers JSONB: %v", err)
			settings.UpstreamForwardServers = []string{}
		}
	} else {
		settings.UpstreamForwardServers = []string{}
	}

	return &settings, nil
}

// UpdateGlobalDNSSettings updates the global DNS settings (upsert pattern)
func UpdateGlobalDNSSettings(ctx context.Context, db *sql.DB, settings *GlobalDNSSettings) error {
	// Normalize domain suffixes: if DomainSuffixes is empty, use DomainSuffix
	if len(settings.DomainSuffixes) == 0 && settings.DomainSuffix != "" {
		settings.DomainSuffixes = []string{settings.DomainSuffix}
	}
	if len(settings.DomainSuffixes) == 0 {
		return fmt.Errorf("at least one domain suffix is required")
	}
	// Keep DomainSuffix in sync with first suffix for backward compatibility
	settings.DomainSuffix = settings.DomainSuffixes[0]

	if settings.CoreDNSPort < 1 || settings.CoreDNSPort > 65535 {
		return fmt.Errorf("coredns_port must be between 1 and 65535")
	}
	// The port goes to every site: refuse the ones a site's CoreDNS can never
	// take (the site DNS page refuses the same, plus 853 for its DoT listener).
	switch settings.CoreDNSPort {
	case dnsmasqListenPort, crowdsecLAPIPort, coreDNSDoTPort:
		return fmt.Errorf("coredns_port %d is reserved (53 = dnsmasq, 853 = DNS over TLS, 8080 = CrowdSec)", settings.CoreDNSPort)
	}
	validBindModes := map[string]bool{"internal": true, "localhost": true, "veth": true, "all": true}
	if !validBindModes[settings.BindMode] {
		return fmt.Errorf("invalid bind_mode: %s (valid: internal, localhost, veth, all)", settings.BindMode)
	}

	// Build set of valid domain suffixes for record validation. Suffixes become
	// Corefile zones and zone file names on every agent, so they must be plain
	// DNS names (no "/", newline or whitespace).
	validSuffixes := make(map[string]bool, len(settings.DomainSuffixes))
	for _, s := range settings.DomainSuffixes {
		if err := dnsname.Check("domain suffix", s); err != nil {
			return err
		}
		if validSuffixes[s] {
			return fmt.Errorf("domain suffix %q is listed twice", s)
		}
		validSuffixes[s] = true
	}
	for i, s := range settings.UpstreamForwardServers {
		s = strings.TrimSpace(s)
		settings.UpstreamForwardServers[i] = s
		if net.ParseIP(s) == nil {
			return fmt.Errorf("upstream forward server %q is not an IP address", s)
		}
	}

	// Validate DNS records
	for i, record := range settings.InternalDNSRecords {
		if record.Hostname == "" {
			return fmt.Errorf("internal_dns_records[%d]: hostname cannot be empty", i)
		}
		if record.IP == "" {
			return fmt.Errorf("internal_dns_records[%d]: ip cannot be empty", i)
		}
		if record.Type != "A" && record.Type != "AAAA" {
			return fmt.Errorf("internal_dns_records[%d]: type must be A or AAAA", i)
		}
		if err := dnsname.Check("hostname", record.Hostname); err != nil {
			return fmt.Errorf("internal_dns_records[%d]: %w", i, err)
		}
		if err := dnsname.CheckRecordIP(record.Type, record.IP); err != nil {
			return fmt.Errorf("internal_dns_records[%d]: %w", i, err)
		}
		// Default domain to primary suffix if empty (backward compatibility)
		if record.Domain == "" {
			settings.InternalDNSRecords[i].Domain = settings.DomainSuffixes[0]
		} else if !validSuffixes[record.Domain] {
			return fmt.Errorf("internal_dns_records[%d]: domain '%s' is not a configured domain suffix", i, record.Domain)
		}
	}

	if settings.UpstreamForwardServers == nil {
		settings.UpstreamForwardServers = []string{}
	}

	recordsJSON, err := json.Marshal(settings.InternalDNSRecords)
	if err != nil {
		return fmt.Errorf("failed to marshal internal_dns_records: %w", err)
	}

	suffixesJSON, err := json.Marshal(settings.DomainSuffixes)
	if err != nil {
		return fmt.Errorf("failed to marshal domain_suffixes: %w", err)
	}

	forwardersJSON, err := json.Marshal(settings.UpstreamForwardServers)
	if err != nil {
		return fmt.Errorf("failed to marshal upstream_forward_servers: %w", err)
	}

	// A site's Prometheus, health or readiness port must not be the new
	// CoreDNS port, or that site's CoreDNS cannot start.
	if site, err := repository.NewGlobalDNSSettingsSQL(db).SiteUsingCoreDNSAuxPort(ctx, settings.CoreDNSPort); err != nil {
		return fmt.Errorf("failed to check the sites' CoreDNS ports: %w", err)
	} else if site != "" {
		return fmt.Errorf("coredns_port %d is the Prometheus, health or readiness port of site %s", settings.CoreDNSPort, site)
	}

	err = repository.NewGlobalDNSSettingsSQL(db).UpsertSettings(ctx,
		settings.DomainSuffix,
		suffixesJSON,
		recordsJSON,
		settings.CoreDNSPort,
		settings.BindMode,
		settings.UpstreamForwardEnabled,
		forwardersJSON,
	)
	if err != nil {
		return fmt.Errorf("failed to update global DNS settings: %w", err)
	}

	logger.Info("Global DNS settings updated: suffixes=%v, port=%d, bind=%s, records=%d, forwarders=%v",
		settings.DomainSuffixes, settings.CoreDNSPort, settings.BindMode,
		len(settings.InternalDNSRecords), settings.UpstreamForwardServers)
	return nil
}

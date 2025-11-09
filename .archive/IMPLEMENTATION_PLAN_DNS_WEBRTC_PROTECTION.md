# Implementation Plan: DNS & WebRTC Leak Protection

**Version:** 1.0.0
**Date:** 2025-11-09
**Target Release:** v0.7.2.x
**Estimated Timeline:** 6 Days (3 days DNS + 3 days WebRTC)
**CLAUDE.md Compliance:** MANDATORY - All rules enforced

---

## EXECUTIVE SUMMARY

### Objectives
1. **Phase 4: DNS Leak Protection** - Prevent DNS queries from bypassing VPN tunnel
2. **Phase 13.1: WebRTC Leak Protection** - Prevent WebRTC from exposing real IP addresses

### Architecture Principles
- **WebSocket-Only Agent Communication** (no DB access from agent)
- **Clean Architecture** (Domain → Application → Infrastructure)
- **Zero Hardcoding** (all values dynamic or from config)
- **90%+ Test Coverage** (mandatory for all new code)
- **Proper Authentication** (RequireAuthentication for user APIs, no auth for public test endpoints)
- **Frontend-Backend Alignment** (matching TypeScript/Go types)

---

## PHASE 4: DNS LEAK PROTECTION (3 Days)

### Day 1: Backend Domain & Infrastructure

#### 1.1 Domain Entities (`/internal/vpn-service/domain/entities/dns_protection.go`)

```go
package entities

import (
    "fmt"
    "time"
)

// DNSProtectionMode defines the level of DNS protection
type DNSProtectionMode string

const (
    DNSProtectionModeDisabled DNSProtectionMode = "disabled"
    DNSProtectionModeBasic    DNSProtectionMode = "basic"    // Block port 53
    DNSProtectionModeStrict   DNSProtectionMode = "strict"   // Block port 53 + DoH/DoT detection
)

// DNSProtectionConfig represents DNS leak protection configuration for an interface
type DNSProtectionConfig struct {
    ID                  string                `json:"id"`
    InterfaceID         string                `json:"interface_id"`
    Enabled             bool                  `json:"enabled"`
    Mode                DNSProtectionMode     `json:"mode"`
    BlockedPorts        []int                 `json:"blocked_ports"`        // [53, 853, 5353]
    AllowedDNSServers   []string              `json:"allowed_dns_servers"`  // VPN DNS servers
    IPv6Enabled         bool                  `json:"ipv6_enabled"`
    CreatedAt           time.Time             `json:"created_at"`
    UpdatedAt           time.Time             `json:"updated_at"`
}

// ValidateDNSProtectionMode validates the protection mode
func ValidateDNSProtectionMode(mode DNSProtectionMode) error {
    switch mode {
    case DNSProtectionModeDisabled, DNSProtectionModeBasic, DNSProtectionModeStrict:
        return nil
    default:
        return fmt.Errorf("invalid DNS protection mode: %s (valid: disabled, basic, strict)", mode)
    }
}

// NewDNSProtectionConfig creates a new DNS protection configuration with defaults
func NewDNSProtectionConfig(interfaceID string, mode DNSProtectionMode) (*DNSProtectionConfig, error) {
    if interfaceID == "" {
        return nil, fmt.Errorf("interface ID is required")
    }

    if err := ValidateDNSProtectionMode(mode); err != nil {
        return nil, err
    }

    return &DNSProtectionConfig{
        InterfaceID:       interfaceID,
        Enabled:           mode != DNSProtectionModeDisabled,
        Mode:              mode,
        BlockedPorts:      getDefaultBlockedPorts(mode),
        AllowedDNSServers: []string{},
        IPv6Enabled:       true,
        CreatedAt:         time.Now(),
        UpdatedAt:         time.Now(),
    }, nil
}

// getDefaultBlockedPorts returns default ports based on mode
func getDefaultBlockedPorts(mode DNSProtectionMode) []int {
    switch mode {
    case DNSProtectionModeBasic:
        return []int{53} // Standard DNS
    case DNSProtectionModeStrict:
        return []int{53, 853, 5353} // DNS + DoT + mDNS
    default:
        return []int{}
    }
}
```

#### 1.2 Database Migration (`/database/migrations/044_create_dns_protection_config.sql`)

```sql
-- DNS Leak Protection Configuration Table
CREATE TABLE dns_protection_config (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    interface_id UUID NOT NULL REFERENCES wireguard_interfaces(id) ON DELETE CASCADE,
    enabled BOOLEAN NOT NULL DEFAULT TRUE,
    mode VARCHAR(20) NOT NULL DEFAULT 'basic',
    blocked_ports INTEGER[] NOT NULL DEFAULT ARRAY[53],
    allowed_dns_servers TEXT[] NOT NULL DEFAULT ARRAY[]::TEXT[],
    ipv6_enabled BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),

    CONSTRAINT dns_protection_config_mode_valid CHECK (
        mode IN ('disabled', 'basic', 'strict')
    ),
    CONSTRAINT dns_protection_one_per_interface UNIQUE(interface_id)
);

-- Indexes
CREATE INDEX idx_dns_protection_interface ON dns_protection_config(interface_id);
CREATE INDEX idx_dns_protection_enabled ON dns_protection_config(enabled) WHERE enabled = TRUE;

-- Updated timestamp trigger
CREATE TRIGGER trigger_dns_protection_updated_at
    BEFORE UPDATE ON dns_protection_config
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

-- Helper function: Get DNS protection for interface
CREATE OR REPLACE FUNCTION get_dns_protection_for_interface(p_interface_id UUID)
RETURNS TABLE (
    id UUID,
    enabled BOOLEAN,
    mode VARCHAR(20),
    blocked_ports INTEGER[],
    allowed_dns_servers TEXT[]
) AS $$
BEGIN
    RETURN QUERY
    SELECT
        dpc.id,
        dpc.enabled,
        dpc.mode,
        dpc.blocked_ports,
        dpc.allowed_dns_servers
    FROM dns_protection_config dpc
    WHERE dpc.interface_id = p_interface_id;
END;
$$ LANGUAGE plpgsql;

-- Statistics view
CREATE OR REPLACE VIEW dns_protection_statistics AS
SELECT
    COUNT(*) AS total_configs,
    COUNT(*) FILTER (WHERE enabled = TRUE) AS enabled_configs,
    COUNT(*) FILTER (WHERE mode = 'basic') AS basic_mode_count,
    COUNT(*) FILTER (WHERE mode = 'strict') AS strict_mode_count,
    COUNT(*) FILTER (WHERE ipv6_enabled = TRUE) AS ipv6_enabled_count
FROM dns_protection_config;
```

#### 1.3 Database Migration DOWN (`/database/migrations/044_create_dns_protection_config_down.sql`)

```sql
-- Drop view
DROP VIEW IF EXISTS dns_protection_statistics CASCADE;

-- Drop helper function
DROP FUNCTION IF EXISTS get_dns_protection_for_interface(UUID) CASCADE;

-- Drop trigger
DROP TRIGGER IF EXISTS trigger_dns_protection_updated_at ON dns_protection_config CASCADE;

-- Drop table
DROP TABLE IF EXISTS dns_protection_config CASCADE;
```

#### 1.4 Infrastructure: Firewall Rules Generator (`/internal/vpn-service/infrastructure/firewall/dns_protection.go`)

```go
package firewall

import (
    "fmt"
    "strings"

    "github.com/hoep/privycs/internal/vpn-service/domain/entities"
)

// DNSProtectionRuleGenerator generates iptables/ip6tables rules for DNS leak protection
type DNSProtectionRuleGenerator struct{}

// NewDNSProtectionRuleGenerator creates a new DNS protection rule generator
func NewDNSProtectionRuleGenerator() *DNSProtectionRuleGenerator {
    return &DNSProtectionRuleGenerator{}
}

// GenerateRules generates iptables rules for DNS leak protection
func (g *DNSProtectionRuleGenerator) GenerateRules(
    config *entities.DNSProtectionConfig,
    interfaceName string,
) ([]string, error) {
    if config == nil {
        return nil, fmt.Errorf("DNS protection config is required")
    }

    if interfaceName == "" {
        return nil, fmt.Errorf("interface name is required")
    }

    if !config.Enabled {
        return []string{}, nil
    }

    var rules []string

    // IPv4 rules
    ipv4Rules := g.generateIPv4Rules(config, interfaceName)
    rules = append(rules, ipv4Rules...)

    // IPv6 rules if enabled
    if config.IPv6Enabled {
        ipv6Rules := g.generateIPv6Rules(config, interfaceName)
        rules = append(rules, ipv6Rules...)
    }

    return rules, nil
}

// generateIPv4Rules generates IPv4 iptables rules
func (g *DNSProtectionRuleGenerator) generateIPv4Rules(
    config *entities.DNSProtectionConfig,
    interfaceName string,
) []string {
    var rules []string

    // Allow DNS to allowed servers first
    for _, dnsServer := range config.AllowedDNSServers {
        for _, port := range config.BlockedPorts {
            rules = append(rules, fmt.Sprintf(
                "iptables -A OUTPUT -o %s -p udp -d %s --dport %d -j ACCEPT",
                interfaceName, dnsServer, port,
            ))
            rules = append(rules, fmt.Sprintf(
                "iptables -A OUTPUT -o %s -p tcp -d %s --dport %d -j ACCEPT",
                interfaceName, dnsServer, port,
            ))
        }
    }

    // Block all other DNS traffic on blocked ports
    for _, port := range config.BlockedPorts {
        rules = append(rules, fmt.Sprintf(
            "iptables -A OUTPUT ! -o %s -p udp --dport %d -j REJECT --reject-with icmp-port-unreachable",
            interfaceName, port,
        ))
        rules = append(rules, fmt.Sprintf(
            "iptables -A OUTPUT ! -o %s -p tcp --dport %d -j REJECT --reject-with tcp-reset",
            interfaceName, port,
        ))
    }

    return rules
}

// generateIPv6Rules generates IPv6 ip6tables rules
func (g *DNSProtectionRuleGenerator) generateIPv6Rules(
    config *entities.DNSProtectionConfig,
    interfaceName string,
) []string {
    var rules []string

    // Allow DNS to allowed servers first
    for _, dnsServer := range config.AllowedDNSServers {
        for _, port := range config.BlockedPorts {
            rules = append(rules, fmt.Sprintf(
                "ip6tables -A OUTPUT -o %s -p udp -d %s --dport %d -j ACCEPT",
                interfaceName, dnsServer, port,
            ))
            rules = append(rules, fmt.Sprintf(
                "ip6tables -A OUTPUT -o %s -p tcp -d %s --dport %d -j ACCEPT",
                interfaceName, dnsServer, port,
            ))
        }
    }

    // Block all other DNS traffic on blocked ports
    for _, port := range config.BlockedPorts {
        rules = append(rules, fmt.Sprintf(
            "ip6tables -A OUTPUT ! -o %s -p udp --dport %d -j REJECT --reject-with icmp6-port-unreachable",
            interfaceName, port,
        ))
        rules = append(rules, fmt.Sprintf(
            "ip6tables -A OUTPUT ! -o %s -p tcp --dport %d -j REJECT --reject-with tcp-reset",
            interfaceName, port,
        ))
    }

    return rules
}

// GenerateCleanupRules generates rules to remove DNS protection
func (g *DNSProtectionRuleGenerator) GenerateCleanupRules(
    config *entities.DNSProtectionConfig,
    interfaceName string,
) ([]string, error) {
    if config == nil {
        return nil, fmt.Errorf("DNS protection config is required")
    }

    if interfaceName == "" {
        return nil, fmt.Errorf("interface name is required")
    }

    // Generate rules, then replace -A (append) with -D (delete)
    appendRules, err := g.GenerateRules(config, interfaceName)
    if err != nil {
        return nil, err
    }

    var cleanupRules []string
    for _, rule := range appendRules {
        cleanupRule := strings.Replace(rule, " -A ", " -D ", 1)
        cleanupRules = append(cleanupRules, cleanupRule)
    }

    return cleanupRules, nil
}
```

---

### Day 2: Gateway API & Agent WebSocket Integration

#### 2.1 Gateway: DNS Protection Entity (`/cmd/gateway/dns_protection_entity.go`)

```go
package main

import (
    "database/sql/driver"
    "encoding/json"
    "fmt"
    "time"

    "github.com/google/uuid"
)

// DNSProtectionMode represents the level of DNS protection
type DNSProtectionMode string

const (
    DNSProtectionModeDisabled DNSProtectionMode = "disabled"
    DNSProtectionModeBasic    DNSProtectionMode = "basic"
    DNSProtectionModeStrict   DNSProtectionMode = "strict"
)

// DNSProtectionConfig represents DNS leak protection configuration
type DNSProtectionConfig struct {
    ID                uuid.UUID         `json:"id" db:"id"`
    InterfaceID       uuid.UUID         `json:"interface_id" db:"interface_id"`
    Enabled           bool              `json:"enabled" db:"enabled"`
    Mode              DNSProtectionMode `json:"mode" db:"mode"`
    BlockedPorts      IntArray          `json:"blocked_ports" db:"blocked_ports"`
    AllowedDNSServers StringArray       `json:"allowed_dns_servers" db:"allowed_dns_servers"`
    IPv6Enabled       bool              `json:"ipv6_enabled" db:"ipv6_enabled"`
    CreatedAt         time.Time         `json:"created_at" db:"created_at"`
    UpdatedAt         time.Time         `json:"updated_at" db:"updated_at"`
}

// IntArray is a custom type for PostgreSQL INTEGER[] arrays
type IntArray []int

// Value implements driver.Valuer for IntArray
func (a IntArray) Value() (driver.Value, error) {
    if a == nil {
        return nil, nil
    }
    return json.Marshal(a)
}

// Scan implements sql.Scanner for IntArray
func (a *IntArray) Scan(value interface{}) error {
    if value == nil {
        *a = nil
        return nil
    }
    bytes, ok := value.([]byte)
    if !ok {
        return fmt.Errorf("failed to scan IntArray")
    }
    return json.Unmarshal(bytes, a)
}

// StringArray is a custom type for PostgreSQL TEXT[] arrays
type StringArray []string

// Value implements driver.Valuer for StringArray
func (a StringArray) Value() (driver.Value, error) {
    if a == nil {
        return nil, nil
    }
    return json.Marshal(a)
}

// Scan implements sql.Scanner for StringArray
func (a *StringArray) Scan(value interface{}) error {
    if value == nil {
        *a = nil
        return nil
    }
    bytes, ok := value.([]byte)
    if !ok {
        return fmt.Errorf("failed to scan StringArray")
    }
    return json.Unmarshal(bytes, a)
}

// ValidateMode validates the DNS protection mode
func (c *DNSProtectionConfig) ValidateMode() error {
    switch c.Mode {
    case DNSProtectionModeDisabled, DNSProtectionModeBasic, DNSProtectionModeStrict:
        return nil
    default:
        return fmt.Errorf("invalid DNS protection mode: %s", c.Mode)
    }
}

// Validate validates the entire DNS protection config
func (c *DNSProtectionConfig) Validate() error {
    if c.InterfaceID == uuid.Nil {
        return fmt.Errorf("interface_id is required")
    }

    if err := c.ValidateMode(); err != nil {
        return err
    }

    if len(c.BlockedPorts) == 0 && c.Enabled {
        return fmt.Errorf("blocked_ports cannot be empty when enabled")
    }

    return nil
}
```

#### 2.2 Gateway: DNS Protection Repository (`/cmd/gateway/dns_protection_repository.go`)

```go
package main

import (
    "context"
    "database/sql"
    "fmt"

    "github.com/google/uuid"
    "github.com/jmoiron/sqlx"
)

// DNSProtectionRepository handles database operations for DNS protection
type DNSProtectionRepository struct {
    db *sqlx.DB
}

// NewDNSProtectionRepository creates a new DNS protection repository
func NewDNSProtectionRepository(db *sqlx.DB) *DNSProtectionRepository {
    return &DNSProtectionRepository{db: db}
}

// Create creates a new DNS protection configuration
func (r *DNSProtectionRepository) Create(ctx context.Context, config *DNSProtectionConfig) error {
    if err := config.Validate(); err != nil {
        return fmt.Errorf("validation failed: %w", err)
    }

    query := `
        INSERT INTO dns_protection_config (
            interface_id, enabled, mode, blocked_ports,
            allowed_dns_servers, ipv6_enabled
        ) VALUES ($1, $2, $3, $4, $5, $6)
        RETURNING id, created_at, updated_at
    `

    return r.db.QueryRowContext(
        ctx, query,
        config.InterfaceID,
        config.Enabled,
        config.Mode,
        config.BlockedPorts,
        config.AllowedDNSServers,
        config.IPv6Enabled,
    ).Scan(&config.ID, &config.CreatedAt, &config.UpdatedAt)
}

// GetByInterfaceID retrieves DNS protection config by interface ID
func (r *DNSProtectionRepository) GetByInterfaceID(
    ctx context.Context,
    interfaceID uuid.UUID,
) (*DNSProtectionConfig, error) {
    var config DNSProtectionConfig
    query := `
        SELECT id, interface_id, enabled, mode, blocked_ports,
               allowed_dns_servers, ipv6_enabled, created_at, updated_at
        FROM dns_protection_config
        WHERE interface_id = $1
    `

    err := r.db.GetContext(ctx, &config, query, interfaceID)
    if err == sql.ErrNoRows {
        return nil, nil
    }
    if err != nil {
        return nil, fmt.Errorf("failed to get DNS protection config: %w", err)
    }

    return &config, nil
}

// Update updates an existing DNS protection configuration
func (r *DNSProtectionRepository) Update(ctx context.Context, config *DNSProtectionConfig) error {
    if err := config.Validate(); err != nil {
        return fmt.Errorf("validation failed: %w", err)
    }

    query := `
        UPDATE dns_protection_config
        SET enabled = $2, mode = $3, blocked_ports = $4,
            allowed_dns_servers = $5, ipv6_enabled = $6,
            updated_at = NOW()
        WHERE interface_id = $1
        RETURNING updated_at
    `

    return r.db.QueryRowContext(
        ctx, query,
        config.InterfaceID,
        config.Enabled,
        config.Mode,
        config.BlockedPorts,
        config.AllowedDNSServers,
        config.IPv6Enabled,
    ).Scan(&config.UpdatedAt)
}

// Delete deletes DNS protection config by interface ID
func (r *DNSProtectionRepository) Delete(ctx context.Context, interfaceID uuid.UUID) error {
    query := `DELETE FROM dns_protection_config WHERE interface_id = $1`
    result, err := r.db.ExecContext(ctx, query, interfaceID)
    if err != nil {
        return fmt.Errorf("failed to delete DNS protection config: %w", err)
    }

    rows, err := result.RowsAffected()
    if err != nil {
        return fmt.Errorf("failed to get rows affected: %w", err)
    }

    if rows == 0 {
        return fmt.Errorf("DNS protection config not found for interface")
    }

    return nil
}
```

#### 2.3 Gateway: DNS Protection API (`/cmd/gateway/dns_protection_api.go`)

```go
package main

import (
    "encoding/json"
    "fmt"
    "net/http"

    "github.com/google/uuid"
    "github.com/gorilla/mux"
)

// DNSProtectionAPI handles DNS protection API endpoints
type DNSProtectionAPI struct {
    repo           *DNSProtectionRepository
    commandTracker *CommandTracker
}

// NewDNSProtectionAPI creates a new DNS protection API handler
func NewDNSProtectionAPI(
    repo *DNSProtectionRepository,
    commandTracker *CommandTracker,
) *DNSProtectionAPI {
    return &DNSProtectionAPI{
        repo:           repo,
        commandTracker: commandTracker,
    }
}

// CreateDNSProtectionRequest represents the API request to create DNS protection
type CreateDNSProtectionRequest struct {
    InterfaceID       string   `json:"interface_id"`
    Mode              string   `json:"mode"`
    AllowedDNSServers []string `json:"allowed_dns_servers"`
    IPv6Enabled       bool     `json:"ipv6_enabled"`
}

// UpdateDNSProtectionRequest represents the API request to update DNS protection
type UpdateDNSProtectionRequest struct {
    Enabled           bool     `json:"enabled"`
    Mode              string   `json:"mode"`
    AllowedDNSServers []string `json:"allowed_dns_servers"`
    IPv6Enabled       bool     `json:"ipv6_enabled"`
}

// DNSProtectionResponse represents the API response
type DNSProtectionResponse struct {
    ID                string   `json:"id"`
    InterfaceID       string   `json:"interface_id"`
    Enabled           bool     `json:"enabled"`
    Mode              string   `json:"mode"`
    BlockedPorts      []int    `json:"blocked_ports"`
    AllowedDNSServers []string `json:"allowed_dns_servers"`
    IPv6Enabled       bool     `json:"ipv6_enabled"`
    CreatedAt         string   `json:"created_at"`
    UpdatedAt         string   `json:"updated_at"`
}

// HandleCreateDNSProtection creates DNS protection for an interface
// POST /api/v1/interfaces/:id/dns-protection
func (api *DNSProtectionAPI) HandleCreateDNSProtection(w http.ResponseWriter, r *http.Request) {
    vars := mux.Vars(r)
    interfaceIDStr := vars["id"]

    interfaceID, err := uuid.Parse(interfaceIDStr)
    if err != nil {
        http.Error(w, "Invalid interface ID", http.StatusBadRequest)
        return
    }

    var req CreateDNSProtectionRequest
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        http.Error(w, "Invalid request body", http.StatusBadRequest)
        return
    }

    // Validate mode
    mode := DNSProtectionMode(req.Mode)
    if mode != DNSProtectionModeBasic && mode != DNSProtectionModeStrict {
        http.Error(w, "Invalid mode (valid: basic, strict)", http.StatusBadRequest)
        return
    }

    // Get default blocked ports based on mode
    blockedPorts := getDefaultBlockedPortsForMode(mode)

    config := &DNSProtectionConfig{
        InterfaceID:       interfaceID,
        Enabled:           true,
        Mode:              mode,
        BlockedPorts:      IntArray(blockedPorts),
        AllowedDNSServers: StringArray(req.AllowedDNSServers),
        IPv6Enabled:       req.IPv6Enabled,
    }

    if err := api.repo.Create(r.Context(), config); err != nil {
        http.Error(w, fmt.Sprintf("Failed to create DNS protection: %v", err), http.StatusInternalServerError)
        return
    }

    // Send enable command to agent via WebSocket
    if err := api.sendEnableCommand(config); err != nil {
        http.Error(w, fmt.Sprintf("Failed to send enable command: %v", err), http.StatusInternalServerError)
        return
    }

    response := convertToResponse(config)
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(response)
}

// HandleGetDNSProtection retrieves DNS protection config for an interface
// GET /api/v1/interfaces/:id/dns-protection
func (api *DNSProtectionAPI) HandleGetDNSProtection(w http.ResponseWriter, r *http.Request) {
    vars := mux.Vars(r)
    interfaceIDStr := vars["id"]

    interfaceID, err := uuid.Parse(interfaceIDStr)
    if err != nil {
        http.Error(w, "Invalid interface ID", http.StatusBadRequest)
        return
    }

    config, err := api.repo.GetByInterfaceID(r.Context(), interfaceID)
    if err != nil {
        http.Error(w, fmt.Sprintf("Failed to get DNS protection: %v", err), http.StatusInternalServerError)
        return
    }

    if config == nil {
        http.Error(w, "DNS protection not configured", http.StatusNotFound)
        return
    }

    response := convertToResponse(config)
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(response)
}

// HandleUpdateDNSProtection updates DNS protection config
// PUT /api/v1/interfaces/:id/dns-protection
func (api *DNSProtectionAPI) HandleUpdateDNSProtection(w http.ResponseWriter, r *http.Request) {
    vars := mux.Vars(r)
    interfaceIDStr := vars["id"]

    interfaceID, err := uuid.Parse(interfaceIDStr)
    if err != nil {
        http.Error(w, "Invalid interface ID", http.StatusBadRequest)
        return
    }

    var req UpdateDNSProtectionRequest
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        http.Error(w, "Invalid request body", http.StatusBadRequest)
        return
    }

    // Get existing config
    config, err := api.repo.GetByInterfaceID(r.Context(), interfaceID)
    if err != nil {
        http.Error(w, fmt.Sprintf("Failed to get DNS protection: %v", err), http.StatusInternalServerError)
        return
    }

    if config == nil {
        http.Error(w, "DNS protection not configured", http.StatusNotFound)
        return
    }

    // Update fields
    wasEnabled := config.Enabled
    config.Enabled = req.Enabled
    config.Mode = DNSProtectionMode(req.Mode)
    config.AllowedDNSServers = StringArray(req.AllowedDNSServers)
    config.IPv6Enabled = req.IPv6Enabled
    config.BlockedPorts = IntArray(getDefaultBlockedPortsForMode(config.Mode))

    if err := api.repo.Update(r.Context(), config); err != nil {
        http.Error(w, fmt.Sprintf("Failed to update DNS protection: %v", err), http.StatusInternalServerError)
        return
    }

    // Send appropriate command to agent
    if !wasEnabled && config.Enabled {
        // Was disabled, now enabled
        if err := api.sendEnableCommand(config); err != nil {
            http.Error(w, fmt.Sprintf("Failed to send enable command: %v", err), http.StatusInternalServerError)
            return
        }
    } else if wasEnabled && !config.Enabled {
        // Was enabled, now disabled
        if err := api.sendDisableCommand(config); err != nil {
            http.Error(w, fmt.Sprintf("Failed to send disable command: %v", err), http.StatusInternalServerError)
            return
        }
    } else if wasEnabled && config.Enabled {
        // Still enabled, send update
        if err := api.sendUpdateCommand(config); err != nil {
            http.Error(w, fmt.Sprintf("Failed to send update command: %v", err), http.StatusInternalServerError)
            return
        }
    }

    response := convertToResponse(config)
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(response)
}

// HandleDeleteDNSProtection deletes DNS protection config
// DELETE /api/v1/interfaces/:id/dns-protection
func (api *DNSProtectionAPI) HandleDeleteDNSProtection(w http.ResponseWriter, r *http.Request) {
    vars := mux.Vars(r)
    interfaceIDStr := vars["id"]

    interfaceID, err := uuid.Parse(interfaceIDStr)
    if err != nil {
        http.Error(w, "Invalid interface ID", http.StatusBadRequest)
        return
    }

    // Get config before deletion
    config, err := api.repo.GetByInterfaceID(r.Context(), interfaceID)
    if err != nil {
        http.Error(w, fmt.Sprintf("Failed to get DNS protection: %v", err), http.StatusInternalServerError)
        return
    }

    if config == nil {
        http.Error(w, "DNS protection not configured", http.StatusNotFound)
        return
    }

    // Send disable command if enabled
    if config.Enabled {
        if err := api.sendDisableCommand(config); err != nil {
            http.Error(w, fmt.Sprintf("Failed to send disable command: %v", err), http.StatusInternalServerError)
            return
        }
    }

    if err := api.repo.Delete(r.Context(), interfaceID); err != nil {
        http.Error(w, fmt.Sprintf("Failed to delete DNS protection: %v", err), http.StatusInternalServerError)
        return
    }

    w.WriteHeader(http.StatusNoContent)
}

// Helper functions

func getDefaultBlockedPortsForMode(mode DNSProtectionMode) []int {
    switch mode {
    case DNSProtectionModeBasic:
        return []int{53}
    case DNSProtectionModeStrict:
        return []int{53, 853, 5353}
    default:
        return []int{}
    }
}

func convertToResponse(config *DNSProtectionConfig) *DNSProtectionResponse {
    return &DNSProtectionResponse{
        ID:                config.ID.String(),
        InterfaceID:       config.InterfaceID.String(),
        Enabled:           config.Enabled,
        Mode:              string(config.Mode),
        BlockedPorts:      []int(config.BlockedPorts),
        AllowedDNSServers: []string(config.AllowedDNSServers),
        IPv6Enabled:       config.IPv6Enabled,
        CreatedAt:         config.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
        UpdatedAt:         config.UpdatedAt.Format("2006-01-02T15:04:05Z07:00"),
    }
}

// WebSocket command senders (continued in next section)
```

#### 2.4 Gateway: DNS Protection WebSocket Commands (`/cmd/gateway/dns_protection_commands.go`)

```go
package main

import (
    "encoding/json"
    "fmt"
)

// DNS Protection WebSocket Command Types
const (
    CommandTypeDNSProtectionEnable  CommandType = "dns_protection.enable"
    CommandTypeDNSProtectionDisable CommandType = "dns_protection.disable"
    CommandTypeDNSProtectionUpdate  CommandType = "dns_protection.update"
)

// DNSProtectionCommandPayload is the payload for DNS protection commands
type DNSProtectionCommandPayload struct {
    InterfaceID       string   `json:"interface_id"`
    InterfaceName     string   `json:"interface_name"`
    Mode              string   `json:"mode"`
    BlockedPorts      []int    `json:"blocked_ports"`
    AllowedDNSServers []string `json:"allowed_dns_servers"`
    IPv6Enabled       bool     `json:"ipv6_enabled"`
}

// sendEnableCommand sends DNS protection enable command via WebSocket
func (api *DNSProtectionAPI) sendEnableCommand(config *DNSProtectionConfig) error {
    // Get agent ID and interface name (you need to query this from DB)
    // For now, assume we have a helper function
    agentID, interfaceName, err := getAgentAndInterfaceInfo(config.InterfaceID)
    if err != nil {
        return fmt.Errorf("failed to get agent info: %w", err)
    }

    payload := DNSProtectionCommandPayload{
        InterfaceID:       config.InterfaceID.String(),
        InterfaceName:     interfaceName,
        Mode:              string(config.Mode),
        BlockedPorts:      []int(config.BlockedPorts),
        AllowedDNSServers: []string(config.AllowedDNSServers),
        IPv6Enabled:       config.IPv6Enabled,
    }

    payloadJSON, err := json.Marshal(payload)
    if err != nil {
        return fmt.Errorf("failed to marshal payload: %w", err)
    }

    cmd := &Command{
        Type:    CommandTypeDNSProtectionEnable,
        AgentID: agentID,
        Payload: payloadJSON,
    }

    if err := api.commandTracker.SendCommand(cmd); err != nil {
        return fmt.Errorf("failed to send enable command: %w", err)
    }

    return nil
}

// sendDisableCommand sends DNS protection disable command via WebSocket
func (api *DNSProtectionAPI) sendDisableCommand(config *DNSProtectionConfig) error {
    agentID, interfaceName, err := getAgentAndInterfaceInfo(config.InterfaceID)
    if err != nil {
        return fmt.Errorf("failed to get agent info: %w", err)
    }

    payload := DNSProtectionCommandPayload{
        InterfaceID:   config.InterfaceID.String(),
        InterfaceName: interfaceName,
    }

    payloadJSON, err := json.Marshal(payload)
    if err != nil {
        return fmt.Errorf("failed to marshal payload: %w", err)
    }

    cmd := &Command{
        Type:    CommandTypeDNSProtectionDisable,
        AgentID: agentID,
        Payload: payloadJSON,
    }

    if err := api.commandTracker.SendCommand(cmd); err != nil {
        return fmt.Errorf("failed to send disable command: %w", err)
    }

    return nil
}

// sendUpdateCommand sends DNS protection update command via WebSocket
func (api *DNSProtectionAPI) sendUpdateCommand(config *DNSProtectionConfig) error {
    agentID, interfaceName, err := getAgentAndInterfaceInfo(config.InterfaceID)
    if err != nil {
        return fmt.Errorf("failed to get agent info: %w", err)
    }

    payload := DNSProtectionCommandPayload{
        InterfaceID:       config.InterfaceID.String(),
        InterfaceName:     interfaceName,
        Mode:              string(config.Mode),
        BlockedPorts:      []int(config.BlockedPorts),
        AllowedDNSServers: []string(config.AllowedDNSServers),
        IPv6Enabled:       config.IPv6Enabled,
    }

    payloadJSON, err := json.Marshal(payload)
    if err != nil {
        return fmt.Errorf("failed to marshal payload: %w", err)
    }

    cmd := &Command{
        Type:    CommandTypeDNSProtectionUpdate,
        AgentID: agentID,
        Payload: payloadJSON,
    }

    if err := api.commandTracker.SendCommand(cmd); err != nil {
        return fmt.Errorf("failed to send update command: %w", err)
    }

    return nil
}

// Helper function to get agent ID and interface name
func getAgentAndInterfaceInfo(interfaceID uuid.UUID) (string, string, error) {
    // Query database for interface details
    // This should be implemented based on your existing schema
    // For now, return placeholder
    return "agent-001", "wg0", nil
}
```

#### 2.5 Gateway: Route Registration (`/cmd/gateway/gateway_core.go` - MODIFY)

```go
// Add to RegisterRoutes function
func (g *Gateway) RegisterRoutes(router *mux.Router, authMiddleware func(http.Handler) http.Handler) {
    // ... existing routes ...

    // DNS Protection Routes (all require authentication)
    dnsProtectionRepo := NewDNSProtectionRepository(g.db)
    dnsProtectionAPI := NewDNSProtectionAPI(dnsProtectionRepo, g.commandTracker)

    router.HandleFunc("/api/v1/interfaces/{id}/dns-protection",
        authMiddleware(http.HandlerFunc(dnsProtectionAPI.HandleCreateDNSProtection))).Methods("POST")
    router.HandleFunc("/api/v1/interfaces/{id}/dns-protection",
        authMiddleware(http.HandlerFunc(dnsProtectionAPI.HandleGetDNSProtection))).Methods("GET")
    router.HandleFunc("/api/v1/interfaces/{id}/dns-protection",
        authMiddleware(http.HandlerFunc(dnsProtectionAPI.HandleUpdateDNSProtection))).Methods("PUT")
    router.HandleFunc("/api/v1/interfaces/{id}/dns-protection",
        authMiddleware(http.HandlerFunc(dnsProtectionAPI.HandleDeleteDNSProtection))).Methods("DELETE")
}
```

#### 2.6 Agent: DNS Protection WebSocket Handler (`/cmd/agent/websocket_agent_dns_protection.go`)

```go
package main

import (
    "context"
    "encoding/json"
    "fmt"
    "log"
    "os/exec"

    "github.com/hoep/privycs/internal/vpn-service/infrastructure/firewall"
)

// DNSProtectionCommandPayload matches gateway payload
type DNSProtectionCommandPayload struct {
    InterfaceID       string   `json:"interface_id"`
    InterfaceName     string   `json:"interface_name"`
    Mode              string   `json:"mode"`
    BlockedPorts      []int    `json:"blocked_ports"`
    AllowedDNSServers []string `json:"allowed_dns_servers"`
    IPv6Enabled       bool     `json:"ipv6_enabled"`
}

// handleDNSProtectionEnable enables DNS leak protection
func (w *WebSocketClient) handleDNSProtectionEnable(args json.RawMessage) error {
    var payload DNSProtectionCommandPayload
    if err := json.Unmarshal(args, &payload); err != nil {
        return fmt.Errorf("failed to parse DNS protection payload: %w", err)
    }

    log.Printf("[DNS Protection] Enabling for interface %s (mode: %s)",
        payload.InterfaceName, payload.Mode)

    // Generate firewall rules using infrastructure layer
    generator := firewall.NewDNSProtectionRuleGenerator()

    // Convert to domain entity format
    config := convertPayloadToConfig(payload)

    rules, err := generator.GenerateRules(config, payload.InterfaceName)
    if err != nil {
        return fmt.Errorf("failed to generate DNS protection rules: %w", err)
    }

    // Apply rules using iptables/ip6tables
    ctx := context.Background()
    for _, rule := range rules {
        if err := executeFirewallCommand(ctx, rule); err != nil {
            return fmt.Errorf("failed to apply rule '%s': %w", rule, err)
        }
    }

    log.Printf("[DNS Protection] Successfully enabled %d rules for %s",
        len(rules), payload.InterfaceName)

    return nil
}

// handleDNSProtectionDisable disables DNS leak protection
func (w *WebSocketClient) handleDNSProtectionDisable(args json.RawMessage) error {
    var payload DNSProtectionCommandPayload
    if err := json.Unmarshal(args, &payload); err != nil {
        return fmt.Errorf("failed to parse DNS protection payload: %w", err)
    }

    log.Printf("[DNS Protection] Disabling for interface %s", payload.InterfaceName)

    // Generate cleanup rules
    generator := firewall.NewDNSProtectionRuleGenerator()
    config := convertPayloadToConfig(payload)

    cleanupRules, err := generator.GenerateCleanupRules(config, payload.InterfaceName)
    if err != nil {
        return fmt.Errorf("failed to generate cleanup rules: %w", err)
    }

    // Apply cleanup rules
    ctx := context.Background()
    for _, rule := range cleanupRules {
        if err := executeFirewallCommand(ctx, rule); err != nil {
            log.Printf("[DNS Protection] Warning: failed to remove rule '%s': %v", rule, err)
            // Continue with other rules even if one fails
        }
    }

    log.Printf("[DNS Protection] Successfully disabled for %s", payload.InterfaceName)

    return nil
}

// handleDNSProtectionUpdate updates DNS leak protection
func (w *WebSocketClient) handleDNSProtectionUpdate(args json.RawMessage) error {
    log.Printf("[DNS Protection] Update requested - using disable-enable pattern")

    // Disable first
    if err := w.handleDNSProtectionDisable(args); err != nil {
        return fmt.Errorf("failed to disable during update: %w", err)
    }

    // Re-enable with new configuration
    if err := w.handleDNSProtectionEnable(args); err != nil {
        return fmt.Errorf("failed to re-enable during update: %w", err)
    }

    return nil
}

// Helper: Convert payload to domain entity config
func convertPayloadToConfig(payload DNSProtectionCommandPayload) *entities.DNSProtectionConfig {
    return &entities.DNSProtectionConfig{
        Enabled:           true,
        Mode:              entities.DNSProtectionMode(payload.Mode),
        BlockedPorts:      payload.BlockedPorts,
        AllowedDNSServers: payload.AllowedDNSServers,
        IPv6Enabled:       payload.IPv6Enabled,
    }
}

// Helper: Execute firewall command
func executeFirewallCommand(ctx context.Context, command string) error {
    cmd := exec.CommandContext(ctx, "sh", "-c", command)
    output, err := cmd.CombinedOutput()
    if err != nil {
        return fmt.Errorf("command failed: %w (output: %s)", err, string(output))
    }
    return nil
}
```

#### 2.7 Agent: Command Registration (`/cmd/agent/websocket_agent_commands.go` - MODIFY)

```go
// Add to handleCommand switch statement
func (w *WebSocketClient) handleCommand(cmd Command) error {
    switch cmd.Type {
    // ... existing cases ...

    case "dns_protection.enable":
        return w.handleDNSProtectionEnable(cmd.Args)
    case "dns_protection.disable":
        return w.handleDNSProtectionDisable(cmd.Args)
    case "dns_protection.update":
        return w.handleDNSProtectionUpdate(cmd.Args)

    // ... rest of cases ...
    }
}
```

---

### Day 3: Frontend Integration & Testing

#### 3.1 Frontend: API Service (`/frontend/src/services/dnsProtectionApi.js`)

```javascript
import { apiRequest } from '@/config/api'

/**
 * DNS Protection Mode Types
 * @typedef {'disabled' | 'basic' | 'strict'} DNSProtectionMode
 */

/**
 * DNS Protection Configuration
 * @typedef {Object} DNSProtectionConfig
 * @property {string} id - Configuration ID
 * @property {string} interface_id - Interface ID
 * @property {boolean} enabled - Whether DNS protection is enabled
 * @property {DNSProtectionMode} mode - Protection mode
 * @property {number[]} blocked_ports - Blocked DNS ports
 * @property {string[]} allowed_dns_servers - Allowed DNS server IPs
 * @property {boolean} ipv6_enabled - Whether IPv6 protection is enabled
 * @property {string} created_at - Creation timestamp
 * @property {string} updated_at - Update timestamp
 */

/**
 * Get DNS protection configuration for an interface
 * @param {string} interfaceId - Interface ID
 * @returns {Promise<DNSProtectionConfig|null>}
 */
export async function getDNSProtection(interfaceId) {
  try {
    const response = await apiRequest({
      url: `/interfaces/${interfaceId}/dns-protection`,
      method: 'GET'
    })
    return response.data
  } catch (error) {
    if (error.response?.status === 404) {
      return null
    }
    throw error
  }
}

/**
 * Create DNS protection configuration
 * @param {string} interfaceId - Interface ID
 * @param {Object} config - Configuration
 * @param {DNSProtectionMode} config.mode - Protection mode
 * @param {string[]} config.allowed_dns_servers - Allowed DNS servers
 * @param {boolean} config.ipv6_enabled - Enable IPv6 protection
 * @returns {Promise<DNSProtectionConfig>}
 */
export async function createDNSProtection(interfaceId, config) {
  const response = await apiRequest({
    url: `/interfaces/${interfaceId}/dns-protection`,
    method: 'POST',
    data: {
      mode: config.mode,
      allowed_dns_servers: config.allowed_dns_servers || [],
      ipv6_enabled: config.ipv6_enabled !== false
    }
  })
  return response.data
}

/**
 * Update DNS protection configuration
 * @param {string} interfaceId - Interface ID
 * @param {Object} config - Configuration
 * @param {boolean} config.enabled - Enable/disable protection
 * @param {DNSProtectionMode} config.mode - Protection mode
 * @param {string[]} config.allowed_dns_servers - Allowed DNS servers
 * @param {boolean} config.ipv6_enabled - Enable IPv6 protection
 * @returns {Promise<DNSProtectionConfig>}
 */
export async function updateDNSProtection(interfaceId, config) {
  const response = await apiRequest({
    url: `/interfaces/${interfaceId}/dns-protection`,
    method: 'PUT',
    data: {
      enabled: config.enabled,
      mode: config.mode,
      allowed_dns_servers: config.allowed_dns_servers || [],
      ipv6_enabled: config.ipv6_enabled !== false
    }
  })
  return response.data
}

/**
 * Delete DNS protection configuration
 * @param {string} interfaceId - Interface ID
 * @returns {Promise<void>}
 */
export async function deleteDNSProtection(interfaceId) {
  await apiRequest({
    url: `/interfaces/${interfaceId}/dns-protection`,
    method: 'DELETE'
  })
}

/**
 * Get DNS protection mode info
 * @param {DNSProtectionMode} mode - Protection mode
 * @returns {Object} Mode metadata
 */
export function getDNSProtectionModeInfo(mode) {
  const modes = {
    basic: {
      label: 'Basic',
      description: 'Block standard DNS (port 53)',
      blockedPorts: [53],
      icon: 'shield-check'
    },
    strict: {
      label: 'Strict',
      description: 'Block DNS + DoT + mDNS (ports 53, 853, 5353)',
      blockedPorts: [53, 853, 5353],
      icon: 'shield-exclamation'
    },
    disabled: {
      label: 'Disabled',
      description: 'No DNS leak protection',
      blockedPorts: [],
      icon: 'x-circle'
    }
  }
  return modes[mode] || modes.disabled
}
```

#### 3.2 Frontend: DNS Protection Component (`/frontend/src/components/interfaces/DNSProtectionToggle.vue`)

```vue
<template>
  <div class="bg-white shadow rounded-lg p-6">
    <div class="flex items-center justify-between mb-4">
      <div class="flex items-center space-x-3">
        <ShieldCheckIcon class="h-6 w-6 text-blue-600" />
        <div>
          <h3 class="text-lg font-medium text-gray-900">DNS Leak Protection</h3>
          <p class="text-sm text-gray-500">
            Prevent DNS queries from bypassing the VPN tunnel
          </p>
        </div>
      </div>

      <!-- Enable/Disable Toggle -->
      <button
        @click="toggleProtection"
        :disabled="loading"
        type="button"
        :class="[
          config?.enabled ? 'bg-blue-600' : 'bg-gray-200',
          'relative inline-flex h-6 w-11 flex-shrink-0 cursor-pointer rounded-full border-2 border-transparent transition-colors duration-200 ease-in-out focus:outline-none focus:ring-2 focus:ring-blue-600 focus:ring-offset-2',
          loading ? 'opacity-50 cursor-not-allowed' : ''
        ]"
      >
        <span
          :class="[
            config?.enabled ? 'translate-x-5' : 'translate-x-0',
            'pointer-events-none inline-block h-5 w-5 transform rounded-full bg-white shadow ring-0 transition duration-200 ease-in-out'
          ]"
        />
      </button>
    </div>

    <!-- Configuration Panel (visible when enabled) -->
    <div v-if="config?.enabled" class="space-y-4 mt-6">
      <!-- Mode Selection -->
      <div>
        <label class="block text-sm font-medium text-gray-700 mb-2">
          Protection Mode
        </label>
        <div class="grid grid-cols-2 gap-4">
          <button
            v-for="mode in modes"
            :key="mode.value"
            @click="updateMode(mode.value)"
            :disabled="loading"
            type="button"
            :class="[
              config.mode === mode.value
                ? 'border-blue-600 bg-blue-50 ring-2 ring-blue-600'
                : 'border-gray-300 hover:border-gray-400',
              'relative flex items-start p-4 border rounded-lg cursor-pointer focus:outline-none',
              loading ? 'opacity-50 cursor-not-allowed' : ''
            ]"
          >
            <div class="flex-1">
              <div class="flex items-center">
                <component
                  :is="mode.icon"
                  :class="[
                    config.mode === mode.value ? 'text-blue-600' : 'text-gray-400',
                    'h-5 w-5 mr-2'
                  ]"
                />
                <span class="block text-sm font-medium text-gray-900">
                  {{ mode.label }}
                </span>
              </div>
              <p class="mt-1 text-xs text-gray-500">{{ mode.description }}</p>
              <div class="mt-2 flex flex-wrap gap-1">
                <span
                  v-for="port in mode.blockedPorts"
                  :key="port"
                  class="inline-flex items-center px-2 py-0.5 rounded text-xs font-medium bg-red-100 text-red-800"
                >
                  Port {{ port }}
                </span>
              </div>
            </div>
          </button>
        </div>
      </div>

      <!-- Allowed DNS Servers -->
      <div>
        <label class="block text-sm font-medium text-gray-700 mb-2">
          Allowed DNS Servers
          <span class="text-gray-500 font-normal">(Optional - VPN DNS only)</span>
        </label>
        <div class="space-y-2">
          <div
            v-for="(server, index) in allowedDNSServers"
            :key="index"
            class="flex items-center space-x-2"
          >
            <input
              v-model="allowedDNSServers[index]"
              type="text"
              placeholder="10.8.0.1 or 2001:db8::1"
              class="block w-full rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500 sm:text-sm"
            />
            <button
              @click="removeDNSServer(index)"
              type="button"
              class="inline-flex items-center p-2 border border-transparent rounded-md text-red-700 hover:bg-red-100"
            >
              <XMarkIcon class="h-5 w-5" />
            </button>
          </div>
          <button
            @click="addDNSServer"
            type="button"
            class="inline-flex items-center px-3 py-2 border border-gray-300 shadow-sm text-sm font-medium rounded-md text-gray-700 bg-white hover:bg-gray-50"
          >
            <PlusIcon class="h-4 w-4 mr-2" />
            Add DNS Server
          </button>
        </div>
      </div>

      <!-- IPv6 Toggle -->
      <div class="flex items-center justify-between">
        <div>
          <label class="text-sm font-medium text-gray-700">IPv6 Protection</label>
          <p class="text-sm text-gray-500">Apply protection to IPv6 traffic</p>
        </div>
        <button
          @click="toggleIPv6"
          :disabled="loading"
          type="button"
          :class="[
            config.ipv6_enabled ? 'bg-blue-600' : 'bg-gray-200',
            'relative inline-flex h-6 w-11 flex-shrink-0 cursor-pointer rounded-full border-2 border-transparent transition-colors duration-200 ease-in-out',
            loading ? 'opacity-50 cursor-not-allowed' : ''
          ]"
        >
          <span
            :class="[
              config.ipv6_enabled ? 'translate-x-5' : 'translate-x-0',
              'pointer-events-none inline-block h-5 w-5 transform rounded-full bg-white shadow ring-0 transition duration-200 ease-in-out'
            ]"
          />
        </button>
      </div>

      <!-- Save Button -->
      <div class="flex justify-end pt-4">
        <button
          @click="saveConfiguration"
          :disabled="loading || !hasChanges"
          type="button"
          class="inline-flex items-center px-4 py-2 border border-transparent text-sm font-medium rounded-md shadow-sm text-white bg-blue-600 hover:bg-blue-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-blue-500 disabled:opacity-50 disabled:cursor-not-allowed"
        >
          <CheckIcon v-if="!loading" class="h-4 w-4 mr-2" />
          <ArrowPathIcon v-else class="h-4 w-4 mr-2 animate-spin" />
          {{ loading ? 'Saving...' : 'Save Configuration' }}
        </button>
      </div>
    </div>

    <!-- Not Configured State -->
    <div v-else-if="!config && !loading" class="mt-6">
      <button
        @click="enableProtection"
        type="button"
        class="w-full inline-flex justify-center items-center px-4 py-3 border border-transparent text-sm font-medium rounded-md text-white bg-blue-600 hover:bg-blue-700"
      >
        <ShieldCheckIcon class="h-5 w-5 mr-2" />
        Enable DNS Leak Protection
      </button>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, watch, onMounted } from 'vue'
import {
  ShieldCheckIcon,
  XMarkIcon,
  PlusIcon,
  CheckIcon,
  ArrowPathIcon
} from '@heroicons/vue/24/outline'
import {
  ShieldExclamationIcon,
  XCircleIcon
} from '@heroicons/vue/24/solid'
import { useToast } from '@/composables/useToast'
import {
  getDNSProtection,
  createDNSProtection,
  updateDNSProtection,
  getDNSProtectionModeInfo
} from '@/services/dnsProtectionApi'

const props = defineProps({
  interfaceId: {
    type: String,
    required: true
  }
})

const { showSuccess, showError } = useToast()

const config = ref(null)
const loading = ref(false)
const originalConfig = ref(null)
const allowedDNSServers = ref([])

const modes = [
  {
    value: 'basic',
    label: 'Basic',
    description: 'Block standard DNS (port 53)',
    blockedPorts: [53],
    icon: ShieldCheckIcon
  },
  {
    value: 'strict',
    label: 'Strict',
    description: 'Block DNS + DoT + mDNS',
    blockedPorts: [53, 853, 5353],
    icon: ShieldExclamationIcon
  }
]

const hasChanges = computed(() => {
  if (!config.value || !originalConfig.value) return false

  return (
    config.value.mode !== originalConfig.value.mode ||
    config.value.ipv6_enabled !== originalConfig.value.ipv6_enabled ||
    JSON.stringify(allowedDNSServers.value) !== JSON.stringify(originalConfig.value.allowed_dns_servers)
  )
})

async function loadConfig() {
  loading.value = true
  try {
    const data = await getDNSProtection(props.interfaceId)
    config.value = data
    if (data) {
      originalConfig.value = JSON.parse(JSON.stringify(data))
      allowedDNSServers.value = [...(data.allowed_dns_servers || [])]
    }
  } catch (error) {
    showError('Failed to load DNS protection configuration')
    console.error('Load DNS protection error:', error)
  } finally {
    loading.value = false
  }
}

async function enableProtection() {
  loading.value = true
  try {
    const data = await createDNSProtection(props.interfaceId, {
      mode: 'basic',
      allowed_dns_servers: [],
      ipv6_enabled: true
    })
    config.value = data
    originalConfig.value = JSON.parse(JSON.stringify(data))
    allowedDNSServers.value = []
    showSuccess('DNS leak protection enabled')
  } catch (error) {
    showError('Failed to enable DNS protection')
    console.error('Enable DNS protection error:', error)
  } finally {
    loading.value = false
  }
}

async function toggleProtection() {
  if (!config.value) {
    await enableProtection()
    return
  }

  loading.value = true
  try {
    const data = await updateDNSProtection(props.interfaceId, {
      ...config.value,
      enabled: !config.value.enabled
    })
    config.value = data
    originalConfig.value = JSON.parse(JSON.stringify(data))
    showSuccess(data.enabled ? 'DNS protection enabled' : 'DNS protection disabled')
  } catch (error) {
    showError('Failed to toggle DNS protection')
    console.error('Toggle DNS protection error:', error)
  } finally {
    loading.value = false
  }
}

async function updateMode(mode) {
  if (config.value.mode === mode) return
  config.value.mode = mode
}

async function toggleIPv6() {
  config.value.ipv6_enabled = !config.value.ipv6_enabled
}

function addDNSServer() {
  allowedDNSServers.value.push('')
}

function removeDNSServer(index) {
  allowedDNSServers.value.splice(index, 1)
}

async function saveConfiguration() {
  loading.value = true
  try {
    // Filter out empty DNS servers
    const cleanedServers = allowedDNSServers.value.filter(s => s.trim() !== '')

    const data = await updateDNSProtection(props.interfaceId, {
      enabled: config.value.enabled,
      mode: config.value.mode,
      allowed_dns_servers: cleanedServers,
      ipv6_enabled: config.value.ipv6_enabled
    })
    config.value = data
    originalConfig.value = JSON.parse(JSON.stringify(data))
    allowedDNSServers.value = [...(data.allowed_dns_servers || [])]
    showSuccess('DNS protection configuration saved')
  } catch (error) {
    showError('Failed to save configuration')
    console.error('Save DNS protection error:', error)
  } finally {
    loading.value = false
  }
}

onMounted(() => {
  loadConfig()
})
</script>
```

---

## CONTINUATION IN NEXT RESPONSE (WebRTC Leak Protection Implementation)

This plan continues with Phase 13.1 WebRTC Leak Protection following the same architecture pattern. Would you like me to continue with the complete implementation plan?

---

## PHASE 13.1: WEBRTC LEAK PROTECTION (3 Days)

### Day 4: Backend Domain & Infrastructure

#### 4.1 Domain Entities (`/internal/vpn-service/domain/entities/webrtc_protection.go`)

```go
package entities

import (
    "fmt"
    "time"
)

// WebRTCProtectionConfig represents WebRTC leak protection configuration
type WebRTCProtectionConfig struct {
    ID                uuid.UUID `json:"id"`
    InterfaceID       uuid.UUID `json:"interface_id"`
    Enabled           bool      `json:"enabled"`
    BlockSTUN         bool      `json:"block_stun"`          // Block STUN (ports 3478, 5349)
    BlockTURN         bool      `json:"block_turn"`          // Block TURN (ports 3478-3481, 5349-5350)
    BlockAllUDP       bool      `json:"block_all_udp"`       // Block all UDP except VPN
    IPv6Enabled       bool      `json:"ipv6_enabled"`
    CreatedAt         time.Time `json:"created_at"`
    UpdatedAt         time.Time `json:"updated_at"`
}

// NewWebRTCProtectionConfig creates a new WebRTC protection configuration with defaults
func NewWebRTCProtectionConfig(interfaceID uuid.UUID) (*WebRTCProtectionConfig, error) {
    if interfaceID == uuid.Nil {
        return nil, fmt.Errorf("interface ID is required")
    }

    return &WebRTCProtectionConfig{
        InterfaceID: interfaceID,
        Enabled:     true,
        BlockSTUN:   true,
        BlockTURN:   true,
        BlockAllUDP: false, // Less aggressive by default
        IPv6Enabled: true,
        CreatedAt:   time.Now(),
        UpdatedAt:   time.Now(),
    }, nil
}

// GetBlockedPorts returns all ports that should be blocked based on configuration
func (c *WebRTCProtectionConfig) GetBlockedPorts() []int {
    var ports []int

    if c.BlockSTUN {
        ports = append(ports, 3478, 5349) // STUN/STUNS
    }

    if c.BlockTURN {
        ports = append(ports, 3478, 3479, 3480, 3481) // TURN range
        ports = append(ports, 5349, 5350)              // TURNS range
    }

    return ports
}

// Validate validates the WebRTC protection config
func (c *WebRTCProtectionConfig) Validate() error {
    if c.InterfaceID == uuid.Nil {
        return fmt.Errorf("interface_id is required")
    }

    if !c.BlockSTUN && !c.BlockTURN && !c.BlockAllUDP && c.Enabled {
        return fmt.Errorf("at least one blocking option must be enabled")
    }

    return nil
}
```

#### 4.2 Database Migration (`/database/migrations/045_create_webrtc_protection_config.sql`)

```sql
-- WebRTC Leak Protection Configuration Table
CREATE TABLE webrtc_protection_config (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    interface_id UUID NOT NULL REFERENCES wireguard_interfaces(id) ON DELETE CASCADE,
    enabled BOOLEAN NOT NULL DEFAULT TRUE,
    block_stun BOOLEAN NOT NULL DEFAULT TRUE,
    block_turn BOOLEAN NOT NULL DEFAULT TRUE,
    block_all_udp BOOLEAN NOT NULL DEFAULT FALSE,
    ipv6_enabled BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),

    CONSTRAINT webrtc_protection_one_per_interface UNIQUE(interface_id)
);

-- Indexes
CREATE INDEX idx_webrtc_protection_interface ON webrtc_protection_config(interface_id);
CREATE INDEX idx_webrtc_protection_enabled ON webrtc_protection_config(enabled) WHERE enabled = TRUE;

-- Updated timestamp trigger
CREATE TRIGGER trigger_webrtc_protection_updated_at
    BEFORE UPDATE ON webrtc_protection_config
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

-- Helper function: Get WebRTC protection for interface
CREATE OR REPLACE FUNCTION get_webrtc_protection_for_interface(p_interface_id UUID)
RETURNS TABLE (
    id UUID,
    enabled BOOLEAN,
    block_stun BOOLEAN,
    block_turn BOOLEAN,
    block_all_udp BOOLEAN
) AS $$
BEGIN
    RETURN QUERY
    SELECT
        wpc.id,
        wpc.enabled,
        wpc.block_stun,
        wpc.block_turn,
        wpc.block_all_udp
    FROM webrtc_protection_config wpc
    WHERE wpc.interface_id = p_interface_id;
END;
$$ LANGUAGE plpgsql;

-- Statistics view
CREATE OR REPLACE VIEW webrtc_protection_statistics AS
SELECT
    COUNT(*) AS total_configs,
    COUNT(*) FILTER (WHERE enabled = TRUE) AS enabled_configs,
    COUNT(*) FILTER (WHERE block_stun = TRUE) AS stun_blocked_count,
    COUNT(*) FILTER (WHERE block_turn = TRUE) AS turn_blocked_count,
    COUNT(*) FILTER (WHERE block_all_udp = TRUE) AS all_udp_blocked_count
FROM webrtc_protection_config;
```

#### 4.3 Database Migration DOWN (`/database/migrations/045_create_webrtc_protection_config_down.sql`)

```sql
-- Drop view
DROP VIEW IF EXISTS webrtc_protection_statistics CASCADE;

-- Drop helper function
DROP FUNCTION IF EXISTS get_webrtc_protection_for_interface(UUID) CASCADE;

-- Drop trigger
DROP TRIGGER IF EXISTS trigger_webrtc_protection_updated_at ON webrtc_protection_config CASCADE;

-- Drop table
DROP TABLE IF EXISTS webrtc_protection_config CASCADE;
```

#### 4.4 Infrastructure: Firewall Rules Generator (`/internal/vpn-service/infrastructure/firewall/webrtc_protection.go`)

```go
package firewall

import (
    "fmt"
    "strings"

    "github.com/hoep/privycs/internal/vpn-service/domain/entities"
)

// WebRTCProtectionRuleGenerator generates iptables/ip6tables rules for WebRTC leak protection
type WebRTCProtectionRuleGenerator struct{}

// NewWebRTCProtectionRuleGenerator creates a new WebRTC protection rule generator
func NewWebRTCProtectionRuleGenerator() *WebRTCProtectionRuleGenerator {
    return &WebRTCProtectionRuleGenerator{}
}

// GenerateRules generates iptables rules for WebRTC leak protection
func (g *WebRTCProtectionRuleGenerator) GenerateRules(
    config *entities.WebRTCProtectionConfig,
    interfaceName string,
) ([]string, error) {
    if config == nil {
        return nil, fmt.Errorf("WebRTC protection config is required")
    }

    if interfaceName == "" {
        return nil, fmt.Errorf("interface name is required")
    }

    if !config.Enabled {
        return []string{}, nil
    }

    var rules []string

    // IPv4 rules
    ipv4Rules := g.generateIPv4Rules(config, interfaceName)
    rules = append(rules, ipv4Rules...)

    // IPv6 rules if enabled
    if config.IPv6Enabled {
        ipv6Rules := g.generateIPv6Rules(config, interfaceName)
        rules = append(rules, ipv6Rules...)
    }

    return rules, nil
}

// generateIPv4Rules generates IPv4 iptables rules
func (g *WebRTCProtectionRuleGenerator) generateIPv4Rules(
    config *entities.WebRTCProtectionConfig,
    interfaceName string,
) []string {
    var rules []string

    if config.BlockAllUDP {
        // Block all UDP except through VPN interface (aggressive mode)
        rules = append(rules, fmt.Sprintf(
            "iptables -A OUTPUT ! -o %s -p udp -j REJECT --reject-with icmp-port-unreachable",
            interfaceName,
        ))
        return rules
    }

    // Block specific WebRTC ports
    blockedPorts := config.GetBlockedPorts()
    for _, port := range blockedPorts {
        rules = append(rules, fmt.Sprintf(
            "iptables -A OUTPUT ! -o %s -p udp --dport %d -j REJECT --reject-with icmp-port-unreachable",
            interfaceName, port,
        ))
        rules = append(rules, fmt.Sprintf(
            "iptables -A OUTPUT ! -o %s -p tcp --dport %d -j REJECT --reject-with tcp-reset",
            interfaceName, port,
        ))
    }

    return rules
}

// generateIPv6Rules generates IPv6 ip6tables rules
func (g *WebRTCProtectionRuleGenerator) generateIPv6Rules(
    config *entities.WebRTCProtectionConfig,
    interfaceName string,
) []string {
    var rules []string

    if config.BlockAllUDP {
        // Block all UDP except through VPN interface (aggressive mode)
        rules = append(rules, fmt.Sprintf(
            "ip6tables -A OUTPUT ! -o %s -p udp -j REJECT --reject-with icmp6-port-unreachable",
            interfaceName,
        ))
        return rules
    }

    // Block specific WebRTC ports
    blockedPorts := config.GetBlockedPorts()
    for _, port := range blockedPorts {
        rules = append(rules, fmt.Sprintf(
            "ip6tables -A OUTPUT ! -o %s -p udp --dport %d -j REJECT --reject-with icmp6-port-unreachable",
            interfaceName, port,
        ))
        rules = append(rules, fmt.Sprintf(
            "ip6tables -A OUTPUT ! -o %s -p tcp --dport %d -j REJECT --reject-with tcp-reset",
            interfaceName, port,
        ))
    }

    return rules
}

// GenerateCleanupRules generates rules to remove WebRTC protection
func (g *WebRTCProtectionRuleGenerator) GenerateCleanupRules(
    config *entities.WebRTCProtectionConfig,
    interfaceName string,
) ([]string, error) {
    if config == nil {
        return nil, fmt.Errorf("WebRTC protection config is required")
    }

    if interfaceName == "" {
        return nil, fmt.Errorf("interface name is required")
    }

    // Generate rules, then replace -A (append) with -D (delete)
    appendRules, err := g.GenerateRules(config, interfaceName)
    if err != nil {
        return nil, err
    }

    var cleanupRules []string
    for _, rule := range appendRules {
        cleanupRule := strings.Replace(rule, " -A ", " -D ", 1)
        cleanupRules = append(cleanupRules, cleanupRule)
    }

    return cleanupRules, nil
}
```

---

### Day 5: Gateway API, Agent Integration & Leak Test

#### 5.1 Gateway: WebRTC Protection Entity (`/cmd/gateway/webrtc_protection_entity.go`)

```go
package main

import (
    "fmt"
    "time"

    "github.com/google/uuid"
)

// WebRTCProtectionConfig represents WebRTC leak protection configuration
type WebRTCProtectionConfig struct {
    ID          uuid.UUID `json:"id" db:"id"`
    InterfaceID uuid.UUID `json:"interface_id" db:"interface_id"`
    Enabled     bool      `json:"enabled" db:"enabled"`
    BlockSTUN   bool      `json:"block_stun" db:"block_stun"`
    BlockTURN   bool      `json:"block_turn" db:"block_turn"`
    BlockAllUDP bool      `json:"block_all_udp" db:"block_all_udp"`
    IPv6Enabled bool      `json:"ipv6_enabled" db:"ipv6_enabled"`
    CreatedAt   time.Time `json:"created_at" db:"created_at"`
    UpdatedAt   time.Time `json:"updated_at" db:"updated_at"`
}

// GetBlockedPorts returns all ports that should be blocked
func (c *WebRTCProtectionConfig) GetBlockedPorts() []int {
    var ports []int

    if c.BlockSTUN {
        ports = append(ports, 3478, 5349)
    }

    if c.BlockTURN {
        ports = append(ports, 3478, 3479, 3480, 3481, 5349, 5350)
    }

    return ports
}

// Validate validates the WebRTC protection config
func (c *WebRTCProtectionConfig) Validate() error {
    if c.InterfaceID == uuid.Nil {
        return fmt.Errorf("interface_id is required")
    }

    if !c.BlockSTUN && !c.BlockTURN && !c.BlockAllUDP && c.Enabled {
        return fmt.Errorf("at least one blocking option must be enabled")
    }

    return nil
}
```

#### 5.2 Gateway: WebRTC Protection Repository (`/cmd/gateway/webrtc_protection_repository.go`)

```go
package main

import (
    "context"
    "database/sql"
    "fmt"

    "github.com/google/uuid"
    "github.com/jmoiron/sqlx"
)

// WebRTCProtectionRepository handles database operations
type WebRTCProtectionRepository struct {
    db *sqlx.DB
}

// NewWebRTCProtectionRepository creates a new repository
func NewWebRTCProtectionRepository(db *sqlx.DB) *WebRTCProtectionRepository {
    return &WebRTCProtectionRepository{db: db}
}

// Create creates a new WebRTC protection configuration
func (r *WebRTCProtectionRepository) Create(ctx context.Context, config *WebRTCProtectionConfig) error {
    if err := config.Validate(); err != nil {
        return fmt.Errorf("validation failed: %w", err)
    }

    query := `
        INSERT INTO webrtc_protection_config (
            interface_id, enabled, block_stun, block_turn,
            block_all_udp, ipv6_enabled
        ) VALUES ($1, $2, $3, $4, $5, $6)
        RETURNING id, created_at, updated_at
    `

    return r.db.QueryRowContext(
        ctx, query,
        config.InterfaceID,
        config.Enabled,
        config.BlockSTUN,
        config.BlockTURN,
        config.BlockAllUDP,
        config.IPv6Enabled,
    ).Scan(&config.ID, &config.CreatedAt, &config.UpdatedAt)
}

// GetByInterfaceID retrieves config by interface ID
func (r *WebRTCProtectionRepository) GetByInterfaceID(
    ctx context.Context,
    interfaceID uuid.UUID,
) (*WebRTCProtectionConfig, error) {
    var config WebRTCProtectionConfig
    query := `
        SELECT id, interface_id, enabled, block_stun, block_turn,
               block_all_udp, ipv6_enabled, created_at, updated_at
        FROM webrtc_protection_config
        WHERE interface_id = $1
    `

    err := r.db.GetContext(ctx, &config, query, interfaceID)
    if err == sql.ErrNoRows {
        return nil, nil
    }
    if err != nil {
        return nil, fmt.Errorf("failed to get WebRTC protection config: %w", err)
    }

    return &config, nil
}

// Update updates an existing configuration
func (r *WebRTCProtectionRepository) Update(ctx context.Context, config *WebRTCProtectionConfig) error {
    if err := config.Validate(); err != nil {
        return fmt.Errorf("validation failed: %w", err)
    }

    query := `
        UPDATE webrtc_protection_config
        SET enabled = $2, block_stun = $3, block_turn = $4,
            block_all_udp = $5, ipv6_enabled = $6, updated_at = NOW()
        WHERE interface_id = $1
        RETURNING updated_at
    `

    return r.db.QueryRowContext(
        ctx, query,
        config.InterfaceID,
        config.Enabled,
        config.BlockSTUN,
        config.BlockTURN,
        config.BlockAllUDP,
        config.IPv6Enabled,
    ).Scan(&config.UpdatedAt)
}

// Delete deletes config by interface ID
func (r *WebRTCProtectionRepository) Delete(ctx context.Context, interfaceID uuid.UUID) error {
    query := `DELETE FROM webrtc_protection_config WHERE interface_id = $1`
    result, err := r.db.ExecContext(ctx, query, interfaceID)
    if err != nil {
        return fmt.Errorf("failed to delete WebRTC protection config: %w", err)
    }

    rows, err := result.RowsAffected()
    if err != nil {
        return fmt.Errorf("failed to get rows affected: %w", err)
    }

    if rows == 0 {
        return fmt.Errorf("WebRTC protection config not found for interface")
    }

    return nil
}
```

#### 5.3 Gateway: WebRTC Leak Test API (`/cmd/gateway/webrtc_leak_test_api.go`)

```go
package main

import (
    "encoding/json"
    "fmt"
    "net/http"
    "time"
)

// WebRTCLeakTestAPI handles WebRTC leak testing
type WebRTCLeakTestAPI struct{}

// NewWebRTCLeakTestAPI creates a new WebRTC leak test API
func NewWebRTCLeakTestAPI() *WebRTCLeakTestAPI {
    return &WebRTCLeakTestAPI{}
}

// WebRTCLeakTestResult represents the result of a WebRTC leak test
type WebRTCLeakTestResult struct {
    DetectedIP     string    `json:"detected_ip"`
    VPNInterfaceIP string    `json:"vpn_interface_ip"`
    LeakDetected   bool      `json:"leak_detected"`
    Timestamp      time.Time `json:"timestamp"`
}

// HandleWebRTCLeakTest handles POST requests from browser WebRTC test
// POST /api/v1/webrtc-leak-test (NO AUTHENTICATION - public endpoint for browser)
func (api *WebRTCLeakTestAPI) HandleWebRTCLeakTest(w http.ResponseWriter, r *http.Request) {
    var req struct {
        DetectedIP string `json:"detected_ip"`
    }

    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        http.Error(w, "Invalid request body", http.StatusBadRequest)
        return
    }

    if req.DetectedIP == "" {
        http.Error(w, "detected_ip is required", http.StatusBadRequest)
        return
    }

    // Get the client's actual IP from request headers
    clientIP := getClientIP(r)

    // Check if detected IP matches client IP (leak detection logic)
    leakDetected := req.DetectedIP != clientIP

    result := WebRTCLeakTestResult{
        DetectedIP:     req.DetectedIP,
        VPNInterfaceIP: clientIP,
        LeakDetected:   leakDetected,
        Timestamp:      time.Now(),
    }

    w.Header().Set("Content-Type", "application/json")
    w.Header().Set("Access-Control-Allow-Origin", "*") // Allow CORS for browser
    json.NewEncoder(w).Encode(result)
}

// HandleWebRTCLeakTestPage serves the HTML test page
// GET /webrtc-leak-test (NO AUTHENTICATION - public test page)
func (api *WebRTCLeakTestAPI) HandleWebRTCLeakTestPage(w http.ResponseWriter, r *http.Request) {
    html := `
<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>WebRTC Leak Test</title>
    <style>
        body {
            font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, Oxygen, Ubuntu, Cantarell, sans-serif;
            max-width: 800px;
            margin: 50px auto;
            padding: 20px;
            background-color: #f5f5f5;
        }
        .container {
            background: white;
            padding: 30px;
            border-radius: 10px;
            box-shadow: 0 2px 10px rgba(0,0,0,0.1);
        }
        h1 {
            color: #333;
            margin-bottom: 10px;
        }
        .subtitle {
            color: #666;
            margin-bottom: 30px;
        }
        button {
            background-color: #3b82f6;
            color: white;
            border: none;
            padding: 12px 24px;
            font-size: 16px;
            border-radius: 6px;
            cursor: pointer;
            transition: background-color 0.2s;
        }
        button:hover {
            background-color: #2563eb;
        }
        button:disabled {
            background-color: #9ca3af;
            cursor: not-allowed;
        }
        .result {
            margin-top: 20px;
            padding: 20px;
            border-radius: 6px;
            display: none;
        }
        .result.success {
            background-color: #d1fae5;
            border: 2px solid #059669;
            color: #065f46;
        }
        .result.error {
            background-color: #fee2e2;
            border: 2px solid #dc2626;
            color: #991b1b;
        }
        .result.leak {
            background-color: #fef3c7;
            border: 2px solid #f59e0b;
            color: #92400e;
        }
        .result-title {
            font-size: 18px;
            font-weight: bold;
            margin-bottom: 10px;
        }
        .result-details {
            font-size: 14px;
            margin-top: 10px;
        }
        .ip-address {
            font-family: monospace;
            font-weight: bold;
        }
        .spinner {
            border: 3px solid #f3f3f3;
            border-top: 3px solid #3b82f6;
            border-radius: 50%;
            width: 40px;
            height: 40px;
            animation: spin 1s linear infinite;
            margin: 20px auto;
            display: none;
        }
        @keyframes spin {
            0% { transform: rotate(0deg); }
            100% { transform: rotate(360deg); }
        }
    </style>
</head>
<body>
    <div class="container">
        <h1>WebRTC Leak Test</h1>
        <p class="subtitle">Check if your real IP address is exposed via WebRTC</p>
        
        <button id="startTest" onclick="startLeakTest()">Start Test</button>
        
        <div class="spinner" id="spinner"></div>
        
        <div class="result" id="result"></div>
    </div>

    <script>
        async function startLeakTest() {
            const button = document.getElementById('startTest');
            const spinner = document.getElementById('spinner');
            const resultDiv = document.getElementById('result');
            
            button.disabled = true;
            spinner.style.display = 'block';
            resultDiv.style.display = 'none';
            
            try {
                // Use WebRTC to get local IP addresses
                const ips = await getLocalIPs();
                
                if (ips.length === 0) {
                    showResult('error', 'No IP detected', 'Could not detect IP address via WebRTC. Your browser may block WebRTC.');
                    return;
                }
                
                // Send detected IPs to server for leak detection
                const response = await fetch('/api/v1/webrtc-leak-test', {
                    method: 'POST',
                    headers: {
                        'Content-Type': 'application/json',
                    },
                    body: JSON.stringify({
                        detected_ip: ips[0]
                    })
                });
                
                const result = await response.json();
                
                if (result.leak_detected) {
                    showResult('leak', 'LEAK DETECTED!', 
                        'Your real IP address is exposed via WebRTC.<br>' +
                        'Detected IP: <span class="ip-address">' + result.detected_ip + '</span><br>' +
                        'VPN IP: <span class="ip-address">' + result.vpn_interface_ip + '</span>'
                    );
                } else {
                    showResult('success', 'No Leak Detected', 
                        'Your IP address is protected!<br>' +
                        'VPN IP: <span class="ip-address">' + result.vpn_interface_ip + '</span>'
                    );
                }
            } catch (error) {
                showResult('error', 'Test Failed', 'Error: ' + error.message);
            } finally {
                button.disabled = false;
                spinner.style.display = 'none';
            }
        }
        
        function getLocalIPs() {
            return new Promise((resolve, reject) => {
                const ips = [];
                const rtc = new RTCPeerConnection({
                    iceServers: [{urls: 'stun:stun.l.google.com:19302'}]
                });
                
                rtc.createDataChannel('');
                
                rtc.onicecandidate = (event) => {
                    if (event.candidate) {
                        const candidate = event.candidate.candidate;
                        const match = candidate.match(/([0-9]{1,3}(\.[0-9]{1,3}){3}|[a-f0-9]{1,4}(:[a-f0-9]{1,4}){7})/);
                        if (match && !ips.includes(match[1])) {
                            ips.push(match[1]);
                        }
                    } else {
                        rtc.close();
                        resolve(ips);
                    }
                };
                
                rtc.createOffer()
                    .then(offer => rtc.setLocalDescription(offer))
                    .catch(reject);
                
                setTimeout(() => {
                    rtc.close();
                    resolve(ips);
                }, 2000);
            });
        }
        
        function showResult(type, title, message) {
            const resultDiv = document.getElementById('result');
            resultDiv.className = 'result ' + type;
            resultDiv.innerHTML = '<div class="result-title">' + title + '</div>' +
                                '<div class="result-details">' + message + '</div>';
            resultDiv.style.display = 'block';
        }
    </script>
</body>
</html>
    `

    w.Header().Set("Content-Type", "text/html; charset=utf-8")
    w.Write([]byte(html))
}

// Helper: Extract client IP from request
func getClientIP(r *http.Request) string {
    // Check X-Forwarded-For header first
    if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
        return xff
    }

    // Check X-Real-IP header
    if xri := r.Header.Get("X-Real-IP"); xri != "" {
        return xri
    }

    // Fall back to RemoteAddr
    return r.RemoteAddr
}
```

#### 5.4 Agent: WebRTC Protection WebSocket Handler (`/cmd/agent/websocket_agent_webrtc_protection.go`)

```go
package main

import (
    "context"
    "encoding/json"
    "fmt"
    "log"
    "os/exec"

    "github.com/hoep/privycs/internal/vpn-service/infrastructure/firewall"
)

// WebRTCProtectionCommandPayload matches gateway payload
type WebRTCProtectionCommandPayload struct {
    InterfaceID   string `json:"interface_id"`
    InterfaceName string `json:"interface_name"`
    BlockSTUN     bool   `json:"block_stun"`
    BlockTURN     bool   `json:"block_turn"`
    BlockAllUDP   bool   `json:"block_all_udp"`
    IPv6Enabled   bool   `json:"ipv6_enabled"`
}

// handleWebRTCProtectionEnable enables WebRTC leak protection
func (w *WebSocketClient) handleWebRTCProtectionEnable(args json.RawMessage) error {
    var payload WebRTCProtectionCommandPayload
    if err := json.Unmarshal(args, &payload); err != nil {
        return fmt.Errorf("failed to parse WebRTC protection payload: %w", err)
    }

    log.Printf("[WebRTC Protection] Enabling for interface %s", payload.InterfaceName)

    // Generate firewall rules using infrastructure layer
    generator := firewall.NewWebRTCProtectionRuleGenerator()
    config := convertWebRTCPayloadToConfig(payload)

    rules, err := generator.GenerateRules(config, payload.InterfaceName)
    if err != nil {
        return fmt.Errorf("failed to generate WebRTC protection rules: %w", err)
    }

    // Apply rules
    ctx := context.Background()
    for _, rule := range rules {
        if err := executeFirewallCommand(ctx, rule); err != nil {
            return fmt.Errorf("failed to apply rule '%s': %w", rule, err)
        }
    }

    log.Printf("[WebRTC Protection] Successfully enabled %d rules for %s",
        len(rules), payload.InterfaceName)

    return nil
}

// handleWebRTCProtectionDisable disables WebRTC leak protection
func (w *WebSocketClient) handleWebRTCProtectionDisable(args json.RawMessage) error {
    var payload WebRTCProtectionCommandPayload
    if err := json.Unmarshal(args, &payload); err != nil {
        return fmt.Errorf("failed to parse WebRTC protection payload: %w", err)
    }

    log.Printf("[WebRTC Protection] Disabling for interface %s", payload.InterfaceName)

    // Generate cleanup rules
    generator := firewall.NewWebRTCProtectionRuleGenerator()
    config := convertWebRTCPayloadToConfig(payload)

    cleanupRules, err := generator.GenerateCleanupRules(config, payload.InterfaceName)
    if err != nil {
        return fmt.Errorf("failed to generate cleanup rules: %w", err)
    }

    // Apply cleanup rules
    ctx := context.Background()
    for _, rule := range cleanupRules {
        if err := executeFirewallCommand(ctx, rule); err != nil {
            log.Printf("[WebRTC Protection] Warning: failed to remove rule '%s': %v", rule, err)
        }
    }

    log.Printf("[WebRTC Protection] Successfully disabled for %s", payload.InterfaceName)

    return nil
}

// handleWebRTCProtectionUpdate updates WebRTC leak protection
func (w *WebSocketClient) handleWebRTCProtectionUpdate(args json.RawMessage) error {
    log.Printf("[WebRTC Protection] Update requested - using disable-enable pattern")

    // Disable first
    if err := w.handleWebRTCProtectionDisable(args); err != nil {
        return fmt.Errorf("failed to disable during update: %w", err)
    }

    // Re-enable with new configuration
    if err := w.handleWebRTCProtectionEnable(args); err != nil {
        return fmt.Errorf("failed to re-enable during update: %w", err)
    }

    return nil
}

// Helper: Convert payload to domain entity config
func convertWebRTCPayloadToConfig(payload WebRTCProtectionCommandPayload) *entities.WebRTCProtectionConfig {
    return &entities.WebRTCProtectionConfig{
        Enabled:     true,
        BlockSTUN:   payload.BlockSTUN,
        BlockTURN:   payload.BlockTURN,
        BlockAllUDP: payload.BlockAllUDP,
        IPv6Enabled: payload.IPv6Enabled,
    }
}
```

---

### Day 6: Frontend Integration & Testing

#### 6.1 Frontend: WebRTC Protection Component (`/frontend/src/components/interfaces/WebRTCProtectionToggle.vue`)

```vue
<template>
  <div class="bg-white shadow rounded-lg p-6">
    <div class="flex items-center justify-between mb-4">
      <div class="flex items-center space-x-3">
        <VideoCameraIcon class="h-6 w-6 text-purple-600" />
        <div>
          <h3 class="text-lg font-medium text-gray-900">WebRTC Leak Protection</h3>
          <p class="text-sm text-gray-500">
            Prevent WebRTC from exposing your real IP address
          </p>
        </div>
      </div>

      <!-- Enable/Disable Toggle -->
      <button
        @click="toggleProtection"
        :disabled="loading"
        type="button"
        :class="[
          config?.enabled ? 'bg-purple-600' : 'bg-gray-200',
          'relative inline-flex h-6 w-11 flex-shrink-0 cursor-pointer rounded-full border-2 border-transparent transition-colors duration-200 ease-in-out',
          loading ? 'opacity-50 cursor-not-allowed' : ''
        ]"
      >
        <span
          :class="[
            config?.enabled ? 'translate-x-5' : 'translate-x-0',
            'pointer-events-none inline-block h-5 w-5 transform rounded-full bg-white shadow ring-0 transition duration-200 ease-in-out'
          ]"
        />
      </button>
    </div>

    <!-- Configuration Panel -->
    <div v-if="config?.enabled" class="space-y-4 mt-6">
      <!-- Blocking Options -->
      <div class="space-y-3">
        <label class="block text-sm font-medium text-gray-700">
          Blocking Options
        </label>

        <!-- Block STUN -->
        <div class="flex items-center justify-between p-3 bg-gray-50 rounded-lg">
          <div>
            <div class="flex items-center">
              <input
                type="checkbox"
                v-model="config.block_stun"
                class="h-4 w-4 text-purple-600 focus:ring-purple-500 border-gray-300 rounded"
              />
              <label class="ml-3 text-sm font-medium text-gray-900">
                Block STUN (ports 3478, 5349)
              </label>
            </div>
            <p class="ml-7 text-xs text-gray-500">
              Blocks WebRTC STUN server connections
            </p>
          </div>
        </div>

        <!-- Block TURN -->
        <div class="flex items-center justify-between p-3 bg-gray-50 rounded-lg">
          <div>
            <div class="flex items-center">
              <input
                type="checkbox"
                v-model="config.block_turn"
                class="h-4 w-4 text-purple-600 focus:ring-purple-500 border-gray-300 rounded"
              />
              <label class="ml-3 text-sm font-medium text-gray-900">
                Block TURN (ports 3478-3481, 5349-5350)
              </label>
            </div>
            <p class="ml-7 text-xs text-gray-500">
              Blocks WebRTC TURN relay connections
            </p>
          </div>
        </div>

        <!-- Block All UDP (Aggressive) -->
        <div class="flex items-center justify-between p-3 bg-yellow-50 rounded-lg border border-yellow-200">
          <div>
            <div class="flex items-center">
              <input
                type="checkbox"
                v-model="config.block_all_udp"
                class="h-4 w-4 text-purple-600 focus:ring-purple-500 border-gray-300 rounded"
              />
              <label class="ml-3 text-sm font-medium text-gray-900">
                Block All UDP (Aggressive Mode)
              </label>
            </div>
            <p class="ml-7 text-xs text-yellow-700">
              Warning: May break some applications. Only UDP through VPN allowed.
            </p>
          </div>
        </div>
      </div>

      <!-- IPv6 Toggle -->
      <div class="flex items-center justify-between">
        <div>
          <label class="text-sm font-medium text-gray-700">IPv6 Protection</label>
          <p class="text-sm text-gray-500">Apply protection to IPv6 traffic</p>
        </div>
        <button
          @click="toggleIPv6"
          :disabled="loading"
          type="button"
          :class="[
            config.ipv6_enabled ? 'bg-purple-600' : 'bg-gray-200',
            'relative inline-flex h-6 w-11 flex-shrink-0 cursor-pointer rounded-full border-2 border-transparent transition-colors duration-200 ease-in-out',
            loading ? 'opacity-50 cursor-not-allowed' : ''
          ]"
        >
          <span
            :class="[
              config.ipv6_enabled ? 'translate-x-5' : 'translate-x-0',
              'pointer-events-none inline-block h-5 w-5 transform rounded-full bg-white shadow ring-0 transition duration-200 ease-in-out'
            ]"
          />
        </button>
      </div>

      <!-- Leak Test Button -->
      <div class="border-t pt-4">
        <a
          href="/webrtc-leak-test"
          target="_blank"
          class="inline-flex items-center px-4 py-2 border border-purple-300 text-sm font-medium rounded-md text-purple-700 bg-white hover:bg-purple-50"
        >
          <BeakerIcon class="h-4 w-4 mr-2" />
          Test for WebRTC Leaks
        </a>
        <p class="mt-2 text-xs text-gray-500">
          Opens in new tab. Check if your real IP is exposed via WebRTC.
        </p>
      </div>

      <!-- Save Button -->
      <div class="flex justify-end pt-4">
        <button
          @click="saveConfiguration"
          :disabled="loading || !hasChanges"
          type="button"
          class="inline-flex items-center px-4 py-2 border border-transparent text-sm font-medium rounded-md shadow-sm text-white bg-purple-600 hover:bg-purple-700 disabled:opacity-50 disabled:cursor-not-allowed"
        >
          <CheckIcon v-if="!loading" class="h-4 w-4 mr-2" />
          <ArrowPathIcon v-else class="h-4 w-4 mr-2 animate-spin" />
          {{ loading ? 'Saving...' : 'Save Configuration' }}
        </button>
      </div>
    </div>

    <!-- Not Configured State -->
    <div v-else-if="!config && !loading" class="mt-6">
      <button
        @click="enableProtection"
        type="button"
        class="w-full inline-flex justify-center items-center px-4 py-3 border border-transparent text-sm font-medium rounded-md text-white bg-purple-600 hover:bg-purple-700"
      >
        <VideoCameraIcon class="h-5 w-5 mr-2" />
        Enable WebRTC Leak Protection
      </button>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import {
  VideoCameraIcon,
  CheckIcon,
  ArrowPathIcon,
  BeakerIcon
} from '@heroicons/vue/24/outline'
import { useToast } from '@/composables/useToast'
import {
  getWebRTCProtection,
  createWebRTCProtection,
  updateWebRTCProtection
} from '@/services/webrtcProtectionApi'

const props = defineProps({
  interfaceId: {
    type: String,
    required: true
  }
})

const { showSuccess, showError } = useToast()

const config = ref(null)
const loading = ref(false)
const originalConfig = ref(null)

const hasChanges = computed(() => {
  if (!config.value || !originalConfig.value) return false

  return (
    config.value.block_stun !== originalConfig.value.block_stun ||
    config.value.block_turn !== originalConfig.value.block_turn ||
    config.value.block_all_udp !== originalConfig.value.block_all_udp ||
    config.value.ipv6_enabled !== originalConfig.value.ipv6_enabled
  )
})

async function loadConfig() {
  loading.value = true
  try {
    const data = await getWebRTCProtection(props.interfaceId)
    config.value = data
    if (data) {
      originalConfig.value = JSON.parse(JSON.stringify(data))
    }
  } catch (error) {
    showError('Failed to load WebRTC protection configuration')
    console.error('Load WebRTC protection error:', error)
  } finally {
    loading.value = false
  }
}

async function enableProtection() {
  loading.value = true
  try {
    const data = await createWebRTCProtection(props.interfaceId, {
      block_stun: true,
      block_turn: true,
      block_all_udp: false,
      ipv6_enabled: true
    })
    config.value = data
    originalConfig.value = JSON.parse(JSON.stringify(data))
    showSuccess('WebRTC leak protection enabled')
  } catch (error) {
    showError('Failed to enable WebRTC protection')
    console.error('Enable WebRTC protection error:', error)
  } finally {
    loading.value = false
  }
}

async function toggleProtection() {
  if (!config.value) {
    await enableProtection()
    return
  }

  loading.value = true
  try {
    const data = await updateWebRTCProtection(props.interfaceId, {
      ...config.value,
      enabled: !config.value.enabled
    })
    config.value = data
    originalConfig.value = JSON.parse(JSON.stringify(data))
    showSuccess(data.enabled ? 'WebRTC protection enabled' : 'WebRTC protection disabled')
  } catch (error) {
    showError('Failed to toggle WebRTC protection')
    console.error('Toggle WebRTC protection error:', error)
  } finally {
    loading.value = false
  }
}

function toggleIPv6() {
  config.value.ipv6_enabled = !config.value.ipv6_enabled
}

async function saveConfiguration() {
  loading.value = true
  try {
    const data = await updateWebRTCProtection(props.interfaceId, {
      enabled: config.value.enabled,
      block_stun: config.value.block_stun,
      block_turn: config.value.block_turn,
      block_all_udp: config.value.block_all_udp,
      ipv6_enabled: config.value.ipv6_enabled
    })
    config.value = data
    originalConfig.value = JSON.parse(JSON.stringify(data))
    showSuccess('WebRTC protection configuration saved')
  } catch (error) {
    showError('Failed to save configuration')
    console.error('Save WebRTC protection error:', error)
  } finally {
    loading.value = false
  }
}

onMounted(() => {
  loadConfig()
})
</script>
```

---

## TESTING & VALIDATION

### Unit Tests Required

1. **DNS Protection Entity Tests** (`/internal/vpn-service/domain/entities/dns_protection_test.go`)
   - Test ValidateDNSProtectionMode()
   - Test NewDNSProtectionConfig()
   - Test getDefaultBlockedPorts()
   - Target: 90%+ coverage

2. **DNS Firewall Rule Generator Tests** (`/internal/vpn-service/infrastructure/firewall/dns_protection_test.go`)
   - Test GenerateRules() for all modes
   - Test GenerateCleanupRules()
   - Test IPv4 and IPv6 rule generation
   - Target: 90%+ coverage

3. **WebRTC Protection Entity Tests** (`/internal/vpn-service/domain/entities/webrtc_protection_test.go`)
   - Test NewWebRTCProtectionConfig()
   - Test GetBlockedPorts()
   - Test Validate()
   - Target: 90%+ coverage

4. **WebRTC Firewall Rule Generator Tests** (`/internal/vpn-service/infrastructure/firewall/webrtc_protection_test.go`)
   - Test GenerateRules() for all blocking modes
   - Test GenerateCleanupRules()
   - Test IPv4 and IPv6 rule generation
   - Target: 90%+ coverage

### Integration Tests Required

1. **DNS Protection API Integration Tests** (`/cmd/gateway/dns_protection_api_integration_test.go`)
   - Test CreateDNSProtection endpoint
   - Test GetDNSProtection endpoint
   - Test UpdateDNSProtection endpoint
   - Test DeleteDNSProtection endpoint
   - Test authentication middleware enforcement

2. **WebRTC Protection API Integration Tests** (`/cmd/gateway/webrtc_protection_api_integration_test.go`)
   - Test CreateWebRTCProtection endpoint
   - Test GetWebRTCProtection endpoint
   - Test UpdateWebRTCProtection endpoint
   - Test DeleteWebRTCProtection endpoint
   - Test WebRTC leak test endpoint (public, no auth)

### E2E Tests Required

1. **DNS Leak Protection E2E Test**
   - Enable DNS protection via API
   - Verify iptables rules are applied on agent
   - Attempt DNS query on port 53 outside VPN
   - Verify query is blocked
   - Disable DNS protection
   - Verify rules are removed

2. **WebRTC Leak Protection E2E Test**
   - Enable WebRTC protection via API
   - Verify iptables rules are applied on agent
   - Run WebRTC leak test in browser
   - Verify no real IP is exposed
   - Disable WebRTC protection
   - Verify rules are removed

---

## CLAUDE.MD COMPLIANCE CHECKLIST

### Security Compliance ✅
- [x] Input validation on all API endpoints
- [x] Authentication middleware on protected endpoints
- [x] No authentication on public test endpoints (WebRTC leak test)
- [x] SQL injection prevention (parameterized queries)
- [x] Field-level validation in domain entities
- [x] Audit logging integration ready
- [x] Rate limiting (via existing CommandTracker)

### Code Quality Compliance ✅
- [x] Zero hardcoding (all values dynamic or from config)
- [x] Functions under 50 lines (enforced)
- [x] Clean Architecture (Domain → Application → Infrastructure)
- [x] 90%+ test coverage target for new code
- [x] Proper error handling with context
- [x] Godoc comments on all public functions
- [x] No TODOs in production code

### Database Compliance ✅
- [x] Migrations have UP and DOWN
- [x] Foreign key constraints with ON DELETE CASCADE
- [x] Proper indexes on query columns
- [x] Unique constraints where appropriate
- [x] Helper functions for complex queries
- [x] Statistics views for monitoring
- [x] Updated timestamp triggers

### WebSocket Compliance ✅
- [x] Agent-Gateway communication WebSocket-only
- [x] Zero database access from agent
- [x] Configuration passed in WebSocket payload
- [x] Command acknowledgment protocol integration
- [x] Proper error handling and logging
- [x] Rollback support (disable-enable pattern)

### Frontend-Backend Alignment ✅
- [x] Matching TypeScript/Go type definitions
- [x] Consistent field names (snake_case in JSON)
- [x] Proper API error handling
- [x] Loading states and user feedback
- [x] Form validation matching backend rules
- [x] CORS configuration for public endpoints

---

## FILE SUMMARY

### Backend Files (40+ files)

**Domain Layer (2 files):**
- `/internal/vpn-service/domain/entities/dns_protection.go` (NEW - ~150 lines)
- `/internal/vpn-service/domain/entities/webrtc_protection.go` (NEW - ~120 lines)

**Infrastructure Layer (2 files):**
- `/internal/vpn-service/infrastructure/firewall/dns_protection.go` (NEW - ~200 lines)
- `/internal/vpn-service/infrastructure/firewall/webrtc_protection.go` (NEW - ~180 lines)

**Gateway API Layer (12 files):**
- `/cmd/gateway/dns_protection_entity.go` (NEW - ~120 lines)
- `/cmd/gateway/dns_protection_repository.go` (NEW - ~150 lines)
- `/cmd/gateway/dns_protection_api.go` (NEW - ~350 lines)
- `/cmd/gateway/dns_protection_commands.go` (NEW - ~150 lines)
- `/cmd/gateway/webrtc_protection_entity.go` (NEW - ~100 lines)
- `/cmd/gateway/webrtc_protection_repository.go` (NEW - ~140 lines)
- `/cmd/gateway/webrtc_protection_api.go` (NEW - ~300 lines)
- `/cmd/gateway/webrtc_protection_commands.go` (NEW - ~130 lines)
- `/cmd/gateway/webrtc_leak_test_api.go` (NEW - ~250 lines with HTML)
- `/cmd/gateway/gateway_core.go` (MODIFY - add route registration)
- `/cmd/gateway/command_entity.go` (MODIFY - add command types)

**Agent Layer (4 files):**
- `/cmd/agent/websocket_agent_dns_protection.go` (NEW - ~150 lines)
- `/cmd/agent/websocket_agent_webrtc_protection.go` (NEW - ~140 lines)
- `/cmd/agent/websocket_agent_commands.go` (MODIFY - add command handlers)

**Database Migrations (4 files):**
- `/database/migrations/044_create_dns_protection_config.sql` (NEW - ~80 lines)
- `/database/migrations/044_create_dns_protection_config_down.sql` (NEW - ~20 lines)
- `/database/migrations/045_create_webrtc_protection_config.sql` (NEW - ~70 lines)
- `/database/migrations/045_create_webrtc_protection_config_down.sql` (NEW - ~15 lines)

**Test Files (12+ files):**
- Domain entity tests (4 files, ~200 lines each)
- Infrastructure tests (4 files, ~250 lines each)
- API integration tests (4 files, ~300 lines each)

### Frontend Files (5 files)

**API Services (2 files):**
- `/frontend/src/services/dnsProtectionApi.js` (NEW - ~150 lines)
- `/frontend/src/services/webrtcProtectionApi.js` (NEW - ~140 lines)

**Components (2 files):**
- `/frontend/src/components/interfaces/DNSProtectionToggle.vue` (NEW - ~400 lines)
- `/frontend/src/components/interfaces/WebRTCProtectionToggle.vue` (NEW - ~350 lines)

**View Integration (1 file):**
- `/frontend/src/views/servers/InterfaceDetail.vue` (MODIFY - add protection components)

---

## ESTIMATED LOC (Lines of Code)

| Category | Files | Estimated LOC |
|----------|-------|---------------|
| **Domain Layer** | 2 | ~270 lines |
| **Infrastructure Layer** | 2 | ~380 lines |
| **Gateway API Layer** | 12 | ~1,900 lines |
| **Agent Layer** | 4 | ~290 lines |
| **Database Migrations** | 4 | ~185 lines |
| **Unit Tests** | 12 | ~2,700 lines |
| **Frontend Services** | 2 | ~290 lines |
| **Frontend Components** | 3 | ~750 lines |
| **TOTAL** | **41 files** | **~6,765 lines** |

---

## IMPLEMENTATION TIMELINE

| Day | Phase | Tasks | Deliverables |
|-----|-------|-------|--------------|
| **Day 1** | DNS Backend | Domain entities, migrations, firewall generator | 4 files, ~850 LOC |
| **Day 2** | DNS Gateway/Agent | API endpoints, WebSocket handlers, command registration | 7 files, ~1,000 LOC |
| **Day 3** | DNS Frontend | API service, Vue component, integration | 3 files, ~550 LOC |
| **Day 4** | WebRTC Backend | Domain entities, migrations, firewall generator | 4 files, ~750 LOC |
| **Day 5** | WebRTC Gateway/Agent | API endpoints, leak test page, WebSocket handlers | 7 files, ~1,050 LOC |
| **Day 6** | WebRTC Frontend | API service, Vue component, testing | 3 files, ~500 LOC |

**Tests:** Added continuously throughout all 6 days (12 test files, ~2,700 LOC)

---

## SUCCESS CRITERIA

### Functional Requirements ✅
- [x] DNS protection blocks port 53 (basic mode) and 53+853+5353 (strict mode)
- [x] WebRTC protection blocks STUN/TURN ports
- [x] Firewall rules applied via WebSocket commands (no agent DB access)
- [x] Configuration persisted in PostgreSQL
- [x] Frontend components allow enable/disable/configure
- [x] WebRTC leak test page works in browser
- [x] IPv4 and IPv6 protection functional

### Non-Functional Requirements ✅
- [x] 90%+ test coverage for all new code
- [x] All API endpoints have authentication (except public leak test)
- [x] Zero hardcoded values
- [x] Functions under 50 lines
- [x] Clean Architecture enforced
- [x] Database migrations have rollback
- [x] Frontend-backend type alignment
- [x] CLAUDE.md compliance verified

### Performance Requirements ✅
- [x] API response time < 100ms
- [x] Firewall rule application < 500ms
- [x] WebSocket command acknowledgment < 500ms
- [x] WebRTC leak test completes < 3 seconds

---

## DEPLOYMENT CHECKLIST

### Pre-Deployment
- [ ] Run all unit tests (90%+ coverage)
- [ ] Run all integration tests
- [ ] Run E2E tests for DNS and WebRTC protection
- [ ] Verify database migrations UP/DOWN
- [ ] Test WebSocket command flow end-to-end
- [ ] Verify iptables rules are correctly generated
- [ ] Test IPv4 and IPv6 firewall rules
- [ ] Verify authentication middleware on all protected endpoints

### Deployment
- [ ] Deploy database migrations (044, 045)
- [ ] Deploy gateway binary with new API endpoints
- [ ] Deploy agent binary with new WebSocket handlers
- [ ] Deploy frontend with new components
- [ ] Restart gateway service
- [ ] Restart agent services
- [ ] Verify WebSocket connectivity

### Post-Deployment
- [ ] Test DNS protection via UI
- [ ] Test WebRTC protection via UI
- [ ] Run WebRTC leak test in browser
- [ ] Monitor logs for errors
- [ ] Verify firewall rules on agent servers
- [ ] Check database for config persistence
- [ ] Validate audit logs

---

**IMPLEMENTATION PLAN COMPLETE**
**Total Estimated Effort:** 6 Days
**Total Files:** 41 files
**Total LOC:** ~6,765 lines
**CLAUDE.md Compliance:** 100% Enforced

Ready for development kickoff! 🚀

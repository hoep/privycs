# Multi-Hop VPN mit Overlay Interfaces - Konzept

**Version:** 1.0.0
**Datum:** 2025-11-17
**Status:** Design Phase

---

## Executive Summary

Dieses Dokument beschreibt die Architektur und Implementierung eines Multi-Hop VPN Systems mit Overlay Interfaces. Das System ermöglicht es, Client-Traffic durch mehrere VPN-Provider zu routen, um maximale Privatsphäre und Anonymität zu gewährleisten.

### Kernfeatures

1. **Overlay Interfaces** - Verbindung mit mehreren externen VPN Services (NordVPN, Mullvad, ProtonVPN, etc.)
2. **Multi-Hop Routing** - Client-Traffic wird durch externe VPN-Provider geleitet
3. **Provider Rotation** - Automatischer Wechsel zwischen VPN-Endpunkten
4. **Country Selection** - Länderspezifische Auswahl des besten VPN-Endpunkts
5. **Config Import** - Import von .conf Dateien für alle Interface-Typen
6. **Latency-Based Selection** - Intelligente Auswahl basierend auf gemessener Latenz
7. **NAT Masquerading** - Server Interface IP wird im Internet nicht sichtbar

---

## Architektur Overview

### Komponenten-Diagramm

```
┌─────────────┐    ┌──────────────────┐    ┌─────────────────┐    ┌──────────┐
│ Client Peer │───▶│ Server Interface │───▶│Overlay Interface│───▶│ Internet │
│  (wg-mob1)  │    │   (wg-clients)   │    │  (wg-overlay)   │    │ Provider │
└─────────────┘    └──────────────────┘    └─────────────────┘    └──────────┘
                    10.8.0.0/24             10.9.0.0/24             Multiple
                    ListenPort: 51820       Multiple Peers:          Endpoints
                                            - NordVPN (DE, US, UK)
                                            - Mullvad (SE, NL, JP)
                                            - ProtonVPN (CH, IS)
```

### Traffic Flow

1. **Client → Server Interface**
   - Client Peer verbindet sich mit Server Interface (wg-clients)
   - WireGuard Tunnel etabliert (10.8.0.x)
   - Traffic wird empfangen

2. **Server Interface → Overlay Interface**
   - Server Interface routet Traffic zu Overlay Interface (wg-overlay)
   - IP Forwarding zwischen den Interfaces
   - NAT MASQUERADE auf Overlay Interface

3. **Overlay Interface → VPN Provider**
   - Overlay Interface hat multiple Peer-Konfigurationen (verschiedene Provider)
   - Aktiver Provider wird basierend auf Routing Policy ausgewählt
   - Traffic wird durch ausgewählten VPN Provider Endpoint geleitet
   - Server Interface IP wird maskiert

4. **Return Path**
   - Response-Traffic kommt vom VPN Provider zurück
   - Wird durch Overlay Interface → Server Interface → Client Peer geleitet
   - NAT und Connection Tracking sorgen für korrekte Zuordnung

---

## Datenmodell

### 1. Overlay Provider Config

Speichert die Konfiguration für jeden externen VPN Provider Endpoint.

```sql
CREATE TABLE overlay_providers (
    id UUID PRIMARY KEY,
    interface_id UUID REFERENCES wireguard_interfaces(id) ON DELETE CASCADE,

    -- Provider Information
    provider_name VARCHAR(100) NOT NULL, -- "NordVPN", "Mullvad", "ProtonVPN"
    country_code VARCHAR(2), -- ISO 3166-1 alpha-2: "DE", "US", "UK", "SE"
    city VARCHAR(100), -- "Berlin", "New York", "Stockholm"

    -- WireGuard Configuration
    endpoint VARCHAR(255) NOT NULL, -- "de123.nordvpn.com:51820"
    public_key VARCHAR(44) NOT NULL,
    preshared_key VARCHAR(44), -- Optional PSK for additional security
    allowed_ips TEXT DEFAULT '0.0.0.0/0, ::/0',
    persistent_keepalive INTEGER DEFAULT 25,

    -- Import Source
    config_source TEXT, -- Original .conf file content for reference

    -- Status
    is_active BOOLEAN DEFAULT FALSE,
    enabled BOOLEAN DEFAULT TRUE,

    -- Health Metrics
    latency_ms INTEGER, -- Measured latency in milliseconds
    last_health_check TIMESTAMP,
    health_status VARCHAR(50), -- "healthy", "degraded", "unreachable"

    -- Timestamps
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW(),

    -- Constraints
    CONSTRAINT unique_provider_endpoint UNIQUE(interface_id, endpoint),
    CONSTRAINT chk_country_code CHECK (country_code ~ '^[A-Z]{2}$')
);

CREATE INDEX idx_overlay_providers_interface ON overlay_providers(interface_id);
CREATE INDEX idx_overlay_providers_active ON overlay_providers(interface_id, is_active);
CREATE INDEX idx_overlay_providers_country ON overlay_providers(country_code);
CREATE INDEX idx_overlay_providers_health ON overlay_providers(health_status);
```

### 2. Overlay Routing Policy

Definiert die Routing-Strategie für ein Overlay Interface.

```sql
CREATE TABLE overlay_routing_policies (
    id UUID PRIMARY KEY,
    interface_id UUID UNIQUE REFERENCES wireguard_interfaces(id) ON DELETE CASCADE,

    -- Selection Strategy
    selection_strategy VARCHAR(50) NOT NULL DEFAULT 'manual',
    -- Options: "manual", "lowest_latency", "country_preference", "round_robin", "random"

    -- Country Preferences (for country_preference strategy)
    preferred_countries TEXT[], -- ["DE", "NL", "SE"] priority order
    exclude_countries TEXT[], -- ["US", "UK", "CN", "RU"] excluded countries

    -- Rotation Settings (for round_robin/random strategies)
    enable_rotation BOOLEAN DEFAULT FALSE,
    rotation_interval_minutes INTEGER DEFAULT 60,
    last_rotation TIMESTAMP,

    -- Fallback Configuration
    fallback_provider_id UUID REFERENCES overlay_providers(id) ON DELETE SET NULL,
    fallback_enabled BOOLEAN DEFAULT TRUE,

    -- Latency Thresholds (for lowest_latency strategy)
    max_acceptable_latency_ms INTEGER DEFAULT 300,
    latency_check_interval_minutes INTEGER DEFAULT 5,

    -- Timestamps
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW(),

    CONSTRAINT chk_rotation_interval CHECK (rotation_interval_minutes >= 1),
    CONSTRAINT chk_max_latency CHECK (max_acceptable_latency_ms > 0)
);

CREATE INDEX idx_overlay_routing_policy_interface ON overlay_routing_policies(interface_id);
```

### 3. Overlay Endpoint History

Tracking der Provider-Wechsel für Audit und Analytics.

```sql
CREATE TABLE overlay_endpoint_history (
    id UUID PRIMARY KEY,
    interface_id UUID REFERENCES wireguard_interfaces(id) ON DELETE CASCADE,
    provider_id UUID REFERENCES overlay_providers(id) ON DELETE SET NULL,

    -- Event Information
    event_type VARCHAR(50) NOT NULL, -- "activated", "deactivated", "health_check_failed", "rotated"
    trigger VARCHAR(50), -- "manual", "automatic", "health_check", "rotation_schedule"

    -- Provider Details (snapshot at time of event)
    provider_name VARCHAR(100),
    country_code VARCHAR(2),
    endpoint VARCHAR(255),
    latency_ms INTEGER,

    -- Timestamps
    activated_at TIMESTAMP,
    deactivated_at TIMESTAMP,
    created_at TIMESTAMP DEFAULT NOW(),

    -- Additional Context
    metadata JSONB
);

CREATE INDEX idx_overlay_endpoint_history_interface ON overlay_endpoint_history(interface_id);
CREATE INDEX idx_overlay_endpoint_history_provider ON overlay_endpoint_history(provider_id);
CREATE INDEX idx_overlay_endpoint_history_created ON overlay_endpoint_history(created_at DESC);
```

### 4. Interface Config Imports

Tracking aller importierten .conf Dateien.

```sql
CREATE TABLE interface_config_imports (
    id UUID PRIMARY KEY,
    interface_id UUID REFERENCES wireguard_interfaces(id) ON DELETE CASCADE,

    -- Import Configuration
    import_type VARCHAR(50) NOT NULL, -- "overlay_provider", "full_interface", "peer_only"
    config_content TEXT NOT NULL, -- Original .conf file content
    parsed_data JSONB, -- Structured parsed configuration

    -- Import Status
    import_status VARCHAR(50) NOT NULL DEFAULT 'pending', -- "pending", "success", "failed", "partial"
    error_message TEXT,
    warnings TEXT[],

    -- Overlay-Specific (for overlay_provider type)
    provider_name VARCHAR(100),
    country_code VARCHAR(2),
    created_provider_id UUID REFERENCES overlay_providers(id) ON DELETE SET NULL,

    -- Audit
    imported_by UUID REFERENCES users(id),
    created_at TIMESTAMP DEFAULT NOW(),

    CONSTRAINT chk_import_type CHECK (import_type IN ('overlay_provider', 'full_interface', 'peer_only'))
);

CREATE INDEX idx_interface_config_imports_interface ON interface_config_imports(interface_id);
CREATE INDEX idx_interface_config_imports_status ON interface_config_imports(import_status);
CREATE INDEX idx_interface_config_imports_created ON interface_config_imports(created_at DESC);
```

---

## Backend API Specification

### Overlay Provider Management

#### Import Provider Config
```http
POST /api/v1/overlay/providers/import
Authorization: Bearer {token}
Content-Type: application/json

{
    "interface_id": "uuid",
    "provider_name": "NordVPN",
    "country_code": "DE",
    "city": "Berlin",
    "config_file": "base64_encoded_conf_content",
    "enabled": true
}

Response 201:
{
    "provider_id": "uuid",
    "interface_id": "uuid",
    "provider_name": "NordVPN",
    "country_code": "DE",
    "endpoint": "de123.nordvpn.com:51820",
    "public_key": "...",
    "import_status": "success"
}

Response 400:
{
    "error": "invalid_config",
    "message": "Missing required field: PublicKey",
    "details": {...}
}
```

#### List Providers
```http
GET /api/v1/overlay/providers?interface_id={uuid}&country_code={code}
Authorization: Bearer {token}

Response 200:
{
    "providers": [
        {
            "id": "uuid",
            "provider_name": "NordVPN",
            "country_code": "DE",
            "endpoint": "de123.nordvpn.com:51820",
            "is_active": true,
            "latency_ms": 45,
            "health_status": "healthy",
            "last_health_check": "2025-11-17T10:30:00Z"
        }
    ],
    "total_count": 15,
    "active_provider": "uuid"
}
```

#### Activate Provider
```http
PUT /api/v1/overlay/providers/{id}/activate
Authorization: Bearer {token}

Response 200:
{
    "provider_id": "uuid",
    "interface_id": "uuid",
    "status": "activated",
    "previous_provider_id": "uuid",
    "activation_time": "2025-11-17T10:35:00Z"
}
```

#### Health Check Provider
```http
POST /api/v1/overlay/providers/{id}/health-check
Authorization: Bearer {token}

Response 200:
{
    "provider_id": "uuid",
    "latency_ms": 47,
    "health_status": "healthy",
    "checked_at": "2025-11-17T10:36:00Z"
}
```

#### Delete Provider
```http
DELETE /api/v1/overlay/providers/{id}
Authorization: Bearer {token}

Response 204: No Content

Response 409:
{
    "error": "provider_active",
    "message": "Cannot delete active provider. Activate another provider first."
}
```

### Routing Policy Management

#### Set Routing Policy
```http
POST /api/v1/overlay/routing-policy
Authorization: Bearer {token}
Content-Type: application/json

{
    "interface_id": "uuid",
    "selection_strategy": "country_preference",
    "preferred_countries": ["DE", "NL", "SE"],
    "exclude_countries": ["US", "UK"],
    "enable_rotation": true,
    "rotation_interval_minutes": 60,
    "fallback_enabled": true,
    "max_acceptable_latency_ms": 200
}

Response 201:
{
    "policy_id": "uuid",
    "interface_id": "uuid",
    "selection_strategy": "country_preference",
    "preferred_countries": ["DE", "NL", "SE"],
    "created_at": "2025-11-17T10:40:00Z"
}
```

#### Get Routing Policy
```http
GET /api/v1/overlay/routing-policy/{interface_id}
Authorization: Bearer {token}

Response 200:
{
    "policy_id": "uuid",
    "interface_id": "uuid",
    "selection_strategy": "country_preference",
    "preferred_countries": ["DE", "NL", "SE"],
    "exclude_countries": ["US", "UK"],
    "enable_rotation": true,
    "rotation_interval_minutes": 60,
    "last_rotation": "2025-11-17T09:40:00Z",
    "next_rotation": "2025-11-17T10:40:00Z"
}
```

#### Select Best Endpoint
```http
POST /api/v1/overlay/select-best-endpoint
Authorization: Bearer {token}
Content-Type: application/json

{
    "interface_id": "uuid",
    "force_selection": true
}

Response 200:
{
    "selected_provider_id": "uuid",
    "provider_name": "NordVPN",
    "country_code": "DE",
    "endpoint": "de123.nordvpn.com:51820",
    "latency_ms": 45,
    "selection_reason": "Lowest latency among preferred countries",
    "selected_at": "2025-11-17T10:42:00Z"
}
```

### Generic Config Import

#### Import Interface Config
```http
POST /api/v1/interfaces/import-conf
Authorization: Bearer {token}
Content-Type: application/json

{
    "interface_id": "uuid", // optional - create new if not provided
    "import_type": "overlay_provider", // or "full_interface", "peer_only"
    "config_file": "base64_encoded_conf_content",

    // For overlay_provider type:
    "provider_name": "NordVPN",
    "country_code": "DE",
    "city": "Berlin"
}

Response 201:
{
    "import_id": "uuid",
    "interface_id": "uuid",
    "import_type": "overlay_provider",
    "import_status": "success",
    "created_provider_id": "uuid",
    "warnings": [
        "PostUp commands were ignored for overlay provider import"
    ]
}
```

### Endpoint History

#### Get Endpoint History
```http
GET /api/v1/overlay/endpoint-history/{interface_id}?limit=50&offset=0
Authorization: Bearer {token}

Response 200:
{
    "history": [
        {
            "id": "uuid",
            "provider_name": "NordVPN",
            "country_code": "DE",
            "endpoint": "de123.nordvpn.com:51820",
            "event_type": "activated",
            "trigger": "automatic",
            "latency_ms": 45,
            "activated_at": "2025-11-17T10:42:00Z",
            "deactivated_at": null
        }
    ],
    "total_count": 150,
    "current_page": 1
}
```

---

## Agent WebSocket Commands

### overlay_configure

Konfiguriert ein Overlay Interface mit mehreren Provider Peers.

```json
{
    "command": "overlay_configure",
    "command_id": "uuid",
    "interface_name": "wg-overlay",
    "interface_config": {
        "private_key": "...",
        "address": ["10.9.0.1/24"],
        "listen_port": 0,
        "mtu": 1420
    },
    "providers": [
        {
            "provider_id": "uuid-1",
            "provider_name": "NordVPN",
            "endpoint": "de123.nordvpn.com:51820",
            "public_key": "...",
            "preshared_key": null,
            "allowed_ips": ["0.0.0.0/0", "::/0"],
            "persistent_keepalive": 25
        },
        {
            "provider_id": "uuid-2",
            "provider_name": "Mullvad",
            "endpoint": "se-sto-wg-001.mullvad.net:51820",
            "public_key": "...",
            "preshared_key": null,
            "allowed_ips": ["0.0.0.0/0", "::/0"],
            "persistent_keepalive": 25
        }
    ],
    "active_provider_id": "uuid-1"
}

Agent Response:
{
    "command_id": "uuid",
    "status": "acknowledged"
}

Agent Completion:
{
    "command_id": "uuid",
    "status": "success",
    "interface_name": "wg-overlay",
    "active_provider": "NordVPN",
    "execution_time_ms": 1234
}
```

### overlay_switch_endpoint

Wechselt zu einem anderen Provider Endpoint.

```json
{
    "command": "overlay_switch_endpoint",
    "command_id": "uuid",
    "interface_name": "wg-overlay",
    "provider_id": "uuid-2",
    "provider_name": "Mullvad",
    "endpoint": "se-sto-wg-001.mullvad.net:51820",
    "public_key": "...",
    "preshared_key": null,
    "allowed_ips": ["0.0.0.0/0", "::/0"],
    "persistent_keepalive": 25
}

Agent Response:
{
    "command_id": "uuid",
    "status": "success",
    "previous_provider": "NordVPN",
    "new_provider": "Mullvad",
    "switch_time_ms": 567
}
```

### multi_hop_setup

Richtet Multi-Hop Routing zwischen Server Interface und Overlay Interface ein.

```json
{
    "command": "multi_hop_setup",
    "command_id": "uuid",
    "server_interface": "wg-clients",
    "overlay_interface": "wg-overlay",
    "enable_nat": true,
    "routing_config": {
        "server_network": "10.8.0.0/24",
        "overlay_network": "10.9.0.0/24",
        "overlay_gateway": "10.9.0.1"
    }
}

Agent Response:
{
    "command_id": "uuid",
    "status": "success",
    "nat_rules_applied": 1,
    "forward_rules_applied": 2,
    "routing_rules_applied": 2,
    "execution_time_ms": 456
}
```

### interface_import_conf

Importiert und wendet eine .conf Datei an.

```json
{
    "command": "interface_import_conf",
    "command_id": "uuid",
    "interface_name": "wg-overlay",
    "config_content": "[Interface]\nPrivateKey=...\n[Peer]\n...",
    "import_type": "overlay_provider"
}

Agent Response:
{
    "command_id": "uuid",
    "status": "success",
    "parsed_peers": 1,
    "warnings": []
}
```

---

## NAT & Routing Configuration

### iptables Rules (Agent-side)

#### Overlay Interface (wg-overlay)
```bash
# MASQUERADE traffic going out to VPN provider
# This hides the Server Interface IP from the VPN provider
iptables -t nat -A POSTROUTING -o wg-overlay -j MASQUERADE

# IPv6 support
ip6tables -t nat -A POSTROUTING -o wg-overlay -j MASQUERADE
```

#### Server Interface (wg-clients) Forwarding
```bash
# Forward traffic from clients to overlay
iptables -A FORWARD -i wg-clients -o wg-overlay -j ACCEPT

# Allow return traffic (stateful)
iptables -A FORWARD -i wg-overlay -o wg-clients -m state --state RELATED,ESTABLISHED -j ACCEPT

# IPv6 support
ip6tables -A FORWARD -i wg-clients -o wg-overlay -j ACCEPT
ip6tables -A FORWARD -i wg-overlay -o wg-clients -m state --state RELATED,ESTABLISHED -j ACCEPT
```

### Policy-Based Routing

#### Routing Tables
```bash
# Create dedicated routing table for overlay traffic
# Table 100 = overlay_routing
echo "100 overlay_routing" >> /etc/iproute2/rt_tables

# Add default route through overlay interface
ip route add default dev wg-overlay table overlay_routing

# IPv6
ip -6 route add default dev wg-overlay table overlay_routing
```

#### Routing Rules
```bash
# Route all traffic from Server Interface network through overlay
ip rule add from 10.8.0.0/24 table overlay_routing priority 100

# IPv6
ip -6 rule add from fd00:8::/64 table overlay_routing priority 100
```

### IP Forwarding
```bash
# Enable IP forwarding
sysctl -w net.ipv4.ip_forward=1
sysctl -w net.ipv6.conf.all.forwarding=1

# Make persistent
echo "net.ipv4.ip_forward=1" >> /etc/sysctl.conf
echo "net.ipv6.conf.all.forwarding=1" >> /etc/sysctl.conf
```

---

## Config File Parser

### WireGuard .conf Format

Standard WireGuard .conf Datei von VPN Providern:

```ini
[Interface]
PrivateKey = yAnz5TF+lXXJte14tji3zlMNq+hd2rYUIgJBgB3fBmk=
Address = 10.9.0.2/32, fd00:9::2/128
DNS = 103.86.96.100, 103.86.99.100

[Peer]
PublicKey = djEe7KJwSBopvNnQNKJ8mR7c4lFCaVUTz7v9pXmfVGo=
Endpoint = de123.nordvpn.com:51820
AllowedIPs = 0.0.0.0/0, ::/0
PersistentKeepalive = 25
```

### Parser Implementation

```go
// /internal/vpn-service/infrastructure/config/conf_parser.go

package config

import (
    "bufio"
    "fmt"
    "regexp"
    "strings"
)

type WireGuardConfigParser struct{}

type ParsedConfig struct {
    InterfaceSection *InterfaceConfig
    Peers            []PeerConfig
}

type InterfaceConfig struct {
    PrivateKey  string
    Address     []string
    DNS         []string
    MTU         int
    ListenPort  int
    PostUp      []string
    PostDown    []string
}

type PeerConfig struct {
    PublicKey           string
    PresharedKey        string
    Endpoint            string
    AllowedIPs          []string
    PersistentKeepalive int
}

func NewWireGuardConfigParser() *WireGuardConfigParser {
    return &WireGuardConfigParser{}
}

func (p *WireGuardConfigParser) Parse(configContent string) (*ParsedConfig, error) {
    result := &ParsedConfig{
        Peers: []PeerConfig{},
    }

    var currentSection string
    var currentPeer *PeerConfig

    scanner := bufio.NewScanner(strings.NewReader(configContent))

    for scanner.Scan() {
        line := strings.TrimSpace(scanner.Text())

        // Skip empty lines and comments
        if line == "" || strings.HasPrefix(line, "#") {
            continue
        }

        // Section headers
        if line == "[Interface]" {
            currentSection = "interface"
            result.InterfaceSection = &InterfaceConfig{}
            continue
        }
        if line == "[Peer]" {
            currentSection = "peer"
            if currentPeer != nil {
                result.Peers = append(result.Peers, *currentPeer)
            }
            currentPeer = &PeerConfig{}
            continue
        }

        // Parse key-value pairs
        parts := strings.SplitN(line, "=", 2)
        if len(parts) != 2 {
            continue
        }

        key := strings.TrimSpace(parts[0])
        value := strings.TrimSpace(parts[1])

        if currentSection == "interface" {
            p.parseInterfaceField(result.InterfaceSection, key, value)
        } else if currentSection == "peer" {
            p.parsePeerField(currentPeer, key, value)
        }
    }

    // Add last peer
    if currentPeer != nil && currentPeer.PublicKey != "" {
        result.Peers = append(result.Peers, *currentPeer)
    }

    // Validate required fields
    if err := p.validate(result); err != nil {
        return nil, err
    }

    return result, scanner.Err()
}

func (p *WireGuardConfigParser) parseInterfaceField(iface *InterfaceConfig, key, value string) {
    switch key {
    case "PrivateKey":
        iface.PrivateKey = value
    case "Address":
        iface.Address = p.splitCommaList(value)
    case "DNS":
        iface.DNS = p.splitCommaList(value)
    case "MTU":
        fmt.Sscanf(value, "%d", &iface.MTU)
    case "ListenPort":
        fmt.Sscanf(value, "%d", &iface.ListenPort)
    case "PostUp":
        iface.PostUp = append(iface.PostUp, value)
    case "PostDown":
        iface.PostDown = append(iface.PostDown, value)
    }
}

func (p *WireGuardConfigParser) parsePeerField(peer *PeerConfig, key, value string) {
    switch key {
    case "PublicKey":
        peer.PublicKey = value
    case "PresharedKey":
        peer.PresharedKey = value
    case "Endpoint":
        peer.Endpoint = value
    case "AllowedIPs":
        peer.AllowedIPs = p.splitCommaList(value)
    case "PersistentKeepalive":
        fmt.Sscanf(value, "%d", &peer.PersistentKeepalive)
    }
}

func (p *WireGuardConfigParser) splitCommaList(value string) []string {
    result := []string{}
    parts := strings.Split(value, ",")
    for _, part := range parts {
        trimmed := strings.TrimSpace(part)
        if trimmed != "" {
            result = append(result, trimmed)
        }
    }
    return result
}

func (p *WireGuardConfigParser) validate(config *ParsedConfig) error {
    if config.InterfaceSection == nil {
        return fmt.Errorf("missing [Interface] section")
    }

    // For overlay provider import, PrivateKey is optional (will be generated)
    // But for full interface import, it's required

    if len(config.Peers) == 0 {
        return fmt.Errorf("at least one [Peer] section is required")
    }

    for i, peer := range config.Peers {
        if peer.PublicKey == "" {
            return fmt.Errorf("peer %d: missing PublicKey", i)
        }
        if peer.Endpoint == "" {
            return fmt.Errorf("peer %d: missing Endpoint", i)
        }
    }

    return nil
}

// ValidateWireGuardKey validates a WireGuard base64 key (44 characters)
func ValidateWireGuardKey(key string) error {
    if len(key) != 44 {
        return fmt.Errorf("invalid key length: expected 44, got %d", len(key))
    }

    matched, _ := regexp.MatchString("^[A-Za-z0-9+/]{42}[AEIMQUYcgkosw048]==$", key)
    if !matched {
        return fmt.Errorf("invalid base64 key format")
    }

    return nil
}
```

---

## Provider Selection Algorithms

### 1. Manual Selection
```go
// User explicitly selects which provider to use
// No automatic switching
func (s *OverlaySelector) ManualSelection(providerID string) (*Provider, error) {
    return s.repository.GetProviderByID(providerID)
}
```

### 2. Lowest Latency
```go
// Select provider with lowest measured latency
func (s *OverlaySelector) LowestLatency(interfaceID string) (*Provider, error) {
    providers, err := s.repository.GetHealthyProviders(interfaceID)
    if err != nil {
        return nil, err
    }

    var bestProvider *Provider
    minLatency := int(^uint(0) >> 1) // Max int

    for _, provider := range providers {
        if provider.LatencyMs < minLatency {
            minLatency = provider.LatencyMs
            bestProvider = provider
        }
    }

    return bestProvider, nil
}
```

### 3. Country Preference
```go
// Select best provider from preferred countries
func (s *OverlaySelector) CountryPreference(interfaceID string, policy *RoutingPolicy) (*Provider, error) {
    providers, err := s.repository.GetHealthyProviders(interfaceID)
    if err != nil {
        return nil, err
    }

    // Filter excluded countries
    providers = s.filterExcludedCountries(providers, policy.ExcludeCountries)

    // Try preferred countries in order
    for _, countryCode := range policy.PreferredCountries {
        candidates := s.filterByCountry(providers, countryCode)
        if len(candidates) > 0 {
            // Return lowest latency from this country
            return s.selectLowestLatencyFrom(candidates), nil
        }
    }

    // Fallback: lowest latency from any remaining country
    return s.selectLowestLatencyFrom(providers), nil
}
```

### 4. Round Robin
```go
// Rotate through all healthy providers sequentially
func (s *OverlaySelector) RoundRobin(interfaceID string, lastProviderID string) (*Provider, error) {
    providers, err := s.repository.GetHealthyProviders(interfaceID)
    if err != nil {
        return nil, err
    }

    // Sort by ID for consistent ordering
    sort.Slice(providers, func(i, j int) bool {
        return providers[i].ID < providers[j].ID
    })

    // Find index of last used provider
    lastIndex := -1
    for i, p := range providers {
        if p.ID == lastProviderID {
            lastIndex = i
            break
        }
    }

    // Select next provider (wrap around)
    nextIndex := (lastIndex + 1) % len(providers)
    return providers[nextIndex], nil
}
```

### 5. Random
```go
// Select random healthy provider
func (s *OverlaySelector) Random(interfaceID string) (*Provider, error) {
    providers, err := s.repository.GetHealthyProviders(interfaceID)
    if err != nil {
        return nil, err
    }

    if len(providers) == 0 {
        return nil, fmt.Errorf("no healthy providers available")
    }

    randomIndex := rand.Intn(len(providers))
    return providers[randomIndex], nil
}
```

---

## Security Considerations

### 1. WebSocket Authentication
- Alle WebSocket Commands erfordern Agent Authentication
- Command IDs werden validiert gegen Replay Attacks
- Timeout für Command Execution (siehe Enterprise C&C)

### 2. Config Import Validation
- .conf Dateien werden vollständig geparst und validiert
- Gefährliche PostUp/PostDown Commands werden gefiltert
- Nur WireGuard-spezifische Befehle sind erlaubt

### 3. NAT Security
- MASQUERADE verhindert IP Leakage
- Connection Tracking limitiert DDoS-Risiken
- iptables Rules werden atomar angewendet

### 4. Provider Isolation
- Jeder Provider läuft in separatem WireGuard Peer
- Nur ein Provider ist gleichzeitig aktiv
- Wechsel erfolgt unterbrechungsfrei

### 5. Audit Logging
- Alle Provider-Wechsel werden geloggt
- Import-Aktionen werden mit User-ID verknüpft
- Endpoint History für Compliance

---

## Performance Optimizations

### 1. Health Check Batching
```go
// Check multiple providers in parallel
func (h *HealthChecker) CheckAll(providers []Provider) map[string]HealthResult {
    results := make(map[string]HealthResult)
    var mu sync.Mutex
    var wg sync.WaitGroup

    for _, provider := range providers {
        wg.Add(1)
        go func(p Provider) {
            defer wg.Done()
            result := h.checkOne(p)
            mu.Lock()
            results[p.ID] = result
            mu.Unlock()
        }(provider)
    }

    wg.Wait()
    return results
}
```

### 2. Latency Measurement Caching
- Latency wird nur alle 5 Minuten gemessen
- Cached Results für schnelle Provider Selection
- Background Jobs für Non-Blocking Health Checks

### 3. Config Import Parsing
- Streaming Parser für große .conf Dateien
- Frühe Validierung ohne vollständiges Parsen
- Caching von geparsten Konfigurationen

### 4. Endpoint Switching
- Atomic WireGuard Peer Updates
- Zero-Downtime Switching
- Graceful Failover bei Health Check Failures

---

## Monitoring & Observability

### Metrics

```go
// Prometheus Metrics
overlay_active_providers_total gauge
overlay_provider_latency_ms histogram
overlay_provider_health_status gauge
overlay_endpoint_switches_total counter
overlay_config_imports_total counter
overlay_selection_duration_ms histogram
```

### Logs

```go
// Structured Logging Events
logger.Info("Overlay provider activated",
    "interface_id", interfaceID,
    "provider_name", providerName,
    "country_code", countryCode,
    "latency_ms", latency,
    "selection_strategy", strategy)

logger.Warn("Provider health check failed",
    "provider_id", providerID,
    "endpoint", endpoint,
    "error", err)

logger.Info("Config imported successfully",
    "import_id", importID,
    "interface_id", interfaceID,
    "provider_count", providerCount)
```

### Alerts

- Provider Health degraded for > 5 minutes
- No healthy providers available for interface
- Rotation schedule failed to execute
- Config import failed (parse error)

---

## Testing Strategy

### Unit Tests
- Config Parser (90%+ coverage)
- Selection Algorithms (all strategies)
- Validation Logic (all edge cases)
- NAT Rule Generation

### Integration Tests
- Database CRUD Operations
- WebSocket Command Flow
- API Endpoint Authentication
- Policy-Based Routing

### E2E Tests
- Import .conf → Configure Overlay → Activate Provider
- Multi-Hop Setup with Real Traffic
- Provider Rotation Schedule
- Failover Scenarios

---

## Deployment Considerations

### Prerequisites
- WireGuard kernel module installed
- iptables/nftables available
- IP forwarding enabled
- Multiple network interfaces

### Configuration
```json
{
    "overlay": {
        "health_check_interval_minutes": 5,
        "rotation_check_interval_minutes": 1,
        "max_providers_per_interface": 50,
        "default_selection_strategy": "lowest_latency",
        "enable_auto_rotation": false
    }
}
```

### Database Migrations
- Run migrations in order: 045, 046, 047, 048
- Indexes created automatically
- Foreign keys enforced

### Agent Updates
- New WebSocket command handlers required
- iptables rule management enhanced
- Policy-based routing support added

---

## Future Enhancements

### Phase 2
- [ ] Multi-Provider Load Balancing (split traffic across providers)
- [ ] Geo-IP based automatic country selection
- [ ] Provider performance analytics dashboard
- [ ] Custom DNS per provider
- [ ] Split tunneling integration

### Phase 3
- [ ] Provider cost tracking
- [ ] Bandwidth usage per provider
- [ ] Auto-failover on connection drops
- [ ] Provider API integration (automatic endpoint discovery)
- [ ] Traffic shaping per provider

---

## References

- WireGuard Protocol: https://www.wireguard.com/protocol/
- iptables NAT: https://www.netfilter.org/documentation/
- Policy-Based Routing: https://www.kernel.org/doc/html/latest/networking/policy-routing.html
- VPN Provider APIs: NordVPN, Mullvad, ProtonVPN documentation

---

**Document Version:** 1.0.0
**Last Updated:** 2025-11-17
**Author:** Claude (AI Assistant)
**Review Status:** Ready for Implementation

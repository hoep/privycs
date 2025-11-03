# InterfaceConfigGenerator Integration Guide

## Overview

The `InterfaceConfigGenerator` provides Role+Mode aware WireGuard configuration generation with automatic PostUp/PostDown command creation based on the two-dimensional interface model:

- **InterfaceRole**: `server`, `routing`, `overlay`
- **InterfaceMode**: `server`, `client`, `hybrid`

This creates **9 possible combinations**, each with specific NAT and forwarding behavior.

## Architecture

### Domain Layer (`internal/vpn-service/domain/entities`)
- `VPNInterface`: Core domain entity with Role, Mode, Config, NATConfig
- Validation functions for Role, Mode, and Role×Mode combinations

### Infrastructure Layer (`internal/vpn-service/infrastructure/config`)
- `InterfaceConfigGenerator`: Generates WireGuard configs with Role+Mode awareness
- `DefaultExternalInterfaceDetector`: Auto-detects external network interface
- `WireGuardConfig`: Complete config structure (Interface + Peers)

## NAT Behavior by Role

### Server Role (Always NAT)
- **Purpose**: Traditional VPN server providing internet access
- **NAT**: Enabled for ALL modes (server/client/hybrid)
- **Use Cases**:
  - server+server: Standard VPN server
  - server+client: VPN client with exit capabilities
  - server+hybrid: Cascaded VPN with internet routing

### Routing Role (Never NAT)
- **Purpose**: Site-to-site VPN preserving source IPs
- **NAT**: Disabled for ALL modes
- **Use Cases**:
  - routing+server: Site hub (preserves original IPs)
  - routing+client: Site spoke (preserves original IPs)
  - routing+hybrid: Site mesh node

### Overlay Role (Selective NAT)
- **Purpose**: Multi-hop VPN chains
- **NAT**: Only for client mode (exit nodes)
- **Use Cases**:
  - overlay+server: Chain entry (no NAT)
  - overlay+client: Chain exit (with NAT for internet)
  - overlay+hybrid: Chain bridge (no NAT, pure forwarding)

## Current Implementation Status

### ✅ Completed
- `interface_config_generator.go`: Complete generator with all 9 combinations
- `external_interface_detector.go`: External interface detection
- `interface_config_generator_test.go`: Comprehensive tests (100% Role×Mode coverage)
- `external_interface_detector_test.go`: Interface detection tests
- All tests passing with proper nil safety

### ⏳ Pending Integration Points

#### 1. Gateway API (`cmd/gateway/interfaces_api.go`)
**Current Implementation** (Line 617):
```go
func (g *Gateway) buildWireGuardConfig(req InterfaceCreateRequest) string {
    var config strings.Builder
    config.WriteString("[Interface]\n")
    // ... hardcoded config generation
    if req.PostUp != "" {
        config.WriteString(fmt.Sprintf("PostUp = %s\n", req.PostUp))
    }
    if req.PostDown != "" {
        config.WriteString(fmt.Sprintf("PostDown = %s\n", req.PostDown))
    }
}
```

**Issue**:
- No Role+Mode awareness
- PostUp/PostDown are static strings from API request
- Missing automatic NAT rule generation based on Role×Mode

**Solution**: Replace with InterfaceConfigGenerator

#### 2. Agent Configuration Types (`cmd/gateway/agent_config_types.go`)
**Current Types** (Lines 143-152):
```go
type AgentWireGuardInterfaceSection struct {
    Address    []string `json:"address"`
    ListenPort int      `json:"listen_port"`
    PrivateKey string   `json:"private_key"`
    MTU        int      `json:"mtu,omitempty"`
    Table      string   `json:"table,omitempty"`
    PostUp     string   `json:"post_up,omitempty"`      // Single string
    PostDown   string   `json:"post_down,omitempty"`    // Single string
}
```

**Issue**:
- PostUp/PostDown are single strings
- Missing Role and Mode fields
- No NAT configuration

**Solution**: Extend types to include Role, Mode, NATConfig

#### 3. WebSocket Sync (`cmd/gateway/websocket_wireguard_sync.go`)
**Current** (Line 99):
```go
payload.MTU, payload.PreUp, payload.PostUp, payload.PreDown, payload.PostDown,
```

**Issue**: Still passing static PostUp/PostDown strings

**Solution**: Generate dynamically based on Role+Mode

## Integration Strategy

### Phase 1: Extend API Types (Non-Breaking)

Add Role and Mode fields to existing types:

```go
// cmd/gateway/agent_config_types.go
type AgentWireGuardInterfaceSection struct {
    Address    []string `json:"address"`
    ListenPort int      `json:"listen_port"`
    PrivateKey string   `json:"private_key"`
    MTU        int      `json:"mtu,omitempty"`
    Table      string   `json:"table,omitempty"`

    // NEW: Role+Mode fields
    Role       string   `json:"role,omitempty"`         // "server", "routing", "overlay"
    Mode       string   `json:"mode,omitempty"`         // "server", "client", "hybrid"

    // Keep for backward compatibility
    PostUp     string   `json:"post_up,omitempty"`
    PostDown   string   `json:"post_down,omitempty"`

    // NEW: NAT configuration
    NATConfig  *NATConfigSection `json:"nat_config,omitempty"`
}

type NATConfigSection struct {
    ExternalInterface string `json:"external_interface,omitempty"`
    EnableIPv4NAT     bool   `json:"enable_ipv4_nat,omitempty"`
    EnableIPv6NAT     bool   `json:"enable_ipv6_nat,omitempty"`
}
```

### Phase 2: Create Adapter Functions

Create adapters to convert between API types and domain entities:

```go
// internal/vpn-service/infrastructure/adapters/interface_adapter.go
package adapters

import (
    "github.com/hoep/privycs/internal/vpn-service/domain/entities"
    gateway "github.com/hoep/privycs/cmd/gateway"
)

// ToVPNInterface converts API request to domain entity
func ToVPNInterface(req gateway.InterfaceCreateRequest) (*entities.VPNInterface, error) {
    iface := &entities.VPNInterface{
        Name: req.Name,
        Role: entities.InterfaceRole(req.Role),
        Mode: entities.InterfaceMode(req.Mode),
        Config: entities.InterfaceConfig{
            PrivateKey: req.PrivateKey,
            Address:    req.Address,
            ListenPort: req.ListenPort,
            DNS:        req.DNS,
            MTU:        req.MTU,
            Table:      req.Table,
        },
    }

    // Convert NAT config if provided
    if req.NATConfig != nil {
        iface.NATConfig = &entities.NATConfig{
            ExternalInterface: req.NATConfig.ExternalInterface,
            EnableIPv4NAT:     req.NATConfig.EnableIPv4NAT,
            EnableIPv6NAT:     req.NATConfig.EnableIPv6NAT,
        }
    }

    return iface, nil
}
```

### Phase 3: Integrate Generator into buildWireGuardConfig

Replace hardcoded config generation:

```go
// cmd/gateway/interfaces_api.go
func (g *Gateway) buildWireGuardConfig(req InterfaceCreateRequest) (string, error) {
    // Convert API request to domain entity
    vpnInterface, err := adapters.ToVPNInterface(req)
    if err != nil {
        return "", fmt.Errorf("failed to convert interface: %w", err)
    }

    // Create config generator
    detector := config.NewDefaultExternalInterfaceDetector()
    generator := config.NewInterfaceConfigGenerator(detector)

    // Generate Role+Mode aware configuration
    wgConfig, err := generator.GenerateInterfaceConfig(vpnInterface)
    if err != nil {
        return "", fmt.Errorf("failed to generate config: %w", err)
    }

    // Add peers from request
    for _, peer := range req.Peers {
        wgConfig.Peers = append(wgConfig.Peers, config.WireGuardPeer{
            PublicKey:           peer.PublicKey,
            PresharedKey:        peer.PresharedKey,
            AllowedIPs:          peer.AllowedIPs,
            Endpoint:            peer.Endpoint,
            PersistentKeepalive: fmt.Sprintf("%d", *peer.PersistentKeepalive),
        })
    }

    // Generate final config string
    return generator.GenerateWireGuardConfig(wgConfig), nil
}
```

### Phase 4: Update Frontend

Add Role and Mode fields to interface creation forms:

```typescript
// frontend/src/types/interface.ts
export interface InterfaceCreateRequest {
    name: string;
    role: 'server' | 'routing' | 'overlay';     // NEW
    mode: 'server' | 'client' | 'hybrid';       // NEW
    privateKey: string;
    address: string[];
    listenPort: number;
    dns?: string[];
    mtu?: number;
    table?: string;
    natConfig?: NATConfig;                      // NEW
    peers: PeerConfig[];
}

export interface NATConfig {
    externalInterface?: string;
    enableIPv4NAT?: boolean;
    enableIPv6NAT?: boolean;
}
```

## Testing Strategy

### Unit Tests
```bash
# Test config generator
go test -v ./internal/vpn-service/infrastructure/config/ -run "TestGeneratePostUp|TestGeneratePostDown"

# Test all 9 Role×Mode combinations
go test -v ./internal/vpn-service/infrastructure/config/ -run "TestGeneratePostUp_ServerRole"
go test -v ./internal/vpn-service/infrastructure/config/ -run "TestGeneratePostUp_RoutingRole"
go test -v ./internal/vpn-service/infrastructure/config/ -run "TestGeneratePostUp_OverlayRole"
```

### Integration Tests
```bash
# Test external interface detection
go test -v ./internal/vpn-service/infrastructure/config/ -run "TestDetectExternalInterface"

# Test complete config generation
go test -v ./internal/vpn-service/infrastructure/config/ -run "TestGenerateInterfaceConfig"
```

### Coverage
```bash
go test -v -coverprofile=coverage.out ./internal/vpn-service/infrastructure/config/
go tool cover -html=coverage.out
```

## Migration Path

### Backward Compatibility
1. Keep existing `PostUp`/`PostDown` string fields
2. If Role/Mode are provided, generate commands dynamically
3. If Role/Mode are NOT provided, use legacy string fields
4. Add migration warnings in logs

### Example Migration Logic
```go
func (g *Gateway) buildWireGuardConfig(req InterfaceCreateRequest) (string, error) {
    // Check if new Role+Mode fields are provided
    if req.Role != "" && req.Mode != "" {
        // NEW: Use Role+Mode aware generation
        return g.buildWireGuardConfigWithRoleMode(req)
    } else {
        // LEGACY: Use existing string-based approach
        log.Warn("Using legacy config generation. Consider migrating to Role+Mode model.")
        return g.buildWireGuardConfigLegacy(req), nil
    }
}
```

## Benefits

### Automatic NAT Configuration
- No manual iptables rule writing
- Correct MASQUERADE setup based on Role
- Automatic external interface detection

### Consistency
- All 9 Role×Mode combinations properly tested
- Standardized PostUp/PostDown commands
- No configuration drift

### Maintainability
- Single source of truth for config generation
- Easy to update NAT logic
- Comprehensive test coverage

### Security
- Proper forwarding rules
- Role-appropriate NAT behavior
- Validated Role×Mode combinations

## Examples

### Server Role (Always NAT)
```bash
# Input
Role: "server"
Mode: "server"
Address: ["10.8.0.1/24"]

# Generated PostUp
sysctl -w net.ipv4.ip_forward=1
sysctl -w net.ipv6.conf.all.forwarding=1
iptables -t nat -A POSTROUTING -s 10.8.0.0/24 -o eth0 -j MASQUERADE
iptables -A FORWARD -i wg0 -j ACCEPT
iptables -A FORWARD -o wg0 -j ACCEPT
```

### Routing Role (No NAT)
```bash
# Input
Role: "routing"
Mode: "server"
Address: ["10.8.0.1/24"]

# Generated PostUp
sysctl -w net.ipv4.ip_forward=1
sysctl -w net.ipv6.conf.all.forwarding=1
iptables -A FORWARD -i wg0 -j ACCEPT
iptables -A FORWARD -o wg0 -j ACCEPT
# NOTE: No MASQUERADE - preserves source IPs
```

### Overlay Role (Selective NAT)
```bash
# Input (Entry Node)
Role: "overlay"
Mode: "server"
Address: ["10.8.0.1/24"]

# Generated PostUp
sysctl -w net.ipv4.ip_forward=1
sysctl -w net.ipv6.conf.all.forwarding=1
iptables -A FORWARD -i wg0 -j ACCEPT
iptables -A FORWARD -o wg0 -j ACCEPT
# NOTE: No MASQUERADE - overlay entry just forwards

# Input (Exit Node)
Role: "overlay"
Mode: "client"
Address: ["10.8.0.2/24"]
NATConfig: {EnableIPv4NAT: true}

# Generated PostUp
sysctl -w net.ipv4.ip_forward=1
sysctl -w net.ipv6.conf.all.forwarding=1
iptables -A FORWARD -i wg0 -j ACCEPT
iptables -A FORWARD -o wg0 -j ACCEPT
iptables -t nat -A POSTROUTING -s 10.8.0.0/24 -o eth0 -j MASQUERADE
# NOTE: MASQUERADE enabled - exit node provides internet
```

## Next Steps

1. **Immediate**: Review and approve integration strategy
2. **Short-term**: Implement adapter layer and API type extensions
3. **Medium-term**: Update gateway buildWireGuardConfig function
4. **Long-term**: Migrate all existing interfaces to Role+Mode model

## Questions?

- Role×Mode validation: See `internal/vpn-service/domain/entities/interface.go`
- NAT logic: See `internal/vpn-service/infrastructure/config/interface_config_generator.go`
- Tests: See `internal/vpn-service/infrastructure/config/interface_config_generator_test.go`

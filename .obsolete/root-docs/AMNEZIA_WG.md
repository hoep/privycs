# AmneziaWG Traffic Obfuscation - Implementation Plan

**Document Version:** 1.0.0
**Date:** 2025-11-27
**Status:** APPROVED FOR IMPLEMENTATION
**Priority:** MEDIUM (Advanced Security Feature)
**Estimated Duration:** 11-13 Days

---

## TABLE OF CONTENTS

1. [Overview](#1-overview)
2. [Technical Background](#2-technical-background)
3. [Architecture Design](#3-architecture-design)
4. [Database Schema](#4-database-schema)
5. [Domain Model](#5-domain-model)
6. [Agent Implementation](#6-agent-implementation)
7. [Gateway API](#7-gateway-api)
8. [WebSocket Protocol](#8-websocket-protocol)
9. [Frontend Implementation](#9-frontend-implementation)
10. [VPN Metrics Integration](#10-vpn-metrics-integration)
11. [Testing Strategy](#11-testing-strategy)
12. [Deployment Guide](#12-deployment-guide)
13. [Implementation Timeline](#13-implementation-timeline)

---

## 1. OVERVIEW

### 1.1 Purpose

AmneziaWG is a WireGuard fork with traffic obfuscation capabilities designed to evade Deep Packet Inspection (DPI) systems. This implementation adds obfuscated WireGuard interfaces to Privycs while maintaining full compatibility with existing features.

### 1.2 Key Requirements

- **CLAUDE.md Compliance:** Zero hardcoding, 80%+ test coverage, security-first
- **Agent-Only Interface Management:** All WireGuard operations executed by agent
- **WebSocket-Only Communication:** Gateway-Agent communication via WebSocket
- **Gateway-Only Database:** All persistence in gateway PostgreSQL
- **Full Feature Parity:** Obfuscated interfaces get all standard client features
- **Authentication Required:** All API endpoints protected by middleware

### 1.3 Protocol Details

| Property | Value |
|----------|-------|
| Transport | UDP only (no TCP support) |
| Default Port | 51820 (same as WireGuard) |
| Encryption | ChaCha20-Poly1305 (identical to WireGuard) |
| Key Exchange | Curve25519 (identical to WireGuard) |
| Kernel Module | `amneziawg` (DKMS) |
| Tools | `awg`, `awg-quick` |
| Config Path | `/etc/amnezia/amneziawg/` |

---

## 2. TECHNICAL BACKGROUND

### 2.1 Why AmneziaWG?

Standard WireGuard has identifiable signatures:
- Init packet: exactly 148 bytes
- Response packet: exactly 92 bytes
- Fixed packet headers

DPI systems can easily detect and block WireGuard traffic.

### 2.2 Obfuscation Mechanisms

AmneziaWG adds transport-layer obfuscation:

1. **Packet Size Randomization:** Adds random prefixes (S1, S2) to handshake packets
2. **Junk Packets:** Injects random packets (Jc, Jmin, Jmax) after handshake
3. **Header Modification:** Custom magic values (H1-H4) in packet headers
4. **Protocol Masking:** Traffic can mimic QUIC, DNS, or other UDP protocols

### 2.3 Obfuscation Parameters

| Parameter | Range | Recommended | Description |
|-----------|-------|-------------|-------------|
| Jc | 1-128 | 4-12 | Junk packet count after handshake |
| Jmin | 8-1280 | 8-60 | Minimum junk packet size (bytes) |
| Jmax | Jmin-1280 | 80-120 | Maximum junk packet size (bytes) |
| S1 | 0-1132 | 15-150 | Init packet prefix length |
| S2 | 0-1188 | 15-150 | Response packet prefix length |
| H1 | 5-2147483647 | unique | Header magic value 1 |
| H2 | 5-2147483647 | unique | Header magic value 2 |
| H3 | 5-2147483647 | unique | Header magic value 3 |
| H4 | 5-2147483647 | unique | Header magic value 4 |

**Critical Constraints:**
- S1, S2, H1, H2, H3, H4 MUST be identical on server and all clients
- Jc, Jmin, Jmax can differ between server and clients
- S1 + 56 MUST NOT equal S2
- H1, H2, H3, H4 MUST all be unique values

### 2.4 Backward Compatibility

With all parameters set to 0, AmneziaWG behaves identically to standard WireGuard:
```ini
Jc = 0
Jmin = 0
Jmax = 0
S1 = 0
S2 = 0
H1 = 0
H2 = 0
H3 = 0
H4 = 0
```

---

## 3. ARCHITECTURE DESIGN

### 3.1 System Architecture

```
┌─────────────────────────────────────────────────────────────────────┐
│                           FRONTEND                                   │
│  ┌─────────────────┐  ┌─────────────────┐  ┌─────────────────┐     │
│  │ InterfacesView  │  │ ObfuscationCfg  │  │ InterfaceCreate │     │
│  └────────┬────────┘  └────────┬────────┘  └────────┬────────┘     │
│           │                    │                    │               │
│           └────────────────────┼────────────────────┘               │
│                                │ REST API (HTTPS)                   │
└────────────────────────────────┼────────────────────────────────────┘
                                 │
┌────────────────────────────────┼────────────────────────────────────┐
│                           GATEWAY                                    │
│  ┌─────────────────┐  ┌───────┴───────┐  ┌─────────────────┐       │
│  │ Auth Middleware │──│ API Handlers  │──│ Command Tracker │       │
│  └─────────────────┘  └───────┬───────┘  └─────────────────┘       │
│                               │                                      │
│  ┌─────────────────┐  ┌───────┴───────┐  ┌─────────────────┐       │
│  │ PostgreSQL DB   │──│ Agent Manager │──│ WebSocket Hub   │       │
│  └─────────────────┘  └───────┬───────┘  └─────────────────┘       │
│                               │ WebSocket                            │
└───────────────────────────────┼─────────────────────────────────────┘
                                │
┌───────────────────────────────┼─────────────────────────────────────┐
│                           AGENT                                      │
│  ┌─────────────────┐  ┌───────┴───────┐  ┌─────────────────┐       │
│  │ WS Connection   │──│ Cmd Handler   │──│ Response Queue  │       │
│  └─────────────────┘  └───────┬───────┘  └─────────────────┘       │
│                               │                                      │
│  ┌─────────────────┐  ┌───────┴───────┐  ┌─────────────────┐       │
│  │ AWG Detector    │──│ Interface Mgr │──│ Metrics Monitor │       │
│  └─────────────────┘  └───────┬───────┘  └─────────────────┘       │
│                               │                                      │
│  ┌─────────────────────────────────────────────────────────┐       │
│  │              LINUX KERNEL (amneziawg module)             │       │
│  │  ┌─────────┐  ┌─────────┐  ┌─────────┐  ┌─────────┐    │       │
│  │  │  awg0   │  │  awg1   │  │  wg0    │  │  wg1    │    │       │
│  │  └─────────┘  └─────────┘  └─────────┘  └─────────┘    │       │
│  └─────────────────────────────────────────────────────────┘       │
└─────────────────────────────────────────────────────────────────────┘
```

### 3.2 Command Flow

```
Frontend                Gateway                 Agent
   │                       │                      │
   │ POST /interfaces      │                      │
   │ (protocol=amneziawg)  │                      │
   │──────────────────────>│                      │
   │                       │                      │
   │                       │ Validate + Store DB  │
   │                       │──────────┐           │
   │                       │<─────────┘           │
   │                       │                      │
   │                       │ WebSocket: create_   │
   │                       │ amneziawg_interface  │
   │                       │─────────────────────>│
   │                       │                      │
   │                       │                      │ awg-quick up awg0
   │                       │                      │──────────┐
   │                       │                      │<─────────┘
   │                       │                      │
   │                       │ WebSocket: command_  │
   │                       │ response (success)   │
   │                       │<─────────────────────│
   │                       │                      │
   │                       │ Update DB status     │
   │                       │──────────┐           │
   │                       │<─────────┘           │
   │                       │                      │
   │ 201 Created           │                      │
   │<──────────────────────│                      │
   │                       │                      │
```

### 3.3 File Structure

```
/home/privycs/projects/privycs/
├── cmd/
│   ├── agent/
│   │   ├── infrastructure/
│   │   │   └── wireguard/
│   │   │       ├── amneziawg_detector.go        # NEW: AWG availability check
│   │   │       ├── amneziawg_config_generator.go # NEW: AWG config generation
│   │   │       ├── interface_manager.go         # MODIFY: Protocol-aware commands
│   │   │       └── monitor_metrics.go           # MODIFY: AWG metrics support
│   │   ├── websocket_agent_amneziawg.go         # NEW: AWG command handlers
│   │   └── amneziawg_capabilities.go            # NEW: AWG feature reporting
│   │
│   └── gateway/
│       ├── amneziawg_api.go                     # NEW: AWG API endpoints
│       ├── amneziawg_validation.go              # NEW: Parameter validation
│       ├── interfaces_api.go                    # MODIFY: Protocol support
│       └── interfaces_handlers_crud.go          # MODIFY: AWG creation
│
├── internal/
│   └── vpn-service/
│       └── domain/
│           └── entities/
│               ├── obfuscation_config.go        # NEW: Obfuscation entity
│               ├── obfuscation_config_test.go   # NEW: Tests (90%+ coverage)
│               ├── interface_protocol.go        # NEW: Protocol enum
│               └── interface_type.go            # MODIFY: Add protocol field
│
├── frontend/
│   └── src/
│       ├── components/
│       │   └── interfaces/
│       │       ├── ObfuscationConfig.vue        # NEW: Obfuscation settings
│       │       └── ProtocolSelector.vue         # NEW: WG/AWG selector
│       └── views/
│           └── InterfacesView.vue               # MODIFY: Protocol support
│
├── database/
│   └── migrations/
│       └── XXX_add_amneziawg_support.sql        # NEW: Schema migration
│
└── docs/
    └── TRAFFIC_OBFUSCATION_GUIDE.md             # NEW: User documentation
```

---

## 4. DATABASE SCHEMA

### 4.1 Migration: Add AmneziaWG Support

```sql
-- Migration: XXX_add_amneziawg_support.sql
-- Description: Add AmneziaWG obfuscation support to wireguard_interfaces

-- Add protocol column (wireguard or amneziawg)
ALTER TABLE wireguard_interfaces
ADD COLUMN IF NOT EXISTS protocol VARCHAR(20) DEFAULT 'wireguard';

-- Add obfuscation enabled flag
ALTER TABLE wireguard_interfaces
ADD COLUMN IF NOT EXISTS obfuscation_enabled BOOLEAN DEFAULT FALSE;

-- Add obfuscation parameters
ALTER TABLE wireguard_interfaces
ADD COLUMN IF NOT EXISTS obfuscation_jc INTEGER;

ALTER TABLE wireguard_interfaces
ADD COLUMN IF NOT EXISTS obfuscation_jmin INTEGER;

ALTER TABLE wireguard_interfaces
ADD COLUMN IF NOT EXISTS obfuscation_jmax INTEGER;

ALTER TABLE wireguard_interfaces
ADD COLUMN IF NOT EXISTS obfuscation_s1 INTEGER;

ALTER TABLE wireguard_interfaces
ADD COLUMN IF NOT EXISTS obfuscation_s2 INTEGER;

ALTER TABLE wireguard_interfaces
ADD COLUMN IF NOT EXISTS obfuscation_h1 BIGINT;

ALTER TABLE wireguard_interfaces
ADD COLUMN IF NOT EXISTS obfuscation_h2 BIGINT;

ALTER TABLE wireguard_interfaces
ADD COLUMN IF NOT EXISTS obfuscation_h3 BIGINT;

ALTER TABLE wireguard_interfaces
ADD COLUMN IF NOT EXISTS obfuscation_h4 BIGINT;

-- Add preset name for UI display
ALTER TABLE wireguard_interfaces
ADD COLUMN IF NOT EXISTS obfuscation_preset VARCHAR(20);

-- Create index for protocol filtering
CREATE INDEX IF NOT EXISTS idx_wireguard_interfaces_protocol
ON wireguard_interfaces(protocol);

-- Create index for obfuscation filtering
CREATE INDEX IF NOT EXISTS idx_wireguard_interfaces_obfuscation
ON wireguard_interfaces(obfuscation_enabled)
WHERE obfuscation_enabled = TRUE;

-- Add constraint for valid protocol values
ALTER TABLE wireguard_interfaces
ADD CONSTRAINT chk_valid_protocol
CHECK (protocol IN ('wireguard', 'amneziawg'));

-- Add constraint for obfuscation parameter ranges
ALTER TABLE wireguard_interfaces
ADD CONSTRAINT chk_obfuscation_jc
CHECK (obfuscation_jc IS NULL OR (obfuscation_jc >= 1 AND obfuscation_jc <= 128));

ALTER TABLE wireguard_interfaces
ADD CONSTRAINT chk_obfuscation_jmin
CHECK (obfuscation_jmin IS NULL OR (obfuscation_jmin >= 8 AND obfuscation_jmin <= 1280));

ALTER TABLE wireguard_interfaces
ADD CONSTRAINT chk_obfuscation_jmax
CHECK (obfuscation_jmax IS NULL OR (obfuscation_jmax >= 8 AND obfuscation_jmax <= 1280));

ALTER TABLE wireguard_interfaces
ADD CONSTRAINT chk_obfuscation_s1
CHECK (obfuscation_s1 IS NULL OR (obfuscation_s1 >= 0 AND obfuscation_s1 <= 1132));

ALTER TABLE wireguard_interfaces
ADD CONSTRAINT chk_obfuscation_s2
CHECK (obfuscation_s2 IS NULL OR (obfuscation_s2 >= 0 AND obfuscation_s2 <= 1188));

-- Comment on new columns
COMMENT ON COLUMN wireguard_interfaces.protocol IS 'VPN protocol: wireguard or amneziawg';
COMMENT ON COLUMN wireguard_interfaces.obfuscation_enabled IS 'Whether traffic obfuscation is enabled';
COMMENT ON COLUMN wireguard_interfaces.obfuscation_jc IS 'Junk packet count (1-128)';
COMMENT ON COLUMN wireguard_interfaces.obfuscation_jmin IS 'Minimum junk packet size in bytes (8-1280)';
COMMENT ON COLUMN wireguard_interfaces.obfuscation_jmax IS 'Maximum junk packet size in bytes (8-1280)';
COMMENT ON COLUMN wireguard_interfaces.obfuscation_s1 IS 'Init packet prefix length (0-1132)';
COMMENT ON COLUMN wireguard_interfaces.obfuscation_s2 IS 'Response packet prefix length (0-1188)';
COMMENT ON COLUMN wireguard_interfaces.obfuscation_h1 IS 'Header magic value 1';
COMMENT ON COLUMN wireguard_interfaces.obfuscation_h2 IS 'Header magic value 2';
COMMENT ON COLUMN wireguard_interfaces.obfuscation_h3 IS 'Header magic value 3';
COMMENT ON COLUMN wireguard_interfaces.obfuscation_h4 IS 'Header magic value 4';
COMMENT ON COLUMN wireguard_interfaces.obfuscation_preset IS 'Preset name: none, light, medium, heavy, custom';
```

### 4.2 Agent Capabilities Table Extension

```sql
-- Add AmneziaWG capability tracking to agents
ALTER TABLE agents
ADD COLUMN IF NOT EXISTS amneziawg_available BOOLEAN DEFAULT FALSE;

ALTER TABLE agents
ADD COLUMN IF NOT EXISTS amneziawg_version VARCHAR(50);

ALTER TABLE agents
ADD COLUMN IF NOT EXISTS amneziawg_kernel_module_loaded BOOLEAN DEFAULT FALSE;

COMMENT ON COLUMN agents.amneziawg_available IS 'Whether AmneziaWG tools are installed';
COMMENT ON COLUMN agents.amneziawg_version IS 'Installed AmneziaWG version';
COMMENT ON COLUMN agents.amneziawg_kernel_module_loaded IS 'Whether amneziawg kernel module is loaded';
```

---

## 5. DOMAIN MODEL

### 5.1 InterfaceProtocol Enum

```go
// File: /internal/vpn-service/domain/entities/interface_protocol.go

package entities

import "fmt"

// InterfaceProtocol represents the VPN protocol used by an interface
type InterfaceProtocol string

const (
    // InterfaceProtocolWireGuard: Standard WireGuard protocol
    // - Uses wg and wg-quick commands
    // - Config path: /etc/wireguard/
    // - Service: wg-quick@{interface}
    InterfaceProtocolWireGuard InterfaceProtocol = "wireguard"

    // InterfaceProtocolAmneziaWG: AmneziaWG with obfuscation
    // - Uses awg and awg-quick commands
    // - Config path: /etc/amnezia/amneziawg/
    // - Service: awg-quick@{interface}
    // - Requires amneziawg kernel module
    InterfaceProtocolAmneziaWG InterfaceProtocol = "amneziawg"
)

// ValidateInterfaceProtocol validates the protocol value
func ValidateInterfaceProtocol(protocol InterfaceProtocol) error {
    switch protocol {
    case InterfaceProtocolWireGuard, InterfaceProtocolAmneziaWG:
        return nil
    default:
        return fmt.Errorf("unsupported protocol: %s (valid: wireguard, amneziawg)", protocol)
    }
}

// GetConfigBasePath returns the base config path for the protocol
func (p InterfaceProtocol) GetConfigBasePath() string {
    switch p {
    case InterfaceProtocolAmneziaWG:
        return "/etc/amnezia/amneziawg"
    default:
        return "/etc/wireguard"
    }
}

// GetShowCommand returns the show command for the protocol
func (p InterfaceProtocol) GetShowCommand() string {
    switch p {
    case InterfaceProtocolAmneziaWG:
        return "awg"
    default:
        return "wg"
    }
}

// GetQuickCommand returns the quick command for the protocol
func (p InterfaceProtocol) GetQuickCommand() string {
    switch p {
    case InterfaceProtocolAmneziaWG:
        return "awg-quick"
    default:
        return "wg-quick"
    }
}

// GetServiceName returns the systemd service name pattern
func (p InterfaceProtocol) GetServiceName(interfaceName string) string {
    switch p {
    case InterfaceProtocolAmneziaWG:
        return fmt.Sprintf("awg-quick@%s", interfaceName)
    default:
        return fmt.Sprintf("wg-quick@%s", interfaceName)
    }
}

// RequiresKernelModule returns whether the protocol needs a kernel module check
func (p InterfaceProtocol) RequiresKernelModule() bool {
    return p == InterfaceProtocolAmneziaWG
}

// GetKernelModuleName returns the kernel module name
func (p InterfaceProtocol) GetKernelModuleName() string {
    switch p {
    case InterfaceProtocolAmneziaWG:
        return "amneziawg"
    default:
        return "wireguard"
    }
}
```

### 5.2 ObfuscationConfig Entity

```go
// File: /internal/vpn-service/domain/entities/obfuscation_config.go

package entities

import (
    "crypto/rand"
    "fmt"
    "math/big"
)

// ObfuscationPreset represents predefined obfuscation configurations
type ObfuscationPreset string

const (
    ObfuscationPresetNone   ObfuscationPreset = "none"
    ObfuscationPresetLight  ObfuscationPreset = "light"
    ObfuscationPresetMedium ObfuscationPreset = "medium"
    ObfuscationPresetHeavy  ObfuscationPreset = "heavy"
    ObfuscationPresetCustom ObfuscationPreset = "custom"
)

// ObfuscationConfig represents AmneziaWG obfuscation parameters
type ObfuscationConfig struct {
    Enabled bool              `json:"enabled"`
    Preset  ObfuscationPreset `json:"preset"`

    // Junk packet parameters (can differ between server and clients)
    Jc   int `json:"jc"`   // Junk packet count (1-128)
    Jmin int `json:"jmin"` // Min junk packet size (8-1280)
    Jmax int `json:"jmax"` // Max junk packet size (8-1280)

    // Handshake obfuscation (MUST match on server and all clients)
    S1 int `json:"s1"` // Init packet prefix (0-1132)
    S2 int `json:"s2"` // Response packet prefix (0-1188)

    // Header magic values (MUST match on server and all clients)
    H1 int64 `json:"h1"` // Header magic 1
    H2 int64 `json:"h2"` // Header magic 2
    H3 int64 `json:"h3"` // Header magic 3
    H4 int64 `json:"h4"` // Header magic 4
}

// NewObfuscationConfig creates a new obfuscation config from a preset
func NewObfuscationConfig(preset ObfuscationPreset) (*ObfuscationConfig, error) {
    config := &ObfuscationConfig{
        Preset: preset,
    }

    switch preset {
    case ObfuscationPresetNone:
        config.Enabled = false
        // All values remain 0 (standard WireGuard behavior)

    case ObfuscationPresetLight:
        config.Enabled = true
        config.Jc = 4
        config.Jmin = 40
        config.Jmax = 70
        config.S1 = 20
        config.S2 = 80 // S1 + 56 = 76 != 80, constraint satisfied
        if err := config.generateMagicHeaders(); err != nil {
            return nil, err
        }

    case ObfuscationPresetMedium:
        config.Enabled = true
        config.Jc = 8
        config.Jmin = 50
        config.Jmax = 100
        config.S1 = 50
        config.S2 = 120 // S1 + 56 = 106 != 120, constraint satisfied
        if err := config.generateMagicHeaders(); err != nil {
            return nil, err
        }

    case ObfuscationPresetHeavy:
        config.Enabled = true
        config.Jc = 12
        config.Jmin = 60
        config.Jmax = 120
        config.S1 = 100
        config.S2 = 180 // S1 + 56 = 156 != 180, constraint satisfied
        if err := config.generateMagicHeaders(); err != nil {
            return nil, err
        }

    case ObfuscationPresetCustom:
        config.Enabled = true
        // Custom values must be set manually

    default:
        return nil, fmt.Errorf("unknown obfuscation preset: %s", preset)
    }

    return config, nil
}

// Validate validates all obfuscation parameters
func (c *ObfuscationConfig) Validate() error {
    if !c.Enabled {
        return nil // No validation needed when disabled
    }

    // Validate Jc (1-128)
    if c.Jc < 1 || c.Jc > 128 {
        return fmt.Errorf("Jc must be between 1 and 128, got %d", c.Jc)
    }

    // Validate Jmin (8-1280)
    if c.Jmin < 8 || c.Jmin > 1280 {
        return fmt.Errorf("Jmin must be between 8 and 1280, got %d", c.Jmin)
    }

    // Validate Jmax (8-1280, must be >= Jmin)
    if c.Jmax < 8 || c.Jmax > 1280 {
        return fmt.Errorf("Jmax must be between 8 and 1280, got %d", c.Jmax)
    }
    if c.Jmax < c.Jmin {
        return fmt.Errorf("Jmax (%d) must be >= Jmin (%d)", c.Jmax, c.Jmin)
    }

    // Validate S1 (0-1132)
    if c.S1 < 0 || c.S1 > 1132 {
        return fmt.Errorf("S1 must be between 0 and 1132, got %d", c.S1)
    }

    // Validate S2 (0-1188)
    if c.S2 < 0 || c.S2 > 1188 {
        return fmt.Errorf("S2 must be between 0 and 1188, got %d", c.S2)
    }

    // Validate S1 + 56 != S2 constraint
    if c.S1+56 == c.S2 {
        return fmt.Errorf("S1 + 56 must not equal S2 (S1=%d, S2=%d)", c.S1, c.S2)
    }

    // Validate H1-H4 (5-2147483647, must be unique)
    headers := []int64{c.H1, c.H2, c.H3, c.H4}
    seen := make(map[int64]bool)
    for i, h := range headers {
        if h < 5 || h > 2147483647 {
            return fmt.Errorf("H%d must be between 5 and 2147483647, got %d", i+1, h)
        }
        if seen[h] {
            return fmt.Errorf("H1, H2, H3, H4 must all be unique values")
        }
        seen[h] = true
    }

    return nil
}

// generateMagicHeaders generates unique random header values
func (c *ObfuscationConfig) generateMagicHeaders() error {
    headers := make([]int64, 4)
    seen := make(map[int64]bool)

    for i := 0; i < 4; i++ {
        for {
            // Generate random value between 5 and 2147483647
            max := big.NewInt(2147483642) // 2147483647 - 5
            n, err := rand.Int(rand.Reader, max)
            if err != nil {
                return fmt.Errorf("failed to generate random header: %w", err)
            }
            value := n.Int64() + 5

            if !seen[value] {
                seen[value] = true
                headers[i] = value
                break
            }
        }
    }

    c.H1 = headers[0]
    c.H2 = headers[1]
    c.H3 = headers[2]
    c.H4 = headers[3]

    return nil
}

// ToConfigLines returns the obfuscation config as config file lines
func (c *ObfuscationConfig) ToConfigLines() []string {
    if !c.Enabled {
        return nil
    }

    return []string{
        fmt.Sprintf("Jc = %d", c.Jc),
        fmt.Sprintf("Jmin = %d", c.Jmin),
        fmt.Sprintf("Jmax = %d", c.Jmax),
        fmt.Sprintf("S1 = %d", c.S1),
        fmt.Sprintf("S2 = %d", c.S2),
        fmt.Sprintf("H1 = %d", c.H1),
        fmt.Sprintf("H2 = %d", c.H2),
        fmt.Sprintf("H3 = %d", c.H3),
        fmt.Sprintf("H4 = %d", c.H4),
    }
}

// GetClientConfig returns config for client (S1, S2, H1-H4 only, Jc/Jmin/Jmax optional)
func (c *ObfuscationConfig) GetClientConfig() *ObfuscationConfig {
    return &ObfuscationConfig{
        Enabled: c.Enabled,
        Preset:  c.Preset,
        // Client can use different Jc, Jmin, Jmax values
        Jc:   c.Jc,
        Jmin: c.Jmin,
        Jmax: c.Jmax,
        // These MUST match server
        S1: c.S1,
        S2: c.S2,
        H1: c.H1,
        H2: c.H2,
        H3: c.H3,
        H4: c.H4,
    }
}
```

---

## 6. AGENT IMPLEMENTATION

### 6.1 AmneziaWG Detector

```go
// File: /cmd/agent/infrastructure/wireguard/amneziawg_detector.go

package wireguard

import (
    "os/exec"
    "strings"

    "github.com/hoep/privycs/pkg/logger"
)

// AmneziaWGCapabilities represents agent's AmneziaWG support status
type AmneziaWGCapabilities struct {
    Available          bool   `json:"available"`
    Version            string `json:"version"`
    KernelModuleLoaded bool   `json:"kernel_module_loaded"`
    ToolsInstalled     bool   `json:"tools_installed"`
    ConfigPathExists   bool   `json:"config_path_exists"`
}

// DetectAmneziaWGCapabilities checks if AmneziaWG is available on this agent
func DetectAmneziaWGCapabilities() *AmneziaWGCapabilities {
    caps := &AmneziaWGCapabilities{}

    // Check if awg command exists
    awgPath, err := exec.LookPath("awg")
    if err == nil && awgPath != "" {
        caps.ToolsInstalled = true

        // Get version
        cmd := exec.Command("awg", "--version")
        output, err := cmd.Output()
        if err == nil {
            caps.Version = strings.TrimSpace(string(output))
        }
    }

    // Check if awg-quick exists
    awgQuickPath, _ := exec.LookPath("awg-quick")
    if awgQuickPath == "" {
        caps.ToolsInstalled = false
    }

    // Check if kernel module is loaded
    cmd := exec.Command("lsmod")
    output, err := cmd.Output()
    if err == nil {
        if strings.Contains(string(output), "amneziawg") {
            caps.KernelModuleLoaded = true
        }
    }

    // Check if config directory exists
    cmd = exec.Command("test", "-d", "/etc/amnezia/amneziawg")
    if err := cmd.Run(); err == nil {
        caps.ConfigPathExists = true
    }

    // Available if tools installed AND kernel module loaded
    caps.Available = caps.ToolsInstalled && caps.KernelModuleLoaded

    logger.Info("agent: AmneziaWG capabilities detected: available=%v, tools=%v, kernel=%v, version=%s",
        caps.Available, caps.ToolsInstalled, caps.KernelModuleLoaded, caps.Version)

    return caps
}

// EnsureAmneziaWGConfigDir ensures the AmneziaWG config directory exists
func EnsureAmneziaWGConfigDir() error {
    cmd := exec.Command("sudo", "mkdir", "-p", "/etc/amnezia/amneziawg")
    if err := cmd.Run(); err != nil {
        return err
    }

    cmd = exec.Command("sudo", "chmod", "700", "/etc/amnezia/amneziawg")
    return cmd.Run()
}

// LoadAmneziaWGKernelModule attempts to load the amneziawg kernel module
func LoadAmneziaWGKernelModule() error {
    cmd := exec.Command("sudo", "modprobe", "amneziawg")
    return cmd.Run()
}
```

### 6.2 Protocol-Aware Interface Manager

```go
// File: /cmd/agent/infrastructure/wireguard/interface_manager.go (MODIFICATIONS)

// GetInterfaceCommand returns the appropriate command based on protocol
func (m *InterfaceManager) getShowCommand(protocol string) string {
    if protocol == "amneziawg" {
        return "awg"
    }
    return "wg"
}

func (m *InterfaceManager) getQuickCommand(protocol string) string {
    if protocol == "amneziawg" {
        return "awg-quick"
    }
    return "wg-quick"
}

func (m *InterfaceManager) getConfigPath(protocol, interfaceName string) string {
    if protocol == "amneziawg" {
        return fmt.Sprintf("/etc/amnezia/amneziawg/%s.conf", interfaceName)
    }
    return fmt.Sprintf("/etc/wireguard/%s.conf", interfaceName)
}

// StartInterface starts a WireGuard or AmneziaWG interface
func (m *InterfaceManager) StartInterface(interfaceName, protocol string) error {
    quickCmd := m.getQuickCommand(protocol)

    cmd := exec.Command("sudo", quickCmd, "up", interfaceName)
    output, err := cmd.CombinedOutput()
    if err != nil {
        return fmt.Errorf("failed to start interface %s: %w, output: %s",
            interfaceName, err, string(output))
    }

    logger.Info("agent: Started %s interface %s using %s", protocol, interfaceName, quickCmd)
    return nil
}

// StopInterface stops a WireGuard or AmneziaWG interface
func (m *InterfaceManager) StopInterface(interfaceName, protocol string) error {
    quickCmd := m.getQuickCommand(protocol)

    cmd := exec.Command("sudo", quickCmd, "down", interfaceName)
    output, err := cmd.CombinedOutput()
    if err != nil {
        return fmt.Errorf("failed to stop interface %s: %w, output: %s",
            interfaceName, err, string(output))
    }

    logger.Info("agent: Stopped %s interface %s using %s", protocol, interfaceName, quickCmd)
    return nil
}

// GetInterfaceStats gets stats using appropriate command
func (m *InterfaceManager) GetInterfaceStats(interfaceName, protocol string) (*InterfaceStats, error) {
    showCmd := m.getShowCommand(protocol)

    cmd := exec.Command("sudo", showCmd, "show", interfaceName, "dump")
    output, err := cmd.Output()
    if err != nil {
        return nil, fmt.Errorf("failed to get stats: %w", err)
    }

    // Parse output (format is identical for wg and awg)
    return m.parseInterfaceStats(string(output))
}
```

### 6.3 AmneziaWG Config Generator

```go
// File: /cmd/agent/infrastructure/wireguard/amneziawg_config_generator.go

package wireguard

import (
    "fmt"
    "strings"
)

// AmneziaWGConfig represents the full config for an AmneziaWG interface
type AmneziaWGConfig struct {
    // Standard WireGuard fields
    InterfaceName   string
    PrivateKey      string
    Address         string
    ListenPort      int
    DNS             string
    MTU             int
    PreUp           string
    PostUp          string
    PreDown         string
    PostDown        string

    // AmneziaWG obfuscation fields
    Jc   int
    Jmin int
    Jmax int
    S1   int
    S2   int
    H1   int64
    H2   int64
    H3   int64
    H4   int64

    // Peers
    Peers []PeerConfig
}

// PeerConfig represents a peer in the config
type PeerConfig struct {
    PublicKey           string
    PresharedKey        string
    AllowedIPs          string
    Endpoint            string
    PersistentKeepalive int
}

// GenerateConfig generates the AmneziaWG config file content
func (c *AmneziaWGConfig) GenerateConfig() string {
    var sb strings.Builder

    // [Interface] section
    sb.WriteString("[Interface]\n")
    sb.WriteString(fmt.Sprintf("PrivateKey = %s\n", c.PrivateKey))
    sb.WriteString(fmt.Sprintf("Address = %s\n", c.Address))

    if c.ListenPort > 0 {
        sb.WriteString(fmt.Sprintf("ListenPort = %d\n", c.ListenPort))
    }

    if c.DNS != "" {
        sb.WriteString(fmt.Sprintf("DNS = %s\n", c.DNS))
    }

    if c.MTU > 0 {
        sb.WriteString(fmt.Sprintf("MTU = %d\n", c.MTU))
    }

    // AmneziaWG obfuscation parameters
    if c.Jc > 0 {
        sb.WriteString(fmt.Sprintf("Jc = %d\n", c.Jc))
        sb.WriteString(fmt.Sprintf("Jmin = %d\n", c.Jmin))
        sb.WriteString(fmt.Sprintf("Jmax = %d\n", c.Jmax))
        sb.WriteString(fmt.Sprintf("S1 = %d\n", c.S1))
        sb.WriteString(fmt.Sprintf("S2 = %d\n", c.S2))
        sb.WriteString(fmt.Sprintf("H1 = %d\n", c.H1))
        sb.WriteString(fmt.Sprintf("H2 = %d\n", c.H2))
        sb.WriteString(fmt.Sprintf("H3 = %d\n", c.H3))
        sb.WriteString(fmt.Sprintf("H4 = %d\n", c.H4))
    }

    // Pre/Post scripts
    if c.PreUp != "" {
        sb.WriteString(fmt.Sprintf("PreUp = %s\n", c.PreUp))
    }
    if c.PostUp != "" {
        sb.WriteString(fmt.Sprintf("PostUp = %s\n", c.PostUp))
    }
    if c.PreDown != "" {
        sb.WriteString(fmt.Sprintf("PreDown = %s\n", c.PreDown))
    }
    if c.PostDown != "" {
        sb.WriteString(fmt.Sprintf("PostDown = %s\n", c.PostDown))
    }

    // [Peer] sections
    for _, peer := range c.Peers {
        sb.WriteString("\n[Peer]\n")
        sb.WriteString(fmt.Sprintf("PublicKey = %s\n", peer.PublicKey))

        if peer.PresharedKey != "" {
            sb.WriteString(fmt.Sprintf("PresharedKey = %s\n", peer.PresharedKey))
        }

        sb.WriteString(fmt.Sprintf("AllowedIPs = %s\n", peer.AllowedIPs))

        if peer.Endpoint != "" {
            sb.WriteString(fmt.Sprintf("Endpoint = %s\n", peer.Endpoint))
        }

        if peer.PersistentKeepalive > 0 {
            sb.WriteString(fmt.Sprintf("PersistentKeepalive = %d\n", peer.PersistentKeepalive))
        }
    }

    return sb.String()
}

// WriteConfig writes the config to the appropriate path
func (c *AmneziaWGConfig) WriteConfig() error {
    configPath := fmt.Sprintf("/etc/amnezia/amneziawg/%s.conf", c.InterfaceName)
    content := c.GenerateConfig()

    // Ensure directory exists
    if err := EnsureAmneziaWGConfigDir(); err != nil {
        return fmt.Errorf("failed to create config directory: %w", err)
    }

    // Write config with restricted permissions
    cmd := exec.Command("sudo", "tee", configPath)
    cmd.Stdin = strings.NewReader(content)
    if err := cmd.Run(); err != nil {
        return fmt.Errorf("failed to write config: %w", err)
    }

    // Set permissions (600)
    cmd = exec.Command("sudo", "chmod", "600", configPath)
    if err := cmd.Run(); err != nil {
        return fmt.Errorf("failed to set config permissions: %w", err)
    }

    return nil
}
```

### 6.4 WebSocket Command Handlers

```go
// File: /cmd/agent/websocket_agent_amneziawg.go

package main

import (
    "encoding/json"
    "fmt"

    "github.com/hoep/privycs/cmd/agent/infrastructure/wireguard"
    "github.com/hoep/privycs/pkg/logger"
)

// HandleCreateAmneziaWGInterface handles amneziawg interface creation command
func (a *Agent) HandleCreateAmneziaWGInterface(data map[string]interface{}, requestID string) {
    logger.Info("agent: Handling create_amneziawg_interface command, requestID=%s", requestID)

    // Check AmneziaWG availability
    caps := wireguard.DetectAmneziaWGCapabilities()
    if !caps.Available {
        a.sendCommandResponse(requestID, false, "AmneziaWG not available on this agent", nil)
        return
    }

    // Parse config from command data
    config := &wireguard.AmneziaWGConfig{}

    // Extract interface settings
    if name, ok := data["interface_name"].(string); ok {
        config.InterfaceName = name
    }
    if privateKey, ok := data["private_key"].(string); ok {
        config.PrivateKey = privateKey
    }
    if address, ok := data["address"].(string); ok {
        config.Address = address
    }
    if port, ok := data["listen_port"].(float64); ok {
        config.ListenPort = int(port)
    }
    if dns, ok := data["dns"].(string); ok {
        config.DNS = dns
    }
    if mtu, ok := data["mtu"].(float64); ok {
        config.MTU = int(mtu)
    }

    // Extract obfuscation parameters
    if obfuscation, ok := data["obfuscation"].(map[string]interface{}); ok {
        if jc, ok := obfuscation["jc"].(float64); ok {
            config.Jc = int(jc)
        }
        if jmin, ok := obfuscation["jmin"].(float64); ok {
            config.Jmin = int(jmin)
        }
        if jmax, ok := obfuscation["jmax"].(float64); ok {
            config.Jmax = int(jmax)
        }
        if s1, ok := obfuscation["s1"].(float64); ok {
            config.S1 = int(s1)
        }
        if s2, ok := obfuscation["s2"].(float64); ok {
            config.S2 = int(s2)
        }
        if h1, ok := obfuscation["h1"].(float64); ok {
            config.H1 = int64(h1)
        }
        if h2, ok := obfuscation["h2"].(float64); ok {
            config.H2 = int64(h2)
        }
        if h3, ok := obfuscation["h3"].(float64); ok {
            config.H3 = int64(h3)
        }
        if h4, ok := obfuscation["h4"].(float64); ok {
            config.H4 = int64(h4)
        }
    }

    // Extract PostUp/PostDown
    if postUp, ok := data["post_up"].(string); ok {
        config.PostUp = postUp
    }
    if postDown, ok := data["post_down"].(string); ok {
        config.PostDown = postDown
    }

    // Extract peers
    if peersData, ok := data["peers"].([]interface{}); ok {
        for _, peerData := range peersData {
            if peer, ok := peerData.(map[string]interface{}); ok {
                peerConfig := wireguard.PeerConfig{}
                if pk, ok := peer["public_key"].(string); ok {
                    peerConfig.PublicKey = pk
                }
                if psk, ok := peer["preshared_key"].(string); ok {
                    peerConfig.PresharedKey = psk
                }
                if ips, ok := peer["allowed_ips"].(string); ok {
                    peerConfig.AllowedIPs = ips
                }
                if ep, ok := peer["endpoint"].(string); ok {
                    peerConfig.Endpoint = ep
                }
                if ka, ok := peer["persistent_keepalive"].(float64); ok {
                    peerConfig.PersistentKeepalive = int(ka)
                }
                config.Peers = append(config.Peers, peerConfig)
            }
        }
    }

    // Write config file
    if err := config.WriteConfig(); err != nil {
        a.sendCommandResponse(requestID, false, fmt.Sprintf("Failed to write config: %v", err), nil)
        return
    }

    // Start interface
    mgr := wireguard.NewInterfaceManager(a.agentID)
    if err := mgr.StartInterface(config.InterfaceName, "amneziawg"); err != nil {
        a.sendCommandResponse(requestID, false, fmt.Sprintf("Failed to start interface: %v", err), nil)
        return
    }

    a.sendCommandResponse(requestID, true, "AmneziaWG interface created successfully", map[string]interface{}{
        "interface_name": config.InterfaceName,
        "protocol":       "amneziawg",
    })
}

// HandleGetAmneziaWGCapabilities returns agent's AmneziaWG capabilities
func (a *Agent) HandleGetAmneziaWGCapabilities(requestID string) {
    caps := wireguard.DetectAmneziaWGCapabilities()

    a.sendCommandResponse(requestID, true, "", map[string]interface{}{
        "capabilities": caps,
    })
}
```

---

## 7. GATEWAY API

### 7.1 AmneziaWG API Endpoints

```go
// File: /cmd/gateway/amneziawg_api.go

package main

import (
    "encoding/json"
    "net/http"

    "github.com/gorilla/mux"
)

// AmneziaWG API Endpoints
// ALL endpoints require authentication via RequireAuthentication or RequireAdmin middleware

// RegisterAmneziaWGRoutes registers all AmneziaWG-related API routes
func (g *Gateway) RegisterAmneziaWGRoutes(router *mux.Router, authMiddleware *AuthMiddleware) {
    // System-level routes (check AWG availability)
    router.Handle("/api/v1/system/amneziawg/status",
        corsMiddleware(
            rateLimitMiddleware(
                authMiddleware.RequireAuthentication(g.HandleGetAmneziaWGStatus)))).Methods("GET", "OPTIONS")

    router.Handle("/api/v1/system/amneziawg/capabilities/{agent_id}",
        corsMiddleware(
            rateLimitMiddleware(
                authMiddleware.RequireAuthentication(g.HandleGetAgentAmneziaWGCapabilities)))).Methods("GET", "OPTIONS")

    // Obfuscation presets
    router.Handle("/api/v1/interfaces/obfuscation/presets",
        corsMiddleware(
            rateLimitMiddleware(
                authMiddleware.RequireAuthentication(g.HandleGetObfuscationPresets)))).Methods("GET", "OPTIONS")

    // Interface-specific obfuscation config
    router.Handle("/api/v1/interfaces/{id}/obfuscation",
        corsMiddleware(
            rateLimitMiddleware(
                authMiddleware.RequireAuthentication(g.HandleGetInterfaceObfuscation)))).Methods("GET", "OPTIONS")

    router.Handle("/api/v1/interfaces/{id}/obfuscation",
        corsMiddleware(
            rateLimitMiddleware(
                authMiddleware.RequireAdmin(g.HandleUpdateInterfaceObfuscation)))).Methods("PUT", "OPTIONS")

    router.Handle("/api/v1/interfaces/{id}/obfuscation",
        corsMiddleware(
            rateLimitMiddleware(
                authMiddleware.RequireAdmin(g.HandleDisableInterfaceObfuscation)))).Methods("DELETE", "OPTIONS")
}

// HandleGetAmneziaWGStatus returns overall AmneziaWG availability across all agents
// GET /api/v1/system/amneziawg/status
func (g *Gateway) HandleGetAmneziaWGStatus(w http.ResponseWriter, r *http.Request) {
    // Query all agents for AWG capability
    rows, err := g.dbManager.GetDB().Query(`
        SELECT agent_id, amneziawg_available, amneziawg_version, amneziawg_kernel_module_loaded
        FROM agents
        WHERE is_online = TRUE
    `)
    if err != nil {
        respondWithError(w, http.StatusInternalServerError, "Failed to query agents")
        return
    }
    defer rows.Close()

    type AgentStatus struct {
        AgentID            string `json:"agent_id"`
        Available          bool   `json:"available"`
        Version            string `json:"version"`
        KernelModuleLoaded bool   `json:"kernel_module_loaded"`
    }

    var agents []AgentStatus
    anyAvailable := false

    for rows.Next() {
        var status AgentStatus
        if err := rows.Scan(&status.AgentID, &status.Available, &status.Version, &status.KernelModuleLoaded); err != nil {
            continue
        }
        agents = append(agents, status)
        if status.Available {
            anyAvailable = true
        }
    }

    respondWithJSON(w, http.StatusOK, map[string]interface{}{
        "any_available": anyAvailable,
        "agents":        agents,
    })
}

// HandleGetAgentAmneziaWGCapabilities returns AmneziaWG capabilities for a specific agent
// GET /api/v1/system/amneziawg/capabilities/{agent_id}
func (g *Gateway) HandleGetAgentAmneziaWGCapabilities(w http.ResponseWriter, r *http.Request) {
    vars := mux.Vars(r)
    agentID := vars["agent_id"]

    // Check if agent is online
    g.agentsMutex.RLock()
    agent, exists := g.agents[agentID]
    g.agentsMutex.RUnlock()

    if !exists {
        respondWithError(w, http.StatusNotFound, "Agent not found or offline")
        return
    }

    // Send capability request to agent
    requestID := fmt.Sprintf("awg-caps-%d", time.Now().UnixNano())
    msg := GatewayMessage{
        Type:      MessageTypeCommand,
        Timestamp: time.Now(),
        RequestID: requestID,
        Data: map[string]interface{}{
            "command": "get_amneziawg_capabilities",
        },
    }

    responseChan := make(chan map[string]interface{}, 1)
    g.registerCommandCallback(requestID, responseChan)
    defer g.unregisterCommandCallback(requestID)

    if err := agent.SendCommand(msg); err != nil {
        respondWithError(w, http.StatusInternalServerError, "Failed to query agent")
        return
    }

    // Wait for response with timeout
    select {
    case response := <-responseChan:
        respondWithJSON(w, http.StatusOK, response)
    case <-time.After(10 * time.Second):
        respondWithError(w, http.StatusGatewayTimeout, "Agent response timeout")
    }
}

// HandleGetObfuscationPresets returns available obfuscation presets
// GET /api/v1/interfaces/obfuscation/presets
func (g *Gateway) HandleGetObfuscationPresets(w http.ResponseWriter, r *http.Request) {
    presets := []map[string]interface{}{
        {
            "name":        "none",
            "display":     "None (Standard WireGuard)",
            "description": "No obfuscation, standard WireGuard behavior",
            "jc":          0,
            "jmin":        0,
            "jmax":        0,
            "s1":          0,
            "s2":          0,
        },
        {
            "name":        "light",
            "display":     "Light Obfuscation",
            "description": "Minimal obfuscation with low overhead",
            "jc":          4,
            "jmin":        40,
            "jmax":        70,
            "s1":          20,
            "s2":          80,
        },
        {
            "name":        "medium",
            "display":     "Medium Obfuscation",
            "description": "Balanced obfuscation for most use cases",
            "jc":          8,
            "jmin":        50,
            "jmax":        100,
            "s1":          50,
            "s2":          120,
        },
        {
            "name":        "heavy",
            "display":     "Heavy Obfuscation",
            "description": "Maximum obfuscation for restrictive networks",
            "jc":          12,
            "jmin":        60,
            "jmax":        120,
            "s1":          100,
            "s2":          180,
        },
        {
            "name":        "custom",
            "display":     "Custom Configuration",
            "description": "Define custom obfuscation parameters",
            "jc":          null,
            "jmin":        null,
            "jmax":        null,
            "s1":          null,
            "s2":          null,
        },
    }

    respondWithJSON(w, http.StatusOK, map[string]interface{}{
        "presets": presets,
    })
}

// HandleGetInterfaceObfuscation returns obfuscation config for an interface
// GET /api/v1/interfaces/{id}/obfuscation
func (g *Gateway) HandleGetInterfaceObfuscation(w http.ResponseWriter, r *http.Request) {
    vars := mux.Vars(r)
    interfaceID := vars["id"]

    var protocol string
    var enabled bool
    var preset, jc, jmin, jmax, s1, s2 sql.NullInt64
    var h1, h2, h3, h4 sql.NullInt64

    err := g.dbManager.GetDB().QueryRow(`
        SELECT protocol, obfuscation_enabled, obfuscation_preset,
               obfuscation_jc, obfuscation_jmin, obfuscation_jmax,
               obfuscation_s1, obfuscation_s2,
               obfuscation_h1, obfuscation_h2, obfuscation_h3, obfuscation_h4
        FROM wireguard_interfaces
        WHERE id = $1
    `, interfaceID).Scan(&protocol, &enabled, &preset,
        &jc, &jmin, &jmax, &s1, &s2, &h1, &h2, &h3, &h4)

    if err == sql.ErrNoRows {
        respondWithError(w, http.StatusNotFound, "Interface not found")
        return
    }
    if err != nil {
        respondWithError(w, http.StatusInternalServerError, "Database error")
        return
    }

    response := map[string]interface{}{
        "protocol":   protocol,
        "enabled":    enabled,
        "preset":     nullInt64ToString(preset),
        "jc":         nullInt64ToInt(jc),
        "jmin":       nullInt64ToInt(jmin),
        "jmax":       nullInt64ToInt(jmax),
        "s1":         nullInt64ToInt(s1),
        "s2":         nullInt64ToInt(s2),
        "h1":         nullInt64ToInt64(h1),
        "h2":         nullInt64ToInt64(h2),
        "h3":         nullInt64ToInt64(h3),
        "h4":         nullInt64ToInt64(h4),
    }

    respondWithJSON(w, http.StatusOK, response)
}

// HandleUpdateInterfaceObfuscation updates obfuscation config (Admin only)
// PUT /api/v1/interfaces/{id}/obfuscation
func (g *Gateway) HandleUpdateInterfaceObfuscation(w http.ResponseWriter, r *http.Request) {
    vars := mux.Vars(r)
    interfaceID := vars["id"]

    var req struct {
        Enabled bool   `json:"enabled"`
        Preset  string `json:"preset"`
        Jc      int    `json:"jc"`
        Jmin    int    `json:"jmin"`
        Jmax    int    `json:"jmax"`
        S1      int    `json:"s1"`
        S2      int    `json:"s2"`
        H1      int64  `json:"h1"`
        H2      int64  `json:"h2"`
        H3      int64  `json:"h3"`
        H4      int64  `json:"h4"`
    }

    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        respondWithError(w, http.StatusBadRequest, "Invalid JSON")
        return
    }

    // Validate obfuscation config
    if req.Enabled {
        config := &entities.ObfuscationConfig{
            Enabled: true,
            Jc:      req.Jc,
            Jmin:    req.Jmin,
            Jmax:    req.Jmax,
            S1:      req.S1,
            S2:      req.S2,
            H1:      req.H1,
            H2:      req.H2,
            H3:      req.H3,
            H4:      req.H4,
        }

        if err := config.Validate(); err != nil {
            respondWithError(w, http.StatusBadRequest, err.Error())
            return
        }
    }

    // Get interface details
    var agentID, interfaceName, currentProtocol string
    err := g.dbManager.GetDB().QueryRow(`
        SELECT agent_id, interface_name, protocol
        FROM wireguard_interfaces
        WHERE id = $1
    `, interfaceID).Scan(&agentID, &interfaceName, &currentProtocol)

    if err == sql.ErrNoRows {
        respondWithError(w, http.StatusNotFound, "Interface not found")
        return
    }

    // Update database
    newProtocol := "wireguard"
    if req.Enabled {
        newProtocol = "amneziawg"
    }

    _, err = g.dbManager.GetDB().Exec(`
        UPDATE wireguard_interfaces
        SET protocol = $1,
            obfuscation_enabled = $2,
            obfuscation_preset = $3,
            obfuscation_jc = $4,
            obfuscation_jmin = $5,
            obfuscation_jmax = $6,
            obfuscation_s1 = $7,
            obfuscation_s2 = $8,
            obfuscation_h1 = $9,
            obfuscation_h2 = $10,
            obfuscation_h3 = $11,
            obfuscation_h4 = $12,
            updated_at = NOW()
        WHERE id = $13
    `, newProtocol, req.Enabled, req.Preset,
        req.Jc, req.Jmin, req.Jmax,
        req.S1, req.S2, req.H1, req.H2, req.H3, req.H4,
        interfaceID)

    if err != nil {
        respondWithError(w, http.StatusInternalServerError, "Failed to update config")
        return
    }

    // Send reconfigure command to agent if protocol changed
    if currentProtocol != newProtocol {
        // TODO: Send WebSocket command to agent to reconfigure interface
        // This requires stopping old interface and starting new one
    }

    respondWithJSON(w, http.StatusOK, map[string]interface{}{
        "message":  "Obfuscation config updated",
        "protocol": newProtocol,
    })
}
```

### 7.2 Interface Creation with Protocol Support

```go
// File: /cmd/gateway/interfaces_handlers_crud.go (MODIFICATIONS)

// CreateInterfaceRequest - add protocol field
type CreateInterfaceRequest struct {
    // Existing fields...
    InterfaceName string `json:"interface_name"`
    InterfaceRole string `json:"interface_role"`
    InterfaceMode string `json:"interface_mode"`
    // ...

    // NEW: Protocol selection
    Protocol string `json:"protocol"` // "wireguard" or "amneziawg"

    // NEW: Obfuscation config (optional, only for amneziawg)
    Obfuscation *ObfuscationRequest `json:"obfuscation,omitempty"`
}

type ObfuscationRequest struct {
    Preset string `json:"preset"`
    Jc     int    `json:"jc,omitempty"`
    Jmin   int    `json:"jmin,omitempty"`
    Jmax   int    `json:"jmax,omitempty"`
    S1     int    `json:"s1,omitempty"`
    S2     int    `json:"s2,omitempty"`
    H1     int64  `json:"h1,omitempty"`
    H2     int64  `json:"h2,omitempty"`
    H3     int64  `json:"h3,omitempty"`
    H4     int64  `json:"h4,omitempty"`
}

// HandleCreateInterface - modifications for AmneziaWG support
func (g *Gateway) HandleCreateInterface(w http.ResponseWriter, r *http.Request) {
    var req CreateInterfaceRequest
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        respondWithError(w, http.StatusBadRequest, "Invalid JSON")
        return
    }

    // Default to wireguard if not specified
    if req.Protocol == "" {
        req.Protocol = "wireguard"
    }

    // Validate protocol
    if req.Protocol != "wireguard" && req.Protocol != "amneziawg" {
        respondWithError(w, http.StatusBadRequest, "Invalid protocol (valid: wireguard, amneziawg)")
        return
    }

    // If amneziawg, validate obfuscation config
    var obfuscationConfig *entities.ObfuscationConfig
    if req.Protocol == "amneziawg" {
        // Check agent capability
        agentCaps := g.getAgentAmneziaWGCapabilities(req.AgentID)
        if !agentCaps.Available {
            respondWithError(w, http.StatusBadRequest,
                "AmneziaWG not available on selected agent")
            return
        }

        if req.Obfuscation != nil {
            obfuscationConfig, err = entities.NewObfuscationConfig(
                entities.ObfuscationPreset(req.Obfuscation.Preset))
            if err != nil {
                respondWithError(w, http.StatusBadRequest, err.Error())
                return
            }

            // Apply custom values if preset is custom
            if req.Obfuscation.Preset == "custom" {
                obfuscationConfig.Jc = req.Obfuscation.Jc
                obfuscationConfig.Jmin = req.Obfuscation.Jmin
                obfuscationConfig.Jmax = req.Obfuscation.Jmax
                obfuscationConfig.S1 = req.Obfuscation.S1
                obfuscationConfig.S2 = req.Obfuscation.S2
                obfuscationConfig.H1 = req.Obfuscation.H1
                obfuscationConfig.H2 = req.Obfuscation.H2
                obfuscationConfig.H3 = req.Obfuscation.H3
                obfuscationConfig.H4 = req.Obfuscation.H4
            }

            if err := obfuscationConfig.Validate(); err != nil {
                respondWithError(w, http.StatusBadRequest, err.Error())
                return
            }
        } else {
            // Default to medium preset
            obfuscationConfig, _ = entities.NewObfuscationConfig(entities.ObfuscationPresetMedium)
        }
    }

    // Insert into database with obfuscation fields
    // ... (existing insert logic with new columns)

    // Send WebSocket command to agent
    commandType := "create_interface"
    if req.Protocol == "amneziawg" {
        commandType = "create_amneziawg_interface"
    }

    command := map[string]interface{}{
        "command":        commandType,
        "interface_name": req.InterfaceName,
        "protocol":       req.Protocol,
        // ... other fields
    }

    if obfuscationConfig != nil {
        command["obfuscation"] = map[string]interface{}{
            "jc":   obfuscationConfig.Jc,
            "jmin": obfuscationConfig.Jmin,
            "jmax": obfuscationConfig.Jmax,
            "s1":   obfuscationConfig.S1,
            "s2":   obfuscationConfig.S2,
            "h1":   obfuscationConfig.H1,
            "h2":   obfuscationConfig.H2,
            "h3":   obfuscationConfig.H3,
            "h4":   obfuscationConfig.H4,
        }
    }

    // ... send command via WebSocket
}
```

---

## 8. WEBSOCKET PROTOCOL

### 8.1 New Message Types

```go
// Gateway -> Agent Commands
const (
    // AmneziaWG interface management
    CommandCreateAmneziaWGInterface = "create_amneziawg_interface"
    CommandUpdateAmneziaWGConfig    = "update_amneziawg_config"
    CommandGetAmneziaWGCapabilities = "get_amneziawg_capabilities"
)

// Agent -> Gateway Responses/Events
const (
    // Capability reporting
    MessageTypeAmneziaWGCapabilities = "amneziawg_capabilities"
)
```

### 8.2 Command Payloads

**Create AmneziaWG Interface:**
```json
{
    "type": "command",
    "request_id": "cmd-1234567890",
    "timestamp": "2025-11-27T12:00:00Z",
    "data": {
        "command": "create_amneziawg_interface",
        "interface_name": "awg0",
        "private_key": "...",
        "address": "10.10.8.1/24",
        "listen_port": 51820,
        "dns": "1.1.1.1",
        "mtu": 1420,
        "post_up": "iptables -A FORWARD ...",
        "post_down": "iptables -D FORWARD ...",
        "obfuscation": {
            "jc": 8,
            "jmin": 50,
            "jmax": 100,
            "s1": 50,
            "s2": 120,
            "h1": 1953034736,
            "h2": 752945292,
            "h3": 1945748733,
            "h4": 1666444888
        },
        "peers": [
            {
                "public_key": "...",
                "allowed_ips": "10.10.8.2/32",
                "persistent_keepalive": 25
            }
        ]
    }
}
```

**Capabilities Response:**
```json
{
    "type": "amneziawg_capabilities",
    "agent_id": "agent-001",
    "timestamp": "2025-11-27T12:00:00Z",
    "data": {
        "available": true,
        "version": "1.0.0",
        "kernel_module_loaded": true,
        "tools_installed": true,
        "config_path_exists": true
    }
}
```

---

## 9. FRONTEND IMPLEMENTATION

### 9.1 Protocol Selector Component

```vue
<!-- File: /frontend/src/components/interfaces/ProtocolSelector.vue -->

<template>
  <div class="space-y-4">
    <label class="block text-sm font-medium text-gray-700 dark:text-gray-300">
      VPN Protocol
    </label>

    <div class="grid grid-cols-2 gap-4">
      <!-- WireGuard Option -->
      <button
        type="button"
        @click="$emit('update:modelValue', 'wireguard')"
        :class="[
          'relative flex flex-col items-center p-4 rounded-lg border-2 transition-all',
          modelValue === 'wireguard'
            ? 'border-primary-500 bg-primary-50 dark:bg-primary-900/20'
            : 'border-gray-200 dark:border-gray-700 hover:border-gray-300'
        ]"
      >
        <LockClosedIcon class="h-8 w-8 text-gray-600 dark:text-gray-400 mb-2" />
        <span class="font-medium text-gray-900 dark:text-white">WireGuard</span>
        <span class="text-xs text-gray-500 dark:text-gray-400 mt-1">
          Standard Protocol
        </span>
      </button>

      <!-- AmneziaWG Option -->
      <button
        type="button"
        @click="selectAmnezia"
        :disabled="!amneziaAvailable"
        :class="[
          'relative flex flex-col items-center p-4 rounded-lg border-2 transition-all',
          modelValue === 'amneziawg'
            ? 'border-primary-500 bg-primary-50 dark:bg-primary-900/20'
            : amneziaAvailable
              ? 'border-gray-200 dark:border-gray-700 hover:border-gray-300'
              : 'border-gray-200 dark:border-gray-700 opacity-50 cursor-not-allowed'
        ]"
      >
        <ShieldCheckIcon class="h-8 w-8 text-gray-600 dark:text-gray-400 mb-2" />
        <span class="font-medium text-gray-900 dark:text-white">AmneziaWG</span>
        <span class="text-xs text-gray-500 dark:text-gray-400 mt-1">
          Obfuscated Traffic
        </span>

        <!-- Unavailable Badge -->
        <span
          v-if="!amneziaAvailable"
          class="absolute -top-2 -right-2 px-2 py-0.5 text-xs bg-yellow-100 text-yellow-800 rounded-full"
        >
          Not Installed
        </span>
      </button>
    </div>

    <!-- Info Text -->
    <p class="text-xs text-gray-500 dark:text-gray-400">
      <template v-if="modelValue === 'wireguard'">
        Standard WireGuard protocol. Fast and secure, but traffic may be detectable by DPI.
      </template>
      <template v-else>
        AmneziaWG adds traffic obfuscation to evade Deep Packet Inspection (DPI) systems.
      </template>
    </p>
  </div>
</template>

<script setup>
import { LockClosedIcon, ShieldCheckIcon } from '@heroicons/vue/24/outline'

const props = defineProps({
  modelValue: {
    type: String,
    default: 'wireguard'
  },
  amneziaAvailable: {
    type: Boolean,
    default: false
  }
})

const emit = defineEmits(['update:modelValue'])

const selectAmnezia = () => {
  if (props.amneziaAvailable) {
    emit('update:modelValue', 'amneziawg')
  }
}
</script>
```

### 9.2 Obfuscation Config Component

```vue
<!-- File: /frontend/src/components/interfaces/ObfuscationConfig.vue -->

<template>
  <div class="space-y-6">
    <div class="flex items-center justify-between">
      <div>
        <h3 class="text-lg font-medium text-gray-900 dark:text-white">
          Traffic Obfuscation
        </h3>
        <p class="text-sm text-gray-500 dark:text-gray-400">
          Configure obfuscation parameters to evade DPI detection
        </p>
      </div>
      <Switch
        v-model="config.enabled"
        :class="[
          config.enabled ? 'bg-primary-600' : 'bg-gray-200 dark:bg-gray-700',
          'relative inline-flex h-6 w-11 items-center rounded-full transition-colors'
        ]"
      >
        <span
          :class="[
            config.enabled ? 'translate-x-6' : 'translate-x-1',
            'inline-block h-4 w-4 transform rounded-full bg-white transition'
          ]"
        />
      </Switch>
    </div>

    <template v-if="config.enabled">
      <!-- Preset Selection -->
      <div class="space-y-2">
        <label class="block text-sm font-medium text-gray-700 dark:text-gray-300">
          Preset
        </label>
        <div class="grid grid-cols-4 gap-2">
          <button
            v-for="preset in presets"
            :key="preset.name"
            type="button"
            @click="selectPreset(preset)"
            :class="[
              'px-3 py-2 text-sm rounded-md border transition-all',
              config.preset === preset.name
                ? 'border-primary-500 bg-primary-50 dark:bg-primary-900/20 text-primary-700 dark:text-primary-400'
                : 'border-gray-200 dark:border-gray-700 hover:border-gray-300'
            ]"
          >
            {{ preset.display }}
          </button>
        </div>
        <p class="text-xs text-gray-500 dark:text-gray-400">
          {{ presetDescription }}
        </p>
      </div>

      <!-- Advanced Settings (Custom only) -->
      <div v-if="config.preset === 'custom'" class="space-y-4 p-4 bg-gray-50 dark:bg-gray-800 rounded-lg">
        <h4 class="text-sm font-medium text-gray-700 dark:text-gray-300">
          Advanced Parameters
        </h4>

        <!-- Junk Packets -->
        <div class="grid grid-cols-3 gap-4">
          <div>
            <label class="block text-xs font-medium text-gray-600 dark:text-gray-400 mb-1">
              Jc (Junk Count)
            </label>
            <input
              v-model.number="config.jc"
              type="number"
              min="1"
              max="128"
              class="block w-full rounded-md border-gray-300 dark:border-gray-600 dark:bg-gray-700 text-sm"
            />
          </div>
          <div>
            <label class="block text-xs font-medium text-gray-600 dark:text-gray-400 mb-1">
              Jmin (Min Size)
            </label>
            <input
              v-model.number="config.jmin"
              type="number"
              min="8"
              max="1280"
              class="block w-full rounded-md border-gray-300 dark:border-gray-600 dark:bg-gray-700 text-sm"
            />
          </div>
          <div>
            <label class="block text-xs font-medium text-gray-600 dark:text-gray-400 mb-1">
              Jmax (Max Size)
            </label>
            <input
              v-model.number="config.jmax"
              type="number"
              min="8"
              max="1280"
              class="block w-full rounded-md border-gray-300 dark:border-gray-600 dark:bg-gray-700 text-sm"
            />
          </div>
        </div>

        <!-- Handshake Obfuscation -->
        <div class="grid grid-cols-2 gap-4">
          <div>
            <label class="block text-xs font-medium text-gray-600 dark:text-gray-400 mb-1">
              S1 (Init Prefix)
            </label>
            <input
              v-model.number="config.s1"
              type="number"
              min="0"
              max="1132"
              class="block w-full rounded-md border-gray-300 dark:border-gray-600 dark:bg-gray-700 text-sm"
            />
          </div>
          <div>
            <label class="block text-xs font-medium text-gray-600 dark:text-gray-400 mb-1">
              S2 (Response Prefix)
            </label>
            <input
              v-model.number="config.s2"
              type="number"
              min="0"
              max="1188"
              class="block w-full rounded-md border-gray-300 dark:border-gray-600 dark:bg-gray-700 text-sm"
            />
          </div>
        </div>

        <!-- Validation Warning -->
        <div v-if="validationError" class="flex items-center gap-2 text-sm text-red-600">
          <ExclamationCircleIcon class="h-4 w-4" />
          {{ validationError }}
        </div>

        <!-- Generate Headers Button -->
        <button
          type="button"
          @click="generateHeaders"
          class="text-sm text-primary-600 hover:text-primary-700"
        >
          Generate Random Header Values (H1-H4)
        </button>
      </div>

      <!-- Warning for clients -->
      <div class="flex items-start gap-3 p-3 bg-yellow-50 dark:bg-yellow-900/20 rounded-lg">
        <ExclamationTriangleIcon class="h-5 w-5 text-yellow-600 flex-shrink-0 mt-0.5" />
        <div class="text-sm text-yellow-700 dark:text-yellow-400">
          <strong>Important:</strong> S1, S2, and H1-H4 values must be identical on server and all clients.
          Jc, Jmin, Jmax can differ between server and clients.
        </div>
      </div>
    </template>
  </div>
</template>

<script setup>
import { ref, computed, watch } from 'vue'
import { Switch } from '@headlessui/vue'
import { ExclamationCircleIcon, ExclamationTriangleIcon } from '@heroicons/vue/24/outline'

const props = defineProps({
  modelValue: {
    type: Object,
    default: () => ({
      enabled: false,
      preset: 'medium',
      jc: 8,
      jmin: 50,
      jmax: 100,
      s1: 50,
      s2: 120,
      h1: 0,
      h2: 0,
      h3: 0,
      h4: 0
    })
  }
})

const emit = defineEmits(['update:modelValue'])

const config = ref({ ...props.modelValue })

const presets = [
  { name: 'light', display: 'Light', jc: 4, jmin: 40, jmax: 70, s1: 20, s2: 80 },
  { name: 'medium', display: 'Medium', jc: 8, jmin: 50, jmax: 100, s1: 50, s2: 120 },
  { name: 'heavy', display: 'Heavy', jc: 12, jmin: 60, jmax: 120, s1: 100, s2: 180 },
  { name: 'custom', display: 'Custom' }
]

const presetDescription = computed(() => {
  switch (config.value.preset) {
    case 'light': return 'Minimal obfuscation with low overhead. Best for high-speed connections.'
    case 'medium': return 'Balanced obfuscation suitable for most restrictive networks.'
    case 'heavy': return 'Maximum obfuscation for highly censored environments.'
    case 'custom': return 'Configure each parameter manually for fine-grained control.'
    default: return ''
  }
})

const validationError = computed(() => {
  if (config.value.s1 + 56 === config.value.s2) {
    return 'S1 + 56 must not equal S2'
  }
  if (config.value.jmax < config.value.jmin) {
    return 'Jmax must be >= Jmin'
  }
  return null
})

const selectPreset = (preset) => {
  config.value.preset = preset.name
  if (preset.name !== 'custom') {
    config.value.jc = preset.jc
    config.value.jmin = preset.jmin
    config.value.jmax = preset.jmax
    config.value.s1 = preset.s1
    config.value.s2 = preset.s2
    generateHeaders()
  }
}

const generateHeaders = () => {
  const generateUnique = (existing) => {
    let value
    do {
      value = Math.floor(Math.random() * (2147483647 - 5)) + 5
    } while (existing.includes(value))
    return value
  }

  const headers = []
  for (let i = 0; i < 4; i++) {
    headers.push(generateUnique(headers))
  }

  config.value.h1 = headers[0]
  config.value.h2 = headers[1]
  config.value.h3 = headers[2]
  config.value.h4 = headers[3]
}

// Emit changes
watch(config, (newConfig) => {
  emit('update:modelValue', { ...newConfig })
}, { deep: true })

// Generate initial headers if not set
if (!config.value.h1) {
  generateHeaders()
}
</script>
```

### 9.3 API Service

```typescript
// File: /frontend/src/services/amneziaWgApi.ts

import { apiRequest } from '@/config/api.js'

export interface AmneziaWGCapabilities {
  available: boolean
  version: string
  kernel_module_loaded: boolean
  tools_installed: boolean
  config_path_exists: boolean
}

export interface ObfuscationConfig {
  enabled: boolean
  preset: string
  jc: number
  jmin: number
  jmax: number
  s1: number
  s2: number
  h1: number
  h2: number
  h3: number
  h4: number
}

export interface ObfuscationPreset {
  name: string
  display: string
  description: string
  jc: number
  jmin: number
  jmax: number
  s1: number
  s2: number
}

// Get AmneziaWG status across all agents
export async function getAmneziaWGStatus(): Promise<{
  any_available: boolean
  agents: Array<{
    agent_id: string
    available: boolean
    version: string
    kernel_module_loaded: boolean
  }>
}> {
  return apiRequest('/api/v1/system/amneziawg/status')
}

// Get capabilities for specific agent
export async function getAgentCapabilities(agentId: string): Promise<AmneziaWGCapabilities> {
  const response = await apiRequest(`/api/v1/system/amneziawg/capabilities/${agentId}`)
  return response.capabilities
}

// Get available obfuscation presets
export async function getObfuscationPresets(): Promise<ObfuscationPreset[]> {
  const response = await apiRequest('/api/v1/interfaces/obfuscation/presets')
  return response.presets
}

// Get obfuscation config for interface
export async function getInterfaceObfuscation(interfaceId: string | number): Promise<ObfuscationConfig> {
  return apiRequest(`/api/v1/interfaces/${interfaceId}/obfuscation`)
}

// Update obfuscation config for interface
export async function updateInterfaceObfuscation(
  interfaceId: string | number,
  config: Partial<ObfuscationConfig>
): Promise<void> {
  return apiRequest(`/api/v1/interfaces/${interfaceId}/obfuscation`, {
    method: 'PUT',
    body: JSON.stringify(config)
  })
}

// Disable obfuscation for interface
export async function disableInterfaceObfuscation(interfaceId: string | number): Promise<void> {
  return apiRequest(`/api/v1/interfaces/${interfaceId}/obfuscation`, {
    method: 'DELETE'
  })
}
```

---

## 10. VPN METRICS INTEGRATION

### 10.1 Metrics Collection

AmneziaWG interfaces must have identical metrics collection as standard WireGuard interfaces:

```go
// File: /cmd/agent/infrastructure/wireguard/monitor_metrics.go (MODIFICATIONS)

// getActiveInterfaces returns all active WireGuard AND AmneziaWG interfaces
func (m *WireGuardMonitor) getActiveInterfaces() ([]string, error) {
    var allInterfaces []string

    // Get WireGuard interfaces
    wgCmd := exec.Command("sudo", "wg", "show", "interfaces")
    wgOutput, err := wgCmd.Output()
    if err == nil {
        wgInterfaces := strings.Fields(strings.TrimSpace(string(wgOutput)))
        allInterfaces = append(allInterfaces, wgInterfaces...)
    }

    // Get AmneziaWG interfaces
    awgCmd := exec.Command("sudo", "awg", "show", "interfaces")
    awgOutput, err := awgCmd.Output()
    if err == nil {
        awgInterfaces := strings.Fields(strings.TrimSpace(string(awgOutput)))
        allInterfaces = append(allInterfaces, awgInterfaces...)
    }

    return allInterfaces, nil
}

// getInterfaceProtocol determines protocol based on interface name
func (m *WireGuardMonitor) getInterfaceProtocol(interfaceName string) string {
    // Check if interface is managed by awg
    cmd := exec.Command("sudo", "awg", "show", interfaceName)
    if err := cmd.Run(); err == nil {
        return "amneziawg"
    }
    return "wireguard"
}

// getInterfaceStats gets stats using appropriate command
func (m *WireGuardMonitor) getInterfaceStats(interfaceName string) (*InterfaceStats, error) {
    protocol := m.getInterfaceProtocol(interfaceName)

    var cmd *exec.Cmd
    if protocol == "amneziawg" {
        cmd = exec.Command("sudo", "awg", "show", interfaceName, "dump")
    } else {
        cmd = exec.Command("sudo", "wg", "show", interfaceName, "dump")
    }

    output, err := cmd.Output()
    if err != nil {
        return nil, fmt.Errorf("failed to get interface stats: %w", err)
    }

    // Parse output (format is identical for wg and awg)
    stats := &InterfaceStats{
        Peers:    make(map[string]*PeerStats),
        Protocol: protocol,
    }

    // ... parsing logic (identical to existing)

    return stats, nil
}
```

### 10.2 Database Metrics Schema

The existing metrics tables work for both protocols. Add protocol column for filtering:

```sql
-- Add protocol to metrics tables if needed for filtering
ALTER TABLE wireguard_metrics_timeseries
ADD COLUMN IF NOT EXISTS protocol VARCHAR(20) DEFAULT 'wireguard';

-- Index for protocol filtering
CREATE INDEX IF NOT EXISTS idx_wg_metrics_protocol
ON wireguard_metrics_timeseries(protocol);
```

### 10.3 Dashboard Integration

The frontend dashboard should show:
- Protocol badge (WireGuard vs AmneziaWG) on interface cards
- Obfuscation status indicator
- All existing metrics (bandwidth, peers, latency)

---

## 11. TESTING STRATEGY

### 11.1 Unit Tests

**Domain Entities (90%+ Coverage Required):**
- `obfuscation_config_test.go`
  - TestNewObfuscationConfig_AllPresets
  - TestObfuscationConfig_Validate_ValidConfigs
  - TestObfuscationConfig_Validate_InvalidJc
  - TestObfuscationConfig_Validate_InvalidJminJmax
  - TestObfuscationConfig_Validate_S1S2Constraint
  - TestObfuscationConfig_Validate_UniqueHeaders
  - TestObfuscationConfig_GenerateMagicHeaders
  - TestObfuscationConfig_ToConfigLines
  - TestObfuscationConfig_GetClientConfig

**Protocol Enum:**
- `interface_protocol_test.go`
  - TestValidateInterfaceProtocol
  - TestInterfaceProtocol_GetConfigBasePath
  - TestInterfaceProtocol_GetShowCommand
  - TestInterfaceProtocol_GetQuickCommand
  - TestInterfaceProtocol_GetServiceName

### 11.2 Integration Tests

**API Endpoints:**
- Test all endpoints with authentication
- Test validation error responses
- Test database operations
- Test WebSocket command flow

**Agent Commands:**
- Test config file generation
- Test interface start/stop with protocol
- Test capabilities detection

### 11.3 E2E Tests

- Create AmneziaWG interface via UI
- Verify config file content
- Verify interface starts successfully
- Verify metrics collection
- Test peer connectivity
- Test obfuscation parameter updates

---

## 12. DEPLOYMENT GUIDE

### 12.1 Prerequisites

**Agent System Requirements:**
```bash
# Ubuntu/Debian
sudo add-apt-repository ppa:amnezia/ppa
sudo apt-get update
sudo apt-get install -y amneziawg amneziawg-dkms amneziawg-tools

# RHEL/CentOS/Fedora
sudo dnf copr enable amneziavpn/amneziawg
sudo dnf install amneziawg-dkms amneziawg-tools

# Verify installation
awg --version
lsmod | grep amneziawg
```

### 12.2 Database Migration

```bash
# Run migration on gateway
./migrate -path ./migrations -database "postgresql://..." up
```

### 12.3 Gateway Update

```bash
# Rebuild gateway with new code
make gateway

# Restart gateway
systemctl restart privycs-gateway
```

### 12.4 Agent Update

```bash
# Rebuild agent with new code
make agent

# Restart agent
systemctl restart privycs-agent
```

---

## 13. IMPLEMENTATION TIMELINE

| Phase | Task | Duration | Dependencies |
|-------|------|----------|--------------|
| 1 | Domain Model (entities, validation) | 2 days | - |
| 2 | Database Migration | 0.5 day | Phase 1 |
| 3 | Agent AWG Detector | 1 day | Phase 1 |
| 4 | Agent Config Generator | 1.5 days | Phase 3 |
| 5 | Agent Command Handlers | 1 day | Phase 4 |
| 6 | Gateway API Endpoints | 2 days | Phase 1, 2 |
| 7 | WebSocket Integration | 1 day | Phase 5, 6 |
| 8 | Frontend Components | 2 days | Phase 6 |
| 9 | Metrics Integration | 1 day | Phase 5 |
| 10 | Unit Tests | 1.5 days | Phase 1-5 |
| 11 | Integration Tests | 1 day | Phase 6-9 |
| 12 | Documentation | 0.5 day | All |
| **TOTAL** | | **13 days** | |

---

## REFERENCES

- [AmneziaWG Documentation](https://docs.amnezia.org/documentation/amnezia-wg/)
- [AmneziaWG Linux Kernel Module](https://github.com/amnezia-vpn/amneziawg-linux-kernel-module)
- [AmneziaWG Tools](https://github.com/amnezia-vpn/amneziawg-tools)
- [DeepWiki - System Architecture](https://deepwiki.com/amnezia-vpn/amneziawg-linux-kernel-module/2-system-architecture)

---

**Document Status:** READY FOR IMPLEMENTATION
**Last Updated:** 2025-11-27
**Author:** Claude Code Assistant
**Compliance:** CLAUDE.md v1.0.0

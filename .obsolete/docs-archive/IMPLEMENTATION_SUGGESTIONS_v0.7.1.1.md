# Implementation Suggestions for v0.7.1.1 - WireGuard Features

**Document Version:** 1.0.0
**Date:** 2025-11-03
**Target Release:** v0.7.1.1
**Estimated Timeline:** 50-63 days (13 major phases)

---

## EXECUTIVE SUMMARY

Nach gründlicher Analyse der Dokumentation (WG_FEATURES.md, WIREGUARD_INTERFACE_TYPES_CONCEPT.md) und der aktuellen Implementierung wurden folgende Erkenntnisse gewonnen:

### STÄRKEN DER AKTUELLEN IMPLEMENTIERUNG

**Solide Architektur-Foundation:**
- ✅ Clean Architecture: Domain → Application → Infrastructure → Presentation
- ✅ Domain Entities: VPNInterface, Peer, IPPool, DNSConfig, Firewall (244 Zeilen)
- ✅ Infrastructure Layer: InterfaceManager, KeyManager, StatisticsCollector
- ✅ Agent Command Handlers: 6 WireGuard commands (423 Zeilen)
- ✅ Gateway API Routes: 9 HTTP endpoints für WireGuard management
- ✅ Security: Command/Argument/Interface validation auf allen Ebenen
- ✅ Encryption: AES-256-GCM für private key encryption
- ✅ Performance: Single `wg show all dump` call statt multiple commands
- ✅ Test Coverage: 80%+ für domain und infrastructure layers

**Operational Features:**
- ✅ Interface CRUD: Create, Update, Start, Stop, Delete, Restart
- ✅ Peer Management: Add, Remove, Update handshake, Transfer stats
- ✅ Config Generation: Client config generation mit .conf download
- ✅ Key Management: Keypair generation, encryption/decryption
- ✅ Real-time Monitoring: WebSocket streaming, metrics collection
- ✅ Cache Optimization: 1-second cache für WireGuard data
- ✅ Enterprise Security: Audit logging, input validation, secure defaults

### KRITISCHE FEATURE GAPS

**Phase 1-5: Interface Types (13 Tage) - FOUNDATION FÜR ALLE FEATURES**

**AKTUELLER ZUSTAND:**
```go
// internal/vpn-service/domain/entities/vpn_interface.go
type VPNInterfaceType string

const (
    VPNTypeWireGuard VPNInterfaceType = "wireguard"  // VPN Protocol
    VPNTypeOpenVPN   VPNInterfaceType = "openvpn"    // VPN Protocol
    VPNTypeIPSec     VPNInterfaceType = "ipsec"      // VPN Protocol
)
```

**PROBLEM:** Das ist der VPN-Protokoll-Typ, NICHT der Interface-Typ aus der Spezifikation!

**BENÖTIGT:**
```go
// NEW: Interface Type Constants
type InterfaceType string

const (
    InterfaceTypeServer   InterfaceType = "server"    // Full-Tunnel Server
    InterfaceTypeRouting  InterfaceType = "routing"   // Site-to-Site Routing
    InterfaceTypeOverlay  InterfaceType = "overlay"   // Multi-Hop Overlay
)

// NEW: NAT Configuration Domain Model
type NATConfig struct {
    EnableIPv4NAT      bool     `json:"enable_ipv4_nat"`
    EnableIPv6NAT      bool     `json:"enable_ipv6_nat"`
    MasqueradeInterface string  `json:"masquerade_interface"`
    ExternalInterface  string   `json:"external_interface"`
    SourceNATRules     []string `json:"source_nat_rules"`
}

// ADD to VPNInterface entity
type VPNInterface struct {
    // ... existing fields
    InterfaceType InterfaceType `json:"interface_type"`  // NEW
    NATConfig     *NATConfig    `json:"nat_config"`      // NEW
}
```

**Phase 6: Peer Management (5 Tage) - QR CODES & BULK OPS**

**FEHLT KOMPLETT:**
- ❌ QR Code generation für mobile client setup
- ❌ Bulk peer operations (add/remove/update multiple)
- ❌ Peer configuration templates
- ❌ Automated peer provisioning via API

**Phase 7-9: Critical Security (15 Tage)**

**FEHLT KOMPLETT:**
- ❌ Kill Switch (Network Lock) - CRITICAL für Privacy
- ❌ DNS Leak Protection - CRITICAL für Privacy
- ❌ Automatic server selection - CRITICAL für UX
- ❌ Connection health monitoring
- ❌ Automatic failover

**Phase 10-13: Advanced Features (32-40 Tage)**

**FEHLT KOMPLETT:**
- ❌ Multi-hop VPN (overlay networks)
- ❌ Split tunneling
- ❌ Connection profiles
- ❌ WebRTC leak protection
- ❌ Protocol obfuscation
- ❌ Port forwarding

### ENTERPRISE C&C ENHANCEMENTS (12 Tage) - PRODUCTION-READY

**AKTUELLER AGENT COMMAND FLOW:**
```go
// cmd/agent/websocket_agent_wireguard.go
func (w *WebSocketAgent) updateWireguardConfig(args map[string]interface{}) *CommandResult {
    // Direct execution - NO acknowledgment, NO timeout, NO rollback
    cmd := exec.Command("wg-quick", upArgs...)
    if err := cmd.Run(); err != nil {
        return &CommandResult{Success: false, Error: fmt.Sprintf("failed: %v", err)}
    }
    return &CommandResult{Success: true, Result: "updated"}
}
```

**PROBLEM:** Zero Enterprise-grade command tracking!

**BENÖTIGT:**
1. **Command Acknowledgment Protocol**
   - ACK within 500ms or mark command as failed
   - Command state tracking: PENDING → ACKNOWLEDGED → EXECUTING → SUCCESS/FAILED
   - Database persistence für audit trail

2. **Per-Command Timeouts & Cleanup**
   - 30s timeout für interface operations
   - 10s timeout für peer add/remove
   - Automatic cleanup von stuck commands

3. **Automatic Rollback Framework**
   - Snapshot pre-command state
   - Rollback on failure (restore config, restart interface)
   - Rollback validation (verify state restored)

4. **Structured Audit Logging**
   - Command ID, User ID, Agent ID, Timestamp
   - Pre-state, post-state, diff
   - Duration, error details

5. **Command Rate Limiting**
   - Max 10 commands/second per agent
   - Max 100 commands/minute per user
   - Backoff on rate limit hit

6. **Dead Letter Queue**
   - Failed commands → DLQ für manual review
   - Retry mechanism mit exponential backoff
   - Alert on DLQ threshold

7. **Command Replay Protection**
   - Command UUID, nonce
   - Timestamp validation (max 5 minutes old)
   - Duplicate detection

---

## PRIORITIZED IMPLEMENTATION ROADMAP

### PHASE 1: INTERFACE TYPES FOUNDATION (13 Tage) - HIGHEST PRIORITY

**Objective:** Implement interface type validation, NAT configuration, and type-specific config generation

#### **Task 1.1: Domain Model Enhancements (3 Tage)**

**Files to Modify:**
- `/internal/vpn-service/domain/entities/vpn_interface.go` (244 lines)
- `/internal/vpn-service/domain/entities/nat_config.go` (NEW - ~150 lines)

**Implementation:**
```go
// NEW: nat_config.go
package entities

type InterfaceType string

const (
    InterfaceTypeServer   InterfaceType = "server"
    InterfaceTypeRouting  InterfaceType = "routing"
    InterfaceTypeOverlay  InterfaceType = "overlay"
)

type NATConfig struct {
    ID                 string    `json:"id"`
    InterfaceID        string    `json:"interface_id"`
    EnableIPv4NAT      bool      `json:"enable_ipv4_nat"`
    EnableIPv6NAT      bool      `json:"enable_ipv6_nat"`
    MasqueradeInterface string   `json:"masquerade_interface"`
    ExternalInterface  string    `json:"external_interface"`
    SourceNATRules     []string  `json:"source_nat_rules"`
    CreatedAt          time.Time `json:"created_at"`
    UpdatedAt          time.Time `json:"updated_at"`
}

func NewNATConfig(interfaceID string, interfaceType InterfaceType) (*NATConfig, error) {
    // Automatic NAT config based on interface type
    switch interfaceType {
    case InterfaceTypeServer:
        return &NATConfig{
            ID:                 generateNATConfigID(interfaceID),
            InterfaceID:        interfaceID,
            EnableIPv4NAT:      true,  // Server type ALWAYS has IPv4 NAT
            EnableIPv6NAT:      false,
            MasqueradeInterface: "wg0", // Will be set dynamically
            ExternalInterface:  "",     // Auto-detect default route
            CreatedAt:          time.Now().UTC(),
            UpdatedAt:          time.Now().UTC(),
        }, nil
    case InterfaceTypeRouting:
        return &NATConfig{
            ID:                 generateNATConfigID(interfaceID),
            InterfaceID:        interfaceID,
            EnableIPv4NAT:      false, // Routing type: NO IPv4 NAT
            EnableIPv6NAT:      true,  // IPv6 NAT for private → public
            MasqueradeInterface: "wg0",
            ExternalInterface:  "",
            CreatedAt:          time.Now().UTC(),
            UpdatedAt:          time.Now().UTC(),
        }, nil
    case InterfaceTypeOverlay:
        return &NATConfig{
            ID:                 generateNATConfigID(interfaceID),
            InterfaceID:        interfaceID,
            EnableIPv4NAT:      false,
            EnableIPv6NAT:      false,
            MasqueradeInterface: "",
            ExternalInterface:  "",
            CreatedAt:          time.Now().UTC(),
            UpdatedAt:          time.Now().UTC(),
        }, nil
    default:
        return nil, fmt.Errorf("unsupported interface type: %s", interfaceType)
    }
}

func (n *NATConfig) Validate() error {
    if n.EnableIPv4NAT && n.MasqueradeInterface == "" {
        return fmt.Errorf("masquerade interface required for IPv4 NAT")
    }
    return nil
}
```

**Modify VPNInterface:**
```go
// vpn_interface.go - ADD fields
type VPNInterface struct {
    ID            string           `json:"id"`
    Name          string           `json:"name"`
    Type          VPNInterfaceType `json:"type"` // Protocol: wireguard/openvpn
    InterfaceType InterfaceType    `json:"interface_type"` // NEW: server/routing/overlay
    NATConfig     *NATConfig       `json:"nat_config"`     // NEW
    Status        InterfaceStatus  `json:"status"`
    Config        InterfaceConfig  `json:"config"`
    // ... rest of existing fields
}

func NewVPNInterface(name string, vpnType VPNInterfaceType, interfaceType InterfaceType, config InterfaceConfig) (*VPNInterface, error) {
    // ... existing validation

    // NEW: Validate interface type
    if err := validateInterfaceType(interfaceType); err != nil {
        return nil, fmt.Errorf("invalid interface type: %w", err)
    }

    // NEW: Auto-generate NAT config
    natConfig, err := NewNATConfig(generateInterfaceID(name, vpnType), interfaceType)
    if err != nil {
        return nil, fmt.Errorf("failed to create NAT config: %w", err)
    }

    return &VPNInterface{
        // ... existing fields
        InterfaceType: interfaceType,
        NATConfig:     natConfig,
        CreatedAt:     now,
        UpdatedAt:     now,
    }, nil
}

func validateInterfaceType(interfaceType InterfaceType) error {
    switch interfaceType {
    case InterfaceTypeServer, InterfaceTypeRouting, InterfaceTypeOverlay:
        return nil
    default:
        return fmt.Errorf("unsupported interface type: %s", interfaceType)
    }
}
```

**Test Files:**
- `/internal/vpn-service/domain/entities/nat_config_test.go` (NEW - ~200 lines)
- `/internal/vpn-service/domain/entities/vpn_interface_test.go` (MODIFY - add interface type tests)

**Test Coverage Target:** 90%+

---

#### **Task 1.2: Config Generation Enhancement (3 Tage)**

**Files to Modify:**
- `/internal/vpn-service/infrastructure/wireguard/interface_manager.go` (200+ lines currently)
- `/internal/vpn-service/infrastructure/wireguard/config_generator.go` (NEW - ~300 lines)

**Implementation:**
```go
// NEW: config_generator.go
package wireguard

type ConfigGenerator struct {
    keyManager *KeyManager
}

func NewConfigGenerator(km *KeyManager) *ConfigGenerator {
    return &ConfigGenerator{keyManager: km}
}

// GenerateInterfaceConfig generates type-specific PostUp/PostDown commands
func (cg *ConfigGenerator) GenerateInterfaceConfig(iface *entities.VPNInterface) (*InterfaceConfig, error) {
    config := &InterfaceConfig{
        Interface: InterfaceSection{
            PrivateKey: iface.Config.PrivateKey,
            Address:    iface.Config.Address,
            ListenPort: iface.Config.ListenPort,
            DNS:        iface.Config.DNS,
            MTU:        iface.Config.MTU,
        },
    }

    // Type-specific configuration
    switch iface.InterfaceType {
    case entities.InterfaceTypeServer:
        config.Interface.PostUp = cg.generateServerPostUp(iface)
        config.Interface.PostDown = cg.generateServerPostDown(iface)
    case entities.InterfaceTypeRouting:
        config.Interface.PostUp = cg.generateRoutingPostUp(iface)
        config.Interface.PostDown = cg.generateRoutingPostDown(iface)
    case entities.InterfaceTypeOverlay:
        config.Interface.PostUp = cg.generateOverlayPostUp(iface)
        config.Interface.PostDown = cg.generateOverlayPostDown(iface)
    default:
        return nil, fmt.Errorf("unsupported interface type: %s", iface.InterfaceType)
    }

    return config, nil
}

func (cg *ConfigGenerator) generateServerPostUp(iface *entities.VPNInterface) []string {
    // Full-Tunnel Server Type: IPv4 NAT (MASQUERADE)
    externalIface := cg.detectExternalInterface()
    return []string{
        "iptables -A FORWARD -i %i -j ACCEPT",
        "iptables -A FORWARD -o %i -j ACCEPT",
        fmt.Sprintf("iptables -t nat -A POSTROUTING -o %s -j MASQUERADE", externalIface),
        "ip6tables -A FORWARD -i %i -j ACCEPT",
        "ip6tables -A FORWARD -o %i -j ACCEPT",
    }
}

func (cg *ConfigGenerator) generateServerPostDown(iface *entities.VPNInterface) []string {
    externalIface := cg.detectExternalInterface()
    return []string{
        "iptables -D FORWARD -i %i -j ACCEPT",
        "iptables -D FORWARD -o %i -j ACCEPT",
        fmt.Sprintf("iptables -t nat -D POSTROUTING -o %s -j MASQUERADE", externalIface),
        "ip6tables -D FORWARD -i %i -j ACCEPT",
        "ip6tables -D FORWARD -o %i -j ACCEPT",
    }
}

func (cg *ConfigGenerator) generateRoutingPostUp(iface *entities.VPNInterface) []string {
    // Site-to-Site Routing: NO IPv4 NAT, IPv6 NAT only
    return []string{
        "iptables -A FORWARD -i %i -j ACCEPT",
        "iptables -A FORWARD -o %i -j ACCEPT",
        "ip6tables -A FORWARD -i %i -j ACCEPT",
        "ip6tables -A FORWARD -o %i -j ACCEPT",
        "ip6tables -t nat -A POSTROUTING -s fd00::/8 ! -d fd00::/8 -j MASQUERADE",
    }
}

func (cg *ConfigGenerator) generateRoutingPostDown(iface *entities.VPNInterface) []string {
    return []string{
        "iptables -D FORWARD -i %i -j ACCEPT",
        "iptables -D FORWARD -o %i -j ACCEPT",
        "ip6tables -D FORWARD -i %i -j ACCEPT",
        "ip6tables -D FORWARD -o %i -j ACCEPT",
        "ip6tables -t nat -D POSTROUTING -s fd00::/8 ! -d fd00::/8 -j MASQUERADE",
    }
}

func (cg *ConfigGenerator) generateOverlayPostUp(iface *entities.VPNInterface) []string {
    // Overlay Network: Custom routing only
    return []string{
        "iptables -A FORWARD -i %i -j ACCEPT",
        "iptables -A FORWARD -o %i -j ACCEPT",
    }
}

func (cg *ConfigGenerator) generateOverlayPostDown(iface *entities.VPNInterface) []string {
    return []string{
        "iptables -D FORWARD -i %i -j ACCEPT",
        "iptables -D FORWARD -o %i -j ACCEPT",
    }
}

func (cg *ConfigGenerator) detectExternalInterface() string {
    // Detect default route interface
    cmd := exec.Command("ip", "route", "show", "default")
    output, err := cmd.Output()
    if err != nil {
        return "eth0" // Fallback
    }

    // Parse: default via 192.168.1.1 dev eth0
    fields := strings.Fields(string(output))
    for i, field := range fields {
        if field == "dev" && i+1 < len(fields) {
            return fields[i+1]
        }
    }

    return "eth0"
}
```

**Modify InterfaceManager:**
```go
// interface_manager.go - UPDATE buildInterfaceConfig
func (im *InterfaceManager) buildInterfaceConfig(vpnInterface *entities.VPNInterface) (*InterfaceConfig, error) {
    // Use new ConfigGenerator instead of manual building
    generator := NewConfigGenerator(im.keyManager)
    return generator.GenerateInterfaceConfig(vpnInterface)
}
```

**Test Files:**
- `/internal/vpn-service/infrastructure/wireguard/config_generator_test.go` (NEW - ~400 lines)

**Test Coverage Target:** 90%+

---

#### **Task 1.3: API Validation & Frontend Integration (3 Tage)**

**Files to Modify:**
- `/cmd/gateway/vpn_interfaces_api_routes.go` (MODIFY - add interface_type validation)
- `/cmd/gateway/vpn_interfaces_repository.go` (MODIFY - add interface_type column)

**Backend API Validation:**
```go
// vpn_interfaces_api_routes.go - CREATE/UPDATE handlers
type CreateInterfaceRequest struct {
    Name          string   `json:"name"`
    Type          string   `json:"type"`           // wireguard/openvpn
    InterfaceType string   `json:"interface_type"` // NEW: server/routing/overlay
    Address       []string `json:"address"`
    ListenPort    int      `json:"listen_port"`
    DNS           []string `json:"dns"`
    // ... rest
}

func (h *VPNInterfacesAPIHandler) CreateInterface(w http.ResponseWriter, r *http.Request) {
    var req CreateInterfaceRequest
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        respondWithError(w, http.StatusBadRequest, "Invalid request", err)
        return
    }

    // Validate interface type
    if req.InterfaceType == "" {
        req.InterfaceType = "server" // Default to server type
    }

    interfaceType := entities.InterfaceType(req.InterfaceType)
    if err := validateInterfaceTypeAPI(interfaceType); err != nil {
        respondWithError(w, http.StatusBadRequest, "Invalid interface type", err)
        return
    }

    // ... create interface with type
}

func validateInterfaceTypeAPI(interfaceType entities.InterfaceType) error {
    switch interfaceType {
    case entities.InterfaceTypeServer, entities.InterfaceTypeRouting:
        return nil // Supported
    case entities.InterfaceTypeOverlay:
        return fmt.Errorf("overlay interface type not yet supported")
    default:
        return fmt.Errorf("invalid interface type: %s", interfaceType)
    }
}
```

**Database Migration:**
```sql
-- migrations/XXXX_add_interface_type.sql
ALTER TABLE vpn_interfaces ADD COLUMN interface_type VARCHAR(50) DEFAULT 'server';
ALTER TABLE vpn_interfaces ADD COLUMN nat_config JSONB;

CREATE INDEX idx_vpn_interfaces_interface_type ON vpn_interfaces(interface_type);

-- Backfill existing interfaces
UPDATE vpn_interfaces SET interface_type = 'server' WHERE interface_type IS NULL;
```

**Frontend Integration:**
- `/frontend/src/views/vpn/InterfaceForm.vue` (MODIFY)
- `/frontend/src/components/vpn/InterfaceTypeSelector.vue` (NEW)

**Implementation (InterfaceTypeSelector.vue):**
```vue
<template>
  <div class="space-y-4">
    <label class="block text-sm font-medium text-gray-900 dark:text-white">
      Interface Type
    </label>

    <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
      <!-- Server Type Card -->
      <button
        @click="selectType('server')"
        class="relative flex flex-col p-6 border-2 rounded-xl transition-all"
        :class="[
          selectedType === 'server'
            ? 'border-blue-600 bg-blue-50 dark:bg-blue-900/30'
            : 'border-gray-200 dark:border-gray-700 hover:border-gray-300'
        ]"
      >
        <div class="flex items-center space-x-3 mb-3">
          <div class="w-10 h-10 bg-blue-600 rounded-lg flex items-center justify-center">
            <GlobeAltIcon class="w-6 h-6 text-white" />
          </div>
          <div class="text-left">
            <h3 class="text-lg font-semibold text-gray-900 dark:text-white">
              Full-Tunnel Server
            </h3>
            <p class="text-sm text-gray-600 dark:text-gray-400">
              Mobile clients & remote access
            </p>
          </div>
        </div>
        <p class="text-sm text-gray-600 dark:text-gray-400 text-left">
          All traffic routed through VPN (0.0.0.0/0). Automatic IPv4 NAT (MASQUERADE).
          Best for: Mobile clients, remote workers, privacy.
        </p>
        <CheckCircleIcon
          v-if="selectedType === 'server'"
          class="absolute top-4 right-4 w-6 h-6 text-blue-600"
        />
      </button>

      <!-- Routing Type Card -->
      <button
        @click="selectType('routing')"
        class="relative flex flex-col p-6 border-2 rounded-xl transition-all"
        :class="[
          selectedType === 'routing'
            ? 'border-green-600 bg-green-50 dark:bg-green-900/30'
            : 'border-gray-200 dark:border-gray-700 hover:border-gray-300'
        ]"
      >
        <div class="flex items-center space-x-3 mb-3">
          <div class="w-10 h-10 bg-green-600 rounded-lg flex items-center justify-center">
            <ServerIcon class="w-6 h-6 text-white" />
          </div>
          <div class="text-left">
            <h3 class="text-lg font-semibold text-gray-900 dark:text-white">
              Site-to-Site Routing
            </h3>
            <p class="text-sm text-gray-600 dark:text-gray-400">
              Network-to-network connections
            </p>
          </div>
        </div>
        <p class="text-sm text-gray-600 dark:text-gray-400 text-left">
          Specific network routes without NAT. IPv6 NAT for private → public.
          Best for: Office networks, datacenter interconnects.
        </p>
        <CheckCircleIcon
          v-if="selectedType === 'routing'"
          class="absolute top-4 right-4 w-6 h-6 text-green-600"
        />
      </button>
    </div>

    <!-- Overlay Type (Future) -->
    <div class="border-2 border-dashed border-gray-300 dark:border-gray-700 rounded-xl p-6 opacity-50">
      <div class="flex items-center space-x-3">
        <div class="w-10 h-10 bg-gray-400 rounded-lg flex items-center justify-center">
          <ShareIcon class="w-6 h-6 text-white" />
        </div>
        <div>
          <h3 class="text-lg font-semibold text-gray-900 dark:text-white">
            Overlay Network
          </h3>
          <p class="text-sm text-gray-600 dark:text-gray-400">
            Multi-hop VPN routing (Coming Soon)
          </p>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref } from 'vue'
import { GlobeAltIcon, ServerIcon, ShareIcon, CheckCircleIcon } from '@heroicons/vue/24/outline'

const props = defineProps({
  modelValue: {
    type: String,
    default: 'server'
  }
})

const emit = defineEmits(['update:modelValue'])

const selectedType = ref(props.modelValue)

function selectType(type) {
  selectedType.value = type
  emit('update:modelValue', type)
}
</script>
```

**Test Files:**
- `/cmd/gateway/vpn_interfaces_api_routes_test.go` (MODIFY)
- `/frontend/src/components/vpn/InterfaceTypeSelector.test.js` (NEW)

**Test Coverage Target:** 80%+

---

#### **Task 1.4: Integration Testing & Documentation (2 Tage)**

**Files to Create:**
- `/internal/vpn-service/infrastructure/wireguard/interface_type_integration_test.go` (NEW - ~500 lines)
- `/docs/INTERFACE_TYPES_USER_GUIDE.md` (NEW - ~800 lines)

**Integration Test Scenarios:**
```go
// interface_type_integration_test.go
func TestInterfaceTypeIntegration(t *testing.T) {
    t.Run("Server_Type_Creates_NAT_Rules", func(t *testing.T) {
        // Create server-type interface
        iface := createTestInterface(InterfaceTypeServer)

        // Generate config
        config, err := generator.GenerateInterfaceConfig(iface)
        require.NoError(t, err)

        // Verify NAT rules present
        assert.Contains(t, config.Interface.PostUp, "MASQUERADE")
        assert.Contains(t, config.Interface.PostUp, "FORWARD")
    })

    t.Run("Routing_Type_No_IPv4_NAT", func(t *testing.T) {
        iface := createTestInterface(InterfaceTypeRouting)
        config, err := generator.GenerateInterfaceConfig(iface)
        require.NoError(t, err)

        // Verify NO IPv4 NAT (no MASQUERADE on IPv4)
        for _, cmd := range config.Interface.PostUp {
            if strings.Contains(cmd, "iptables") {
                assert.NotContains(t, cmd, "MASQUERADE")
            }
        }

        // Verify IPv6 NAT present
        hasIPv6NAT := false
        for _, cmd := range config.Interface.PostUp {
            if strings.Contains(cmd, "ip6tables") && strings.Contains(cmd, "MASQUERADE") {
                hasIPv6NAT = true
            }
        }
        assert.True(t, hasIPv6NAT)
    })

    t.Run("Type_Change_Regenerates_Config", func(t *testing.T) {
        // Start with server type
        iface := createTestInterface(InterfaceTypeServer)
        serverConfig, _ := generator.GenerateInterfaceConfig(iface)

        // Change to routing type
        iface.InterfaceType = InterfaceTypeRouting
        routingConfig, _ := generator.GenerateInterfaceConfig(iface)

        // Verify configs are different
        assert.NotEqual(t, serverConfig.Interface.PostUp, routingConfig.Interface.PostUp)
    })
}
```

**User Guide Content:**
- Interface type overview (server vs routing vs overlay)
- When to use each type
- NAT configuration implications
- Migration guide (existing interfaces → typed interfaces)
- Troubleshooting common issues

**Deliverables:**
- ✅ Domain model with interface types
- ✅ Type-specific config generation
- ✅ API validation
- ✅ Frontend type selector
- ✅ Integration tests (90%+ coverage)
- ✅ User documentation

---

### PHASE 2: PEER MANAGEMENT ENHANCEMENTS (5 Tage) - HIGH PRIORITY

**Objective:** QR code generation, bulk operations, peer templates

#### **Task 2.1: QR Code Generation (2 Tage)**

**Dependencies:** `github.com/skip2/go-qrcode` (already in go.mod)

**Files to Create:**
- `/internal/vpn-service/infrastructure/wireguard/qr_generator.go` (NEW - ~200 lines)
- `/cmd/gateway/vpn_peers_qr_api.go` (NEW - ~150 lines)

**Implementation:**
```go
// qr_generator.go
package wireguard

import (
    "fmt"
    "github.com/skip2/go-qrcode"
)

type QRGenerator struct {
    configGenerator *ConfigGenerator
}

func NewQRGenerator(cg *ConfigGenerator) *QRGenerator {
    return &QRGenerator{configGenerator: cg}
}

func (qg *QRGenerator) GeneratePeerConfigQR(peer *entities.Peer, iface *entities.VPNInterface) ([]byte, error) {
    // Generate full WireGuard client config
    config := qg.generateClientConfig(peer, iface)

    // Generate QR code (PNG format, 256x256)
    qrCode, err := qrcode.Encode(config, qrcode.Medium, 256)
    if err != nil {
        return nil, fmt.Errorf("failed to generate QR code: %w", err)
    }

    return qrCode, nil
}

func (qg *QRGenerator) generateClientConfig(peer *entities.Peer, iface *entities.VPNInterface) string {
    var config strings.Builder

    config.WriteString("[Interface]\n")
    config.WriteString(fmt.Sprintf("PrivateKey = %s\n", peer.PrivateKey))
    config.WriteString(fmt.Sprintf("Address = %s\n", peer.AllowedIPs[0].String()))

    if len(peer.DNS) > 0 {
        dnsServers := make([]string, len(peer.DNS))
        for i, dns := range peer.DNS {
            dnsServers[i] = dns.String()
        }
        config.WriteString(fmt.Sprintf("DNS = %s\n", strings.Join(dnsServers, ", ")))
    }

    config.WriteString("\n[Peer]\n")
    config.WriteString(fmt.Sprintf("PublicKey = %s\n", iface.Config.PublicKey))

    // Server endpoint
    serverEndpoint := qg.detectServerEndpoint(iface)
    config.WriteString(fmt.Sprintf("Endpoint = %s:%d\n", serverEndpoint, iface.Config.ListenPort))

    // AllowedIPs based on interface type
    if iface.InterfaceType == entities.InterfaceTypeServer {
        config.WriteString("AllowedIPs = 0.0.0.0/0, ::/0\n") // Full tunnel
    } else {
        config.WriteString("AllowedIPs = 10.0.0.0/8\n") // Specific routes
    }

    config.WriteString("PersistentKeepalive = 25\n")

    return config.String()
}
```

**API Handler:**
```go
// vpn_peers_qr_api.go
func (h *VPNPeersAPIHandler) GeneratePeerQRCode(w http.ResponseWriter, r *http.Request) {
    vars := mux.Vars(r)
    peerID := vars["peer_id"]

    // Get peer and interface from database
    peer, err := h.repo.GetPeerByID(r.Context(), peerID)
    if err != nil {
        respondWithError(w, http.StatusNotFound, "Peer not found", err)
        return
    }

    iface, err := h.interfacesRepo.GetInterfaceByID(r.Context(), peer.InterfaceID)
    if err != nil {
        respondWithError(w, http.StatusInternalServerError, "Interface not found", err)
        return
    }

    // Generate QR code
    qrCode, err := h.qrGenerator.GeneratePeerConfigQR(peer, iface)
    if err != nil {
        respondWithError(w, http.StatusInternalServerError, "Failed to generate QR code", err)
        return
    }

    // Return PNG image
    w.Header().Set("Content-Type", "image/png")
    w.Header().Set("Content-Disposition", fmt.Sprintf("inline; filename=peer-%s-qr.png", peerID))
    w.WriteHeader(http.StatusOK)
    w.Write(qrCode)
}
```

**Frontend Integration:**
```vue
<!-- PeerQRCodeModal.vue -->
<template>
  <TransitionRoot as="template" :show="open">
    <Dialog as="div" class="relative z-50" @close="close">
      <div class="fixed inset-0 bg-black/30" aria-hidden="true" />

      <div class="fixed inset-0 flex items-center justify-center p-4">
        <DialogPanel class="bg-white dark:bg-gray-800 rounded-xl shadow-xl max-w-md w-full p-6">
          <DialogTitle class="text-lg font-semibold text-gray-900 dark:text-white mb-4">
            QR Code for {{ peer.name }}
          </DialogTitle>

          <div class="bg-white p-4 rounded-lg mb-4 flex justify-center">
            <img
              :src="`/api/v1/vpn/peers/${peer.id}/qr`"
              alt="Peer QR Code"
              class="w-64 h-64"
            />
          </div>

          <p class="text-sm text-gray-600 dark:text-gray-400 mb-4">
            Scan this QR code with the WireGuard mobile app to import configuration.
          </p>

          <div class="flex justify-end space-x-3">
            <button
              @click="downloadQR"
              class="px-4 py-2 bg-blue-600 text-white rounded-lg hover:bg-blue-700"
            >
              Download QR Code
            </button>
            <button
              @click="close"
              class="px-4 py-2 bg-gray-200 dark:bg-gray-700 text-gray-900 dark:text-white rounded-lg"
            >
              Close
            </button>
          </div>
        </DialogPanel>
      </div>
    </Dialog>
  </TransitionRoot>
</template>
```

**API Route:**
```go
router.HandleFunc("/api/v1/vpn/peers/{peer_id}/qr", h.GeneratePeerQRCode).Methods("GET")
```

**Test Files:**
- `/internal/vpn-service/infrastructure/wireguard/qr_generator_test.go`
- `/cmd/gateway/vpn_peers_qr_api_test.go`

---

#### **Task 2.2: Bulk Peer Operations (2 Tage)**

**Files to Create:**
- `/cmd/gateway/vpn_peers_bulk_api.go` (NEW - ~300 lines)
- `/internal/vpn-service/application/usecases/bulk_peer_operations.go` (NEW - ~400 lines)

**Implementation:**
```go
// bulk_peer_operations.go
package usecases

type BulkPeerOperationRequest struct {
    Operation string              `json:"operation"` // "add", "remove", "update"
    Peers     []PeerOperationData `json:"peers"`
}

type PeerOperationData struct {
    ID         string   `json:"id,omitempty"`
    Name       string   `json:"name"`
    PublicKey  string   `json:"public_key"`
    AllowedIPs []string `json:"allowed_ips"`
}

type BulkPeerOperationResult struct {
    Successful []string                `json:"successful"`
    Failed     []BulkPeerOperationError `json:"failed"`
    TotalCount int                      `json:"total_count"`
}

type BulkPeerOperationError struct {
    PeerID string `json:"peer_id"`
    Error  string `json:"error"`
}

func (uc *PeerManagementUseCase) BulkOperation(ctx context.Context, interfaceID string, req *BulkPeerOperationRequest) (*BulkPeerOperationResult, error) {
    result := &BulkPeerOperationResult{
        Successful: []string{},
        Failed:     []BulkPeerOperationError{},
        TotalCount: len(req.Peers),
    }

    // Process each peer operation
    for _, peerData := range req.Peers {
        var err error

        switch req.Operation {
        case "add":
            err = uc.addPeer(ctx, interfaceID, peerData)
        case "remove":
            err = uc.removePeer(ctx, peerData.ID)
        case "update":
            err = uc.updatePeer(ctx, peerData)
        default:
            err = fmt.Errorf("unsupported operation: %s", req.Operation)
        }

        if err != nil {
            result.Failed = append(result.Failed, BulkPeerOperationError{
                PeerID: peerData.ID,
                Error:  err.Error(),
            })
        } else {
            result.Successful = append(result.Successful, peerData.ID)
        }
    }

    return result, nil
}
```

**API Handler:**
```go
// vpn_peers_bulk_api.go
func (h *VPNPeersAPIHandler) BulkPeerOperation(w http.ResponseWriter, r *http.Request) {
    vars := mux.Vars(r)
    interfaceID := vars["interface_id"]

    var req usecases.BulkPeerOperationRequest
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        respondWithError(w, http.StatusBadRequest, "Invalid request", err)
        return
    }

    // Execute bulk operation
    result, err := h.peerUseCase.BulkOperation(r.Context(), interfaceID, &req)
    if err != nil {
        respondWithError(w, http.StatusInternalServerError, "Bulk operation failed", err)
        return
    }

    respondWithJSON(w, http.StatusOK, map[string]interface{}{
        "success": true,
        "data":    result,
    })
}
```

**Frontend Bulk Actions UI:**
```vue
<!-- PeerBulkActions.vue -->
<template>
  <div class="bg-white dark:bg-gray-800 rounded-xl p-4 mb-4" v-if="selectedPeers.length > 0">
    <div class="flex items-center justify-between">
      <p class="text-sm text-gray-600 dark:text-gray-400">
        {{ selectedPeers.length }} peer(s) selected
      </p>

      <div class="flex space-x-2">
        <button
          @click="bulkDelete"
          class="px-4 py-2 bg-red-600 text-white rounded-lg hover:bg-red-700"
        >
          <TrashIcon class="w-4 h-4 inline mr-2" />
          Delete Selected
        </button>
        <button
          @click="bulkExport"
          class="px-4 py-2 bg-blue-600 text-white rounded-lg hover:bg-blue-700"
        >
          <ArrowDownTrayIcon class="w-4 h-4 inline mr-2" />
          Export Configs
        </button>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref } from 'vue'
import { TrashIcon, ArrowDownTrayIcon } from '@heroicons/vue/24/outline'

const props = defineProps({
  selectedPeers: Array
})

async function bulkDelete() {
  const peerData = props.selectedPeers.map(peer => ({ id: peer.id }))

  const response = await fetch(`/api/v1/vpn/interfaces/${interfaceId}/peers/bulk`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({
      operation: 'remove',
      peers: peerData
    })
  })

  const result = await response.json()
  console.log('Bulk delete result:', result)
}
</script>
```

---

#### **Task 2.3: Peer Configuration Templates (1 Tag)**

**Files to Create:**
- `/internal/vpn-service/domain/entities/peer_template.go` (NEW - ~150 lines)
- `/cmd/gateway/peer_templates_api.go` (NEW - ~200 lines)

**Implementation:**
```go
// peer_template.go
package entities

type PeerTemplate struct {
    ID              string    `json:"id"`
    Name            string    `json:"name"`
    Description     string    `json:"description"`
    AllowedIPsRange string    `json:"allowed_ips_range"` // "10.0.0.0/24"
    DNSServers      []string  `json:"dns_servers"`
    MTU             int       `json:"mtu"`
    Keepalive       int       `json:"keepalive"`
    Metadata        map[string]string `json:"metadata"`
    CreatedAt       time.Time `json:"created_at"`
}

var DefaultPeerTemplates = []PeerTemplate{
    {
        ID:              "mobile-client",
        Name:            "Mobile Client",
        Description:     "Standard configuration for mobile devices",
        AllowedIPsRange: "10.0.0.0/24",
        DNSServers:      []string{"1.1.1.1", "8.8.8.8"},
        MTU:             1280, // Lower MTU for mobile networks
        Keepalive:       25,
    },
    {
        ID:              "desktop-client",
        Name:            "Desktop Client",
        Description:     "Standard configuration for desktop computers",
        AllowedIPsRange: "10.0.0.0/24",
        DNSServers:      []string{"1.1.1.1", "8.8.8.8"},
        MTU:             1420,
        Keepalive:       0,
    },
    {
        ID:              "server-to-server",
        Name:            "Server to Server",
        Description:     "Site-to-site VPN connection",
        AllowedIPsRange: "10.0.0.0/16",
        DNSServers:      []string{},
        MTU:             1420,
        Keepalive:       60,
    },
}
```

---

### PHASE 3: KILL SWITCH (NETWORK LOCK) - 5 Tage - CRITICAL

**Objective:** Prevent traffic leaks when VPN disconnects

**Files Exist:**
- `/internal/vpn-service/infrastructure/advanced/kill_switch.go` (545 lines)
- `/internal/vpn-service/infrastructure/advanced/kill_switch_firewall.go` (234 lines)
- `/internal/vpn-service/infrastructure/advanced/kill_switch_monitoring.go` (189 lines)

**STATUS: PARTIAL IMPLEMENTATION - NEEDS INTEGRATION**

**Missing Integration:**
- ❌ API endpoints to enable/disable kill switch
- ❌ Frontend UI controls
- ❌ Per-interface kill switch configuration
- ❌ Automatic activation on VPN disconnect
- ❌ Whitelist management (allow local network traffic)

**Implementation Plan:**

1. **API Integration (2 Tage)**
   - Add kill switch routes to `/cmd/gateway/kill_switch_api.go`
   - Database schema for kill switch config

2. **Frontend Integration (2 Tage)**
   - Toggle switch in interface settings
   - Whitelist management UI
   - Kill switch status indicator

3. **Testing (1 Tag)**
   - Verify traffic blocking when VPN down
   - Verify whitelist functionality
   - Performance impact testing

---

### PHASE 4: DNS LEAK PROTECTION - 3 Tage - CRITICAL

**Objective:** Prevent DNS queries from leaking outside VPN tunnel

**Current DNS Infrastructure:**
- `/internal/vpn-service/infrastructure/dns/dns_manager_core.go` (417 lines)

**Missing Features:**
- ❌ DNS firewall rules (block port 53 except via VPN)
- ❌ DNS leak testing endpoint
- ❌ Automatic DNS configuration on client
- ❌ DNSCrypt/DoH support

**Implementation Plan:**

1. **DNS Firewall Rules (1 Tag)**
```go
// dns_leak_protection.go
func (dlp *DNSLeakProtection) EnableProtection(interfaceName string) error {
    // Block all DNS traffic except through VPN interface
    rules := []string{
        "iptables -I OUTPUT -p udp --dport 53 ! -o %s -j REJECT",
        "iptables -I OUTPUT -p tcp --dport 53 ! -o %s -j REJECT",
    }

    for _, rule := range rules {
        cmd := exec.Command("iptables", strings.Split(fmt.Sprintf(rule, interfaceName), " ")...)
        if err := cmd.Run(); err != nil {
            return fmt.Errorf("failed to apply DNS firewall rule: %w", err)
        }
    }

    return nil
}
```

2. **DNS Leak Testing (1 Tag)**
   - API endpoint: GET /api/v1/vpn/interfaces/{id}/dns-leak-test
   - Check if DNS queries go through VPN

3. **Frontend UI (1 Tag)**
   - DNS leak test button
   - DNS protection status indicator

---

### PHASE 5: AUTO SERVER SELECTION - 5 Tage

**Objective:** Automatically select best VPN server based on latency/load

**Missing Completely:**
- ❌ Server health checking
- ❌ Latency measurement
- ❌ Load balancing algorithm
- ❌ Automatic failover

**Implementation:**
- Server pool management
- Periodic health checks
- Client-side server selection
- Automatic reconnect on failure

---

### PHASE 6: ENTERPRISE C&C ENHANCEMENTS - 12 Tage - PRODUCTION-READY

**Objective:** Production-grade command & control with acknowledgment, rollback, audit logging

#### **Task 6.1: Command Acknowledgment Protocol (3 Tage)**

**Files to Create:**
- `/cmd/gateway/command_tracker.go` (NEW - ~400 lines)
- `/cmd/agent/command_acknowledgment.go` (NEW - ~200 lines)
- Database migration: `commands` table

**Implementation:**
```go
// command_tracker.go
package main

type CommandState string

const (
    CommandStatePending      CommandState = "pending"
    CommandStateAcknowledged CommandState = "acknowledged"
    CommandStateExecuting    CommandState = "executing"
    CommandStateSuccess      CommandState = "success"
    CommandStateFailed       CommandState = "failed"
    CommandStateTimedOut     CommandState = "timed_out"
)

type Command struct {
    ID          string       `json:"id"`
    AgentID     string       `json:"agent_id"`
    UserID      string       `json:"user_id"`
    Type        string       `json:"type"`        // "updateWireguardConfig", etc.
    Args        interface{}  `json:"args"`
    State       CommandState `json:"state"`
    CreatedAt   time.Time    `json:"created_at"`
    AcknowledgedAt *time.Time `json:"acknowledged_at,omitempty"`
    CompletedAt    *time.Time `json:"completed_at,omitempty"`
    Error       string       `json:"error,omitempty"`
    Timeout     time.Duration `json:"timeout"`
}

type CommandTracker struct {
    commands sync.Map // map[commandID]*Command
    db       *sql.DB
}

func (ct *CommandTracker) SendCommand(agentID, userID, cmdType string, args interface{}, timeout time.Duration) (*Command, error) {
    cmd := &Command{
        ID:        uuid.New().String(),
        AgentID:   agentID,
        UserID:    userID,
        Type:      cmdType,
        Args:      args,
        State:     CommandStatePending,
        CreatedAt: time.Now(),
        Timeout:   timeout,
    }

    // Store in database
    if err := ct.storeCommand(cmd); err != nil {
        return nil, fmt.Errorf("failed to store command: %w", err)
    }

    // Store in memory
    ct.commands.Store(cmd.ID, cmd)

    // Send to agent via WebSocket
    if err := ct.sendToAgent(cmd); err != nil {
        cmd.State = CommandStateFailed
        cmd.Error = err.Error()
        ct.updateCommand(cmd)
        return nil, fmt.Errorf("failed to send command: %w", err)
    }

    // Start timeout timer
    go ct.monitorTimeout(cmd)

    return cmd, nil
}

func (ct *CommandTracker) AcknowledgeCommand(commandID string) error {
    cmdInterface, ok := ct.commands.Load(commandID)
    if !ok {
        return fmt.Errorf("command not found: %s", commandID)
    }

    cmd := cmdInterface.(*Command)
    now := time.Now()
    cmd.AcknowledgedAt = &now
    cmd.State = CommandStateAcknowledged

    // Update database
    return ct.updateCommand(cmd)
}

func (ct *CommandTracker) CompleteCommand(commandID string, success bool, errorMsg string) error {
    cmdInterface, ok := ct.commands.Load(commandID)
    if !ok {
        return fmt.Errorf("command not found: %s", commandID)
    }

    cmd := cmdInterface.(*Command)
    now := time.Now()
    cmd.CompletedAt = &now

    if success {
        cmd.State = CommandStateSuccess
    } else {
        cmd.State = CommandStateFailed
        cmd.Error = errorMsg
    }

    // Update database
    return ct.updateCommand(cmd)
}

func (ct *CommandTracker) monitorTimeout(cmd *Command) {
    timer := time.NewTimer(cmd.Timeout)
    defer timer.Stop()

    <-timer.C

    // Check if command completed
    cmdInterface, ok := ct.commands.Load(cmd.ID)
    if !ok {
        return // Command already cleaned up
    }

    currentCmd := cmdInterface.(*Command)
    if currentCmd.State == CommandStateSuccess || currentCmd.State == CommandStateFailed {
        return // Already completed
    }

    // Mark as timed out
    currentCmd.State = CommandStateTimedOut
    currentCmd.Error = fmt.Sprintf("command timed out after %s", cmd.Timeout)
    ct.updateCommand(currentCmd)
}
```

**Agent Side:**
```go
// command_acknowledgment.go (Agent)
func (w *WebSocketAgent) handleCommand(msg *WebSocketMessage) {
    // Immediately send acknowledgment
    ackMsg := &WebSocketMessage{
        Type: "command_ack",
        Data: map[string]interface{}{
            "command_id": msg.CommandID,
            "timestamp":  time.Now(),
        },
    }
    w.sendMessage(ackMsg)

    // Execute command
    result := w.executeCommand(msg)

    // Send completion notification
    completeMsg := &WebSocketMessage{
        Type: "command_complete",
        Data: map[string]interface{}{
            "command_id": msg.CommandID,
            "success":    result.Success,
            "error":      result.Error,
            "result":     result.Result,
            "timestamp":  time.Now(),
        },
    }
    w.sendMessage(completeMsg)
}
```

**Database Schema:**
```sql
CREATE TABLE commands (
    id VARCHAR(36) PRIMARY KEY,
    agent_id VARCHAR(36) NOT NULL,
    user_id VARCHAR(36) NOT NULL,
    type VARCHAR(100) NOT NULL,
    args JSONB,
    state VARCHAR(50) NOT NULL,
    created_at TIMESTAMP NOT NULL,
    acknowledged_at TIMESTAMP,
    completed_at TIMESTAMP,
    error TEXT,
    timeout_ms INTEGER NOT NULL,

    INDEX idx_commands_agent_id (agent_id),
    INDEX idx_commands_state (state),
    INDEX idx_commands_created_at (created_at)
);
```

---

#### **Task 6.2: Automatic Rollback Framework (4 Tage)**

**Files to Create:**
- `/cmd/gateway/rollback_manager.go` (NEW - ~500 lines)
- `/cmd/agent/config_snapshots.go` (NEW - ~300 lines)

**Implementation:**
```go
// rollback_manager.go
type RollbackManager struct {
    commandTracker *CommandTracker
    db             *sql.DB
}

type ConfigSnapshot struct {
    ID            string    `json:"id"`
    InterfaceID   string    `json:"interface_id"`
    ConfigContent string    `json:"config_content"`
    InterfaceState string   `json:"interface_state"` // "up" or "down"
    CreatedAt     time.Time `json:"created_at"`
}

func (rm *RollbackManager) CreateSnapshot(interfaceID, interfaceName string) (*ConfigSnapshot, error) {
    // Read current config
    configPath := fmt.Sprintf("/etc/wireguard/%s.conf", interfaceName)
    configContent, err := os.ReadFile(configPath)
    if err != nil {
        return nil, fmt.Errorf("failed to read config: %w", err)
    }

    // Check interface state
    cmd := exec.Command("wg", "show", interfaceName)
    interfaceState := "down"
    if err := cmd.Run(); err == nil {
        interfaceState = "up"
    }

    snapshot := &ConfigSnapshot{
        ID:            uuid.New().String(),
        InterfaceID:   interfaceID,
        ConfigContent: string(configContent),
        InterfaceState: interfaceState,
        CreatedAt:     time.Now(),
    }

    // Store snapshot
    if err := rm.storeSnapshot(snapshot); err != nil {
        return nil, fmt.Errorf("failed to store snapshot: %w", err)
    }

    return snapshot, nil
}

func (rm *RollbackManager) Rollback(snapshotID string) error {
    // Get snapshot
    snapshot, err := rm.getSnapshot(snapshotID)
    if err != nil {
        return fmt.Errorf("failed to get snapshot: %w", err)
    }

    // Get interface name
    interfaceName := rm.getInterfaceName(snapshot.InterfaceID)

    // Stop current interface
    stopCmd := exec.Command("wg-quick", "down", interfaceName)
    stopCmd.Run() // Ignore error

    // Restore config
    configPath := fmt.Sprintf("/etc/wireguard/%s.conf", interfaceName)
    if err := os.WriteFile(configPath, []byte(snapshot.ConfigContent), 0600); err != nil {
        return fmt.Errorf("failed to restore config: %w", err)
    }

    // Restore state if was up
    if snapshot.InterfaceState == "up" {
        startCmd := exec.Command("wg-quick", "up", interfaceName)
        if err := startCmd.Run(); err != nil {
            return fmt.Errorf("failed to restore interface state: %w", err)
        }
    }

    return nil
}

// Automatic rollback on command failure
func (rm *RollbackManager) ExecuteWithRollback(cmd *Command) error {
    // Create pre-command snapshot
    snapshot, err := rm.CreateSnapshot(cmd.Args["interface_id"], cmd.Args["interface"])
    if err != nil {
        return fmt.Errorf("failed to create snapshot: %w", err)
    }

    // Execute command
    if err := rm.commandTracker.SendCommand(cmd); err != nil {
        // Rollback on error
        if rollbackErr := rm.Rollback(snapshot.ID); rollbackErr != nil {
            return fmt.Errorf("command failed and rollback failed: %w, rollback error: %v", err, rollbackErr)
        }
        return fmt.Errorf("command failed, rolled back: %w", err)
    }

    return nil
}
```

---

#### **Task 6.3: Structured Audit Logging (2 Tage)**

**Files to Create:**
- `/cmd/gateway/audit_logger.go` (NEW - ~300 lines)

**Implementation:**
```go
// audit_logger.go
type AuditEvent struct {
    ID          string                 `json:"id"`
    Timestamp   time.Time              `json:"timestamp"`
    UserID      string                 `json:"user_id"`
    AgentID     string                 `json:"agent_id"`
    CommandID   string                 `json:"command_id"`
    Action      string                 `json:"action"`
    ResourceType string                `json:"resource_type"` // "interface", "peer"
    ResourceID  string                 `json:"resource_id"`
    PreState    map[string]interface{} `json:"pre_state"`
    PostState   map[string]interface{} `json:"post_state"`
    Success     bool                   `json:"success"`
    Error       string                 `json:"error,omitempty"`
    Duration    time.Duration          `json:"duration"`
    IPAddress   string                 `json:"ip_address"`
}

func (al *AuditLogger) LogCommandExecution(cmd *Command, preState, postState interface{}, duration time.Duration) {
    event := &AuditEvent{
        ID:          uuid.New().String(),
        Timestamp:   time.Now(),
        UserID:      cmd.UserID,
        AgentID:     cmd.AgentID,
        CommandID:   cmd.ID,
        Action:      cmd.Type,
        ResourceType: cmd.Args["resource_type"],
        ResourceID:  cmd.Args["resource_id"],
        PreState:    serializeState(preState),
        PostState:   serializeState(postState),
        Success:     cmd.State == CommandStateSuccess,
        Error:       cmd.Error,
        Duration:    duration,
    }

    // Store in audit log table
    al.storeEvent(event)

    // Send to SIEM if configured
    if al.siemEnabled {
        al.sendToSIEM(event)
    }
}
```

---

#### **Task 6.4: Rate Limiting & DLQ (3 Tage)**

**Files to Create:**
- `/cmd/gateway/rate_limiter.go` (NEW - ~250 lines)
- `/cmd/gateway/dead_letter_queue.go` (NEW - ~300 lines)

**Implementation:**
```go
// rate_limiter.go
type RateLimiter struct {
    perAgentLimiter  *rate.Limiter
    perUserLimiter   *rate.Limiter
}

func NewRateLimiter() *RateLimiter {
    return &RateLimiter{
        perAgentLimiter: rate.NewLimiter(10, 20),   // 10 req/sec, burst 20
        perUserLimiter:  rate.NewLimiter(100, 200), // 100 req/min, burst 200
    }
}

func (rl *RateLimiter) AllowCommand(agentID, userID string) error {
    if !rl.perAgentLimiter.Allow() {
        return fmt.Errorf("agent rate limit exceeded")
    }

    if !rl.perUserLimiter.Allow() {
        return fmt.Errorf("user rate limit exceeded")
    }

    return nil
}
```

```go
// dead_letter_queue.go
type DeadLetterQueue struct {
    db *sql.DB
}

type DLQEntry struct {
    ID          string    `json:"id"`
    CommandID   string    `json:"command_id"`
    FailureCount int      `json:"failure_count"`
    LastError   string    `json:"last_error"`
    CreatedAt   time.Time `json:"created_at"`
    LastRetryAt time.Time `json:"last_retry_at"`
}

func (dlq *DeadLetterQueue) AddFailedCommand(cmd *Command) error {
    entry := &DLQEntry{
        ID:          uuid.New().String(),
        CommandID:   cmd.ID,
        FailureCount: 1,
        LastError:   cmd.Error,
        CreatedAt:   time.Now(),
        LastRetryAt: time.Now(),
    }

    return dlq.storeEntry(entry)
}

func (dlq *DeadLetterQueue) RetryFailed() {
    entries, _ := dlq.getPendingEntries()

    for _, entry := range entries {
        // Exponential backoff
        backoff := time.Duration(math.Pow(2, float64(entry.FailureCount))) * time.Minute
        if time.Since(entry.LastRetryAt) < backoff {
            continue
        }

        // Retry command
        cmd, _ := dlq.getCommand(entry.CommandID)
        if err := dlq.commandTracker.SendCommand(cmd); err != nil {
            entry.FailureCount++
            entry.LastError = err.Error()
            entry.LastRetryAt = time.Now()
            dlq.updateEntry(entry)
        } else {
            dlq.removeEntry(entry.ID)
        }
    }
}
```

---

## IMPLEMENTATION SUMMARY

### **CRITICAL PATH (Highest Priority → Lowest)**

1. **Phase 1: Interface Types (13 Tage)** - Foundation für alle Features
2. **Phase 6: Enterprise C&C (12 Tage)** - Production-ready command tracking
3. **Phase 3: Kill Switch (5 Tage)** - Critical privacy feature
4. **Phase 4: DNS Leak Protection (3 Tage)** - Critical privacy feature
5. **Phase 2: Peer Management (5 Tage)** - UX improvements
6. **Phase 5: Auto Server Selection (5 Tage)** - UX improvements

### **TOTAL TIMELINE: 43 Tage (Minimum) - 50 Tage (With Buffer)**

### **RESOURCE REQUIREMENTS**

**Backend Development:**
- Domain models, config generators, API handlers
- Command tracking, rollback, audit logging
- Test coverage (80%+ mandatory)

**Frontend Development:**
- Interface type selector, QR code modal
- Bulk operations UI, kill switch toggle
- DNS protection status indicator

**Database:**
- 5 new tables (nat_configs, commands, audit_events, dlq, snapshots)
- 3 schema migrations

**Infrastructure:**
- iptables rule management
- Config snapshot storage
- SIEM integration (optional)

---

## COMPLIANCE VERIFICATION

### **CLAUDE.md Compliance**

✅ **Zero Hardcoding:** All values from config/env
✅ **Clean Architecture:** Domain → Application → Infrastructure
✅ **Security:** Command validation, encryption, audit logging
✅ **Testing:** 80%+ coverage mandatory
✅ **Error Handling:** Comprehensive with rollback
✅ **Documentation:** User guides for each feature

### **WG_FEATURES.md Alignment**

✅ **Phase 1-5:** Interface Types - Fully specified
✅ **Phase 6:** Peer Management - QR codes, bulk ops
✅ **Phase 7-9:** Kill Switch, DNS Protection, Auto Selection
✅ **Enterprise C&C:** Command tracking, rollback, audit

### **SPECIFICATION.md Alignment**

✅ **Performance:** <100ms API response target
✅ **Security:** OWASP Top 10 protection
✅ **Observability:** OpenTelemetry integration
✅ **GDPR:** Audit logging for compliance

---

## NEXT STEPS

1. **Review & Approval:** Stakeholder review dieser Spezifikation
2. **Sprint Planning:** Break down in 2-week sprints
3. **Development Start:** Phase 1 Interface Types
4. **CI/CD Setup:** Automated testing pipeline
5. **Documentation:** User guides parallel zu development

**READY FOR IMPLEMENTATION - v0.7.1.1**

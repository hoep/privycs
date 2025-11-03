# WireGuard Advanced Features - Implementation Addendum

**Document Version:** 1.0.0
**Date:** 2025-11-03
**Status:** Feature Planning - Phases 10-13
**Parent Document:** IMPLEMENTATION_SUGGESTIONS_v0.7.1.1.md

---

## CRITICAL FEATURE MISS IDENTIFIED

Nach kritischem Review der WG_FEATURES.md wurde festgestellt, dass **Phase 10-13** (insgesamt 35-45 Tage) in der initialen Analyse nur kurz erwähnt, aber NICHT detailliert ausgearbeitet wurden.

**Diese Phasen sind ESSENTIAL für "Best-in-Class VPN" Status:**

---

## PHASE 10: OVERLAY NETWORKS - MULTI-HOP VPN (10-15 Tage)

**Priority:** HIGH
**Dependencies:** Phase 1-5 (Interface Types must be complete)
**Status:** Completely missing from initial analysis

### 10.1 Multi-Hop VPN (Double/Triple VPN) ⭐⭐⭐⭐

**Problem Statement:**
- Single VPN server knows both source (client IP) AND destination (websites visited)
- Privacy concern for high-security use cases (journalists, activists, whistleblowers)
- No layered encryption available
- Single point of compromise

**Solution Architecture:**

```yaml
MULTI_HOP_CONCEPT:
  two_hop_vpn:
    flow: "Client → VPN Server 1 → VPN Server 2 → Internet"
    privacy: "Server 1 knows client IP, Server 2 knows destination"
    latency_overhead: "+15-30ms per hop"
    use_case: "Standard privacy enhancement"

  three_hop_vpn:
    flow: "Client → Server 1 → Server 2 → Server 3 → Internet"
    privacy: "No single server knows both client IP AND destination"
    latency_overhead: "+30-60ms per hop"
    use_case: "Maximum privacy for high-risk scenarios"

  security_benefits:
    - "Layered encryption (WireGuard encrypts twice/thrice)"
    - "No single server can correlate traffic"
    - "Geographic diversity (servers in different jurisdictions)"
    - "Jurisdiction hopping for legal protection"
```

### Technical Implementation

#### 10.1.1 WireGuard Chaining Architecture

```go
// internal/vpn-service/domain/entities/multi_hop.go
package entities

type MultiHopChain struct {
    ID          string            `json:"id"`
    Name        string            `json:"name"`
    Description string            `json:"description"`
    Hops        []HopConfiguration `json:"hops"`
    Active      bool              `json:"active"`
    CreatedAt   time.Time         `json:"created_at"`
}

type HopConfiguration struct {
    Order         int    `json:"order"`        // 1, 2, 3
    InterfaceID   string `json:"interface_id"` // WireGuard interface for this hop
    ServerID      string `json:"server_id"`
    ServerAddress string `json:"server_address"`
    PublicKey     string `json:"public_key"`
    AllowedIPs    string `json:"allowed_ips"`  // 0.0.0.0/0 for intermediate hops
}

func NewMultiHopChain(name string, hops []HopConfiguration) (*MultiHopChain, error) {
    if len(hops) < 2 || len(hops) > 3 {
        return nil, fmt.Errorf("multi-hop chains must have 2-3 hops, got %d", len(hops))
    }

    // Validate hop ordering
    for i, hop := range hops {
        if hop.Order != i+1 {
            return nil, fmt.Errorf("hop ordering invalid at position %d", i)
        }
    }

    return &MultiHopChain{
        ID:          uuid.New().String(),
        Name:        name,
        Hops:        hops,
        Active:      false,
        CreatedAt:   time.Now(),
    }, nil
}
```

#### 10.1.2 Linked Interface Pairs

**Concept:** Create paired WireGuard interfaces where traffic flows through sequentially

```
┌──────────┐      ┌──────────┐      ┌──────────┐      ┌──────────┐
│  Client  │─────>│ Server 1 │─────>│ Server 2 │─────>│ Internet │
│  wg0     │      │ wg0→wg1  │      │ wg0→eth0 │      │          │
└──────────┘      └──────────┘      └──────────┘      └──────────┘
```

**Configuration:**

```ini
# Server 1 (Entry Node)
# wg0 - Client-facing interface
[Interface]
PrivateKey = <server1_private_key>
Address = 10.8.0.1/24
ListenPort = 51820

PostUp = iptables -A FORWARD -i %i -o wg1 -j ACCEPT
PostDown = iptables -D FORWARD -i %i -o wg1 -j ACCEPT

[Peer]  # Client
PublicKey = <client_public_key>
AllowedIPs = 10.8.0.2/32

# wg1 - Server 2 connection
[Interface]
PrivateKey = <server1_hop_private_key>
Address = 10.9.0.1/24

PostUp = iptables -t nat -A POSTROUTING -o %i -j MASQUERADE
PostDown = iptables -t nat -D POSTROUTING -o %i -j MASQUERADE

[Peer]  # Server 2
PublicKey = <server2_public_key>
Endpoint = server2.privycs.com:51821
AllowedIPs = 0.0.0.0/0
```

```ini
# Server 2 (Exit Node)
# wg0 - Server 1 connection
[Interface]
PrivateKey = <server2_private_key>
Address = 10.9.0.2/24
ListenPort = 51821

PostUp = iptables -A FORWARD -i %i -o eth0 -j ACCEPT
PostUp = iptables -t nat -A POSTROUTING -o eth0 -j MASQUERADE
PostDown = iptables -D FORWARD -i %i -o eth0 -j ACCEPT
PostDown = iptables -t nat -D POSTROUTING -o eth0 -j MASQUERADE

[Peer]  # Server 1
PublicKey = <server1_hop_public_key>
AllowedIPs = 10.8.0.0/24  # Allow traffic from Server 1's clients
```

#### 10.1.3 Multi-Hop Manager

```go
// internal/vpn-service/application/usecases/multi_hop_manager.go
package usecases

type MultiHopManager struct {
    interfaceRepo repositories.VPNInterfaceRepository
    configGen     *wireguard.ConfigGenerator
    agentManager  *AgentManager
}

func (m *MultiHopManager) CreateMultiHopChain(ctx context.Context, chain *entities.MultiHopChain) error {
    // 1. Validate chain configuration
    if err := m.validateChain(chain); err != nil {
        return fmt.Errorf("chain validation failed: %w", err)
    }

    // 2. Create WireGuard interfaces on each hop server
    for i, hop := range chain.Hops {
        interfaceConfig := m.generateHopInterfaceConfig(hop, i, len(chain.Hops))

        // Send command to agent to create interface
        cmd := &Command{
            Type: "wireguard_create_interface",
            Payload: interfaceConfig,
        }

        if err := m.agentManager.SendCommand(hop.ServerID, cmd); err != nil {
            // Rollback: Delete previously created interfaces
            m.rollbackChain(chain, i)
            return fmt.Errorf("failed to create interface on hop %d: %w", i+1, err)
        }
    }

    // 3. Configure routing between hops
    if err := m.configureChainRouting(chain); err != nil {
        m.rollbackChain(chain, len(chain.Hops))
        return fmt.Errorf("routing configuration failed: %w", err)
    }

    // 4. Store chain in database
    chain.Active = true
    return m.multiHopRepo.Create(ctx, chain)
}

func (m *MultiHopManager) generateHopInterfaceConfig(hop HopConfiguration, index, total int) *InterfaceConfig {
    // Entry node (index 0): Client-facing + next hop
    // Intermediate nodes: Previous hop + next hop
    // Exit node (last): Previous hop + internet

    isEntry := index == 0
    isExit := index == total-1

    config := &InterfaceConfig{
        InterfaceType: entities.InterfaceTypeOverlay,
    }

    if isEntry {
        // Entry node configuration
        config.PostUp = []string{
            "iptables -A FORWARD -i %i -o wg1 -j ACCEPT",  // Forward to next hop
        }
    } else if isExit {
        // Exit node configuration
        config.PostUp = []string{
            "iptables -A FORWARD -i %i -o eth0 -j ACCEPT",
            "iptables -t nat -A POSTROUTING -o eth0 -j MASQUERADE",
        }
    } else {
        // Intermediate node
        config.PostUp = []string{
            "iptables -A FORWARD -i wg0 -o wg1 -j ACCEPT",
            "iptables -A FORWARD -i wg1 -o wg0 -j ACCEPT",
        }
    }

    return config
}
```

### 10.2 Frontend Integration

#### 10.2.1 Multi-Hop Chain Builder

```vue
<!-- frontend/src/views/vpn/MultiHopChainBuilder.vue -->
<template>
  <div class="max-w-4xl mx-auto p-6">
    <h1 class="text-2xl font-semibold text-gray-900 dark:text-white mb-6">
      Create Multi-Hop VPN Chain
    </h1>

    <!-- Chain Visualization -->
    <div class="bg-white dark:bg-gray-800 rounded-xl p-6 mb-6">
      <div class="flex items-center justify-between">
        <div v-for="(hop, index) in chain.hops" :key="index" class="flex items-center">
          <!-- Hop Card -->
          <div class="relative">
            <div class="w-32 h-32 bg-blue-600 rounded-lg flex flex-col items-center justify-center text-white">
              <ServerIcon class="w-8 h-8 mb-2" />
              <span class="text-sm font-medium">{{ hop.serverName || `Hop ${index + 1}` }}</span>
              <span class="text-xs opacity-75">{{ hop.location }}</span>
            </div>

            <!-- Remove Hop Button -->
            <button
              v-if="chain.hops.length > 2"
              @click="removeHop(index)"
              class="absolute -top-2 -right-2 w-6 h-6 bg-red-600 rounded-full flex items-center justify-center"
            >
              <XMarkIcon class="w-4 h-4 text-white" />
            </button>
          </div>

          <!-- Arrow -->
          <div v-if="index < chain.hops.length - 1" class="mx-4">
            <ArrowRightIcon class="w-8 h-8 text-gray-400" />
          </div>
        </div>

        <!-- Add Hop Button -->
        <button
          v-if="chain.hops.length < 3"
          @click="addHop"
          class="w-32 h-32 border-2 border-dashed border-gray-300 rounded-lg flex flex-col items-center justify-center text-gray-400 hover:border-blue-600 hover:text-blue-600"
        >
          <PlusIcon class="w-8 h-8 mb-2" />
          <span class="text-sm">Add Hop</span>
        </button>
      </div>

      <!-- Privacy Level Indicator -->
      <div class="mt-6 p-4 bg-blue-50 dark:bg-blue-900/30 rounded-lg">
        <div class="flex items-center justify-between">
          <div>
            <h3 class="text-sm font-medium text-blue-900 dark:text-blue-300">
              Privacy Level: {{ privacyLevel }}
            </h3>
            <p class="text-xs text-blue-700 dark:text-blue-400 mt-1">
              {{ privacyDescription }}
            </p>
          </div>
          <ShieldCheckIcon class="w-10 h-10 text-blue-600" />
        </div>
      </div>
    </div>

    <!-- Hop Configuration Forms -->
    <div class="space-y-4">
      <div
        v-for="(hop, index) in chain.hops"
        :key="index"
        class="bg-white dark:bg-gray-800 rounded-xl p-6"
      >
        <h3 class="text-lg font-semibold text-gray-900 dark:text-white mb-4">
          Hop {{ index + 1 }} Configuration
        </h3>

        <div class="grid grid-cols-2 gap-4">
          <div>
            <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-2">
              Server
            </label>
            <select
              v-model="hop.serverId"
              class="w-full px-3 py-2 border border-gray-300 rounded-lg"
            >
              <option value="">Select server...</option>
              <option v-for="server in availableServers" :key="server.id" :value="server.id">
                {{ server.name }} ({{ server.location }})
              </option>
            </select>
          </div>

          <div>
            <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-2">
              Interface
            </label>
            <select
              v-model="hop.interfaceId"
              class="w-full px-3 py-2 border border-gray-300 rounded-lg"
            >
              <option value="">Auto-create interface</option>
              <option v-for="iface in serverInterfaces[hop.serverId]" :key="iface.id" :value="iface.id">
                {{ iface.name }}
              </option>
            </select>
          </div>
        </div>

        <!-- Hop Type Badge -->
        <div class="mt-4">
          <span
            v-if="index === 0"
            class="inline-flex items-center px-3 py-1 rounded-full text-xs font-medium bg-green-100 text-green-800"
          >
            Entry Node (Client Connection)
          </span>
          <span
            v-else-if="index === chain.hops.length - 1"
            class="inline-flex items-center px-3 py-1 rounded-full text-xs font-medium bg-blue-100 text-blue-800"
          >
            Exit Node (Internet Connection)
          </span>
          <span
            v-else
            class="inline-flex items-center px-3 py-1 rounded-full text-xs font-medium bg-gray-100 text-gray-800"
          >
            Intermediate Node
          </span>
        </div>
      </div>
    </div>

    <!-- Latency Estimate -->
    <div class="bg-yellow-50 dark:bg-yellow-900/30 rounded-xl p-4 mt-6">
      <div class="flex items-start">
        <ClockIcon class="w-5 h-5 text-yellow-600 mr-3 mt-0.5" />
        <div>
          <h4 class="text-sm font-medium text-yellow-900 dark:text-yellow-300">
            Estimated Latency Overhead
          </h4>
          <p class="text-sm text-yellow-700 dark:text-yellow-400 mt-1">
            {{ estimatedLatency }} ({{ chain.hops.length - 1 }} hop{{ chain.hops.length > 2 ? 's' : '' }})
          </p>
        </div>
      </div>
    </div>

    <!-- Action Buttons -->
    <div class="flex justify-end space-x-3 mt-6">
      <button
        @click="cancel"
        class="px-4 py-2 border border-gray-300 rounded-lg text-gray-700 hover:bg-gray-50"
      >
        Cancel
      </button>
      <button
        @click="createChain"
        :disabled="!isValid"
        class="px-4 py-2 bg-blue-600 text-white rounded-lg hover:bg-blue-700 disabled:opacity-50"
      >
        Create Multi-Hop Chain
      </button>
    </div>
  </div>
</template>

<script setup>
import { ref, computed } from 'vue'
import { ServerIcon, ArrowRightIcon, PlusIcon, XMarkIcon, ShieldCheckIcon, ClockIcon } from '@heroicons/vue/24/outline'

const chain = ref({
  name: '',
  hops: [
    { serverId: '', interfaceId: '', order: 1 },
    { serverId: '', interfaceId: '', order: 2 }
  ]
})

const availableServers = ref([])
const serverInterfaces = ref({})

const privacyLevel = computed(() => {
  const hopCount = chain.value.hops.length
  if (hopCount === 2) return 'Enhanced Privacy'
  if (hopCount === 3) return 'Maximum Privacy'
  return 'Standard'
})

const privacyDescription = computed(() => {
  const hopCount = chain.value.hops.length
  if (hopCount === 2) return 'Entry node knows your IP, exit node knows your destination'
  if (hopCount === 3) return 'No single server knows both your IP and destination'
  return ''
})

const estimatedLatency = computed(() => {
  const hopCount = chain.value.hops.length - 1
  const latencyPerHop = 20 // ms
  const total = hopCount * latencyPerHop
  return `+${total}ms`
})

const isValid = computed(() => {
  return chain.value.hops.every(hop => hop.serverId !== '')
})

function addHop() {
  if (chain.value.hops.length < 3) {
    chain.value.hops.push({
      serverId: '',
      interfaceId: '',
      order: chain.value.hops.length + 1
    })
  }
}

function removeHop(index) {
  chain.value.hops.splice(index, 1)
  // Reorder remaining hops
  chain.value.hops.forEach((hop, idx) => {
    hop.order = idx + 1
  })
}

async function createChain() {
  const response = await fetch('/api/v1/vpn/multi-hop/chains', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(chain.value)
  })

  if (response.ok) {
    router.push('/vpn/multi-hop')
  }
}
</script>
```

### 10.3 Implementation Tasks

**Duration:** 10-15 Tage
**Complexity:** HIGH

**Backend Tasks (7-10 Tage):**
1. Create MultiHopChain domain entity (2 Tage)
   - Chain validation logic
   - Hop ordering validation
   - Server availability checks

2. Implement MultiHopManager use case (3 Tage)
   - Chain creation with interface provisioning
   - Routing configuration between hops
   - Rollback on failure
   - Chain activation/deactivation

3. Create multi-hop API endpoints (2 Tage)
   - POST /api/v1/vpn/multi-hop/chains (create)
   - GET /api/v1/vpn/multi-hop/chains (list)
   - GET /api/v1/vpn/multi-hop/chains/{id} (details)
   - DELETE /api/v1/vpn/multi-hop/chains/{id} (delete)
   - POST /api/v1/vpn/multi-hop/chains/{id}/activate
   - POST /api/v1/vpn/multi-hop/chains/{id}/deactivate

4. Database migration (1 Tag)
   - multi_hop_chains table
   - hop_configurations table (1:N relationship)
   - Indexes for performance

5. Integration testing (2 Tage)
   - Two-hop chain creation and traffic flow
   - Three-hop chain creation and traffic flow
   - Rollback on partial failure
   - Chain deletion and cleanup

**Frontend Tasks (3-5 Tage):**
1. MultiHopChainBuilder.vue component (2 Tage)
2. MultiHopChainList.vue component (1 Tag)
3. Integration into main navigation (1 Tag)
4. Testing with real servers (1 Tag)

---

## PHASE 11: SPLIT TUNNELING (7-10 Tage)

**Priority:** MEDIUM-HIGH
**Dependencies:** Phase 1-5, Phase 6
**Status:** Completely missing from initial analysis

### 11.1 Application-Based Split Tunneling ⭐⭐⭐⭐⭐

**Problem Statement:**
- All-or-nothing VPN routing: either everything through VPN or nothing
- Local services become unreachable when VPN is active
- Performance degradation for local traffic (local network, LAN resources)
- No flexibility for selective routing

**Solution Architecture:**

```yaml
SPLIT_TUNNELING_MODES:
  application_based:
    description: "Route specific applications through VPN"
    example: "Browser → VPN, Local file server → Direct"
    implementation: "cgroup v2 based routing with fwmark"
    complexity: HIGH

  domain_based:
    description: "Route specific domains through VPN"
    example: "*.work.com → VPN, *.local → Direct"
    implementation: "DNS interceptor + policy-based routing"
    complexity: MEDIUM

  ip_based:
    description: "Route specific IP ranges through VPN"
    example: "0.0.0.0/0 → VPN, 192.168.0.0/16 → Direct"
    implementation: "Standard routing table with split routing"
    complexity: LOW
```

### Technical Implementation

#### 11.1.1 IP-Based Split Tunneling (Easiest)

**Configuration:**

```ini
# Client WireGuard configuration with split tunneling
[Interface]
PrivateKey = <client_private_key>
Address = 10.8.0.5/32

PostUp = ip rule add from 10.8.0.5 table 100
PostUp = ip route add default via 10.8.0.1 dev %i table 100
PostDown = ip rule del from 10.8.0.5 table 100

[Peer]
PublicKey = <server_public_key>
Endpoint = vpn.privycs.com:51820

# Split tunneling: Only route specific networks through VPN
AllowedIPs = 10.0.0.0/8, 172.16.0.0/12, 192.168.0.0/16
# Exclude: 0.0.0.0/0 (no full tunnel)

PersistentKeepalive = 25
```

**Domain Model:**

```go
// internal/vpn-service/domain/entities/split_tunnel.go
package entities

type SplitTunnelMode string

const (
    SplitTunnelModeIPBased          SplitTunnelMode = "ip_based"
    SplitTunnelModeDomainBased      SplitTunnelMode = "domain_based"
    SplitTunnelModeApplicationBased SplitTunnelMode = "application_based"
)

type SplitTunnelConfig struct {
    ID          string          `json:"id"`
    InterfaceID string          `json:"interface_id"`
    Mode        SplitTunnelMode `json:"mode"`
    Enabled     bool            `json:"enabled"`

    // IP-based configuration
    IncludeNetworks []string `json:"include_networks"` // Route through VPN
    ExcludeNetworks []string `json:"exclude_networks"` // Route directly

    // Domain-based configuration
    IncludeDomains []string `json:"include_domains"` // *.work.com
    ExcludeDomains []string `json:"exclude_domains"` // *.local

    // Application-based configuration (Linux only)
    IncludeProcesses []string `json:"include_processes"` // firefox, curl
    ExcludeProcesses []string `json:"exclude_processes"` // steam, local-app

    CreatedAt time.Time `json:"created_at"`
    UpdatedAt time.Time `json:"updated_at"`
}

func NewSplitTunnelConfig(interfaceID string, mode SplitTunnelMode) *SplitTunnelConfig {
    return &SplitTunnelConfig{
        ID:               uuid.New().String(),
        InterfaceID:      interfaceID,
        Mode:             mode,
        Enabled:          false,
        IncludeNetworks:  []string{},
        ExcludeNetworks:  []string{},
        IncludeDomains:   []string{},
        ExcludeDomains:   []string{},
        IncludeProcesses: []string{},
        ExcludeProcesses: []string{},
        CreatedAt:        time.Now(),
        UpdatedAt:        time.Now(),
    }
}

func (stc *SplitTunnelConfig) Validate() error {
    switch stc.Mode {
    case SplitTunnelModeIPBased:
        if len(stc.IncludeNetworks) == 0 && len(stc.ExcludeNetworks) == 0 {
            return fmt.Errorf("IP-based split tunnel requires at least one network rule")
        }
    case SplitTunnelModeDomainBased:
        if len(stc.IncludeDomains) == 0 && len(stc.ExcludeDomains) == 0 {
            return fmt.Errorf("domain-based split tunnel requires at least one domain rule")
        }
    case SplitTunnelModeApplicationBased:
        if len(stc.IncludeProcesses) == 0 && len(stc.ExcludeProcesses) == 0 {
            return fmt.Errorf("application-based split tunnel requires at least one process rule")
        }
    }
    return nil
}
```

#### 11.1.2 Application-Based Split Tunneling (Advanced - Linux cgroup v2)

**Concept:** Use Linux control groups (cgroups) to mark traffic from specific processes

```bash
# Create cgroup for VPN traffic
mkdir -p /sys/fs/cgroup/net_cls/vpn_traffic

# Set fwmark for this cgroup
echo 100 > /sys/fs/cgroup/net_cls/vpn_traffic/net_cls.classid

# Add firewall marking rule
iptables -t mangle -A OUTPUT -m cgroup --cgroup 100 -j MARK --set-mark 100

# Route marked traffic through VPN
ip rule add fwmark 100 table 100
ip route add default via 10.8.0.1 dev wg0 table 100

# Launch process in VPN cgroup
echo $$ > /sys/fs/cgroup/net_cls/vpn_traffic/cgroup.procs
firefox  # All firefox traffic now goes through VPN
```

**Implementation:**

```go
// internal/vpn-service/infrastructure/system/cgroup_manager.go
package system

type CGroupManager struct {
    cgroupPath string
}

func NewCGroupManager() *CGroupManager {
    return &CGroupManager{
        cgroupPath: "/sys/fs/cgroup/net_cls",
    }
}

func (cgm *CGroupManager) CreateVPNCGroup(fwmark int) error {
    vpnCGroupPath := filepath.Join(cgm.cgroupPath, "vpn_traffic")

    // Create cgroup directory
    if err := os.MkdirAll(vpnCGroupPath, 0755); err != nil {
        return fmt.Errorf("failed to create cgroup: %w", err)
    }

    // Set fwmark
    fwmarkFile := filepath.Join(vpnCGroupPath, "net_cls.classid")
    if err := os.WriteFile(fwmarkFile, []byte(strconv.Itoa(fwmark)), 0644); err != nil {
        return fmt.Errorf("failed to set fwmark: %w", err)
    }

    // Add iptables marking rule
    cmd := exec.Command("iptables", "-t", "mangle", "-A", "OUTPUT",
        "-m", "cgroup", "--cgroup", strconv.Itoa(fwmark),
        "-j", "MARK", "--set-mark", strconv.Itoa(fwmark))
    if err := cmd.Run(); err != nil {
        return fmt.Errorf("failed to add iptables rule: %w", err)
    }

    // Add routing rule
    cmd = exec.Command("ip", "rule", "add", "fwmark", strconv.Itoa(fwmark), "table", "100")
    if err := cmd.Run(); err != nil {
        return fmt.Errorf("failed to add routing rule: %w", err)
    }

    return nil
}

func (cgm *CGroupManager) AddProcessToCGroup(pid int) error {
    cgroupProcsFile := filepath.Join(cgm.cgroupPath, "vpn_traffic", "cgroup.procs")
    if err := os.WriteFile(cgroupProcsFile, []byte(strconv.Itoa(pid)), 0644); err != nil {
        return fmt.Errorf("failed to add process to cgroup: %w", err)
    }
    return nil
}
```

#### 11.1.3 Domain-Based Split Tunneling

**Concept:** Intercept DNS queries and route based on domain name

```go
// internal/vpn-service/infrastructure/dns/split_dns.go
package dns

type SplitDNSResolver struct {
    vpnDomains    []string
    directDomains []string
    vpnResolver   string // 10.8.0.1
    directResolver string // 8.8.8.8
}

func (sdr *SplitDNSResolver) Resolve(domain string) (net.IP, string, error) {
    // Check if domain matches VPN patterns
    for _, pattern := range sdr.vpnDomains {
        if matched, _ := filepath.Match(pattern, domain); matched {
            // Resolve through VPN DNS
            return sdr.resolveVia(domain, sdr.vpnResolver), "vpn", nil
        }
    }

    // Check if domain matches direct patterns
    for _, pattern := range sdr.directDomains {
        if matched, _ := filepath.Match(pattern, domain); matched {
            // Resolve directly
            return sdr.resolveVia(domain, sdr.directResolver), "direct", nil
        }
    }

    // Default: route through VPN
    return sdr.resolveVia(domain, sdr.vpnResolver), "vpn", nil
}
```

### 11.2 Frontend Integration

```vue
<!-- frontend/src/views/vpn/SplitTunnelConfig.vue -->
<template>
  <div class="max-w-4xl mx-auto p-6">
    <h1 class="text-2xl font-semibold mb-6">Split Tunneling Configuration</h1>

    <!-- Mode Selector -->
    <div class="bg-white dark:bg-gray-800 rounded-xl p-6 mb-6">
      <h3 class="text-lg font-semibold mb-4">Tunneling Mode</h3>

      <div class="grid grid-cols-3 gap-4">
        <button
          v-for="mode in modes"
          :key="mode.value"
          @click="selectedMode = mode.value"
          class="p-4 border-2 rounded-lg transition-all"
          :class="[
            selectedMode === mode.value
              ? 'border-blue-600 bg-blue-50'
              : 'border-gray-200 hover:border-gray-300'
          ]"
        >
          <component :is="mode.icon" class="w-8 h-8 mx-auto mb-2" />
          <h4 class="font-medium text-sm">{{ mode.label }}</h4>
          <p class="text-xs text-gray-600 mt-1">{{ mode.description }}</p>
        </button>
      </div>
    </div>

    <!-- IP-Based Configuration -->
    <div v-if="selectedMode === 'ip_based'" class="bg-white dark:bg-gray-800 rounded-xl p-6">
      <h3 class="text-lg font-semibold mb-4">IP-Based Rules</h3>

      <!-- Include Networks -->
      <div class="mb-6">
        <label class="block text-sm font-medium mb-2">
          Route Through VPN (Include)
        </label>
        <div class="space-y-2">
          <div
            v-for="(network, index) in config.includeNetworks"
            :key="index"
            class="flex items-center space-x-2"
          >
            <input
              v-model="config.includeNetworks[index]"
              type="text"
              placeholder="10.0.0.0/8"
              class="flex-1 px-3 py-2 border rounded-lg"
            />
            <button @click="removeNetwork('include', index)" class="p-2 text-red-600">
              <XMarkIcon class="w-5 h-5" />
            </button>
          </div>
          <button
            @click="addNetwork('include')"
            class="text-sm text-blue-600 hover:text-blue-700"
          >
            + Add Network
          </button>
        </div>
      </div>

      <!-- Exclude Networks -->
      <div>
        <label class="block text-sm font-medium mb-2">
          Route Directly (Exclude)
        </label>
        <div class="space-y-2">
          <div
            v-for="(network, index) in config.excludeNetworks"
            :key="index"
            class="flex items-center space-x-2"
          >
            <input
              v-model="config.excludeNetworks[index]"
              type="text"
              placeholder="192.168.0.0/16"
              class="flex-1 px-3 py-2 border rounded-lg"
            />
            <button @click="removeNetwork('exclude', index)" class="p-2 text-red-600">
              <XMarkIcon class="w-5 h-5" />
            </button>
          </div>
          <button
            @click="addNetwork('exclude')"
            class="text-sm text-blue-600 hover:text-blue-700"
          >
            + Add Network
          </button>
        </div>
      </div>
    </div>

    <!-- Domain-Based Configuration -->
    <div v-if="selectedMode === 'domain_based'" class="bg-white dark:bg-gray-800 rounded-xl p-6">
      <h3 class="text-lg font-semibold mb-4">Domain-Based Rules</h3>

      <!-- Include Domains -->
      <div class="mb-6">
        <label class="block text-sm font-medium mb-2">
          Route Through VPN
        </label>
        <div class="space-y-2">
          <div
            v-for="(domain, index) in config.includeDomains"
            :key="index"
            class="flex items-center space-x-2"
          >
            <input
              v-model="config.includeDomains[index]"
              type="text"
              placeholder="*.work.com"
              class="flex-1 px-3 py-2 border rounded-lg"
            />
            <button @click="removeDomain('include', index)" class="p-2 text-red-600">
              <XMarkIcon class="w-5 h-5" />
            </button>
          </div>
          <button
            @click="addDomain('include')"
            class="text-sm text-blue-600 hover:text-blue-700"
          >
            + Add Domain
          </button>
        </div>
      </div>

      <!-- Exclude Domains -->
      <div>
        <label class="block text-sm font-medium mb-2">
          Route Directly
        </label>
        <div class="space-y-2">
          <div
            v-for="(domain, index) in config.excludeDomains"
            :key="index"
            class="flex items-center space-x-2"
          >
            <input
              v-model="config.excludeDomains[index]"
              type="text"
              placeholder="*.local"
              class="flex-1 px-3 py-2 border rounded-lg"
            />
            <button @click="removeDomain('exclude', index)" class="p-2 text-red-600">
              <XMarkIcon class="w-5 h-5" />
            </button>
          </div>
          <button
            @click="addDomain('exclude')"
            class="text-sm text-blue-600 hover:text-blue-700"
          >
            + Add Domain
          </button>
        </div>
      </div>
    </div>

    <!-- Application-Based Configuration (Linux only) -->
    <div v-if="selectedMode === 'application_based'" class="bg-white dark:bg-gray-800 rounded-xl p-6">
      <div class="bg-yellow-50 border border-yellow-200 rounded-lg p-4 mb-4">
        <p class="text-sm text-yellow-800">
          Application-based split tunneling is only supported on Linux with cgroup v2
        </p>
      </div>

      <h3 class="text-lg font-semibold mb-4">Process Rules</h3>

      <div class="mb-6">
        <label class="block text-sm font-medium mb-2">
          Route Through VPN
        </label>
        <div class="space-y-2">
          <div
            v-for="(process, index) in config.includeProcesses"
            :key="index"
            class="flex items-center space-x-2"
          >
            <input
              v-model="config.includeProcesses[index]"
              type="text"
              placeholder="firefox"
              class="flex-1 px-3 py-2 border rounded-lg"
            />
            <button @click="removeProcess('include', index)" class="p-2 text-red-600">
              <XMarkIcon class="w-5 h-5" />
            </button>
          </div>
          <button
            @click="addProcess('include')"
            class="text-sm text-blue-600 hover:text-blue-700"
          >
            + Add Process
          </button>
        </div>
      </div>
    </div>

    <!-- Save Button -->
    <div class="flex justify-end mt-6">
      <button
        @click="saveConfig"
        class="px-6 py-2 bg-blue-600 text-white rounded-lg hover:bg-blue-700"
      >
        Save Configuration
      </button>
    </div>
  </div>
</template>
```

### 11.3 Implementation Tasks

**Duration:** 7-10 Tage

**Backend Tasks (5-7 Tage):**
1. Create SplitTunnelConfig domain entity (1 Tag)
2. Implement IP-based split tunneling (2 Tage)
   - AllowedIPs configuration generator
   - Routing table management
3. Implement domain-based split tunneling (2 Tage)
   - DNS interceptor
   - Policy-based routing
4. Implement application-based split tunneling (2-3 Tage - Linux only)
   - cgroup v2 integration
   - Process tracking
5. API endpoints (1 Tag)
6. Integration testing (1 Tag)

**Frontend Tasks (2-3 Tage):**
1. SplitTunnelConfig.vue component (2 Tage)
2. Integration into interface settings (1 Tag)

---

## PHASE 12: CONNECTION PROFILES (6-8 Tage)

**Priority:** MEDIUM
**Dependencies:** Phase 1-5, Phase 9 (Auto Server Selection)
**Status:** Completely missing from initial analysis

### 12.1 Network-Based Auto-Connect ⭐⭐⭐⭐

**Problem Statement:**
- Manual VPN connect/disconnect on different networks is inconvenient
- Security risk: users forget to connect on untrusted public WiFi
- No automation for frequent location changes
- Inconsistent VPN usage patterns

**Solution:** Automatic VPN connection based on network context

```yaml
CONNECTION_PROFILES:
  concept: "Automatic VPN behavior based on network detection"

  profile_types:
    trusted_network:
      ssid: "HomeWiFi"
      bssid: "aa:bb:cc:dd:ee:ff"  # Optional MAC address
      action: "disconnect"  # No VPN needed at home
      reason: "Trusted home network"

    untrusted_network:
      ssid: "Starbucks_WiFi"
      action: "auto_connect"
      server: "auto_select"  # Use fastest server
      reason: "Public WiFi requires protection"

    work_network:
      ssid: "CompanyWiFi"
      action: "connect"
      server: "work_vpn_server"  # Specific server
      interface: "wg-work"
      reason: "Corporate policy"

    default_policy:
      unknown_network: "prompt"  # Ask user first time
      # or "auto_connect" for maximum security
```

### Technical Implementation

#### 12.1.1 Network Detection

```go
// internal/vpn-service/infrastructure/network/detector.go
package network

type NetworkInfo struct {
    SSID          string `json:"ssid"`
    BSSID         string `json:"bssid"`
    Security      string `json:"security"` // WPA2, WPA3, Open
    SignalStrength int   `json:"signal_strength"`
    NetworkType   string `json:"network_type"` // wifi, ethernet, mobile
}

type NetworkDetector struct {
    lastNetwork *NetworkInfo
    onChange    chan *NetworkInfo
}

func NewNetworkDetector() *NetworkDetector {
    return &NetworkDetector{
        onChange: make(chan *NetworkInfo, 1),
    }
}

func (nd *NetworkDetector) DetectCurrentNetwork() (*NetworkInfo, error) {
    // Linux: Use NetworkManager via D-Bus
    // macOS: Use CoreWLAN framework
    // Windows: Use WLAN API

    if runtime.GOOS == "linux" {
        return nd.detectLinux()
    } else if runtime.GOOS == "darwin" {
        return nd.detectMacOS()
    }

    return nil, fmt.Errorf("unsupported platform: %s", runtime.GOOS)
}

func (nd *NetworkDetector) detectLinux() (*NetworkInfo, error) {
    // Use nmcli to get current WiFi connection
    cmd := exec.Command("nmcli", "-t", "-f", "ACTIVE,SSID,BSSID,SECURITY", "dev", "wifi")
    output, err := cmd.Output()
    if err != nil {
        return nil, fmt.Errorf("failed to run nmcli: %w", err)
    }

    lines := strings.Split(string(output), "\n")
    for _, line := range lines {
        if strings.HasPrefix(line, "yes:") {
            fields := strings.Split(line, ":")
            if len(fields) >= 4 {
                return &NetworkInfo{
                    SSID:        fields[1],
                    BSSID:       fields[2],
                    Security:    fields[3],
                    NetworkType: "wifi",
                }, nil
            }
        }
    }

    return nil, fmt.Errorf("no active WiFi connection found")
}

func (nd *NetworkDetector) MonitorNetworkChanges(ctx context.Context) {
    ticker := time.NewTicker(5 * time.Second)
    defer ticker.Stop()

    for {
        select {
        case <-ctx.Done():
            return
        case <-ticker.C:
            current, err := nd.DetectCurrentNetwork()
            if err != nil {
                continue
            }

            // Check if network changed
            if nd.lastNetwork == nil || current.SSID != nd.lastNetwork.SSID {
                nd.lastNetwork = current
                select {
                case nd.onChange <- current:
                default:
                }
            }
        }
    }
}
```

#### 12.1.2 Connection Profile Manager

```go
// internal/vpn-service/domain/entities/connection_profile.go
package entities

type ProfileAction string

const (
    ProfileActionConnect    ProfileAction = "connect"
    ProfileActionDisconnect ProfileAction = "disconnect"
    ProfileActionPrompt     ProfileAction = "prompt"
)

type ConnectionProfile struct {
    ID          string        `json:"id"`
    Name        string        `json:"name"`
    Description string        `json:"description"`
    SSID        string        `json:"ssid"`          // Network identifier
    BSSID       string        `json:"bssid"`         // Optional MAC address
    Action      ProfileAction `json:"action"`
    ServerID    string        `json:"server_id"`     // For connect action
    InterfaceID string        `json:"interface_id"`  // Optional specific interface
    Priority    int           `json:"priority"`      // Higher priority wins
    Enabled     bool          `json:"enabled"`
    CreatedAt   time.Time     `json:"created_at"`
    UpdatedAt   time.Time     `json:"updated_at"`
}

type ProfileMatcher struct {
    profiles []ConnectionProfile
}

func (pm *ProfileMatcher) FindMatchingProfile(networkInfo *network.NetworkInfo) *ConnectionProfile {
    var bestMatch *ConnectionProfile
    highestPriority := -1

    for _, profile := range pm.profiles {
        if !profile.Enabled {
            continue
        }

        // Exact BSSID match (highest priority)
        if profile.BSSID != "" && profile.BSSID == networkInfo.BSSID {
            if profile.Priority > highestPriority {
                bestMatch = &profile
                highestPriority = profile.Priority
            }
            continue
        }

        // SSID match
        if profile.SSID == networkInfo.SSID {
            if profile.Priority > highestPriority {
                bestMatch = &profile
                highestPriority = profile.Priority
            }
        }
    }

    return bestMatch
}
```

#### 12.1.3 Auto-Connect Manager

```go
// internal/vpn-service/application/usecases/auto_connect_manager.go
package usecases

type AutoConnectManager struct {
    networkDetector *network.NetworkDetector
    profileMatcher  *entities.ProfileMatcher
    vpnManager      *VPNManager
}

func (acm *AutoConnectManager) Start(ctx context.Context) {
    // Monitor network changes
    go acm.networkDetector.MonitorNetworkChanges(ctx)

    // Handle network change events
    for {
        select {
        case <-ctx.Done():
            return
        case networkInfo := <-acm.networkDetector.OnChange():
            acm.handleNetworkChange(networkInfo)
        }
    }
}

func (acm *AutoConnectManager) handleNetworkChange(networkInfo *network.NetworkInfo) {
    log.Printf("Network changed: %s (%s)", networkInfo.SSID, networkInfo.BSSID)

    // Find matching profile
    profile := acm.profileMatcher.FindMatchingProfile(networkInfo)

    if profile == nil {
        log.Printf("No matching profile for network %s, using default policy", networkInfo.SSID)
        // Use default policy (prompt or auto-connect)
        return
    }

    log.Printf("Matched profile: %s (action: %s)", profile.Name, profile.Action)

    switch profile.Action {
    case entities.ProfileActionConnect:
        // Connect to VPN
        if err := acm.vpnManager.Connect(profile.ServerID, profile.InterfaceID); err != nil {
            log.Printf("Auto-connect failed: %v", err)
            // Send notification to user
            acm.notifyUser("VPN auto-connect failed", err.Error())
        } else {
            log.Printf("VPN connected successfully")
            acm.notifyUser("VPN Connected", fmt.Sprintf("Connected to %s", profile.Name))
        }

    case entities.ProfileActionDisconnect:
        // Disconnect VPN
        if err := acm.vpnManager.Disconnect(); err != nil {
            log.Printf("Auto-disconnect failed: %v", err)
        } else {
            log.Printf("VPN disconnected successfully")
            acm.notifyUser("VPN Disconnected", "Trusted network detected")
        }

    case entities.ProfileActionPrompt:
        // Show user prompt
        acm.promptUser(profile, networkInfo)
    }
}
```

### 12.2 Frontend Integration

```vue
<!-- frontend/src/views/vpn/ConnectionProfiles.vue -->
<template>
  <div class="max-w-4xl mx-auto p-6">
    <div class="flex justify-between items-center mb-6">
      <h1 class="text-2xl font-semibold">Connection Profiles</h1>
      <button
        @click="createProfile"
        class="px-4 py-2 bg-blue-600 text-white rounded-lg"
      >
        Create Profile
      </button>
    </div>

    <!-- Profile List -->
    <div class="space-y-4">
      <div
        v-for="profile in profiles"
        :key="profile.id"
        class="bg-white dark:bg-gray-800 rounded-xl p-6"
      >
        <div class="flex items-center justify-between">
          <div class="flex-1">
            <div class="flex items-center space-x-3">
              <WifiIcon class="w-6 h-6 text-gray-400" />
              <div>
                <h3 class="text-lg font-semibold">{{ profile.name }}</h3>
                <p class="text-sm text-gray-600">
                  SSID: {{ profile.ssid }}
                  <span v-if="profile.bssid" class="text-xs text-gray-500">
                    ({{ profile.bssid }})
                  </span>
                </p>
              </div>
            </div>

            <div class="mt-3 flex items-center space-x-4">
              <!-- Action Badge -->
              <span
                class="inline-flex items-center px-3 py-1 rounded-full text-xs font-medium"
                :class="{
                  'bg-green-100 text-green-800': profile.action === 'connect',
                  'bg-red-100 text-red-800': profile.action === 'disconnect',
                  'bg-yellow-100 text-yellow-800': profile.action === 'prompt'
                }"
              >
                {{ profile.action }}
              </span>

              <!-- Server Info -->
              <span v-if="profile.action === 'connect'" class="text-sm text-gray-600">
                Server: {{ getServerName(profile.serverId) }}
              </span>

              <!-- Priority -->
              <span class="text-sm text-gray-600">
                Priority: {{ profile.priority }}
              </span>
            </div>
          </div>

          <div class="flex items-center space-x-2">
            <!-- Enable/Disable Toggle -->
            <button
              @click="toggleProfile(profile)"
              class="p-2 rounded-lg"
              :class="profile.enabled ? 'text-green-600' : 'text-gray-400'"
            >
              <CheckCircleIcon class="w-6 h-6" />
            </button>

            <!-- Edit -->
            <button
              @click="editProfile(profile)"
              class="p-2 text-blue-600 hover:bg-blue-50 rounded-lg"
            >
              <PencilIcon class="w-5 h-5" />
            </button>

            <!-- Delete -->
            <button
              @click="deleteProfile(profile)"
              class="p-2 text-red-600 hover:bg-red-50 rounded-lg"
            >
              <TrashIcon class="w-5 h-5" />
            </button>
          </div>
        </div>
      </div>
    </div>

    <!-- Default Policy -->
    <div class="mt-8 bg-blue-50 dark:bg-blue-900/30 rounded-xl p-6">
      <h3 class="text-lg font-semibold mb-4">Default Policy</h3>
      <p class="text-sm text-gray-600 mb-4">
        Action for unknown networks (no matching profile)
      </p>

      <div class="flex space-x-4">
        <label class="flex items-center space-x-2">
          <input
            type="radio"
            v-model="defaultPolicy"
            value="prompt"
            class="w-4 h-4"
          />
          <span>Prompt me</span>
        </label>
        <label class="flex items-center space-x-2">
          <input
            type="radio"
            v-model="defaultPolicy"
            value="auto_connect"
            class="w-4 h-4"
          />
          <span>Auto-connect (Maximum Security)</span>
        </label>
        <label class="flex items-center space-x-2">
          <input
            type="radio"
            v-model="defaultPolicy"
            value="do_nothing"
            class="w-4 h-4"
          />
          <span>Do nothing</span>
        </label>
      </div>
    </div>
  </div>
</template>
```

### 12.3 Implementation Tasks

**Duration:** 6-8 Tage

**Backend Tasks (4-5 Tage):**
1. Network detection implementation (2 Tage)
   - Linux (NetworkManager/nmcli)
   - macOS (CoreWLAN)
   - Windows (WLAN API)
2. Connection profile domain model (1 Tag)
3. Profile matcher and auto-connect manager (2 Tage)
4. API endpoints (1 Tag)

**Frontend Tasks (2-3 Tage):**
1. ConnectionProfiles.vue list view (1 Tag)
2. CreateProfile.vue modal (1 Tag)
3. Integration with system tray (1 Tag)

---

## PHASE 13: ADVANCED SECURITY FEATURES (8-12 Tage)

**Priority:** MEDIUM
**Dependencies:** Phase 1-9
**Status:** Completely missing from initial analysis

### 13.1 WebRTC Leak Protection ⭐⭐⭐⭐

**Problem Statement:**
- WebRTC APIs in browsers leak real IP address despite VPN connection
- Browser-based video calls expose client IP to STUN servers
- No built-in protection mechanism in browsers
- Privacy risk for VPN users

**Solution:** Multi-layered WebRTC leak protection

```yaml
WEBRTC_PROTECTION_LAYERS:
  browser_extension:
    - "Chrome/Firefox extension to block WebRTC enumeration"
    - "Proxy WebRTC STUN requests through VPN"
    - "Configurable policies (block, proxy, allow)"

  system_level:
    - "Block STUN servers via iptables (UDP ports 3478, 5349)"
    - "Force WebRTC through SOCKS proxy"
    - "Network policy enforcement"

  detection:
    - "WebRTC leak test endpoint"
    - "Real-time leak monitoring"
    - "User notifications"
```

**Implementation:**

#### 13.1.1 System-Level Protection (iptables)

```bash
# Block STUN/TURN servers (WebRTC signaling)
iptables -A OUTPUT -p udp --dport 3478 ! -o wg0 -j REJECT
iptables -A OUTPUT -p udp --dport 5349 ! -o wg0 -j REJECT
iptables -A OUTPUT -p tcp --dport 3478 ! -o wg0 -j REJECT
iptables -A OUTPUT -p tcp --dport 5349 ! -o wg0 -j REJECT
```

```go
// internal/vpn-service/infrastructure/firewall/webrtc_protection.go
package firewall

func (fm *FirewallManager) EnableWebRTCProtection(interfaceName string) error {
    rules := []string{
        // Block UDP STUN
        fmt.Sprintf("iptables -A OUTPUT -p udp --dport 3478 ! -o %s -j REJECT", interfaceName),
        fmt.Sprintf("iptables -A OUTPUT -p udp --dport 5349 ! -o %s -j REJECT", interfaceName),
        // Block TCP STUN
        fmt.Sprintf("iptables -A OUTPUT -p tcp --dport 3478 ! -o %s -j REJECT", interfaceName),
        fmt.Sprintf("iptables -A OUTPUT -p tcp --dport 5349 ! -o %s -j REJECT", interfaceName),
    }

    for _, rule := range rules {
        cmd := exec.Command("sh", "-c", rule)
        if err := cmd.Run(); err != nil {
            return fmt.Errorf("failed to apply WebRTC firewall rule: %w", err)
        }
    }

    return nil
}
```

#### 13.1.2 WebRTC Leak Test Endpoint

```go
// cmd/gateway/webrtc_leak_test_api.go
package main

func (h *VPNAPIHandler) TestWebRTCLeak(w http.ResponseWriter, r *http.Request) {
    // Return JavaScript that attempts WebRTC connection
    // and reports detected IPs back to server

    script := `
<!DOCTYPE html>
<html>
<body>
<h2>WebRTC Leak Test</h2>
<div id="result"></div>

<script>
const resultDiv = document.getElementById('result');
const detectedIPs = new Set();

// Get IPs via WebRTC
function getIPs(callback) {
    const pc = new RTCPeerConnection({
        iceServers: [
            { urls: 'stun:stun.l.google.com:19302' },
            { urls: 'stun:stun1.l.google.com:19302' }
        ]
    });

    pc.createDataChannel('');
    pc.createOffer()
        .then(offer => pc.setLocalDescription(offer))
        .catch(err => console.log(err));

    pc.onicecandidate = event => {
        if (!event || !event.candidate) return;

        const ipRegex = /([0-9]{1,3}(\.[0-9]{1,3}){3}|[a-f0-9]{1,4}(:[a-f0-9]{1,4}){7})/;
        const match = ipRegex.exec(event.candidate.candidate);

        if (match) {
            const ip = match[1];
            if (!detectedIPs.has(ip)) {
                detectedIPs.add(ip);
                callback(ip);
            }
        }
    };
}

getIPs(ip => {
    resultDiv.innerHTML += '<p>Detected IP: ' + ip + '</p>';

    // Send to server
    fetch('/api/v1/vpn/webrtc-leak-test/report', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ detected_ip: ip })
    });
});
</script>
</body>
</html>
    `

    w.Header().Set("Content-Type", "text/html")
    w.Write([]byte(script))
}

func (h *VPNAPIHandler) ReportWebRTCLeak(w http.ResponseWriter, r *http.Request) {
    var req struct {
        DetectedIP string `json:"detected_ip"`
    }

    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        http.Error(w, "Invalid request", http.StatusBadRequest)
        return
    }

    // Get user's VPN IP from session
    vpnIP := h.getUserVPNIP(r)

    // Compare detected IP with VPN IP
    leaked := req.DetectedIP != vpnIP

    respondWithJSON(w, http.StatusOK, map[string]interface{}{
        "success": true,
        "data": map[string]interface{}{
            "leaked":      leaked,
            "detected_ip": req.DetectedIP,
            "vpn_ip":      vpnIP,
        },
    })
}
```

### 13.2 Traffic Obfuscation (wg-amnezia)

**Problem Statement:**
- WireGuard traffic is easily detectable by DPI (Deep Packet Inspection)
- Some countries/ISPs block WireGuard traffic
- No built-in obfuscation in standard WireGuard

**Solution:** Integrate wg-amnezia fork with traffic obfuscation

```yaml
TRAFFIC_OBFUSCATION:
  wg_amnezia_features:
    - "Junk packet injection (random padding)"
    - "Handshake packet size randomization"
    - "Timing obfuscation"
    - "Header modification"

  configuration:
    jc: 3-10        # Junk packet count
    jmin: 50        # Minimum junk size
    jmax: 1000      # Maximum junk size
    s1: 0           # Init packet magic header
    s2: 0           # Response packet magic header
    h1: 1           # Handshake init packet junk
    h2: 2           # Handshake response packet junk
    h3: 3           # Cookie reply packet junk
    h4: 4           # Transport data packet junk
```

**Implementation:**

```go
// internal/vpn-service/domain/entities/obfuscation_config.go
package entities

type ObfuscationConfig struct {
    Enabled bool `json:"enabled"`

    // Junk packet configuration
    JunkPacketCount    int `json:"junk_packet_count"`     // Jc: 3-10
    JunkPacketMinSize  int `json:"junk_packet_min_size"`  // Jmin: 50
    JunkPacketMaxSize  int `json:"junk_packet_max_size"`  // Jmax: 1000

    // Packet header magic
    InitPacketMagic     uint32 `json:"init_packet_magic"`      // S1
    ResponsePacketMagic uint32 `json:"response_packet_magic"`  // S2

    // Handshake junk
    HandshakeInitJunk     int `json:"handshake_init_junk"`      // H1
    HandshakeResponseJunk int `json:"handshake_response_junk"`  // H2
    CookieReplyJunk       int `json:"cookie_reply_junk"`        // H3
    TransportDataJunk     int `json:"transport_data_junk"`      // H4
}

func (oc *ObfuscationConfig) ToWireGuardConfig() string {
    if !oc.Enabled {
        return ""
    }

    return fmt.Sprintf(`
# AmneziaWG Obfuscation Settings
Jc = %d
Jmin = %d
Jmax = %d
S1 = %d
S2 = %d
H1 = %d
H2 = %d
H3 = %d
H4 = %d
`,
        oc.JunkPacketCount,
        oc.JunkPacketMinSize,
        oc.JunkPacketMaxSize,
        oc.InitPacketMagic,
        oc.ResponsePacketMagic,
        oc.HandshakeInitJunk,
        oc.HandshakeResponseJunk,
        oc.CookieReplyJunk,
        oc.TransportDataJunk,
    )
}
```

### 13.3 Port Forwarding

**Problem Statement:**
- Some services require incoming connections (BitTorrent, self-hosted services)
- VPN NAT blocks incoming connections
- No way to receive connections while on VPN

**Solution:** Port forwarding through VPN server

```go
// internal/vpn-service/domain/entities/port_forward.go
package entities

type PortForward struct {
    ID           string    `json:"id"`
    PeerID       string    `json:"peer_id"`
    ExternalPort int       `json:"external_port"`  // Port on VPN server
    InternalPort int       `json:"internal_port"`  // Port on client
    Protocol     string    `json:"protocol"`       // tcp, udp, or both
    Enabled      bool      `json:"enabled"`
    CreatedAt    time.Time `json:"created_at"`
}

// iptables DNAT rule
// iptables -t nat -A PREROUTING -p tcp --dport 8080 -j DNAT --to-destination 10.8.0.5:80
```

### 13.4 Implementation Tasks

**Duration:** 8-12 Tage

**WebRTC Protection (3-4 Tage):**
1. System-level firewall rules (1 Tag)
2. WebRTC leak test endpoint (1 Tag)
3. Frontend leak test page (1 Tag)
4. Browser extension (optional, 2 Tage)

**Traffic Obfuscation (3-4 Tage):**
1. wg-amnezia integration (2 Tage)
2. Obfuscation config UI (1 Tag)
3. Testing and validation (1 Tag)

**Port Forwarding (2-3 Tage):**
1. Port forward domain model (1 Tag)
2. iptables DNAT implementation (1 Tag)
3. Frontend UI (1 Tag)

---

## IMPLEMENTATION PRIORITY & TIMELINE

### Critical Path Updated

**Original Analysis (43 Tage):**
- Phase 1: Interface Types (13)
- Phase 6: Enterprise C&C (12)
- Phase 3: Kill Switch (5)
- Phase 4: DNS Leak Protection (3)
- Phase 2: Peer Management (5)
- Phase 5: Auto Server Selection (5)

**MISSING Phases (35-45 Tage):**
- Phase 10: Multi-Hop VPN (10-15)
- Phase 11: Split Tunneling (7-10)
- Phase 12: Connection Profiles (6-8)
- Phase 13: Advanced Security (8-12)

**TOTAL TIMELINE: 78-88 Tage (3-4 Monate bei 1 Developer)**

### Recommended Phasing

**Milestone 1: Foundation (4 Wochen)**
- Phase 1: Interface Types
- Phase 6: Enterprise C&C

**Milestone 2: Critical Security (3 Wochen)**
- Phase 3: Kill Switch
- Phase 4: DNS Leak Protection
- Phase 13.1: WebRTC Protection (partial)

**Milestone 3: UX Enhancements (3 Wochen)**
- Phase 2: Peer Management
- Phase 5: Auto Server Selection
- Phase 12: Connection Profiles

**Milestone 4: Advanced Features (4-5 Wochen)**
- Phase 10: Multi-Hop VPN
- Phase 11: Split Tunneling
- Phase 13: Advanced Security (complete)

---

## FEATURE PRIORITY MATRIX

| Phase | Feature | Business Value | Technical Complexity | Timeline | Priority |
|-------|---------|----------------|---------------------|----------|----------|
| 1-5 | Interface Types | HIGH | MEDIUM | 13d | 🔴 CRITICAL |
| 6 | Enterprise C&C | HIGH | HIGH | 12d | 🔴 CRITICAL |
| 3 | Kill Switch | HIGH | MEDIUM | 5d | 🟡 HIGH |
| 4 | DNS Protection | HIGH | LOW | 3d | 🟡 HIGH |
| 13.1 | WebRTC Protection | HIGH | MEDIUM | 3d | 🟡 HIGH |
| 2 | Peer Management | MEDIUM | LOW | 5d | 🟢 MEDIUM |
| 5 | Auto Selection | MEDIUM | MEDIUM | 5d | 🟢 MEDIUM |
| 12 | Connection Profiles | MEDIUM | MEDIUM | 6-8d | 🟢 MEDIUM |
| 11 | Split Tunneling | MEDIUM | HIGH | 7-10d | 🟢 MEDIUM |
| 10 | Multi-Hop VPN | LOW | HIGH | 10-15d | ⚪ LOW |
| 13.2-3 | Obfuscation/Port Fwd | LOW | MEDIUM | 5-7d | ⚪ LOW |

---

## NEXT ACTIONS

1. **Update Main Roadmap** - Incorporate Phase 10-13 into WIREGUARD_IMPLEMENTATION_ROADMAP.md
2. **Update Todo List** - Add tasks for Phase 10-13 (approximately 50+ additional tasks)
3. **Stakeholder Review** - Present expanded scope (78-88 days vs 43 days)
4. **Resource Planning** - Determine if parallel development is feasible
5. **Sprint Planning** - Break down Phase 10-13 into 2-week sprints

**CRITICAL FINDING:** Initial analysis underestimated scope by ~45 days (50% of total effort)

**RECOMMENDATION:** Prioritize Phases 1-6, 3-4, 13.1 (Critical Path: 36 days) before tackling advanced features (Phases 10-12: 23-33 days)

# AGENT CONFIGURATION MANAGEMENT CONCEPT

**Projekt:** Privycs 2.0 - Enterprise VPN Management Platform
**Version:** 1.0.0
**Datum:** 03. Oktober 2025
**Status:** APPROVED ARCHITECTURE

---

## EXECUTIVE SUMMARY

Dieses Dokument definiert die Architektur für das dynamische Agent Configuration Management System. Der Agent wird vom reinen Monitoring-Tool zu einem autonomen System Management Agent erweitert, der VPN-Endpoints (WireGuard, OpenVPN) managen, System-Konfigurationen anwenden und Drift Detection durchführen kann.

**Wichtiger Hinweis:** Agent läuft auf physischen VPN-Servern (z.B. server1.example.com), NICHT auf VPN-Clients (Remotesite, tablet1, etc. sind Peers/Clients, keine Agents).

---

## AKTUELLE SITUATION

### Agent Architektur (Status Quo)

```
Agent Installation:
- Läuft auf physischen VPN-Servern
- Kommuniziert via WebSocket mit Gateway
- Aktuell: READ-ONLY Monitoring
  - Liest WireGuard Konfigurationen
  - Sendet Metrics (Traffic, Connection Status)
  - Encrypted Keys via AgentEncryptionKey

Gateway Architektur:
- Zentrale Verwaltungsinstanz
- WebSocket Server für Agent-Verbindungen
- PostgreSQL für Konfiguration
- Web-UI für Administration
```

### VPN Endpoint vs. VPN Client Unterscheidung

**KRITISCH ZU VERSTEHEN:**

```
VPN Server (Agent-Host):
├── server1.example.com (Physical Server)
│   ├── Agent Running (Privycs Agent Binary)
│   ├── WireGuard Interfaces: wgMobile1, wgRouter1, wgSiteToSite1
│   ├── OpenVPN Instances (zukünftig): ovpn-mobile, ovpn-corporate
│   ├── Public IP: 203.0.113.10
│   ├── Firewall/NAT: iptables, ip6tables
│   └── System Management: sysctl, packages, routing

VPN Clients (Peers - NO AGENTS):
├── Remotesite (Router/Gateway)
│   ├── WireGuard Peer of wgRouter1 interface
│   ├── Public Endpoint: remotesite.example.org:54473
│   ├── Allowed IPs: 192.168.1.0/24 (site network)
│   └── peer_type: "router" in database
│
├── tablet1 (Router/Gateway)
│   ├── WireGuard Peer of wgRouter1 interface
│   ├── Public Endpoint: tablet1.example.org:52625
│   └── peer_type: "router"
│
└── Alice iPad (Mobile Client)
    ├── WireGuard Peer of wgMobile1 interface
    ├── Allowed IPs: 10.8.0.5/32
    └── peer_type: "mobile"
```

**Agent = Server-Side Daemon**
**Peer = Client-Side VPN Connection**

---

## AGENT CAPABILITIES ERWEITERUNG

### Was der Agent KÖNNEN MUSS

```
SYSTEM CONFIGURATION:
├── Network Stack Management
│   ├── sysctl: net.ipv4.ip_forward, net.ipv6.conf.all.forwarding
│   ├── iptables: FORWARD, NAT/MASQUERADE, Port Forwarding
│   ├── ip6tables: IPv6 equivalent rules
│   └── Firewall Integration: UFW/firewalld/nftables
│
├── VPN Protocol Management (Multi-Protocol)
│   ├── WireGuard
│   │   ├── wg genkey/pubkey: Key generation
│   │   ├── wg-quick up/down: Interface lifecycle
│   │   ├── wg set: Runtime peer management
│   │   ├── systemctl wg-quick@: Service persistence
│   │   └── /etc/wireguard/*.conf: Config file management
│   │
│   └── OpenVPN (Future)
│       ├── openvpn --genkey: Key generation
│       ├── systemctl openvpn@: Service management
│       ├── /etc/openvpn/server/*.conf: Config files
│       ├── Easy-RSA integration: PKI management
│       └── OpenVPN Management Interface: Runtime control
│
├── Package Management
│   ├── Detection: wireguard, openvpn, iptables, systemd availability
│   ├── Installation: Auto-install missing dependencies
│   ├── Version Validation: Ensure compatibility
│   └── Multi-Distro Support: apt, yum, dnf, pacman
│
└── DNS/Routing (Optional)
    ├── CoreDNS Integration: Split-DNS
    ├── dnsmasq Alternative: Lightweight DNS
    ├── Route Table Management: ip route
    └── Policy-Based Routing: iproute2 rules
```

### Multi-Protocol VPN Support

**WireGuard (Current):**
```yaml
wireguard_interfaces:
  - name: wgMobile1
    type: server
    protocol: wireguard
    listen_port: 51820
    address: 10.8.0.1/24
    peers: [...]  # Mobile clients connect here

  - name: wgRouter1
    type: server
    protocol: wireguard
    listen_port: 51821
    address: 10.9.0.1/24
    peers: [...]  # Site-to-Site routers (Remotesite, etc.)
```

**OpenVPN (Planned):**
```yaml
openvpn_instances:
  - name: ovpn-mobile
    type: server
    protocol: openvpn
    mode: tun
    listen_port: 1194
    protocol_type: udp
    network: 10.10.0.0/24
    tls_auth: true
    cipher: AES-256-GCM
    auth: SHA256
    dh_params: dh2048.pem
    ca_cert: ca.crt
    server_cert: server.crt
    server_key_encrypted: "..." # Encrypted with AgentEncryptionKey
    client_config_dir: /etc/openvpn/ccd

  - name: ovpn-corporate
    type: server
    protocol: openvpn
    mode: tap  # Layer 2 bridging
    listen_port: 1195
    network: 10.11.0.0/24
```

**Protocol Abstraction:**
```
Agent Executor Interface:
- VPNExecutor (Abstract)
  ├── WireGuardExecutor
  │   └── Implements: Create, Update, Delete, GetStatus
  └── OpenVPNExecutor
      └── Implements: Create, Update, Delete, GetStatus, ManagePKI
```

---

## KEY MANAGEMENT ARCHITECTURE

### Bestehende Verschlüsselung (WireGuard)

**Aktueller Flow:**

```
Agent → Gateway Connection:
1. Agent verbindet via WebSocket zu Gateway
2. Gateway generiert/retrieves AgentEncryptionKey
   - AgentKeyManager.GetOrGenerateAgentKey(agent_id)
   - 32-byte AES key (unique per Agent)
   - Key in DB encrypted mit Master Key (AES-256-GCM)
3. Gateway sendet AgentEncryptionKey an Agent (via WebSocket)

Agent → Configuration Parsing:
4. Agent liest /etc/wireguard/*.conf
5. Agent extrahiert PrivateKey + PresharedKeys (plain text)
6. Agent encrypted mit AgentEncryptionKey:
   - Interface.PrivateKey → PrivateKeyEncrypted
   - Peer.PresharedKey → PresharedKeyEncrypted
7. Agent löscht plain text keys aus Memory (ClearKey)
8. Agent sendet InterfaceSyncPayload → Gateway

Gateway → Database Storage:
9. Gateway speichert encrypted keys in DB:
   - wireguard_interfaces.private_key_encrypted
   - wireguard_peers.preshared_key_encrypted
```

**Doppelte Verschlüsselung:**
- **Ebene 1:** Agent encrypted mit AgentEncryptionKey (AES-256-GCM)
- **Ebene 2:** AgentEncryptionKey encrypted mit MasterKey (AES-256-GCM)

### OpenVPN Key Management Erweiterung

**OpenVPN PKI Struktur:**

```
OpenVPN Server Keys:
├── CA Certificate (ca.crt) - Public, kann unencrypted sein
├── Server Certificate (server.crt) - Public
├── Server Private Key (server.key) - MUST BE ENCRYPTED
├── TLS Auth Key (ta.key) - Shared secret, MUST BE ENCRYPTED
├── DH Parameters (dh2048.pem) - Public, kann unencrypted sein
└── CRL (crl.pem) - Public Certificate Revocation List

Client Configuration Keys:
├── Client Certificate (client1.crt) - Public
├── Client Private Key (client1.key) - ENCRYPTED bei Storage
└── TLS Auth Key (ta.key) - Shared secret
```

**OpenVPN Key Storage Schema:**

```sql
CREATE TABLE openvpn_servers (
    id SERIAL PRIMARY KEY,
    agent_id VARCHAR(255) NOT NULL,
    instance_name VARCHAR(255) NOT NULL,
    protocol_type VARCHAR(10) DEFAULT 'udp', -- udp/tcp
    listen_port INTEGER NOT NULL,
    mode VARCHAR(10) DEFAULT 'tun', -- tun/tap
    network VARCHAR(50), -- 10.10.0.0/24

    -- PKI Keys (encrypted)
    ca_cert TEXT, -- Public, optional encryption
    server_cert TEXT, -- Public
    server_key_encrypted TEXT NOT NULL, -- ENCRYPTED with AgentKey
    tls_auth_key_encrypted TEXT, -- ENCRYPTED with AgentKey
    dh_params TEXT, -- Public

    -- Configuration
    cipher VARCHAR(50) DEFAULT 'AES-256-GCM',
    auth VARCHAR(50) DEFAULT 'SHA256',
    status VARCHAR(50) DEFAULT 'stopped',

    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW(),
    UNIQUE(agent_id, instance_name)
);

CREATE TABLE openvpn_clients (
    id SERIAL PRIMARY KEY,
    server_id INTEGER REFERENCES openvpn_servers(id),
    client_name VARCHAR(255) NOT NULL,
    client_cert TEXT,
    client_key_encrypted TEXT NOT NULL, -- ENCRYPTED
    config_file TEXT, -- Full .ovpn file
    revoked BOOLEAN DEFAULT false,
    revoked_at TIMESTAMP,
    created_at TIMESTAMP DEFAULT NOW(),
    UNIQUE(server_id, client_name)
);
```

**Encryption Flow für OpenVPN:**

```go
// Agent Side - OpenVPN Config Parser
func (p *OpenVPNParser) ParseConfig(configPath string) (*OpenVPNInstance, error) {
    config := parseOpenVPNFile(configPath)

    // Read server private key
    serverKey, _ := ioutil.ReadFile(config.KeyPath)

    // Encrypt with AgentEncryptionKey
    serverKeyEncrypted, _ := p.encryption.EncryptKey(string(serverKey))

    // Read TLS auth key
    tlsAuthKey, _ := ioutil.ReadFile(config.TLSAuthPath)
    tlsAuthEncrypted, _ := p.encryption.EncryptKey(string(tlsAuthKey))

    return &OpenVPNInstance{
        Name: config.InstanceName,
        ServerKeyEncrypted: serverKeyEncrypted,
        TLSAuthKeyEncrypted: tlsAuthEncrypted,
        // CA cert, server cert, DH params - public, no encryption needed
        CACert: string(caCert),
        ServerCert: string(serverCert),
        DHParams: string(dhParams),
    }, nil
}
```

---

## RECOMMENDED ARCHITECTURE: HYBRID PULL-PUSH

### Architektur-Überblick

```
┌─────────────────────────────────────────────────────────────┐
│                    GATEWAY (Central Control)                 │
├─────────────────────────────────────────────────────────────┤
│  PostgreSQL Database                                         │
│  ┌────────────────────────────────────────────────────────┐ │
│  │ agent_configurations (reference table)                 │ │
│  │ agent_config_modules (modular configs)                 │ │
│  │ agent_config_history (audit + rollback)                │ │
│  │ agent_config_drift (drift detection)                   │ │
│  └────────────────────────────────────────────────────────┘ │
│                                                              │
│  API Endpoints:                                              │
│  - GET  /api/v1/agent/{id}/desired-state/{module}          │
│  - POST /api/v1/agent/{id}/actual-state/{module}           │
│  - POST /api/v1/agent/{id}/drift                           │
│  - POST /api/v1/admin/agent/{id}/config/{module}           │
└─────────────────────────────────────────────────────────────┘
                         │
                         │ WebSocket: "config_updated" event
                         ▼
┌─────────────────────────────────────────────────────────────┐
│                    AGENT (Autonomous)                        │
├─────────────────────────────────────────────────────────────┤
│  Configuration Reconciler (Main Loop)                        │
│  ┌────────────────────────────────────────────────────────┐ │
│  │ while true:                                            │ │
│  │   for each module:                                     │ │
│  │     1. Fetch desired_state from Gateway               │ │
│  │     2. Read actual_state from system                  │ │
│  │     3. Calculate drift                                │ │
│  │     4. Report drift to Gateway (if any)               │ │
│  │     5. Apply changes (idempotent, based on policy)    │ │
│  │     6. Report actual_state back                       │ │
│  │   sleep 30s (or wait for WebSocket event)             │ │
│  └────────────────────────────────────────────────────────┘ │
│                                                              │
│  Executors (Protocol-Specific Plugins)                       │
│  ┌────────────────────────────────────────────────────────┐ │
│  │ SystemExecutor:     sysctl, package management         │ │
│  │ WireGuardExecutor:  wg-quick, wg set, interface mgmt   │ │
│  │ OpenVPNExecutor:    openvpn, easy-rsa, PKI mgmt        │ │
│  │ IptablesExecutor:   iptables, ip6tables rules          │ │
│  │ FirewallExecutor:   ufw/firewalld integration          │ │
│  │ RoutingExecutor:    ip route, policy routing           │ │
│  └────────────────────────────────────────────────────────┘ │
│                                                              │
│  Safety Layer                                                │
│  ┌────────────────────────────────────────────────────────┐ │
│  │ - Config validation before apply                      │ │
│  │ - Dry-run mode simulation                             │ │
│  │ - Automatic rollback on failure                       │ │
│  │ - Change audit logging                                │ │
│  │ - Safety timeouts and limits                          │ │
│  └────────────────────────────────────────────────────────┘ │
└─────────────────────────────────────────────────────────────┘
```

### Flow: PULL for Config + PUSH for Urgent Updates

```
Normal Operation (PULL):
1. Agent polls GET /api/v1/agent/{id}/desired-state/{module} every 30s
2. Gateway returns desired configuration (JSONB)
3. Agent compares with actual system state
4. Agent applies delta (reconciliation)
5. Agent reports actual state back via POST

Urgent Changes (PUSH):
1. Admin updates config in UI
2. Gateway saves to database (version++)
3. Gateway sends WebSocket event: {"type": "config_updated", "module": "firewall"}
4. Agent receives event → immediately fetches new config
5. Agent reconciles and applies
6. Agent reports result
```

---

## CONFIGURATION GRANULARITY: 4-MODULE ARCHITECTURE

### Modul 1: System Configuration

```json
{
  "module": "system_config",
  "version": 5,
  "sysctl": {
    "net.ipv4.ip_forward": 1,
    "net.ipv6.conf.all.forwarding": 1,
    "net.ipv4.conf.all.rp_filter": 1,
    "net.core.somaxconn": 1024
  },
  "packages": {
    "required": [
      "wireguard-tools",
      "openvpn",
      "iptables",
      "systemd",
      "easy-rsa"
    ],
    "auto_install": true,
    "allow_downgrade": false
  },
  "kernel_modules": [
    "wireguard",
    "tun",
    "ip_tables",
    "nf_nat"
  ]
}
```

**Executor:** SystemExecutor
**Update Frequency:** Low (selten, nur bei Setup/Upgrades)
**Risk Level:** Low
**Rollback:** Ja (previous sysctl values cached)

---

### Modul 2: VPN Interfaces (Multi-Protocol)

```json
{
  "module": "vpn_interfaces",
  "version": 12,
  "wireguard": {
    "interfaces": [
      {
        "name": "wgMobile1",
        "enabled": true,
        "protocol": "wireguard",
        "type": "server",
        "config": {
          "interface": {
            "address": ["10.8.0.1/24", "fd00:10:8::1/64"],
            "listen_port": 51820,
            "private_key": "GENERATE_OR_ENCRYPTED",
            "mtu": 1420,
            "table": "auto"
          },
          "peers": [
            {
              "public_key": "peer1_pubkey_base64",
              "allowed_ips": ["10.8.0.2/32"],
              "endpoint": null,
              "persistent_keepalive": 25,
              "preshared_key": "ENCRYPTED_PSK"
            }
          ]
        },
        "systemd": {
          "enabled": true,
          "autostart": true,
          "restart_policy": "on-failure"
        }
      },
      {
        "name": "wgRouter1",
        "enabled": true,
        "protocol": "wireguard",
        "type": "server",
        "config": {
          "interface": {
            "address": ["10.9.0.1/24"],
            "listen_port": 51821,
            "private_key": "GENERATE_OR_ENCRYPTED",
            "post_up": "iptables -A FORWARD -i wgRouter1 -j ACCEPT",
            "post_down": "iptables -D FORWARD -i wgRouter1 -j ACCEPT"
          },
          "peers": [
            {
              "public_key": "remotesite_pubkey",
              "allowed_ips": ["10.9.0.2/32", "192.168.1.0/24"],
              "endpoint": "remotesite.example.org:54473",
              "persistent_keepalive": 25,
              "comment": "Remotesite Site Router"
            },
            {
              "public_key": "tablet1_pubkey",
              "allowed_ips": ["10.9.0.3/32", "192.168.2.0/24"],
              "endpoint": "tablet1.example.org:52625",
              "persistent_keepalive": 25,
              "comment": "tablet1 Site Router"
            }
          ]
        }
      }
    ]
  },
  "openvpn": {
    "instances": [
      {
        "name": "ovpn-mobile",
        "enabled": true,
        "protocol": "openvpn",
        "type": "server",
        "config": {
          "mode": "tun",
          "protocol": "udp",
          "listen_port": 1194,
          "network": "10.10.0.0",
          "netmask": "255.255.255.0",
          "server_bridge": null,
          "topology": "subnet",

          "pki": {
            "ca_cert": "-----BEGIN CERTIFICATE-----\n...",
            "server_cert": "-----BEGIN CERTIFICATE-----\n...",
            "server_key_encrypted": "ENCRYPTED_WITH_AGENT_KEY",
            "dh_params": "-----BEGIN DH PARAMETERS-----\n...",
            "tls_auth_key_encrypted": "ENCRYPTED_WITH_AGENT_KEY",
            "tls_auth_direction": 0
          },

          "crypto": {
            "cipher": "AES-256-GCM",
            "auth": "SHA256",
            "tls_version_min": "1.2"
          },

          "client_config": {
            "client_to_client": false,
            "duplicate_cn": false,
            "max_clients": 100,
            "keepalive": "10 120",
            "persist_key": true,
            "persist_tun": true
          },

          "dns": {
            "push_dns": ["10.10.0.1", "1.1.1.1"],
            "push_routes": ["192.168.0.0 255.255.0.0"]
          },

          "logging": {
            "status_file": "/var/log/openvpn/ovpn-mobile-status.log",
            "log_file": "/var/log/openvpn/ovpn-mobile.log",
            "verb": 3
          }
        },
        "systemd": {
          "enabled": true,
          "autostart": true,
          "restart_policy": "always"
        }
      }
    ]
  }
}
```

**Executors:** WireGuardExecutor, OpenVPNExecutor
**Update Frequency:** Medium (peer changes, new interfaces)
**Risk Level:** Medium (service restart may disconnect clients)
**Rollback:** Ja (previous config backup vor restart)

**Wichtig:**
- Peers (Remotesite, tablet1) sind NICHT Agents
- Peers sind Konfiguration auf dem Server (wgRouter1 interface)
- Agent managt das Server-side Interface, nicht die Peers

---

### Modul 3: Firewall Configuration

```json
{
  "module": "firewall_config",
  "version": 8,
  "iptables": {
    "ipv4_rules": [
      {
        "chain": "INPUT",
        "interface": null,
        "protocol": "tcp",
        "destination_port": 22,
        "action": "ACCEPT",
        "comment": "Allow SSH"
      },
      {
        "chain": "INPUT",
        "interface": null,
        "protocol": "udp",
        "destination_port": 51820,
        "action": "ACCEPT",
        "comment": "WireGuard wgMobile1"
      },
      {
        "chain": "INPUT",
        "interface": null,
        "protocol": "udp",
        "destination_port": 51821,
        "action": "ACCEPT",
        "comment": "WireGuard wgRouter1"
      },
      {
        "chain": "INPUT",
        "interface": null,
        "protocol": "udp",
        "destination_port": 1194,
        "action": "ACCEPT",
        "comment": "OpenVPN ovpn-mobile"
      },
      {
        "chain": "FORWARD",
        "in_interface": "wgMobile1",
        "action": "ACCEPT",
        "comment": "Allow WireGuard mobile traffic"
      },
      {
        "chain": "FORWARD",
        "in_interface": "wgRouter1",
        "action": "ACCEPT",
        "comment": "Allow WireGuard router traffic"
      },
      {
        "chain": "FORWARD",
        "in_interface": "tun0",
        "action": "ACCEPT",
        "comment": "Allow OpenVPN traffic"
      },
      {
        "table": "nat",
        "chain": "POSTROUTING",
        "source": "10.8.0.0/24",
        "out_interface": "eth0",
        "action": "MASQUERADE",
        "comment": "NAT for WireGuard mobile clients"
      },
      {
        "table": "nat",
        "chain": "POSTROUTING",
        "source": "10.9.0.0/24",
        "out_interface": "eth0",
        "action": "MASQUERADE",
        "comment": "NAT for WireGuard router peers"
      },
      {
        "table": "nat",
        "chain": "POSTROUTING",
        "source": "10.10.0.0/24",
        "out_interface": "eth0",
        "action": "MASQUERADE",
        "comment": "NAT for OpenVPN clients"
      }
    ],
    "ipv6_rules": [
      {
        "chain": "FORWARD",
        "in_interface": "wgMobile1",
        "action": "ACCEPT",
        "comment": "Allow WireGuard IPv6 traffic"
      }
    ],
    "persist": {
      "enabled": true,
      "method": "iptables-persistent",
      "path": "/etc/iptables/rules.v4"
    }
  },
  "ufw": {
    "enabled": false,
    "default_policy": {
      "incoming": "deny",
      "outgoing": "allow",
      "routed": "allow"
    }
  },
  "nftables": {
    "enabled": false
  }
}
```

**Executor:** IptablesExecutor, FirewallExecutor
**Update Frequency:** High (rule changes, new VPN instances)
**Risk Level:** HIGH (kann connectivity unterbrechen)
**Rollback:** Ja (CRITICAL - automatic rollback bei connectivity loss)

---

### Modul 4: Routing Configuration

```json
{
  "module": "routing_config",
  "version": 2,
  "static_routes": [
    {
      "destination": "192.168.1.0/24",
      "gateway": "10.9.0.2",
      "interface": "wgRouter1",
      "metric": 100,
      "comment": "Route to Remotesite site network"
    },
    {
      "destination": "192.168.2.0/24",
      "gateway": "10.9.0.3",
      "interface": "wgRouter1",
      "metric": 100,
      "comment": "Route to tablet1 site network"
    }
  ],
  "policy_routing": {
    "enabled": false,
    "rules": []
  },
  "dns": {
    "enabled": false,
    "resolver": "systemd-resolved",
    "servers": ["1.1.1.1", "8.8.8.8"],
    "search_domains": []
  }
}
```

**Executor:** RoutingExecutor, DNSExecutor
**Update Frequency:** Low (statische Routen ändern selten)
**Risk Level:** Medium (routing changes können connectivity beeinflussen)
**Rollback:** Ja (route tables können restored werden)

---

## DATABASE SCHEMA

### Agent Configuration Tables

```sql
-- Zentrale Agent Referenz
CREATE TABLE agent_configurations (
    id SERIAL PRIMARY KEY,
    agent_id VARCHAR(255) UNIQUE NOT NULL,
    agent_hostname VARCHAR(255),
    agent_public_ip VARCHAR(50),
    global_version INTEGER NOT NULL DEFAULT 1,
    drift_policy VARCHAR(50) DEFAULT 'report_and_ask', -- auto_revert, report_and_ask, ignore
    last_seen TIMESTAMP,
    status VARCHAR(50) DEFAULT 'active', -- active, inactive, error
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- Modulare Konfigurationen
CREATE TABLE agent_config_modules (
    id SERIAL PRIMARY KEY,
    agent_id VARCHAR(255) NOT NULL REFERENCES agent_configurations(agent_id),
    module_name VARCHAR(50) NOT NULL, -- system_config, vpn_interfaces, firewall_config, routing_config
    module_version INTEGER NOT NULL DEFAULT 1,

    -- States
    desired_state JSONB NOT NULL,
    applied_state JSONB,
    pending_state JSONB, -- For staged changes

    -- Status tracking
    status VARCHAR(50) DEFAULT 'pending', -- pending, applying, applied, failed, drift_detected
    apply_status_message TEXT,
    last_applied_at TIMESTAMP,
    last_drift_check TIMESTAMP,

    -- Policy
    drift_policy VARCHAR(50) DEFAULT 'inherit', -- inherit, auto_revert, report_and_ask, ignore
    auto_apply BOOLEAN DEFAULT true,

    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW(),

    UNIQUE(agent_id, module_name)
);

CREATE INDEX idx_agent_modules_agent ON agent_config_modules(agent_id);
CREATE INDEX idx_agent_modules_status ON agent_config_modules(status);

-- Config Change History (Audit + Rollback)
CREATE TABLE agent_config_history (
    id SERIAL PRIMARY KEY,
    agent_id VARCHAR(255) NOT NULL,
    module_name VARCHAR(50) NOT NULL,
    module_version INTEGER NOT NULL,

    desired_state JSONB NOT NULL,
    applied_state JSONB,

    change_type VARCHAR(50), -- create, update, delete, rollback
    changed_by VARCHAR(255), -- user_id or 'system'
    change_reason TEXT,
    change_metadata JSONB, -- Additional context (UI session, API call, etc.)

    created_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX idx_config_history_agent ON agent_config_history(agent_id, module_name);
CREATE INDEX idx_config_history_time ON agent_config_history(created_at DESC);

-- Config Drift Detection
CREATE TABLE agent_config_drift (
    id SERIAL PRIMARY KEY,
    agent_id VARCHAR(255) NOT NULL,
    module_name VARCHAR(50) NOT NULL,

    drift_type VARCHAR(50), -- added, removed, modified
    resource_type VARCHAR(100), -- iptables_rule, sysctl_value, wg_interface, ovpn_instance
    resource_path VARCHAR(500), -- JSON path: firewall.iptables[2].action

    expected_value JSONB,
    actual_value JSONB,

    detected_at TIMESTAMP DEFAULT NOW(),
    resolved_at TIMESTAMP,
    resolution VARCHAR(50), -- ignored, reverted, accepted_update_desired, accepted_keep_drift
    resolved_by VARCHAR(255), -- user_id or 'system'
    resolution_notes TEXT
);

CREATE INDEX idx_drift_agent ON agent_config_drift(agent_id);
CREATE INDEX idx_drift_unresolved ON agent_config_drift(agent_id, module_name) WHERE resolved_at IS NULL;

-- Agent Apply Actions Log (Operational Audit)
CREATE TABLE agent_apply_actions (
    id SERIAL PRIMARY KEY,
    agent_id VARCHAR(255) NOT NULL,
    module_name VARCHAR(50) NOT NULL,
    module_version INTEGER,

    action_type VARCHAR(50), -- validate, dry_run, apply, rollback
    action_status VARCHAR(50), -- started, success, failed

    changes_applied JSONB, -- Array of changes made
    execution_time_ms INTEGER,
    error_message TEXT,

    triggered_by VARCHAR(50), -- reconciler_loop, websocket_push, manual_api

    started_at TIMESTAMP DEFAULT NOW(),
    completed_at TIMESTAMP
);

CREATE INDEX idx_apply_actions_agent ON agent_apply_actions(agent_id, completed_at DESC);
```

### OpenVPN Specific Tables

```sql
-- OpenVPN Server Instances
CREATE TABLE openvpn_servers (
    id SERIAL PRIMARY KEY,
    agent_id VARCHAR(255) NOT NULL,
    instance_name VARCHAR(255) NOT NULL,

    -- Network Config
    protocol_type VARCHAR(10) DEFAULT 'udp', -- udp/tcp
    listen_port INTEGER NOT NULL,
    mode VARCHAR(10) DEFAULT 'tun', -- tun/tap
    network VARCHAR(50), -- 10.10.0.0/24
    topology VARCHAR(20) DEFAULT 'subnet',

    -- PKI Keys (encrypted with AgentEncryptionKey)
    ca_cert TEXT,
    server_cert TEXT,
    server_key_encrypted TEXT NOT NULL,
    tls_auth_key_encrypted TEXT,
    dh_params TEXT,

    -- Crypto Config
    cipher VARCHAR(50) DEFAULT 'AES-256-GCM',
    auth VARCHAR(50) DEFAULT 'SHA256',
    tls_version_min VARCHAR(10) DEFAULT '1.2',

    -- Status
    status VARCHAR(50) DEFAULT 'stopped', -- stopped, running, error
    pid INTEGER,
    management_interface_port INTEGER,

    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW(),

    UNIQUE(agent_id, instance_name)
);

-- OpenVPN Client Certificates
CREATE TABLE openvpn_clients (
    id SERIAL PRIMARY KEY,
    server_id INTEGER REFERENCES openvpn_servers(id) ON DELETE CASCADE,
    client_name VARCHAR(255) NOT NULL,

    client_cert TEXT,
    client_key_encrypted TEXT NOT NULL,
    config_file TEXT, -- Full .ovpn file content

    static_ip VARCHAR(50), -- Optional static IP assignment

    -- Status
    revoked BOOLEAN DEFAULT false,
    revoked_at TIMESTAMP,
    revoked_reason TEXT,

    last_connection TIMESTAMP,
    connection_count INTEGER DEFAULT 0,

    created_at TIMESTAMP DEFAULT NOW(),

    UNIQUE(server_id, client_name)
);

-- OpenVPN Connection Log
CREATE TABLE openvpn_connections (
    id SERIAL PRIMARY KEY,
    server_id INTEGER REFERENCES openvpn_servers(id),
    client_name VARCHAR(255),

    client_real_ip VARCHAR(50),
    client_vpn_ip VARCHAR(50),

    connected_at TIMESTAMP DEFAULT NOW(),
    disconnected_at TIMESTAMP,

    bytes_received BIGINT,
    bytes_sent BIGINT
);

CREATE INDEX idx_ovpn_connections_server ON openvpn_connections(server_id, connected_at DESC);
```

---

## DRIFT DETECTION & RECONCILIATION

### Drift Detection Process

```
Agent Reconciler Loop (every 30s):
├── For each module:
│   ├── 1. Fetch desired_state from Gateway
│   ├── 2. Read actual_state from system
│   │   ├── SystemExecutor: Read sysctl values, installed packages
│   │   ├── WireGuardExecutor: Parse wg show, read config files
│   │   ├── OpenVPNExecutor: Read status file, parse configs
│   │   ├── IptablesExecutor: iptables-save, parse rules
│   │   └── RoutingExecutor: ip route show, parse routes
│   ├── 3. Calculate drift (deep diff)
│   ├── 4. IF drift detected:
│   │   ├── Report to Gateway via POST /api/v1/agent/{id}/drift
│   │   ├── Check drift_policy
│   │   ├── IF auto_revert: Apply desired_state immediately
│   │   ├── IF report_and_ask: Wait for admin decision
│   │   └── IF ignore: Log only, no action
│   ├── 5. ELSE no drift:
│   │   └── Report actual_state = desired_state (healthy)
│   └── 6. Sleep or wait for WebSocket event
```

### Drift Types & Examples

**Drift Type: ADDED (Manual Addition)**

```json
{
  "drift_type": "added",
  "resource_type": "iptables_rule",
  "resource_path": "firewall.iptables[5]",
  "expected_value": null,
  "actual_value": {
    "chain": "INPUT",
    "protocol": "tcp",
    "destination_port": 8080,
    "action": "ACCEPT",
    "comment": "Manual HTTP alt port"
  },
  "detected_at": "2025-10-03T14:30:00Z"
}
```

**Drift Type: REMOVED (Manual Deletion)**

```json
{
  "drift_type": "removed",
  "resource_type": "wg_interface",
  "resource_path": "vpn_interfaces.wireguard.interfaces[1]",
  "expected_value": {
    "name": "wgTest1",
    "enabled": true,
    "config": {...}
  },
  "actual_value": null,
  "detected_at": "2025-10-03T14:35:00Z"
}
```

**Drift Type: MODIFIED (Manual Change)**

```json
{
  "drift_type": "modified",
  "resource_type": "sysctl_value",
  "resource_path": "system_config.sysctl.net.ipv4.ip_forward",
  "expected_value": 1,
  "actual_value": 0,
  "detected_at": "2025-10-03T14:40:00Z"
}
```

### Drift Resolution Policies

```yaml
Policy Options:

1. auto_revert (Strict IaC):
   - Agent automatically reverts to desired_state
   - No admin intervention needed
   - Use case: Production systems, compliance-critical settings
   - Risk: Manual changes lost immediately

2. report_and_ask (Flexible):
   - Agent reports drift to Gateway
   - Agent does NOT auto-revert
   - Admin decides in UI: Accept/Revert/Ignore
   - Use case: Development, testing, allow manual tweaks
   - Risk: Drift accumulates if not addressed

3. ignore (Monitoring Only):
   - Agent reports drift
   - No automatic or manual action triggered
   - Use case: Informational only, legacy systems
   - Risk: Config drift grows uncontrolled

Per-Module Policies:
- system_config: auto_revert (critical)
- vpn_interfaces: report_and_ask (allow testing)
- firewall_config: report_and_ask (safety - admin review)
- routing_config: auto_revert (routing should be declarative)
```

### UI: Drift Management Interface

```
┌────────────────────────────────────────────────────────┐
│ Agent: server1.example.com                             │
│ Module: Firewall Configuration                         │
├────────────────────────────────────────────────────────┤
│ Status: ⚠️ Drift Detected (3 items)                    │
│                                                        │
│ Drift Item #1: [+] Rule Added                         │
│ ┌────────────────────────────────────────────────────┐ │
│ │ Resource: iptables_rule                            │ │
│ │ Path: firewall.iptables[5]                         │ │
│ │ Detected: 2025-10-03 14:30:00                      │ │
│ │                                                    │ │
│ │ Actual Value (from system):                        │ │
│ │   chain: INPUT                                     │ │
│ │   protocol: tcp                                    │ │
│ │   destination_port: 8080                           │ │
│ │   action: ACCEPT                                   │ │
│ │   comment: "Manual HTTP alt port"                  │ │
│ │                                                    │ │
│ │ Actions:                                           │ │
│ │ ┌──────────────────────────────────────────────┐  │ │
│ │ │ [ Accept & Update Desired State ]            │  │ │
│ │ │   → Add this rule to desired config          │  │ │
│ │ │                                              │  │ │
│ │ │ [ Revert to Desired State ]                  │  │ │
│ │ │   → Delete this rule from system            │  │ │
│ │ │   ⚠️  Warning: This will close port 8080     │  │ │
│ │ │                                              │  │ │
│ │ │ [ Ignore This Drift ]                        │  │ │
│ │ │   → Keep rule, don't update desired state   │  │ │
│ │ │   ℹ️  Will be detected again on next check   │  │ │
│ │ └──────────────────────────────────────────────┘  │ │
│ └────────────────────────────────────────────────────┘ │
│                                                        │
│ Drift Item #2: [~] Value Modified                     │
│ (similar UI...)                                        │
└────────────────────────────────────────────────────────┘
```

---

## SAFETY & ROLLBACK MECHANISMS

### Pre-Apply Validation

```go
type ConfigValidator interface {
    Validate(desired DesiredState) error
}

// WireGuard Validator
func (v *WireGuardValidator) Validate(config WireGuardConfig) error {
    // Validate interface addresses
    for _, addr := range config.Interface.Address {
        if !isValidCIDR(addr) {
            return fmt.Errorf("invalid CIDR: %s", addr)
        }
        if !isPrivateIPRange(addr) {
            return fmt.Errorf("only private IP ranges allowed: %s", addr)
        }
    }

    // Validate listen port
    if config.Interface.ListenPort < 1024 || config.Interface.ListenPort > 65535 {
        return fmt.Errorf("invalid listen port: %d", config.Interface.ListenPort)
    }

    // Validate peers
    for _, peer := range config.Peers {
        if !isValidBase64Key(peer.PublicKey) {
            return fmt.Errorf("invalid peer public key")
        }
        for _, allowedIP := range peer.AllowedIPs {
            if !isValidCIDR(allowedIP) {
                return fmt.Errorf("invalid peer allowed IP: %s", allowedIP)
            }
        }
    }

    return nil
}

// Iptables Validator
func (v *IptablesValidator) Validate(rules []IptablesRule) error {
    for _, rule := range rules {
        // Reject dangerous blanket rules
        if rule.Action == "DROP" && rule.Interface == "" && rule.Source == "" {
            return fmt.Errorf("blanket DROP rules forbidden")
        }

        // Validate source/dest IPs
        if rule.Source != "" && !isValidCIDR(rule.Source) {
            return fmt.Errorf("invalid source IP: %s", rule.Source)
        }

        // Require comment for custom rules
        if rule.Comment == "" {
            return fmt.Errorf("iptables rules must have comment")
        }
    }
    return nil
}
```

### Automatic Rollback on Failure

```go
type Executor interface {
    Apply(desired DesiredState) error
    Rollback(snapshot Snapshot) error
}

// Generic Apply with Rollback
func (r *Reconciler) ApplyWithRollback(module string, executor Executor, desired DesiredState) error {
    // 1. Create snapshot of current state
    snapshot, err := executor.CreateSnapshot()
    if err != nil {
        return fmt.Errorf("failed to create snapshot: %w", err)
    }

    // 2. Validate desired state
    if err := executor.Validate(desired); err != nil {
        return fmt.Errorf("validation failed: %w", err)
    }

    // 3. Apply changes
    err = executor.Apply(desired)
    if err != nil {
        log.Printf("ERROR: Apply failed, attempting rollback: %v", err)

        // 4. Automatic rollback on failure
        if rollbackErr := executor.Rollback(snapshot); rollbackErr != nil {
            log.Printf("CRITICAL: Rollback failed: %v", rollbackErr)
            return fmt.Errorf("apply failed and rollback failed: %w", err)
        }

        log.Printf("SUCCESS: Rollback completed, system restored")
        return fmt.Errorf("apply failed, rolled back: %w", err)
    }

    // 5. Verify new state works
    if err := executor.VerifyState(); err != nil {
        log.Printf("ERROR: Verification failed, rolling back: %v", err)
        executor.Rollback(snapshot)
        return fmt.Errorf("verification failed: %w", err)
    }

    log.Printf("SUCCESS: Applied and verified")
    return nil
}
```

### Rollback Strategies per Executor

**WireGuardExecutor:**
```go
func (e *WireGuardExecutor) CreateSnapshot() (Snapshot, error) {
    // Backup current config files
    snapshot := Snapshot{
        ConfigFiles: make(map[string]string),
    }

    // Copy all .conf files
    files, _ := filepath.Glob("/etc/wireguard/*.conf")
    for _, file := range files {
        content, _ := ioutil.ReadFile(file)
        snapshot.ConfigFiles[file] = string(content)
    }

    // Get current interface status
    interfaces, _ := exec.Command("wg", "show", "interfaces").Output()
    snapshot.ActiveInterfaces = strings.Fields(string(interfaces))

    return snapshot, nil
}

func (e *WireGuardExecutor) Rollback(snapshot Snapshot) error {
    // Restore config files
    for path, content := range snapshot.ConfigFiles {
        ioutil.WriteFile(path, []byte(content), 0600)
    }

    // Restart interfaces
    for _, iface := range snapshot.ActiveInterfaces {
        exec.Command("wg-quick", "down", iface).Run()
        exec.Command("wg-quick", "up", iface).Run()
    }

    return nil
}
```

**IptablesExecutor:**
```go
func (e *IptablesExecutor) CreateSnapshot() (Snapshot, error) {
    snapshot := Snapshot{}

    // Save current iptables rules
    ipv4Rules, _ := exec.Command("iptables-save").Output()
    snapshot.IptablesIPv4 = string(ipv4Rules)

    ipv6Rules, _ := exec.Command("ip6tables-save").Output()
    snapshot.IptablesIPv6 = string(ipv6Rules)

    return snapshot, nil
}

func (e *IptablesExecutor) Rollback(snapshot Snapshot) error {
    // Restore iptables rules
    cmd := exec.Command("iptables-restore")
    cmd.Stdin = strings.NewReader(snapshot.IptablesIPv4)
    if err := cmd.Run(); err != nil {
        return fmt.Errorf("failed to restore ipv4 rules: %w", err)
    }

    cmd = exec.Command("ip6tables-restore")
    cmd.Stdin = strings.NewReader(snapshot.IptablesIPv6)
    if err := cmd.Run(); err != nil {
        return fmt.Errorf("failed to restore ipv6 rules: %w", err)
    }

    return nil
}
```

**OpenVPNExecutor:**
```go
func (e *OpenVPNExecutor) CreateSnapshot() (Snapshot, error) {
    snapshot := Snapshot{
        OpenVPNConfigs: make(map[string]string),
    }

    // Backup OpenVPN config files
    files, _ := filepath.Glob("/etc/openvpn/server/*.conf")
    for _, file := range files {
        content, _ := ioutil.ReadFile(file)
        snapshot.OpenVPNConfigs[file] = string(content)
    }

    // Get running instances
    processes, _ := exec.Command("systemctl", "list-units", "openvpn@*", "--no-pager").Output()
    snapshot.RunningInstances = parseRunningInstances(string(processes))

    return snapshot, nil
}

func (e *OpenVPNExecutor) Rollback(snapshot Snapshot) error {
    // Stop all OpenVPN instances
    exec.Command("systemctl", "stop", "openvpn@*").Run()

    // Restore config files
    for path, content := range snapshot.OpenVPNConfigs {
        ioutil.WriteFile(path, []byte(content), 0600)
    }

    // Restart previously running instances
    for _, instance := range snapshot.RunningInstances {
        exec.Command("systemctl", "start", fmt.Sprintf("openvpn@%s", instance)).Run()
    }

    return nil
}
```

---

## API SPECIFICATION

### Gateway → Agent Endpoints

```
GET /api/v1/agent/{agent_id}/desired-state/{module}
Description: Agent fetches desired configuration for a module
Response:
{
  "agent_id": "server1",
  "module": "vpn_interfaces",
  "version": 12,
  "desired_state": {...},
  "drift_policy": "report_and_ask",
  "auto_apply": true
}
```

```
POST /api/v1/agent/{agent_id}/actual-state/{module}
Description: Agent reports current actual state after reconciliation
Request:
{
  "agent_id": "server1",
  "module": "vpn_interfaces",
  "version_applied": 12,
  "actual_state": {...},
  "apply_status": "success",
  "apply_duration_ms": 1250,
  "changes_made": [
    {
      "action": "created",
      "resource": "wg_interface",
      "name": "wgMobile1"
    }
  ]
}
```

```
POST /api/v1/agent/{agent_id}/drift
Description: Agent reports detected configuration drift
Request:
{
  "agent_id": "server1",
  "module": "firewall_config",
  "drift_items": [
    {
      "drift_type": "added",
      "resource_type": "iptables_rule",
      "resource_path": "firewall.iptables[5]",
      "expected_value": null,
      "actual_value": {...}
    }
  ],
  "detected_at": "2025-10-03T14:30:00Z"
}
```

### Admin UI → Gateway Endpoints

```
GET /api/v1/admin/agents
Description: List all agents with status
Response:
{
  "agents": [
    {
      "agent_id": "server1",
      "hostname": "server1.example.com",
      "public_ip": "203.0.113.10",
      "status": "active",
      "last_seen": "2025-10-03T14:45:00Z",
      "modules": [
        {
          "module": "vpn_interfaces",
          "version": 12,
          "status": "applied",
          "drift_detected": false
        }
      ]
    }
  ]
}
```

```
POST /api/v1/admin/agent/{agent_id}/config/{module}
Description: Admin updates desired configuration via UI
Request:
{
  "module": "vpn_interfaces",
  "desired_state": {...},
  "change_reason": "Added new WireGuard interface for remote workers",
  "notify_agent": true
}
Response:
{
  "success": true,
  "module_version": 13,
  "message": "Configuration updated, agent notified"
}
```

```
GET /api/v1/admin/agent/{agent_id}/drift
Description: Get all unresolved drift items for agent
Response:
{
  "agent_id": "server1",
  "drift_items": [...]
}
```

```
POST /api/v1/admin/agent/{agent_id}/drift/{drift_id}/resolve
Description: Admin resolves a drift item
Request:
{
  "resolution": "accepted_update_desired",
  "notes": "Port 8080 needed for monitoring, adding to firewall config"
}
```

```
POST /api/v1/admin/agent/{agent_id}/rollback/{module}
Description: Rollback module to previous version
Request:
{
  "module": "firewall_config",
  "target_version": 7,
  "reason": "Revert firewall changes that broke connectivity"
}
```

---

## DEPLOYMENT & BOOTSTRAP

### Agent Installation Script

```bash
#!/bin/bash
# install-agent.sh - Privycs Agent Installer

set -e

GATEWAY_URL="${GATEWAY_URL:-wss://app.privycs.com/ws}"
AGENT_ID="${AGENT_ID:-$(hostname)}"
AUTH_TOKEN="${AUTH_TOKEN}"

echo "Installing Privycs Agent..."
echo "Gateway URL: $GATEWAY_URL"
echo "Agent ID: $AGENT_ID"

# 1. Detect OS
if [ -f /etc/os-release ]; then
    . /etc/os-release
    OS=$ID
    VERSION=$VERSION_ID
else
    echo "ERROR: Cannot detect OS"
    exit 1
fi

echo "Detected OS: $OS $VERSION"

# 2. Install dependencies
case $OS in
    ubuntu|debian)
        apt-get update
        apt-get install -y wireguard wireguard-tools iptables systemd curl
        ;;
    centos|rhel|rocky)
        yum install -y epel-release
        yum install -y wireguard-tools iptables systemd curl
        ;;
    *)
        echo "ERROR: Unsupported OS: $OS"
        exit 1
        ;;
esac

# 3. Download Agent Binary
ARCH=$(uname -m)
DOWNLOAD_URL="https://app.privycs.com/download/agent/latest/${ARCH}/privycs-agent"

echo "Downloading agent from $DOWNLOAD_URL..."
curl -sSL -o /usr/local/bin/privycs-agent "$DOWNLOAD_URL"
chmod +x /usr/local/bin/privycs-agent

# 4. Create systemd service
cat > /etc/systemd/system/privycs-agent.service <<EOF
[Unit]
Description=Privycs VPN Management Agent
After=network.target

[Service]
Type=simple
ExecStart=/usr/local/bin/privycs-agent \\
    --gateway-url $GATEWAY_URL \\
    --agent-id $AGENT_ID \\
    --auth-token $AUTH_TOKEN
Restart=always
RestartSec=10
User=root
StandardOutput=journal
StandardError=journal

[Install]
WantedBy=multi-user.target
EOF

# 5. Enable and start service
systemctl daemon-reload
systemctl enable privycs-agent
systemctl start privycs-agent

echo "✅ Privycs Agent installed and started"
echo "Status: systemctl status privycs-agent"
echo "Logs: journalctl -u privycs-agent -f"
```

### Agent Registration Flow

```
1. Agent starts: /usr/local/bin/privycs-agent --gateway-url wss://... --agent-id server1

2. Agent connects to Gateway WebSocket

3. Gateway authenticates Agent (via auth_token)

4. Gateway creates/updates agent_configurations record

5. Gateway sends initial encryption key:
   {
     "type": "agent_encryption_key",
     "key": "64-char-hex-aes-key"
   }

6. Agent stores encryption key in memory

7. Agent starts reconciliation loop:
   - Fetch desired_state for each module
   - Apply initial configuration
   - Report actual_state
   - Enter normal polling mode

8. Gateway UI shows Agent status: "Active - All modules applied"
```

---

## IMPLEMENTATION PHASES

### Phase 1: Foundation (Week 1-2)

**Database Schema:**
- ✅ Create tables: agent_configurations, agent_config_modules, agent_config_history, agent_config_drift, agent_apply_actions

**Gateway API:**
- ✅ Implement GET /api/v1/agent/{id}/desired-state/{module}
- ✅ Implement POST /api/v1/agent/{id}/actual-state/{module}
- ✅ Implement POST /api/v1/agent/{id}/drift
- ✅ Implement Admin endpoints for config management

**Agent Core:**
- ✅ Reconciler loop skeleton
- ✅ Module-based architecture
- ✅ WebSocket config_updated event handling
- ✅ Dry-run mode (no actual system changes yet)

**UI:**
- ✅ Agent Configuration Editor (YAML/JSON)
- ✅ Agent Status Dashboard

---

### Phase 2: WireGuard Executor (Week 3-4)

**WireGuardExecutor:**
- ✅ Parse /etc/wireguard/*.conf
- ✅ Generate wg-quick config from desired_state
- ✅ Implement wg-quick up/down
- ✅ Implement systemctl enable/start
- ✅ Snapshot and rollback logic
- ✅ Validation layer

**Testing:**
- ✅ Create test interface
- ✅ Add peers
- ✅ Verify NAT rules applied
- ✅ Test rollback on failure

---

### Phase 3: System & Firewall Executors (Week 5-6)

**SystemExecutor:**
- ✅ Apply sysctl values
- ✅ Verify kernel modules loaded
- ✅ Package installation (apt/yum)
- ✅ Rollback sysctl

**IptablesExecutor:**
- ✅ Parse iptables-save output
- ✅ Generate rules from desired_state
- ✅ Apply via iptables/iptables-restore
- ✅ IPv6 support (ip6tables)
- ✅ Snapshot and rollback
- ✅ Critical safety checks (no blanket DROP)

---

### Phase 4: OpenVPN Support (Week 7-10)

**OpenVPNExecutor:**
- ✅ Parse /etc/openvpn/server/*.conf
- ✅ Generate OpenVPN config from desired_state
- ✅ PKI Management (Easy-RSA integration)
- ✅ systemctl openvpn@ service management
- ✅ Client certificate generation
- ✅ Management interface integration
- ✅ Snapshot and rollback

**Database:**
- ✅ openvpn_servers table
- ✅ openvpn_clients table
- ✅ openvpn_connections table

**UI:**
- ✅ OpenVPN instance management
- ✅ Client certificate generation/download
- ✅ .ovpn file export

---

### Phase 5: Drift Detection & Resolution (Week 11-12)

**Agent:**
- ✅ Implement drift calculation (deep diff)
- ✅ Drift reporting to Gateway
- ✅ Policy-based reconciliation

**Gateway:**
- ✅ Drift storage and tracking
- ✅ Drift alerts

**UI:**
- ✅ Drift Dashboard
- ✅ Drift resolution actions (Accept/Revert/Ignore)
- ✅ Drift history and trends

---

### Phase 6: Advanced Features (Week 13+)

- ✅ Routing configuration management
- ✅ DNS configuration (systemd-resolved, dnsmasq)
- ✅ Multi-agent orchestration
- ✅ Agent clustering (HA scenarios)
- ✅ Performance optimization
- ✅ Advanced monitoring and analytics

---

## SECURITY CONSIDERATIONS

### Least Privilege

```yaml
Agent Permissions:
  - Runs as root (required for iptables, wg-quick, systemd)
  - BUT: Whitelist of allowed operations
  - Validation layer blocks dangerous commands
  - No shell execution of arbitrary commands
  - All system calls go through Executors

Validation Examples:
  - No rm -rf / style commands
  - No blanket firewall DROP rules
  - No modifications outside /etc/wireguard, /etc/openvpn
  - IP addresses must be private ranges
  - Ports must be in allowed ranges
```

### Audit Trail

```yaml
All actions logged:
  - agent_apply_actions table: Every Apply/Rollback
  - agent_config_history: Every config change
  - Standard syslog: All system command executions

Logs sent to Gateway:
  - Real-time streaming via WebSocket
  - Stored in centralized logs table
  - Immutable (append-only)
  - Searchable in UI
```

### Encrypted Communication

```yaml
All communication encrypted:
  - WebSocket: TLS 1.3 (wss://)
  - Keys: AES-256-GCM double encryption
  - Certificates: mTLS for Agent auth (optional)
```

---

## OPEN QUESTIONS

### 1. Key Generation Location

**Option A: Gateway generates keys**
- Pro: Centralized control, easier backup
- Con: Gateway must send private keys to Agent (even encrypted)

**Option B: Agent generates keys**
- Pro: Private keys never leave server
- Con: Gateway doesn't know keys (can't decrypt for UI display)

**Recommendation:** Hybrid
- WireGuard: Agent generates, sends encrypted to Gateway
- OpenVPN: Gateway generates (PKI management centralized)

### 2. Multi-Tenancy

**Future Consideration:**
- Multiple tenants sharing infrastructure?
- Isolated Agent groups per tenant?
- Separate databases vs. tenant_id column?

**Current:** Single tenant, revisit when needed

### 3. Agent Updates

**How to update Agent binary?**
- Auto-update from Gateway?
- Manual systemctl restart after download?
- Rolling updates for multi-agent setups?

**Recommendation:** Phase 6 feature

---

## GLOSSARY

**Agent:** Server-side daemon running on VPN server (e.g., server1.example.com)

**Peer:** Client-side VPN connection (e.g., Remotesite router, Alice's iPad)

**Module:** Independent configuration unit (system_config, vpn_interfaces, firewall_config, routing_config)

**Desired State:** Configuration as defined by admin in Gateway

**Actual State:** Current configuration as read from system by Agent

**Drift:** Difference between Desired State and Actual State

**Reconciliation:** Process of making Actual State match Desired State

**Executor:** Plugin that applies configuration for specific subsystem (WireGuard, OpenVPN, iptables)

**Rollback:** Reverting to previous configuration snapshot on failure

---

## CONCLUSION

This architecture provides:

✅ **Scalability:** Hundreds of Agents, thousands of VPN endpoints
✅ **Security:** Encrypted keys, validation, audit trails, rollback
✅ **Flexibility:** Modular config, per-module policies, multi-protocol VPN
✅ **Maintainability:** Declarative config, IaC principles, version control
✅ **Reliability:** Automatic rollback, drift detection, health monitoring
✅ **Extensibility:** Plugin-based executors, easy to add new protocols

**Next Step:** Begin implementation with Phase 1 (Database Schema + API Endpoints)

---

**END OF DOCUMENT**

# VPN Management

[Back to Index](README.md) | [Overview](overview.md) | [Frontend Pages](frontend-pages.md) | [API Reference](api-reference.md)

---

## Overview

Privycs manages three VPN protocols through a unified interface. Each protocol has dedicated setup wizards, configuration management, peer/client handling, and monitoring. All protocols share common concepts: interfaces (server endpoints), connections (client peers), overlay exits (privacy routing), and templates (reusable configurations).

---

## WireGuard

### Interface Management

**Route**: `/vpn/wireguard/interfaces`

WireGuard interfaces are the server-side VPN endpoints that clients connect to.

**Interface Roles:**
- **Server**: Standard VPN server accepting client connections
- **Overlay Clients**: Exit node for privacy routing (clients connect, traffic exits through overlay providers)
- **Overlay Providers**: Connection to external VPN providers (traffic routed through their network)
- **Routing**: Inter-site routing interface for network interconnection

**Creation Methods:**
1. **Setup Wizard** (recommended): Step-by-step guided configuration
2. **Expert Mode**: Manual configuration with full parameter control

**Interface Parameters:**
| Parameter | Description | Default |
|-----------|-------------|---------|
| Name | Interface name (max 15 chars for Linux) | `wg0`, `wg1`, ... |
| Agent | Site to deploy on | Required |
| Role | Interface role (server/overlay_clients/overlay_providers/routing) | server |
| Listen Port | UDP port for WireGuard | 51820 |
| Address | Interface IP with CIDR (e.g., `10.100.10.1/24`) | Auto-suggested |
| MTU | Maximum Transmission Unit | 1420 |
| DNS | DNS servers pushed to clients | Agent's DNS |
| PostUp/PostDown | Shell commands on interface up/down | iptables NAT rules |
| Autostart | Start interface on agent boot | Yes |

**API Endpoints:**
- `GET /api/v1/interfaces` - List all WireGuard interfaces
- `POST /api/v1/interfaces` - Create interface
- `GET /api/v1/interfaces/{id}` - Get interface details
- `PUT /api/v1/interfaces/{id}` - Update interface
- `DELETE /api/v1/interfaces/{id}` - Delete interface
- `POST /api/v1/interfaces/{id}/start` - Start interface
- `POST /api/v1/interfaces/{id}/stop` - Stop interface

### Peer Management

**Route**: `/vpn/wireguard/peers`

Peers are client connections to WireGuard interfaces.

**Peer Tabs:**
- **Standard Clients**: Traditional peer connections
- **Connect Clients**: Enrollment-based peer provisioning
- **VPN Exit Points**: Overlay exit peers
- **Geo**: Geographic distribution map
- **Templates**: Reusable peer configurations

**Adding Peers:**
1. **Add Simple**: Minimal fields (name, interface, key, IP)
2. **Add Manually**: Full configuration (all parameters)
3. **Add from Template**: Apply a saved template

**Peer Parameters:**
| Parameter | Description |
|-----------|-------------|
| Peer Name | Display name (optional, max 15 bytes for overlay_providers) |
| Device Type | Client device type (desktop, mobile, server, etc.) |
| Interface | Target WireGuard interface |
| Public Key | Client's WireGuard public key (auto-generated or manual) |
| Preshared Key | Additional symmetric encryption (optional) |
| Peer IP (IPv4) | Client's tunnel IP address (auto-suggested) |
| Peer IP (IPv6) | Client's IPv6 tunnel address (optional) |
| Endpoint | Client's public IP:port (for site-to-site/provider) |
| Persistent Keepalive | NAT keepalive interval in seconds (25 recommended) |
| Allowed IPs | Networks routed through this peer |
| Tunnel Type | Full tunnel (all traffic) or Split tunnel (specific networks) |
| Bypass Networks | Networks excluded from VPN routing (overlay_clients only) |
| Assigned User | Link peer to a user account |
| Access Duration | Time-limited access (1h, 4h, 8h, 24h, 7d, 30d, permanent) |

**Key Generation:**
- `POST /api/v1/wireguard/generate-keypair` - Generate WireGuard key pair
- `POST /api/v1/wireguard/generate-psk` - Generate preshared key

**AllowedIPs Calculator:**
The AllowedIPs Generator modal provides subnet calculation with presets:
- Full Tunnel: `0.0.0.0/0, ::/0`
- Split Tunnel (Exclude Local): Full tunnel minus RFC1918
- Comprehensive Exclusion: Full tunnel minus all private/link-local/multicast
- Server Network Only: Just the server's subnet

Common exclusion sets: Private Networks (RFC1918 + ULA), Loopback, Link-Local, Multicast.

### Client Configuration Export

Peers can export their configuration as:
- **QR Code**: Scan with WireGuard mobile app
- **`.conf` File**: Download WireGuard configuration file
- **Connect Client**: Enrollment-based provisioning

---

## OpenVPN

### Interface Management

**Route**: `/vpn/openvpn/interfaces`

**Interface Types:**
- Server (TUN/TAP mode)
- Client
- Overlay exit

**Interface Parameters:**
| Parameter | Description |
|-----------|-------------|
| Name | Interface name |
| Agent | Target site |
| Protocol | UDP or TCP |
| Port | Listen port (default: 1194) |
| Device | TUN (layer 3) or TAP (layer 2) |
| Topology | Subnet or net30 |
| Server Network | VPN subnet (e.g., `10.8.0.0/24`) |
| Cipher | Encryption algorithm |
| Auth | HMAC algorithm |
| TLS Auth | Additional TLS authentication key |
| Compression | LZO, LZ4, or none |
| DNS | Pushed DNS servers |
| Routes | Networks pushed to clients |

### PKI Management

**Route**: `/vpn/openvpn/pki`

OpenVPN requires a Public Key Infrastructure:

- **Certificate Authorities (CAs)**: Root CAs for signing client/server certificates
- **Server Certificates**: Per-interface server identity
- **Client Certificates**: Per-client authentication
- **Certificate Revocation List (CRL)**: Revoked client certificates
- **Diffie-Hellman Parameters**: Key exchange parameters
- **TLS Auth Keys**: Additional authentication layer

**PKI Operations:**
- Create CA with custom parameters
- Generate server certificates
- Issue client certificates
- Revoke certificates
- Regenerate certificates
- Update CRL
- Import existing PKI

### Client Management

**Route**: `/vpn/openvpn/clients`

**Client Parameters:**
| Parameter | Description |
|-----------|-------------|
| Client Name | Unique identifier |
| Interface | Target OpenVPN server |
| Template | Apply preset configuration |
| Common Name | Certificate CN |
| Tunnel Type | Full or split tunnel |
| Push Routes | Networks to push to client |
| Redirect Gateway | Route all traffic through VPN |

**Client Operations:**
- Create/delete client certificates
- Disconnect active clients
- Revoke/regenerate certificates
- Export .ovpn configuration file
- Apply templates for consistent configuration

---

## IPSec/IKEv2

### Interface Management

**Route**: `/vpn/ipsec/interfaces`

IPSec interfaces use strongSwan (swanctl) for IKEv2 connections.

**Interface Types:**
- **Road Warrior**: Remote access VPN for mobile/remote workers
- **Site-to-Site**: Network interconnection between sites
- **Overlay Exit**: Exit node for privacy routing
- **Overlay Clients**: Accept client connections for overlay routing

**Interface Parameters:**
| Parameter | Description |
|-----------|-------------|
| Name | Connection name |
| Agent | Target site |
| Type | Road warrior / site-to-site / overlay |
| Local Address | Server's address |
| Remote Address | Client address or `%any` |
| Local Subnets | Networks behind this server |
| Remote Subnets | Networks behind the client |
| IKE Version | IKEv2 (recommended) |
| IKE Proposals | Encryption, integrity, DH group |
| ESP Proposals | Child SA encryption, integrity |
| Auth Method | PSK, EAP, or Certificate |
| DPD Delay | Dead Peer Detection interval |
| DPD Action | clear, restart, or trap |
| Rekey Time | IKE rekey interval |
| Reauth Time | Re-authentication interval |

### EAP Authentication
IPSec supports EAP (Extensible Authentication Protocol) for user-based authentication:
- EAP-MSCHAPv2 (username/password, supported by all platforms)
- Certificate-based EAP-TLS

### Mobile Profiles

IPSec generates platform-specific configuration profiles:
- **iOS/macOS mobileconfig**: XML profile with IKEv2 settings, VPN-on-demand rules, DNS-over-TLS override
- **Android**: StrongSwan client configuration
- **Windows**: IKEv2 connection settings

**iOS-specific features:**
- `IncludeAllNetworks` + `ExcludeLocalNetworks` for full DNS routing
- DoT configuration to override Apple's ODoH (prevents DNS bypass)
- Deterministic UUID v5 for profile replacement on reinstall
- Profile signing with Let's Encrypt certificates

### Client Management

**Route**: `/vpn/ipsec/clients`

IPSec clients are managed through connections and certificate issuance.

**Client Parameters:**
| Parameter | Description |
|-----------|-------------|
| Name | Client identifier |
| Interface | Target IPSec connection |
| Auth Method | EAP or Certificate |
| EAP Username | For EAP authentication |
| EAP Password | For EAP authentication |
| Certificate | Issued X.509 certificate |
| Virtual IP Pool | IP range for client addresses |
| DNS | Pushed DNS servers |

---

## Unified Views

### Unified Interfaces

**Route**: `/vpn/unified/interfaces`

Combines all WireGuard, OpenVPN, and IPSec interfaces in a single view with protocol filtering.

### Unified Connections

**Route**: `/vpn/unified/connections`

**Tabs:**
- **Overview**: All peer/client connections across protocols
- **Connect**: Enrollment-based client provisioning
- **Templates**: Connection templates across protocols
- **Site-to-Site**: Quick site-to-site link management

### Unified Exit Points

**Route**: `/vpn/unified/exits`

Combined overlay exit point management across all protocols with health status and traffic metrics.

### Unified Certificates

**Route**: `/vpn/certificates`

Combined OpenVPN + IPSec certificate management:
- **CAs tab**: Certificate Authorities across both protocols
- **List tab**: All issued certificates

---

## Site-to-Site Wizard

**Route**: `/connectivity/site-to-site`

The Quick Site-to-Site Wizard creates VPN tunnels between any two sites with minimal configuration:

**Wizard Steps:**
1. **Select Sites**: Choose two agents from a site selector
2. **Configure Networks**: Select networks to share between sites (using NetworkSelector with full network catalog)
3. **Review & Deploy**: Confirm and deploy

**What the wizard does automatically:**
1. Detects public IPs from agent configurations
2. Finds available WireGuard ports (starting from 51830)
3. Generates WireGuard key pairs on both agents
4. Creates WireGuard interfaces on both agents
5. Adds bidirectional peers with proper AllowedIPs
6. Starts interfaces and verifies connectivity
7. Creates tracking record in `site_to_site_links` table

**Link Status Lifecycle:** `pending` -> `deploying` -> `connected` | `error` -> `deleted`

**Limitations:**
- WireGuard protocol only (fastest and simplest for S2S)
- Requires direct IP connectivity between sites (no relay)
- Interface name limited to 12 chars + `wg_` prefix

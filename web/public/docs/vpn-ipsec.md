# IPSec/IKEv2 Guide

[Back to Index](README.md) | [WireGuard Guide](vpn-wireguard.md) | [OpenVPN Guide](vpn-openvpn.md) | [Site-to-Site](vpn-unified.md)

---

## Overview

IPSec with IKEv2 is the enterprise standard VPN protocol, natively supported by iOS, macOS, Windows, and Android without additional apps. Privycs uses **strongSwan** (swanctl) for IPSec management.

Navigate to **VPN** > **IPSec** > **Interfaces** to manage IPSec.

---

## Creating an Interface

1. Go to **VPN** > **IPSec** > **Interfaces**
2. Click **Create Interface** and select the type:

| Type | What it does | Use Case |
|------|-------------|----------|
| **Road Warrior** | Accepts remote client connections | Mobile workers, BYOD access |
| **Site-to-Site** | Connects two fixed networks | Office-to-office, datacenter interconnect |
| **Overlay Exit** | Exit node for privacy routing | Route client traffic through IPSec exits |

### Setup Wizard Steps

#### Step 1: Basic Configuration

| Field | What to enter | Notes |
|-------|--------------|-------|
| **Interface Type** | Road Warrior / Site-to-Site / Overlay | Determines further configuration options |
| **Agent** | Target site to deploy on | Required |
| **Connection Name** | Unique name for this connection | E.g., "office-vpn" or "roadwarrior" |
| **Local Address** | Server's address or `%any` | Use `%any` for dynamic IP |
| **Remote Address** | Client address or `%any` | `%any` for road warrior (unknown client IPs) |

#### Step 2: IKE Configuration

| Field | What to enter | Recommended |
|-------|--------------|-------------|
| **IKE Version** | IKEv2 | Always use IKEv2 unless legacy clients require IKEv1 |
| **Encryption** | AES-256 | AES-256 or ChaCha20 |
| **Integrity** | SHA-256 or SHA-384 | SHA-256 minimum |
| **DH Group** | Group 14 or higher | Group 14 (2048-bit) minimum, 19/20 (ECC) preferred |

#### Step 3: ESP Configuration (Child SA)

| Field | What to enter | Recommended |
|-------|--------------|-------------|
| **Encryption** | AES-256-GCM | GCM mode provides both encryption and integrity |
| **Integrity** | (included in GCM) | Only needed for non-GCM ciphers |
| **DH Group** | Same as IKE or "None" | Using a DH group enables PFS (Perfect Forward Secrecy) |

#### Step 4: Advanced Settings

| Field | What to enter | Default | Notes |
|-------|--------------|---------|-------|
| **DPD Delay** | Dead Peer Detection interval | 30s | How often to check if the peer is alive |
| **DPD Action** | What to do when peer is dead | `restart` | Options: clear (remove SA), restart (reconnect), trap (wait for traffic) |
| **Rekey Time** | IKE SA rekey interval | 4h | How often to renegotiate the IKE SA |
| **Reauth Time** | Re-authentication interval | 0 (disabled) | Force full re-authentication. Set to 24h for high-security environments |
| **NAT Traversal** | NAT-T encapsulation | Enabled | Required if either side is behind NAT |

#### Step 5: Review and Create

Verify all settings and click **Create**. The connection is deployed to the agent immediately.

---

## Authentication Methods

### EAP (Username/Password)

Best for **Road Warrior** setups. Users authenticate with username and password (EAP-MSCHAPv2).

**Managing EAP Users:**
1. Go to the IPSec interface detail page
2. Navigate to the **EAP Users** section
3. Click **Add User**:
   - **Username**: User's login name
   - **Password**: User's password
4. Users can now connect with these credentials on any platform

### Certificate-Based

Best for **Site-to-Site** and high-security deployments.

1. Go to **VPN** > **Certificates**
2. Issue certificates from your CA
3. Deploy certificates to both endpoints
4. Configure the connection to use certificate authentication

---

## Mobile Profiles

IPSec generates ready-to-use configuration profiles for mobile devices.

### iOS / macOS (mobileconfig)

1. Go to the connection detail page
2. Click **Download Mobile Profile**
3. The `.mobileconfig` file includes:
   - IKEv2 connection settings
   - Server address (resolved to IP for iOS compatibility)
   - VPN-on-demand rules
   - DNS-over-TLS configuration (prevents iOS from bypassing VPN DNS)
   - `IncludeAllNetworks` + `ExcludeLocalNetworks` for full DNS routing
4. Send the profile to the user (AirDrop, email, or web download)
5. User opens the file on their device and installs the profile

**Important iOS DNS detail**: iOS normally uses Apple's encrypted DNS (ODoH through Cloudflare), which bypasses VPN DNS on port 53. Privycs automatically configures DNS-over-TLS to your CoreDNS server, which overrides this behavior after VPN connects. Internal domains resolve correctly.

### Android

1. Download the **strongSwan VPN Client** from Google Play
2. Configure with the connection details shown on the interface page
3. Or import the provided configuration

### Windows

1. Use the built-in Windows VPN client
2. Add a VPN connection with type "IKEv2"
3. Enter the server address and credentials shown on the interface page

---

## Client Management

Navigate to **VPN** > **IPSec** > **Clients**.

### Connection Status

For each connected client:
- **Remote ID**: Client identity
- **Virtual IP**: Assigned VPN IP (IPv4 and/or IPv6)
- **Endpoint IP**: Client's public IP
- **Traffic**: Bytes in/out from the Child SA
- **Connection Duration**: How long the client has been connected

### Client IP Change Detection (MOBIKE)

IPSec supports MOBIKE (IKEv2 Mobility and Multihoming). When a client changes networks (e.g., WiFi to cellular), the connection migrates without disconnecting. Privycs detects and logs these IP changes.

---

## Site-to-Site IPSec

For connecting two networks:

1. Create a **Site-to-Site** interface on Site A
2. Configure:
   - **Local Subnets**: Networks behind Site A (e.g., `10.0.1.0/24`)
   - **Remote Subnets**: Networks behind Site B (e.g., `10.0.2.0/24`)
   - **Remote Address**: Site B's public IP
3. Create the mirror configuration on Site B
4. Both sides initiate and establish the tunnel

For simpler WireGuard-based S2S, see the [Quick S2S Wizard](vpn-unified.md).

---

## Connection Templates

Save frequently-used IKE/ESP configurations as templates:

1. Go to **Clients** > **Templates** tab
2. Click **Add Template**
3. Configure IKE proposals, ESP proposals, DPD, and other settings
4. Name and save

Apply templates when creating new connections to ensure consistent security parameters.

---

## Monitoring IPSec

### SA Monitor

Privycs polls `swanctl --list-sas` every 10 seconds to track Security Association state. Disconnect detection uses **3 consecutive poll misses** (30 seconds) to avoid false positives from transient swanctl hiccups.

### Traffic Metrics

Per-connection metrics include:
- Bytes in/out from Child SAs
- Packets in/out
- Latency to virtual IPs (via ICMP ping)

---

## Troubleshooting

| Problem | Solution |
|---------|----------|
| IKE negotiation fails | Verify IKE proposals match on both sides. Check that port 500/4500 UDP is open |
| NAT traversal issues | Ensure NAT-T is enabled on both sides. Port 4500 UDP must be open |
| iOS can't resolve internal domains | Verify CoreDNS DoT is configured on port 853. Check the mobileconfig includes DNS settings |
| Frequent re-authentications | Increase Rekey Time. Check DPD settings aren't too aggressive |
| One side shows connected, other doesn't | Check IP addresses and remote ID. Verify pre-shared key or certificates match |
| Connection drops when switching networks | Ensure MOBIKE is enabled (default in IKEv2) |

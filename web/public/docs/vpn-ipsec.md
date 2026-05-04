# IPSec/IKEv2 Guide

[Back to Index](README.md) | [WireGuard Guide](vpn-wireguard.md) | [OpenVPN Guide](vpn-openvpn.md) | [Site-to-Site](vpn-unified.md)

---

## Overview

IPSec with IKEv2 is the enterprise standard VPN protocol, natively supported by iOS, macOS, Windows, and Android without additional apps. Privycs uses **strongSwan** (swanctl) for IPSec management.

Navigate to **VPN** > **IPSec** > **Interfaces** to manage IPSec.

### Post-Quantum Status (Harvest-Now-Decrypt-Later)

By default, IPSec on Privycs uses classical elliptic-curve and modular Diffie-Hellman key agreement (ECP384 / ECP256 / MODP2048). These groups are broken by Shor's algorithm against a sufficiently large quantum computer, so traffic recorded today could in principle be decrypted later.

When you enable **PQ-Safe** on an interface (see [Post-Quantum Safe Connections](#post-quantum-safe-connections-rfc-8784-ppk) below), strongSwan mixes a 256-bit Postquantum Preshared Key into the IKE_AUTH exchange alongside the classical agreement. The tunnel then stays confidential as long as **either** input remains unbroken — the PPK is symmetric and not affected by Shor's algorithm. This is the same defence-in-depth WireGuard uses by default via Noise IKpsk2.

The PQ-Safe toggle is **opt-in** because mobile clients (iOS native VPN, Windows IKEv2) do not support PPK. Use it for strongSwan-to-strongSwan deployments where both ends are under your control.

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
| `NO_PROPOSAL_CHOSEN` after enabling PQ-Safe | Peer doesn't speak RFC 8784 PPK. Disable PQ-Safe on the interface or use a strongSwan ≥ 5.9.6 client |

---

## Post-Quantum Safe Connections (RFC 8784 PPK)

### Why this exists

Classical IKEv2 key agreement uses elliptic-curve or modular Diffie-Hellman, which Shor's algorithm breaks once a sufficiently large quantum computer becomes available. An attacker who records VPN traffic today could decrypt it later — the **Harvest-Now-Decrypt-Later** threat. RFC 8784 specifies a Postquantum Preshared Key (PPK) extension to IKEv2 that defends against this: a 256-bit symmetric key is mixed into the IKE_AUTH key derivation alongside the classical (EC)DH agreement, so the session key depends on both. Symmetric secrets are not broken by Shor's algorithm (Grover's halves the effective key length, and 256-bit symmetric is still ≥ 128-bit post-Grover, well within secure margins). The session therefore stays confidential as long as **either** input is intact.

This is the same logic WireGuard uses by default via the IKpsk2 handshake with its 256-bit preshared key.

### How to enable

1. Open **VPN** > **IPSec** > **Interfaces** > **Create Interface**.
2. Walk through the wizard normally.
3. On Step 4 (Advanced), tick the **PQ-Safe (Post-Quantum Resistant)** toggle.
4. Review on Step 5 — the summary will show `PQ-Safe: Enabled (RFC 8784 PPK)`.
5. Save.

What happens behind the scenes:

- The gateway generates a 256-bit PPK and a unique identifier on interface create.
- The secret is encrypted with the gateway master key (AES-256-GCM, the same scheme used for WireGuard private keys).
- When the agent starts the interface, the gateway decrypts the secret server-side and pushes both the identifier and the cleartext key over the agent's encrypted WebSocket.
- The agent renders a `ppk` secret block plus `ppk_id = ...` and `ppk_required = yes` on both local and remote auth blocks in `swanctl.conf`.
- strongSwan refuses any IKE_AUTH where the peer cannot prove possession of the same PPK.

### Compatibility

| Endpoint | PPK Support |
|---|---|
| **Privycs gateway ↔ Privycs agent** | Yes — both run strongSwan ≥ 5.9.6 |
| **Site-to-site between two strongSwan hosts** | Yes if both ≥ 5.9.6 |
| **iOS native VPN (NEVPN)** | No — Apple does not implement RFC 8784 |
| **Windows IKEv2** | No — Microsoft does not implement RFC 8784 |
| **Android strongSwan app** | Yes (with manual `swanctl.conf` edit) |
| **macOS native VPN** | No — same NEVPN as iOS |
| **Linux strongSwan** | Yes ≥ 5.9.6 |

The Privycs UI surface guards against the most common foot-gun by **defaulting the toggle off**. Turn it on only when both ends of the tunnel are under your control and run strongSwan. If you need to support mobile clients, leave PQ-Safe off on the roadwarrior interface and enable it only on a separate strongSwan-to-strongSwan interface.

### What gets recorded

The PPK identifier is stored in plaintext on `ipsec_interfaces.ppk_id` (it's public — sent over the wire in the PPK_IDENTITY notify before key derivation). The secret is stored encrypted in `ipsec_interfaces.ppk_secret_encrypted` (AES-256-GCM, master key never leaves the gateway). The agent never persists the cleartext secret — `swanctl.conf` is rewritten on every start.

If you back up the gateway, the encrypted secret travels with it. If you restore on a new gateway with a different master key, you must recreate the PQ-Safe interface (re-generate the PPK) — the old secret cannot be decrypted with a new key.

### Rotating the PPK

To rotate, recreate the interface (delete + create) with PQ-Safe enabled. Live rotation without a brief reconnect is not supported in this release; existing tunnels rekey their IKE_SA on the next lifetime boundary, but the PPK is bound at IKE_AUTH and survives rekeys.

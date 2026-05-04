# OpenVPN Guide

[Back to Index](README.md) | [WireGuard Guide](vpn-wireguard.md) | [IPSec Guide](vpn-ipsec.md) | [Site-to-Site](vpn-unified.md)

---

## Overview

OpenVPN is a mature, widely-supported VPN protocol. Use it when you need TCP support (for restrictive firewalls), TAP mode (layer 2 bridging), or compatibility with older clients.

Navigate to **VPN** > **OpenVPN** > **Interfaces** to manage OpenVPN.

### Post-Quantum Status (Harvest-Now-Decrypt-Later)

OpenVPN on Privycs is currently **not** post-quantum safe. The TLS control channel uses ECDHE for key agreement, which Shor's algorithm breaks against a sufficiently large quantum computer. `tls-crypt` provides a separate symmetric wrapping of the control channel against passive observers, but the session keys are derived from the TLS handshake itself, not from `tls-crypt`. Traffic recorded today could in principle be decrypted later.

A PQ-Safe path for OpenVPN (`tls-crypt-v2` with rotation, then OpenSSL 3.x with the OQS provider for hybrid PQ KEM in TLS) is on the Privycs roadmap as a separate release. Until then, when you need post-quantum confidentiality, use either:

- [WireGuard](vpn-wireguard.md) — PQ-Safe by default since v0.8.1.159 via Noise IKpsk2 PSK
- [IPSec with PQ-Safe enabled](vpn-ipsec.md#post-quantum-safe-connections-rfc-8784-ppk) — RFC 8784 PPK, opt-in per interface, strongSwan-to-strongSwan only

---

## Creating an Interface

1. Go to **VPN** > **OpenVPN** > **Interfaces**
2. Click **Create Interface**
3. The Setup Wizard guides you through configuration

### Interface Configuration

| Field | What to enter | Default | Notes |
|-------|--------------|---------|-------|
| **Name** | Interface name | -- | Unique identifier |
| **Agent** | Target site | -- | Required |
| **Protocol** | UDP or TCP | UDP | Use TCP if UDP is blocked by firewalls |
| **Port** | Listen port | 1194 | OpenVPN default |
| **Device** | TUN or TAP | TUN | TUN = Layer 3 (routing, recommended). TAP = Layer 2 (bridging) |
| **Topology** | Subnet or net30 | Subnet | Subnet is recommended. net30 is legacy |
| **Server Network** | VPN subnet | `10.8.0.0/24` | IP pool for VPN clients |
| **Cipher** | Encryption algorithm | AES-256-GCM | AES-256-GCM recommended for performance and security |
| **Auth** | HMAC algorithm | SHA256 | Used for packet authentication |
| **TLS Auth** | Extra authentication layer | Enabled | Adds an additional TLS key for anti-DoS protection |
| **Compression** | Traffic compression | None | LZO or LZ4 available but generally not recommended for encrypted traffic |
| **DNS** | DNS servers pushed to clients | Agent's DNS | Clients will use these DNS servers while connected |
| **Push Routes** | Networks to push to clients | -- | Tells clients which networks to route through the VPN |

---

## PKI Management (Certificates)

OpenVPN uses a Public Key Infrastructure for authentication. Navigate to **VPN** > **OpenVPN** > **PKI**.

### Certificate Authority (CA)

Before creating clients, you need a CA:

1. Go to **PKI** page
2. Click **Create CA**
3. Configure:

| Field | What to enter | Notes |
|-------|--------------|-------|
| **Common Name** | CA name | E.g., "Privycs VPN CA" |
| **Country** | 2-letter country code | E.g., "AT" |
| **Organization** | Your organization name | E.g., "My Company" |
| **Key Size** | RSA key size | 2048 or 4096 bits |
| **Validity** | CA certificate lifetime | 3650 days (10 years) recommended |

### Certificate Lifecycle

| Action | What it does | When to use |
|--------|-------------|-------------|
| **Create Client** | Generates a new client certificate signed by the CA | When adding a new user |
| **Revoke Certificate** | Adds the certificate to the CRL (Certificate Revocation List) | When removing access for a user |
| **Regenerate Certificate** | Creates a new certificate with the same CN | When a certificate is compromised or expired |
| **Update CRL** | Refreshes the revocation list on the server | After revoking any certificate |
| **Generate DH** | Creates Diffie-Hellman parameters | Required once per server. Takes a few minutes |
| **Generate TLS Auth** | Creates TLS authentication key | Additional security layer |

---

## Client Management

Navigate to **VPN** > **OpenVPN** > **Clients**.

### Adding a Client

**Quick Method (Add Simple):**

| Field | What to enter | Required | Notes |
|-------|--------------|----------|-------|
| **Client Name** | Unique identifier | Yes | Becomes the certificate Common Name |
| **Interface** | Target OpenVPN server | Yes | Select from your interfaces |
| **Template** | Apply preset config | No | Pre-fills settings |

**Full Method (Add Extended):**

Additional fields:
| Field | What to enter | Notes |
|-------|--------------|-------|
| **Tunnel Type** | Full or Split | Full routes all traffic, Split only specific networks |
| **Push Routes** | Networks to push | For split tunnel |
| **Redirect Gateway** | Route all traffic through VPN | For full tunnel |

### Downloading Client Configuration

After creating a client:
1. Click the **download icon** on the client row
2. Download the `.ovpn` file
3. Import into your OpenVPN client (OpenVPN Connect, Tunnelblick, etc.)

The `.ovpn` file contains the full client configuration including embedded certificates.

### Client Actions

| Action | What it does |
|--------|-------------|
| **Disconnect** | Force-disconnect an active client session |
| **Revoke** | Revoke the client's certificate (permanent access removal) |
| **Regenerate** | Issue a new certificate for this client |
| **Delete** | Remove the client entirely |

---

## Client Templates

Templates save common client configurations. Create a template with your desired defaults (push routes, DNS, tunnel type), then apply it when adding new clients.

---

## Monitoring OpenVPN

### Interface Status

The Interfaces page shows:
- Total/Active interfaces
- Total/Connected clients per interface

### Client Status

In the Clients table:
- **Connected**: Client has an active session
- **Virtual IP**: The IP assigned within the VPN
- **Real Address**: Client's public IP
- **Connected Since**: Session start time
- **Traffic**: Bytes received/sent

### Client Events

Privycs tracks client connect/disconnect events and public IP changes in real-time via the management interface.

---

## Use Cases

### Standard Remote Access
1. Create an OpenVPN server interface (TUN, UDP)
2. Create a CA and generate DH parameters
3. Add clients and distribute `.ovpn` files
4. Configure push routes for internal networks

### TCP Fallback for Restrictive Networks
1. Create an additional interface using TCP on port 443
2. This works on networks that block UDP (airports, hotels, corporate firewalls)
3. Note: TCP-over-TCP can cause performance issues; use as fallback only

### Privacy Overlay Exit
1. Create an OpenVPN interface with overlay role
2. Import provider `.ovpn` configs via the [Privacy Overlay Guide](overlay-privacy.md)
3. Link provider exits to the interface

---

## Troubleshooting

| Problem | Solution |
|---------|----------|
| Client can't connect | Verify port is open in firewall. Check protocol matches (UDP/TCP) |
| Certificate errors | Ensure CA, server cert, and client cert are from the same CA |
| Slow speeds | Try disabling compression. Switch from TCP to UDP if possible |
| DNS not working | Check DNS push configuration on the interface |
| CRL expired | Regenerate and update the CRL |

# Privycs Connect Client

## Overview

Zero-touch VPN client for automated device enrollment and WireGuard tunnel management. Ships as a single Go binary built from `cmd/privycs-connect/` (13 source files, approximately 71KB compiled). Supports Linux, macOS, and Windows.

---

## Architecture

```
privycs-connect enroll <gateway> <token>
    |
    v
POST /api/v1/connect/enroll
    |
    v
Gateway: validate token -> allocate IP -> generate keys -> create peer -> issue JWT
    |
    v
Client saves: /etc/privycs/connect/{connect.json, wg-config.json, privycs0.conf}
    |
    v
privycs-connect up
    |
    v
wg-quick up /etc/privycs/connect/privycs0.conf
```

---

## Enrollment Flow (Detailed)

```mermaid
sequenceDiagram
    participant Admin as Admin (Browser)
    participant GW as Gateway
    participant DB as PostgreSQL
    participant Agent as Agent (Site)
    participant Client as Connect Client

    Admin->>GW: POST /connect/enrollment-tokens
    GW->>DB: Create token (64 hex chars)
    GW-->>Admin: Token value

    Note over Admin,Client: Admin shares token with user

    Client->>GW: POST /connect/enroll {token, hostname}
    GW->>DB: Validate token (atomic)
    GW->>DB: Allocate next IP
    GW->>Agent: generate_wireguard_keypair
    Agent-->>GW: {private_key, public_key}
    GW->>DB: Create peer (encrypted key)
    GW->>Agent: peer.add (wg set)
    Agent-->>GW: Success
    GW->>DB: Create JWT credential
    GW-->>Client: Config + JWT

    Note over Client: Saves to /etc/privycs/connect/

    Client->>Agent: wg-quick up (WireGuard UDP)
    Agent-->>Client: VPN Tunnel Active
```

### Step 1: Admin Creates Enrollment Token

Admin calls `POST /api/v1/connect/enrollment-tokens` with parameters:
- `interface_id`: Target WireGuard interface for peer creation
- `tunnel_type`: "full" (all traffic) or "split" (server_networks only)
- `max_uses`: Maximum number of devices that can use this token (0 = unlimited)
- `expires_at`: Token expiration timestamp
- `server_networks`: List of CIDR ranges for split tunnel mode

Token generation: 32 bytes from `crypto/rand` encoded as 64 hexadecimal characters. Stored in `connect_enrollment_tokens` database table.

### Step 2: Client Sends Enrollment Request

`POST /api/v1/connect/enroll` with JSON body:
```json
{
  "token": "64-hex-char-enrollment-token",
  "hostname": "device-hostname",
  "os": "linux",
  "arch": "amd64",
  "version": "1.0.0"
}
```

### Step 3: Server Validates Token (Atomic)

Single database transaction validates all conditions:
1. Token exists in `connect_enrollment_tokens`
2. Token is not revoked (`revoked_at IS NULL`)
3. Token is not expired (`expires_at > NOW()`)
4. Token has not exceeded max uses (`use_count < max_uses OR max_uses = 0`)
5. Increment `use_count` atomically (prevents race conditions with concurrent enrollments)

### Step 4: Server Resolves Interface Details

Queries the target interface from `wireguard_interfaces` table:
- `agent_id`: Which agent hosts this interface
- `interface_name`: WireGuard interface name (e.g., `wg0`)
- `address`: Interface subnet (e.g., `10.8.0.1/24`)
- `listen_port`: UDP port
- `public_key`: Interface public key for client config

### Step 5: Server Allocates Next Free IP

Linear scan from `.1` through the interface subnet:
1. Parse interface address CIDR to get network range
2. Query all existing peers for this interface
3. Collect all assigned IPs
4. Walk from `.2` upward (`.1` is the server) until a free address is found
5. Assign the free IP to the new peer

### Step 6: Server Generates WireGuard Keypair

Primary method: Send `generate_wireguard_keypair` command to the agent via WebSocket. Agent runs `wg genkey | tee /dev/stderr | wg pubkey` and returns both keys.

Fallback method: If agent is unreachable, generate locally using Go `crypto/rand` + `golang.org/x/crypto/curve25519`.

### Step 7: Server Encrypts Private Key

The peer's private key is encrypted with AES-256-GCM using the agent's encryption key before storage. This ensures private keys are never stored in plaintext in the database.

### Step 8: Server Creates Peer Record

Inserts into `wireguard_peers` table:
- `peer_name`: `"connect-{hostname}"` (e.g., `connect-laptop-01`)
- `peer_type`: `"connect_client"`
- `public_key`: Generated public key
- `allowed_ips`: Allocated IP address with /32 mask
- `interface_id`: Target interface
- `persistent_keepalive`: 25 seconds (default for NAT traversal)

### Step 9: Server Adds Peer to Running Interface

Sends `peer.add` command to agent via WebSocket. Agent executes:
```bash
wg set <interface> peer <public_key> allowed-ips <ip>/32 persistent-keepalive 25
```
No interface restart required -- WireGuard supports live peer addition.

### Step 10: Server Creates JWT Credential

- **Algorithm**: HS256
- **Secret**: 64 bytes from `crypto/rand`, hex-encoded. Stored in `connect_client_credentials` table (per-client, never shared).
- **Claims**: `peer_id`, `agent_id`, `iss:"privycs-gateway"`, `exp` (1 year from enrollment)
- **Purpose**: Authenticate subsequent API calls (config refresh, TURN credential requests)

### Step 11: Server Resolves Endpoint

Determines the public endpoint address for the client's WireGuard config:
1. Try resolving gateway FQDN to IPv4
2. Fall back to agent's `public_ipv4` field
3. Fall back to the HTTP request host header

### Step 12: Server Determines AllowedIPs

Based on the enrollment token's `tunnel_type`:
- **Full tunnel**: `"0.0.0.0/0, ::/0"` (all traffic through VPN)
- **Split tunnel**: Token's `server_networks` list (e.g., `"10.0.0.0/8, 172.16.0.0/12"`)

### Step 13: Server Builds NAT Traversal Info

Includes in enrollment response:
- STUN server address (for UDP hole punching)
- TURN server credentials (for relay fallback)
- TCP tunnel host and port (for WebSocket-based UDP tunneling)

### Step 14: Client Saves Configuration

Client receives the full enrollment response and writes three files to the state directory.

---

## State Files

**Linux/macOS**: `/etc/privycs/connect/` (all files chmod 0600)
**Windows**: `%APPDATA%\privycs\`

### `connect.json`
Enrollment metadata:
```json
{
  "gateway_url": "https://gateway.example.com",
  "agent_id": "uuid",
  "peer_id": "uuid",
  "connect_token": "eyJhbGciOiJIUzI1NiIs...",
  "interface_name": "privycs0",
  "enrolled_at": "2025-01-15T10:30:00Z",
  "last_connect": "2025-01-15T12:00:00Z"
}
```

### `wg-config.json`
Full WireGuard configuration as structured JSON:
```json
{
  "interface": {
    "private_key": "base64-encoded-key",
    "address": "10.8.0.5/32",
    "dns": "10.8.0.1"
  },
  "peer": {
    "public_key": "base64-encoded-key",
    "preshared_key": "base64-encoded-key-or-empty",
    "endpoint": "vpn.example.com:51820",
    "allowed_ips": "0.0.0.0/0, ::/0",
    "persistent_keepalive": 25
  }
}
```

### `privycs0.conf`
Standard WireGuard configuration file with route preservation rules:
```ini
[Interface]
PrivateKey = <base64>
Address = 10.8.0.5/32
DNS = 10.8.0.1
PostUp = ip route add 10.100.11.0/24 via 10.100.11.1 dev eth0 metric 50 || true
PreDown = ip route del 10.100.11.0/24 via 10.100.11.1 dev eth0 metric 50 || true

[Peer]
PublicKey = <base64>
PresharedKey = <base64>
Endpoint = vpn.example.com:51820
AllowedIPs = 0.0.0.0/0, ::/0
PersistentKeepalive = 25
```

---

## Commands

| Command | Privilege | Purpose |
|---------|-----------|---------|
| `enroll <gateway> <token>` | sudo | Enroll device, fetch config, save state files |
| `up [--proxy] [--verbose]` | sudo | Bring up VPN tunnel |
| `down` | sudo | Tear down VPN tunnel |
| `status` | user | Show enrollment and connection status |
| `unenroll` | sudo | Remove all config files and unenroll from gateway |
| `service install` | sudo | Create systemd unit file |
| `service uninstall` | sudo | Remove systemd unit file |
| `service enable` | sudo | Enable auto-start on boot |
| `service disable` | sudo | Disable auto-start on boot |
| `service start` | sudo | Start the systemd service |
| `service stop` | sudo | Stop the systemd service |
| `service status` | user | Show systemd service status |
| `proxy [--gateway] [--token]` | sudo | Run NAT traversal proxy only (standalone mode) |
| `version` | user | Print version string |

---

## Connection Modes

### Direct Mode (Default)

```bash
sudo privycs-connect up
```

Executes `wg-quick up /etc/privycs/connect/privycs0.conf`. Standard WireGuard UDP connection directly to the server endpoint.

### NAT Traversal Proxy Mode

```bash
sudo privycs-connect up --proxy
```

For environments where direct UDP is blocked by firewalls or restricted NAT:

1. Starts a local UDP proxy listening on `127.0.0.1:51821`
2. Rewrites the WireGuard `.conf` file to point the endpoint to the local proxy address
3. Brings up WireGuard interface pointing to the local proxy
4. Proxy attempts connection methods in priority order:
   - **Direct UDP**: Standard UDP to server endpoint (may work if NAT is permissive)
   - **STUN hole-punch**: Uses `pion/stun` library to discover public IP/port and negotiate NAT traversal
   - **TURN relay**: Falls back to `pion/turn` relay server if hole-punching fails
   - **TCP tunnel**: WebSocket-based UDP-over-TCP tunnel as last resort
5. Maintains bidirectional UDP forwarding between WireGuard and the active transport
6. Reports live statistics: `bytesRx`, `bytesTx`, `packets`

---

## Route Preservation (Full Tunnel)

When `AllowedIPs = 0.0.0.0/0`, WireGuard installs a default route that overrides all existing routes. This can break connectivity to local networks that must remain accessible outside the tunnel.

`generateRoutePreservation()` detects the current system routing table before tunnel creation and generates PostUp/PreDown rules to preserve critical routes:

```ini
PostUp = ip route add 10.100.11.0/24 via 10.100.11.1 dev eth0 metric 50 || true
PreDown = ip route del 10.100.11.0/24 via 10.100.11.1 dev eth0 metric 50 || true
```

The `|| true` suffix prevents wg-quick from failing if a route already exists or has already been removed.

---

## JWT Credential System

### Token Generation
- Per-client secret: 64 bytes from `crypto/rand`, hex-encoded
- Stored in `connect_client_credentials` table, indexed by `peer_id`
- Secret is never exposed via any API endpoint

### Token Structure
- Algorithm: HS256
- Claims: `peer_id` (UUID), `agent_id` (UUID), `iss` ("privycs-gateway"), `exp` (1 year from creation)
- Signed with the per-client secret

### Token Usage
- Client includes token as Bearer header in API requests
- Primary use: `POST /api/v1/connect/refresh` to obtain fresh TURN relay credentials
- Validation flow: extract `peer_id` from claims, lookup client secret from DB, verify HMAC signature, update `last_used_at` timestamp

### Token Revocation
- Delete the credential row from `connect_client_credentials`
- All subsequent API calls with the revoked token will fail validation

---

## systemd Service Integration

The `service install` command creates a systemd unit at `/etc/systemd/system/privycs-connect.service`:

```ini
[Unit]
Description=Privycs Connect VPN
After=network-online.target
Wants=network-online.target

[Service]
Type=oneshot
RemainAfterExit=yes
ExecStart=/usr/bin/wg-quick up /etc/privycs/connect/privycs0.conf
ExecStop=/usr/bin/wg-quick down /etc/privycs/connect/privycs0.conf

[Install]
WantedBy=multi-user.target
```

`Type=oneshot` with `RemainAfterExit=yes` means systemd considers the service "active" after `ExecStart` completes (wg-quick returns immediately after interface setup). The WireGuard interface remains up until explicitly stopped.

---

## Install Script (`GET /install.sh`)

The gateway serves an auto-generated bash installation script at `/install.sh` (or `/api/v1/connect/install.sh`). The script performs:

1. **Detect OS and architecture**: `uname -s`, `uname -m`, maps to download identifiers
2. **Download binary**: Fetches from `/api/v1/connect/download/{os}/{arch}` (e.g., `linux/amd64`)
3. **Install binary**: Copies to `/usr/local/bin/privycs-connect`, sets executable permission
4. **Install WireGuard dependencies**: Runs `apt-get install wireguard-tools` (Debian/Ubuntu) or equivalent
5. **Run enrollment**: Executes `privycs-connect enroll <gateway-url> <token>` with the embedded token
6. **Optional systemd service**: Prompts to install and enable the systemd service for auto-start on boot

One-liner usage:
```bash
curl -fsSL https://vpn.example.com/install.sh | sudo bash -s -- <enrollment-token>
```

---

## Security Considerations

### Enrollment Token Security
- Generated with `crypto/rand` (cryptographically secure)
- Time-limited via `expires_at` field
- Use-limited via `max_uses` field with atomic increment
- Revocable by admin at any time (`POST /api/v1/connect/enrollment-tokens/{id}/revoke`)
- Consumed atomically in a single database transaction (prevents race conditions)

### Private Key Protection
- Private keys are transmitted only over HTTPS (TLS 1.3)
- Stored on disk with chmod 0600 (owner-only read/write)
- Server-side backup encrypted with AES-256-GCM using the agent's encryption key
- Never logged or exposed via API endpoints

### JWT Token Security
- Per-client HS256 secret (64 bytes) prevents cross-client token forgery
- Secret stored only in database, never exposed via API
- 1-year validity with server-side revocation capability
- `last_used_at` tracking enables anomaly detection

### Network Security
- All API communication over HTTPS (TLS 1.3 minimum)
- WireGuard tunnel uses Noise protocol framework (Curve25519, ChaCha20-Poly1305, BLAKE2s)
- Optional preshared key for post-quantum resistance
- NAT traversal proxy encrypts all relayed traffic (WireGuard encryption layer is end-to-end)

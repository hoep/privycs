# Zero-Touch VPN Setup: How the Desktop Client Downloads Its Own Configs

Traditionally, setting up a VPN client requires an admin to generate a configuration file, send it to the user via email or chat, and the user to manually import it. The config file contains private keys. It sits in someone's inbox, maybe in a Slack DM, maybe on a USB stick. Every new device means another round-trip to the admin.

Privycs now eliminates this entire workflow. The desktop client connects directly to the gateway, authenticates with an API key, and downloads its own configurations -- complete with private keys, preshared keys, and certificates. No files to send, no admin bottleneck, no secrets in transit outside of TLS.

---

## The problem with config file distribution

A WireGuard configuration file looks like this:

```ini
[Interface]
PrivateKey = gN65BkIK...  <-- this is the crown jewel
Address = 10.100.110.5/32
DNS = 10.100.10.150

[Peer]
PublicKey = SERVER_KEY
Endpoint = vpn.company.com:51820
AllowedIPs = 0.0.0.0/0
```

That `PrivateKey` line is the VPN identity. Anyone who has it can impersonate the user on the VPN. And yet, the standard deployment process is: admin generates the file, sends it somehow, user saves it somewhere, imports it into their VPN client. The private key touches email servers, chat platforms, file shares, and download folders along the way.

OpenVPN is worse -- the `.ovpn` file embeds the full CA certificate, client certificate, and client private key. An IPSec `.mobileconfig` profile contains a PKCS#12 bundle with the entire certificate chain. These are not files you want floating around.

---

## The API key approach

Instead of distributing config files, Privycs assigns each user an API key. The key is a simple string: `***REMOVED***`. It does not contain any VPN secrets. It is a bearer token that identifies the user to the gateway API.

The admin creates the key once in the web UI under **Settings > API Keys**. The user enters it into their desktop client. That is the only manual step.

From that point on, the desktop client can:

1. List all VPN configurations assigned to the user
2. Download any configuration with full secrets
3. Import it locally as a ready-to-connect VPN connection

The private key never leaves the gateway until the moment the client requests it over TLS. It goes from encrypted database storage directly into the TLS tunnel to the client. No intermediate stops.

---

## How it works technically

### Authentication

The Privycs API accepts two authentication methods in the same `Authorization: Bearer` header:

```
Authorization: Bearer eyJhbGciOi...   (JWT -- browser sessions)
Authorization: Bearer pvcs_a70e77...  (API Key -- desktop/mobile)
```

The gateway detects the method by the `pvcs_` prefix. API keys are stored as SHA-256 hashes in the `api_keys` table. The plaintext is shown exactly once at creation time. Each key is scoped (`read`, `write`, `admin`) and bound to a specific user account.

When the desktop client sends an API key, the gateway resolves it to a `user_id`. All subsequent data access is filtered by that user ID. There is no way to access another user's configurations.

### Listing available configs

```
GET /api/v1/connect/my-configs
Authorization: Bearer ***REMOVED***
```

The gateway queries three tables:

- `wireguard_peers WHERE user_id = ? AND private_key_encrypted IS NOT NULL`
- `openvpn_clients WHERE user_id = ? AND certificate_revoked = false`
- `ipsec_connections WHERE user_id = ?`

The response is a unified list across all protocols:

```json
{
  "user": "alice@company.com",
  "count": 12,
  "configs": [
    {
      "id": 13836,
      "peer_name": "Alice Laptop",
      "protocol": "wireguard",
      "interface_name": "wgMobile1",
      "vpn_ip": "10.100.110.5",
      "status": "active"
    },
    {
      "id": 456,
      "peer_name": "Alice Laptop VPN",
      "protocol": "openvpn",
      "interface_name": "ovnMobile1",
      "vpn_ip": "10.100.120.5",
      "status": "active"
    }
  ]
}
```

The desktop client displays this list in the **Configs** tab under the **Gateway** panel. The user picks which ones to import.

### Downloading a config

```
GET /api/v1/connect/my-configs/wireguard-13836
Authorization: Bearer ***REMOVED***
```

Before returning any data, the gateway verifies ownership:

```go
var ownerID string
db.QueryRow("SELECT user_id FROM wireguard_peers WHERE id = $1", peerID).Scan(&ownerID)
if ownerID != userID {
    // 403 Access denied
}
```

Only after ownership is confirmed does the gateway decrypt the private key. WireGuard keys are stored as AES-256-GCM encrypted blobs. The gateway decrypts using the agent's encryption key (for agent-generated keys) or the master key (for imported keys). The preshared key goes through the same decryption path.

The response includes everything needed for a working config:

| Field | Source |
|-------|--------|
| Private Key | Decrypted from `private_key_encrypted` via AES-256-GCM |
| Preshared Key | Decrypted from `preshared_key_encrypted` |
| Server Public Key | From `wireguard_interfaces.public_key` |
| Endpoint | From `agent_configurations.public_fqdn` with IPv4/IPv6 preference |
| Address | Extracted from `allowed_ips` (/32 and /128 host addresses) |
| AllowedIPs | From `server_networks` (split tunnel) or `0.0.0.0/0, ::/0` (full tunnel) |
| DNS | From `agent_configurations.dns_ipv4_primary` |
| MTU | 1420 (standard) or 1340 (shielded/overlay -- double encapsulation) |

For OpenVPN, the response contains the complete `.ovpn` file with embedded certificates. For IPSec, it returns a signed `.mobileconfig` (iOS) or `.sswan` (Android) profile.

### Local import

The desktop client receives the JSON, builds a standard WireGuard `.conf` file from it, and imports it using the same `ImportConfig` function used for manual file imports. The result is a local VPN connection ready to connect with one click.

---

## The user experience

### One-time setup

1. Admin creates an API key for the user in the web UI
2. User opens the desktop client, goes to **Settings**
3. Enters the Gateway URL and API key
4. Clicks **Verify & Sync** -- sees their username and config count

### Ongoing use

1. Go to **Configs** tab, click **Gateway**
2. See all available configs: protocol, name, interface, IP
3. Click **Import** on the ones you need
4. Go to **Connect** tab, press the button

If the admin later assigns new VPN configs (e.g., a new site-to-site connection or access to an additional office network), the user just opens the Gateway panel again and imports the new config. No file transfer needed.

---

## Security model

The API key approach has specific security properties worth understanding:

**What the API key can do:**
- List configs belonging to the user
- Download configs with decrypted private keys (read scope)

**What the API key cannot do:**
- Access configs belonging to other users
- Create, modify, or delete VPN configurations (read-only scope)
- Access admin features, user management, or system settings
- Bypass MFA on the web UI (API keys are a separate auth path)

**Key lifecycle:**
- Created by admin with optional expiry date
- Revocable at any time (immediate invalidation)
- Usage tracked: request count and last-used timestamp
- Stored as SHA-256 hash -- database breach does not expose keys

**Transport security:**
- All API communication over TLS 1.3
- Private keys exist in plaintext only inside the TLS tunnel
- No intermediate caching, no CDN, no proxy inspection

**Local storage:**
- API key stored in `settings.json` with `0600` file permissions (owner read/write only)
- Imported VPN configs stored locally with same restricted permissions
- No cloud sync, no telemetry, no external services

---

## Comparison: config file vs API key distribution

| Aspect | Config File (traditional) | API Key (Privycs) |
|--------|---------------------------|-------------------|
| Private key exposure | Email, chat, file share | TLS only (gateway to client) |
| Admin involvement per device | Every time | Once (create API key) |
| Config updates | Re-send file, user re-imports | User clicks Import again |
| Multi-device setup | Send file N times | Same API key, pick configs |
| Revocation | Hope user deleted the file | Revoke API key = immediate |
| Audit trail | None | Request count, timestamps |
| Protocol support | One file per protocol | All protocols in one list |

---

## What is next

The self-service config API is the foundation for future automation:

- **Auto-sync**: The desktop client could periodically check for new configs and notify the user
- **Mobile clients**: iOS and Android apps can use the same API endpoints
- **Config rotation**: When the admin rotates keys or changes split-tunnel rules, clients can pull the updated config automatically
- **Onboarding automation**: New employees get an API key on day one, the desktop client handles everything else

The API is documented at [Connect API Reference](/docs/api-connect) with full request/response examples.

---

*Available in Privycs v0.8.1.94 and later. The desktop client is a free download for Windows, macOS, and Linux.*

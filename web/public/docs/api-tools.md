# Tools API

System tools for cloud IP range lookups, Microsoft 365 endpoint discovery, MTU optimization, and encryption key management. All endpoints require authentication.

---

## Microsoft 365 Endpoints

Returns the current M365 service endpoints (IPs, URLs, ports) from the Microsoft published feed.

**`GET /api/v1/tools/m365-endpoints`** -- Requires Authentication

```bash
curl -s -X GET "YOUR_API_URL/api/v1/tools/m365-endpoints" \
  -H "Authorization: Bearer YOUR_TOKEN"
```

**`GET /api/v1/tools/m365-endpoints/{service}`** -- Filter by service (Exchange, SharePoint, Skype, Common).

---

## Cloud IP Ranges

Returns current IP ranges for major cloud providers. Useful for split-tunnel configuration and firewall rules.

| Endpoint | Provider | Returns |
|----------|----------|---------|
| `GET /api/v1/tools/cloud-ips/aws` | Amazon Web Services | IPv4 and IPv6 CIDR ranges by service/region |
| `GET /api/v1/tools/cloud-ips/aws/{service}` | AWS by service | Filtered ranges (e.g. S3, EC2, CLOUDFRONT) |
| `GET /api/v1/tools/cloud-ips/google` | Google Cloud | GCP and Google services IP ranges |
| `GET /api/v1/tools/cloud-ips/cloudflare` | Cloudflare | CDN edge IP ranges (IPv4 + IPv6) |
| `GET /api/v1/tools/cloud-ips/zoom` | Zoom | Meeting server IP ranges |
| `GET /api/v1/tools/cloud-ips/github` | GitHub | API, web, git, packages, actions IP ranges |
| `GET /api/v1/tools/cloud-ips/netflix` | Netflix | Streaming infrastructure IP ranges |
| `GET /api/v1/tools/cloud-ips/akamai` | Akamai | CDN edge node IP ranges |
| `GET /api/v1/tools/cloud-ips/fastly` | Fastly | CDN IP ranges |
| `GET /api/v1/tools/cloud-ips/apple` | Apple | Push notification and services IP ranges |

```bash
curl -s -X GET "YOUR_API_URL/api/v1/tools/cloud-ips/cloudflare" \
  -H "Authorization: Bearer YOUR_TOKEN"
```

```json
{
  "provider": "cloudflare",
  "ipv4_cidrs": ["173.245.48.0/20", "103.21.244.0/22", "103.22.200.0/22"],
  "ipv6_cidrs": ["2400:cb00::/32", "2606:4700::/32", "2803:f800::/32"],
  "last_updated": "2026-04-10T00:00:00Z"
}
```

---

## MTU Discovery

Detect and fix MTU issues on VPN interfaces. The agent sends progressively larger packets to determine the optimal MTU.

**`POST /api/v1/tools/mtu-discovery/{agent_id}/start`** -- Admin. Starts MTU discovery job.

**`GET /api/v1/tools/mtu-discovery/{agent_id}/recommendations`** -- Returns recommended MTU per interface.

```json
{
  "recommendations": [
    {"interface": "wgMobile1", "current_mtu": 1420, "recommended_mtu": 1400, "reason": "Path MTU detected at 1400"}
  ]
}
```

**`PUT /api/v1/tools/mtu-discovery/{agent_id}/fix-mtu`** -- Admin. Applies recommended MTU.

| Field | Type | Description |
|-------|------|-------------|
| new_mtu | int | MTU value to apply |

**`GET /api/v1/tools/mtu-discovery/{agent_id}/interfaces`** -- Lists interfaces available for MTU testing.

---

## Encryption Management

**`GET /api/v1/settings/encryption`** -- Returns encryption status and key derivation info.

**`POST /api/v1/settings/encryption/generate-key`** -- Admin. Generates a new encryption key.

**`PUT /api/v1/settings/encryption/master-key`** -- Admin. Changes the master encryption key.

| Field | Type | Description |
|-------|------|-------------|
| new_master_key | string | New master key (min 32 chars) |

**`POST /api/v1/settings/encryption/re-read-keys`** -- Admin. Forces all agents to re-read encryption keys from the gateway.

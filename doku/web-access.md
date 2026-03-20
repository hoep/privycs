# Web Access (Browser-Based Reverse Proxy)

[Back to Index](README.md) | [Overview](overview.md) | [Frontend Pages](frontend-pages.md) | [API Reference](api-reference.md)

---

## Overview

Web Access provides **browser-based access to internal resources** without requiring a VPN client. Internal services are exposed through a reverse proxy at `service.yourdomain.com`, with automatic DNS setup via Cloudflare API and wildcard TLS certificates.

**Route**: `/web-access`

---

## How It Works

```
User Browser
    |
    | HTTPS (service.yourdomain.com)
    v
Cloudflare DNS (auto-created A record)
    |
    v
Privycs Gateway (wildcard TLS termination)
    |
    | Reverse Proxy (subdomain matching)
    v
Internal Service (target_host:target_port)
```

1. Admin creates a resource with subdomain `myapp` under domain `example.com`
2. Privycs creates `myapp.example.com` DNS record via Cloudflare API
3. Wildcard TLS certificate (`*.example.com`) handles HTTPS
4. Gateway reverse-proxies authenticated requests to the internal service

---

## Dashboard

The Web Access dashboard shows:

**Stat Cards (4):**
| Card | Description |
|------|-------------|
| Total Resources | All configured resources |
| Active | Enabled resources |
| Healthy | Resources passing health checks |
| Unhealthy | Resources failing health checks |

**Resource List:**
Each resource displays: name, subdomain, target URL, status (enabled/disabled), health status (healthy/unhealthy/unknown), last check time.

---

## Resource Configuration

### Resource Parameters

| Parameter | Description | Required |
|-----------|-------------|----------|
| Name | Display name | Yes |
| Subdomain | URL prefix (e.g., `myapp` for `myapp.example.com`) | Yes |
| Domain | Base domain from configured domains | Yes |
| Target Host | Internal service IP or hostname | Yes |
| Target Port | Internal service port (default: 80) | Yes |
| Target Protocol | `http` or `https` | Yes |
| Description | Resource description | No |
| Is Active | Enable/disable resource | Yes |
| Require MFA | Require multi-factor authentication for access | No |
| Allowed User IDs | Restrict to specific users | No |
| Allowed Group IDs | Restrict to specific groups | No |
| Health Check Path | URL path for health monitoring | No |
| Health Check Interval | Check frequency (per-resource configurable) | No |
| Custom Headers | Additional HTTP headers (JSON) | No |
| Preserve Host | Forward original Host header to target | No |

### Domain Configuration

Domains are the base URLs under which resources are published:

| Parameter | Description |
|-----------|-------------|
| Base Domain | Domain name (e.g., `example.com`) |
| Wildcard Cert Path | Path to wildcard TLS certificate |
| Wildcard Key Path | Path to wildcard TLS private key |
| Cert Expiry | Certificate expiration date |
| Auto Renew | Automatic certificate renewal |
| Is Active | Domain active toggle |

---

## Authentication

Web Access supports **cross-subdomain authentication** -- a single login grants access to all authorized resources under the same domain.

**Supported authentication methods:**
- Email/password
- OAuth (Google, GitHub, Microsoft)
- WebAuthn/Passkeys
- TOTP MFA (when `require_mfa` is enabled)

Authentication cookies are set with the base domain scope (`.example.com`), enabling seamless access across all subdomains.

---

## Health Monitoring

Each resource can have independent health checks:

**Check Types:**
| Type | How it works |
|------|-------------|
| `none` | No health checking |
| `tcp_port` | TCP connection attempt to target |
| `http_get` | HTTP GET request, expect 2xx response |
| `https_get` | HTTPS GET request, expect 2xx response |
| `http_head` | HTTP HEAD request, expect 2xx response |
| `icmp_ping` | ICMP echo request to target |

**Check Intervals:** Per-resource configurable (15s, 30s, 1m, 5m)

Health status updates are reflected in real-time on the dashboard with animated status indicators.

---

## Cloudflare DNS Integration

Privycs uses the Cloudflare API to automatically manage DNS records:

**Configuration**: `/settings/web-access`

| Parameter | Description |
|-----------|-------------|
| Cloudflare API Token | Authentication token with DNS edit permissions |
| Zone ID | Cloudflare zone identifier |
| Proxy | Enable Cloudflare proxy (orange cloud) |

**Automatic Operations:**
- Create A/AAAA records when adding resources
- Update records when changing resource configuration
- Delete records when removing resources

---

## TLS Certificates

### Wildcard Certificate

A single wildcard certificate (`*.example.com`) covers all subdomains. This can be:
- Manually provided (upload cert + key)
- Auto-renewed via Let's Encrypt with DNS challenge

### Internal Web PKI

For internal-only access, Privycs includes a **built-in Certificate Authority**:

| Component | Description |
|-----------|-------------|
| `web_pki_ca` | Internal CA with auto-generated ECDSA key |
| `web_pki_certificates` | Per-domain wildcard certificates signed by internal CA |
| Serial Counter | Auto-incrementing for unique certificate serial numbers |

---

## API Endpoints

| Method | Endpoint | Purpose |
|--------|----------|---------|
| GET | `/api/v1/web-access/stats` | Dashboard statistics |
| GET | `/api/v1/web-access/domains` | List domains |
| POST | `/api/v1/web-access/domains` | Add domain |
| PUT | `/api/v1/web-access/domains/{id}` | Update domain |
| DELETE | `/api/v1/web-access/domains/{id}` | Delete domain |
| GET | `/api/v1/web-access/resources` | List resources |
| POST | `/api/v1/web-access/resources` | Create resource |
| PUT | `/api/v1/web-access/resources/{id}` | Update resource |
| DELETE | `/api/v1/web-access/resources/{id}` | Delete resource |
| POST | `/api/v1/web-access/resources/{id}/toggle` | Enable/disable |
| GET | `/api/v1/web-access/resources/{id}/health` | Health check status |

---

## Settings

**Route**: `/settings/web-access`

Configuration for the Web Access subsystem:

| Parameter | Description |
|-----------|-------------|
| Enable Web Access | Global on/off |
| Default Domain | Default domain for new resources |
| Cloudflare API Token | For DNS management |
| Cloudflare Zone ID | DNS zone |
| Health Check Default Interval | Default check frequency |
| TLS Certificate Path | Wildcard cert location |
| TLS Key Path | Wildcard key location |

# Web Access (Browser-Based Reverse Proxy)

[Back to Index](README.md) | [Connectivity](connectivity.md) | [Settings](settings.md)

---

## Overview

Web Access lets users reach internal resources (GitLab, Grafana, internal tools) through their browser at `service.yourdomain.com` -- without installing a VPN client. Privycs acts as a reverse proxy with automatic DNS setup via Cloudflare and wildcard TLS certificates.

Navigate to **Web Access** in the sidebar.

---

## How It Works

1. You add a resource: "My GitLab at `10.0.1.50:443`, accessible as `gitlab.example.com`"
2. Privycs creates the DNS record via Cloudflare API
3. A wildcard certificate (`*.example.com`) handles HTTPS
4. Users browse to `gitlab.example.com`, authenticate, and access the service
5. Traffic is proxied: browser -> Privycs gateway -> internal service

---

## Dashboard

The Web Access page shows four stat cards:

| Card | What it means | What to watch for |
|------|---------------|-------------------|
| **Total Resources** | All configured resources | Your total resource count |
| **Active** | Resources that are enabled | Should match Total if all are in use |
| **Healthy** (green) | Resources passing health checks | All active resources should be healthy |
| **Unhealthy** (red) | Resources failing health checks | Investigate immediately -- users can't access these |

---

## Setting Up Web Access

### Step 1: Configure a Domain

1. Go to **Settings** > **Web Access**
2. Click **Add Domain**
3. Enter your **Base Domain** (e.g., `example.com`)
4. Enable **Auto-renew Certificate** (recommended)
5. Click **Create**

After creation, use the action buttons:
- **Setup Wildcard DNS**: Creates `*.example.com` DNS records via Cloudflare
- **Generate Certificate**: Creates a wildcard TLS certificate

### Step 2: Configure Cloudflare (if using)

In **Settings** > **Web Access**, configure:

| Setting | What to enter |
|---------|--------------|
| **Cloudflare API Token** | Your Cloudflare API token with DNS edit permissions |
| **Cloudflare Zone ID** | The zone ID for your domain (found in Cloudflare dashboard) |

### Step 3: Add Resources

1. On the **Web Access** page, click **Add Resource**
2. Fill in the resource form:

| Field | What to enter | Required | Notes |
|-------|--------------|----------|-------|
| **Name** | Display name | Yes | E.g., "GitLab" |
| **Subdomain** | URL prefix | Yes | E.g., `gitlab` (becomes `gitlab.example.com`) |
| **Domain** | Base domain | Yes | Select from configured domains |
| **Target Host** | Internal IP or hostname | Yes | E.g., `10.0.1.50` |
| **Target Port** | Internal service port | Yes | Default: 80 |
| **Target Protocol** | `http` or `https` | Yes | Whether the internal service uses HTTPS |
| **Description** | Resource notes | No | What this resource is |
| **Is Active** | Enable/disable | Yes | Disabled resources are not proxied |
| **Require MFA** | Force multi-factor auth | No | Adds extra security for sensitive resources |
| **Allowed User IDs** | Restrict to specific users | No | Leave empty for all authenticated users |
| **Allowed Group IDs** | Restrict to user groups | No | Leave empty for all groups |
| **Health Check Path** | Health monitoring URL | No | E.g., `/health` or `/api/status` |
| **Health Check Interval** | How often to check | No | Per-resource: 15s, 30s, 1m, or 5m |
| **Custom Headers** | Extra HTTP headers (JSON) | No | Added to proxied requests |
| **Preserve Host** | Forward original Host header | No | Enable if the target service validates the Host header |

### Step 4: Test Access

Browse to `https://gitlab.example.com`. You should see the Privycs login page. After authentication, you're proxied to the internal service.

---

## Authentication

Web Access uses **cross-subdomain authentication**. One login grants access to all authorized resources under the same domain.

**Supported login methods:**
- Email and password
- OAuth (Google, GitHub, Microsoft)
- WebAuthn / Passkeys
- TOTP MFA (when "Require MFA" is enabled on the resource)

The authentication cookie is set on the base domain (`.example.com`), so logging in on `gitlab.example.com` also authenticates you for `grafana.example.com`.

---

## Health Monitoring

Each resource can have independent health checks with configurable intervals.

### Health Check Types

| Type | How it works | When to use |
|------|-------------|-------------|
| **None** | No health checking | Resources that don't support health endpoints |
| **TCP Port** | Attempts TCP connection to target | Any TCP service |
| **HTTP GET** | HTTP GET to health check path, expects 2xx | Web services with `/health` or `/healthz` endpoints |
| **HTTPS GET** | Same over HTTPS | HTTPS internal services |
| **HTTP HEAD** | HTTP HEAD to path, expects 2xx | Lightweight check for web services |
| **ICMP Ping** | ICMP echo to target host | Basic reachability check |

### Health Status Indicators

Resources show real-time health status on the dashboard:
- **Green dot (pulsing)**: Healthy, last check passed
- **Red dot**: Unhealthy, last check failed
- **Gray dot**: Unknown, no health check configured

---

## Managing Resources

### Enable/Disable a Resource

Click the **toggle** button on a resource to enable or disable it. Disabled resources return 404 to browsers.

### Editing a Resource

Click the **Edit** button to modify any resource parameter. Changes take effect immediately.

### Deleting a Resource

Click **Delete**. The DNS record is also removed via Cloudflare API if configured.

---

## Use Cases

### Internal Tool Access for Remote Workers

Expose tools like GitLab, Jira, Confluence without requiring VPN:
1. Add each tool as a resource with its internal IP
2. Use "Require MFA" for sensitive tools
3. Share the URL with your team

### Customer-Facing Service Portal

Expose a customer portal at `portal.example.com`:
1. Add the resource
2. Restrict to specific user groups
3. Set up health monitoring to get alerts if the portal goes down

### Secure Admin Panels

For high-security admin interfaces:
1. Add the resource with "Require MFA" enabled
2. Restrict to the admin user group
3. Set aggressive health check interval (15s) for quick outage detection

---

## Troubleshooting

| Problem | Solution |
|---------|----------|
| Resource shows unhealthy | Check that the internal service is running. Verify the health check path returns 2xx |
| DNS not resolving | Verify Cloudflare API token has DNS edit permissions. Check Zone ID is correct |
| Certificate errors | Generate or renew the wildcard certificate. Check expiry date |
| Can't authenticate | Verify the user has access to the resource (check Allowed Users/Groups) |
| Slow proxy performance | Check network connectivity between gateway and internal service. Consider Preserve Host setting |

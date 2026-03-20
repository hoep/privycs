# Settings Reference

[Back to Index](README.md) | [Getting Started](getting-started.md) | [Monitoring](monitoring.md)

---

## Overview

All system-wide settings are under **Settings** in the sidebar. This page documents every configurable option.

---

## SSL Configuration

**Route**: Settings > SSL

Manage TLS certificates for the gateway HTTPS endpoint.

| Setting | What to enter | Notes |
|---------|--------------|-------|
| **Domain Name** | Your gateway domain | E.g., `vpn.example.com` |
| **Contact Email** | Admin email | Used for Let's Encrypt notifications |
| **DNS Provider** | Cloudflare, AWS Route 53, or DigitalOcean | For DNS challenge validation |
| **API Token** | Provider API token | Must have DNS edit permissions |
| **Account ID** | Cloudflare account ID (if Cloudflare) | Found in Cloudflare dashboard |
| **Enable Auto-Renewal** | On/Off | Automatically renew before expiration |
| **Wildcard Certificate** | On/Off | Generate `*.domain` certificate |
| **Key Size** | 2048 or 4096 bits | 2048 is faster, 4096 is more secure |
| **Dry Run** | On/Off | Test without creating real certificates |
| **Force Creation** | On/Off | Force new cert even if not due |

**Actions:**
- **Test Configuration**: Verify DNS provider connectivity
- **Save Configuration**: Persist settings
- **Generate Certificate**: Create or renew the certificate

---

## System Settings

**Route**: Settings > System

| Setting | What it controls |
|---------|-----------------|
| **Platform Name** | Display name shown in the UI |
| **Admin Email** | System administrator contact |
| **Default Timezone** | Timezone for new agents |
| **Registration Enabled** | Allow new user self-registration |
| **Session Timeout** | JWT token expiration time |

---

## OAuth Providers

**Route**: Settings > OAuth

Configure external identity providers for social login.

### Adding a Provider

| Setting | What to enter | Notes |
|---------|--------------|-------|
| **Provider Type** | Google, GitHub, Microsoft, or Custom OIDC | Select your identity provider |
| **Client ID** | OAuth client identifier | From provider's developer console |
| **Client Secret** | OAuth client secret | Encrypted in database |
| **Scope** | OAuth scopes to request | Default: `openid email profile` |
| **Discovery URL** | OIDC discovery endpoint | For Custom OIDC only |
| **Enabled** | On/Off | Activate this provider |
| **Button Color** | Hex color | Custom login button color |
| **Button Text Color** | Hex color | Custom login button text color |

### Provider-Specific Setup

**Google**: Create OAuth 2.0 credentials in Google Cloud Console. Set redirect URI to `https://<gateway>/oauth/google/callback`.

**GitHub**: Create an OAuth App in GitHub Developer Settings. Set redirect URI to `https://<gateway>/oauth/github/callback`.

**Microsoft**: Register an app in Azure AD. Set redirect URI to `https://<gateway>/oauth/microsoft/callback`.

---

## Email Settings

**Route**: Settings > Email

Configure SMTP for email notifications.

| Setting | What to enter | Default |
|---------|--------------|---------|
| **Enable Email Notifications** | Master switch | Off |
| **SMTP Server** | Server hostname | `smtp.gmail.com` |
| **Port** | SMTP port | `587` |
| **Username** | SMTP login | Your email |
| **Password** | SMTP password | -- |
| **Encryption** | TLS, SSL, or None | TLS |
| **From Email** | Sender address | `noreply@privycs.com` |
| **From Display Name** | Sender name | `Privycs System` |

**Test**: Click **Test Configuration** to send a test email.

---

## Data Retention

**Route**: Settings > Data Retention

See [Monitoring & Analytics - Data Retention](monitoring.md#data-retention) for detailed documentation.

### Quick Reference

| Section | What you configure |
|---------|-------------------|
| **Active Preset** | Current retention profile |
| **Per-Table Config** | Override retention for specific metrics |
| **Storage Usage** | Current database size breakdown |
| **Snapshot Interval** | How often storage snapshots are taken (default: 60 minutes) |
| **Automatic Cleanup** | Enable/disable scheduled cleanup. Interval: 1-168 hours. Dry run mode available |
| **Aggregation Toggle** | Enable/disable metric aggregation jobs |

---

## DNS Settings

**Route**: Settings > DNS

See [Connectivity - DNS Management](connectivity.md#dns-management) for detailed documentation.

### Quick Reference

| Section | What you configure |
|---------|-------------------|
| **Domain Suffixes** | Internal VPN domain zones (e.g., `privycs.internal`) |
| **Upstream Forwarders** | External DNS resolvers |
| **CoreDNS Settings** | Port, bind mode, upstream forwarding |
| **SSL Trust Packages** | Platform-specific certificate installers |

---

## Threat Intelligence

**Route**: Settings > Threat Intelligence

Enrich security data with external threat feeds.

### Available Providers

| Provider | Rate Limit | Cost | What it provides |
|----------|-----------|------|-----------------|
| **AbuseIPDB** | 1,000/day | Free | IP abuse reports and confidence scores |
| **GreyNoise** | 50/day | Free (Community) | Internet scanner and mass-scanner identification |
| **OTX AlienVault** | Unlimited | Free | Threat indicators and pulse data |

### Configuration Per Provider

| Setting | What to enter |
|---------|--------------|
| **Enabled** | On/Off (requires API key) |
| **API Key** | Provider-specific key (shown as password field with toggle) |

### Cache Settings

| Setting | Default | What it controls |
|---------|---------|-----------------|
| **Cache TTL** | 24 hours | How long threat lookups are cached (1-168 hours) |
| **Cache Size** | Displayed count | Current number of cached entries |
| **Clear Cache** | Button | Remove all cached threat data |

**Test**: Click **Test Connection** to verify all enabled providers are reachable.

---

## Database Maintenance

**Route**: Settings > Maintenance

| Operation | What it does | When to use |
|-----------|-------------|-------------|
| **VACUUM** | Reclaim storage from deleted rows | After large data cleanup operations |
| **ANALYZE** | Update query planner statistics | After significant data changes |
| **REINDEX** | Rebuild database indexes | If queries become slow |
| **Table Sizes** | View per-table storage | Identify space usage |
| **Bloat Analysis** | Detect table/index bloat | If VACUUM doesn't reclaim expected space |

---

## System Updates

**Route**: Settings > Updates

| Feature | What you can do |
|---------|----------------|
| **Package Updates** | Check for and install OS package updates |
| **Agent Binary** | Upload new agent binary versions |
| **Bulk Update** | Push latest binary to all outdated agents |
| **Update History** | View past update deployments |

---

## NAT Traversal

**Route**: Settings > NAT Traversal

See [Connectivity - NAT Traversal](connectivity.md#nat-traversal) for detailed documentation.

---

## Web Access

**Route**: Settings > Web Access

See [Web Access](web-access.md) for detailed documentation.

Manage domains, Cloudflare API credentials, and wildcard certificates.

---

## Compliance Reporting

**Route**: Settings > Compliance Reporting

Configure compliance-related collection intervals.

### Device Posture Check Interval

| Setting | Default | Notes |
|---------|---------|-------|
| **Current Interval** | 300 seconds (5 min) | How often agents report device posture |
| **Quick Presets** | 1m, 2m, 5m, 10m, 30m | Click to set common intervals |
| **Custom** | 30-86400 seconds | Enter precise value |

### Traffic Flow Collection Interval

| Setting | Default | Notes |
|---------|---------|-------|
| **Current Interval** | 60 seconds | How often agents report traffic flows |
| **Quick Presets** | 10s, 30s, 60s, 2m, 5m | Click to set common intervals |

### Compliance Summary (Read-Only)

Shows current compliance status:
- Total agents
- Compliant agents (green)
- Non-compliant agents (red)
- Unknown status agents (gray)
- Active posture policies list with priority and action

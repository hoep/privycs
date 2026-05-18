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
| **DNS Bypass Enforcement** | Per-agent toggle that drops client-side DoH/DoT bypass attempts. Three modes: Off, Block bypass, Force via redirect. Available since v0.8.3.0. |
| **SSL Trust Packages** | Platform-specific certificate installers |

The **DNS Bypass Enforcement** section is per-agent and lives at
**Server > [site] > Configuration > DNS** (the per-site DNS config
page, not the global one). Set it to **Block bypass** on any site
running AdGuard or other DNS-layer ad-blocking — without it, modern
browsers and mobile OSes silently route DNS to public DoH/DoT
resolvers and the local blocklists never see the queries. See
[Agent Guide - DNS Bypass Enforcement](agent-guide.md#dns-bypass-enforcement)
for what each mode does and
[System and Settings API](api-system.md#dns-bypass-enforcement)
for the underlying API.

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

## Automatic Backups

**Route**: Settings > Maintenance > Auto-Backup

See [Backup & Disaster Recovery](backup-restore.md) for the full guide including restore procedures.

### Quick Reference

| Section | What you configure |
|---------|-------------------|
| **Schedule** | Enable/disable, time of day (HH:MM) |
| **Scope** | Include database, gateway config, agent configs |
| **DB Retention** | How long to keep database backups (1-365 days) |
| **Gateway Retention** | How long to keep gateway config backups (1-365 days) |
| **Agent Retention** | How long to keep agent config backups (1-365 days) |
| **Last Run** | Timestamp, status, and error details of the last backup |
| **Run Backup Now** | Trigger immediate backup of all enabled types |
| **Run Retention Cleanup** | Immediately delete expired backups (local + remote agents) |

---

## Remote Backup Storage

**Route**: Settings > Maintenance > Remote Backup Storage

See [Backup & Disaster Recovery](backup-restore.md#remote-backup-storage) for the full guide.

### Quick Reference

| Section | What you configure |
|---------|-------------------|
| **Protocol** | SMB/CIFS, NFS, or SFTP |
| **Server** | Hostname or IP of the remote storage server |
| **Share/Path** | Share name (SMB) or export path (NFS/SFTP) |
| **Credentials** | Username + password (SMB), username + SSH key (SFTP), or none (NFS) |
| **Mount Point** | Local path where the share is mounted (default: `/mnt/privycs-backup`) |
| **Mount Options** | Protocol-specific options (e.g. `vers=3.0` for SMB) |
| **Test Connection** | Verify mount, write, and unmount without persisting |
| **Mount / Unmount** | Activate or deactivate the remote mount |
| **Backup Destination** | Choose where new backups go: Remote or Local (visible when mounted) |
| **Copy to Remote** | Copy all local backups to the remote share (originals remain) |
| **Move to Remote** | Copy to remote and delete local source files |

Credentials are encrypted with AES-256-GCM in the database. The mount persists across reboots via fstab (SMB/NFS) or a systemd mount unit (SFTP). Agent backups on the agents are never deleted by copy/move operations.

---

## Disk Cleanup

**Route**: Settings > Disk Cleanup

Automated cleanup of log files and deployment artifacts to prevent disk space exhaustion.

### Quick Reference

| Section | What you configure |
|---------|-------------------|
| **Disk Usage** | Current usage bar with total/used/free display |
| **Auto-Cleanup** | Enable/disable, schedule hour (0-23), runs daily |
| **Suricata Log Retention** | Days to keep (default: 3), stats.log max size in MB (default: 500) |
| **OpenVPN Log Retention** | Days to keep (default: 7) |
| **PostgreSQL Log Retention** | Days to keep (default: 7) |
| **Web Deploy Backups** | Number of old backups to keep (default: 3) |
| **Disk Warning Threshold** | Percentage at which a notification is sent (default: 80%) |
| **Run Cleanup Now** | Trigger immediate cleanup |

Auto-cleanup runs daily after the scheduled backup (if enabled). Cleanup results are stored and displayed on the settings page. The disk warning threshold triggers a notification through all configured notification channels when exceeded.

---

## Database Maintenance

**Route**: Settings > DB Maintenance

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

---

## Encryption Settings

**Route**: Settings > Encryption (`/settings/encryption`)

Manage the master encryption key used for field-level encryption of sensitive data in the database.

### Key Status Display

The encryption settings page shows the current state of the master key:

| Field | What it shows |
|-------|--------------|
| **Current Key** | Masked value (first 8 and last 4 characters visible, rest replaced with dots) |
| **Key Source** | Where the key was loaded from: `secrets.env`, `environment variable`, or `not configured` |
| **Encrypted Fields** | Count of database fields currently encrypted with this key |

### Generate New Key

Click **Generate Key** to create a cryptographically secure 32-byte (256-bit) key using the operating system's random number generator. The generated key is displayed in the input field for review before saving. No changes are made to the database until you explicitly save.

### Change Master Key

When you save a new master key, the system performs a full re-encryption cycle:

1. Validates the new key format (must be a valid 32-byte hex-encoded string)
2. Decrypts all currently encrypted database fields using the old key
3. Re-encrypts every field with the new key
4. Writes the new key to `/etc/privycs/secrets.env`
5. Updates the in-memory key so the gateway uses the new key immediately

This operation is atomic -- if any step fails, the previous key remains active and no data is left in a partially re-encrypted state.

### Key Storage

The master key is persisted to `/etc/privycs/secrets.env` on the gateway host. This file is read at gateway startup. If the file does not exist or does not contain a valid key, the gateway starts without encryption and logs a warning.

| Detail | Value |
|--------|-------|
| **File path** | `/etc/privycs/secrets.env` |
| **Format** | `ENCRYPTION_KEY=<hex-encoded-32-byte-key>` |
| **Permissions** | Readable only by the privycs service user |
| **Algorithm** | AES-256-GCM |

### What Gets Encrypted

Field-level encryption protects sensitive values stored in the database, including but not limited to:

- OAuth client secrets
- SMTP passwords
- Threat intelligence API keys
- DNS provider API tokens
- Any user-configured credential stored through the settings interface

Encryption is transparent to the application. Encrypted fields are decrypted on read and encrypted on write by the gateway's encryption middleware.

---

## Notification Channels

**Route**: User Settings > Notifications (`/user-settings/notifications`)

Privycs supports four independent notification channels. Each channel can be enabled or disabled individually, and each supports per-category toggles so you control exactly which events reach which destination.

### Available Channels

| Channel | Transport | Cost | Best For |
|---------|-----------|------|----------|
| **Pushover** | Mobile push notification | Paid (one-time per platform) | Instant mobile alerts, battery-friendly |
| **Telegram** | Bot message via Telegram API | Free | Team channels, group chat, works behind firewalls |
| **Webhook** | HTTP POST to any URL | Free | Slack, Discord, PagerDuty, custom SIEM, automation |
| **Email** | SMTP | Depends on provider | Formal records, compliance, digest-friendly |

### Per-Channel Configuration

Every channel has two levels of configuration:

1. **Master toggle** -- enables or disables the entire channel.
2. **Category toggles** -- control which event types are sent through that channel.

### Notification Categories

| Category | What it covers |
|----------|---------------|
| `security_alerts` | Failed logins, brute-force detection, unauthorized access attempts |
| `server_status` | Agent connect/disconnect, service restarts, health changes |
| `vpn_changes` | Interface created/deleted, peer added/removed, configuration changes |
| `maintenance` | Scheduled maintenance, system updates, backup events |
| `health_alerts` | CPU/memory/disk threshold breaches, performance degradation |
| `certificate_expiry` | TLS and VPN certificate approaching expiration |

**Critical events** (such as security breaches or total service failures) are always delivered regardless of category toggle state. This ensures you never miss an event that requires immediate action.

### Telegram Setup

1. Open Telegram and search for **@BotFather**.
2. Send `/newbot` and follow the prompts to create a bot. You will receive a **bot token** in the format `123456789:ABCdefGHIjklMNOpqrsTUVwxyz`.
3. Start a conversation with your new bot (search for it by the username you chose) and send any message. This creates the chat.
4. To find your **chat ID**: send a message to your bot, then open `https://api.telegram.org/bot<YOUR_BOT_TOKEN>/getUpdates` in a browser. Look for `"chat":{"id":123456789}` in the response.
5. In Privycs, go to **User Settings > Notifications**, expand the Telegram section, and enter the bot token and chat ID.
6. Click **Validate Token** to verify the bot token is valid and the bot can reach the Telegram API.
7. Click **Send Test Message** to confirm the full pipeline works. You should receive a test notification in Telegram within seconds.

For group chats: add the bot to your group, send a message in the group, and use the `getUpdates` method above to find the group chat ID (it will be a negative number).

### Webhook Setup

1. In Privycs, go to **User Settings > Notifications**, expand the Webhook section.
2. Enter the **URL** where Privycs should POST events. This can be any HTTPS endpoint: a Slack incoming webhook, a Discord webhook, a PagerDuty integration URL, or your own server.
3. Optionally enter an **HMAC Secret**. When set, Privycs signs every request with an HMAC-SHA256 signature in the `X-Privycs-Signature-256` header. This lets the receiving server verify that the payload was sent by Privycs and not tampered with.
4. Click **Send Test Message** to verify connectivity.

**Webhook JSON Payload Format:**

```json
{
  "event": "agent_disconnected",
  "severity": "warning",
  "title": "Agent Offline: gateway-prod-01",
  "message": "Agent gateway-prod-01 has been unreachable for 5 minutes.",
  "category": "server_status",
  "timestamp": "2026-03-24T14:32:00Z",
  "metadata": {
    "agent_id": "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
    "agent_name": "gateway-prod-01",
    "last_seen": "2026-03-24T14:27:00Z"
  }
}
```

**HMAC Signature Verification (example in Python):**

```python
import hmac
import hashlib

def verify_signature(payload_body, secret, signature_header):
    expected = "sha256=" + hmac.new(
        secret.encode("utf-8"),
        payload_body,
        hashlib.sha256
    ).hexdigest()
    return hmac.compare_digest(expected, signature_header)
```

### Email Setup

Email notifications use the SMTP configuration from **Settings > Email**. See [Email Settings](#email-settings) above. Once SMTP is configured and working, the Email channel appears in the notification settings with the same per-category toggles as the other channels.

---

## OpenVPN Client Routing

**Route**: VPN > OpenVPN > Clients (or VPN > Unified > Connections)

Per-client routing controls for OpenVPN split tunnel configurations. All settings are in the client edit modal.

### Push Routes

| Setting | What to enter | Notes |
|---------|--------------|-------|
| **Client Push Routes** | CIDR ranges, one per line | Networks routed through the VPN tunnel |

Enter networks in CIDR notation (e.g., `10.100.0.0/16`). Privycs converts them to OpenVPN format (`push "route 10.100.0.0 255.255.0.0"`) and writes them to the client's CCD file.

For complex split tunnel setups (e.g., "route all public IPs through VPN"), use the **Subnet Calculator** at `/tools/subnet-calculator` to generate the route list automatically.

### Excluded Networks (net_gateway)

| Setting | What to enter | Notes |
|---------|--------------|-------|
| **Excluded Networks** | CIDR ranges, one per line | Networks routed through the client's local gateway, bypassing the VPN |

After `push-reset` clears server defaults, clients have no local gateway route. Without excluded networks, traffic to non-pushed destinations may be dropped or routed unpredictably. Excluded networks add explicit `net_gateway` routes so the client knows to send this traffic through its local internet connection.

The Subnet Calculator outputs both push routes and excluded networks simultaneously. When you calculate split tunnel routes, copy the excluded networks output into this field.

### Networks Behind Peer (iroute)

| Setting | What to enter | Notes |
|---------|--------------|-------|
| **Networks Behind Peer** | CIDR ranges, one per line | Networks reachable through this client (e.g., a branch office LAN) |

Tells the OpenVPN server to route traffic for these networks through this client's tunnel. Used when the client acts as a gateway for a LAN behind it. The client itself does not see this directive -- it is server-side only.

A corresponding push route for the same network should also be configured (either server-wide or per-client) so that other clients know to send traffic for that network into the VPN.

### Subnet Calculator

**Route**: Tools > Subnet Calculator (`/tools/subnet-calculator`)

Takes allowed IPs and excluded IPs as input and produces:
- **WireGuard AllowedIPs** -- comma-separated CIDR list
- **OpenVPN Push Routes** -- `push "route ..."` directives for the Client Push Routes field
- **OpenVPN Excluded Networks** -- `push "route ... net_gateway"` directives for the Excluded Networks field

The excluded networks output is displayed in a warning-colored box with a copy button.

---

## LDAP / Active Directory Sync

**Route**: Users > AD/LDAP

Synchronize user accounts from an LDAP or Active Directory server. LDAP-sourced users authenticate directly against the directory server at login.

### Connection Settings

| Setting | Description |
|---------|-------------|
| **Server URL** | LDAP server address: `ldaps://dc.example.com:636` or `ldap://dc.example.com:389` |
| **Bind DN** | Service account Distinguished Name |
| **Bind Password** | Service account password (encrypted at rest) |
| **Use TLS** | Enable StartTLS for `ldap://` connections |
| **Skip TLS Verify** | Skip certificate validation (not recommended for production) |

### Search Configuration

| Setting | Default | Description |
|---------|---------|-------------|
| **Base DN** | | Starting point for user search (e.g. `OU=Users,DC=example,DC=com`) |
| **Search Filter** | `(objectClass=user)` | LDAP filter to select users |
| **Username Attribute** | `sAMAccountName` | AD/LDAP attribute for username |
| **Email Attribute** | `mail` | Attribute for email address |
| **First Name Attribute** | `givenName` | Attribute for first name |
| **Last Name Attribute** | `sn` | Attribute for last name |

### Role Mapping

| Setting | Description |
|---------|-------------|
| **Default Role** | Role assigned to synced users (usually `user`) |
| **Admin Group DN** | Members of this group get `admin` role |
| **Group DN** | Only sync members of this group (optional) |
| **Enable Group Filter** | Restrict sync to group members only |

### Sync Schedule

| Setting | Default | Description |
|---------|---------|-------------|
| **Enable Auto-Sync** | On | Automatically sync on a schedule |
| **Sync Interval** | 6 hours | How often to run the sync (1, 3, 6, 12, or 24 hours) |

### Authentication

LDAP-sourced users authenticate via LDAP bind at login -- Privycs connects to the directory and verifies the password directly. No local password hash is stored. Existing local and OAuth users with the same email are never overwritten.

**Login fallback chain**: When a user with LDAP source logs in, the gateway tries LDAP bind first. If the LDAP server is unreachable, the gateway falls back to bcrypt password verification (if the user has a local password hash). If both fail, OAuth tokens are checked. This ensures that a temporary directory outage does not lock out users who also have a local password.

**LDAP as additional auth**: When the sync encounters an existing local or OAuth user with the same email address, it does not replace or convert that account. Instead, LDAP is added as an additional authentication method. The user can then log in via any of their configured methods (LDAP bind, local password, or OAuth).

### Role Override

When an administrator manually changes a synced user's role in the Privycs UI (for example, promoting a user to `admin`), the system sets `role_override = true` on that user record. Subsequent LDAP syncs will skip the role for that user, preserving the manual assignment. This prevents the sync from demoting a hand-picked admin back to `user` just because they are not in the LDAP admin group.

To re-enable LDAP-driven role assignment for a user, change their role again through the UI or remove the override flag.

### Configuration Panel

The connection settings, search configuration, role mapping, and sync schedule sections are displayed in a collapsible panel. Click the panel header to expand or collapse it. This keeps the page compact when you only need to review the synced users table.

### Synced Users Table

The AD/LDAP tab also shows a table of all users imported from the directory with columns for name, email, role, LDAP DN, status (active/inactive), and last sync time. Use the refresh button to reload the list after a sync.

---

## Digital Twin Autosync

**Route**: Settings > Digital Twin Autosync

A digital twin is a managed clone of a source interface (any protocol) on another agent. The clone is read-only in the UI; it is kept converged with its source by the autosync subsystem. This page tunes how that convergence runs. Changes apply within a few seconds without a restart.

These settings are global. Per-twin actions live on the twin itself: the twin chip in the interface list and the Gap Analyzer both offer a menu to **toggle autosync on or off at any time** and to **unlink the twin**. Unlinking is release-only - it removes the twin relationship so the clone becomes a normal editable interface again; the clone interface and all its peers/clients/connections are kept intact and nothing is deleted.

### Event Engine

The primary path: a successful add or update on a source interface (peer, client, connection, bypass, or interface settings) schedules a debounced reconcile of its autosync clones.

| Setting | What to enter | Notes |
|---------|--------------|-------|
| **Enable Event Autosync** | On/Off | Master switch. Off disables all source-to-clone event propagation |
| **Debounce Window** | 2-60 seconds | Coalesces a burst of changes (e.g. a bulk import) into a single reconcile. Minimum 2 s |

### Backstop Worker

A periodic safety-net that re-reconciles only stale autosync twins - those the event path missed (a gateway restart mid-debounce, a failed reconcile, an external database change). It performs the same add/update work as the event engine; it never overlaps a twin already in flight.

| Setting | What to enter | Notes |
|---------|--------------|-------|
| **Enable Backstop** | On/Off | Periodic stale-only reconcile on a timer |
| **Reconcile Interval** | 5-60 minutes | A twin reconciled by the event engine within this window is treated as fresh and skipped. Minimum 5 min |
| **Max Twins Per Tick** | 1-100 | Bounds load: at most this many stale twins are reconciled per tick |

### Delete Propagation

Source deletions are propagated to the clone. When the source no longer has an entity that exists on the clone, that clone-only entity is removed using the same tested per-protocol delete handler a manual delete uses (peer, OpenVPN client, or IPSec connection) - including the agent-side teardown.

Deletion is deliberately conservative:

- Only the **backstop worker** ever deletes - never the event path. This makes each confirm pass a time-separated observation rather than a burst of rapid event reconciles.
- A clone-only entity is removed only after it has been observed clone-only for **Delete Confirm Passes** consecutive backstop ticks. If the entity reappears on the source in between, the counter resets. With the defaults (2 passes, 15 min interval) a stale clone entity is removed roughly 15-30 minutes after the source entity is deleted.
- Entities whose deletion is already in progress are excluded from detection, so an in-flight delete is never re-issued.

| Setting | What to enter | Notes |
|---------|--------------|-------|
| **Delete Confirm Passes** | 1-3 | Consecutive backstop ticks an entity must stay clone-only before removal. 1 removes on first detection. Minimum 1 |

Until the configured number of passes is reached the twin status shows drift with an "awaiting delete confirm" detail.

### Emergency Disable

Either subsystem can be hard-disabled without database access via environment variables on the gateway: `PRIVYCS_TWIN_AUTOSYNC_ENABLED=false` (event engine) and `PRIVYCS_TWIN_BACKSTOP_ENABLED=false` (backstop worker). An environment override can only turn a subsystem off; it never enables one that the settings have disabled.

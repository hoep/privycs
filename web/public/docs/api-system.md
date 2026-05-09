# System and Settings API

Endpoints for health checks, metrics, data retention, agent updates, SSL certificates, and kill switch.

---

## Health Check

Public endpoint to verify the gateway service is running.

`GET /health` **Public**

```bash
curl -X GET "YOUR_API_URL/health"
```
```php
<?php
$ch = curl_init();
curl_setopt_array($ch, [
    CURLOPT_URL            => 'YOUR_API_URL/health',
    CURLOPT_RETURNTRANSFER => true,
]);
$response = curl_exec($ch);
$httpCode = curl_getinfo($ch, CURLINFO_HTTP_CODE);
curl_close($ch);

echo "Status: HTTP $httpCode\n";
$data = json_decode($response, true);
print_r($data);
```
```perl
use LWP::UserAgent;
use JSON;

my $ua  = LWP::UserAgent->new();
my $res = $ua->get('YOUR_API_URL/health');

if ($res->is_success) {
    my $data = decode_json($res->content);
    print "Status: $data->{status}\n";
} else {
    die "Health check failed: " . $res->status_line;
}
```
```javascript
const response = await fetch(`YOUR_API_URL/health`);
const data = await response.json();
console.log("Status:", data.status);
```

---

## Prometheus Metrics

Public endpoint exposing Prometheus-compatible metrics for scraping.

`GET /metrics` **Public**

```bash
curl -X GET "YOUR_API_URL/metrics"
```
```php
<?php
$ch = curl_init();
curl_setopt_array($ch, [
    CURLOPT_URL            => 'YOUR_API_URL/metrics',
    CURLOPT_RETURNTRANSFER => true,
]);
$response = curl_exec($ch);
curl_close($ch);

echo $response;
```
```perl
use LWP::UserAgent;

my $ua  = LWP::UserAgent->new();
my $res = $ua->get('YOUR_API_URL/metrics');

if ($res->is_success) {
    print $res->content;
} else {
    die "Metrics fetch failed: " . $res->status_line;
}
```
```javascript
const response = await fetch(`YOUR_API_URL/metrics`);
const text = await response.text();
console.log(text);
```

---

## Data Retention Config

Retrieve the current data retention policy configuration.

`GET /api/v1/data-retention/policy` **Auth**

```bash
curl -X GET "YOUR_API_URL/api/v1/data-retention/policy" \
  -H "Authorization: Bearer YOUR_TOKEN"
```
```php
<?php
$ch = curl_init();
curl_setopt_array($ch, [
    CURLOPT_URL            => 'YOUR_API_URL/api/v1/data-retention/policy',
    CURLOPT_RETURNTRANSFER => true,
    CURLOPT_HTTPHEADER     => [
        'Authorization: Bearer YOUR_TOKEN',
    ],
]);
$response = curl_exec($ch);
curl_close($ch);

$policy = json_decode($response, true);
echo "Retention: " . $policy['retention_days'] . " days\n";
```
```perl
use LWP::UserAgent;
use JSON;

my $ua  = LWP::UserAgent->new();
my $req = HTTP::Request->new(
    GET => 'YOUR_API_URL/api/v1/data-retention/policy'
);
$req->header('Authorization' => 'Bearer YOUR_TOKEN');

my $res = $ua->request($req);
if ($res->is_success) {
    my $policy = decode_json($res->content);
    print "Retention: $policy->{retention_days} days\n";
} else {
    die "Request failed: " . $res->status_line;
}
```
```javascript
const response = await fetch(`YOUR_API_URL/api/v1/data-retention/policy`, {
  headers: {
    Authorization: "Bearer YOUR_TOKEN",
  },
});
const policy = await response.json();
console.log("Retention:", policy.retention_days, "days");
```

---

## Agent Binary Update

Trigger a remote binary update for a specific agent. The gateway pushes the new binary over the WebSocket connection.

`POST /api/v1/admin/agents/{agent_id}/binary-update` **Admin**

```bash
curl -X POST "YOUR_API_URL/api/v1/admin/agents/YOUR_AGENT_ID/binary-update" \
  -H "Authorization: Bearer YOUR_TOKEN"
```
```php
<?php
$ch = curl_init();
curl_setopt_array($ch, [
    CURLOPT_URL            => 'YOUR_API_URL/api/v1/admin/agents/YOUR_AGENT_ID/binary-update',
    CURLOPT_RETURNTRANSFER => true,
    CURLOPT_POST           => true,
    CURLOPT_HTTPHEADER     => [
        'Authorization: Bearer YOUR_TOKEN',
    ],
]);
$response = curl_exec($ch);
$httpCode = curl_getinfo($ch, CURLINFO_HTTP_CODE);
curl_close($ch);

echo "HTTP $httpCode\n";
$result = json_decode($response, true);
echo "Update status: " . $result['status'] . "\n";
```
```perl
use LWP::UserAgent;
use JSON;

my $ua  = LWP::UserAgent->new();
my $req = HTTP::Request->new(
    POST => 'YOUR_API_URL/api/v1/admin/agents/YOUR_AGENT_ID/binary-update'
);
$req->header('Authorization' => 'Bearer YOUR_TOKEN');

my $res = $ua->request($req);
if ($res->is_success) {
    my $result = decode_json($res->content);
    print "Update status: $result->{status}\n";
} else {
    die "Request failed: " . $res->status_line;
}
```
```javascript
const response = await fetch(
  `YOUR_API_URL/api/v1/admin/agents/YOUR_AGENT_ID/binary-update`,
  {
    method: "POST",
    headers: {
      Authorization: "Bearer YOUR_TOKEN",
    },
  }
);
const result = await response.json();
console.log("Update status:", result.status);
```

---

## SSL Certificate Generate

Generate or renew an SSL certificate for a domain using the integrated ACME client.

`POST /api/v1/ssl/certificate/{domain}/generate` **Admin**

| Field | Type | Description |
|-------|------|-------------|
| `force` | boolean | Force regeneration even if certificate is still valid |
| `dryRun` | boolean | Validate without issuing a certificate |

```bash
curl -X POST "YOUR_API_URL/api/v1/ssl/certificate/example.com/generate" \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "force": false,
    "dryRun": false
  }'
```
```php
<?php
$domain = 'example.com';

$ch = curl_init();
curl_setopt_array($ch, [
    CURLOPT_URL            => "YOUR_API_URL/api/v1/ssl/certificate/$domain/generate",
    CURLOPT_RETURNTRANSFER => true,
    CURLOPT_POST           => true,
    CURLOPT_HTTPHEADER     => [
        'Authorization: Bearer YOUR_TOKEN',
        'Content-Type: application/json',
    ],
    CURLOPT_POSTFIELDS     => json_encode([
        'force'  => false,
        'dryRun' => false,
    ]),
]);
$response = curl_exec($ch);
$httpCode = curl_getinfo($ch, CURLINFO_HTTP_CODE);
curl_close($ch);

echo "HTTP $httpCode\n";
$cert = json_decode($response, true);
echo "Certificate expires: " . $cert['expires_at'] . "\n";
```
```perl
use LWP::UserAgent;
use JSON;

my $domain = 'example.com';
my $ua  = LWP::UserAgent->new();
my $req = HTTP::Request->new(
    POST => "YOUR_API_URL/api/v1/ssl/certificate/$domain/generate"
);
$req->header('Authorization' => 'Bearer YOUR_TOKEN');
$req->header('Content-Type'  => 'application/json');
$req->content(encode_json({
    force  => JSON::false,
    dryRun => JSON::false,
}));

my $res = $ua->request($req);
if ($res->is_success) {
    my $cert = decode_json($res->content);
    print "Certificate expires: $cert->{expires_at}\n";
} else {
    die "Request failed: " . $res->status_line;
}
```
```javascript
const domain = "example.com";

const response = await fetch(
  `YOUR_API_URL/api/v1/ssl/certificate/${domain}/generate`,
  {
    method: "POST",
    headers: {
      Authorization: "Bearer YOUR_TOKEN",
      "Content-Type": "application/json",
    },
    body: JSON.stringify({
      force: false,
      dryRun: false,
    }),
  }
);
const cert = await response.json();
console.log("Certificate expires:", cert.expires_at);
```

---

## DNS Bypass Enforcement

Per-agent toggle that enforces — at the gateway's iptables layer — that
shielded clients use the gateway's pushed DNS resolver and cannot bypass
it via DoH (DNS-over-HTTPS) or DoT (DNS-over-TLS) to public resolvers.
Closes the recurring case where AdGuard / blocklists "don't filter ads"
on certain devices because Chrome Secure DNS, Firefox TRR, Brave,
Android Private DNS, or iOS Private Relay silently steer queries past
the local resolver. Available since v0.8.3.0.

### Modes

| Mode | Behaviour |
|---|---|
| `off` | No enforcement. Clients are free to use any DNS server, including public DoH/DoT. |
| `block_bypass` | DROP forwarded TCP/UDP 853 (DoT) and DROP forwarded TCP/UDP 443 to a curated ipset of well-known public DoH resolver IPs (Cloudflare, Google, Quad9, OpenDNS, AdGuard public, AliDNS, NextDNS, ControlD, CleanBrowsing, Comodo, Verisign — about 22 v4 + 10 v6 IPs). Plain-DNS via the agent's pushed resolver still works. |
| `force_via_redirect` | Same drops as `block_bypass`. The broader DNAT path (catch-all UDP/TCP 53 from client subnets to the agent's resolver) is currently equivalent — each VPN client subnet already gets its own per-pool DNAT rule from the routing layer. |

Only forwarded VPN-client traffic is filtered; the gateway's own
outbound (CrowdSec, system resolver, etc.) remains free to use any
resolver.

### Get Current Configuration

`GET /api/v1/agent/{agent_id}/dns-enforcement` **Admin**

```bash
curl -X GET "YOUR_API_URL/api/v1/agent/AGENT_ID/dns-enforcement" \
  -H "Authorization: Bearer YOUR_TOKEN"
```

```javascript
const response = await fetch(`YOUR_API_URL/api/v1/agent/${agentId}/dns-enforcement`, {
  headers: { Authorization: `Bearer ${token}` }
});
const { config } = await response.json();
console.log("Mode:", config.dns_enforcement_mode);
```

Response:

```json
{
  "success": true,
  "config": {
    "dns_enforcement_mode": "block_bypass",
    "dns_ipv4_primary": "192.0.2.10",
    "dns_ipv6_primary": "",
    "dns_ipv4_secondary": "",
    "dns_ipv6_secondary": ""
  }
}
```

### Update Configuration

`PUT /api/v1/agent/{agent_id}/dns-enforcement` **Admin**

The agent rebuilds its iptables chain `PRIVYCS_DNS_ENFORCE` idempotently
on each `system_config` receipt, which the gateway pushes immediately
after a successful PUT. Mode change takes effect within one WebSocket
round-trip — typically under one second.

```bash
curl -X PUT "YOUR_API_URL/api/v1/agent/AGENT_ID/dns-enforcement" \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "dns_enforcement_mode": "block_bypass",
    "dns_ipv4_primary": "192.0.2.10",
    "dns_ipv6_primary": ""
  }'
```

```javascript
await fetch(`YOUR_API_URL/api/v1/agent/${agentId}/dns-enforcement`, {
  method: "PUT",
  headers: {
    Authorization: `Bearer ${token}`,
    "Content-Type": "application/json"
  },
  body: JSON.stringify({
    dns_enforcement_mode: "block_bypass",
    dns_ipv4_primary: "192.0.2.10"
  })
});
```

The mode value is validated server-side against the allowed set
(`off`, `block_bypass`, `force_via_redirect`). Anything else returns
HTTP 400.

### Realistic Scope

The curated ipset covers ~95% of practical bypass attempts. Apps that
hardcode their own DoH endpoint behind general Cloudflare 443
infrastructure (some chat apps with non-standard endpoints, future
resistant-discovery mechanisms) may still slip through. SNI inspection
is the next layer if the operator needs higher coverage; not in
scope for this release.

---

## Kill Switch Enable

Activate the network kill switch. When enabled, all VPN traffic is blocked if the VPN connection drops, preventing data leaks outside the tunnel.

`POST /api/v1/killswitch/enable` **Admin**

```bash
curl -X POST "YOUR_API_URL/api/v1/killswitch/enable" \
  -H "Authorization: Bearer YOUR_TOKEN"
```
```php
<?php
$ch = curl_init();
curl_setopt_array($ch, [
    CURLOPT_URL            => 'YOUR_API_URL/api/v1/killswitch/enable',
    CURLOPT_RETURNTRANSFER => true,
    CURLOPT_POST           => true,
    CURLOPT_HTTPHEADER     => [
        'Authorization: Bearer YOUR_TOKEN',
    ],
]);
$response = curl_exec($ch);
$httpCode = curl_getinfo($ch, CURLINFO_HTTP_CODE);
curl_close($ch);

echo "HTTP $httpCode\n";
$result = json_decode($response, true);
echo "Kill switch: " . $result['status'] . "\n";
```
```perl
use LWP::UserAgent;
use JSON;

my $ua  = LWP::UserAgent->new();
my $req = HTTP::Request->new(
    POST => 'YOUR_API_URL/api/v1/killswitch/enable'
);
$req->header('Authorization' => 'Bearer YOUR_TOKEN');

my $res = $ua->request($req);
if ($res->is_success) {
    my $result = decode_json($res->content);
    print "Kill switch: $result->{status}\n";
} else {
    die "Request failed: " . $res->status_line;
}
```
```javascript
const response = await fetch(`YOUR_API_URL/api/v1/killswitch/enable`, {
  method: "POST",
  headers: {
    Authorization: "Bearer YOUR_TOKEN",
  },
});
const result = await response.json();
console.log("Kill switch:", result.status);
```

---

## Notification Channel API

Endpoints for managing per-user notification channel configurations. All endpoints require authentication via Bearer token.

---

### Get Telegram Configuration

Retrieve the current Telegram notification settings for the authenticated user.

`GET /api/v1/user/notifications/telegram` **Auth**

```bash
curl -X GET "YOUR_API_URL/api/v1/user/notifications/telegram" \
  -H "Authorization: Bearer YOUR_TOKEN"
```

Response:

```json
{
  "enabled": true,
  "chat_id": "123456789",
  "bot_token": "110201543:AAHdqTcvCH1vGWJxfSeofSAs0K5PALDsaw",
  "notifications": {
    "security_alerts": true,
    "server_status": true,
    "vpn_changes": false,
    "maintenance": false,
    "health_alerts": true,
    "certificate_expiry": true
  }
}
```

---

### Save Telegram Configuration

Create or update Telegram notification settings.

`PUT /api/v1/user/notifications/telegram` **Auth**

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `enabled` | boolean | yes | Master toggle for Telegram notifications |
| `chat_id` | string | yes | Telegram chat or group ID |
| `bot_token` | string | yes | Bot token from @BotFather |
| `notifications` | object | yes | Per-category toggle map |

```bash
curl -X PUT "YOUR_API_URL/api/v1/user/notifications/telegram" \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "enabled": true,
    "chat_id": "123456789",
    "bot_token": "110201543:AAHdqTcvCH1vGWJxfSeofSAs0K5PALDsaw",
    "notifications": {
      "security_alerts": true,
      "server_status": true,
      "vpn_changes": true,
      "maintenance": false,
      "health_alerts": true,
      "certificate_expiry": true
    }
  }'
```

---

### Test Telegram Notification

Send a test message to the configured Telegram chat to verify connectivity.

`POST /api/v1/user/notifications/telegram/test` **Auth**

```bash
curl -X POST "YOUR_API_URL/api/v1/user/notifications/telegram/test" \
  -H "Authorization: Bearer YOUR_TOKEN"
```

Response:

```json
{
  "success": true,
  "message": "Test message sent successfully"
}
```

---

### Validate Telegram Bot Token

Verify that a bot token is valid by calling the Telegram `getMe` API.

`POST /api/v1/user/notifications/telegram/validate` **Auth**

```bash
curl -X POST "YOUR_API_URL/api/v1/user/notifications/telegram/validate" \
  -H "Authorization: Bearer YOUR_TOKEN"
```

Response:

```json
{
  "valid": true,
  "bot_username": "privycs_alerts_bot"
}
```

---

### Get Webhook Configuration

Retrieve the current webhook notification settings for the authenticated user.

`GET /api/v1/user/notifications/webhook` **Auth**

```bash
curl -X GET "YOUR_API_URL/api/v1/user/notifications/webhook" \
  -H "Authorization: Bearer YOUR_TOKEN"
```

Response:

```json
{
  "enabled": true,
  "url": "https://hooks.slack.com/services/T00000000/B00000000/XXXXXXXXXXXXXXXXXXXXXXXX",
  "secret": "whsec_a1b2c3d4e5f6",
  "notifications": {
    "security_alerts": true,
    "server_status": true,
    "vpn_changes": true,
    "maintenance": true,
    "health_alerts": true,
    "certificate_expiry": true
  }
}
```

---

### Save Webhook Configuration

Create or update webhook notification settings.

`PUT /api/v1/user/notifications/webhook` **Auth**

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `enabled` | boolean | yes | Master toggle for webhook notifications |
| `url` | string | yes | HTTPS endpoint to receive POST requests |
| `secret` | string | no | HMAC-SHA256 secret for request signing |
| `notifications` | object | yes | Per-category toggle map |

```bash
curl -X PUT "YOUR_API_URL/api/v1/user/notifications/webhook" \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "enabled": true,
    "url": "https://hooks.slack.com/services/T00000000/B00000000/XXXXXXXXXXXXXXXXXXXXXXXX",
    "secret": "whsec_a1b2c3d4e5f6",
    "notifications": {
      "security_alerts": true,
      "server_status": true,
      "vpn_changes": true,
      "maintenance": true,
      "health_alerts": true,
      "certificate_expiry": true
    }
  }'
```

---

### Test Webhook Notification

Send a test payload to the configured webhook URL to verify connectivity and signature validation.

`POST /api/v1/user/notifications/webhook/test` **Auth**

```bash
curl -X POST "YOUR_API_URL/api/v1/user/notifications/webhook/test" \
  -H "Authorization: Bearer YOUR_TOKEN"
```

Response:

```json
{
  "success": true,
  "message": "Test webhook delivered successfully",
  "status_code": 200
}
```

---

### Webhook Payload Format

Every webhook delivery is an HTTP POST with `Content-Type: application/json`. The body contains:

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

| Field | Type | Description |
|-------|------|-------------|
| `event` | string | Machine-readable event identifier |
| `severity` | string | One of `info`, `warning`, `error`, `critical` |
| `title` | string | Human-readable summary |
| `message` | string | Detailed description |
| `category` | string | Notification category (matches category toggle names) |
| `timestamp` | string | ISO 8601 UTC timestamp |
| `metadata` | object | Event-specific context (varies by event type) |

### HMAC Signature Verification

When a webhook secret is configured, every request includes the header `X-Privycs-Signature-256` containing a hex-encoded HMAC-SHA256 digest of the raw request body.

**Verification example (Go):**

```go
import (
    "crypto/hmac"
    "crypto/sha256"
    "encoding/hex"
    "fmt"
    "io"
    "net/http"
)

func verifySignature(r *http.Request, secret string) (bool, error) {
    body, err := io.ReadAll(r.Body)
    if err != nil {
        return false, err
    }

    mac := hmac.New(sha256.New, []byte(secret))
    mac.Write(body)
    expected := "sha256=" + hex.EncodeToString(mac.Sum(nil))

    actual := r.Header.Get("X-Privycs-Signature-256")
    return hmac.Equal([]byte(expected), []byte(actual)), nil
}
```

**Verification example (Python):**

```python
import hmac
import hashlib

def verify_signature(payload_body: bytes, secret: str, signature_header: str) -> bool:
    expected = "sha256=" + hmac.new(
        secret.encode("utf-8"),
        payload_body,
        hashlib.sha256
    ).hexdigest()
    return hmac.compare_digest(expected, signature_header)
```

**Verification example (Node.js):**

```javascript
const crypto = require("crypto");

function verifySignature(payloadBody, secret, signatureHeader) {
  const expected =
    "sha256=" +
    crypto.createHmac("sha256", secret).update(payloadBody).digest("hex");
  return crypto.timingSafeEqual(
    Buffer.from(expected),
    Buffer.from(signatureHeader)
  );
}
```

---

## Backup Schedule API

Endpoints for managing the automatic backup scheduler. All endpoints require admin authentication.

---

### Get Backup Schedule

Retrieve the current backup schedule configuration and last run status.

`GET /api/v1/backup/schedule` **Admin**

```bash
curl -X GET "YOUR_API_URL/api/v1/backup/schedule" \
  -H "Authorization: Bearer YOUR_TOKEN"
```

Response:

```json
{
  "success": true,
  "config": {
    "enabled": true,
    "retention_db": "30",
    "retention_gateway": "30",
    "retention_agents": "7",
    "location": "/var/backups/privycs",
    "schedule_hour": 3,
    "schedule_minute": 0,
    "include_db": true,
    "include_gateway": true,
    "include_agents": true,
    "last_run": "2026-03-24T03:00:15Z",
    "last_status": "success",
    "last_error": null
  }
}
```

---

### Update Backup Schedule

Update one or more backup schedule settings. Only include fields you want to change.

`PUT /api/v1/backup/schedule` **Admin**

| Field | Type | Description |
|-------|------|-------------|
| `enabled` | boolean | Master toggle for automatic backups |
| `retention_db` | string | Days to keep database backups |
| `retention_gateway` | string | Days to keep gateway config backups |
| `retention_agents` | string | Days to keep agent config backups |
| `schedule_hour` | integer | Hour (0-23) for daily backup |
| `schedule_minute` | integer | Minute (0-59) for daily backup |
| `include_db` | boolean | Include database in backups |
| `include_gateway` | boolean | Include gateway config in backups |
| `include_agents` | boolean | Include agent configs in backups |

```bash
curl -X PUT "YOUR_API_URL/api/v1/backup/schedule" \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "enabled": true,
    "retention_db": "90",
    "retention_agents": "7",
    "schedule_hour": 2,
    "schedule_minute": 30
  }'
```

Response:

```json
{
  "success": true
}
```

---

### Trigger Backup Now

Run an immediate backup of all enabled types without waiting for the schedule.

`POST /api/v1/backup/schedule/run-now` **Admin**

```bash
curl -X POST "YOUR_API_URL/api/v1/backup/schedule/run-now" \
  -H "Authorization: Bearer YOUR_TOKEN"
```

Response:

```json
{
  "success": true,
  "message": "Backup triggered"
}
```

The backup runs asynchronously. Poll `GET /api/v1/backup/schedule` to check `last_run` and `last_status` for completion.

---

### Run Retention Cleanup

Immediately enforce retention policies on all backup types, including remote agent cleanup.

`POST /api/v1/backup/schedule/retention-now` **Admin**

```bash
curl -X POST "YOUR_API_URL/api/v1/backup/schedule/retention-now" \
  -H "Authorization: Bearer YOUR_TOKEN"
```

Response:

```json
{
  "success": true,
  "message": "Retention cleanup triggered"
}
```

This deletes local backups older than the configured retention period and sends delete commands to remote agents via WebSocket for their expired backups. At least one backup per type is always preserved.

---

## Backup Mount API

Endpoints for managing remote backup storage mounts (SMB/CIFS, NFS, SFTP). All endpoints require admin authentication.

---

### Get Mount Configuration

`GET /api/v1/backup/mount` **Admin**

```bash
curl -X GET "YOUR_API_URL/api/v1/backup/mount" \
  -H "Authorization: Bearer YOUR_TOKEN"
```

Response:

```json
{
  "success": true,
  "config": {
    "enabled": true,
    "type": "smb",
    "server": "nas.local",
    "share": "backups",
    "username": "backup-user",
    "has_password": true,
    "has_ssh_key": false,
    "options": "",
    "mount_point": "/mnt/privycs-backup",
    "status": "mounted",
    "last_error": null,
    "free_space": "1.2T",
    "mounted": true
  }
}
```

Credentials (password, SSH key) are never returned in plaintext. The `has_password` and `has_ssh_key` fields indicate whether credentials are stored.

---

### Save Mount Configuration

`PUT /api/v1/backup/mount` **Admin**

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `enabled` | boolean | no | Master toggle |
| `type` | string | no | `smb`, `nfs`, or `sftp` |
| `server` | string | no | Server hostname or IP |
| `share` | string | no | Share name or export path |
| `username` | string | no | Login username (SMB/SFTP) |
| `password` | string | no | Password (SMB only, encrypted at rest) |
| `ssh_key` | string | no | SSH private key (SFTP only, encrypted at rest) |
| `options` | string | no | Additional mount options |
| `mount_point` | string | no | Local mount path (default: `/mnt/privycs-backup`) |

```bash
curl -X PUT "YOUR_API_URL/api/v1/backup/mount" \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "enabled": true,
    "type": "smb",
    "server": "nas.local",
    "share": "backups",
    "username": "backup-user",
    "password": "secret"
  }'
```

---

### Test Connection

Mount to a temporary directory, write a test file, and unmount. Does not persist anything.

`POST /api/v1/backup/mount/test` **Admin**

```bash
curl -X POST "YOUR_API_URL/api/v1/backup/mount/test" \
  -H "Authorization: Bearer YOUR_TOKEN"
```

---

### Mount Remote Storage

Mount the configured share and update the backup location. Writes an fstab entry for boot persistence.

`POST /api/v1/backup/mount/mount` **Admin**

```bash
curl -X POST "YOUR_API_URL/api/v1/backup/mount/mount" \
  -H "Authorization: Bearer YOUR_TOKEN"
```

---

### Unmount Remote Storage

Unmount the share, remove the fstab entry, and reset the backup location to local storage.

`POST /api/v1/backup/mount/unmount` **Admin**

```bash
curl -X POST "YOUR_API_URL/api/v1/backup/mount/unmount" \
  -H "Authorization: Bearer YOUR_TOKEN"
```

---

### Get Mount Status

Live mount status with free space information.

`GET /api/v1/backup/mount/status` **Admin**

```bash
curl -X GET "YOUR_API_URL/api/v1/backup/mount/status" \
  -H "Authorization: Bearer YOUR_TOKEN"
```

Response:

```json
{
  "success": true,
  "mounted": true,
  "status": "mounted",
  "free_space": "1.2T",
  "mount_point": "/mnt/privycs-backup",
  "type": "smb",
  "server": "nas.local"
}
```

---

### Migrate Backups to Remote

Copy or move local backups (DB, gateway, and agent) to the mounted remote share. Agent backups are downloaded from connected agents via WebSocket.

`POST /api/v1/backup/mount/migrate` **Admin**

| Field | Type | Default | Description |
|-------|------|---------|-------------|
| `mode` | string | `copy` | `copy` keeps local files, `move` deletes them after transfer |

```bash
# Copy local backups to remote (keep originals)
curl -X POST "YOUR_API_URL/api/v1/backup/mount/migrate" \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"mode": "copy"}'

# Move local backups to remote (delete originals)
curl -X POST "YOUR_API_URL/api/v1/backup/mount/migrate" \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"mode": "move"}'
```

Response:

```json
{
  "success": true,
  "message": "Copy complete: 4 transferred, 2 already on remote, 0 failed",
  "migrated": 4,
  "skipped": 2,
  "failed": 0
}
```

Files already present on the remote share are skipped. In `move` mode, skipped files are also deleted locally since the remote copy already exists. Agent backups on the agents themselves are never deleted.

---

### List Remote Files

List all backup files present on the mounted remote share. Used by the frontend to show "Remote" badges on agent backups.

`GET /api/v1/backup/mount/remote-files` **Admin**

```bash
curl -X GET "YOUR_API_URL/api/v1/backup/mount/remote-files" \
  -H "Authorization: Bearer YOUR_TOKEN"
```

Response:

```json
{
  "success": true,
  "mounted": true,
  "files": {
    "privycs_backup_20260325_030026.sql.gz": true,
    "gateway_backup_privycs-dev_20260325_030354.tar.gz": true,
    "agent_backup_wireguard-branch_20260325_030354.tar.gz": true
  }
}
```

---

## Disk Cleanup API

Endpoints for managing automated disk cleanup of log files and deployment artifacts.

---

### Get Disk Cleanup Config

Returns current cleanup settings and live disk usage.

`GET /api/v1/settings/disk-cleanup` **Admin**

```bash
curl -X GET "YOUR_API_URL/api/v1/settings/disk-cleanup" \
  -H "Authorization: Bearer YOUR_TOKEN"
```

Response:

```json
{
  "success": true,
  "config": {
    "suricata_days": 3,
    "openvpn_days": 7,
    "postgresql_days": 7,
    "web_backups_keep": 3,
    "suricata_stats_max_mb": 500,
    "disk_warning_percent": 80,
    "auto_enabled": true,
    "auto_hour": 4,
    "last_run": "2026-03-26T04:00:15Z",
    "last_result": "Cleaned 12 files, freed 9.5 GB"
  },
  "disk": {
    "total_gb": 94,
    "used_gb": 41,
    "free_gb": 49,
    "used_percent": 46
  }
}
```

---

### Update Disk Cleanup Config

`PUT /api/v1/settings/disk-cleanup` **Admin**

| Field | Type | Description |
|-------|------|-------------|
| `suricata_days` | integer | Days to keep Suricata logs |
| `openvpn_days` | integer | Days to keep OpenVPN logs |
| `postgresql_days` | integer | Days to keep PostgreSQL logs |
| `web_backups_keep` | integer | Number of web deploy backups to keep |
| `suricata_stats_max_mb` | integer | Max size of stats.log in MB before truncation |
| `disk_warning_percent` | integer | Disk usage percentage to trigger warning |
| `auto_enabled` | boolean | Enable daily auto-cleanup |
| `auto_hour` | integer | Hour (0-23) for auto-cleanup |

```bash
curl -X PUT "YOUR_API_URL/api/v1/settings/disk-cleanup" \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"suricata_days": 5, "disk_warning_percent": 85}'
```

---

### Run Cleanup Now

Trigger immediate disk cleanup. Runs asynchronously.

`POST /api/v1/settings/disk-cleanup/run-now` **Admin**

```bash
curl -X POST "YOUR_API_URL/api/v1/settings/disk-cleanup/run-now" \
  -H "Authorization: Bearer YOUR_TOKEN"
```

---

## API Key Management

Endpoints for creating and managing API keys for programmatic access.

---

### Create API Key

`POST /api/v1/auth/api-keys` **Auth**

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `name` | string | yes | Descriptive name for the key |
| `scopes` | string[] | no | Permissions: `read`, `write`, `admin` |
| `expires_in_days` | integer | no | Days until expiry (default: 90) |

```bash
curl -X POST "YOUR_API_URL/api/v1/auth/api-keys" \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"name": "CI/CD Pipeline", "scopes": ["read", "write"], "expires_in_days": 90}'
```

Response (full key shown only on creation):

```json
{
  "success": true,
  "key": "pvcs_a1b2c3d4e5f6a1b2c3d4e5f6a1b2c3d4",
  "id": "uuid",
  "name": "CI/CD Pipeline",
  "prefix": "pvcs_a1b",
  "scopes": ["read", "write"],
  "expires_at": "2026-06-24T00:00:00Z"
}
```

Use the key as a Bearer token: `Authorization: Bearer pvcs_a1b2c3d4...`

---

### List API Keys

`GET /api/v1/auth/api-keys` **Auth**

Returns all keys for the authenticated user. Admin users see all keys.

```bash
curl -X GET "YOUR_API_URL/api/v1/auth/api-keys" \
  -H "Authorization: Bearer YOUR_TOKEN"
```

---

### Revoke API Key

`DELETE /api/v1/auth/api-keys/{id}` **Auth**

Soft-revokes the key (sets `revoked_at`). The key remains visible for audit purposes.

```bash
curl -X DELETE "YOUR_API_URL/api/v1/auth/api-keys/KEY_UUID" \
  -H "Authorization: Bearer YOUR_TOKEN"
```

---

## LDAP Sync

Endpoints for managing LDAP / Active Directory synchronization settings.

---

### Get LDAP Configuration

`GET /api/v1/settings/ldap` **Auth**

Returns the current LDAP sync configuration. The bind password is never returned in the response; instead a `has_password` boolean indicates whether one is stored.

```bash
curl -X GET "YOUR_API_URL/api/v1/settings/ldap" \
  -H "Authorization: Bearer YOUR_TOKEN"
```

**Response:**
```json
{
  "success": true,
  "config": {
    "enabled": true,
    "server_url": "ldaps://dc.example.com:636",
    "bind_dn": "CN=svc-privycs,OU=Service Accounts,DC=example,DC=com",
    "has_password": true,
    "base_dn": "OU=Users,DC=example,DC=com",
    "search_filter": "(objectClass=user)",
    "username_attr": "sAMAccountName",
    "email_attr": "mail",
    "firstname_attr": "givenName",
    "lastname_attr": "sn",
    "group_filter_enabled": true,
    "group_dn": "CN=VPN-Users,OU=Groups,DC=example,DC=com",
    "admin_group_dn": "CN=VPN-Admins,OU=Groups,DC=example,DC=com",
    "default_role": "user",
    "sync_interval_hours": 6,
    "auto_sync_enabled": true,
    "use_tls": true,
    "skip_tls_verify": false
  }
}
```

---

### Update LDAP Configuration

`PUT /api/v1/settings/ldap` **Auth**

Save or update the LDAP sync configuration. The `bind_password` field is optional -- omit it to keep the existing stored password.

```bash
curl -X PUT "YOUR_API_URL/api/v1/settings/ldap" \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "enabled": true,
    "server_url": "ldaps://dc.example.com:636",
    "bind_dn": "CN=svc-privycs,OU=Service Accounts,DC=example,DC=com",
    "bind_password": "s3cret",
    "base_dn": "OU=Users,DC=example,DC=com",
    "search_filter": "(objectClass=user)",
    "username_attr": "sAMAccountName",
    "email_attr": "mail",
    "firstname_attr": "givenName",
    "lastname_attr": "sn",
    "default_role": "user",
    "sync_interval_hours": 6,
    "auto_sync_enabled": true,
    "use_tls": true,
    "skip_tls_verify": false
  }'
```

---

### Test LDAP Connection

`POST /api/v1/settings/ldap/test` **Auth**

Test connectivity to the configured LDAP server. Performs a bind with the provided (or stored) credentials and a base-scope search.

```bash
curl -X POST "YOUR_API_URL/api/v1/settings/ldap/test" \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "server_url": "ldaps://dc.example.com:636",
    "bind_dn": "CN=svc-privycs,OU=Service Accounts,DC=example,DC=com",
    "bind_password": "s3cret",
    "use_tls": true,
    "skip_tls_verify": false,
    "base_dn": "OU=Users,DC=example,DC=com"
  }'
```

**Response (success):**
```json
{
  "success": true,
  "message": "Connection successful"
}
```

**Response (failure):**
```json
{
  "success": false,
  "message": "LDAP Result Code 49 \"Invalid Credentials\""
}
```

---

### Trigger Manual Sync

`POST /api/v1/settings/ldap/sync` **Auth**

Trigger an immediate LDAP sync. The sync runs in the background; poll the status endpoint to track progress.

```bash
curl -X POST "YOUR_API_URL/api/v1/settings/ldap/sync" \
  -H "Authorization: Bearer YOUR_TOKEN"
```

**Response:**
```json
{
  "success": true,
  "message": "LDAP sync triggered"
}
```

---

### Get Sync Status

`GET /api/v1/settings/ldap/status` **Auth**

Returns the current sync status including last sync time, result, and any error message.

```bash
curl -X GET "YOUR_API_URL/api/v1/settings/ldap/status" \
  -H "Authorization: Bearer YOUR_TOKEN"
```

**Response:**
```json
{
  "success": true,
  "status": {
    "sync_running": false,
    "last_sync_at": "2026-03-26T10:30:00Z",
    "last_sync_result": "success",
    "last_sync_error": ""
  }
}

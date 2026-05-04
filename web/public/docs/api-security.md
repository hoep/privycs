# Security and Compliance API

Endpoints for CrowdSec integration, Suricata IDS, device posture policies, and network traffic flow analysis.

---

## CrowdSec Status

Retrieve the current CrowdSec status and active decisions for an agent.

`GET /api/v1/admin/agent/{agent_id}/crowdsec/status` **Admin**

```bash
curl -X GET "YOUR_API_URL/api/v1/admin/agent/YOUR_AGENT_ID/crowdsec/status" \
  -H "Authorization: Bearer YOUR_TOKEN"
```
```php
<?php
$ch = curl_init();
curl_setopt_array($ch, [
    CURLOPT_URL            => 'YOUR_API_URL/api/v1/admin/agent/YOUR_AGENT_ID/crowdsec/status',
    CURLOPT_RETURNTRANSFER => true,
    CURLOPT_HTTPHEADER     => [
        'Authorization: Bearer YOUR_TOKEN',
    ],
]);
$response = curl_exec($ch);
$httpCode = curl_getinfo($ch, CURLINFO_HTTP_CODE);
curl_close($ch);

$data = json_decode($response, true);
print_r($data);
```
```perl
use LWP::UserAgent;
use JSON;

my $ua  = LWP::UserAgent->new();
my $req = HTTP::Request->new(
    GET => 'YOUR_API_URL/api/v1/admin/agent/YOUR_AGENT_ID/crowdsec/status'
);
$req->header('Authorization' => 'Bearer YOUR_TOKEN');

my $res = $ua->request($req);
if ($res->is_success) {
    my $data = decode_json($res->content);
    print $data->{status}, "\n";
} else {
    die "Request failed: " . $res->status_line;
}
```
```javascript
const response = await fetch(
  `YOUR_API_URL/api/v1/admin/agent/YOUR_AGENT_ID/crowdsec/status`,
  {
    headers: {
      Authorization: "Bearer YOUR_TOKEN",
    },
  }
);
const data = await response.json();
console.log(data);
```

---

## Block IP

Add a CrowdSec decision to block a specific IP address on an agent.

`POST /api/v1/admin/agent/{agent_id}/crowdsec/block` **Admin**

| Field | Type | Description |
|-------|------|-------------|
| `ip_address` | string | IP address to block |
| `decision_type` | string | Decision type, e.g. `ban` |
| `duration` | string | Block duration, e.g. `4h` |

```bash
curl -X POST "YOUR_API_URL/api/v1/admin/agent/YOUR_AGENT_ID/crowdsec/block" \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "ip_address": "203.0.113.50",
    "decision_type": "ban",
    "duration": "4h"
  }'
```
```php
<?php
$ch = curl_init();
curl_setopt_array($ch, [
    CURLOPT_URL            => 'YOUR_API_URL/api/v1/admin/agent/YOUR_AGENT_ID/crowdsec/block',
    CURLOPT_RETURNTRANSFER => true,
    CURLOPT_POST           => true,
    CURLOPT_HTTPHEADER     => [
        'Authorization: Bearer YOUR_TOKEN',
        'Content-Type: application/json',
    ],
    CURLOPT_POSTFIELDS     => json_encode([
        'ip_address'    => '203.0.113.50',
        'decision_type' => 'ban',
        'duration'      => '4h',
    ]),
]);
$response = curl_exec($ch);
$httpCode = curl_getinfo($ch, CURLINFO_HTTP_CODE);
curl_close($ch);

echo "HTTP $httpCode\n";
echo $response . "\n";
```
```perl
use LWP::UserAgent;
use JSON;

my $ua  = LWP::UserAgent->new();
my $req = HTTP::Request->new(
    POST => 'YOUR_API_URL/api/v1/admin/agent/YOUR_AGENT_ID/crowdsec/block'
);
$req->header('Authorization' => 'Bearer YOUR_TOKEN');
$req->header('Content-Type'  => 'application/json');
$req->content(encode_json({
    ip_address    => '203.0.113.50',
    decision_type => 'ban',
    duration      => '4h',
}));

my $res = $ua->request($req);
if ($res->is_success) {
    my $data = decode_json($res->content);
    print "Blocked: $data->{ip_address}\n";
} else {
    die "Request failed: " . $res->status_line;
}
```
```javascript
const response = await fetch(
  `YOUR_API_URL/api/v1/admin/agent/YOUR_AGENT_ID/crowdsec/block`,
  {
    method: "POST",
    headers: {
      Authorization: "Bearer YOUR_TOKEN",
      "Content-Type": "application/json",
    },
    body: JSON.stringify({
      ip_address: "203.0.113.50",
      decision_type: "ban",
      duration: "4h",
    }),
  }
);
const data = await response.json();
console.log(data);
```

---

## Decision History

Query historical CrowdSec decisions with time range and interval grouping.

`GET /api/v1/admin/crowdsec/decisions/history` **Admin**

| Parameter | Type | Description |
|-----------|------|-------------|
| `from` | string | Start time in ISO 8601 format |
| `to` | string | End time in ISO 8601 format |
| `interval` | string | Aggregation interval, e.g. `1h` |
| `agent_id` | string | Filter by agent ID |

```bash
curl -X GET "YOUR_API_URL/api/v1/admin/crowdsec/decisions/history?from=2026-01-01T00:00:00Z&to=2026-01-02T00:00:00Z&interval=1h&agent_id=YOUR_AGENT_ID" \
  -H "Authorization: Bearer YOUR_TOKEN"
```
```php
<?php
$params = http_build_query([
    'from'     => '2026-01-01T00:00:00Z',
    'to'       => '2026-01-02T00:00:00Z',
    'interval' => '1h',
    'agent_id' => 'YOUR_AGENT_ID',
]);

$ch = curl_init();
curl_setopt_array($ch, [
    CURLOPT_URL            => "YOUR_API_URL/api/v1/admin/crowdsec/decisions/history?$params",
    CURLOPT_RETURNTRANSFER => true,
    CURLOPT_HTTPHEADER     => [
        'Authorization: Bearer YOUR_TOKEN',
    ],
]);
$response = curl_exec($ch);
curl_close($ch);

$data = json_decode($response, true);
foreach ($data['decisions'] as $decision) {
    echo $decision['ip'] . ' - ' . $decision['type'] . "\n";
}
```
```perl
use LWP::UserAgent;
use JSON;
use URI;

my $uri = URI->new('YOUR_API_URL/api/v1/admin/crowdsec/decisions/history');
$uri->query_form(
    from     => '2026-01-01T00:00:00Z',
    to       => '2026-01-02T00:00:00Z',
    interval => '1h',
    agent_id => 'YOUR_AGENT_ID',
);

my $ua  = LWP::UserAgent->new();
my $req = HTTP::Request->new(GET => $uri->as_string);
$req->header('Authorization' => 'Bearer YOUR_TOKEN');

my $res = $ua->request($req);
if ($res->is_success) {
    my $data = decode_json($res->content);
    for my $d (@{$data->{decisions}}) {
        print "$d->{ip} - $d->{type}\n";
    }
} else {
    die "Request failed: " . $res->status_line;
}
```
```javascript
const params = new URLSearchParams({
  from: "2026-01-01T00:00:00Z",
  to: "2026-01-02T00:00:00Z",
  interval: "1h",
  agent_id: "YOUR_AGENT_ID",
});

const response = await fetch(
  `YOUR_API_URL/api/v1/admin/crowdsec/decisions/history?${params}`,
  {
    headers: {
      Authorization: "Bearer YOUR_TOKEN",
    },
  }
);
const data = await response.json();
data.decisions.forEach((d) => console.log(d.ip, d.type));
```

---

## Suricata Status

Retrieve the Suricata IDS engine status for an agent.

`GET /api/v1/admin/suricata/status` **Admin**

| Parameter | Type | Description |
|-----------|------|-------------|
| `agent_id` | string | Target agent ID |

```bash
curl -X GET "YOUR_API_URL/api/v1/admin/suricata/status?agent_id=YOUR_AGENT_ID" \
  -H "Authorization: Bearer YOUR_TOKEN"
```
```php
<?php
$ch = curl_init();
curl_setopt_array($ch, [
    CURLOPT_URL            => 'YOUR_API_URL/api/v1/admin/suricata/status?agent_id=YOUR_AGENT_ID',
    CURLOPT_RETURNTRANSFER => true,
    CURLOPT_HTTPHEADER     => [
        'Authorization: Bearer YOUR_TOKEN',
    ],
]);
$response = curl_exec($ch);
curl_close($ch);

$data = json_decode($response, true);
echo "Suricata running: " . ($data['running'] ? 'yes' : 'no') . "\n";
```
```perl
use LWP::UserAgent;
use JSON;

my $ua  = LWP::UserAgent->new();
my $req = HTTP::Request->new(
    GET => 'YOUR_API_URL/api/v1/admin/suricata/status?agent_id=YOUR_AGENT_ID'
);
$req->header('Authorization' => 'Bearer YOUR_TOKEN');

my $res = $ua->request($req);
if ($res->is_success) {
    my $data = decode_json($res->content);
    print "Running: ", $data->{running} ? "yes" : "no", "\n";
} else {
    die "Request failed: " . $res->status_line;
}
```
```javascript
const response = await fetch(
  `YOUR_API_URL/api/v1/admin/suricata/status?agent_id=YOUR_AGENT_ID`,
  {
    headers: {
      Authorization: "Bearer YOUR_TOKEN",
    },
  }
);
const data = await response.json();
console.log("Suricata running:", data.running);
```

---

## List Posture Policies

Retrieve all device posture policies.

`GET /api/v1/posture/policies` **Admin**

```bash
curl -X GET "YOUR_API_URL/api/v1/posture/policies" \
  -H "Authorization: Bearer YOUR_TOKEN"
```
```php
<?php
$ch = curl_init();
curl_setopt_array($ch, [
    CURLOPT_URL            => 'YOUR_API_URL/api/v1/posture/policies',
    CURLOPT_RETURNTRANSFER => true,
    CURLOPT_HTTPHEADER     => [
        'Authorization: Bearer YOUR_TOKEN',
    ],
]);
$response = curl_exec($ch);
curl_close($ch);

$policies = json_decode($response, true);
foreach ($policies as $policy) {
    echo $policy['name'] . ' (' . $policy['action'] . ")\n";
}
```
```perl
use LWP::UserAgent;
use JSON;

my $ua  = LWP::UserAgent->new();
my $req = HTTP::Request->new(
    GET => 'YOUR_API_URL/api/v1/posture/policies'
);
$req->header('Authorization' => 'Bearer YOUR_TOKEN');

my $res = $ua->request($req);
if ($res->is_success) {
    my $policies = decode_json($res->content);
    for my $p (@$policies) {
        print "$p->{name} ($p->{action})\n";
    }
} else {
    die "Request failed: " . $res->status_line;
}
```
```javascript
const response = await fetch(`YOUR_API_URL/api/v1/posture/policies`, {
  headers: {
    Authorization: "Bearer YOUR_TOKEN",
  },
});
const policies = await response.json();
policies.forEach((p) => console.log(p.name, p.action));
```

---

## Create Posture Policy

Create a new device posture policy with an enforcement action.

`POST /api/v1/posture/policies` **Admin**

| Field | Type | Description |
|-------|------|-------------|
| `name` | string | Policy name |
| `description` | string | Policy description |
| `action` | string | Enforcement action: `warn`, `block`, or `quarantine` |
| `enabled` | boolean | Whether the policy is active |
| `priority` | integer | Evaluation priority (lower = higher priority) |

```bash
curl -X POST "YOUR_API_URL/api/v1/posture/policies" \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Require Firewall",
    "description": "Ensure host firewall is enabled on all endpoints",
    "action": "block",
    "enabled": true,
    "priority": 50
  }'
```
```php
<?php
$ch = curl_init();
curl_setopt_array($ch, [
    CURLOPT_URL            => 'YOUR_API_URL/api/v1/posture/policies',
    CURLOPT_RETURNTRANSFER => true,
    CURLOPT_POST           => true,
    CURLOPT_HTTPHEADER     => [
        'Authorization: Bearer YOUR_TOKEN',
        'Content-Type: application/json',
    ],
    CURLOPT_POSTFIELDS     => json_encode([
        'name'        => 'Require Firewall',
        'description' => 'Ensure host firewall is enabled on all endpoints',
        'action'      => 'block',
        'enabled'     => true,
        'priority'    => 50,
    ]),
]);
$response = curl_exec($ch);
$httpCode = curl_getinfo($ch, CURLINFO_HTTP_CODE);
curl_close($ch);

echo "HTTP $httpCode\n";
$policy = json_decode($response, true);
echo "Created policy: " . $policy['id'] . "\n";
```
```perl
use LWP::UserAgent;
use JSON;

my $ua  = LWP::UserAgent->new();
my $req = HTTP::Request->new(
    POST => 'YOUR_API_URL/api/v1/posture/policies'
);
$req->header('Authorization' => 'Bearer YOUR_TOKEN');
$req->header('Content-Type'  => 'application/json');
$req->content(encode_json({
    name        => 'Require Firewall',
    description => 'Ensure host firewall is enabled on all endpoints',
    action      => 'block',
    enabled     => JSON::true,
    priority    => 50,
}));

my $res = $ua->request($req);
if ($res->is_success) {
    my $policy = decode_json($res->content);
    print "Created policy: $policy->{id}\n";
} else {
    die "Request failed: " . $res->status_line;
}
```
```javascript
const response = await fetch(`YOUR_API_URL/api/v1/posture/policies`, {
  method: "POST",
  headers: {
    Authorization: "Bearer YOUR_TOKEN",
    "Content-Type": "application/json",
  },
  body: JSON.stringify({
    name: "Require Firewall",
    description: "Ensure host firewall is enabled on all endpoints",
    action: "block",
    enabled: true,
    priority: 50,
  }),
});
const policy = await response.json();
console.log("Created policy:", policy.id);
```

---

## Add Policy Rule

Add a compliance check rule to an existing posture policy.

`POST /api/v1/posture/policies/{id}/rules` **Admin**

| Field | Type | Description |
|-------|------|-------------|
| `check_type` | string | Identifier of the probe to evaluate. See the table below for accepted values. |
| `operator` | string | Comparison operator: `equals`, `not_equals`, `gte`, `lte`, `contains`, `regex` |
| `expected_value` | string | Value the probe result is compared against |

### Supported `check_type` values

The Postgres `posture_policy_rules.check_type` constraint accepts the
following identifiers. Sending any other value returns a 400 with a
constraint-violation error.

**Baseline checks**

`firewall_enabled`, `disk_encryption`, `antivirus_active`,
`crowdsec_enabled`, `ssh_bouncer_active`, `suricata_enabled`,
`wireguard_installed`, `openvpn_installed`, `strongswan_installed`,
`auto_updates_enabled`, `os_version`, `os_name`, `kernel_version`,
`client_version`.

**Patch compliance & hardening (extended catalogue)**

`security_updates_pending` (int), `reboot_required` (bool),
`mac_mode` (str: `enforcing` / `complain` / `disabled` /
`not_installed`), `auditd_enabled` (bool), `time_synced` (bool),
`disk_free_percent_root` (int), `ip_forwarding_enabled` (bool),
`days_since_last_update` (int), `ssh_root_login_disabled` (bool),
`crowdsec_decision_count` (int).

The extended probes use a tri-state result: an authoritative `true`
or `false` value, or "could not determine". The latter is reported
as a skipped rule instead of a violation, so policies don't false-fire
on systems where a probe can't run (e.g. `getenforce` not installed,
unsupported distro, or a tool that hasn't been deployed yet). For full
semantics of every check see the [Device Posture & Flows](compliance.md)
guide.

**`antivirus_active` semantics**

The antivirus probe matches signature-based AV / EDR daemons only —
ClamAV plus the standard enterprise list (Microsoft Defender for
Endpoint, CrowdStrike Falcon, Sophos, ESET, Kaspersky, Bitdefender,
Trend Micro Deep Security, SentinelOne). Behavioural IDS/IPS tools
(CrowdSec, Suricata) deliberately fall outside the probe — they have
their own dedicated `crowdsec_enabled` and `suricata_enabled` checks.

```bash
curl -X POST "YOUR_API_URL/api/v1/posture/policies/1/rules" \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "check_type": "firewall_enabled",
    "operator": "equals",
    "expected_value": "true"
  }'
```
```php
<?php
$policyId = 1;

$ch = curl_init();
curl_setopt_array($ch, [
    CURLOPT_URL            => "YOUR_API_URL/api/v1/posture/policies/$policyId/rules",
    CURLOPT_RETURNTRANSFER => true,
    CURLOPT_POST           => true,
    CURLOPT_HTTPHEADER     => [
        'Authorization: Bearer YOUR_TOKEN',
        'Content-Type: application/json',
    ],
    CURLOPT_POSTFIELDS     => json_encode([
        'check_type'     => 'firewall_enabled',
        'operator'       => 'equals',
        'expected_value' => 'true',
    ]),
]);
$response = curl_exec($ch);
$httpCode = curl_getinfo($ch, CURLINFO_HTTP_CODE);
curl_close($ch);

echo "HTTP $httpCode\n";
echo $response . "\n";
```
```perl
use LWP::UserAgent;
use JSON;

my $policy_id = 1;
my $ua  = LWP::UserAgent->new();
my $req = HTTP::Request->new(
    POST => "YOUR_API_URL/api/v1/posture/policies/$policy_id/rules"
);
$req->header('Authorization' => 'Bearer YOUR_TOKEN');
$req->header('Content-Type'  => 'application/json');
$req->content(encode_json({
    check_type     => 'firewall_enabled',
    operator       => 'equals',
    expected_value => 'true',
}));

my $res = $ua->request($req);
if ($res->is_success) {
    my $rule = decode_json($res->content);
    print "Added rule: $rule->{id}\n";
} else {
    die "Request failed: " . $res->status_line;
}
```
```javascript
const policyId = 1;

const response = await fetch(
  `YOUR_API_URL/api/v1/posture/policies/${policyId}/rules`,
  {
    method: "POST",
    headers: {
      Authorization: "Bearer YOUR_TOKEN",
      "Content-Type": "application/json",
    },
    body: JSON.stringify({
      check_type: "firewall_enabled",
      operator: "equals",
      expected_value: "true",
    }),
  }
);
const rule = await response.json();
console.log("Added rule:", rule.id);
```

---

## List Traffic Flows

Query network traffic flows with filtering by agent, protocol, and time range.

`GET /api/v1/traffic-flows` **Admin**

| Parameter | Type | Description |
|-----------|------|-------------|
| `agent_id` | string | Filter by agent ID |
| `protocol` | string | Filter by protocol, e.g. `tcp`, `udp` |
| `time_range` | string | Time window, e.g. `1h`, `24h`, `7d` |

```bash
curl -X GET "YOUR_API_URL/api/v1/traffic-flows?agent_id=YOUR_AGENT_ID&protocol=tcp&time_range=1h" \
  -H "Authorization: Bearer YOUR_TOKEN"
```
```php
<?php
$params = http_build_query([
    'agent_id'   => 'YOUR_AGENT_ID',
    'protocol'   => 'tcp',
    'time_range' => '1h',
]);

$ch = curl_init();
curl_setopt_array($ch, [
    CURLOPT_URL            => "YOUR_API_URL/api/v1/traffic-flows?$params",
    CURLOPT_RETURNTRANSFER => true,
    CURLOPT_HTTPHEADER     => [
        'Authorization: Bearer YOUR_TOKEN',
    ],
]);
$response = curl_exec($ch);
curl_close($ch);

$flows = json_decode($response, true);
foreach ($flows['data'] as $flow) {
    echo $flow['src_ip'] . ' -> ' . $flow['dst_ip'] . ':' . $flow['dst_port'] . "\n";
}
```
```perl
use LWP::UserAgent;
use JSON;
use URI;

my $uri = URI->new('YOUR_API_URL/api/v1/traffic-flows');
$uri->query_form(
    agent_id   => 'YOUR_AGENT_ID',
    protocol   => 'tcp',
    time_range => '1h',
);

my $ua  = LWP::UserAgent->new();
my $req = HTTP::Request->new(GET => $uri->as_string);
$req->header('Authorization' => 'Bearer YOUR_TOKEN');

my $res = $ua->request($req);
if ($res->is_success) {
    my $flows = decode_json($res->content);
    for my $f (@{$flows->{data}}) {
        print "$f->{src_ip} -> $f->{dst_ip}:$f->{dst_port}\n";
    }
} else {
    die "Request failed: " . $res->status_line;
}
```
```javascript
const params = new URLSearchParams({
  agent_id: "YOUR_AGENT_ID",
  protocol: "tcp",
  time_range: "1h",
});

const response = await fetch(
  `YOUR_API_URL/api/v1/traffic-flows?${params}`,
  {
    headers: {
      Authorization: "Bearer YOUR_TOKEN",
    },
  }
);
const flows = await response.json();
flows.data.forEach((f) =>
  console.log(`${f.src_ip} -> ${f.dst_ip}:${f.dst_port}`)
);
```

---

## Audit Log API

Query, filter, and export security audit events. All endpoints require admin authentication.

### List Audit Events

Retrieve paginated audit log entries with optional filters.

`GET /api/v1/audit/log` **Admin**

| Parameter | Type | Description |
|-----------|------|-------------|
| `search` | string | Free-text search across usernames, IPs, and descriptions |
| `event_type` | string | Filter by event type: `login`, `logout`, `failed_login`, `user_updated` |
| `success` | boolean | Filter by outcome: `true` for successful, `false` for failed |
| `start` | string | Start time in ISO 8601 format |
| `end` | string | End time in ISO 8601 format |
| `sort_by` | string | Column to sort by: `created_at`, `event_type`, `username` (default: `created_at`) |
| `sort_order` | string | Sort direction: `asc` or `desc` (default: `desc`) |
| `limit` | integer | Results per page (default: 20, max: 100) |
| `offset` | integer | Number of results to skip for pagination |

```bash
curl -X GET "YOUR_API_URL/api/v1/audit/log?event_type=failed_login&success=false&start=2026-03-01T00:00:00Z&limit=20&offset=0" \
  -H "Authorization: Bearer YOUR_TOKEN"
```

**Response:**

```json
{
  "data": [
    {
      "id": 142,
      "event_type": "failed_login",
      "username": "admin@example.com",
      "ip_address": "203.0.113.50",
      "success": false,
      "error": "invalid credentials",
      "created_at": "2026-03-24T10:15:30Z"
    }
  ],
  "total": 87,
  "limit": 20,
  "offset": 0
}
```

### Audit Statistics

Retrieve aggregated statistics for audit events. Accepts the same filter parameters as the list endpoint, plus an `hours` parameter for the time window.

`GET /api/v1/audit/stats` **Admin**

| Parameter | Type | Description |
|-----------|------|-------------|
| `search` | string | Free-text search filter |
| `event_type` | string | Filter by event type |
| `success` | boolean | Filter by outcome |
| `start` | string | Start time in ISO 8601 format |
| `end` | string | End time in ISO 8601 format |
| `hours` | integer | Alternative to start/end: look back N hours from now |

```bash
curl -X GET "YOUR_API_URL/api/v1/audit/stats?hours=24" \
  -H "Authorization: Bearer YOUR_TOKEN"
```

**Response:**

```json
{
  "total_events": 1243,
  "successful": 1156,
  "failed": 87,
  "event_types": 4
}
```

### Export Audit Log as CSV

Download the filtered audit log as a CSV file. Accepts all the same filter parameters as the list endpoint. Returns a `text/csv` response with a `Content-Disposition` header.

`GET /api/v1/audit/export` **Admin**

```bash
curl -X GET "YOUR_API_URL/api/v1/audit/export?event_type=login&start=2026-03-01T00:00:00Z&end=2026-03-24T23:59:59Z" \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -o audit-log-export.csv
```

The CSV contains the following columns: `id`, `event_type`, `username`, `ip_address`, `success`, `error`, `created_at`.

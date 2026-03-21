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
| `check_type` | string | Type of check, e.g. `firewall_enabled`, `os_version`, `disk_encrypted` |
| `operator` | string | Comparison operator, e.g. `equals`, `greater_than`, `contains` |
| `expected_value` | string | Expected value for the check |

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

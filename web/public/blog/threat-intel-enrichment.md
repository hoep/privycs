# Threat Intelligence Enrichment: Three Services, One Click, Zero Guesswork

Your firewall blocks an IP. Your IDS flags a signature. CrowdSec bans a scanner. But what do you actually know about the attacker?

Without threat intelligence, the answer is almost nothing. You have an IP address and a reason for the block. You do not know if this IP has been reported by thousands of other organizations, whether it belongs to a known botnet, or if it is a legitimate service that got misconfigured. You are making security decisions in the dark.

Privycs integrates three external threat intelligence services -- AbuseIPDB, GreyNoise, and OTX AlienVault -- directly into the security dashboard. Every banned IP, every Suricata alert, every CrowdSec decision gets enriched with context from multiple independent sources. One click to configure, automatic lookups, and a unified risk score that tells you whether to worry or move on.

---

## The Problem With IP Addresses Alone

An IP address tells you where traffic came from. It does not tell you why.

Consider a Suricata alert: "ET CINS Active Threat Intelligence Poor Reputation IP." That sounds serious. But is it? Maybe the IP is a known research scanner from a university. Maybe it is a Tor exit node. Maybe it is an actively exploited server in a botnet that has been attacking infrastructure worldwide for weeks.

The appropriate response differs wildly depending on the context. Blocking a university scanner is fine. Blocking a Tor exit node requires a policy decision. But an IP that has been reported by 500 organizations in the last month with a 99% abuse confidence score? That deserves immediate permanent blocking and possibly network-wide alerting.

This context is what threat intelligence provides. And without it, every alert looks the same.

---

## Three Services, Three Perspectives

Privycs queries three independent threat intelligence services in parallel. Each brings a different lens to the same IP address.

### AbuseIPDB: The Crowd Reporter

AbuseIPDB is the world's largest IP abuse reporting database. When system administrators encounter malicious traffic, they report the source IP along with the attack category. Over time, this builds a comprehensive picture of which IPs are causing problems across the internet.

**What you get from AbuseIPDB:**

- **Abuse Confidence Score** (0-100) -- how likely this IP is malicious based on report volume and recency
- **Total reports** and number of distinct reporters
- **ISP and domain** -- who owns this IP range
- **Country of origin**
- **Last reported timestamp** -- how recently this IP was seen attacking

An IP with 200 reports from 80 different organizations and a 95% confidence score is not a false positive. That is an active threat.

### GreyNoise: The Internet Noise Filter

GreyNoise takes a unique approach. Instead of collecting abuse reports, it runs a global network of sensors that observe what IPs are doing across the internet. It classifies every IP it observes into three categories:

- **Benign** -- known scanners from security companies, search engines, research institutions
- **Malicious** -- IPs actively exploiting vulnerabilities or conducting attacks
- **Unknown** -- scanning activity that does not match known benign or malicious patterns

**Why GreyNoise matters:**

Most IPs that trigger your IDS are not targeted attacks. They are automated scanners that hit every IP on the internet indiscriminately. GreyNoise tells you whether the IP targeting your server is also targeting millions of other servers -- or whether this is something specifically aimed at you.

The "noise" flag is particularly valuable. If an IP is classified as internet noise, the alert priority drops significantly. If it is not noise, someone is specifically interested in your infrastructure.

### OTX AlienVault: The Threat Feed Aggregator

OTX (Open Threat Exchange) aggregates threat data from a community of security researchers worldwide. It organizes threats into "pulses" -- curated collections of indicators of compromise (IOCs) related to specific campaigns, malware families, or threat actors.

**What you get from OTX:**

- **Reputation score** based on community intelligence
- **Pulse count** -- how many threat research reports mention this IP
- **Associated malware families** -- if this IP is linked to known malware
- **Threat categories** -- what type of attacks this IP is associated with
- **Industry targeting** -- which sectors this threat actor focuses on

An IP that appears in 15 OTX pulses linked to the Emotet banking trojan tells a very different story than an IP with zero pulse associations.

---

## Weighted Risk Scoring

Three services produce three different assessments. Privycs combines them into a single risk score using weighted averaging:

| Service | Weight | Why |
|---------|--------|-----|
| AbuseIPDB | 40% | Largest dataset, most reliable for abuse detection |
| GreyNoise | 30% | Best for distinguishing targeted vs opportunistic attacks |
| OTX AlienVault | 30% | Best for campaign and malware family attribution |

The combined score maps to four risk levels:

| Score | Level | Recommended Action |
|-------|-------|-------------------|
| 80-100 | Critical | Permanent ban, investigate exposure |
| 60-79 | High | Extended ban, review affected systems |
| 30-59 | Medium | Temporary ban, monitor for escalation |
| 0-29 | Low | Log and monitor, likely benign |

This scoring eliminates the guesswork. You no longer need to manually research every banned IP to decide whether the ban is justified. The risk level tells you instantly.

---

## How It Works in Practice

### Setup: Two Minutes, Three API Keys

Navigate to **Settings** > **Threat Intelligence** in the Privycs dashboard. For each service:

1. Enter your API key (free tiers available for all three services)
2. Toggle the service to enabled
3. Click **Test Connection** to verify

That is it. No agents to install, no log parsers to configure, no integration code to write.

**Free tier limits:**

- AbuseIPDB: 1,000 lookups per day
- GreyNoise Community: 50 lookups per day
- OTX AlienVault: Unlimited lookups

For most deployments, the free tiers are sufficient. The caching system (configurable TTL, default 24 hours) ensures you rarely hit rate limits even with hundreds of active ban decisions.

### Automatic Enrichment

Once configured, threat intelligence enrichment happens automatically. Every IP that appears in the Security Center -- whether from a CrowdSec ban, a Suricata alert, or a manual lookup -- gets enriched in the background.

The enrichment is visible everywhere:

- **Ban decisions table**: Each row shows a risk badge (critical, high, medium, low) next to the IP address
- **Alert timeline**: Suricata alerts display the threat intel summary alongside the signature match
- **IP click-through**: Click any IP address to see the full threat intel breakdown from all three services

### Intelligent Caching

Looking up the same IP across three external APIs on every page load would be slow and wasteful. Privycs caches results at two levels:

- **Server-side cache** (PostgreSQL): Configurable TTL (1-168 hours, default 24). Survives gateway restarts.
- **Client-side cache** (browser memory): 5-minute TTL for instant UI responsiveness.

When you open the Security Center with 200 banned IPs, the first load fetches threat intel in batches of 30. Subsequent views serve from cache instantly.

The cache is fully manageable: view the current entry count, adjust the TTL, or clear it entirely from the settings page.

---

## Integration With CrowdSec and Suricata

Threat intelligence does not just display information. It feeds back into the security pipeline.

### Suricata Auto-Ban Enrichment

When Suricata detects a high-severity alert and the auto-ban service creates a CrowdSec decision, the banned IP is immediately queried against all configured threat intel services. The resulting risk score is attached to the decision, giving you instant context about whether this auto-ban caught a genuine threat or a false positive.

### Unified Threat Taxonomy

Privycs maps blocklist entries and threat intel results to a unified taxonomy:

| Source | Blocklist | Category |
|--------|-----------|----------|
| Spamhaus DROP | Hijacked IP ranges | POLICY-001 |
| Feodo Tracker | C2 servers | C2-001 |
| Abuse.ch URLhaus | Malware distribution | C2-002 |
| DShield | Top attackers | POLICY-001 |
| Blocklist.de | SSH brute force | ACCESS-001 |

This normalization means that regardless of which detection engine triggered the alert, the threat categorization is consistent and comparable.

### Batch Lookups for Existing Bans

Already running CrowdSec with hundreds of active bans? The Security Center automatically preloads threat intel for all visible ban entries. No manual IP-by-IP lookups needed.

---

## What the Dashboard Shows

### The Threat Intel Popover

Click any IP address in the Security Center, and a detailed popover appears showing:

**Summary Section:**
- Combined risk score with color-coded badge
- Risk level label (Critical / High / Medium / Low)
- Human-readable threat summary

**Per-Service Breakdown:**

- **AbuseIPDB**: Confidence score bar, total reports, distinct reporters, country, ISP
- **GreyNoise**: Classification badge (benign/malicious/unknown), noise flag, RIOT flag (known benign service)
- **OTX AlienVault**: Pulse count, reputation score, associated malware families

**Cache Status:**
- When the data was last fetched
- Which services were queried
- Whether the result is fresh or cached

### The Threat Intel Summary Widget

On the Security Center overview, a compact widget shows:
- Which services are configured and active
- Current cache size
- Rate limit status per service
- Quick link to settings

---

## Privacy Considerations

Threat intelligence lookups send the queried IP address to external services. For most use cases -- looking up the reputation of IPs that attacked your infrastructure -- this is perfectly fine. These are public IPs of attackers, not your users.

However, Privycs explicitly rejects lookups for private IP addresses (10.x, 192.168.x, 172.16-31.x, 127.0.0.1, ::1). Your internal network addresses are never sent to external services.

All API keys are stored in the gateway database. External API calls use HTTPS with a 10-second timeout. Rate limits are enforced locally to prevent accidental API key exhaustion.

---

## Getting Started

1. **Get free API keys** from [AbuseIPDB](https://www.abuseipdb.com/account/api), [GreyNoise](https://viz.greynoise.io/account/api-key), and [OTX AlienVault](https://otx.alienvault.com/api)
2. **Navigate** to Settings > Threat Intelligence in your Privycs dashboard
3. **Enter keys**, enable services, click Test Connection
4. **Open the Security Center** -- threat intel badges appear automatically on all ban decisions and alerts

No agents, no plugins, no additional infrastructure. Three API keys and your security data has context.

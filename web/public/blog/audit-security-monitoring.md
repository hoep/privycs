# Every Action Logged: Building a Security Audit Trail Into Your VPN Platform

You check your dashboard. All tunnels are up. No alerts. Traffic flowing normally. But someone changed a user's permissions three hours ago, and you have no idea who did it or from where.

Monitoring tells you what is happening right now. An audit log tells you what happened, who did it, and whether it should have happened at all. Most self-hosted VPN tools give you the first. Almost none give you the second.

---

## Why Audit Logging Matters for VPN Platforms

A VPN platform is, by definition, a security boundary. It controls who can access which networks, from which devices, with which credentials. Every change to that boundary is security-relevant.

When a user logs in, that is a security event. When a login fails, that is a security event. When an admin changes another user's role, that is a security event. When someone updates an OAuth provider configuration, that is a security event.

Without an audit trail, you are running a security-critical system with no memory of what happened to it. You can see current state but not how you got there.

This matters for three reasons:

**Incident investigation.** When something goes wrong, the first question is always "what changed?" If a user reports they can no longer connect, you need to know whether their account was modified, whether they failed authentication, whether a policy change affected them. Without logs, you are guessing.

**Compliance.** GDPR Article 30 requires a record of processing activities. SOC 2 CC6.1 requires logical access security events. ISO 27001 A.12.4 requires event logging. If you are running a VPN for an organization, auditors will ask for these records. "We do not log that" is not an acceptable answer.

**Deterrence.** When people know their actions are logged, they are more careful about what they do. This applies to administrators as much as regular users.

---

## What Privycs Logs

The audit log records every authentication and authorization event that passes through the gateway:

- **login** -- successful authentication, including the source IP and username
- **logout** -- explicit session termination
- **failed_login** -- rejected authentication attempts with the reason (invalid credentials, disabled account, MFA failure)
- **user_updated** -- changes to user profiles, roles, or permissions

Each event captures the actor (who did it), the source IP (from where), the timestamp (when), the outcome (success or failure), and the error message if it failed.

System-generated events -- automatic session cleanup, scheduled jobs, internal service calls -- are recorded with the actor set to `system` and the IP address shown as `system` instead of `127.0.0.1`. This is a deliberate design choice. When you are scanning the log for suspicious external access, you do not want internal loopback traffic cluttering the results.

---

## Monitoring vs. Auditing

Privycs already has real-time monitoring: CPU graphs, bandwidth charts, tunnel status, peer handshake times. That is operational visibility. You use it to answer "is everything working right now?"

The audit log answers a different question: "what security-relevant actions have been taken on this system?"

Monitoring is ephemeral. Metrics are aggregated, downsampled, eventually aged out. A CPU spike from last Tuesday is interesting for capacity planning but irrelevant for a security investigation.

Audit events are permanent records. A failed login attempt from an unexpected IP address six months ago might be the first indicator of a campaign that only succeeded yesterday. You keep audit logs for as long as your retention policy requires -- which, for compliance purposes, is often measured in years.

---

## Integration With the Security Stack

The audit log does not exist in isolation. Privycs already runs CrowdSec for crowd-sourced threat intelligence and Suricata for signature-based intrusion detection. The audit log complements both:

**CrowdSec** tells you when a known malicious IP attempts to connect. The audit log tells you whether that IP ever successfully authenticated before it was flagged.

**Suricata** detects network-level attack patterns. The audit log captures application-level actions that network inspection cannot see -- like a legitimate user escalating another user's privileges.

Together, they cover three layers: network threats (Suricata), reputation-based blocking (CrowdSec), and application-level accountability (audit log).

---

## Filtering and Finding What Matters

A log that records everything but makes it hard to find anything is not useful. The audit log interface provides four filter dimensions that combine:

**Free-text search.** Type a username, an IP address, or a keyword. The search runs across all event fields.

**Event type.** Narrow to a specific category: show me only failed logins, or only user modifications.

**Status.** Show only successes, only failures, or both.

**Time range.** Quick pills for common ranges (1 hour, 6 hours, 24 hours, 7 days, 30 days, all time). No date picker gymnastics for the common cases.

The summary cards at the top update with every filter change. If you filter to "failed_login" events in the last 24 hours, the cards show you total failed attempts, unique event types, and the success/failure breakdown for that specific slice.

---

## Export for External Analysis

Click Export CSV and the current filtered view downloads as a comma-separated file. The export respects all active filters, so you can narrow down to exactly the events you need before downloading.

The CSV format is intentionally simple: id, event type, username, IP address, success flag, error message, timestamp. No nested JSON, no proprietary format. It imports directly into any SIEM platform, spreadsheet, or log aggregation system.

If you are feeding audit data into Splunk, Elastic, or Graylog, the REST API provides the same data programmatically. The `/api/v1/audit/log` endpoint supports all the same filters as the UI, plus pagination for bulk retrieval.

---

## What Else Is New

This release also includes several other additions worth mentioning:

**MTU Discovery tool.** Available at `/tools/mtu-discovery`, this tool tests the actual path MTU for every peer on every interface using ICMP probes with the Don't Fragment bit set. It finds fragmentation problems before your users do and can fix misconfigured MTU values with one click.

**Encryption settings.** The new encryption management page at `/settings/encryption` shows the current master key status, lets you generate a cryptographically secure 32-byte key, and handles full re-encryption of all database fields when you rotate the key. The key is persisted to `/etc/privycs/secrets.env` and used for AES-256-GCM field-level encryption.

**Tools page redesign.** The tools section has been reorganized with a cleaner layout, better categorization, and direct access to network diagnostic utilities alongside the new MTU Discovery and Subnet Calculator tools.

---

## The Point

A VPN platform without an audit trail is a security tool that cannot account for its own security. You trust it to protect network access, but you have no record of who accessed the platform itself or what they changed.

Privycs logs every authentication event, every permission change, every failed attempt. The data is searchable, filterable, exportable, and available through an API. It integrates with the existing CrowdSec and Suricata stack to provide security visibility from the network layer up to the application layer.

Because when an auditor asks "who had access to this system on March 15th, and what did they do?" -- the answer should be a CSV export, not a shrug.

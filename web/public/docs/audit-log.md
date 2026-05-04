# Audit Log

[Back to Index](README.md) | [Security Center](security-center.md) | [Settings](settings.md)

---

## Overview

The Audit Log provides a centralized security audit trail for the entire Privycs platform. Every authentication event, user modification, and system action is recorded with full context: who did it, when, from where, and whether it succeeded.

Access the audit log at **/audit-log** in the sidebar.

---

## Stat Cards

The top of the page shows four summary cards covering the selected time range:

| Card | What it shows |
|------|--------------|
| **Total Events** | Total number of audit events recorded |
| **Successful** | Count of events with a success status |
| **Failed** | Count of events with a failure status (failed logins, rejected operations) |
| **Event Types** | Number of distinct event types recorded in the selected period |

These cards update dynamically when you change the time range or apply filters.

---

## Filtering

The audit log supports multiple filter dimensions that can be combined:

### Search Bar

Free-text search across usernames, IP addresses, and event descriptions. Type and press enter or wait for the debounced search to execute.

### Event Type Dropdown

Filter by a specific event type. Options include:

- `login` -- successful authentication
- `logout` -- user session ended
- `failed_login` -- authentication attempt that was rejected
- `user_updated` -- user profile or permission change

The dropdown shows all event types that exist in the current dataset.

### Status Dropdown

Filter by outcome:

- **All** -- no status filter
- **Success** -- only successful events
- **Failed** -- only failed events

### Time Range Pills

Quick time range selectors displayed as clickable pills:

| Pill | Range |
|------|-------|
| **1H** | Last 1 hour |
| **6H** | Last 6 hours |
| **24H** | Last 24 hours |
| **7D** | Last 7 days |
| **30D** | Last 30 days |
| **ALL** | All recorded events |

Selecting a time range updates the stat cards, table, and any active filters simultaneously.

---

## Event Table

The main table displays audit events with sortable columns:

| Column | Description |
|--------|-------------|
| **Time** | Timestamp of the event, displayed in the gateway's configured timezone |
| **User** | Username or email of the actor. System-generated events show `system` |
| **Event** | Event type identifier (e.g., `login`, `failed_login`, `user_updated`) |
| **IP Address** | Source IP of the request. Internal system events display `system` instead of `127.0.0.1` |
| **Status** | Success (green badge) or Failed (red badge) |
| **Error** | Error message for failed events. Empty for successful events |

Click any column header to sort ascending or descending. The default sort is by time, newest first.

### System Events

Events triggered by internal processes (scheduled jobs, automatic cleanup, service-to-service calls) are labeled with `system` in both the User and IP Address columns. This distinguishes automated actions from human-initiated operations.

### User Column Truncation

The User cell is hard-capped at a fixed width so the table never
grows past its column header when an event row carries an
unusually long identifier. The visible text is abbreviated; the
full original identifier is preserved as a hover tooltip on the
cell.

- **Email identifiers** get a smart `localpart…@domain` abbreviation.
  The domain is preserved intact and only the local part is
  shortened, so you can still tell what tenant or organisation the
  user belongs to at a glance.
- **Non-email identifiers** (UUIDs, system-generated user IDs, free-
  text usernames) get a hard length cap with a trailing ellipsis.
- **`system` and short identifiers** (≤ 24 characters) are shown
  unchanged.

Hover any User cell to see the original value. The export CSV
always carries the full untruncated identifier — truncation is a
display concern only.

---

## Export

Click the **Export CSV** button to download the current filtered view as a CSV file. The export respects all active filters (search term, event type, status, time range), so you can narrow down to the exact events you need before exporting.

The CSV includes all table columns and is suitable for import into external SIEM platforms, spreadsheet analysis, or compliance archives.

---

## Pagination

The table displays 20 events per page. Navigation controls at the bottom of the table allow moving between pages. The total event count and current page position are shown alongside the controls.

---

## Compliance Notes

The audit log supports compliance requirements for:

- **GDPR Article 30**: Record of processing activities, including who accessed what and when
- **SOC 2 CC6.1**: Logical access security events with timestamps and actor identification
- **ISO 27001 A.12.4**: Event logging with sufficient detail for forensic investigation

All audit events are stored in the gateway database and are subject to the configured data retention policies.

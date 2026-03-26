# Disk Cleanup, API Keys, and the Small Things That Keep a Platform Running

A VPN platform that works perfectly on day one can fail silently over weeks. Suricata writes 3 GB of stats per day. PostgreSQL accumulates WAL logs. Each frontend deployment leaves a 500 MB backup. Nobody notices until the disk hits 95% and the database refuses to write.

This release adds two features that address different aspects of the same problem: keeping the system healthy without constant manual attention.

---

## Disk Cleanup: Automated Log Rotation

Under **Settings > Disk Cleanup**, you now configure retention policies for every log-producing service on the gateway:

| Service | What it generates | Default retention |
|---------|-------------------|-------------------|
| Suricata IDS | eve.json (alerts), fast.log (summary), stats.log (performance) | 3 days, 500 MB stats cap |
| OpenVPN | Connection logs per tunnel | 7 days |
| PostgreSQL | Query and error logs | 7 days |
| Web deployments | /var/www/*.backup.* from each frontend deploy | Keep 3 newest |

The cleanup runs automatically after the daily backup -- no separate scheduler needed. It reuses the existing backup scheduler loop, which already runs every 60 seconds and checks the schedule. After the backup completes, the disk cleanup follows.

A disk usage bar at the top of the settings page shows current consumption. If usage exceeds the configurable warning threshold (default 80%), a notification is dispatched through all configured channels. The "Run Cleanup Now" button triggers an immediate cleanup without waiting for the schedule.

In a real scenario this matters: the gateway server in this project went from 78% disk usage to 46% after the first cleanup run -- 29 GB freed, mostly from a 9.2 GB Suricata stats.log that nobody knew existed.

---

## API Keys: Programmatic Access Without Browser Sessions

JWT tokens expire. They require a login flow. They carry session state. For scripts, CI/CD pipelines, monitoring integrations, and automation, this is friction.

API keys are simpler. Under **User Settings > API Keys**, you create a key with a name, scope selection, and expiry. The system generates a `pvcs_` prefixed key that you use as a Bearer token -- the same `Authorization: Bearer pvcs_...` header, the same endpoints, no login required.

The key is shown exactly once on creation. After that, only the prefix (`pvcs_a1b...`) is visible. The full key is stored as a SHA-256 hash in the database -- even a database breach does not expose usable keys.

Three scope levels control access:

- **read** -- GET endpoints only (monitoring, dashboards, status checks)
- **write** -- GET + POST + PUT (configuration changes, peer management)
- **admin** -- full access (user management, system settings)

Each key tracks its usage: request count, last used timestamp, and creation date. Keys can be revoked instantly -- the revocation takes effect on the next request, no restart needed.

The implementation is minimal by design. The auth middleware checks if the Bearer token starts with `pvcs_`, and if so, routes to hash-based validation instead of JWT parsing. All existing endpoints work automatically. No endpoint needed individual modification.

---

## Bandwidth Chart: One-Hour View

The dashboard bandwidth chart now includes a 1-hour view alongside the existing 24h, 7d, and 30d options. The 1h view uses per-minute data points from the `network_metrics_1min` table, giving you 60 data points with one-minute resolution. This is now the default view -- you see the last hour of traffic when the dashboard loads.

---

## Alerts: Agent Filter and Card Layout

The alerts view under /alerts now has an agent dropdown filter matching the pattern from /security. Select a specific agent to see only its alerts, or "All Agents" for the combined view. The stat cards (Critical, High, Medium, Total) update to reflect the filtered results.

The table layout was replaced with a card-stream design matching the Security/Intrusion view: severity dots, IP addresses with geo flags, threat category badges, and agent names in a scrollable list with pagination.

---

## The Pattern

Every feature in this release follows the same principle: the platform should manage itself. Disk cleanup prevents silent failures. API keys remove human bottlenecks from automation. The bandwidth chart defaults to the view that shows problems fastest. The alerts filter surfaces relevant information without noise.

Infrastructure that requires daily manual attention is infrastructure that will fail when the admin is on vacation.

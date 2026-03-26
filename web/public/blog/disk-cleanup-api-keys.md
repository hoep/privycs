# Why Your Self-Hosted VPN Server Will Run Out of Disk Space (And How to Prevent It)

Every self-hosted service has the same failure mode: it works perfectly for months, then breaks silently because nobody was watching the disk. The database keeps writing metrics. The IDS keeps logging alerts. The deploy script keeps leaving backups. One morning the disk hits 100%, PostgreSQL refuses to accept writes, and your VPN management platform is down.

This is not a hypothetical. The Privycs development server -- running two agents, WireGuard, OpenVPN, IPSec, CrowdSec, and Suricata -- reached 78% disk utilization within weeks of deployment. The cause was invisible: a single Suricata file called `stats.log` had grown to 9.2 GB. Nobody checks `/var/log/suricata/` on a regular basis. Nobody should have to.

---

## The Problem Is Not One File

The 9.2 GB stats.log was the largest offender, but it was not alone:

- **Suricata eve.json**: 1.2 GB of alert data, rotated daily but old rotated files accumulating
- **PostgreSQL logs**: 1.5 GB of query logs that nobody reads
- **OpenVPN logs**: 419 MB of connection events across multiple tunnels
- **Web deploy backups**: 5.3 GB across 8 old `/var/www/privycs.backup.*` directories, one from every frontend deployment

Together, these consumed 18 GB of space on a 94 GB disk. All of it was expendable. None of it had a retention policy.

The manual cleanup freed 29 GB and brought disk usage from 78% down to 46%. But manual cleanup is not a solution. It is a reminder that a solution is missing.

---

## Automated Disk Cleanup

Under **Settings > Disk Cleanup**, Privycs now manages log retention for every service on the gateway:

**Suricata** produces three types of files. The alert log (`eve.json`) rotates daily -- old rotated files are deleted after a configurable number of days (default: 3). The summary log (`fast.log`) follows the same policy. The statistics log (`stats.log`) is different: it grows continuously without rotation because Suricata appends performance counters every 8 seconds. Instead of age-based deletion, it gets truncated when it exceeds a configurable size (default: 500 MB). Truncation preserves the file handle so Suricata keeps writing without a restart.

**OpenVPN** connection logs are deleted after 7 days by default. Each tunnel writes its own log file in `/var/log/openvpn/`. The cleanup finds all `.log` files older than the retention period and removes them.

**PostgreSQL** query and error logs follow the same pattern: 7-day default retention, all `.log` files in `/var/log/postgresql/`.

**Web deploy backups** are different. Each `deploy-frontend.sh` run creates a full backup of the previous deployment at `/var/www/privycs.backup.{timestamp}`. These are large (400-700 MB each) and accumulate indefinitely. The cleanup keeps the N newest (default: 3) and deletes the rest.

The cleanup runs automatically after the daily backup -- no separate scheduler, no cron job to configure. The backup scheduler already runs every day at the configured time. After the backup completes, the disk cleanup follows. You can also trigger it manually from the settings page.

A disk usage bar shows current consumption at a glance. When usage exceeds the configurable warning threshold (default: 80%), a notification is dispatched through all configured channels -- Pushover, Telegram, Webhook, or Email. The admin knows about the problem before the database does.

---

## API Keys for Automation

The second feature in this release solves a different operational problem: programmatic access.

JWT tokens work well for browser sessions. They carry user identity, expire after hours, and support MFA. But for a monitoring script that checks VPN status every 5 minutes, or a CI/CD pipeline that deploys a new agent, or a Grafana dashboard that pulls Prometheus metrics -- the login-refresh-token dance is unnecessary overhead.

API keys provide stateless authentication. Under **User Settings > API Keys**, you create a key with a name, select which scopes it needs (read, write, or admin), and set an expiry (default: 90 days). The system generates a key in the format `pvcs_` followed by 32 random hex characters.

The key is displayed exactly once. After creation, only the first 8 characters are visible in the UI (`pvcs_a1b...`). The full key is stored as a SHA-256 hash -- even a database breach does not expose usable credentials.

Using the key is identical to using a JWT token:

```bash
curl -H "Authorization: Bearer ***REMOVED***" \
  https://vpn.example.com/api/v1/agents/summary
```

The auth middleware detects the `pvcs_` prefix and routes to hash-based validation instead of JWT parsing. Every existing API endpoint works automatically with API keys. No per-endpoint changes were needed.

Each key tracks its usage: total request count, last used timestamp, and creation date. Keys can be revoked instantly from the UI or via `DELETE /api/v1/auth/api-keys/{id}`. Revocation takes effect on the next request.

---

## The Operational Principle

Both features follow the same principle: a self-hosted platform must take care of itself.

Disk cleanup prevents the slow accumulation of files that eventually causes a sudden failure. API keys remove the human from the automation loop. Neither feature is exciting. Neither makes for a good demo. But both are the difference between a platform that runs reliably for years and one that needs an admin to SSH in every few weeks.

The best infrastructure is the kind you forget is running.

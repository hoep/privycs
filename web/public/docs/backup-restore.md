# Backup and Disaster Recovery

[Back to Index](README.md) | [Settings](settings.md) | [Monitoring](monitoring.md)

---

## Overview

Privycs includes an automatic backup system that protects three categories of data independently: the PostgreSQL database, gateway server configuration files, and agent configuration files on remote sites. Each category has its own retention policy, and backups run on a configurable daily schedule.

The backup system is designed around a single goal: if you lose a server, you can rebuild it from the most recent backup in under 15 minutes.

---

## What Gets Backed Up

### Database Backup

A full `pg_dump` of the `privycs` database, compressed with gzip. This contains everything stored in PostgreSQL: users, interfaces, peers, certificates, audit logs, metrics, notification settings, encryption keys, and all configuration state.

**File pattern:** `privycs_backup_YYYYMMDD_HHMMSS.sql.gz`
**Typical size:** 50 MB -- 1 GB depending on metrics volume

### Gateway Configuration Backup

A tar archive of all configuration files on the gateway server:

| Path | Contents |
|------|----------|
| `/etc/nginx/sites-enabled/` | Reverse proxy and web access configs |
| `/etc/letsencrypt/live/`, `/renewal/`, `/accounts/` | SSL certificates and ACME accounts |
| `/etc/privycs/` | Gateway config, secrets.env, signing certs |
| `/etc/coredns/` | CoreDNS configuration and zone files |
| `/etc/dnsmasq.d/` | DNS forwarder configuration |
| `/etc/systemd/system/privycs*` | Service unit files |

**File pattern:** `gateway_backup_HOSTNAME_YYYYMMDD_HHMMSS.tar.gz`
**Typical size:** 50 KB -- 500 KB

### Agent Configuration Backup

Each connected agent creates a tar archive of its local VPN and network configuration:

| Path | Contents |
|------|----------|
| `/etc/wireguard/` | WireGuard interface configs and keys |
| `/etc/openvpn/` | OpenVPN configs, scripts, PKI, overlays |
| `/etc/swanctl/` | strongSwan/IPSec configuration |
| `/etc/dnsmasq.d/` | Agent DNS configuration |
| `/etc/coredns/` | Agent CoreDNS zones |
| `/etc/sysctl.d/` | Kernel tuning parameters |

Agent backups are stored locally on each agent in `/var/backups/privycs/` and are listed centrally in the gateway dashboard.

**File pattern:** `agent_backup_HOSTNAME_YYYYMMDD_HHMMSS.tar.gz`
**Typical size:** 2 KB -- 500 KB per agent

---

## Configuration

**Route**: Settings > Maintenance > Auto-Backup

### Schedule

| Setting | Default | Description |
|---------|---------|-------------|
| **Automatic Backups** | Enabled | Master toggle for the scheduler |
| **Schedule Time** | 03:00 | Hour and minute (24h format) when the daily backup runs |
| **Include Database** | On | Include PostgreSQL dump |
| **Include Gateway** | On | Include gateway config files |
| **Include Agents** | On | Trigger agent backups via WebSocket |

### Retention Policies

Each backup type has an independent retention period. Backups older than the retention period are automatically deleted after each backup run. At least one backup is always preserved regardless of age.

| Type | Default | Options |
|------|---------|---------|
| **Database Retention** | 30 days | 1, 3, 7, 14, 30, 60, 90, 180, 365 days |
| **Gateway Retention** | 30 days | 1, 3, 7, 14, 30, 60, 90, 180, 365 days |
| **Agent Retention** | 30 days | 1, 3, 7, 14, 30, 60, 90, 180, 365 days |

Agent retention applies both locally on the gateway (for any agent backup files stored there) and remotely on each agent. The gateway sends delete commands via WebSocket to remove expired backups from remote agents.

### Storage Location

Database and gateway backups are stored in `/var/backups/privycs/` on the gateway host by default. Agent backups are stored in `/var/backups/privycs/` on each agent host.

---

## Remote Backup Storage

Backups can be written to a remote share (SMB/CIFS, NFS, or SFTP) instead of the local disk. This ensures backups survive even if the gateway server is lost completely.

**Route**: Settings > Maintenance > Remote Backup Storage

### Supported Protocols

| Protocol | Package | Authentication | Best For |
|----------|---------|---------------|----------|
| **SMB/CIFS** | `cifs-utils` | Username + Password | Windows shares, NAS devices (Synology, QNAP) |
| **NFS** | `nfs-common` | IP-based (server-side) | Linux/Unix servers, NAS devices |
| **SFTP** | `sshfs` | Username + SSH Key | Remote servers over SSH, cloud VPS |

### Configuration

1. Enable the **Remote Backup Storage** toggle.
2. Select the protocol from the dropdown.
3. Enter the server hostname or IP and the share path.
4. For SMB: enter username and password. For SFTP: enter username and paste the SSH private key.
5. Optionally adjust the mount point (default: `/mnt/privycs-backup`) and mount options.
6. Click **Save Settings** to persist the configuration.
7. Click **Test Connection** to verify the mount works (mounts to a temp directory, writes a test file, unmounts).
8. Click **Mount** to activate. The backup scheduler automatically writes to the mounted path.

When mounted, the status indicator shows a green dot with available free space. The mount persists across reboots via `/etc/fstab` (SMB/NFS) or a systemd mount unit (SFTP).

### Backup Destination

When a remote share is mounted, a **New backups destination** dropdown appears. You can choose between:

- **Remote** -- new scheduled DB and gateway backups are written directly to the remote share (default when mounted)
- **Local** -- new backups are written to `/var/backups/privycs` on the local disk, even though a remote share is available

Agent backups always originate on the agent server itself. They can be synced to the remote share using the copy/move buttons.

### Copy and Move to Remote

Two buttons migrate existing local backups to the remote share:

- **Copy to Remote** -- copies all local DB, gateway, and agent backups to the remote share. Originals remain on the local disk. Agent backups are downloaded from each connected agent via WebSocket and written to the share.
- **Move to Remote** -- same as copy, but deletes the local source files after successful transfer. Files that already exist on the remote share are also deleted locally. Agent backups on the agents themselves are never deleted by this operation -- only the local gateway copies.

Both operations skip files that already exist on the remote share (by filename). The result shows the count of transferred, skipped, and failed files.

### Failover Behavior

If the remote mount becomes unavailable during a scheduled backup, the scheduler falls back to the local directory (`/var/backups/privycs`) automatically. A warning notification is sent through the configured notification channels.

### Consolidated Backup View

The backup tables show files from both local and remote storage with a **Storage** badge indicating where each backup is located:

- **Local** -- file is in `/var/backups/privycs` on the gateway
- **Remote** -- file is on the mounted remote share
- **On Agent** + **Remote** -- agent backup exists on the agent server and a copy is on the remote share

Download, restore, and delete operations work transparently regardless of where the file is stored.

---

## Manual Operations

### Run Backup Now

Click **Run Backup Now** in the Auto-Backup panel to trigger an immediate backup of all enabled types without waiting for the schedule. The backup runs asynchronously. The page auto-refreshes every 5 seconds after triggering so you can watch the status update.

### Run Retention Cleanup

Click **Run Retention Cleanup** to immediately enforce retention policies on all backup types. This deletes expired local backups and sends delete commands to remote agents. Useful after changing retention settings to free space immediately.

---

## Restore Procedures

### Database Restore

```bash
# Stop the gateway
sudo systemctl stop privycs-gateway

# Restore from backup
gunzip -c /var/backups/privycs/privycs_backup_20260324_030000.sql.gz | \
  sudo -u postgres psql -d privycs

# Start the gateway
sudo systemctl start privycs-gateway
```

To test a restore without affecting the production database:

```bash
# Create a test database
sudo -u postgres createdb privycs_restore_test

# Restore into the test database
gunzip -c /var/backups/privycs/privycs_backup_20260324_030000.sql.gz | \
  sudo -u postgres psql -d privycs_restore_test

# Verify table counts
sudo -u postgres psql -d privycs_restore_test -c "
  SELECT 'users' as tbl, count(*) FROM users
  UNION ALL SELECT 'wg_interfaces', count(*) FROM wg_interfaces
  UNION ALL SELECT 'wg_peers', count(*) FROM wg_peers;"

# Clean up
sudo -u postgres dropdb privycs_restore_test
```

### Gateway Configuration Restore

```bash
# Extract to a temporary directory first to inspect
mkdir /tmp/gateway-restore
sudo tar xzf /var/backups/privycs/gateway_backup_hostname_20260324_030000.tar.gz \
  -C /tmp/gateway-restore

# Review what will be restored
ls -la /tmp/gateway-restore/etc/

# Restore to system (overwrites existing configs)
sudo tar xzf /var/backups/privycs/gateway_backup_hostname_20260324_030000.tar.gz -C /

# Reload affected services
sudo systemctl reload nginx
sudo systemctl restart coredns
sudo systemctl restart privycs-gateway
```

### Agent Configuration Restore

Agent backups are stored on each agent host. To restore:

```bash
# On the agent host
sudo tar xzf /var/backups/privycs/agent_backup_hostname_20260324_030000.tar.gz -C /

# Restart affected services
sudo systemctl restart privycs-agent
sudo systemctl restart wg-quick@wg0  # for each WireGuard interface
```

---

## Full Disaster Recovery

If the gateway server is completely lost:

1. **Provision a new server** with the same OS (Debian/Ubuntu recommended).
2. **Install Privycs** using the standard installation procedure.
3. **Restore the database** from the most recent `privycs_backup_*.sql.gz` file.
4. **Restore gateway configuration** from the most recent `gateway_backup_*.tar.gz` file.
5. **Update DNS** if the server IP has changed.
6. **Restart all services**: `sudo systemctl restart privycs-gateway privycs-agent nginx coredns`.
7. **Verify agent reconnection**: agents will automatically reconnect to the gateway once DNS resolves to the new IP.

**Recovery Time Objective (RTO):** Under 15 minutes with backups available.
**Recovery Point Objective (RPO):** Up to 24 hours with daily backups (configurable).

---

## Notifications

The backup system integrates with all configured notification channels. After each scheduled backup:

- **Success**: An info-level notification is sent with the backup duration.
- **Partial failure**: A warning-level notification is sent listing which backup types failed and why.

Backup notifications are sent under the `maintenance` category. Enable this category on your preferred notification channel to receive backup status updates.

---

## Monitoring Backup Health

The Auto-Backup panel displays:

| Field | Description |
|-------|-------------|
| **Last Run** | Timestamp of the most recent backup execution |
| **Last Status** | `success` or `partial_failure` |
| **Last Error** | Error details if the last backup had failures |

If `Last Status` shows `partial_failure`, check the gateway log for details:

```bash
grep BackupScheduler /var/log/privycs/gateway.log | tail -20
```

Common failure causes:

| Error | Cause | Fix |
|-------|-------|-----|
| `pg_dump failed` | PostgreSQL service down or permission issue | Check `systemctl status postgresql` |
| `tar failed` | Missing config paths or permission denied | Verify backup runs as root or with sudo |
| `backup file too small` | pg_dump produced empty output | Check PostgreSQL disk space and logs |
| `Failed to trigger backup for agent` | Agent disconnected | Agent will be backed up on next successful connection |

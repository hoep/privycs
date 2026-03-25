# Disaster Recovery for Self-Hosted VPN: From Backup Strategy to 15-Minute Rebuild

Your VPN gateway is the single point of control for your entire network. Every WireGuard key, every IPSec certificate, every DNS zone, every firewall rule, every peer configuration lives on that one server. If it dies -- hardware failure, datacenter fire, botched kernel upgrade, ransomware -- you are not just rebuilding a service. You are rebuilding the trust anchors that every device on your network depends on.

Most self-hosted VPN setups have no backup strategy at all. The admin who set it up three years ago generated WireGuard keys manually, never wrote down which peer has which IP, and the only copy of the StrongSwan CA private key lives in `/etc/swanctl/private/` on a server that just lost its RAID controller.

This is the problem Privycs solves with its built-in backup and recovery system.

---

## What Actually Needs to Be Saved

A VPN platform is not a single application with a single database. It is a collection of coordinated state spread across multiple services, multiple configuration formats, and multiple servers.

**The database** contains users, roles, interface definitions, peer assignments, IP allocations, audit logs, notification settings, OAuth secrets, encryption keys, and metrics. Losing the database means losing the management layer entirely. You can rebuild configurations from files, but you cannot rebuild user accounts, IP assignments, or audit history from a WireGuard .conf file.

**The gateway configuration** includes nginx reverse proxy rules, Let's Encrypt certificates and ACME accounts, CoreDNS zone files and forwarder configs, dnsmasq rules, systemd service units, and the master encryption key in `/etc/privycs/secrets.env`. These files define how the gateway connects to the outside world. Without the Let's Encrypt account keys, you cannot renew your certificates. Without nginx configs, your web access domains stop working.

**The agent configurations** live on remote servers -- your branch offices, cloud instances, Proxmox hosts. Each agent has its own WireGuard keys, OpenVPN certificates, IPSec configs, DNS settings, and sysctl tuning. These files are critical: a WireGuard private key cannot be regenerated, and replacing it means reconfiguring every peer that connects to that interface.

---

## Why Three Separate Retention Policies

Not all backups are equal. A database dump from two weeks ago is useful for forensic analysis or recovering accidentally deleted users. A gateway config backup from two weeks ago is probably useless because certificates have been renewed and nginx configs have changed since then.

Privycs lets you set independent retention periods:

- **Database backups**: Keep for 30-365 days. These are your historical record. If you discover a data corruption issue that happened last week, you want to be able to go back further.
- **Gateway config backups**: Keep for 7-30 days. Config changes are frequent and the latest backup is almost always the one you want.
- **Agent config backups**: Keep for 7-30 days. Same reasoning as gateway. Agent configs change when you add interfaces, peers, or update routing rules.

Setting agent retention to 7 days and database retention to 90 days is a reasonable starting point. You are not wasting disk space on 90-day-old WireGuard configs that have been superseded dozens of times, but you do have three months of database history if you ever need to investigate a security incident or recover deleted data.

---

## The Retention Problem on Remote Agents

Local retention is easy. Delete files older than X days from `/var/backups/privycs/`. But agent backups live on remote servers connected via WebSocket. The gateway cannot `rm` a file on a server in another datacenter.

Privycs solves this by maintaining a cache of each agent's backup inventory. When retention runs, the gateway compares the cached backup timestamps against the cutoff date and sends `agent_backup.delete` commands over the WebSocket connection for each expired backup. The agent receives the command, deletes the file, and confirms.

This means retention works regardless of whether you trigger it manually or it runs after the daily backup. The gateway always knows which backups exist on which agents and can clean them up remotely.

---

## Off-Site Storage: Mount a Remote Share

Backups on the same disk as the server they protect are not really backups. If the RAID controller fails, both the live data and the backup go with it.

Privycs can mount a remote share directly as the backup target. Under **Settings > Maintenance > Remote Backup Storage**, you configure the protocol (SMB/CIFS, NFS, or SFTP), enter the server and credentials, and click Mount. The mount persists across reboots via fstab or a systemd mount unit.

Three protocols cover the common scenarios:

- **SMB/CIFS** for NAS devices like Synology or QNAP, or Windows file shares. Credentials are encrypted with AES-256-GCM in the database and written to a protected file at mount time.
- **NFS** for Linux-to-Linux setups where the NAS exports a directory and controls access by IP. No credentials needed on the client side.
- **SFTP** for any server you can SSH into. Uses key-based authentication with a systemd mount unit for boot persistence.

Once mounted, you choose where new backups go. A **Backup Destination** dropdown lets you switch between remote and local at any time. If the remote share becomes unreachable during a scheduled backup, the scheduler automatically falls back to the local directory and sends a warning notification.

A test button verifies the full pipeline before you commit: it mounts to a temporary directory, writes a test file, verifies write access, and unmounts.

---

## Copy, Move, or Both

Existing backups do not automatically appear on a new remote share. Two buttons handle the migration:

**Copy to Remote** transfers all local backups to the remote share while keeping the originals. This is the safe option -- you can verify the remote copies before touching the local files. Agent backups are pulled from each connected agent via WebSocket and written to the share.

**Move to Remote** does the same transfer but deletes the local source files afterward. Files that already exist on the remote share are also cleaned up locally. This frees disk space on the gateway server. Agent backups on the agents themselves are never deleted by either operation -- the agents keep their own copies for fast local restore.

The backup tables show where each file lives with a Storage badge: Local, Remote, or for agent backups, On Agent plus Remote if a copy exists on the share. Download, restore, and delete work transparently regardless of location.

---

## Recovery: The Part Nobody Tests

A backup strategy without a tested recovery procedure is not a strategy. It is a hope.

The most reliable recovery test is also the simplest: restore the database to a separate database, count the rows, and compare. If a production database has 12 users, 5 WireGuard interfaces, 132 peers, and 2,697 audit events, the restored database should have exactly the same counts.

For gateway configs, extract the archive to a temporary directory and diff it against the live configuration. If the configs match, the backup is valid.

For agent configs, download and extract. Verify the WireGuard keys, iptables rules, and sysctl settings are present. The entire verification takes five minutes.

The actual recovery procedure is four steps:

1. Install Privycs on a new server with `install.sh`.
2. Restore the database: `gunzip -c backup.sql.gz | sudo -u postgres psql -d privycs`.
3. Extract the gateway config: `sudo tar xzf gateway_backup.tar.gz -C /`.
4. Restart: `./privycs-stop.sh && ./privycs-start.sh`.

Agents reconnect automatically. Because they maintain a persistent WebSocket connection to the gateway, they will reconnect when DNS resolves to the new server IP. You do not need to touch any remote agent. You do not need to SSH into branch office servers. The network heals itself once the gateway is back.

---

## How the Scheduler Works

The backup scheduler runs inside the gateway process. Every 60 seconds, it checks whether the current time matches the configured schedule and whether a backup has already run today. If both conditions are met, it launches the backup sequence:

1. Verify the remote mount is still active (fall back to local if not).
2. Run `pg_dump` with `--clean --if-exists` flags, pipe through gzip, write to the active backup directory.
3. Verify the output file exists and is larger than 1 KB (catches empty dumps from failed connections).
4. Archive gateway config paths with `tar czf`.
5. Send `agent_backup.create` to every connected agent via WebSocket.
6. Run retention on all three backup types -- local files, remote share, and remote agents.
7. Update the status in the database and send a notification.

The entire sequence runs in a goroutine so it does not block the gateway. If any individual step fails, the others still execute, and the final status reflects which components succeeded and which failed.

---

## The Bottom Line

Disaster recovery is not a feature you need until you need it desperately. The difference between a 15-minute recovery and a multi-day rebuild is whether you had automated backups running on a remote share with tested restore procedures.

Privycs ships with the full backup infrastructure built in: scheduled backups with per-type retention, SMB/NFS/SFTP remote storage with automatic mount recovery, copy and move migration for existing backups, consolidated views across local and remote storage, and a four-step recovery path that gets you running in 15 minutes. Configure it once under **Settings > Maintenance** and the rest happens automatically.

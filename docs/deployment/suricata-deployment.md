# Suricata IDS/IPS Deployment Guide

**Version:** 1.0.0
**Last Updated:** October 16, 2025
**Target Audience:** DevOps Engineers, System Administrators

---

## Table of Contents

1. [Overview](#overview)
2. [Prerequisites](#prerequisites)
3. [Production Deployment](#production-deployment)
4. [Database Setup](#database-setup)
5. [Agent Configuration](#agent-configuration)
6. [Monitoring Setup](#monitoring-setup)
7. [Scaling Guidelines](#scaling-guidelines)
8. [Backup & Recovery](#backup--recovery)
9. [Security Hardening](#security-hardening)
10. [Troubleshooting](#troubleshooting)

---

## Overview

This guide covers production deployment of Suricata IDS/IPS integration in Privycs 2.0 platform.

### Deployment Architecture

```
┌─────────────────────────────────────────────────────────┐
│                    Production Setup                     │
└─────────────────────────────────────────────────────────┘

                        Load Balancer
                             │
                ┌────────────┴────────────┐
                │                         │
           Gateway-1                 Gateway-2
        (Active-Active)          (Active-Active)
                │                         │
                └────────────┬────────────┘
                             │
                    PostgreSQL Cluster
                  (Primary + Read Replicas)
                    with TimescaleDB
                             │
                ┌────────────┴────────────┐
                │                         │
           Agent-1...                Agent-N
          (Suricata)                (Suricata)
           100+ Agents               Parallel
```

### Deployment Checklist

- [ ] PostgreSQL 16+ with TimescaleDB installed
- [ ] Database migrations applied
- [ ] Gateway services deployed (2+ instances)
- [ ] Load balancer configured
- [ ] Agents registered and authenticated
- [ ] Suricata installed on target agents
- [ ] Monitoring stack configured
- [ ] Backup strategy implemented
- [ ] Security hardening applied

---

## Prerequisites

### System Requirements

**Gateway Servers:**
```yaml
Instance Count: 2+ (for high availability)
CPU: 8+ cores per instance
RAM: 16 GB+ per instance
Disk: 50 GB+ for application
Network: 10 Gbps network interfaces
OS: Ubuntu 22.04 LTS or RHEL 9
```

**Database Server:**
```yaml
Instance Type: PostgreSQL 16+
CPU: 16+ cores
RAM: 64 GB+
Disk: 1 TB+ NVMe SSD (for TimescaleDB hypertables)
Backup: 2 TB+ for retention
Network: 10 Gbps network interface
OS: Ubuntu 22.04 LTS or RHEL 9
```

**Agent Servers:**
```yaml
CPU: 2-4 cores per agent
RAM: 4 GB+ per agent (8 GB+ for high traffic)
Disk: 20 GB+ per agent
Network: Dedicated monitoring interface
OS: Ubuntu 20.04+, Debian 11+, CentOS 8+, RHEL 8+, Fedora 35+
```

### Software Dependencies

**Gateway:**
- Go 1.21+
- PostgreSQL client libraries
- systemd (service management)

**Database:**
- PostgreSQL 16+
- TimescaleDB 2.13+
- PgBouncer (connection pooling)

**Agents:**
- Suricata 7.0.0+
- sudo access (for service management)
- systemd

---

## Production Deployment

### Step 1: Database Setup

#### Install PostgreSQL 16 with TimescaleDB

```bash
# Ubuntu/Debian
sudo apt-get install -y gnupg postgresql-common apt-transport-https lsb-release wget
sudo /usr/share/postgresql-common/pgdg/apt.postgresql.org.sh -y
echo "deb https://packagecloud.io/timescale/timescaledb/ubuntu/ $(lsb_release -c -s) main" | sudo tee /etc/apt/sources.list.d/timescaledb.list
wget --quiet -O - https://packagecloud.io/timescale/timescaledb/gpgkey | sudo apt-key add -
sudo apt-get update
sudo apt-get install -y postgresql-16 timescaledb-2-postgresql-16

# Initialize TimescaleDB
sudo timescaledb-tune --quiet --yes
sudo systemctl restart postgresql
```

#### Configure PostgreSQL

**File:** `/etc/postgresql/16/main/postgresql.conf`

```ini
# Performance Tuning
max_connections = 500
shared_buffers = 16GB
effective_cache_size = 48GB
maintenance_work_mem = 2GB
work_mem = 64MB
random_page_cost = 1.1  # For SSD
effective_io_concurrency = 200

# TimescaleDB specific
shared_preload_libraries = 'timescaledb'
timescaledb.telemetry_level = off

# Write-Ahead Log
wal_level = replica
max_wal_size = 4GB
min_wal_size = 1GB
checkpoint_completion_target = 0.9

# Replication (if using read replicas)
max_replication_slots = 10
max_wal_senders = 10
```

#### Create Database and User

```sql
-- Create database
CREATE DATABASE privycs
  WITH ENCODING='UTF8'
       LC_COLLATE='en_US.UTF-8'
       LC_CTYPE='en_US.UTF-8'
       TEMPLATE=template0;

-- Connect to database
\c privycs

-- Enable TimescaleDB
CREATE EXTENSION IF NOT EXISTS timescaledb;

-- Create application user
CREATE USER privycs_app WITH PASSWORD 'STRONG_PASSWORD_HERE';

-- Grant permissions
GRANT ALL PRIVILEGES ON DATABASE privycs TO privycs_app;
GRANT ALL ON SCHEMA public TO privycs_app;

-- Create read-only user for reporting
CREATE USER privycs_readonly WITH PASSWORD 'READONLY_PASSWORD';
GRANT CONNECT ON DATABASE privycs TO privycs_readonly;
GRANT USAGE ON SCHEMA public TO privycs_readonly;
GRANT SELECT ON ALL TABLES IN SCHEMA public TO privycs_readonly;
ALTER DEFAULT PRIVILEGES IN SCHEMA public GRANT SELECT ON TABLES TO privycs_readonly;
```

#### Run Database Migrations

```bash
# Navigate to project directory
cd /opt/privycs

# Run migrations
export DB_URL="postgres://privycs_app:PASSWORD@localhost:5432/privycs?sslmode=require"

# Apply migrations
psql $DB_URL < database/migrations/035_create_suricata_tables.sql
psql $DB_URL < database/migrations/036_add_suricata_live_activity.sql

# Verify migrations
psql $DB_URL -c "\dt suricata*"
psql $DB_URL -c "SELECT * FROM timescaledb_information.hypertables WHERE hypertable_name LIKE 'suricata%';"
```

#### Setup PgBouncer (Connection Pooling)

**File:** `/etc/pgbouncer/pgbouncer.ini`

```ini
[databases]
privycs = host=localhost port=5432 dbname=privycs

[pgbouncer]
listen_addr = 127.0.0.1
listen_port = 6432
auth_type = md5
auth_file = /etc/pgbouncer/userlist.txt
pool_mode = transaction
max_client_conn = 1000
default_pool_size = 100
max_db_connections = 500
server_idle_timeout = 600
```

**File:** `/etc/pgbouncer/userlist.txt`

```
"privycs_app" "md5<md5_hash_of_password>"
```

```bash
# Start PgBouncer
sudo systemctl enable pgbouncer
sudo systemctl start pgbouncer

# Verify connection
psql "postgresql://privycs_app:PASSWORD@localhost:6432/privycs" -c "SELECT 1;"
```

### Step 2: Gateway Deployment

#### Build Gateway Binary

```bash
cd /opt/privycs
go build -o bin/privycs-gateway cmd/gateway/*.go
```

#### Create systemd Service

**File:** `/etc/systemd/system/privycs-gateway.service`

```ini
[Unit]
Description=Privycs Gateway Service
After=network.target postgresql.service
Wants=postgresql.service

[Service]
Type=simple
User=privycs
Group=privycs
WorkingDirectory=/opt/privycs
ExecStart=/opt/privycs/bin/privycs-gateway

# Environment variables
Environment="DB_HOST=localhost"
Environment="DB_PORT=6432"
Environment="DB_NAME=privycs"
Environment="DB_USER=privycs_app"
Environment="DB_PASSWORD=PASSWORD"
Environment="DB_SSLMODE=require"
Environment="LOG_LEVEL=info"
Environment="HTTP_PORT=8080"
Environment="WS_PORT=8081"

# Security hardening
NoNewPrivileges=true
PrivateTmp=true
ProtectSystem=strict
ProtectHome=true
ReadWritePaths=/opt/privycs/logs

# Resource limits
LimitNOFILE=65535
LimitNPROC=4096

# Restart policy
Restart=always
RestartSec=10
StartLimitInterval=60
StartLimitBurst=5

[Install]
WantedBy=multi-user.target
```

```bash
# Reload systemd
sudo systemctl daemon-reload

# Enable and start service
sudo systemctl enable privycs-gateway
sudo systemctl start privycs-gateway

# Verify status
sudo systemctl status privycs-gateway
journalctl -u privycs-gateway -f
```

### Step 3: Load Balancer Configuration

**NGINX Configuration:**

**File:** `/etc/nginx/sites-available/privycs`

```nginx
upstream gateway_http {
    least_conn;
    server gateway-1.internal:8080 max_fails=3 fail_timeout=30s;
    server gateway-2.internal:8080 max_fails=3 fail_timeout=30s;
}

upstream gateway_websocket {
    least_conn;
    server gateway-1.internal:8081 max_fails=3 fail_timeout=30s;
    server gateway-2.internal:8081 max_fails=3 fail_timeout=30s;
}

server {
    listen 443 ssl http2;
    server_name api.privycs.com;

    ssl_certificate /etc/letsencrypt/live/api.privycs.com/fullchain.pem;
    ssl_certificate_key /etc/letsencrypt/live/api.privycs.com/privkey.pem;
    ssl_protocols TLSv1.3 TLSv1.2;
    ssl_ciphers HIGH:!aNULL:!MD5;
    ssl_prefer_server_ciphers on;

    # HTTP API endpoints
    location /api/ {
        proxy_pass http://gateway_http;
        proxy_http_version 1.1;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;

        # Timeouts
        proxy_connect_timeout 60s;
        proxy_send_timeout 60s;
        proxy_read_timeout 300s;

        # Rate limiting
        limit_req zone=api_limit burst=50 nodelay;
    }

    # WebSocket endpoints
    location /ws/ {
        proxy_pass http://gateway_websocket;
        proxy_http_version 1.1;
        proxy_set_header Upgrade $http_upgrade;
        proxy_set_header Connection "upgrade";
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;

        # WebSocket timeouts
        proxy_connect_timeout 7d;
        proxy_send_timeout 7d;
        proxy_read_timeout 7d;
    }
}

# Rate limiting
limit_req_zone $binary_remote_addr zone=api_limit:10m rate=100r/s;
```

```bash
# Enable site
sudo ln -s /etc/nginx/sites-available/privycs /etc/nginx/sites-enabled/

# Test configuration
sudo nginx -t

# Reload NGINX
sudo systemctl reload nginx
```

### Step 4: Agent Deployment

#### Install Agent

```bash
# Build agent binary
cd /opt/privycs
go build -o bin/privycs-agent cmd/agent/*.go

# Deploy to agent server
scp bin/privycs-agent user@agent-server:/opt/privycs/
scp scripts/install_suricata.sh user@agent-server:/opt/privycs/scripts/

# Make scripts executable
ssh user@agent-server "chmod +x /opt/privycs/scripts/install_suricata.sh"
```

#### Create Agent systemd Service

**File:** `/etc/systemd/system/privycs-agent.service`

```ini
[Unit]
Description=Privycs Agent Service
After=network.target

[Service]
Type=simple
User=privycs
Group=privycs
WorkingDirectory=/opt/privycs
ExecStart=/opt/privycs/bin/privycs-agent

# Environment variables
Environment="GATEWAY_URL=wss://api.privycs.com/ws/agent"
Environment="AGENT_ID=<generated-uuid>"
Environment="AGENT_TOKEN=<secure-token>"
Environment="LOG_LEVEL=info"

# Security hardening
NoNewPrivileges=false  # Suricata requires privileges
PrivateTmp=true

# Restart policy
Restart=always
RestartSec=10

[Install]
WantedBy=multi-user.target
```

```bash
# Enable and start agent
sudo systemctl enable privycs-agent
sudo systemctl start privycs-agent

# Verify agent connection
journalctl -u privycs-agent -f
```

#### Configure sudo Access for Agent

**File:** `/etc/sudoers.d/privycs-agent`

```sudoers
# Allow privycs user to manage Suricata without password
privycs ALL=(ALL) NOPASSWD: /usr/bin/systemctl start suricata
privycs ALL=(ALL) NOPASSWD: /usr/bin/systemctl stop suricata
privycs ALL=(ALL) NOPASSWD: /usr/bin/systemctl restart suricata
privycs ALL=(ALL) NOPASSWD: /usr/bin/systemctl status suricata
privycs ALL=(ALL) NOPASSWD: /usr/bin/suricata-update
privycs ALL=(ALL) NOPASSWD: /opt/privycs/scripts/install_suricata.sh
privycs ALL=(ALL) NOPASSWD: /usr/bin/cscli decisions add *
```

```bash
# Verify sudo configuration
sudo visudo -c
```

---

## Database Setup

### Data Retention Policies

**Configure TimescaleDB retention:**

```sql
-- Connect to database
\c privycs

-- Set retention policy for status (keep 90 days)
SELECT add_retention_policy('suricata_status', INTERVAL '90 days');

-- Set retention policy for alerts (keep 1 year)
SELECT add_retention_policy('suricata_alerts', INTERVAL '1 year');

-- Verify policies
SELECT * FROM timescaledb_information.jobs
WHERE hypertable_name IN ('suricata_status', 'suricata_alerts');
```

### Continuous Aggregates (for Performance)

```sql
-- Create hourly aggregate for status metrics
CREATE MATERIALIZED VIEW suricata_status_hourly
WITH (timescaledb.continuous) AS
SELECT
    time_bucket('1 hour', timestamp) AS hour,
    agent_id,
    AVG(packets_per_second) AS avg_packets_per_second,
    MAX(packets_per_second) AS max_packets_per_second,
    AVG(drop_rate) AS avg_drop_rate,
    MAX(drop_rate) AS max_drop_rate,
    AVG(cpu_usage) AS avg_cpu_usage,
    AVG(memory_usage) AS avg_memory_usage
FROM suricata_status
GROUP BY hour, agent_id;

-- Create refresh policy (refresh every hour)
SELECT add_continuous_aggregate_policy('suricata_status_hourly',
    start_offset => INTERVAL '2 hours',
    end_offset => INTERVAL '1 hour',
    schedule_interval => INTERVAL '1 hour');

-- Create daily aggregate for alerts
CREATE MATERIALIZED VIEW suricata_alerts_daily
WITH (timescaledb.continuous) AS
SELECT
    time_bucket('1 day', timestamp) AS day,
    agent_id,
    COUNT(*) AS total_alerts,
    COUNT(*) FILTER (WHERE severity = 'critical') AS critical_count,
    COUNT(*) FILTER (WHERE severity = 'high') AS high_count,
    COUNT(*) FILTER (WHERE severity = 'medium') AS medium_count,
    COUNT(*) FILTER (WHERE severity = 'low') AS low_count,
    COUNT(DISTINCT src_ip) AS unique_source_ips,
    COUNT(*) FILTER (WHERE auto_ban_triggered) AS auto_bans
FROM suricata_alerts
GROUP BY day, agent_id;

SELECT add_continuous_aggregate_policy('suricata_alerts_daily',
    start_offset => INTERVAL '3 days',
    end_offset => INTERVAL '1 day',
    schedule_interval => INTERVAL '1 day');
```

### Database Backup Strategy

```bash
#!/bin/bash
# /opt/privycs/scripts/backup_database.sh

DATE=$(date +%Y%m%d_%H%M%S)
BACKUP_DIR="/backup/privycs"
DB_NAME="privycs"
DB_USER="privycs_app"
DB_HOST="localhost"

# Create backup directory
mkdir -p $BACKUP_DIR

# Full database backup
pg_dump -h $DB_HOST -U $DB_USER -F c -b -v -f "$BACKUP_DIR/privycs_full_$DATE.dump" $DB_NAME

# Compress backup
gzip "$BACKUP_DIR/privycs_full_$DATE.dump"

# Delete backups older than 30 days
find $BACKUP_DIR -name "privycs_full_*.dump.gz" -mtime +30 -delete

echo "Backup completed: privycs_full_$DATE.dump.gz"
```

**Crontab:**
```cron
# Daily backup at 2 AM
0 2 * * * /opt/privycs/scripts/backup_database.sh
```

---

## Agent Configuration

### Suricata Configuration Template

**File:** `/etc/suricata/suricata.yaml` (generated during installation)

```yaml
vars:
  address-groups:
    HOME_NET: "[10.8.0.0/24]"
    EXTERNAL_NET: "!$HOME_NET"

# AF_PACKET configuration
af-packet:
  - interface: eth0
    threads: auto
    cluster-id: 99
    cluster-type: cluster_flow
    defrag: yes
    use-mmap: yes
    tpacket-v3: yes
    ring-size: 4096

# Performance tuning
threading:
  set-cpu-affinity: no
  cpu-affinity:
    - management-cpu-set:
        cpu: [ 0 ]
    - receive-cpu-set:
        cpu: [ 0-3 ]
    - worker-cpu-set:
        cpu: [ "all" ]
  detect-thread-ratio: 1.0

# Output configuration
outputs:
  - eve-log:
      enabled: yes
      filetype: regular
      filename: /var/log/suricata/eve.json
      types:
        - alert:
            payload: yes
            payload-printable: yes
            packet: yes
            metadata: yes
            http-body: yes
            http-body-printable: yes
        - http:
            extended: yes
        - dns:
            query: yes
            answer: yes
        - tls:
            extended: yes
        - files:
            force-magic: no
        - drop:
            alerts: yes
        - stats:
            totals: yes
            threads: yes

# Rule files
default-rule-path: /var/lib/suricata/rules
rule-files:
  - suricata.rules

# App layer protocols
app-layer:
  protocols:
    http:
      enabled: yes
      memcap: 128mb
    tls:
      enabled: yes
      detection-ports:
        dp: 443
    dns:
      enabled: yes
```

---

## Monitoring Setup

### Prometheus Metrics

**Gateway Metrics Endpoint:**

```go
// cmd/gateway/metrics.go
import "github.com/prometheus/client_golang/prometheus"

var (
    suricataAlertsTotal = prometheus.NewCounterVec(
        prometheus.CounterOpts{
            Name: "suricata_alerts_total",
            Help: "Total number of Suricata alerts",
        },
        []string{"agent_id", "severity"},
    )

    suricataAutoBansTotal = prometheus.NewCounterVec(
        prometheus.CounterOpts{
            Name: "suricata_auto_bans_total",
            Help: "Total number of automatic IP bans",
        },
        []string{"agent_id", "severity"},
    )

    suricataPacketsPerSecond = prometheus.NewGaugeVec(
        prometheus.GaugeOpts{
            Name: "suricata_packets_per_second",
            Help: "Current packets per second",
        },
        []string{"agent_id"},
    )
)

func init() {
    prometheus.MustRegister(suricataAlertsTotal)
    prometheus.MustRegister(suricataAutoBansTotal)
    prometheus.MustRegister(suricataPacketsPerSecond)
}
```

**Prometheus Configuration:**

**File:** `/etc/prometheus/prometheus.yml`

```yaml
scrape_configs:
  - job_name: 'privycs-gateway'
    static_configs:
      - targets: ['gateway-1.internal:8080', 'gateway-2.internal:8080']
    metrics_path: '/metrics'
    scrape_interval: 15s
```

### Grafana Dashboards

**Import Dashboard JSON:**

```json
{
  "dashboard": {
    "title": "Suricata IDS/IPS Monitoring",
    "panels": [
      {
        "title": "Alerts by Severity",
        "targets": [
          {
            "expr": "sum(rate(suricata_alerts_total[5m])) by (severity)"
          }
        ]
      },
      {
        "title": "Auto-Bans per Hour",
        "targets": [
          {
            "expr": "sum(increase(suricata_auto_bans_total[1h])) by (agent_id)"
          }
        ]
      },
      {
        "title": "Packets per Second",
        "targets": [
          {
            "expr": "suricata_packets_per_second"
          }
        ]
      }
    ]
  }
}
```

### Alerting Rules

**File:** `/etc/prometheus/rules/suricata.yml`

```yaml
groups:
  - name: suricata_alerts
    interval: 30s
    rules:
      - alert: HighCriticalAlertRate
        expr: rate(suricata_alerts_total{severity="critical"}[5m]) > 10
        for: 5m
        labels:
          severity: critical
        annotations:
          summary: "High rate of critical alerts on {{ $labels.agent_id }}"
          description: "Agent {{ $labels.agent_id }} is generating {{ $value }} critical alerts per second"

      - alert: SuricataHighDropRate
        expr: suricata_drop_rate > 1.0
        for: 5m
        labels:
          severity: warning
        annotations:
          summary: "High packet drop rate on {{ $labels.agent_id }}"
          description: "Agent {{ $labels.agent_id }} drop rate is {{ $value }}%"

      - alert: SuricataServiceDown
        expr: up{job="suricata"} == 0
        for: 2m
        labels:
          severity: critical
        annotations:
          summary: "Suricata service down on {{ $labels.agent_id }}"
```

---

## Scaling Guidelines

### Horizontal Scaling

**Gateway Scaling:**
- Add gateway instances behind load balancer
- Each instance handles 50,000+ concurrent WebSocket connections
- Scale based on CPU/memory usage (target 70% utilization)

**Agent Scaling:**
- Support for 100+ agents per gateway instance
- Each agent handles 1 Gbps+ traffic
- Scale agents based on network traffic volume

**Database Scaling:**
```yaml
Primary:
  - Write operations
  - Real-time queries

Read Replicas (2+):
  - Historical queries
  - Reporting
  - Analytics

Configuration:
  - Connection pooling via PgBouncer
  - Query timeout: 30 seconds
  - Max connections: 500 per instance
```

### Vertical Scaling

**Database (when to scale):**
```
CPU > 80%: Add 4-8 cores
RAM Usage > 80%: Double RAM
Disk I/O saturated: Migrate to faster SSDs
Query time > 100ms: Add read replicas
```

**Gateway (when to scale):**
```
CPU > 70%: Add 2-4 cores
RAM Usage > 75%: Add 8-16 GB
WebSocket connections > 40k: Add instance
```

---

## Backup & Recovery

### Recovery Procedures

**Full Database Restore:**
```bash
# Stop gateway services
sudo systemctl stop privycs-gateway

# Restore database
gunzip -c /backup/privycs/privycs_full_20251016_020000.dump.gz | \
  pg_restore -h localhost -U privycs_app -d privycs -c -v

# Restart services
sudo systemctl start privycs-gateway
```

**Point-in-Time Recovery:**
```bash
# PostgreSQL WAL archiving enables PITR
# Configure in postgresql.conf:
archive_mode = on
archive_command = 'cp %p /backup/wal_archive/%f'

# Restore to specific timestamp
pg_restore --time "2025-10-16 14:30:00"
```

---

## Security Hardening

### Database Security

```sql
-- Enforce SSL connections
ALTER SYSTEM SET ssl = on;
ALTER SYSTEM SET ssl_cert_file = '/etc/ssl/certs/server.crt';
ALTER SYSTEM SET ssl_key_file = '/etc/ssl/private/server.key';

-- Restrict connections
# pg_hba.conf
hostssl privycs privycs_app gateway-1.internal md5
hostssl privycs privycs_app gateway-2.internal md5
```

### Gateway Security

```yaml
Security Measures:
  - Admin authentication required (JWT)
  - Rate limiting (100 req/sec per IP)
  - Input validation on all endpoints
  - SQL parameterization (no string concatenation)
  - Command injection prevention
  - HTTPS-only communication
  - Audit logging enabled
```

### Agent Security

```yaml
Security Measures:
  - WebSocket authentication (token-based)
  - TLS 1.3 for all connections
  - sudo access restricted (specific commands)
  - Log rotation configured
  - File permissions hardened (0600)
```

---

## Troubleshooting

### Common Issues

**Issue: Gateway cannot connect to database**
```bash
# Check database status
sudo systemctl status postgresql

# Verify connection
psql "postgresql://privycs_app:PASSWORD@localhost:6432/privycs" -c "SELECT 1;"

# Check PgBouncer logs
journalctl -u pgbouncer -f
```

**Issue: High alert volume causing performance degradation**
```bash
# Check database query performance
psql -c "SELECT * FROM pg_stat_statements ORDER BY total_time DESC LIMIT 10;"

# Verify TimescaleDB compression
psql -c "SELECT * FROM timescaledb_information.compression_settings;"

# Enable compression if not active
psql -c "ALTER TABLE suricata_alerts SET (timescaledb.compress, timescaledb.compress_segmentby='agent_id');"
```

**Issue: Agent WebSocket disconnections**
```bash
# Check agent logs
journalctl -u privycs-agent -n 100

# Verify network connectivity
ping gateway-1.internal
telnet gateway-1.internal 8081

# Check gateway logs
journalctl -u privycs-gateway | grep "agent_id"
```

---

## Support

For additional support:
- **Documentation:** https://docs.privycs.com
- **GitHub Issues:** https://github.com/privycs/privycs/issues
- **Email:** support@privycs.com

---

**End of Deployment Guide**

For administration guide, see: `docs/admin/suricata-admin-guide.md`
For developer guide, see: `docs/developer/suricata-developer-guide.md`

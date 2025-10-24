# Best Practices for Privycs

## Architecture Recommendations

### 1. Server Sizing

**Small Installation (1-50 Peers):**
```
CPU: 2 Cores
RAM: 4 GB
Disk: 40 GB SSD
Network: 100 Mbps
```

**Medium Installation (50-200 Peers):**
```
CPU: 4 Cores
RAM: 8 GB
Disk: 80 GB SSD
Network: 500 Mbps
```

**Large Installation (200-1000 Peers):**
```
CPU: 8 Cores
RAM: 16 GB
Disk: 160 GB SSD
Network: 1 Gbps
```

**Enterprise (1000+ Peers):**
```
Multiple servers with load balancing
Dedicated monitoring servers
Geographic redundancy
```

---

## Security Best Practices

### 1. Network Segmentation

**Separate:**
```
Production Network: 10.10.0.0/16
Development Network: 10.20.0.0/16
Management Network: 10.99.0.0/24
Guest Network: 10.50.0.0/24
```

**Routing Rules:**
- Production MUST NOT reach Development
- Management can reach everything
- Guest only internet (no internal network)

### 2. Firewall Hardening

**Minimal Rule Set:**
```
INPUT:
- Port 22 (SSH) only from Management IPs
- Port 51820 (WireGuard) from anywhere
- Port 443 (HTTPS) from anywhere
- Everything else: DROP

FORWARD:
- VPN → Internet: ACCEPT
- VPN → VPN: ACCEPT per rules
- Everything else: DROP
```

### 3. SSH Hardening

```bash
# /etc/ssh/sshd_config
PermitRootLogin no
PasswordAuthentication no
PubkeyAuthentication yes
Port 2222  # Non-standard port
```

**SSH keys instead of passwords:**
```bash
ssh-keygen -t ed25519 -C "admin@privycs"
ssh-copy-id -i ~/.ssh/id_ed25519.pub user@server
```

### 4. Strategic Geo-Blocking

**Recommendation:**
- DO NOT block all non-EU countries
- Only known attacker hotspots

**Typical Candidates (with caution):**
- North Korea (KP)
- Iran (IR) - if no users there
- Venezuela (VE) - many botnets

**NEVER block:**
- Your own country
- EU (employees travel)
- USA (cloud services)

---

## Performance Optimization

### 1. MTU Tuning

**Problem:** Fragmentation reduces performance

**Optimal MTU:**
```
Standard Ethernet: 1500
WireGuard Overhead: -80
Optimal MTU: 1420 (standard, usually fits)
```

**If problems:**
```
1420 → 1380 test
1380 → 1280 test
```

### 2. TCP BBR

**Enable for better performance:**
```bash
echo "net.core.default_qdisc=fq" | sudo tee -a /etc/sysctl.conf
echo "net.ipv4.tcp_congestion_control=bbr" | sudo tee -a /etc/sysctl.conf
sudo sysctl -p
```

### 3. Kernel Parameters

```bash
# /etc/sysctl.conf
net.core.netdev_max_backlog = 5000
net.core.rmem_max = 16777216
net.core.wmem_max = 16777216
net.ipv4.tcp_rmem = 4096 87380 16777216
net.ipv4.tcp_wmem = 4096 65536 16777216
```

### 4. Multi-Threading

**WireGuard uses multi-core:**
```bash
# Check
cat /proc/cpuinfo | grep processor | wc -l

# 4+ cores: Optimal for 100+ peers
```

---

## Backup Strategy

### 1. What to Backup?

**Mandatory:**
```
/etc/privycs/           # Configuration
/etc/wireguard/         # WireGuard configs
/var/lib/crowdsec/      # CrowdSec data
Privycs PostgreSQL DB   # Database
```

**Optional:**
```
/var/log/privycs/       # Logs (for forensics)
/opt/privycs/           # Binary (can be reinstalled)
```

### 2. Backup Schedule

```
Daily:
03:00 AM - Automatic backup
Retention: 7 days

Weekly:
Sunday 02:00 AM - Archive backup
Retention: 4 weeks

Monthly:
1st Sunday 01:00 AM - Long-term backup
Retention: 12 months
```

### 3. Backup Testing

**Monthly:**
```
1. Set up test VM
2. Restore backup
3. Check: Does Privycs run?
4. Check: Is data complete?
5. Document
```

### 4. Offline Backup

**Critical:**
- At least 1 offline backup (USB disk)
- Physically separated from server
- Protected from ransomware

---

## Monitoring & Alerting

### 1. Critical Metrics

**Monitor:**
```
CPU > 80% for > 10 min → Warning
RAM > 90% → Critical
Disk > 85% → Warning
Disk > 95% → Critical

Server Offline > 5 min → Critical
Interface Down > 2 min → Critical

Security: Critical Alert → Immediate
```

### 2. Alert Channels

**Recommended Combination:**
```
Critical: Email + SMS
High: Email
Medium: Email (summary)
Low: Dashboard only
```

### 3. External Monitoring

**In addition to Privycs:**
```
Uptime Monitoring: UptimeRobot, Pingdom
Server Monitoring: Netdata, Prometheus
Log Aggregation: Loki, ELK Stack
```

---

## Disaster Recovery

### 1. Recovery Time Objective (RTO)

**Target:** < 4 hours

**Plan:**
```
Step 1 (0-30 min): Identify problem
Step 2 (30-60 min): Obtain backup
Step 3 (60-120 min): Set up new server
Step 4 (120-180 min): Restore backup
Step 5 (180-240 min): Test & release
```

### 2. Recovery Point Objective (RPO)

**Target:** < 24 hours data loss

**Implementation:**
- Daily backups
- Transaction logs (for < 1h RPO)

### 3. Failover Scenarios

**Scenario 1: Server completely failed**
```
1. Provision new server
2. Install Privycs Agent
3. Restore backup
4. Change DNS to new IP
5. Clients reconnect automatically
```

**Scenario 2: Gateway failed, server running**
```
1. Restart gateway container
2. Or: Activate backup gateway
3. Clients do not need to do anything
```

---

## Capacity Planning

### 1. Predict Growth

**Check every 3 months:**
```
Current peers: 150
Growth: +20% per quarter
In 1 year: 150 * 1.2^4 = 311 peers

→ At 200+ peers: Plan for second server
```

### 2. Bandwidth Planning

**Rule of thumb:**
```
Per peer (office work): 5 Mbps average
Per peer (peak): 20 Mbps

100 peers: 500 Mbps average, 2 Gbps peak
→ Server needs 1 Gbps uplink minimum
```

### 3. Cost Planning

**Monthly:**
```
Server (4 core, 8GB): 30 EUR/month
Bandwidth (500 Mbps): 20 EUR/month
Backup storage: 10 EUR/month
Total: 60 EUR/month for 100 peers
→ 0.60 EUR per peer
```

---

## Compliance

### 1. GDPR

**Mandatory:**
```
[✓] Audit logging enabled
[✓] Data retention policies defined
[✓] User consent management
[✓] Data subject rights (export/delete)
[✓] Breach notification < 72h
```

**Document:**
- Who has which data?
- Why is it stored?
- How long is it retained?
- Who has access?

### 2. Log Retention

**Recommended:**
```
Security logs: 1 year
Audit logs: 7 years (depending on industry)
Access logs: 90 days
System logs: 30 days
```

### 3. Access Control

**Principle of least privilege:**
```
Admins: 1-2 people
Operators: IT team
Viewers: Management, Compliance
```

---

## Maintenance Windows

### 1. Regular Maintenance

**Monthly (1st Sunday, 02:00-04:00 AM):**
```
1. Apply system updates
2. Kernel updates (reboot required)
3. Privycs updates
4. Backup test
5. Log rotation
6. Performance check
```

**Preparation:**
```
1 week before: Notify users
3 days before: Create backup
1 day before: Rollback plan ready
On the day: Change management ticket
```

### 2. Emergency Maintenance

**Critical security patches:**
```
Window: Immediate (outside business hours if possible)
Notification: 1h before (or "in progress" for zero-day)
Rollback: Within 30 min possible
```

---

## Team Organization

### 1. Role Definition

**Admin (Tier 3):**
- All rights
- Incident response lead
- Architecture decisions

**Operator (Tier 2):**
- Server/VPN management
- User support (Tier 2)
- Monitoring

**Viewer (Tier 1):**
- Basic support
- Read-only access
- Ticket creation

### 2. On-Call Rotation

**Recommendation:**
```
Week 1: Admin A
Week 2: Admin B
Week 3: Operator A
Week 4: Operator B
```

**Responsibility:**
- Answer critical alerts (< 15 min)
- Coordinate incidents
- Update documentation

### 3. Documentation Maintenance

**Required Documents:**
```
Network Topology (diagram)
Server Inventory (list)
Runbooks (step-by-step)
Incident Response Plan
Disaster Recovery Plan
```

**Update:** With every change!

---

## Summary

**The 10 Most Important Rules:**

1. ✅ Always HTTPS/TLS (never HTTP)
2. ✅ MFA for all admins
3. ✅ Daily backups + monthly testing
4. ✅ Firewall on minimum (least privilege)
5. ✅ Monitoring & alerting
6. ✅ Regular updates (security immediately)
7. ✅ Audit logging enabled
8. ✅ Keep documentation current
9. ✅ Capacity planning (every 3 months)
10. ✅ Have incident response plan

**For questions:** support@privycs.com or Community Forum

---

**Congratulations!** You have read all documentation. You are now a Privycs expert!

**Version:** 1.0
**Date:** October 2025

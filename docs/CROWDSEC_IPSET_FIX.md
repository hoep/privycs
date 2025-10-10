# CrowdSec ipset Mode - Infrastructure Initialization Fix

## Problem Description

**CRITICAL DESIGN FLAW DISCOVERED:**

When CrowdSec firewall bouncer runs in **ipset mode**, it does NOT automatically create the iptables rules that reference the ipsets. This creates a critical issue:

1. **In iptables mode** (old):
   - Bouncer creates custom chain `CROWDSEC_CHAIN`
   - Bouncer automatically adds jump rule: `iptables -I INPUT -j CROWDSEC_CHAIN`
   - Each banned IP gets individual rule in the chain

2. **In ipset mode** (new - BROKEN without fix):
   - Bouncer creates ipsets: `crowdsec-blacklists`, `crowdsec6-blacklists`
   - Bouncer adds/removes IPs to ipsets
   - **BUT**: Bouncer does NOT create the iptables rule to reference the ipset!
   - **RESULT**: CrowdSec runs but doesn't actually block anything!

### Impact

Without this fix, on a fresh installation:
- CrowdSec service runs without errors
- ipsets are created and populated
- **BUT**: No iptables rule exists to use the ipsets
- **RESULT**: All malicious traffic passes through unchecked!

This would make the entire CrowdSec security layer useless.

## The Fix

The fix involves three components:

### 1. ipset Infrastructure Initialization Script

Created: `/usr/local/bin/crowdsec-ipset-init.sh`

This script:
- Creates ipsets if they don't exist
- Creates iptables rules that reference the ipsets
- Is idempotent (safe to run multiple times)
- Runs automatically before the bouncer starts

```bash
#!/bin/bash
# Ensures ipsets and iptables rules exist before bouncer starts

# Create IPv4 ipset
ipset create crowdsec-blacklists hash:ip timeout 0

# Create IPv6 ipset
ipset create crowdsec6-blacklists hash:ip family inet6 timeout 0

# Add iptables rule to reference IPv4 ipset
iptables -I INPUT 1 -m set --match-set crowdsec-blacklists src -j DROP

# Add ip6tables rule to reference IPv6 ipset
ip6tables -I INPUT 1 -m set --match-set crowdsec6-blacklists src -j DROP
```

### 2. systemd Service Override

Created: `/etc/systemd/system/crowdsec-firewall-bouncer.service.d/ipset-init.conf`

This override adds the initialization script as a pre-start command:

```ini
[Service]
ExecStartPre=/usr/local/bin/crowdsec-ipset-init.sh
```

### 3. Automated Setup Script

Created: `/home/privycs/projects/privycs/scripts/setup-crowdsec.sh`

This script:
- Installs CrowdSec and firewall bouncer
- Configures bouncer for ipset mode
- Installs the ipset-init script
- Creates the systemd override
- Reloads systemd and restarts services
- Verifies the installation

## Installation

### On a New System

Run the automated setup script:

```bash
cd /home/privycs/projects/privycs
sudo ./scripts/setup-crowdsec.sh
```

This will:
1. Install CrowdSec packages (if not installed)
2. Configure ipset mode in bouncer config
3. Install infrastructure initialization script
4. Create systemd service override
5. Restart services with proper initialization
6. Verify everything is working

### Manual Installation

If you prefer to do it manually:

1. Install CrowdSec and bouncer:
```bash
curl -s https://packagecloud.io/install/repositories/crowdsec/crowdsec/script.deb.sh | sudo bash
sudo apt-get install -y crowdsec crowdsec-firewall-bouncer-iptables
```

2. Configure ipset mode:
```bash
sudo sed -i 's/^mode:.*/mode: ipset/' /etc/crowdsec/bouncers/crowdsec-firewall-bouncer.yaml
```

3. Install ipset-init script:
```bash
sudo cp /home/privycs/projects/privycs/scripts/setup-crowdsec.sh /usr/local/bin/crowdsec-ipset-init.sh
sudo chmod +x /usr/local/bin/crowdsec-ipset-init.sh
```

4. Create systemd override:
```bash
sudo mkdir -p /etc/systemd/system/crowdsec-firewall-bouncer.service.d
sudo tee /etc/systemd/system/crowdsec-firewall-bouncer.service.d/ipset-init.conf <<EOF
[Service]
ExecStartPre=/usr/local/bin/crowdsec-ipset-init.sh
EOF
```

5. Reload and restart:
```bash
sudo systemctl daemon-reload
sudo systemctl restart crowdsec-firewall-bouncer.service
```

## Verification

After installation, verify the fix is working:

### 1. Check Services

```bash
sudo systemctl status crowdsec.service
sudo systemctl status crowdsec-firewall-bouncer.service
```

Both should show `active (running)`.

### 2. Check ipsets

```bash
sudo ipset list
```

Should show:
- `crowdsec-blacklists` (IPv4)
- `crowdsec6-blacklists` (IPv6)

### 3. Check iptables Rules

```bash
sudo iptables -L INPUT -n -v | grep crowdsec
sudo ip6tables -L INPUT -n -v | grep crowdsec
```

Should show rules like:
```
DROP   0   0.0.0.0/0   0.0.0.0/0   match-set crowdsec-blacklists src
```

### 4. Check systemd Override

```bash
sudo systemctl cat crowdsec-firewall-bouncer.service | grep -A 2 "Drop-In"
```

Should show:
```
Drop-In: /etc/systemd/system/crowdsec-firewall-bouncer.service.d
         └─ipset-init.conf
```

### 5. Test with a Ban

```bash
# Add a test ban
sudo cscli decisions add --ip 192.0.2.1 --duration 5m --reason "Test"

# Check ipset
sudo ipset list crowdsec-blacklists

# Should show the IP in members

# Clean up
sudo cscli decisions delete --ip 192.0.2.1
```

## Integration with Privycs Drift Detection

The fix also includes filtering in the Privycs agent drift detection to exclude system-managed rules:

### Agent Changes

File: `/home/privycs/projects/privycs/cmd/agent/config_firewall_monitor.go`

Added `filterSystemManagedRules()` function that:
- Filters out CrowdSec ipset rules
- Filters out Docker-managed chains
- Prevents false drift detection alerts

### Benefits

1. **No False Positives**: CrowdSec's ipset rule won't trigger drift alerts
2. **Clean Baseline**: Only user-managed rules are tracked for drift
3. **System Stability**: External security tools can work without interference

## Why ipset Mode?

ipset mode has several advantages over iptables mode:

1. **Performance**: O(1) lookup vs O(n) for individual rules
2. **Scalability**: Handles thousands of banned IPs efficiently
3. **No Drift**: Single static rule instead of dynamic rules per IP
4. **Compliance**: Better integration with infrastructure-as-code practices

## Deployment Checklist

For every new Privycs installation:

- [ ] Run `sudo ./scripts/setup-crowdsec.sh` during system preparation
- [ ] Verify services are running
- [ ] Verify ipsets exist
- [ ] Verify iptables rules exist
- [ ] Test drift detection doesn't trigger on CrowdSec rule
- [ ] Test CrowdSec can ban IPs (ipset gets populated)

## Troubleshooting

### ipsets Not Created

**Symptom**: `ipset list` shows no crowdsec sets

**Fix**:
```bash
sudo /usr/local/bin/crowdsec-ipset-init.sh
```

### iptables Rules Missing

**Symptom**: `iptables -L INPUT` shows no crowdsec rules

**Fix**:
```bash
sudo /usr/local/bin/crowdsec-ipset-init.sh
```

### Bouncer Not Starting

**Symptom**: `systemctl status crowdsec-firewall-bouncer` shows failed

**Check logs**:
```bash
sudo journalctl -u crowdsec-firewall-bouncer.service -n 50
sudo tail -f /var/log/crowdsec-firewall-bouncer.log
```

### systemd Override Not Applied

**Symptom**: Init script doesn't run on service start

**Fix**:
```bash
sudo systemctl daemon-reload
sudo systemctl restart crowdsec-firewall-bouncer.service
```

## Files Modified/Created

### Created Files

1. `/usr/local/bin/crowdsec-ipset-init.sh` - Infrastructure initialization script
2. `/etc/systemd/system/crowdsec-firewall-bouncer.service.d/ipset-init.conf` - systemd override
3. `/home/privycs/projects/privycs/scripts/setup-crowdsec.sh` - Automated setup script
4. `/home/privycs/projects/privycs/docs/CROWDSEC_IPSET_FIX.md` - This documentation

### Modified Files

1. `/etc/crowdsec/bouncers/crowdsec-firewall-bouncer.yaml` - Changed mode to ipset
2. `/home/privycs/projects/privycs/cmd/agent/config_firewall_monitor.go` - Added filtering

## References

- CrowdSec Documentation: https://docs.crowdsec.net/
- ipset Documentation: https://ipset.netfilter.org/
- iptables Tutorial: https://www.netfilter.org/documentation/

## History

- **2025-10-09**: Initial implementation
- **2025-10-09**: Created automated setup script
- **2025-10-09**: Integrated with Privycs drift detection

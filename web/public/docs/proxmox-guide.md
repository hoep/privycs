# Proxmox Deployment Guide

Privycs runs on Proxmox in both VMs and LXC containers. This guide covers the specific configuration needed for each, including kernel module access, WireGuard support, and common pitfalls.

---

## VM vs LXC: Which to Choose?

| Aspect | VM (KVM) | LXC (Container) |
|--------|----------|-----------------|
| **Kernel** | Own kernel, full control | Shares host kernel |
| **WireGuard** | Works out of the box | Requires host kernel module + container config |
| **IPSec/xfrm** | Works out of the box | Requires nesting + host kernel support |
| **iptables** | Full access | Requires nesting enabled |
| **Kernel logging (dmesg)** | Full access | Blocked by default, needs host config |
| **Performance** | ~5% overhead vs bare metal | Near-native performance |
| **Disk usage** | 5-20 GB per VM | 500 MB - 2 GB per container |
| **Startup time** | 10-30 seconds | 1-3 seconds |
| **Isolation** | Full hardware isolation | Process-level isolation |
| **Snapshots** | Full disk snapshots | Filesystem snapshots (faster) |
| **Resource usage** | Dedicated RAM allocation | Shared RAM, only uses what's needed |

### Recommendation

- **VM**: Use when you need full kernel control, run multiple VPN protocols (especially IPSec), or want maximum isolation. Best for gateway servers.
- **LXC**: Use for lightweight agent-only deployments, WireGuard-only sites, or when you need many instances with minimal overhead. Best for remote site agents.

---

## LXC Container Setup

### Step 1: Create the Container

```bash
# On the Proxmox host
pct create 100 local:vztmpl/debian-12-standard_12.2-1_amd64.tar.zst \
  --hostname privycs-vpn \
  --memory 2048 \
  --cores 2 \
  --rootfs local-lvm:8 \
  --net0 name=eth0,bridge=vmbr0,ip=dhcp \
  --unprivileged 0 \
  --features nesting=1
```

**Critical flags:**
- `--unprivileged 0`: Privileged container (required for network namespace management, iptables, WireGuard)
- `--features nesting=1`: Enables nested container features (required for ip netns, iptables, systemd-in-systemd)

### Step 2: Enable Required Kernel Modules on Host

WireGuard, IPSec, and other VPN features need kernel modules that must be loaded on the **Proxmox host**, not inside the container (LXC shares the host kernel):

```bash
# On the Proxmox HOST (not inside the container!)

# WireGuard
sudo modprobe wireguard
echo "wireguard" | sudo tee -a /etc/modules-load.d/privycs.conf

# IPSec / xfrm
sudo modprobe xfrm_user xfrm_algo af_key
printf "xfrm_user\nxfrm_algo\naf_key\n" | sudo tee -a /etc/modules-load.d/privycs.conf

# NAT and connection tracking
sudo modprobe nf_nat nf_conntrack nf_conntrack_netlink
printf "nf_nat\nnf_conntrack\nnf_conntrack_netlink\n" | sudo tee -a /etc/modules-load.d/privycs.conf

# Virtual ethernet (for overlay namespaces)
sudo modprobe veth
echo "veth" | sudo tee -a /etc/modules-load.d/privycs.conf

# IP tables
sudo modprobe ip_tables ip6_tables iptable_nat iptable_filter
printf "ip_tables\nip6_tables\niptable_nat\niptable_filter\n" | sudo tee -a /etc/modules-load.d/privycs.conf

# TUN/TAP (for OpenVPN)
sudo modprobe tun
echo "tun" | sudo tee -a /etc/modules-load.d/privycs.conf

# Verify all modules loaded
sudo lsmod | grep -E "wireguard|xfrm|nf_nat|nf_conntrack|veth|tun"
```

### Step 2b: AmneziaWG Kernel Module (Optional — DPI-Bypass Obfuscation)

Privycs ships full AmneziaWG support since v0.8.4.0. AmneziaWG is a
WireGuard fork that adds transport-layer obfuscation (junk packets,
dynamic magic headers, padding) so VPN traffic is not recognisable to
Deep-Packet-Inspection filters used in censored networks (Russia,
Iran, China). The cryptography (Curve25519, ChaCha20-Poly1305) is
identical to vanilla WireGuard.

The AmneziaWG **kernel module** must be installed on the **Proxmox
host** alongside the vanilla wireguard module. LXC containers share
the host kernel, so an in-container install is not enough. Vanilla
WireGuard continues to work for interfaces with `obfuscation_enabled
= false` (the default).

#### Quick install (recommended)

Privycs provides a distro-aware installer script that handles the
modern apt-keyring setup for Debian 12+ / Proxmox 9 (Trixie),
installs `linux-headers-$(uname -r)` or `proxmox-headers-$(uname -r)`,
builds the AmneziaWG DKMS module against the running kernel, and
installs the `amneziawg-tools` userspace.

```bash
# On the Proxmox HOST
curl -O https://www.privycs.com/install_amneziawg.sh
chmod +x install_amneziawg.sh
sudo ./install_amneziawg.sh

# Verify
sudo lsmod | grep amneziawg
sudo dkms status | grep amneziawg
which awg awg-quick
```

Exit codes: `0` success, `1` missing kernel headers, `2` DKMS build
failure, `3` LXC detected without AWG-capable host kernel.

#### Manual install (Debian 12 / Proxmox 9 / Trixie)

If you prefer to do this by hand:

```bash
# 1. Install build dependencies and Proxmox kernel headers
sudo apt-get update
sudo apt-get install -y build-essential dwarves dkms
sudo apt-get install -y "proxmox-headers-$(uname -r)"

# 2. Add the AmneziaWG package repository with a modern apt keyring
sudo install -d -m 0755 /etc/apt/keyrings
curl -fsSL https://ppa.launchpadcontent.net/amnezia/ppa/ubuntu/pool/main/a/amneziawg-keyring/amneziawg-keyring_1.0_all.deb \
    -o /tmp/amneziawg-keyring.deb
sudo dpkg -i /tmp/amneziawg-keyring.deb
rm /tmp/amneziawg-keyring.deb

echo "deb [signed-by=/etc/apt/keyrings/amneziawg-archive-keyring.gpg] https://ppa.launchpadcontent.net/amnezia/ppa/ubuntu jammy main" \
    | sudo tee /etc/apt/sources.list.d/amneziawg.list

# 3. Install kernel module (DKMS) and userspace tools
sudo apt-get update
sudo apt-get install -y amneziawg-dkms amneziawg-tools

# 4. Auto-load on boot
echo amneziawg | sudo tee /etc/modules-load.d/amneziawg.conf

# 5. Verify
sudo modprobe amneziawg
sudo lsmod | grep amneziawg
```

#### Verifying inside the LXC container

The Privycs agent auto-detects AWG capability via `lsmod | grep
amneziawg` + `which awg awg-quick` and reports `awg_capable=true` to
the gateway on every WebSocket reauth. After the host install:

```bash
# Inside the Privycs LXC
sudo lsmod | grep amneziawg     # Must show "amneziawg" loaded
which awg awg-quick             # Both binaries must resolve

# Check what the agent reports
sudo grep awg_capable /home/privycs/projects/privycs/logs/agent.log | tail -3
```

The Privycs admin UI greys out the "DPI Bypass Mode (AmneziaWG)"
toggle for any agent that reports `awg_capable=false`. Once the host
module is loaded, the agent picks up the change on the next reauth
(typically within one minute) without an agent restart.

#### What if a kernel upgrade breaks the DKMS build?

After a Proxmox kernel upgrade the AmneziaWG DKMS module needs to
rebuild against the new kernel. Modern dkms-aware kernel hooks usually
trigger this automatically. If `lsmod | grep amneziawg` returns
nothing after the upgrade:

```bash
# Force rebuild against current kernel
sudo dkms install -m amneziawg/$(dkms status -m amneziawg | head -1 | awk '{print $2}' | sed 's/,$//') -k "$(uname -r)"
sudo modprobe amneziawg

# Or simply re-run the install script
sudo ./install_amneziawg.sh
```

### Step 3: Enable Kernel Logging (dmesg) in LXC

By default, LXC containers cannot access `dmesg` (kernel ring buffer). Privycs uses dmesg for WireGuard kernel-level connection detection (handshake events, peer connect/disconnect). Without it, the WireGuard Kernel Monitor collector won't work.

**On the Proxmox host:**

```bash
# Option A: Allow dmesg for ALL containers (recommended)
echo "kernel.dmesg_restrict = 0" >> /etc/sysctl.d/99-privycs-lxc.conf
sysctl -p /etc/sysctl.d/99-privycs-lxc.conf

# Option B: Allow dmesg for a specific container only
# Add to /etc/pve/lxc/100.conf:
lxc.cap.drop:
```

**Inside the container, verify:**

```bash
dmesg | tail -5
# Should show kernel messages, not "Permission denied"
```

**If dmesg still doesn't work:**

```bash
# On the host, check the container config
cat /etc/pve/lxc/100.conf | grep -E "cap|features|unprivileged"

# Ensure these lines exist:
# unprivileged: 0
# features: nesting=1
# NO "lxc.cap.drop: syslog" line
```

### Step 4: Container Configuration File

Add these lines to `/etc/pve/lxc/100.conf` on the Proxmox host:

```ini
# Required for VPN operations
unprivileged: 0
features: nesting=1

# Allow TUN/TAP device (OpenVPN)
lxc.cgroup2.devices.allow: c 10:200 rwm
lxc.mount.entry: /dev/net/tun dev/net/tun none bind,create=file

# Allow WireGuard device creation
lxc.cgroup2.devices.allow: c 10:* rwm

# Enable IP forwarding (host-level)
lxc.sysctl.net.ipv4.ip_forward = 1
lxc.sysctl.net.ipv6.conf.all.forwarding = 1
```

After editing, restart the container:

```bash
pct stop 100 && pct start 100
```

### Step 5: Install Privycs Inside the Container

```bash
pct enter 100
curl -sL https://www.privycs.com/downloads/install.sh | bash
```

The installer runs normally inside the container. All VPN operations work because the kernel modules are loaded on the host.

---

## VM Setup

VM setup is straightforward -- no special Proxmox configuration needed:

```bash
# Create VM (via Proxmox GUI or CLI)
qm create 101 --name privycs-gateway --memory 4096 --cores 4 \
  --cdrom local:iso/debian-12.5.0-amd64-netinst.iso \
  --scsi0 local-lvm:32 --net0 virtio,bridge=vmbr0

# After OS installation, SSH in and run:
curl -sL https://www.privycs.com/downloads/install.sh | sudo bash
```

Everything works out of the box in a VM -- own kernel, full module access, no restrictions.

---

## Common LXC Issues and Solutions

### "Operation not permitted" on WireGuard

**Symptom:** `wg-quick up wg0` fails with "RTNETLINK answers: Operation not permitted"

**Cause:** WireGuard kernel module not loaded on the host, or container not privileged.

**Fix:**
```bash
# On HOST:
sudo modprobe wireguard

# Verify container is privileged:
grep "unprivileged" /etc/pve/lxc/100.conf
# Should show: unprivileged: 0
```

### "ip netns" not working

**Symptom:** `ip netns add test` fails with "Operation not supported"

**Cause:** Nesting not enabled.

**Fix:**
```bash
# On HOST, add to /etc/pve/lxc/100.conf:
features: nesting=1

# Restart container
pct stop 100 && pct start 100
```

### iptables "Permission denied"

**Symptom:** `iptables -L` returns "Permission denied (you must be root)"

**Cause:** Container is unprivileged.

**Fix:** Change to privileged container (unprivileged: 0) or add specific capabilities:
```ini
# /etc/pve/lxc/100.conf
lxc.cap.keep: net_admin net_raw sys_admin
```

### dmesg returns empty or "Permission denied"

**Symptom:** WireGuard Kernel Monitor shows no events. `dmesg` returns nothing or error.

**Cause:** `kernel.dmesg_restrict = 1` on the host (Proxmox default).

**Fix:**
```bash
# On HOST:
sudo sysctl -w kernel.dmesg_restrict=0
echo "kernel.dmesg_restrict = 0" | sudo tee -a /etc/sysctl.d/99-privycs-lxc.conf
```

### conntrack not working (Traffic Flow Logging)

**Symptom:** Traffic flows show 0 bytes, or `conntrack -L` fails.

**Cause:** `nf_conntrack` module not loaded on host, or `nf_conntrack_acct` not enabled.

**Fix:**
```bash
# On HOST:
sudo modprobe nf_conntrack
sudo sysctl -w net.netfilter.nf_conntrack_acct=1
echo "net.netfilter.nf_conntrack_acct = 1" | sudo tee -a /etc/sysctl.d/99-privycs-lxc.conf
```

### OpenVPN "Cannot open TUN/TAP"

**Symptom:** OpenVPN fails to create tun0 device.

**Fix:**
```bash
# On HOST, add to /etc/pve/lxc/100.conf:
lxc.cgroup2.devices.allow: c 10:200 rwm
lxc.mount.entry: /dev/net/tun dev/net/tun none bind,create=file

# Inside container:
sudo mkdir -p /dev/net
sudo mknod /dev/net/tun c 10 200
sudo chmod 0666 /dev/net/tun
```

### IPSec/strongSwan not starting

**Symptom:** `swanctl --load-all` fails, charon crashes.

**Cause:** xfrm kernel modules not loaded on host.

**Fix:**
```bash
# On HOST:
sudo modprobe xfrm_user xfrm_algo af_key
```

---

## Performance Tuning for LXC

### CPU Pinning
For VPN workloads with many overlay namespaces (100+ exits), pin the container to specific CPU cores:

```bash
# /etc/pve/lxc/100.conf
cores: 4
cpulimit: 4
```

### Memory
Privycs with 100+ WireGuard interfaces needs at least 2 GB RAM:

```bash
# /etc/pve/lxc/100.conf
memory: 4096
swap: 1024
```

### Disk I/O
Use LVM-thin or ZFS for best performance. Avoid directory-based storage for database workloads.

---

## Proxmox Cluster Considerations

### High Availability
- Put the gateway VM/container on a Proxmox HA group
- Agents reconnect automatically when the gateway migrates
- Database (PostgreSQL) must be on the same node or use shared storage

### Backup
- Use Proxmox vzdump for container/VM backups
- Additionally, use the Privycs agent backup feature (Sites > Backup) for config-level backups
- Database backup: `pg_dump privycs > backup.sql`

### Firewall
If using the Proxmox firewall, allow these ports:

| Port | Protocol | Direction | Purpose |
|------|----------|-----------|---------|
| 443 | TCP | In | HTTPS (nginx -> gateway) |
| 51820+ | UDP | In | WireGuard tunnels |
| 1194 | UDP/TCP | In | OpenVPN |
| 500 | UDP | In | IKEv2 (IPSec) |
| 4500 | UDP | In | IPSec NAT-T |
| 853 | TCP | In | DNS-over-TLS (iOS clients) |

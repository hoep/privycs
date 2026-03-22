# Privycs Connect: Zero-Touch VPN Enrollment in One Command

The hardest part of any VPN deployment is not the server. It is the clients.

You can build the most sophisticated VPN infrastructure in the world, but if onboarding a new device takes fifteen minutes of manual configuration, you have already lost. Users will skip steps, misconfigure settings, call support, or just not bother.

Privycs Connect solves this with a single command. One line, pasted into a terminal, and the device is enrolled, connected, and managed. No configuration files. No key exchanges. No manual setup.

---

## One Command to Connect

Here is what enrolling a new device looks like:

```
curl -s https://your-gateway/api/v1/connect/install | sudo bash
```

That is it. One command. The device downloads the Privycs Connect agent, authenticates with the gateway, receives its configuration, establishes the VPN tunnel, and registers itself for management.

From "bare machine" to "connected and managed" in under sixty seconds.

### What Happens Behind the Scenes

When that one command runs, here is the sequence:

1. **Download:** The install script fetches the Privycs Connect binary for the correct architecture
2. **Installation:** The binary is placed in the system path and made executable
3. **Enrollment:** The agent contacts the gateway and registers itself with an enrollment token
4. **Key Exchange:** WireGuard keys are generated locally and the public key is sent to the gateway
5. **Configuration:** The gateway responds with the VPN configuration (endpoint, allowed IPs, DNS)
6. **Connection:** The WireGuard interface is created and activated
7. **Service Registration:** A systemd service is created so the VPN starts automatically at boot
8. **Health Reporting:** The agent begins sending heartbeat and posture data to the gateway

The user pastes one command. Privycs does eight things. That is the kind of automation that makes the difference between a VPN that everyone uses and a VPN that nobody wants to deal with.

---

## Why Zero-Touch Matters

### Scale

When you have five devices, manual configuration is annoying but manageable. When you have fifty, it is a full day of work. When you have five hundred, it is impossible without automation.

Privycs Connect scales linearly. Whether you are enrolling one device or a hundred, the process is the same: paste the command, wait a minute, done.

### Consistency

Manual configuration introduces variance. One user sets the DNS wrong. Another forgets to enable the kill switch. A third uses an old configuration template. Every device is slightly different, and every difference is a potential support ticket or security gap.

With Privycs Connect, every device gets the exact same configuration. No variance. No "works on my machine."

### Speed

New employee starts Monday. They need VPN access. With a traditional VPN, this means:

1. Generate a configuration file
2. Send it securely to the employee
3. Walk them through importing it
4. Troubleshoot why it is not working
5. Fix the issue
6. Confirm connectivity

With Privycs Connect: send them the enrollment command. They paste it. They are done.

---

## NAT Traversal: It Just Works

Here is a problem that plagues every VPN deployment: NAT. Users are behind home routers, coffee shop networks, hotel Wi-Fi, and corporate firewalls. None of these environments are friendly to incoming VPN connections.

Privycs Connect handles this transparently:

- **Persistent keepalive** keeps the NAT mapping alive so the connection does not drop
- **Automatic reconnection** re-establishes the tunnel if the network changes
- **Endpoint roaming** handles IP address changes (switching from Wi-Fi to cellular)
- **UDP hole punching** works through most NAT configurations without special firewall rules

Users do not need to know what NAT traversal is. They do not need to configure port forwarding on their home router. The connection just works, regardless of the network they are on.

---

## Self-Update: Always Current, Never Manual

Software that does not update is software that becomes vulnerable. But asking users to manually update their VPN client is asking for trouble -- some will, most will not, and you will end up with a fleet of devices running six different versions.

Privycs Connect updates itself. When the gateway has a new version available, the agent downloads and installs it automatically. The process is:

1. The gateway pushes an update notification to connected agents
2. The agent downloads the new binary
3. The agent verifies the binary integrity
4. The agent replaces itself and restarts
5. The connection re-establishes with zero user interaction

No update prompts. No "remind me later." No version fragmentation. Every device runs the latest version, always.

### Rollback Safety

If an update fails (corrupted download, incompatible binary), the agent keeps the previous version and reports the failure to the gateway. The administrator sees which devices failed to update and can investigate.

---

## systemd Integration: VPN as Infrastructure

On Linux systems, Privycs Connect installs as a systemd service. This means:

- **Automatic start at boot:** The VPN connection is established before the user logs in
- **Automatic restart on failure:** If the process crashes, systemd restarts it
- **Clean shutdown:** The VPN disconnects gracefully when the system powers down
- **Logging:** Journal integration provides structured logs for troubleshooting
- **Resource management:** systemd controls memory and CPU limits

The VPN is not an application the user runs. It is a system service that is always present, like networking itself. Users do not think about it because they do not need to.

---

## Cross-Platform Support

Privycs Connect runs on the platforms your team actually uses:

### Linux

Full support across distributions. The install script detects the distribution and architecture, downloads the correct binary, and configures systemd. Works on Ubuntu, Debian, Fedora, CentOS, Arch, and others.

### macOS

Native support with launchd integration. The agent runs as a background service, starts at boot, and manages the WireGuard tunnel through the macOS network stack.

### Windows

Runs as a Windows service with automatic startup. Integrates with the Windows WireGuard driver for kernel-level tunnel performance.

The same enrollment command works on all platforms. The install script handles the platform-specific details.

---

## What the Gateway Sees

From the administrator's perspective, every enrolled device appears in the Privycs dashboard with:

- **Device identity:** Hostname, operating system, architecture
- **Connection status:** Online, offline, last seen timestamp
- **Network information:** Assigned VPN IP, public IP, connection latency
- **Posture data:** Firewall status, encryption status, OS version
- **Agent version:** Which version of Privycs Connect is running
- **Traffic metrics:** Bandwidth usage, connection duration

All of this is collected automatically. No manual inventory. No spreadsheet of "which device has which IP." The dashboard is the single source of truth.

---

## Enrollment Tokens: Controlled Access

You do not want anyone with the enrollment URL to join your network. Privycs uses enrollment tokens to control who can enroll:

- **Token generation:** Create tokens in the dashboard with optional expiration dates
- **Usage limits:** A token can be single-use or multi-use
- **Group assignment:** Tokens can automatically assign enrolled devices to groups
- **Revocation:** Disable a token instantly if it is compromised

The enrollment command includes the token. Without a valid token, enrollment fails. This gives you precise control over who can join your network, even with a self-service enrollment process.

---

## Comparison With Other Approaches

### Manual WireGuard Configuration

Generate keys, write configuration files, distribute them securely, hope users import them correctly. Works for five devices. Nightmarish at scale.

### Tailscale

Excellent zero-config experience, but SaaS-only. Your coordination server lives in Tailscale's infrastructure. Your device list is in their database. Your network topology is in their hands.

### OpenVPN Connect

Client-side configuration requires `.ovpn` profile files. Distribution is a solved problem (email, MDM, download portal) but still requires user interaction beyond a single command.

### Privycs Connect

Self-hosted, one-command enrollment, automatic updates, systemd integration, cross-platform. The zero-touch experience of Tailscale with the self-hosted sovereignty of running your own infrastructure.

---

## Deployment Scenarios

### The New Hire

IT sends the enrollment command in the welcome email. The employee pastes it on day one. VPN access is immediate. No ticket, no waiting, no configuration guide.

### The Contractor

Generate a time-limited enrollment token. Share the command with the contractor. Their device enrolls and gets access to the specific resources they need. When the contract ends, revoke the token and disconnect the device.

### The Server Fleet

Need VPN connectivity on twenty servers? Add the enrollment command to your provisioning script (Ansible, Terraform, cloud-init). Every server comes up with VPN connectivity already configured.

### The Remote Office

Ship a device to a new office location. It boots up, the Privycs Connect service starts, and the device is on the network. No on-site IT visit required.

---

## Getting Started

1. Generate an enrollment token in the Privycs dashboard
2. Copy the one-liner enrollment command
3. Paste it on the target device
4. The device appears in your dashboard within a minute
5. Repeat for every device that needs connectivity

That is the entire process. No configuration files to distribute. No keys to manage. No support calls.

VPN enrollment should be as simple as installing any other piece of software: one command, and it works. Privycs Connect makes that real.

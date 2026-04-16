# Put Your OpenClaw Behind a Shield: Why Your AI Agent Needs a VPN

OpenClaw is the fastest-growing self-hosted AI agent framework in 2026. Over 100,000 GitHub stars, integrations with WhatsApp, Telegram, Slack, and Discord, and the ability to execute shell commands, manage files, browse the web, clear your inbox, and automate your entire digital life. It is powerful, it is open source, and -- if exposed to the internet -- it is a target.

This article explains why running OpenClaw behind a Privycs shielded VPN tunnel is not optional paranoia but basic operational security, and how the Privycs.Connect desktop client makes the setup seamless.

---

## The problem: OpenClaw runs with your keys

Unlike a chatbot that just generates text, OpenClaw acts. It has access to your shell, your filesystem, your API tokens, your email credentials, and your messaging accounts. When you tell it "clean up my downloads folder" or "deploy the staging branch," it executes real commands with real consequences.

This means the OpenClaw management interface -- typically a web UI on port 3000 or 8080, plus API endpoints -- is not just another dashboard. It is a remote code execution endpoint. Anyone who reaches it can instruct your AI agent to:

- Read your SSH private keys and exfiltrate them
- Install a reverse shell or cryptominer
- Access your cloud provider credentials stored in environment variables
- Send messages as you on WhatsApp or Slack
- Delete files, modify databases, or destroy infrastructure

The February 2026 "ClawJacked" vulnerability demonstrated this was not theoretical. Researchers showed that a malicious OpenClaw skill (plugin) could hijack an exposed instance via prompt injection, exfiltrate secrets, and establish persistent access -- all without the user noticing.

---

## Why "bind to localhost" is not enough

The standard security advice for self-hosted OpenClaw is: bind the web interface to `127.0.0.1` so it is only accessible from the server itself. This works if you are sitting at the server's keyboard. It does not work when:

- You want to manage your AI agent from your laptop at a coffee shop
- Your team needs shared access to the same OpenClaw instance
- You are on your phone and need to check what your agent is doing
- You have multiple OpenClaw instances across different servers

The moment you need remote access, you face a choice: expose the port to the internet (dangerous), set up SSH tunneling every time (tedious), or use a reverse proxy with authentication (complex and still a public attack surface).

There is a fourth option: put OpenClaw behind a VPN, so the management interface is only reachable from inside the tunnel.

---

## The Privycs shielded setup

Privycs uses a concept called "shielded clients" -- VPN connections where all traffic is routed through an encrypted overlay network. A shielded client cannot be reached from the public internet. It can only communicate through the VPN tunnel, and the VPN gateway controls what traffic enters and exits.

Here is the architecture:

```mermaid
graph LR
    A[Laptop / Phone] -->|WireGuard Tunnel| B[Privycs Gateway]
    B -->|VPN Internal 10.x.x.x| C[OpenClaw :3000]
    C -->|Shielded Tunnel| B
    B -->|NAT / Filtered| D[Internet]
    H[Internet Scanner] -.-x|No Open Ports| C

    style A fill:#00cdab,color:#fff
    style B fill:#1e293b,color:#fff
    style C fill:#8b5cf6,color:#fff
    style D fill:#64748b,color:#fff
    style H fill:#ef4444,color:#fff
```

<div style="display:flex;flex-wrap:wrap;gap:12px;margin:8px 0 24px 0;font-size:13px">
<span style="display:inline-flex;align-items:center;gap:5px"><span style="width:14px;height:14px;border-radius:3px;background:#00cdab;display:inline-block"></span> Your Device (Privycs.Connect Client)</span>
<span style="display:inline-flex;align-items:center;gap:5px"><span style="width:14px;height:14px;border-radius:3px;background:#1e293b;display:inline-block"></span> Privycs Gateway (Access Control, DNS Filter, Audit)</span>
<span style="display:inline-flex;align-items:center;gap:5px"><span style="width:14px;height:14px;border-radius:3px;background:#8b5cf6;display:inline-block"></span> OpenClaw Server (only reachable via VPN, internet via tunnel)</span>
<span style="display:inline-flex;align-items:center;gap:5px"><span style="width:14px;height:14px;border-radius:3px;background:#64748b;display:inline-block"></span> Internet (via Gateway, DNS-filtered)</span>
<span style="display:inline-flex;align-items:center;gap:5px"><span style="width:14px;height:14px;border-radius:3px;background:#ef4444;display:inline-block"></span> External attacker (blocked)</span>
</div>

The OpenClaw server runs as a Privycs agent. Its web interface binds to the VPN IP address (e.g., `10.100.113.5`), not `0.0.0.0`. The server's public IP has no open ports for OpenClaw. The only way to reach the management interface is through the Privycs VPN tunnel.

---

## What you gain

### 1. Zero public attack surface

OpenClaw's web UI and API are invisible to port scanners, Shodan, and automated exploit tools. There is nothing to find because there is nothing listening on the public interface. The "ClawJacked" attack vector -- scanning for exposed OpenClaw instances -- simply does not apply.

### 2. Identity-based access control

Privycs assigns each VPN user a unique identity with certificate-based or EAP authentication. When Alice connects, he gets IP `10.100.113.2`. When Sarah connects, she gets `10.100.113.3`. The Privycs access control matrix can restrict who reaches the OpenClaw port:

| User | OpenClaw Access | Internet Access | Internal Network |
|------|----------------|-----------------|------------------|
| Alice (Admin) | Allow | Allow | Allow |
| Sarah (Developer) | Allow | Allow | Deny |
| Guest | Deny | Allow | Deny |

This is granular, per-user network access control -- not just "is the VPN connected or not."

### 3. Encrypted transit everywhere

All traffic between your device and the OpenClaw server is encrypted by the VPN tunnel. This includes:

- The web management interface (even if OpenClaw itself uses HTTP, not HTTPS)
- API calls from scripts or automation tools
- WebSocket connections for real-time agent updates
- File transfers to and from the agent

You do not need to configure TLS certificates for OpenClaw itself. The VPN provides the encryption layer.

### 4. DNS-based threat filtering

Privycs routes DNS queries through its internal DNS infrastructure with domain-based filtering. If your OpenClaw agent tries to reach a known malicious domain (because a prompt injection told it to), the DNS query is blocked before the connection is established. This is a defense-in-depth layer that catches attacks the agent itself cannot detect.

### 5. Full audit trail

Every connection to the OpenClaw server is logged by the Privycs gateway: who connected, when, how much data was transferred, and how long the session lasted. Combined with OpenClaw's own logging, you get a complete picture of who instructed the agent to do what.

### 6. Multi-protocol flexibility

The Privycs.Connect desktop client supports WireGuard, OpenVPN, and IPSec. If your corporate firewall blocks UDP (which WireGuard uses), you switch to OpenVPN over TCP port 443 -- which looks like regular HTTPS traffic. Your OpenClaw access works from any network.

---

## Setting it up: step by step

### Step 1: Install the Privycs agent on your OpenClaw server

```bash
# Download and install the agent
curl -sSL https://app.privycs.com/downloads/agent-linux-amd64 -o /usr/local/bin/privycs-agent
chmod +x /usr/local/bin/privycs-agent

# Configure and start
privycs-agent --enroll --gateway gateway.yourdomain.com --token YOUR_ENROLLMENT_TOKEN
```

The agent establishes a persistent WebSocket connection to your Privycs gateway. No inbound firewall rules needed.

### Step 2: Create a shielded VPN interface

In the Privycs dashboard, create a WireGuard interface with role "Overlay Clients" (shielded). This ensures:

- All client traffic routes through the VPN
- Network access control rules apply
- DNS queries are filtered through the internal DNS

### Step 3: Bind OpenClaw to the VPN IP

In your OpenClaw configuration (typically `config.yaml` or `.env`):

```yaml
# Instead of 0.0.0.0:3000 (dangerous!)
HOST: 10.100.113.5
PORT: 3000
```

Or with Docker:

```yaml
services:
  openclaw:
    ports:
      - "10.100.113.5:3000:3000"   # VPN IP only
    # NOT: "0.0.0.0:3000:3000"     # Never bind to all interfaces
```

### Step 4: Install Privycs.Connect on your devices

Download the Privycs.Connect desktop client for Windows, macOS, or Linux. Enter your API key, and the client automatically downloads the VPN configuration for all available protocols.

### Step 5: Connect and access

Connect the VPN tunnel. Open `http://10.100.113.5:3000` in your browser. You are now accessing OpenClaw through an encrypted, authenticated, access-controlled tunnel.

---

## What about mobile access?

Privycs supports native IPSec/IKEv2 profiles for iOS and Android. The gateway generates `.mobileconfig` profiles (iOS) and `.sswan` profiles (Android) that include:

- VPN tunnel configuration with certificate-based authentication
- DNS settings pointing to the VPN's internal DNS
- "Connect on Demand" rules so the VPN activates automatically on untrusted WiFi

Once installed, your phone connects to the VPN automatically when you leave your home WiFi. OpenClaw is accessible from your phone's browser without any manual VPN toggling.

---

## Multiple OpenClaw instances

If you run several OpenClaw instances (personal assistant, code agent, data analysis agent), each can run on a different Privycs agent with its own VPN IP:

| Instance | Server | VPN IP | Access |
|----------|--------|--------|--------|
| Personal Assistant | home-server | 10.100.113.5 | Alice only |
| Code Agent | dev-server | 10.100.114.3 | Dev team |
| Data Analyst | gpu-server | 10.100.115.2 | Analytics team |

Each instance has independent access control rules. The personal assistant is accessible only to you. The code agent is shared with the development team. The data analyst is restricted to the analytics group.

---

## The cost of not doing this

Self-hosted AI agents are a new category of infrastructure with unique risks:

- **Traditional web apps** have limited capabilities. A compromised WordPress site can serve malware but cannot SSH into your other servers.
- **AI agents** have broad capabilities by design. A compromised OpenClaw instance can do everything you authorized it to do -- and more.

The attack surface of an exposed AI agent is fundamentally larger than a traditional web application because the agent is designed to act on instructions. A prompt injection is not just a data leak -- it is a command injection with access to your entire digital life.

Putting OpenClaw behind a Privycs shielded tunnel reduces this attack surface to zero for external attackers. The only people who can instruct your agent are the ones who are authenticated, authorized, and connected through the VPN.

---

## Summary

| Without VPN | With Privycs Shield |
|-------------|-------------------|
| OpenClaw port exposed to internet | OpenClaw only reachable via VPN tunnel |
| Anyone can attempt access | Certificate-based authentication required |
| Port scanners find your instance | Zero public attack surface |
| HTTP traffic unencrypted | All traffic encrypted by VPN |
| No per-user access control | Granular access matrix per user |
| No DNS filtering | Domain-based threat filtering |
| No audit trail of remote access | Full connection logging |
| Single protocol, manual config | Multi-protocol, auto-config via Privycs.Connect |

OpenClaw is too powerful to leave unprotected. The Privycs.Connect client and the shielded VPN architecture make protection seamless: install the client, connect, access your AI agent. No SSH tunnels, no reverse proxies, no exposed ports.

Your AI agent works for you. Make sure it only works for you.

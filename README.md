# Privycs - Enterprise VPN Management Platform

Self-hosted, multi-protocol VPN management with built-in threat detection, privacy overlay routing, browser-based access, and Zero Trust compliance.

## Features

- **Multi-Protocol VPN** -- WireGuard, OpenVPN, and IPSec/IKEv2 from one dashboard
- **Privacy Overlay** -- Route client traffic through VPN providers in isolated network namespaces
- **Threat Detection** -- CrowdSec + Suricata IDS/IPS, deployed and managed from the UI
- **Zero Trust** -- Device posture checks, traffic flow logging, compliance enforcement
- **Browser Access** -- Reverse proxy for internal resources with Cloudflare DNS and wildcard TLS
- **Site-to-Site** -- One-click VPN tunnels between sites with automatic key exchange
- **Real-Time Monitoring** -- Per-site dashboards, 4-tier data retention, Prometheus metrics
- **Connect Client** -- Zero-touch VPN client with one-liner enrollment and self-update

## Quick Install

```bash
curl -sL https://www.privycs.com/downloads/install.sh | sudo bash
```

The installer supports Debian 12+, Ubuntu 22.04+, RHEL 9+, CentOS Stream 9+, and Rocky 9+. It handles all dependencies, database setup, nginx configuration, SSL certificates, and service creation.

## Architecture

```
Browser (Vue 3 SPA)
    |
    v
Gateway (Go binary) <---> PostgreSQL
    |
    +-- TLS WebSocket --> Agent A (WireGuard + CrowdSec)
    +-- TLS WebSocket --> Agent B (OpenVPN + Suricata)
    +-- TLS WebSocket --> Agent C (IPSec + CrowdSec)
```

- **Gateway**: Central API server, WebSocket hub, background workers, frontend serving
- **Agent**: Lightweight binary per VPN site, manages local VPN/DNS/firewall/security
- **Connect Client**: Zero-touch VPN client for end-user devices

## Technology Stack

| Component | Technology |
|-----------|-----------|
| Backend | Go 1.24+, gorilla/mux, gorilla/websocket, PostgreSQL 16+ |
| Agent | Go (static binary), WireGuard, OpenVPN, strongSwan, iptables, CoreDNS |
| Frontend | Vue 3.4+, TypeScript, Tailwind CSS, HeadlessUI, ECharts |
| Security | CrowdSec, Suricata, Let's Encrypt, bcrypt, AES-256-GCM |

## Downloads

All binaries available at [www.privycs.com/downloads/](https://www.privycs.com/downloads/):

| Package | Formats |
|---------|---------|
| Gateway | .deb, .rpm, .tar.gz (linux/amd64, linux/arm64) |
| Agent | .deb, .rpm, .tar.gz (linux/amd64, linux/arm64) |
| Connect Client | Binary, .tar.gz, .zip (linux, macOS, Windows, amd64/arm64) |
| Frontend | .tar.gz |

## Documentation

- **Admin Guide**: [www.privycs.com/docs/overview](https://www.privycs.com/docs/overview)
- **Technical Guide**: [www.privycs.com/docs/tech-architecture](https://www.privycs.com/docs/tech-architecture)
- **API Reference**: [www.privycs.com/docs/api-authentication](https://www.privycs.com/docs/api-authentication)

## Build from Source

```bash
# Prerequisites: Go 1.24+, Node.js 18+, PostgreSQL 16+

# Build binaries
make gateway          # Gateway binary
make agent            # Agent binary
make privycs-connect  # Connect client (native platform)
make privycs-connect-release  # Cross-compile all platforms

# Deploy frontend
./deploy-frontend.sh

# Start services
./privycs-start.sh

# Stop services
./privycs-stop.sh
```

## Security

- Secrets managed via environment variables (`/etc/privycs/secrets.env`)
- WebSocket origin validation against configured CORS origins
- httpOnly cookies for browser authentication with CSRF protection
- Database connections encrypted (SSL required)
- Gateway bound to localhost (nginx handles external TLS)
- Per-IP rate limiting on authentication endpoints
- Content Security Policy headers

## License

Privycs is licensed under the **Elastic License 2.0 with a supplemental term**.
The full text is in [LICENSE](LICENSE).

In short:

- **Free to use, for anyone, including companies of any size**, for internal and
  commercial purposes, with no fee and no user limit.
- **You may not offer it as a hosted or managed service** to third parties
  (Elastic License 2.0).
- **You may not sell it or distribute it for a fee** — on its own, as part of
  another product, or preinstalled on hardware (supplemental term).
- **You may charge for your own services around it** — installation,
  integration, operation on infrastructure the customer controls, training,
  support — as long as the software itself is supplied free of charge.

Third-party components and their attributions are listed in [NOTICE](NOTICE).

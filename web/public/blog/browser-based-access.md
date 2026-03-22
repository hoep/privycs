# No VPN Client? No Problem. Browser-Based Access to Internal Applications

There is a moment every IT team dreads: a contractor, a partner, or a new employee needs access to an internal web application, and they are not on a managed device. They cannot install a VPN client. They might be on a Chromebook, a locked-down corporate laptop, or a tablet borrowed from someone else.

Do you email them a VPN configuration file and hope for the best? Do you expose the application to the public internet? Do you set up a jump host and teach them SSH port forwarding?

Or do you give them a URL that just works?

Privycs Web Access makes internal web applications accessible through a browser -- no VPN client, no special software, no port forwarding. Just a URL, authentication, and you are in.

---

## How Web Access Works

At its core, Web Access is a reverse proxy with built-in authentication. But calling it "just a reverse proxy" is like calling a smartphone "just a phone." The integration with the rest of the Privycs platform is what makes it powerful.

### The Flow

1. An administrator defines a web access target: the internal application's address and port
2. Privycs assigns a subdomain (e.g., `app-name.yourdomain.com`)
3. Cloudflare DNS records are created automatically via API
4. A wildcard TLS certificate covers all subdomains
5. The reverse proxy routes authenticated traffic to the internal application
6. Users open the URL in any browser and authenticate through Privycs

No client installation. No network configuration. No firewall rule changes on the user's side.

### What Users See

A user navigates to `grafana.vpn.yourdomain.com` in their browser. They see the Privycs login page. After authenticating, they are seamlessly proxied to the internal Grafana instance. The experience is indistinguishable from accessing a public website.

The internal application does not need to know anything about Privycs. It receives normal HTTP requests on its normal port. No modifications required.

---

## The Magic of DNS Automation

Manual DNS management is tedious and error-prone. Add a new application? Create a DNS record. Remove one? Delete the record. Forget to do either? Broken access or dangling records.

Privycs automates this entirely through the Cloudflare API:

- **Add a web access target** -- DNS record is created automatically
- **Remove a web access target** -- DNS record is cleaned up
- **Change the configuration** -- DNS updates in real time

You configure your Cloudflare API credentials once. After that, DNS is invisible. It just works.

### Wildcard TLS

Instead of provisioning individual certificates for each subdomain, Privycs uses wildcard TLS certificates. One certificate covers `*.vpn.yourdomain.com`, meaning:

- New applications get HTTPS instantly -- no certificate provisioning delay
- Certificate renewal happens once, not per-application
- No certificate management overhead as you add more web access targets

The certificates are provisioned and renewed automatically via Let's Encrypt with DNS-01 challenge validation through Cloudflare.

---

## Cross-Subdomain Authentication

Here is a problem that most reverse proxy solutions handle poorly: you have five internal applications, each on their own subdomain. Without shared authentication, users log in five times.

Privycs solves this with cross-subdomain authentication cookies. Log in once on any web access subdomain, and your session is valid across all of them.

Navigate from `grafana.vpn.yourdomain.com` to `wiki.vpn.yourdomain.com` to `jenkins.vpn.yourdomain.com` -- no additional login prompts. One authentication, access to everything you are authorized for.

This works because all web access subdomains share a common parent domain, and the authentication cookie is scoped to that parent. Secure, seamless, and standards-compliant.

---

## What You Can Expose

Web Access works with any HTTP or HTTPS application. If it runs in a browser, you can put it behind Web Access:

### Common Use Cases

- **Monitoring dashboards:** Grafana, Kibana, Prometheus, Zabbix
- **Development tools:** GitLab, Jenkins, SonarQube, Nexus
- **Documentation:** Wikis, knowledge bases, internal docs sites
- **Administration interfaces:** Database admin panels, server management UIs
- **Business applications:** Internal portals, CRM systems, ticketing tools
- **IoT and device management:** Router interfaces, NAS panels, smart home dashboards

### What About Non-Web Applications?

Web Access is specifically for HTTP/HTTPS applications. For RDP, SSH, database connections, or other protocols, you still need a VPN connection. But for the ever-growing number of applications that are web-based, Web Access eliminates the need for a VPN client entirely.

---

## Health Monitoring

Exposing an application is only useful if the application is actually running. Privycs monitors the health of every web access target:

- **Periodic health checks:** HTTP requests to verify the backend is responding
- **Status indicators:** Green (healthy), yellow (degraded), red (down)
- **Response time tracking:** See if an application is getting slower over time
- **Automatic notifications:** Get alerted when a backend goes down
- **Dashboard overview:** All web access targets and their health status at a glance

When a backend is down, Privycs shows a friendly error page to users instead of a cryptic timeout. This is a small thing, but it makes a big difference in user experience.

---

## Security Model

"Exposing internal applications to the internet" sounds scary. Here is why it is not:

### Authentication First

Every request hits the Privycs authentication layer before it reaches the backend application. There is no path to the internal application that bypasses authentication. Unlike a traditional reverse proxy where you might forget to add auth to a new location block, Privycs enforces authentication by default.

### No Direct Exposure

The internal application still listens only on its internal address. It is not bound to a public IP. It is not exposed through a firewall rule. The only path from the internet to the application goes through the Privycs reverse proxy.

### TLS Everywhere

All traffic between the user's browser and Privycs is encrypted with TLS. The wildcard certificate ensures there are no "HTTP only" gaps.

### Access Control

Not every authenticated user should see every application. Privycs lets you control which users or groups can access which web access targets. An intern does not need access to the production database admin panel.

### Audit Trail

Every access is logged. Who accessed what application, when, from which IP. This is not just for security -- it is for compliance. When an auditor asks "who had access to the financial reporting system," you have the answer.

---

## Comparison With Alternatives

### Traditional VPN

- Requires client installation on every device
- All-or-nothing network access (without micro-segmentation)
- Works for all protocols, not just web
- Higher friction for temporary or external users

### Cloudflare Access / Zscaler ZPA

- SaaS dependency (your traffic routes through their infrastructure)
- Per-user pricing that scales expensively
- Vendor lock-in
- Excellent for large enterprises with dedicated security teams

### Nginx/Traefik Reverse Proxy (DIY)

- Requires manual configuration for each application
- DNS management is manual
- Certificate management is manual
- Authentication integration is a custom project
- No health monitoring out of the box

### Privycs Web Access

- Self-hosted (your infrastructure, your data)
- Automated DNS and certificate management
- Built-in authentication with cross-subdomain SSO
- Health monitoring included
- Integrated with the rest of your VPN infrastructure
- No per-user licensing

---

## Setting It Up

### Prerequisites

- A domain name pointed at your Privycs server
- Cloudflare API credentials for DNS automation
- A wildcard TLS certificate (Privycs can provision this automatically)

### Adding a Web Access Target

1. Open the Privycs dashboard
2. Navigate to Web Access
3. Click "Add Target"
4. Enter the application name, internal address, and port
5. Privycs creates the DNS record, configures the proxy, and starts health checks
6. Share the URL with your users

That is it. Five steps from "this application is internal-only" to "anyone with the right credentials can access it from any browser."

---

## When to Use Web Access vs. VPN

**Use Web Access when:**
- Users need access to specific web applications
- Users cannot or should not install VPN software
- Access is temporary (contractors, partners, auditors)
- You want per-application access control instead of network-level access

**Use a full VPN connection when:**
- Users need access to non-web resources (RDP, SSH, databases)
- Users need full network-level access to internal subnets
- Low-latency access is critical (real-time applications)
- You need to route all traffic through the VPN (privacy/compliance)

The best part: these are not mutually exclusive. Full-time employees can use the VPN client for everything. Contractors get Web Access URLs for the specific applications they need. Both managed from the same platform.

---

## The Bottom Line

Every web application behind a VPN is a friction point. Every friction point is a support ticket, a delayed project, or a workaround that introduces security risk.

Web Access removes the friction without removing the security. Your applications stay internal. Access stays controlled. And your users get a URL that just works.

No client. No configuration. No compromise.

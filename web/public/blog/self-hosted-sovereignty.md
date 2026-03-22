# Self-Hosted VPN: Why Data Sovereignty Is Not Optional

Every time you use a SaaS VPN service, your network topology lives on someone else's server. Your user list, your device inventory, your traffic metadata -- all of it sits in a database you do not control, in a data center you have never visited, governed by terms of service you probably did not read.

For some organizations, this is acceptable. For many, it should not be.

Privycs is self-hosted by design. Your data stays on your infrastructure. Your keys are generated on your hardware. Your traffic never touches a third-party coordination server. This is not a feature. It is a fundamental architecture decision.

---

## What "Self-Hosted" Actually Means

When we say Privycs is self-hosted, we mean everything runs on your infrastructure:

- **The gateway server** that coordinates your VPN network
- **The database** that stores user accounts, configurations, and logs
- **The web dashboard** you use to manage everything
- **The agent software** on your VPN endpoints
- **The certificate authority** that issues your TLS and VPN certificates
- **The DNS configuration** that resolves your internal domains

There is no "phone home" to a Privycs cloud service. No telemetry. No license server that must be reachable for the software to work. If your internet connection goes down, your VPN continues to function because the entire control plane is local.

---

## The Problem With SaaS VPN

SaaS VPN platforms are convenient. You sign up, install an agent, and things mostly work. But convenience comes with trade-offs that are easy to overlook until they matter.

### Your Network Topology Is Their Data

When you use a SaaS VPN coordination service, the provider knows:

- Every device on your network
- Every user and their authentication credentials (or at least the hashes)
- Which devices are online and when
- The IP addresses of all your endpoints
- Your network subnets and routing configuration
- Your DNS configuration and internal domain names

This is not paranoia. This is the data the service needs to function. The question is whether you are comfortable with a third party having it.

### Jurisdiction and Legal Exposure

Your SaaS provider is incorporated somewhere. That somewhere has laws about data access, lawful intercept, and government requests. If your provider is in the US, your data is subject to US legal process. If they are in the EU, GDPR applies (which is good for you, usually). If they are in a Five Eyes country, intelligence sharing agreements may apply.

When your VPN infrastructure is self-hosted, it is subject to the laws of your jurisdiction and only your jurisdiction. You control what data exists, where it is stored, and who can access it.

### Vendor Lock-In

Every SaaS platform wants to make leaving difficult. Proprietary protocols, custom client software, non-exportable configurations -- these are not bugs, they are business models.

With Privycs, your VPN runs on standard protocols (WireGuard, OpenVPN, IPSec). Your configurations are standard format files. Your data is in a PostgreSQL database you can query, backup, and migrate as you see fit. There is nothing proprietary keeping you locked in.

### Pricing That Scales Against You

SaaS VPN pricing typically follows a per-user or per-device model. Ten users? Affordable. A hundred? Getting expensive. A thousand? You are now paying more per year than the hardware costs to run your own infrastructure.

The math always catches up:

| Users | Typical SaaS VPN (per year) | Self-Hosted Privycs (per year) |
|---|---|---|
| 10 | $600 - $1,200 | Server cost only |
| 50 | $3,000 - $6,000 | Server cost only |
| 100 | $6,000 - $12,000 | Server cost only |
| 500 | $30,000 - $60,000 | Server cost only |

The self-hosted cost is your server. A basic VPS capable of running Privycs for a hundred users costs $10-20 per month. For five hundred users, maybe $50-100 per month. The software itself has no per-user fees.

### Availability Dependency

When your SaaS VPN provider has an outage -- and they will -- your VPN stops working. Not because your server is down. Not because your network has a problem. Because someone else's infrastructure failed, and you have no control over the timeline for resolution.

Self-hosted means your uptime is your responsibility. That sounds like a burden until you realize it also means your uptime is under your control. You can provision redundancy. You can control maintenance windows. You can fix problems immediately instead of waiting for a support ticket to be triaged.

---

## Data Sovereignty: More Than a Buzzword

Data sovereignty means your data is subject only to your authority. In practice, this means:

### You Control the Data Lifecycle

- **Creation:** You decide what data is collected and stored
- **Storage:** You decide where it lives (which server, which country, which data center)
- **Access:** You decide who can see it (your admins, nobody else)
- **Retention:** You decide how long it is kept
- **Deletion:** You decide when it is destroyed, and you can verify it is actually gone

With a SaaS provider, you control none of these. You can request deletion, but can you verify it? Can you verify it was not backed up to a tape archive in a different jurisdiction?

### Compliance Without Compromise

GDPR, HIPAA, SOC 2, ISO 27001 -- these frameworks all have requirements about data location, access control, and processing. When your VPN infrastructure is self-hosted:

- Data residency requirements are trivially met (the data is where you put it)
- Access control is enforced by your infrastructure (not by trust in a vendor)
- Audit logs are under your control (not behind an API with rate limits)
- Data processing agreements are unnecessary (you are the processor and the controller)

### Regulatory Independence

Regulations change. Governments change. A provider that is safe today may not be tomorrow. Self-hosting insulates you from regulatory changes in the provider's jurisdiction because the only jurisdiction that matters is yours.

---

## Single Command Installation

Self-hosted does not have to mean complicated. Privycs installs with a single command:

```
curl -s https://get.privycs.com/install | sudo bash
```

This installs the Privycs gateway, sets up the database, configures the web dashboard, and starts all services. You are ready to create your first VPN interface within minutes.

No Docker compose files to customize. No Kubernetes manifests to deploy. No twelve-step installation guide. One command, and you have a fully functional VPN management platform.

### What the Installer Does

1. Detects your operating system and architecture
2. Installs system dependencies (WireGuard, database, etc.)
3. Downloads the Privycs gateway binary
4. Creates the database schema
5. Generates TLS certificates for the dashboard
6. Configures systemd services
7. Starts everything
8. Prints the dashboard URL and initial credentials

### System Requirements

Privycs is designed to run on modest hardware:

- **Minimum:** 1 CPU core, 1 GB RAM, 10 GB disk
- **Recommended:** 2 CPU cores, 2 GB RAM, 20 GB disk
- **Operating System:** Ubuntu 22.04+, Debian 12+, or any modern Linux distribution
- **Network:** A public IP address (or NAT with port forwarding for the VPN port)

A $5/month VPS can run Privycs for a small team. A $20/month server handles hundreds of users comfortably.

---

## Full Control: What You Can Do That SaaS Users Cannot

### Custom DNS Configuration

Run your own DNS resolver. Configure split DNS. Add custom domains. Block malicious domains. All of this is configured on your server, not through a vendor's limited API.

### Custom Firewall Rules

Write iptables rules that match your exact security requirements. Not "the firewall rules the vendor supports" -- the firewall rules you need.

### Custom Integrations

Privycs exposes a REST API. Integrate it with your existing infrastructure: your identity provider, your monitoring stack, your ticketing system, your automation scripts.

### Custom Backup Strategy

Back up the database however you want. Replicate it wherever you want. Test restores whenever you want. Your disaster recovery plan is not limited by a vendor's backup features.

### Audit Everything

Every database query, every log entry, every configuration change is on your server. Audit tools you already use (OSSEC, Wazuh, Auditd) can monitor your VPN infrastructure the same way they monitor everything else.

---

## The Objections, Addressed

### "Self-hosted means I have to maintain it"

Yes. You need to keep the server patched and running. But Privycs is a single binary with a database. It is not a distributed microservices nightmare. Updates are a single command. Backups are a database dump. This is the same level of maintenance as any other server you run.

### "What about high availability?"

Run two Privycs gateways behind a load balancer. The database can be replicated using standard PostgreSQL replication. This is not more complex than making any other service highly available.

### "We do not have the expertise"

If your organization runs any servers at all -- a web server, a database, a file server -- you have the expertise to run Privycs. The operational overhead is minimal.

### "SaaS providers have better security"

Maybe. But their security protects their infrastructure from external threats. It does not protect your data from them. Self-hosting means your security protects your data from everyone, including the software vendor.

---

## Who Should Self-Host

### Organizations That Handle Sensitive Data

Healthcare, finance, legal, government -- if your data is sensitive, your VPN metadata is sensitive too. Self-host it.

### Organizations in Regulated Industries

If compliance frameworks dictate where your data lives and who can access it, self-hosting is the path of least resistance.

### Organizations That Value Independence

If you have been burned by a SaaS provider changing pricing, changing terms, or shutting down, self-hosting eliminates that risk.

### Organizations That Want to Control Costs

If your per-user VPN costs are growing faster than your headcount, self-hosting flattens that curve to near-zero marginal cost per user.

### Privacy-Conscious Organizations

If your mission involves privacy -- for your users, your customers, or your stakeholders -- your VPN infrastructure should practice what you preach.

---

## Getting Started

1. Provision a server (any Linux VPS will do)
2. Run the installation command
3. Open the dashboard URL
4. Create your first VPN interface
5. Enroll your first device

Total time: under fifteen minutes. Total ongoing cost: whatever your server costs. Total data shared with third parties: zero.

Your network. Your data. Your infrastructure. Your rules.

That is not a marketing slogan. That is the architecture.

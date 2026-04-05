# Wildcard TLS and Cloudflare DNS: Exposing Internal Services Without a VPN Client

Your team uses GitLab, Grafana, Prometheus, and a dozen internal tools. Everyone accesses them through the VPN. But contractors, mobile devices, and quick demos make the VPN a bottleneck -- not everyone can install a VPN client, and not every access pattern justifies a full tunnel.

Privycs Web Access exposes internal services through the browser with automatic TLS, Cloudflare DNS integration, and cross-subdomain authentication. No VPN client needed. Each service gets its own subdomain with a wildcard certificate, authenticated through the same Privycs login.

---

## The Architecture

```
User's Browser
    → https://gitlab.internal.example.com
    → Cloudflare DNS → Your Privycs Agent (public IP)
    → Agent reverse proxy (authenticated)
    → Internal GitLab (10.50.0.10:80)
```

The user never connects to a VPN. They open a URL in their browser. DNS resolves to your agent's public IP. The agent's reverse proxy checks authentication, then forwards the request to the internal service.

---

## Setting Up Web Access

### Step 1: Configure Your Domain

You need a domain (or subdomain) that you can point to your Privycs agent. For example:

- **Base domain**: `internal.example.com`
- **Services**: `gitlab.internal.example.com`, `grafana.internal.example.com`

### Step 2: Cloudflare DNS Integration

Privycs integrates with the Cloudflare API to create and manage DNS records automatically:

1. Navigate to **Settings** > **Web Access** > **DNS Provider**
2. Enter your **Cloudflare API Token** (scoped to DNS edit for your zone)
3. Enter your **Zone ID**
4. Privycs verifies the connection

Once configured, adding a new web access service automatically creates the DNS record in Cloudflare. Removing a service removes the record. No manual DNS management.

### Step 3: Wildcard TLS Certificate

Privycs uses Let's Encrypt to issue a wildcard certificate for your base domain:

1. Navigate to **Settings** > **SSL Configuration**
2. Click **Request Wildcard Certificate**
3. Enter your base domain: `*.internal.example.com`
4. Privycs uses the Cloudflare DNS-01 challenge to prove domain ownership
5. Let's Encrypt issues the certificate
6. Automatic renewal runs every 60 days

The DNS-01 challenge works even if your server is not publicly accessible on port 80 -- it validates through a TXT record in Cloudflare DNS, not an HTTP request.

**Why wildcard?** Each new service gets its own subdomain. Without a wildcard certificate, you would need to request a new certificate for every service. With a wildcard, `*.internal.example.com` covers any subdomain automatically.

### Step 4: Add a Service

1. Navigate to **Web Access** > **Services**
2. Click **Add Service**
3. Configure:

| Field | Example | Description |
|-------|---------|-------------|
| **Subdomain** | `gitlab` | Creates `gitlab.internal.example.com` |
| **Target** | `10.50.0.10:80` | Internal IP and port of the service |
| **Protocol** | HTTP | HTTP or HTTPS for the backend connection |
| **Authentication** | Required | Require Privycs login to access |
| **Allowed Roles** | Admin, User | Which roles can access this service |

4. Click **Save**
5. Privycs automatically:
   - Creates the Cloudflare DNS A record pointing to your agent
   - Configures the reverse proxy with the wildcard TLS certificate
   - Sets up authentication middleware

The service is accessible within seconds at `https://gitlab.internal.example.com`.

---

## Authentication Flow

When a user visits `https://gitlab.internal.example.com`:

1. The reverse proxy checks for a valid session cookie
2. If no valid session: redirect to `https://auth.internal.example.com/login`
3. User logs in (password, OAuth SSO, or passkey -- same as the Privycs dashboard)
4. A session cookie is set for `*.internal.example.com` (cross-subdomain)
5. User is redirected back to the original service
6. The reverse proxy validates the cookie and forwards the request

### Cross-Subdomain Sessions

The session cookie is set on the base domain (`.internal.example.com`), so a single login grants access to all services under that domain. Log into GitLab, and Grafana is already authenticated.

### Role-Based Access

Each service can restrict access by role:

- **GitLab**: Admins and developers only
- **Grafana**: Admins, developers, and read-only observers
- **Prometheus**: Admins only
- **Company Wiki**: All authenticated users

A user with the "observer" role can access Grafana but gets a 403 on GitLab. The role check happens at the reverse proxy layer, before the request reaches the backend service.

---

## Certificate Management

### Automatic Renewal

Privycs monitors certificate expiry and renews automatically:

- **60 days before expiry**: Renewal attempted via Cloudflare DNS-01 challenge
- **30 days before expiry**: Warning notification if renewal failed
- **7 days before expiry**: Critical alert
- **On renewal**: New certificate deployed to all reverse proxy instances immediately

### Certificate Chain

The full certificate chain is configured automatically:

```
Let's Encrypt Root (ISRG Root X1)
    → Let's Encrypt Intermediate (R3 or E1)
        → Your wildcard certificate (*.internal.example.com)
```

Older clients that do not trust ISRG Root X1 directly still work because the intermediate certificate cross-signs back to the trusted IdenTrust DST Root CA X3.

---

## Compared to Alternatives

### vs Cloudflare Tunnel

Cloudflare Tunnel (formerly Argo Tunnel) proxies traffic through Cloudflare's network. Your internal services are accessible through Cloudflare, but all traffic passes through their infrastructure.

| Feature | Privycs Web Access | Cloudflare Tunnel |
|---------|-------------------|-------------------|
| **Traffic path** | Direct to your server | Through Cloudflare network |
| **Data sovereignty** | All traffic on your infrastructure | Traffic processed by Cloudflare |
| **Authentication** | Privycs (OAuth, passkey, TOTP) | Cloudflare Access (separate product) |
| **DNS management** | Automatic via Cloudflare API | Automatic via Cloudflare |
| **TLS termination** | On your server | At Cloudflare edge |
| **Cost** | Free (you run the server) | Free tier available, paid for advanced |
| **Latency** | Single hop to your server | Through Cloudflare PoP |

Privycs Web Access keeps traffic direct. Cloudflare Tunnel adds a proxy layer but does not require a public IP on your server.

### vs nginx/Caddy Manual Setup

You can set up nginx or Caddy with Let's Encrypt and handle authentication yourself. Privycs automates what would otherwise be:

- Manual DNS record creation for each service
- Manual Let's Encrypt certificate management
- Custom authentication middleware development
- Manual session management across subdomains
- Manual role-based access control
- No integration with your VPN user database

Privycs does all of this through the dashboard. Add a service, it works in seconds.

---

## Security Considerations

### Exposure Surface

Web Access exposes internal services to the internet (authenticated, but reachable). Consider:

- **Only expose services that need browser access.** If a service is only used by VPN-connected users, keep it on the VPN.
- **Use role restrictions.** Not every user needs access to every service.
- **Monitor access logs.** Privycs logs every authenticated access with user, service, timestamp, and source IP.
- **Enable MFA.** Require a second factor for web access authentication, especially for sensitive services.

### Headers and Backend Trust

The reverse proxy adds headers that the backend can use for access decisions:

```
X-Forwarded-For: [client IP]
X-Forwarded-User: [authenticated username]
X-Forwarded-Email: [authenticated email]
X-Forwarded-Groups: [user roles]
```

Backend services can use these headers for additional authorization. GitLab, for example, can map the `X-Forwarded-Email` header to a GitLab user for transparent SSO.

**Important**: Ensure your backend services only accept these headers from the reverse proxy, not from arbitrary clients. Configure the backend to trust forwarded headers only from the agent's internal IP.

---

## Practical Example: Full Setup in 5 Minutes

You have three internal services and want browser access for your team:

1. **Cloudflare API**: Enter token and zone ID in Settings > Web Access > DNS Provider
2. **Wildcard cert**: Request `*.internal.example.com` in Settings > SSL Configuration
3. **Add GitLab**: Subdomain `gitlab`, target `10.50.0.10:80`, auth required, roles: admin+dev
4. **Add Grafana**: Subdomain `grafana`, target `10.50.0.20:3000`, auth required, roles: all
5. **Add Wiki**: Subdomain `wiki`, target `10.50.0.30:8080`, auth required, roles: all

Three services, three DNS records created automatically, one wildcard certificate, unified authentication. Your team opens a URL and logs in once. No VPN client, no port forwarding, no manual certificate management.

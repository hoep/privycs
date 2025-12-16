# Privycs Tunnels - Cloudflare Tunnel Alternative

**Version:** 1.0.0
**Datum:** 16. Dezember 2025
**Status:** Konzeptphase

---

## Executive Summary

Privycs Tunnels ermoeglicht es Kunden, interne Services (wie Home Assistant, NAS, lokale Webserver) sicher ueber das Internet erreichbar zu machen - ohne Port-Forwarding, ohne oeffentliche IP-Adresse, ohne komplexe Firewall-Konfiguration.

**Kernprinzip:** Der Privycs-Server fungiert als zentraler Reverse Proxy (nginx), waehrend Kunden-Services ueber bestehende WireGuard/OpenVPN-Tunnel erreichbar gemacht werden.

---

## Architektur-Uebersicht

```
                                    INTERNET
                                        |
                                        v
                        +-------------------------------+
                        |     DNS Provider API          |
                        |  (Cloudflare/Route53/DO)      |
                        +-------------------------------+
                                        |
                            homeassistant.kunde.com
                            nas.kunde.com
                                        |
                                        v
+------------------+            +------------------+
|   Let's Encrypt  |  <------>  |  Privycs Server  |
|   (ACME/DNS-01)  |            |                  |
+------------------+            |  +------------+  |
                                |  |   nginx    |  |
                                |  | (Reverse   |  |
                                |  |  Proxy)    |  |
                                |  +-----+------+  |
                                |        |         |
                                |  +-----v------+  |
                                |  | WireGuard/ |  |
                                |  | OpenVPN    |  |
                                |  | Interface  |  |
                                |  +-----+------+  |
                                +--------+---------+
                                         |
                            VPN Tunnel (verschluesselt)
                                         |
                                         v
                                +------------------+
                                |  Kunden-Netzwerk |
                                |                  |
                                |  +------------+  |
                                |  |  privycs-  |  |
                                |  |  tunnel    |  |
                                |  |  (Agent)   |  |
                                |  +-----+------+  |
                                |        |         |
                                |  +-----v------+  |
                                |  | Home       |  |
                                |  | Assistant  |  |
                                |  | :8123      |  |
                                |  +------------+  |
                                +------------------+
```

---

## Komponenten

### 1. nginx als Reverse Proxy (Server-Seite)

nginx laeuft auf dem Privycs-Server und routet eingehende HTTPS-Requests basierend auf dem Hostnamen an die entsprechenden Backend-Services ueber den VPN-Tunnel.

**Konfigurations-Beispiel:**

```nginx
# /etc/nginx/sites-enabled/tunnel-homeassistant.kunde.com.conf
server {
    listen 443 ssl http2;
    server_name homeassistant.kunde.com;

    ssl_certificate /etc/letsencrypt/live/homeassistant.kunde.com/fullchain.pem;
    ssl_certificate_key /etc/letsencrypt/live/homeassistant.kunde.com/privkey.pem;

    # Security Headers
    add_header Strict-Transport-Security "max-age=31536000; includeSubDomains" always;
    add_header X-Content-Type-Options nosniff;
    add_header X-Frame-Options SAMEORIGIN;
    add_header X-XSS-Protection "1; mode=block";

    location / {
        proxy_pass http://10.8.0.5:8123;  # Kunde VPN-IP + Service-Port
        proxy_http_version 1.1;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;

        # WebSocket Support
        proxy_set_header Upgrade $http_upgrade;
        proxy_set_header Connection "upgrade";

        # Timeouts
        proxy_connect_timeout 60s;
        proxy_send_timeout 60s;
        proxy_read_timeout 60s;
    }
}
```

### 2. DNS Provider Integration

Automatische DNS-Record-Verwaltung ueber Provider APIs:

**Unterstuetzte Provider:**
- Cloudflare API
- AWS Route53
- DigitalOcean DNS
- Hetzner DNS
- (erweiterbar)

**Funktionalitaet:**
- A/AAAA Record Erstellung bei Tunnel-Setup
- Automatische Record-Loeschung bei Tunnel-Entfernung
- Wildcard-Support fuer Subdomains (*.kunde.privycs.cloud)

### 3. Let's Encrypt Zertifikat-Automation

**DNS-01 Challenge** fuer automatische SSL-Zertifikate:

```bash
# Beispiel mit certbot und Cloudflare Plugin
certbot certonly \
  --dns-cloudflare \
  --dns-cloudflare-credentials /etc/letsencrypt/cloudflare.ini \
  -d homeassistant.kunde.com \
  --non-interactive \
  --agree-tos \
  --email admin@privycs.com
```

**Vorteile DNS-01:**
- Kein offener Port 80 noetig
- Wildcard-Zertifikate moeglich
- Funktioniert auch hinter NAT/Firewall

### 4. privycs-tunnel Client (Agent-Seite)

Leichtgewichtiger Linux-Daemon fuer Kunden-Netzwerke:

**Funktionen:**
- Service-Discovery und Registrierung
- Health-Check Reporting
- Automatische Reconnection
- Minimaler Ressourcenverbrauch

**Installation:**

```bash
# Debian/Ubuntu
wget https://packages.privycs.com/privycs-tunnel_1.0.0_amd64.deb
sudo dpkg -i privycs-tunnel_1.0.0_amd64.deb

# Konfiguration
sudo privycs-tunnel setup --server privycs.example.com --token <JWT_TOKEN>
```

---

## Kommunikationsfluss

### Tunnel-Erstellung

```
1. Admin erstellt Tunnel im Gateway UI
   |
   v
2. Gateway generiert Tunnel-Konfiguration
   |
   v
3. DNS Provider API: A-Record erstellen (homeassistant.kunde.com -> Privycs-Server-IP)
   |
   v
4. Let's Encrypt: SSL-Zertifikat anfordern (DNS-01 Challenge)
   |
   v
5. nginx: Konfiguration generieren und reload
   |
   v
6. Agent: Service-Route registrieren (welcher lokale Port exposed werden soll)
   |
   v
7. Tunnel aktiv: https://homeassistant.kunde.com erreichbar
```

### Request-Flow (Runtime)

```
Browser                 Privycs Server              Kunden-Netzwerk
   |                          |                           |
   |  GET https://ha.kunde.com                            |
   |------------------------->|                           |
   |                          |                           |
   |                    nginx empfaengt                   |
   |                    SSL-Terminierung                  |
   |                          |                           |
   |                    proxy_pass zu                     |
   |                    10.8.0.5:8123                     |
   |                          |                           |
   |                          |   WireGuard Tunnel        |
   |                          |-------------------------->|
   |                          |                           |
   |                          |                    privycs-tunnel
   |                          |                    leitet zu
   |                          |                    localhost:8123
   |                          |                           |
   |                          |                    Home Assistant
   |                          |                    antwortet
   |                          |                           |
   |                          |<--------------------------|
   |<-------------------------|                           |
   |   HTML Response                                      |
```

---

## Datenbank-Schema

### Tabelle: tunnels

```sql
CREATE TABLE tunnels (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(255) NOT NULL,

    -- Zuordnung
    site_id UUID REFERENCES sites(id) ON DELETE CASCADE,
    agent_id UUID REFERENCES agents(id),
    interface_id UUID REFERENCES wg_interfaces(id),

    -- DNS Konfiguration
    subdomain VARCHAR(255) NOT NULL,        -- z.B. "homeassistant"
    domain VARCHAR(255) NOT NULL,           -- z.B. "kunde.privycs.cloud"
    full_hostname VARCHAR(512) GENERATED ALWAYS AS (subdomain || '.' || domain) STORED,

    -- Backend-Service
    backend_host VARCHAR(255) NOT NULL,     -- z.B. "localhost" oder "192.168.1.50"
    backend_port INTEGER NOT NULL,          -- z.B. 8123
    backend_protocol VARCHAR(10) DEFAULT 'http',  -- http oder https

    -- VPN-Routing
    vpn_target_ip INET NOT NULL,            -- IP des Clients im VPN (z.B. 10.8.0.5)

    -- SSL/TLS
    ssl_enabled BOOLEAN DEFAULT true,
    ssl_certificate_path VARCHAR(512),
    ssl_key_path VARCHAR(512),
    ssl_expires_at TIMESTAMP WITH TIME ZONE,

    -- DNS Provider
    dns_provider VARCHAR(50) NOT NULL,      -- cloudflare, route53, digitalocean
    dns_record_id VARCHAR(255),             -- ID des DNS-Records beim Provider

    -- Status
    status VARCHAR(50) DEFAULT 'pending',   -- pending, provisioning, active, error, disabled
    last_health_check TIMESTAMP WITH TIME ZONE,
    health_status VARCHAR(50) DEFAULT 'unknown',
    error_message TEXT,

    -- Optionen
    websocket_enabled BOOLEAN DEFAULT true,
    http2_enabled BOOLEAN DEFAULT true,
    proxy_timeout INTEGER DEFAULT 60,

    -- Access Control
    ip_whitelist INET[],                    -- Optional: Nur bestimmte IPs erlauben
    basic_auth_enabled BOOLEAN DEFAULT false,
    basic_auth_users JSONB,                 -- {"user": "hash", ...}

    -- Audit
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    created_by UUID REFERENCES users(id)
);

-- Indices fuer Performance
CREATE INDEX idx_tunnels_site_id ON tunnels(site_id);
CREATE INDEX idx_tunnels_status ON tunnels(status);
CREATE UNIQUE INDEX idx_tunnels_hostname ON tunnels(full_hostname);
```

### Tabelle: dns_providers

```sql
CREATE TABLE dns_providers (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(255) NOT NULL,
    provider_type VARCHAR(50) NOT NULL,     -- cloudflare, route53, digitalocean

    -- Credentials (verschluesselt)
    api_key_encrypted BYTEA,
    api_secret_encrypted BYTEA,
    zone_id VARCHAR(255),                   -- Cloudflare Zone ID oder Route53 Hosted Zone

    -- Managed Domains
    managed_domains TEXT[],                 -- ["kunde.privycs.cloud", "*.example.com"]

    -- Status
    is_active BOOLEAN DEFAULT true,
    last_validated TIMESTAMP WITH TIME ZONE,

    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);
```

---

## API Endpoints

### Tunnel Management

```yaml
# Tunnel CRUD
POST   /api/v1/tunnels                    # Neuen Tunnel erstellen
GET    /api/v1/tunnels                    # Alle Tunnels auflisten
GET    /api/v1/tunnels/{id}               # Tunnel-Details
PUT    /api/v1/tunnels/{id}               # Tunnel aktualisieren
DELETE /api/v1/tunnels/{id}               # Tunnel loeschen

# Tunnel Actions
POST   /api/v1/tunnels/{id}/enable        # Tunnel aktivieren
POST   /api/v1/tunnels/{id}/disable       # Tunnel deaktivieren
POST   /api/v1/tunnels/{id}/renew-ssl     # SSL-Zertifikat erneuern
GET    /api/v1/tunnels/{id}/health        # Health-Status pruefen
GET    /api/v1/tunnels/{id}/logs          # Access-Logs abrufen

# DNS Provider Management
POST   /api/v1/dns-providers              # DNS-Provider hinzufuegen
GET    /api/v1/dns-providers              # Alle Provider auflisten
DELETE /api/v1/dns-providers/{id}         # Provider entfernen
POST   /api/v1/dns-providers/{id}/test    # Verbindung testen
```

### Request/Response Beispiele

**Tunnel erstellen:**

```json
POST /api/v1/tunnels
{
    "name": "Home Assistant",
    "site_id": "550e8400-e29b-41d4-a716-446655440000",
    "subdomain": "homeassistant",
    "domain": "kunde.privycs.cloud",
    "backend_host": "localhost",
    "backend_port": 8123,
    "dns_provider_id": "660e8400-e29b-41d4-a716-446655440001",
    "websocket_enabled": true,
    "ip_whitelist": ["203.0.113.0/24"]
}
```

**Response:**

```json
{
    "success": true,
    "data": {
        "id": "770e8400-e29b-41d4-a716-446655440002",
        "name": "Home Assistant",
        "full_hostname": "homeassistant.kunde.privycs.cloud",
        "status": "provisioning",
        "ssl_enabled": true,
        "created_at": "2025-12-16T14:30:00Z"
    }
}
```

---

## Gateway Service Implementation

### Tunnel Service

```go
// internal/tunnel/service.go
package tunnel

type TunnelService struct {
    db           *sql.DB
    nginxManager *NginxManager
    dnsManager   *DNSManager
    certManager  *CertificateManager
}

func (s *TunnelService) CreateTunnel(ctx context.Context, req *CreateTunnelRequest) (*Tunnel, error) {
    // 1. Validierung
    if err := s.validateRequest(req); err != nil {
        return nil, err
    }

    // 2. DNS Record erstellen
    recordID, err := s.dnsManager.CreateRecord(ctx, req.Domain, req.Subdomain)
    if err != nil {
        return nil, fmt.Errorf("DNS record creation failed: %w", err)
    }

    // 3. SSL-Zertifikat anfordern
    certPaths, err := s.certManager.ObtainCertificate(ctx, req.FullHostname())
    if err != nil {
        // Rollback: DNS Record loeschen
        s.dnsManager.DeleteRecord(ctx, recordID)
        return nil, fmt.Errorf("certificate obtainment failed: %w", err)
    }

    // 4. nginx Konfiguration generieren
    if err := s.nginxManager.CreateSiteConfig(ctx, req, certPaths); err != nil {
        // Rollback
        s.dnsManager.DeleteRecord(ctx, recordID)
        return nil, fmt.Errorf("nginx config creation failed: %w", err)
    }

    // 5. nginx reload
    if err := s.nginxManager.Reload(ctx); err != nil {
        return nil, fmt.Errorf("nginx reload failed: %w", err)
    }

    // 6. In DB speichern
    tunnel := &Tunnel{
        // ... fields
    }

    return s.repository.Create(ctx, tunnel)
}
```

### nginx Manager

```go
// internal/tunnel/nginx_manager.go
package tunnel

type NginxManager struct {
    configDir    string  // /etc/nginx/sites-enabled
    templatePath string
}

func (m *NginxManager) CreateSiteConfig(ctx context.Context, tunnel *Tunnel, cert *CertPaths) error {
    tmpl, err := template.ParseFiles(m.templatePath)
    if err != nil {
        return err
    }

    configPath := filepath.Join(m.configDir, fmt.Sprintf("tunnel-%s.conf", tunnel.ID))
    f, err := os.Create(configPath)
    if err != nil {
        return err
    }
    defer f.Close()

    return tmpl.Execute(f, map[string]interface{}{
        "Hostname":     tunnel.FullHostname,
        "BackendURL":   fmt.Sprintf("http://%s:%d", tunnel.VPNTargetIP, tunnel.BackendPort),
        "CertPath":     cert.FullChain,
        "KeyPath":      cert.PrivKey,
        "WebSocket":    tunnel.WebSocketEnabled,
        "ProxyTimeout": tunnel.ProxyTimeout,
    })
}

func (m *NginxManager) Reload(ctx context.Context) error {
    // Test config first
    if err := exec.CommandContext(ctx, "nginx", "-t").Run(); err != nil {
        return fmt.Errorf("nginx config test failed: %w", err)
    }

    // Reload
    return exec.CommandContext(ctx, "systemctl", "reload", "nginx").Run()
}
```

### DNS Manager (Cloudflare)

```go
// internal/tunnel/dns_cloudflare.go
package tunnel

type CloudflareDNSManager struct {
    apiToken string
    zoneID   string
    client   *http.Client
}

func (m *CloudflareDNSManager) CreateRecord(ctx context.Context, domain, subdomain string) (string, error) {
    serverIP, err := m.getServerPublicIP()
    if err != nil {
        return "", err
    }

    payload := map[string]interface{}{
        "type":    "A",
        "name":    fmt.Sprintf("%s.%s", subdomain, domain),
        "content": serverIP,
        "ttl":     300,
        "proxied": false,  // Direkter Zugriff, kein CF-Proxy
    }

    body, _ := json.Marshal(payload)
    req, _ := http.NewRequestWithContext(ctx, "POST",
        fmt.Sprintf("https://api.cloudflare.com/client/v4/zones/%s/dns_records", m.zoneID),
        bytes.NewReader(body))

    req.Header.Set("Authorization", "Bearer "+m.apiToken)
    req.Header.Set("Content-Type", "application/json")

    resp, err := m.client.Do(req)
    if err != nil {
        return "", err
    }
    defer resp.Body.Close()

    var result struct {
        Success bool `json:"success"`
        Result  struct {
            ID string `json:"id"`
        } `json:"result"`
    }

    if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
        return "", err
    }

    if !result.Success {
        return "", fmt.Errorf("cloudflare API error")
    }

    return result.Result.ID, nil
}
```

---

## privycs-tunnel Client

### Binary fuer Kunden-Installation

```go
// cmd/privycs-tunnel/main.go
package main

import (
    "context"
    "log"
    "os"
    "os/signal"
    "syscall"
)

func main() {
    cfg, err := LoadConfig("/etc/privycs-tunnel/config.yaml")
    if err != nil {
        log.Fatalf("Failed to load config: %v", err)
    }

    client := NewTunnelClient(cfg)

    ctx, cancel := context.WithCancel(context.Background())
    defer cancel()

    // Signal handling
    sigCh := make(chan os.Signal, 1)
    signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

    go func() {
        <-sigCh
        log.Println("Shutting down...")
        cancel()
    }()

    // Start client
    if err := client.Run(ctx); err != nil {
        log.Fatalf("Client error: %v", err)
    }
}

type TunnelClient struct {
    config    *Config
    wsConn    *websocket.Conn
    services  map[string]*ServiceConfig
}

func (c *TunnelClient) Run(ctx context.Context) error {
    // 1. Connect to Gateway via WebSocket (ueber VPN)
    if err := c.connect(ctx); err != nil {
        return err
    }

    // 2. Register local services
    for _, svc := range c.config.Services {
        if err := c.registerService(ctx, svc); err != nil {
            log.Printf("Warning: Failed to register service %s: %v", svc.Name, err)
        }
    }

    // 3. Start health check loop
    go c.healthCheckLoop(ctx)

    // 4. Listen for commands
    return c.messageLoop(ctx)
}
```

### Client-Konfiguration

```yaml
# /etc/privycs-tunnel/config.yaml
server:
  gateway_url: "wss://privycs.example.com/api/v1/tunnel-agent"
  auth_token: "eyJhbGciOiJIUzI1NiIs..."

services:
  - name: "Home Assistant"
    local_host: "localhost"
    local_port: 8123
    health_check:
      path: "/api/"
      interval: 30s

  - name: "Synology NAS"
    local_host: "192.168.1.50"
    local_port: 5000
    health_check:
      path: "/"
      interval: 60s

logging:
  level: "info"
  file: "/var/log/privycs-tunnel/tunnel.log"
```

---

## Frontend UI

### Tunnel-Uebersicht

```
+------------------------------------------------------------------+
|  Privycs Tunnels                                    [+ New Tunnel] |
+------------------------------------------------------------------+
|                                                                    |
|  +------------------------------------------------------------+  |
|  | homeassistant.kunde.privycs.cloud                           |  |
|  | Home Assistant | Site: Hauptstandort | Status: Active       |  |
|  | Backend: localhost:8123 | SSL: Valid (89 days)              |  |
|  |                                          [Edit] [Disable]   |  |
|  +------------------------------------------------------------+  |
|                                                                    |
|  +------------------------------------------------------------+  |
|  | nas.kunde.privycs.cloud                                     |  |
|  | Synology NAS | Site: Hauptstandort | Status: Active         |  |
|  | Backend: 192.168.1.50:5000 | SSL: Valid (89 days)           |  |
|  |                                          [Edit] [Disable]   |  |
|  +------------------------------------------------------------+  |
|                                                                    |
+------------------------------------------------------------------+
```

### Tunnel-Erstellung Wizard

```
Step 1: Basic Info
  - Name: [Home Assistant________________]
  - Site: [Hauptstandort            v]

Step 2: Domain Configuration
  - Subdomain: [homeassistant_____]
  - Domain: [kunde.privycs.cloud v]

  Full URL: https://homeassistant.kunde.privycs.cloud

Step 3: Backend Service
  - Host: [localhost________________]  (relativ zum Agent)
  - Port: [8123___]
  - Protocol: ( ) HTTP  (x) HTTPS

Step 4: Options
  [x] WebSocket Support
  [x] HTTP/2
  [ ] IP Whitelist: [_________________]
  [ ] Basic Auth

                              [Cancel]  [Create Tunnel]
```

---

## Sicherheitskonzept

### Verschluesselung

1. **Transport:** Alle Verbindungen TLS 1.3 verschluesselt
2. **VPN-Tunnel:** WireGuard (ChaCha20-Poly1305) oder OpenVPN (AES-256-GCM)
3. **Credentials:** AES-256-GCM verschluesselt in Datenbank
4. **Zertifikate:** Let's Encrypt mit automatischer Erneuerung

### Access Control

1. **IP-Whitelisting:** Optional pro Tunnel konfigurierbar
2. **Basic Auth:** Optional fuer zusaetzliche Authentifizierung
3. **Rate Limiting:** nginx rate limiting pro Tunnel
4. **WAF:** Optional ModSecurity Integration

### Audit Logging

```sql
CREATE TABLE tunnel_access_logs (
    id BIGSERIAL PRIMARY KEY,
    tunnel_id UUID REFERENCES tunnels(id),
    timestamp TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    client_ip INET,
    method VARCHAR(10),
    path VARCHAR(2048),
    status_code INTEGER,
    response_time_ms INTEGER,
    user_agent TEXT
);
```

---

## Implementierungs-Roadmap

### Phase 1: Foundation (2 Wochen)

- [ ] Datenbank-Schema erstellen
- [ ] Tunnel Service Grundstruktur
- [ ] nginx Manager Implementation
- [ ] Basic CRUD API Endpoints

### Phase 2: DNS Integration (1-2 Wochen)

- [ ] Cloudflare DNS Manager
- [ ] Route53 DNS Manager (optional)
- [ ] DigitalOcean DNS Manager (optional)
- [ ] DNS Record Lifecycle Management

### Phase 3: SSL/TLS Automation (1 Woche)

- [ ] Let's Encrypt Integration (certbot)
- [ ] DNS-01 Challenge Handler
- [ ] Automatic Certificate Renewal
- [ ] Certificate Monitoring

### Phase 4: Frontend UI (2 Wochen)

- [ ] Tunnel-Uebersichtsseite
- [ ] Tunnel-Erstellung Wizard
- [ ] Tunnel-Detail/Edit View
- [ ] DNS Provider Management UI

### Phase 5: privycs-tunnel Client (2 Wochen)

- [ ] Client Binary Development
- [ ] Service Registration Protocol
- [ ] Health Check System
- [ ] Auto-Update Mechanism

### Phase 6: Monitoring & Logging (1 Woche)

- [ ] Access Log Integration
- [ ] Health Status Dashboard
- [ ] Alert System fuer Tunnel-Probleme
- [ ] Performance Metrics

### Phase 7: Security Hardening (1 Woche)

- [ ] Rate Limiting Implementation
- [ ] IP Whitelist Feature
- [ ] Basic Auth Support
- [ ] Security Audit

### Phase 8: Documentation & Testing (1 Woche)

- [ ] User Documentation
- [ ] API Documentation
- [ ] Integration Tests
- [ ] Load Testing

---

## Geschaetzter Aufwand

| Phase | Beschreibung | Aufwand |
|-------|--------------|---------|
| 1 | Foundation | 2 Wochen |
| 2 | DNS Integration | 1-2 Wochen |
| 3 | SSL/TLS Automation | 1 Woche |
| 4 | Frontend UI | 2 Wochen |
| 5 | privycs-tunnel Client | 2 Wochen |
| 6 | Monitoring & Logging | 1 Woche |
| 7 | Security Hardening | 1 Woche |
| 8 | Documentation & Testing | 1 Woche |
| **Total** | | **8-10 Wochen** |

---

## Vorteile gegenueber Cloudflare Tunnels

| Feature | Privycs Tunnels | Cloudflare Tunnels |
|---------|-----------------|-------------------|
| Datensouveraenitaet | Volle Kontrolle | Cloudflare-Infrastruktur |
| VPN-Integration | Native WG/OVPN | Separates Tool |
| Kosten | Im Privycs-Lizenz enthalten | Kostenpflichtig ab gewisser Nutzung |
| Custom DNS | Beliebige Domains | Cloudflare-managed |
| On-Premise | Vollstaendig selbst gehostet | Cloud-abhaengig |
| Debugging | Voller Log-Zugriff | Eingeschraenkt |

---

## Offene Fragen

1. **Multi-Region Support:** Sollen mehrere Privycs-Server als Entry Points fungieren koennen?
2. **Wildcard-Domains:** Automatische Subdomain-Zuweisung oder manuelle Konfiguration?
3. **Traffic-Limits:** Sollen pro Tunnel Traffic-Limits definierbar sein?
4. **Backup/HA:** Wie wird Hochverfuegbarkeit der nginx-Instanz sichergestellt?

---

## Fazit

Privycs Tunnels bietet eine sichere, selbst gehostete Alternative zu Cloudflare Tunnels, die nahtlos mit der bestehenden VPN-Infrastruktur integriert ist. Durch die Verwendung von nginx als Reverse Proxy und der nativen WireGuard/OpenVPN-Integration entsteht eine Enterprise-taugliche Loesung fuer sichere Service-Exposition.

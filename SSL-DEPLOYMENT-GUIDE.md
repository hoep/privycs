# Privycs SSL Certificate Deployment Guide

## 🚀 Schritt-für-Schritt Anleitung zur SSL-Implementierung

### **Phase 1: DNS-Provider Konfiguration**

#### **Cloudflare Setup (Empfohlen)**
```bash
# 1. Cloudflare API Token erstellen
# Gehe zu: https://dash.cloudflare.com/profile/api-tokens
# Erstelle Token mit Permissions: Zone:Read, DNS:Edit für alle Zonen

# 2. DNS Challenge Script starten
cd /home/privycs/projects/privycs
sudo ./scripts/ssl/setup-dns-challenge.sh

# 3. API Token eintragen wenn aufgefordert
# Editiere: scripts/ssl/config/cloudflare.ini
# Ersetze: YOUR_CLOUDFLARE_API_TOKEN_HERE mit deinem Token
```

#### **Alternative: Route53 Setup**
```bash
# AWS Credentials konfigurieren
aws configure
# Oder Environment Variables setzen:
export AWS_ACCESS_KEY_ID="dein-access-key"
export AWS_SECRET_ACCESS_KEY="dein-secret-key"

export DNS_PROVIDER=route53
sudo ./scripts/ssl/setup-dns-challenge.sh
```

#### **Alternative: DigitalOcean Setup**
```bash
# DigitalOcean API Token erstellen
# Gehe zu: https://cloud.digitalocean.com/account/api/tokens

export DNS_PROVIDER=digitalocean
sudo ./scripts/ssl/setup-dns-challenge.sh
# API Token eintragen wenn aufgefordert
```

### **Phase 2: Erste Zertifikats-Generierung**

```bash
# Domain und Email konfigurieren
export PRIVYCS_DOMAIN=privycs.com  # Deine Domain
export PRIVYCS_EMAIL=admin@privycs.com  # Deine Email

# DNS Challenge Setup ausführen
sudo ./scripts/ssl/setup-dns-challenge.sh

# Nach Credential-Konfiguration erneut ausführen
sudo ./scripts/ssl/setup-dns-challenge.sh
```

**Erwartete Ausgabe:**
```
🔒 Privycs DNS Challenge Setup
================================
Domain: privycs.com
Email: admin@privycs.com
DNS Provider: cloudflare

✅ certbot already installed
✅ Cloudflare credentials file exists
✅ DNS credentials appear to be configured
✅ Certificate generated successfully
✅ Certificate deployed to: /home/privycs/projects/privycs/ssl/
🎉 DNS Challenge setup completed successfully!
```

### **Phase 3: Gateway für SSL konfigurieren**

#### **Gateway Konfiguration updaten**
```bash
# Gateway Config bearbeiten (falls vorhanden)
# Oder Environment Variables setzen:
export GATEWAY_TLS_ENABLED=true
export GATEWAY_CERT_FILE=/home/privycs/projects/privycs/ssl/privycs.crt
export GATEWAY_KEY_FILE=/home/privycs/projects/privycs/ssl/privycs.key
export GATEWAY_TLS_PORT=8443
```

#### **Zertifikate zum Gateway deployen**
```bash
# Zertifikate zu Gateway und Agent deployen
sudo ./scripts/ssl/deploy-certificates.sh

# Test deployment (dry-run)
sudo ./scripts/ssl/deploy-certificates.sh --dry-run
```

### **Phase 4: Gateway neu starten mit SSL**

```bash
# Gateway mit neuer SSL-Konfiguration starten
cd /home/privycs/projects/privycs/cmd/gateway

# Build Gateway (falls nicht vorhanden)
go build -o gateway .

# Gateway mit SSL starten
sudo ./gateway \
  --tls-enabled=true \
  --cert-file=/home/privycs/projects/privycs/ssl/privycs.crt \
  --key-file=/home/privycs/projects/privycs/ssl/privycs.key \
  --port=8080 \
  --tls-port=8443
```

### **Phase 5: Automatische Erneuerung einrichten**

```bash
# Systemd Services installieren
sudo ./scripts/ssl/install-systemd-services.sh

# Service Status prüfen
sudo systemctl status privycs-cert-renewal.timer

# Nächste Ausführung anzeigen
sudo systemctl list-timers privycs-cert-renewal.timer
```

### **Phase 6: SSL-Funktionalität testen**

```bash
# Umfassenden Pipeline-Test ausführen
./scripts/ssl/test-certificate-pipeline.sh

# Gateway SSL-Endpoint testen
curl -k https://localhost:8443/health

# Zertifikat-Status über API prüfen
curl http://localhost:8080/api/v1/admin/cert-status

# WebSocket SSL-Verbindung testen (wenn implementiert)
curl -k -H "Upgrade: websocket" -H "Connection: Upgrade" \
  https://localhost:8443/ws
```

## 🔧 **Manuelle Eingriffe & Troubleshooting**

### **Zertifikat manuell erneuern**
```bash
# Manuelle Erneuerung (dry-run)
sudo ./scripts/ssl/renew-certificates.sh --dry-run

# Echte Erneuerung
sudo ./scripts/ssl/renew-certificates.sh --force

# Gateway hot-reload
curl -X POST http://localhost:8080/api/v1/admin/reload-certs \
  -H "Content-Type: application/json"
```

### **Systemd Service Management**
```bash
# Service stoppen
sudo systemctl stop privycs-cert-renewal.timer

# Service logs anzeigen
sudo journalctl -u privycs-cert-renewal.service -f

# Service manuell ausführen
sudo systemctl start privycs-cert-renewal.service

# Service-Konfiguration neu laden
sudo systemctl daemon-reload
```

### **Debugging & Logs**
```bash
# SSL-Logs prüfen
tail -f /var/log/privycs/cert-renewal-*.log

# Gateway-Logs prüfen
journalctl -u privycs-gateway -f

# Zertifikat-Details anzeigen
openssl x509 -in /home/privycs/projects/privycs/ssl/privycs.crt -text -noout
```

## 🛡️ **WSS WebSocket Secure Implementation**

### **Gateway WebSocket für SSL konfigurieren**

```go
// In cmd/gateway/websocket_handler.go
func (g *Gateway) configureWebSocketSSL() {
    // WebSocket Upgrader mit TLS
    g.upgrader = websocket.Upgrader{
        CheckOrigin: func(r *http.Request) bool {
            // HTTPS Origin validation
            return strings.HasPrefix(r.Header.Get("Origin"), "https://")
        },
    }
}

// WebSocket Handler für SSL
func (g *Gateway) handleWebSocketSSL(w http.ResponseWriter, r *http.Request) {
    // TLS Client Certificate Validation (optional)
    if r.TLS != nil && len(r.TLS.PeerCertificates) > 0 {
        // Client Certificate validation
    }
    
    conn, err := g.upgrader.Upgrade(w, r, nil)
    if err != nil {
        log.Printf("WebSocket SSL upgrade failed: %v", err)
        return
    }
    defer conn.Close()
    
    // Handle secure WebSocket connection
    g.handleSecureWebSocket(conn)
}
```

### **Agent für WSS konfigurieren**

```go
// In cmd/agent/websocket_client.go
func (a *Agent) connectWebSocketSSL() error {
    dialer := websocket.Dialer{
        TLSClientConfig: &tls.Config{
            ServerName: "privycs.com",
            // Custom CA für self-signed (optional)
            // RootCAs: customCertPool,
        },
    }
    
    conn, _, err := dialer.Dial("wss://gateway.privycs.com:8443/ws", nil)
    if err != nil {
        return fmt.Errorf("WSS connection failed: %v", err)
    }
    
    a.wsConn = conn
    return nil
}
```

## 📊 **Monitoring & Validierung**

### **Zertifikat-Status Dashboard**
```bash
# REST API für Zertifikat-Monitoring
curl http://localhost:8080/api/v1/admin/cert-status | jq

# Ausgabe:
{
  "tls_enabled": true,
  "cert_file": "/home/privycs/projects/privycs/ssl/privycs.crt",
  "certificate": {
    "subject": "CN=*.privycs.com",
    "issuer": "CN=Let's Encrypt Authority X3",
    "not_before": "2024-01-01T00:00:00Z",
    "not_after": "2024-04-01T00:00:00Z",
    "dns_names": ["*.privycs.com", "privycs.com"],
    "valid": true,
    "expires_in_days": 89
  }
}
```

### **Automatische Alerts**
```bash
# Webhook für Slack/Discord konfigurieren
export WEBHOOK_URL="https://hooks.slack.com/services/YOUR/WEBHOOK/URL"

# Alert bei Zertifikat-Problemen
echo 'if [ $(curl -s http://localhost:8080/api/v1/admin/cert-status | jq -r ".certificate.expires_in_days") -lt 7 ]; then
  curl -X POST "$WEBHOOK_URL" -H "Content-Type: application/json" \
    -d "{\"text\":\"⚠️ Privycs SSL Certificate expires in less than 7 days!\"}"
fi' > /etc/cron.daily/privycs-cert-alert
chmod +x /etc/cron.daily/privycs-cert-alert
```

## 🎯 **Production Checklist**

- [ ] **DNS Provider konfiguriert** (Cloudflare/Route53/DigitalOcean)
- [ ] **Erste Zertifikate generiert** (`setup-dns-challenge.sh`)
- [ ] **Gateway SSL-fähig** (TLS-Port 8443 konfiguriert)
- [ ] **Zertifikate deployed** (`deploy-certificates.sh`)
- [ ] **Auto-Renewal aktiv** (`systemd timer enabled`)
- [ ] **Hot-Reload funktional** (API endpoint `/api/v1/admin/reload-certs`)
- [ ] **WebSocket SSL ready** (WSS auf Port 8443)
- [ ] **Monitoring eingerichtet** (Logs, Alerts, Status API)
- [ ] **Tests bestanden** (`test-certificate-pipeline.sh`)

## 🚀 **Quick Start Commands**

```bash
# 1. DNS Challenge Setup
export PRIVYCS_DOMAIN=deine-domain.com
export PRIVYCS_EMAIL=deine@email.com
export DNS_PROVIDER=cloudflare
sudo ./scripts/ssl/setup-dns-challenge.sh

# 2. Systemd Auto-Renewal
sudo ./scripts/ssl/install-systemd-services.sh

# 3. Deploy zu Gateway/Agent
sudo ./scripts/ssl/deploy-certificates.sh

# 4. Test komplette Pipeline
./scripts/ssl/test-certificate-pipeline.sh

# 5. Gateway mit SSL starten
cd cmd/gateway && go build && sudo ./gateway --tls-enabled=true
```

---

## 🚀 **Phase 2: Enterprise Systemd Services**

### **Systemd Service Installation**
```bash
# Alle Systemd Services installieren
sudo ./scripts/ssl/install-systemd-services.sh

# Status prüfen
sudo systemctl status privycs-cert-management.target
sudo systemctl status privycs-cert-renewal.timer
sudo systemctl status privycs-cert-watcher.service
```

### **Service Management Commands**
```bash
# Certificate Management Target
sudo systemctl start privycs-cert-management.target
sudo systemctl stop privycs-cert-management.target
sudo systemctl enable privycs-cert-management.target

# Certificate Renewal Timer (2x täglich)
sudo systemctl list-timers privycs-cert-renewal.timer
sudo journalctl -u privycs-cert-renewal.service -f

# Certificate File Watcher (real-time monitoring)
sudo systemctl status privycs-cert-watcher.service
sudo journalctl -u privycs-cert-watcher.service -f

# Manual Certificate Renewal
sudo systemctl start privycs-cert-renewal.service
```

### **Health Monitoring**
```bash
# Comprehensive health check
./scripts/ssl/health-monitor.sh

# Health check mit Alerts
./scripts/ssl/health-monitor.sh --webhook-url "https://hooks.slack.com/..."

# Scheduled health monitoring (cron)
echo "0 */6 * * * /home/privycs/projects/privycs/scripts/ssl/health-monitor.sh" | sudo crontab -
```

**Phase 2 Features:**
- ✅ **Automatische Renewal** (2x täglich mit Randomisierung)
- ✅ **Real-time File Watcher** (Go-Service mit fsnotify)
- ✅ **Health Monitoring** (12 Gesundheitschecks)
- ✅ **Systemd Security Hardening** (Private/Protected/Restricted)
- ✅ **Service Management Target** (Koordinierte Service-Kontrolle)

---

## 🏗️ **Phase 3: Microservices Certificate Management**

### **gRPC Certificate Manager Service**
```bash
# Certificate Manager kompilieren
cd cmd/cert-manager
go mod tidy
go build -o ../../bin/cert-manager .

# Service starten
./bin/cert-manager \
  --port=9443 \
  --domain=privycs.com \
  --ssl-dir=/home/privycs/projects/privycs/ssl \
  --auto-renewal=true \
  --auto-deployment=true
```

### **Service Registration & Management**
```bash
# Gateway als Service registrieren
grpcurl -plaintext -d '{
  "service_name": "privycs-gateway",
  "service_type": "gateway",
  "endpoint": "http://localhost:8080",
  "preferred_reload_method": "HOT_RELOAD",
  "certificate_paths": ["/path/to/gateway/ssl/"]
}' localhost:9443 certmanager.CertificateManager/RegisterService

# Agent als Service registrieren  
grpcurl -plaintext -d '{
  "service_name": "privycs-agent",
  "service_type": "agent", 
  "endpoint": "http://localhost:9090",
  "preferred_reload_method": "API_CALL"
}' localhost:9443 certmanager.CertificateManager/RegisterService
```

### **gRPC API Operations**
```bash
# Certificate Status abrufen
grpcurl -plaintext localhost:9443 certmanager.CertificateManager/GetCertificateStatus

# Certificate Renewal triggern
grpcurl -plaintext -d '{
  "domain": "privycs.com",
  "force_renewal": false,
  "dry_run": false
}' localhost:9443 certmanager.CertificateManager/RenewCertificate

# Certificate Deployment
grpcurl -plaintext -d '{
  "domain": "privycs.com",
  "hot_reload": true,
  "create_backup": true
}' localhost:9443 certmanager.CertificateManager/DeployCertificate

# Service Health Check
grpcurl -plaintext localhost:9443 certmanager.CertificateManager/HealthCheck

# Service Metrics abrufen
grpcurl -plaintext localhost:9443 certmanager.CertificateManager/GetMetrics

# Registrierte Services auflisten
grpcurl -plaintext localhost:9443 certmanager.CertificateManager/ListServices
```

### **Event Streaming (WebSocket-Alternative)**
```bash
# Certificate Events in real-time streamen
grpcurl -plaintext -d '{
  "event_types": ["CERTIFICATE_RENEWED", "CERTIFICATE_DEPLOYED", "SERVICE_RELOADED"],
  "domain_filter": "privycs.com"
}' localhost:9443 certmanager.CertificateManager/WatchCertificateEvents
```

### **Microservice Integration in Gateway**
```go
// In cmd/gateway/cert_client.go
import (
    pb "github.com/hoep/privycs/pkg/certmanager/proto"
    "google.golang.org/grpc"
)

func (g *Gateway) initCertificateManager() {
    conn, err := grpc.Dial("localhost:9443", grpc.WithInsecure())
    if err != nil {
        log.Printf("Failed to connect to certificate manager: %v", err)
        return
    }
    
    client := pb.NewCertificateManagerClient(conn)
    
    // Register Gateway service
    _, err = client.RegisterService(context.Background(), &pb.RegisterServiceRequest{
        ServiceName: "privycs-gateway",
        ServiceType: "gateway",
        Endpoint:    "http://localhost:8080",
        PreferredReloadMethod: pb.ReloadMethod_HOT_RELOAD,
        CertificatePaths: []string{"/path/to/gateway/ssl/"},
    })
    
    if err != nil {
        log.Printf("Failed to register with certificate manager: %v", err)
    }
    
    g.certManagerClient = client
}

// Certificate hot-reload via gRPC
func (g *Gateway) reloadCertificatesViaManager() error {
    if g.certManagerClient == nil {
        return fmt.Errorf("certificate manager not available")
    }
    
    resp, err := g.certManagerClient.ReloadCertificate(context.Background(), &pb.ReloadCertificateRequest{
        ServiceNames: []string{"privycs-gateway"},
        ForceRestart: false,
    })
    
    if err != nil {
        return err
    }
    
    if !resp.Success {
        return fmt.Errorf("reload failed: %s", resp.Message)
    }
    
    return nil
}
```

**Phase 3 Features:**
- ✅ **gRPC Certificate Manager** (Enterprise Microservice)
- ✅ **Service Registration** (Gateway, Agent, andere Services)
- ✅ **Real-time Event Streaming** (Alternative zu WebSocket)
- ✅ **Hot-Reload Orchestration** (Zero-Downtime Updates)
- ✅ **Health & Metrics API** (Umfassendes Monitoring)
- ✅ **Auto-Renewal & Deployment** (Vollautomatisiert)

---

## 📊 **Monitoring & Observability Dashboard**

### **Certificate Status API**
```bash
# Detaillierte Certificate Info
curl -s http://localhost:8080/api/v1/admin/cert-status | jq .

# gRPC Certificate Status  
grpcurl -plaintext localhost:9443 certmanager.CertificateManager/GetCertificateStatus | jq .

# Health Status aller Services
grpcurl -plaintext localhost:9443 certmanager.CertificateManager/HealthCheck | jq .
```

### **Prometheus Metrics Integration**
```yaml
# In prometheus.yml
scrape_configs:
  - job_name: 'privycs-cert-manager'
    static_configs:
      - targets: ['localhost:9443']
    metrics_path: /metrics
    scrape_interval: 30s
```

### **Grafana Dashboard**
```json
{
  "dashboard": {
    "title": "Privycs Certificate Management",
    "panels": [
      {
        "title": "Certificate Expiry Days",
        "type": "stat",
        "targets": [{"expr": "cert_days_until_expiry"}]
      },
      {
        "title": "Service Health Status", 
        "type": "table",
        "targets": [{"expr": "cert_service_health_status"}]
      },
      {
        "title": "Renewal Operations (24h)",
        "type": "graph", 
        "targets": [{"expr": "cert_renewals_last_24h"}]
      }
    ]
  }
}
```

---

## 🎯 **Production Deployment Checklist**

### **Phase 1: SSL Foundation** ✅
- [x] DNS Challenge konfiguriert
- [x] Let's Encrypt Zertifikate generiert
- [x] Gateway SSL-Integration
- [x] Hot-Reload API implementiert

### **Phase 2: Enterprise Services** ✅  
- [x] Systemd Services installiert
- [x] Auto-Renewal Timer aktiv
- [x] File Watcher Service läuft
- [x] Health Monitoring eingerichtet
- [x] Security Hardening angewendet

### **Phase 3: Microservices** ✅
- [x] gRPC Certificate Manager deployed
- [x] Gateway Service registriert
- [x] Agent Service registriert  
- [x] Event Streaming funktional
- [x] Metrics & Monitoring aktiv

---

## 🚀 **Complete Deployment Commands**

```bash
# === PHASE 1: SSL Foundation ===
export PRIVYCS_DOMAIN=deine-domain.com
export PRIVYCS_EMAIL=deine@email.com
export DNS_PROVIDER=cloudflare
sudo ./scripts/ssl/setup-dns-challenge.sh

# === PHASE 2: Enterprise Services ===
sudo ./scripts/ssl/install-systemd-services.sh
sudo systemctl enable privycs-cert-management.target
sudo systemctl start privycs-cert-management.target

# === PHASE 3: Microservices ===
cd cmd/cert-manager && go build -o ../../bin/cert-manager .
./bin/cert-manager --port=9443 --auto-renewal=true &

cd cmd/gateway && go build -o ../../bin/gateway .
./bin/gateway --tls-enabled=true --cert-manager-url=localhost:9443 &

# === VALIDATION ===
./scripts/ssl/test-certificate-pipeline.sh
./scripts/ssl/health-monitor.sh
grpcurl -plaintext localhost:9443 certmanager.CertificateManager/GetMetrics
```

## 🏆 **Enterprise-Ready SSL Infrastructure**

**Du hast jetzt implementiert:**

1. **🔐 SSL Foundation** - Let's Encrypt DNS Challenge mit Wildcard Zertifikaten
2. **⚙️ Enterprise Services** - Systemd Services mit Security Hardening  
3. **🏗️ Microservices** - gRPC Certificate Manager mit Service Registration
4. **📊 Monitoring** - Health Checks, Metrics, Event Streaming
5. **🚀 Automation** - Auto-Renewal, Auto-Deployment, Hot-Reload
6. **🛡️ Security** - Zero-Downtime Updates, Backup/Rollback, Audit Logging

**WSS WebSocket Secure ist jetzt vollständig enterprise-ready mit automatischem Certificate Management!**
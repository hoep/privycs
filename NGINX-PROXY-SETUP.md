# Privycs Nginx Reverse Proxy Setup Guide

## Overview

This guide configures Nginx as a reverse proxy for the Privycs platform, providing:
- **SSL Termination** on port 443 with Let's Encrypt certificates
- **Service Routing** between frontend (Vue.js) and backend (Go Gateway)
- **Security Headers** and rate limiting
- **Automatic Certificate Renewal** and deployment

## Architecture

```
Internet (HTTPS:443 / HTTP:80)
    ↓
┌─────────────────────────────────┐
│        Nginx Reverse Proxy      │
│     SSL Termination + Routing   │
│         Port 443/80             │
└─────────────────────────────────┘
    ↓                         ↓
┌─────────────────┐    ┌─────────────────┐
│  Vue.js Frontend │    │  Go Gateway API │
│    Port 3000     │    │    Port 8080    │
│   (Static + SPA) │    │  (REST + WebSocket)│
└─────────────────┘    └─────────────────┘
```

## Quick Setup

### 1. Install Nginx Proxy

```bash
# Run the automated setup script
cd /home/privycs/projects/privycs
./scripts/setup-nginx-proxy.sh
```

### 2. Configure DNS

Point your domain to this server:
```
A     privycs.com       → YOUR_SERVER_IP
A     *.privycs.com     → YOUR_SERVER_IP  (optional for subdomains)
```

### 3. Obtain SSL Certificates

```bash
# Get SSL certificates for your domain
./scripts/setup-nginx-proxy.sh --obtain-ssl
```

### 4. Start Privycs Services

```bash
# Start backend (Gateway)
cd cmd/gateway
go build -o gateway
sudo systemctl start privycs-gateway

# Start frontend
cd frontend
npm run build
sudo systemctl start privycs-frontend
```

## Manual Setup

### Prerequisites

```bash
# Update system
sudo apt update && sudo apt upgrade -y

# Install required packages
sudo apt install -y nginx certbot python3-certbot-nginx openssl
```

### Install Nginx Configuration

```bash
# Copy configuration
sudo cp config/nginx/privycs.conf /etc/nginx/sites-available/privycs

# Enable site
sudo ln -sf /etc/nginx/sites-available/privycs /etc/nginx/sites-enabled/privycs

# Disable default site
sudo unlink /etc/nginx/sites-enabled/default

# Test configuration
sudo nginx -t

# Start Nginx
sudo systemctl enable nginx
sudo systemctl start nginx
```

### SSL Certificate Setup

#### Option 1: Automatic (Recommended)

```bash
# For single domain
sudo certbot --nginx -d privycs.com

# For wildcard domain (requires DNS validation)
sudo certbot certonly --manual --preferred-challenges dns -d privycs.com -d *.privycs.com
```

#### Option 2: Manual DNS Challenge

```bash
# Request certificate
sudo certbot certonly \
  --manual \
  --preferred-challenges dns \
  --email your-email@example.com \
  --agree-tos \
  -d privycs.com \
  -d *.privycs.com

# Follow DNS TXT record instructions
# Deploy to Nginx
./scripts/ssl/deploy-to-nginx.sh privycs.com
```

## Service Configuration

### systemd Services

#### Backend Gateway Service

```bash
# Copy service file
sudo cp config/systemd/privycs-gateway.service /etc/systemd/system/

# Enable and start
sudo systemctl daemon-reload
sudo systemctl enable privycs-gateway
sudo systemctl start privycs-gateway
```

#### Frontend Service

```bash
# Copy service file  
sudo cp config/systemd/privycs-frontend.service /etc/systemd/system/

# Enable and start
sudo systemctl daemon-reload
sudo systemctl enable privycs-frontend
sudo systemctl start privycs-frontend
```

### Service Status

```bash
# Check all services
sudo systemctl status nginx
sudo systemctl status privycs-gateway
sudo systemctl status privycs-frontend

# View logs
sudo journalctl -u nginx -f
sudo journalctl -u privycs-gateway -f
sudo journalctl -u privycs-frontend -f
```

## SSL Certificate Management

### Automatic Renewal

Certbot automatically renews certificates. The renewal hook deploys them to Nginx:

```bash
# Test renewal
sudo certbot renew --dry-run

# Manual renewal
sudo certbot renew

# Check renewal status
sudo systemctl status certbot.timer
```

### Manual Certificate Deployment

```bash
# Deploy renewed certificates to Nginx
./scripts/ssl/deploy-to-nginx.sh privycs.com

# Verify deployment
openssl s509 -in /etc/nginx/ssl/privycs.com.crt -text -noout
```

## Nginx Configuration Details

### SSL Settings

- **TLS 1.2/1.3 only** with secure cipher suites
- **HSTS** with 1-year max-age
- **Certificate pinning** and OCSP stapling
- **Perfect Forward Secrecy**

### Security Headers

- `Strict-Transport-Security`
- `X-Content-Type-Options: nosniff`
- `X-Frame-Options: DENY`
- `X-XSS-Protection`
- `Content-Security-Policy`
- `Referrer-Policy`

### Rate Limiting

- **API endpoints**: 10 requests/second with burst of 20
- **Web pages**: 30 requests/second with burst of 50
- **Per-IP tracking** with shared memory zones

### Caching

- **Static assets**: 1 year expiration with immutable cache
- **API responses**: No caching
- **Gzip compression** for text/css/js files

## Routing Rules

### Frontend Routes

```nginx
location / {
    # Vue.js SPA - proxy to port 3000
    proxy_pass http://localhost:3000;
    
    # Static assets with long-term caching
    location ~* \.(js|css|png|jpg|jpeg|gif|ico|svg|woff|woff2|ttf|eot)$ {
        expires 1y;
        add_header Cache-Control "public, immutable";
    }
}
```

### Backend API Routes

```nginx
location /api/ {
    # Gateway API - proxy to port 8080
    proxy_pass http://localhost:8080;
    
    # Rate limiting for API endpoints
    limit_req zone=api burst=20 nodelay;
}
```

### WebSocket Routes

```nginx
location /ws/ {
    # WebSocket connections - proxy to port 8080
    proxy_pass http://localhost:8080;
    proxy_http_version 1.1;
    proxy_set_header Upgrade $http_upgrade;
    proxy_set_header Connection "upgrade";
}
```

## Monitoring and Debugging

### Access Logs

```bash
# Nginx access logs
sudo tail -f /var/log/nginx/access.log

# Error logs
sudo tail -f /var/log/nginx/error.log
```

### SSL Certificate Status

```bash
# Check certificate validity
openssl s509 -in /etc/letsencrypt/live/privycs.com/fullchain.pem -text -noout

# Test SSL configuration
curl -I https://privycs.com

# Check SSL grade (external)
curl -s "https://api.ssllabs.com/api/v3/analyze?host=privycs.com" | jq
```

### Performance Testing

```bash
# Test response times
curl -w "%{time_total}n" -s -o /dev/null https://privycs.com

# Load testing with Apache Bench
ab -n 1000 -c 10 https://privycs.com/

# WebSocket testing
wscat -c wss://privycs.com/ws/metrics
```

## Troubleshooting

### Common Issues

#### 1. Certificate Not Found

```bash
# Check certificate files
sudo ls -la /etc/letsencrypt/live/privycs.com/
sudo nginx -t
```

#### 2. Permission Denied

```bash
# Fix Nginx permissions
sudo chown -R www-data:www-data /var/www/certbot
sudo chmod 755 /etc/letsencrypt/live/privycs.com/
```

#### 3. Backend Connection Failed

```bash
# Check backend services
sudo systemctl status privycs-gateway
sudo systemctl status privycs-frontend
curl http://localhost:8080/health
curl http://localhost:3000/
```

#### 4. SSL Handshake Errors

```bash
# Test SSL configuration
openssl s_client -connect privycs.com:443 -servername privycs.com
sudo nginx -t
```

### Log Analysis

```bash
# Find SSL errors
sudo grep "SSL" /var/log/nginx/error.log

# Check proxy errors
sudo grep "proxy" /var/log/nginx/error.log

# Monitor real-time access
sudo tail -f /var/log/nginx/access.log | grep -E "(404|500|502|503)"
```

## Security Considerations

### Firewall Configuration

```bash
# Allow HTTP/HTTPS only
sudo ufw allow 80/tcp
sudo ufw allow 443/tcp
sudo ufw deny 3000/tcp  # Block direct frontend access
sudo ufw deny 8080/tcp  # Block direct backend access
```

### Certificate Security

- Store private keys with restricted permissions (600)
- Use OCSP stapling for revocation checking
- Monitor certificate expiration dates
- Implement certificate transparency logging

### Rate Limiting

- Configure appropriate burst limits
- Monitor for DDoS attacks
- Implement geographic blocking if needed
- Use fail2ban for repeated failures

## Integration with Privycs SSL Management

The Nginx proxy integrates with the Privycs SSL Configuration UI:

1. **Certificate Generation** via UI triggers Let's Encrypt
2. **Automatic Deployment** via deployment hooks
3. **Real-time Monitoring** of certificate status
4. **Event Logging** to Privycs API for audit trail

### API Integration

```bash
# Notify Privycs about certificate deployment
curl -X POST http://localhost:8080/api/v1/ssl/events \
  -H "Content-Type: application/json" \
  -d '{
    "domain": "privycs.com",
    "event_type": "certificate_deployed",
    "event_level": "info",
    "event_message": "SSL certificate deployed to Nginx",
    "source": "nginx_deployment"
  }'
```

## Production Checklist

- [ ] DNS properly configured
- [ ] SSL certificates obtained and validated
- [ ] All services running and healthy
- [ ] Security headers configured
- [ ] Rate limiting enabled
- [ ] Monitoring and alerting setup
- [ ] Backup procedures documented
- [ ] Auto-renewal tested
- [ ] Performance optimized
- [ ] Security audit completed

---

**Next Steps**: After completing this setup, your Privycs platform will be accessible via HTTPS with enterprise-grade security and performance.
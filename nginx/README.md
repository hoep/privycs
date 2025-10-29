# Nginx Configuration for Privycs

This directory contains the production nginx configuration for Privycs 2.0.

## Configuration File

- `privycs.com` - Main nginx server configuration with IPv4/IPv6 dual-stack support

## Features

- **IPv4 + IPv6 Dual Stack**: All server blocks listen on both IPv4 and IPv6
- **SSL/TLS Termination**: Modern TLS 1.2/1.3 configuration
- **WebSocket Support**: For Agent and browser metrics connections
- **Static Frontend**: Serves Vue.js application from `/var/www/html/`
- **API Reverse Proxy**: Proxies API requests to Gateway on port 8090
- **Security Headers**: HSTS, X-Frame-Options, CSP, etc.

## Server Blocks

1. **HTTP Redirect** (Port 80) - Redirects all HTTP to HTTPS
2. **app.privycs.com** (Port 443) - Frontend application
3. **gateway.privycs.com** (Port 443) - Gateway API + WebSocket
4. **privycs.com** (Port 443) - Root domain redirect

## IPv6 Support

All server blocks include IPv6 listeners:
```nginx
listen 80;
listen [::]:80;
listen 443 ssl http2;
listen [::]:443 ssl http2;
```

## Deployment

### Initial Setup

```bash
# Copy configuration to nginx sites-available
sudo cp nginx/privycs.com /etc/nginx/sites-available/

# Create symbolic link to sites-enabled
sudo ln -sf /etc/nginx/sites-available/privycs.com /etc/nginx/sites-enabled/

# Test configuration
sudo nginx -t

# Reload nginx
sudo systemctl reload nginx
```

### Update Existing Configuration

```bash
# Backup current config
sudo cp /etc/nginx/sites-available/privycs.com /etc/nginx/sites-available/privycs.com.backup.$(date +%s)

# Deploy new config
sudo cp nginx/privycs.com /etc/nginx/sites-available/

# Test configuration
sudo nginx -t

# Reload nginx
sudo systemctl reload nginx
```

### Verify IPv6 Listeners

```bash
# Check that nginx listens on both IPv4 and IPv6
ss -tlnp | grep -E ":443|:80"

# Should show:
# 0.0.0.0:443 (IPv4)
# [::]:443    (IPv6)
# 0.0.0.0:80  (IPv4)
# [::]:80     (IPv6)
```

## SSL Certificates

Configuration expects Let's Encrypt certificates at:
- Certificate: `/etc/letsencrypt/live/privycs.com/fullchain.pem`
- Private Key: `/etc/letsencrypt/live/privycs.com/privkey.pem`

## Frontend Path

Static frontend files must be deployed to:
- `/var/www/html/`

Use `./deploy-frontend.sh` to build and deploy the Vue.js frontend.

## Important Notes

- **Always test** with `sudo nginx -t` before reloading
- **Keep backups** of working configurations
- **IPv6 is required** for Agent WebSocket connections
- **SSL certificates** are managed by certbot (auto-renewal configured)

## Troubleshooting

### Agent Not Connecting

1. Verify IPv6 listeners are active:
   ```bash
   ss -tlnp | grep ":443"
   ```

2. Check DNS resolves to both IPv4 and IPv6:
   ```bash
   dig gateway.privycs.com A
   dig gateway.privycs.com AAAA
   ```

3. Test IPv6 connectivity:
   ```bash
   telnet -6 gateway.privycs.com 443
   ```

### Frontend Not Loading

1. Verify frontend is deployed:
   ```bash
   ls -la /var/www/html/
   ```

2. Check nginx error logs:
   ```bash
   sudo tail -50 /var/log/nginx/error.log
   ```

3. Verify nginx is serving files:
   ```bash
   curl -I https://app.privycs.com/
   ```

## HTTP/2 Configuration Update (v0.6.2.48)

**Date: October 29, 2025**

Updated nginx configuration to use the new HTTP/2 directive syntax to resolve deprecation warnings.

### Old Syntax (Deprecated)
```nginx
listen 443 ssl http2;
listen [::]:443 ssl http2;
```

### New Syntax (Current)
```nginx
listen 443 ssl;
listen [::]:443 ssl;
http2 on;
```

This change has been applied to all 4 HTTPS server blocks:
1. app.privycs.com
2. gateway.privycs.com
3. privycs.com
4. *.privycs.com (fallback)

### Verification

Confirm HTTP/2 is working:
```bash
curl -I -k https://localhost
# Look for "HTTP/2 200" in the response
```

Check for warnings:
```bash
sudo journalctl -u nginx --since "1 minute ago" | grep -i warn
# Should return no HTTP/2 deprecation warnings
```

## Version History

- v0.6.2.48 - Updated HTTP/2 configuration syntax (http2 on directive)
- v0.6.2.40 - Added IPv6 dual-stack support to all server blocks
- v0.6.2.35 - Initial nginx configuration with WebSocket support

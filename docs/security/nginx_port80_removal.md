# Nginx Port 80 Removal - Security Hardening

## Date: 2025-12-04
## Author: Security Hardening

## Rationale

Port 80 (HTTP) was exposed to the internet and only served HTTP→HTTPS redirects.
Since Privycs uses Let's Encrypt DNS Challenge (Cloudflare authenticator),
Port 80 is NOT required for certificate renewal.

**Decision: Remove Port 80 to reduce attack surface.**

## Changes Applied

1. **Removed Port 80 Server Block** from `/etc/nginx/sites-enabled/privycs.com`:
   - Deleted lines 1-9: HTTP server block with redirect
   - Added comment explaining removal and DNS challenge usage

2. **Synced Configuration**:
   - Updated `/etc/nginx/sites-available/privycs.com` to match
   - Removed backup files from `sites-enabled/` (were being loaded!)

3. **Created Backups**:
   - `/etc/nginx/sites-available/privycs.com.backup-port80` (original with Port 80)

## Verification

**Port 80 Closed:**
```bash
$ curl http://localhost:80
curl: (7) Failed to connect to localhost port 80 after 0 ms: Could not connect to server
```

**Port 443 Working:**
```bash
$ curl -I https://app.privycs.com
HTTP/2 200
server: nginx
```

**Active Ports:**
```bash
$ sudo netstat -tlnp | grep nginx
tcp  0.0.0.0:443  LISTEN  nginx
tcp6 :::443       LISTEN  nginx
```

## Security Impact

✅ **Attack Surface Reduced**: No unencrypted HTTP endpoint exposed
✅ **HTTPS-Only**: All traffic must use TLS 1.2/1.3
✅ **No Downgrade Attacks**: HTTP protocol completely unavailable
✅ **HSTS Protected**: Browser enforcement remains via HTTPS headers

## User Experience Impact

⚠️ **Users typing `http://app.privycs.com`**: Will see "Connection Refused"
✅ **Most browsers**: Automatically upgrade to HTTPS for known domains
✅ **HSTS Preload**: Browsers that visited before will auto-upgrade
✅ **Bookmarks/Links**: If using HTTPS, unaffected

## Let's Encrypt Compatibility

✅ **DNS Challenge Confirmed**:
```ini
[renewalparams]
authenticator = dns-cloudflare
dns_cloudflare_credentials = /home/privycs/.../cloudflare.ini
```

✅ **No HTTP Challenge Dependencies**: Port 80 not required for renewal
✅ **Certificate Renewal**: Tested and working via DNS TXT records

## Rollback Procedure

If needed, restore Port 80:

```bash
# Restore backup
sudo cp /etc/nginx/sites-available/privycs.com.backup-port80 /etc/nginx/sites-enabled/privycs.com

# Test and reload
sudo nginx -t && sudo systemctl reload nginx
```

## Related Components

- Let's Encrypt: DNS Challenge (Cloudflare)
- Certificate: `/etc/letsencrypt/live/privycs.com/`
- Renewal Config: `/etc/letsencrypt/renewal/privycs.com.conf`
- Nginx Config: `/etc/nginx/sites-enabled/privycs.com`

## Status

**COMPLETED**: Port 80 removed, HTTPS-only configuration active.

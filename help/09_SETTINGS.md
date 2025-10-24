# System Settings

## Settings Overview

**Where to find it:** Settings (gear icon) at the bottom of the sidebar

```
Settings
──────────────────────────────────────
SSL | System | OAuth | Email | Tools
```

---

## SSL/TLS Certificates

**Why important?**
HTTPS for secure connection to the Privycs interface.

### Upload Certificate

```
┌────────────────────────────────────────┐
│ SSL Configuration                      │
├────────────────────────────────────────┤
│ Current Certificate:                   │
│ Subject: *.example.com                 │
│ Issuer: Let's Encrypt                  │
│ Valid Until: 2025-12-31                │
│ ● Valid                                │
│                                        │
│ Upload New Certificate:                │
│ Certificate (.crt/.pem): [Choose File] │
│ Private Key (.key): [Choose File]      │
│ CA Chain (optional): [Choose File]     │
│                                        │
│ [Upload Certificate]                   │
└────────────────────────────────────────┘
```

### Let's Encrypt (Automatic)

```
┌────────────────────────────────────────┐
│ Let's Encrypt (Automatic)              │
├────────────────────────────────────────┤
│ Domain: privycs.example.com            │
│ Email: admin@example.com               │
│                                        │
│ [✓] Auto-renew before expiry           │
│ [✓] Redirect HTTP to HTTPS             │
│                                        │
│ [Request Certificate]                  │
└────────────────────────────────────────┘
```

---

## System Configuration

```
┌────────────────────────────────────────┐
│ System Settings                        │
├────────────────────────────────────────┤
│ Gateway URL:                           │
│ https://privycs.example.com            │
│                                        │
│ API Port: 443                          │
│ WebSocket Port: 443                    │
│                                        │
│ Session Timeout: 24 hours              │
│ Max Login Attempts: 5                  │
│ Lockout Duration: 15 minutes           │
│                                        │
│ [✓] Enable Audit Logging               │
│ [✓] Enable WebSocket (Real-time)       │
│ [ ] Maintenance Mode                   │
│                                        │
│ [Save Settings]                        │
└────────────────────────────────────────┘
```

**Maintenance Mode:**
- Enable for updates
- All users except admins will be logged out
- Only admins can log in

---

## OAuth Providers

See **08_USERS.md** for details.

**Available Providers:**
- Google Workspace
- Microsoft Azure AD
- GitHub
- GitLab
- Generic OIDC

---

## Email/SMTP Configuration

### Configure SMTP Server

```
┌────────────────────────────────────────┐
│ Email & SMTP Settings                  │
├────────────────────────────────────────┤
│ SMTP Host: smtp.gmail.com              │
│ SMTP Port: 587                         │
│ Encryption: STARTTLS                   │
│                                        │
│ Username: notifications@example.com    │
│ Password: ****************            │
│                                        │
│ From Name: Privycs VPN                 │
│ From Email: noreply@example.com        │
│                                        │
│ [Test Email] [Save Configuration]      │
└────────────────────────────────────────┘
```

### Notification Settings

```
┌────────────────────────────────────────┐
│ Notification Settings                  │
├────────────────────────────────────────┤
│ Send Email Notifications for:          │
│                                        │
│ [✓] Server went offline                │
│ [✓] Critical security alerts           │
│ [✓] New user registered                │
│ [ ] High security alerts               │
│ [ ] Daily summaries                    │
│                                        │
│ Recipients:                            │
│ admin@example.com                      │
│ ops-team@example.com                   │
│ [Add Recipient]                        │
│                                        │
│ [Save Settings]                        │
└────────────────────────────────────────┘
```

**SMTP Providers:**
- **Gmail**: smtp.gmail.com:587 (App password required)
- **Office365**: smtp.office365.com:587
- **SendGrid**: smtp.sendgrid.net:587
- **Mailgun**: smtp.mailgun.org:587

---

## Tools & Utilities

### IP Lookup Tool

```
┌────────────────────────────────────────┐
│ IP Lookup Tool                         │
├────────────────────────────────────────┤
│ Enter IP Address:                      │
│ [185.220.101.23]          [Lookup]     │
│                                        │
│ Results:                               │
│ IP: 185.220.101.23                     │
│ Country: Russia                        │
│ City: Moscow                           │
│ ISP: Example ISP                       │
│ ASN: AS12345                           │
│ Threat Level: High                     │
│ Known Attacker: Yes                    │
│                                        │
│ [Add to Blocklist] [Ignore]            │
└────────────────────────────────────────┘
```

**Use cases:**
- Analyze IPs from logs
- Check threat level
- Determine geo-location

### Database Backup

```
┌────────────────────────────────────────┐
│ Backup & Restore                       │
├────────────────────────────────────────┤
│ Last Backup: Oct 24, 03:00 AM          │
│ Size: 245 MB                           │
│ Status: ● Success                      │
│                                        │
│ Automatic Backups:                     │
│ [✓] Daily at 03:00 AM                  │
│ Retention: 30 days                     │
│                                        │
│ [Create Backup Now]                    │
│ [Download Latest Backup]               │
│ [Restore from Backup]                  │
└────────────────────────────────────────┘
```

**Important:**
- Test backups regularly
- Keep offline copies
- Create backup before major changes

### System Diagnostics

```
┌────────────────────────────────────────┐
│ System Diagnostics                     │
├────────────────────────────────────────┤
│ [Run Full Diagnostic]                  │
│                                        │
│ Tests:                                 │
│ ✓ Database Connection                  │
│ ✓ API Endpoints                        │
│ ✓ WebSocket Server                     │
│ ✓ Agent Connectivity                   │
│ ✓ SSL Certificate Valid                │
│ ⚠️ Email SMTP (Warning)                │
│                                        │
│ [View Detailed Report]                 │
│ [Download Diagnostic Log]              │
└────────────────────────────────────────┘
```

---

## Update Management

```
┌────────────────────────────────────────┐
│ Software Updates                       │
├────────────────────────────────────────┤
│ Current Version: 2.0.5                 │
│ Latest Version: 2.0.6 (Available)      │
│                                        │
│ Release Notes:                         │
│ • Security patch for CVE-2025-1234     │
│ • Performance improvements             │
│ • Bug fixes                            │
│                                        │
│ [✓] Auto-update security patches       │
│ [ ] Auto-update feature releases       │
│                                        │
│ [Update Now] [Schedule Update]         │
└────────────────────────────────────────┘
```

**Recommendation:**
- Security Patches: Auto-update
- Feature Releases: Manual (after testing)

---

## Best Practices

### 1. Always Enable SSL

**Never:**
- HTTP without TLS
- Self-signed certificate in production

**Always:**
- Let's Encrypt or commercial certificate
- Auto-renewal enabled

### 2. Configure SMTP

**Why:**
- Password reset functionality
- Critical alerts via email
- User notifications

### 3. Regular Backups

**Daily:**
- Automatic backup at 03:00 AM

**Weekly:**
- Test backup (restore on test system)

**Monthly:**
- Create offline copy

### 4. Enable Audit Logging

**For compliance:**
- GDPR requirements
- SOC 2
- Forensics in security incidents

---

**Next step:** 10_TROUBLESHOOTING.md for problem resolution

**Version:** 1.0
**Date:** October 2025

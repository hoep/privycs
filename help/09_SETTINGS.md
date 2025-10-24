# System-Einstellungen

## Settings-Übersicht

**Wo finde ich das?** Settings (Zahnrad-Symbol) unten in der Seitenleiste

```
Settings
──────────────────────────────────────
SSL | System | OAuth | Email | Tools
```

---

## SSL/TLS Zertifikate

**Warum wichtig?**
HTTPS für sichere Verbindung zur Privycs-Oberfläche.

### Zertifikat hochladen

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

### Let's Encrypt (Automatisch)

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

## System-Konfiguration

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
- Aktivieren für Updates
- Alle User außer Admins werden ausgeloggt
- Nur Admins können sich anmelden

---

## OAuth-Provider

Siehe **08_USERS.md** für Details.

**Verfügbare Provider:**
- Google Workspace
- Microsoft Azure AD
- GitHub
- GitLab
- Generic OIDC

---

## E-Mail/SMTP Konfiguration

### SMTP-Server einrichten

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

### Benachrichtigungs-Einstellungen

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

**SMTP-Provider:**
- **Gmail**: smtp.gmail.com:587 (App-Password nötig)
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

**Nutzen:**
- IPs aus Logs analysieren
- Bedrohungs-Level checken
- Geo-Location bestimmen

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

**Wichtig:**
- Backups regelmäßig testen
- Offline-Kopie aufbewahren
- Vor großen Änderungen Backup machen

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

## Update-Verwaltung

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

**Empfehlung:**
- Security Patches: Auto-Update
- Feature Releases: Manuell (nach Testing)

---

## Best Practices

### 1. SSL immer aktiviert

**Niemals:**
- HTTP ohne TLS
- Self-signed Cert in Production

**Immer:**
- Let's Encrypt oder kommerzielles Cert
- Auto-Renewal aktiviert

### 2. SMTP konfigurieren

**Warum:**
- Passwort-Reset funktioniert
- Kritische Alerts per E-Mail
- User-Benachrichtigungen

### 3. Regelmäßige Backups

**Täglich:**
- Automatisches Backup um 03:00 AM

**Wöchentlich:**
- Backup testen (Restore auf Test-System)

**Monatlich:**
- Offline-Kopie erstellen

### 4. Audit Logging aktiviert

**Für Compliance:**
- GDPR Anforderungen
- SOC 2
- Forensik bei Security Incidents

---

**Nächster Schritt:** 10_TROUBLESHOOTING.md für Problemlösung

**Version:** 1.0
**Stand:** Oktober 2025

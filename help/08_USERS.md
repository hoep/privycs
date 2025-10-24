# Benutzerverwaltung

## Benutzer in Privycs

Privycs unterscheidet zwischen:
- **Admins**: Voller Zugriff auf alles
- **Operators**: Können Server/VPN verwalten
- **Viewers**: Nur lesender Zugriff

**Wo finde ich das?** Users (Benutzergruppen-Symbol) in der Seitenleiste

---

## Benutzer-Liste

```
┌──────────────────────────────────────────────────────────────┐
│ Users                                          [Add User]    │
├──────────────────────────────────────────────────────────────┤
│ Name              Email                Role     Status       │
├──────────────────────────────────────────────────────────────┤
│ Admin User        admin@example.com    Admin    ● Active    │
│ Max Mustermann    max@example.com      Operator ● Active    │
│ Sarah Schmidt     sarah@example.com    Viewer   ● Active    │
│ Tom Weber         tom@example.com      Operator ○ Disabled  │
└──────────────────────────────────────────────────────────────┘
```

---

## Neuen Benutzer anlegen

### Schritt 1: Add User

1. Users → "Add User" Button

### Schritt 2: Benutzer-Informationen

```
┌────────────────────────────────────────┐
│ Create User                            │
├────────────────────────────────────────┤
│ First Name: Max                        │
│ Last Name: Mustermann                  │
│ Email: max@example.com                 │
│ Password: **********                   │
│ Confirm Password: **********           │
│                                        │
│ Role:                                  │
│ ○ Admin (Full Access)                  │
│ ● Operator (Server/VPN Management)     │
│ ○ Viewer (Read Only)                   │
│                                        │
│ [✓] Require password change on login   │
│ [✓] Send welcome email                 │
│                                        │
│ [Cancel]              [Create User]    │
└────────────────────────────────────────┘
```

### Schritt 3: Berechtigungen (Optional)

**Fine-Grained Permissions:**
- Welche Server sichtbar
- Welche Aktionen erlaubt
- Welche Bereiche zugänglich

---

## Rollen und Berechtigungen

### Admin

**Kann alles:**
- ✓ Server hinzufügen/löschen
- ✓ Benutzer verwalten
- ✓ System-Einstellungen ändern
- ✓ Alle Logs sehen
- ✓ Sicherheits-Einstellungen

**Anzahl:** Minimal (1-2 Personen)

### Operator

**Kann:**
- ✓ Server verwalten
- ✓ Interfaces erstellen
- ✓ Peers hinzufügen
- ✓ Alerts ansehen
- ✗ Keine User-Verwaltung
- ✗ Keine System-Settings

**Anzahl:** Normale Team-Größe

### Viewer

**Kann nur lesen:**
- ✓ Dashboard ansehen
- ✓ Server-Status sehen
- ✓ Alerts durchsehen
- ✗ Nichts ändern/erstellen

**Anzahl:** Management, Stakeholder

---

## Passwort zurücksetzen

### User macht selbst (Forgot Password)

1. Login-Seite → "Forgot Password"
2. Email eingeben
3. Email mit Reset-Link erhalten
4. Neues Passwort setzen

### Admin setzt zurück

1. Users → [User wählen] → "Reset Password"
2. Neues temporäres Passwort generieren
3. User benachrichtigen
4. "Require change on login" aktivieren

---

## OAuth-Provider einrichten

**Unterstützt:**
- Google
- GitHub
- Microsoft/Azure AD
- GitLab
- Generic OIDC

**Vorteil:**
- Single Sign-On (SSO)
- Keine Passwort-Verwaltung
- Zentrale User-Kontrolle

### Google OAuth einrichten

1. Settings → OAuth Providers
2. "Add Provider" → Google
3. Client ID eingeben (von Google Cloud)
4. Client Secret eingeben
5. Redirect URI: `https://privycs.example.com/oauth/callback`
6. "Test Connection"
7. "Save"

**Users können nun mit Google-Account anmelden.**

---

## Multi-Faktor-Authentifizierung (MFA)

### TOTP (Empfohlen)

**Setup:**
1. User-Settings → Security → "Enable MFA"
2. QR-Code mit Authenticator App scannen (Google Authenticator, Authy, etc.)
3. Code eingeben zur Bestätigung
4. Recovery Codes speichern

**Bei jedem Login:**
- Email + Passwort eingeben
- TOTP-Code von App eingeben

### WebAuthn (Hardware-Key)

**Setup:**
1. User-Settings → Security → "Add Security Key"
2. USB-Key einstecken (YubiKey, etc.)
3. Browser-Dialog folgen
4. Key registriert

**Bei Login:**
- Email + Passwort
- Key einstecken und Button drücken

---

## Best Practices

### 1. Prinzip der geringsten Berechtigung

**Nur Admins:**
- CTO, Head of IT

**Operators:**
- IT-Team, DevOps

**Viewers:**
- Management, Compliance

### 2. MFA für alle Admins

**Obligatorisch:**
- Alle Admin-Accounts MÜSSEN MFA haben
- Keine Ausnahmen

### 3. Regelmäßige Reviews

**Quarterly prüfen:**
- Welche User sind noch aktiv?
- Welche Rollen sind noch passend?
- Ausgeschiedene Mitarbeiter löschen

### 4. Audit Logging

**Immer aktiviert:**
- Wer hat was geändert?
- Wann wurde Server gelöscht?
- Von welcher IP?

Settings → System → "Enable Audit Log"

---

**Nächster Schritt:** 09_SETTINGS.md für System-Einstellungen

**Version:** 1.0
**Stand:** Oktober 2025

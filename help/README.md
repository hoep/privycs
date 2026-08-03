# Privycs - Administrator Help (English)

Welcome to the English documentation for Privycs Enterprise VPN Management Platform.

## Overview

This documentation contains 13 comprehensive help documents for administrators:

### Documentation Index

| File | Topic | Lines | Description |
|------|-------|-------|-------------|
| **00_START.md** | Welcome & Getting Started | 471 | Introduction, navigation, quick start |
| **01_DASHBOARD.md** | Understanding Dashboard | 911 | Metrics, live status, charts |
| **02_SERVERS.md** | Server Management | 1,039 | Add, monitor, manage servers |
| **03_VPN_INTERFACES.md** | VPN Interfaces | 774 | Create and configure interfaces |
| **04_VPN_PEERS.md** | VPN Clients (Peers) | 947 | Add clients, mobile setup, traffic |
| **05_ROUTING.md** | Network Routing | 703 | 4-layer routing system |
| **06_SECURITY.md** | Security Monitoring | 294 | CrowdSec, Suricata, threats |
| **07_ALERTS.md** | Notifications | 150 | Alert management, filtering |
| **08_USERS.md** | User Management | 221 | Roles, OAuth, MFA |
| **09_SETTINGS.md** | System Settings | 302 | SSL, SMTP, backup, tools |
| **10_TROUBLESHOOTING.md** | Problem Solving | 435 | Common problems and solutions |
| **11_BEST_PRACTICES.md** | Best Practices | 474 | Recommendations, security, performance |

**Total:** 6,949 lines • 243 KB • 13 documents

---

## Recommended Reading Order

### For new administrators:

1. **00_START.md** - Welcome and first steps (15 min)
2. **01_DASHBOARD.md** - Understand basics (20 min)
3. **02_SERVERS.md** - Add first server (30 min)
4. **03_VPN_INTERFACES.md** - Create first interface (20 min)
5. **04_VPN_PEERS.md** - Connect first client (20 min)
6. **06_SECURITY.md** - Understand security (15 min)
7. **11_BEST_PRACTICES.md** - Read recommendations (20 min)

**Total time:** ~2.5 hours

### For experienced administrators:

- **05_ROUTING.md** - Advanced routing configuration
- **08_USERS.md** - Team management, OAuth setup
- **09_SETTINGS.md** - System optimization
- **10_TROUBLESHOOTING.md** - Reference when problems occur

---

## Quick Access

### "I want to..."

**...set up a VPN server**
→ 02_SERVERS.md → Section "Adding a Server"

**...create a VPN interface**
→ 03_VPN_INTERFACES.md → Section "Creating Interface"

**...add a VPN client**
→ 04_VPN_PEERS.md → Section "Adding Peer"

**...connect sites (Site-to-Site)**
→ 05_ROUTING.md → Section "Practical Example"

**...monitor security**
→ 06_SECURITY.md → Section "Security Center Navigation"

**...solve a problem**
→ 10_TROUBLESHOOTING.md → Find corresponding section

**...follow best practices**
→ 11_BEST_PRACTICES.md → Read entire document

---

## Documentation Features

### Highlights:

- **English**: All documents in clear, technical English
- **Practical**: Step-by-step guides with examples
- **Comprehensive**: From basics to advanced topics
- **Current**: Based on Privycs (October 2025)
- **User-friendly**: "Why is this important?" explanations
- **Troubleshooting**: Common problems and solutions
- **Best Practices**: Enterprise-grade recommendations

### Writing Style:

- Friendly, helpful tone
- Avoid jargon (or explain it)
- Practical real-world examples
- "Tip:" boxes for helpful hints
- "Warning:" boxes for cautions
- "Where do I find this?" navigation aids

---

## Technical Details

### Based on:

**Frontend:**
- `/home/privycs/projects/privycs/frontend/src/router/index.ts`
- `/home/privycs/projects/privycs/frontend/src/components/layout/Sidebar.vue`
- Vue.js component structure

**Actual UI Routes:**
- `/dashboard` - Enterprise VPN Dashboard
- `/servers` - Server management
- `/interfaces` - VPN interfaces
- `/peers` - VPN clients
- `/connectivity/*` - 4-layer routing (Networks, Templates, Groups, Assignments)
- `/security` - Security Center (CrowdSec, Suricata)
- `/alerts` - Alert management
- `/users` - User management
- `/settings/*` - System settings (SSL, OAuth, Email, Tools)

### Documentation Standard:

- **Format**: Markdown (.md)
- **Encoding**: UTF-8
- **Length**: 400-1,000 lines per document
- **Structure**: H1 title, H2 main sections, H3 subsections
- **Code blocks**: With syntax highlighting
- **Tables**: For structured data
- **ASCII art**: For visual representations

---

## Usage

### Integrate into Privycs:

The documentation can be integrated into the Privycs interface:

1. **Documentation View** (`/documentation`)
2. Markdown renderer (e.g. `marked.js`)
3. Sidebar navigation by document
4. Search function across all documents

### Export as PDF:

```bash
# Using pandoc (example)
for file in *.md; do
  pandoc "$file" -o "${file%.md}.pdf" --toc --number-sections
done
```

### Host as HTML:

```bash
# Using MkDocs (example)
mkdocs build
mkdocs serve
```

---

## Maintenance & Updates

### Version Control:

This documentation is part of the Privycs repository:
- **Location**: `/home/privycs/projects/privycs/help/`
- **Git**: Under version control
- **Updates**: Update with feature releases

### Update Guidelines:

**With each major release (X.0.0):**
- Check all documents for new features
- Update screenshots/examples
- Add new sections

**With minor releases (0.X.0):**
- Update affected documents
- Mention changelog in README.md

**With patch releases (0.0.X):**
- Only when documentation-relevant changes occur

---

## Feedback & Improvements

### Found an error?

- **GitHub Issues**: https://github.com/hoep/privycs/issues
- **Email**: docs@privycs.com
- **Format**: `[DOCS] Filename: Error description`

### Suggestions for improvement:

- Missing topics
- Unclear explanations
- Additional examples desired
- Translations to other languages

---

## Credits

**Created:** October 2025
**For:** Privycs Enterprise VPN Management Platform
**Language:** English
**Target audience:** System administrators, IT operators, network engineers

**Copyright © 2025-2026 Peter Hoellwarth.**
This documentation is part of Privycs and is provided under the same terms as
the software: the Elastic License 2.0 with a supplemental term. See the LICENSE
file distributed with Privycs.

---

## Quick Links

- **Privycs Website**: https://privycs.com
- **GitHub Repository**: https://github.com/hoep/privycs
- **Community Forum**: https://community.privycs.com
- **Support**: support@privycs.com
- **Docs**: docs@privycs.com

---

**Success with Privycs!**

Feel free to contact us with questions.

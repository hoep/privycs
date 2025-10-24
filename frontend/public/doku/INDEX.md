# Privycs 2.0 Documentation Index

**Version:** 0.6.2.1
**Last Updated:** October 23, 2025
**Status:** Production Documentation

---

## Quick Navigation

### Core Platform Documentation
- [Platform Overview](PLATFORM_OVERVIEW.md) - Complete system architecture and capabilities
- [Authentication System](AUTHENTICATION.md) - JWT, MFA, TOTP, Passkey implementation
- [Routing Architecture](ROUTING_CONCEPTS.md) - 4-layer routing system design

### VPN Management
- [WireGuard Management](WIREGUARD_MANAGEMENT.md) - Interface and peer management
- [VPN Features Roadmap](VPN_FEATURES_ROADMAP.md) - Planned VPN enhancements
- [Interface Types](WIREGUARD_INTERFACE_TYPES.md) - Full-tunnel, Site-to-Site, Overlay

### Security Features
- [Threat Detection](THREAT_DETECTION.md) - Suricata IDS and CrowdSec integration
- [IPS Analysis](IPS_ANALYSIS.md) - Intrusion Prevention System capabilities
- [Security Architecture](SECURITY_ARCHITECTURE.md) - Comprehensive security design

### API and Integration
- [API Reference](API_REFERENCE.md) - Complete REST API documentation
- [WebSocket Protocol](WEBSOCKET_PROTOCOL.md) - Agent-Gateway communication
- [Database Schema](DATABASE_SCHEMA.md) - Complete database documentation

### Deployment and Operations
- [Installation Guide](INSTALLATION_GUIDE.md) - System installation and setup
- [Configuration Management](CONFIGURATION_MANAGEMENT.md) - Agent and Gateway configuration
- [Monitoring and Metrics](MONITORING.md) - System health and performance monitoring

### Development
- [Development Standards](../CLAUDE.md) - ABSOLUTE VERBINDLICHE ENTWICKLUNGSRICHTLINIEN
- [Clean Architecture](CLEAN_ARCHITECTURE.md) - Domain-driven design principles
- [Testing Strategy](TESTING_STRATEGY.md) - Test coverage and quality standards

---

## Documentation Structure

```
/doku
├── INDEX.md                          # This file - navigation hub
├── ROUTING_CONCEPTS.md               # 4-layer routing architecture
├── PLATFORM_OVERVIEW.md              # Complete system capabilities
├── AUTHENTICATION.md                 # Authentication and authorization
├── WIREGUARD_MANAGEMENT.md           # VPN interface and peer management
├── VPN_FEATURES_ROADMAP.md           # Planned VPN features
├── WIREGUARD_INTERFACE_TYPES.md      # Interface type specifications
├── THREAT_DETECTION.md               # Suricata and CrowdSec integration
├── IPS_ANALYSIS.md                   # Intrusion Prevention System
├── SECURITY_ARCHITECTURE.md          # Security design and controls
├── API_REFERENCE.md                  # Complete API documentation
├── WEBSOCKET_PROTOCOL.md             # Agent-Gateway communication
├── DATABASE_SCHEMA.md                # Database design and migrations
├── INSTALLATION_GUIDE.md             # Installation and deployment
├── CONFIGURATION_MANAGEMENT.md       # Configuration system
├── MONITORING.md                     # Monitoring and observability
├── CLEAN_ARCHITECTURE.md             # Architecture principles
└── TESTING_STRATEGY.md               # Quality and testing standards
```

---

## Feature Categories

### 1. Core Platform (Implemented)
- Multi-agent architecture with WebSocket communication
- PostgreSQL database with TimescaleDB for time-series data
- RESTful API with JWT authentication
- Real-time WebSocket updates
- Vue 3 frontend with Tailwind CSS

### 2. VPN Management (Implemented)
- WireGuard interface CRUD operations
- Peer management with traffic statistics
- Configuration file generation
- systemd service integration
- Real-time connection monitoring

### 3. Routing Architecture (Implemented v0.6.2)
- Network catalog management
- Route template system
- Agent group organization
- Route assignments with verification
- Live kernel route discovery

### 4. Security Features (Implemented)
- Suricata IDS integration
- CrowdSec ban management
- Threat taxonomy (6 domains, 48+ categories)
- Geo-blocking capabilities
- Auto-ban functionality

### 5. Authentication (Implemented)
- Password authentication with bcrypt
- OAuth integration (Google, GitHub)
- TOTP multi-factor authentication
- Passkey (WebAuthn) support
- JWT token management

### 6. Monitoring (Implemented)
- Real-time system metrics
- Traffic analytics
- Connection health monitoring
- Alert system
- Dashboard with live updates

### 7. Planned Features (Roadmap)
- Kill Switch / Network Lock
- DNS Leak Protection
- Multi-Hop VPN
- Split Tunneling
- Automatic Server Selection
- QR Code peer provisioning

---

## Quick Start

### For Users
1. Read [Platform Overview](PLATFORM_OVERVIEW.md) for system capabilities
2. Follow [Installation Guide](INSTALLATION_GUIDE.md) for setup
3. Configure using [Configuration Management](CONFIGURATION_MANAGEMENT.md)
4. Explore [Routing Architecture](ROUTING_CONCEPTS.md) for networking

### For Developers
1. Review [Development Standards](../CLAUDE.md) - MANDATORY COMPLIANCE
2. Understand [Clean Architecture](CLEAN_ARCHITECTURE.md) principles
3. Study [API Reference](API_REFERENCE.md) for integration
4. Follow [Testing Strategy](TESTING_STRATEGY.md) for quality

### For Administrators
1. Install using [Installation Guide](INSTALLATION_GUIDE.md)
2. Configure [WireGuard Management](WIREGUARD_MANAGEMENT.md)
3. Set up [Threat Detection](THREAT_DETECTION.md)
4. Monitor with [Monitoring and Metrics](MONITORING.md)

---

## Document Relationships

### Primary Dependencies
```
PLATFORM_OVERVIEW.md
├── AUTHENTICATION.md (security subsystem)
├── WIREGUARD_MANAGEMENT.md (VPN subsystem)
├── ROUTING_CONCEPTS.md (routing subsystem)
├── THREAT_DETECTION.md (security monitoring)
└── MONITORING.md (observability subsystem)

API_REFERENCE.md
├── AUTHENTICATION.md (auth endpoints)
├── WIREGUARD_MANAGEMENT.md (VPN endpoints)
├── ROUTING_CONCEPTS.md (routing endpoints)
└── WEBSOCKET_PROTOCOL.md (real-time communication)

INSTALLATION_GUIDE.md
├── CONFIGURATION_MANAGEMENT.md (post-install config)
├── DATABASE_SCHEMA.md (database setup)
└── MONITORING.md (health checks)
```

### Feature Groupings
```
VPN Feature Set:
  WIREGUARD_MANAGEMENT.md
  VPN_FEATURES_ROADMAP.md
  WIREGUARD_INTERFACE_TYPES.md

Security Feature Set:
  THREAT_DETECTION.md
  IPS_ANALYSIS.md
  SECURITY_ARCHITECTURE.md
  AUTHENTICATION.md

Networking Feature Set:
  ROUTING_CONCEPTS.md
  WIREGUARD_INTERFACE_TYPES.md
  CONFIGURATION_MANAGEMENT.md
```

---

## Version History

### v0.6.2.1 (Current)
- Complete routing architecture implementation
- Live kernel route discovery
- Agent route synchronization
- Networks, Templates, Groups, Assignments

### v0.6.2
- Routing concept development
- Database schema for routing
- API endpoints for route management
- Frontend routing views

### v0.6.1
- WireGuard interface management
- Threat taxonomy implementation
- CrowdSec integration
- Authentication system

---

## Documentation Standards

### Compliance Requirements
All documentation MUST follow standards defined in [../CLAUDE.md](../CLAUDE.md):
- NO emojis or marketing terminology
- Technical accuracy and completeness
- Cross-references where relevant
- Code examples with proper formatting
- ABSOLUTE VERBINDLICHE REGELN compliance

### Document Format
- Markdown with GitHub-flavored syntax
- Clear section hierarchy
- Code blocks with language specification
- Cross-references using relative links
- Version and status information

### Update Process
1. Modify documentation files
2. Update INDEX.md if structure changes
3. Update version history
4. Verify cross-references
5. Commit with descriptive message (no emojis)

---

## Support and Contribution

### Getting Help
- Review relevant documentation section
- Check [Platform Overview](PLATFORM_OVERVIEW.md) for capabilities
- Consult [API Reference](API_REFERENCE.md) for technical details
- Review [Development Standards](../CLAUDE.md) for compliance

### Contributing to Documentation
- Follow [Development Standards](../CLAUDE.md)
- Maintain cross-references
- Update INDEX.md
- Use clear, technical language
- No emojis or marketing terms

---

**For the complete feature overview, see [PLATFORM_OVERVIEW.md](PLATFORM_OVERVIEW.md)**

**For development standards, see [../CLAUDE.md](../CLAUDE.md)**

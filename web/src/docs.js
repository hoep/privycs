// Documentation structure with Admin Guide, Technical Guide, and API Reference sections

export const adminNav = [
    {
        title: 'Getting Started',
        items: [
            { slug: 'overview', title: 'Platform Overview', file: 'overview.md' },
            { slug: 'installation', title: 'Installation', file: 'installation.md' },
            { slug: 'getting-started', title: 'First Steps', file: 'getting-started.md' },
        ]
    },
    {
        title: 'Agent & Client',
        items: [
            { slug: 'agent-guide', title: 'Agent Guide', file: 'agent-guide.md' },
            { slug: 'connect-guide', title: 'Privycs Connect Guide', file: 'connect-guide.md' },
            { slug: 'desktop-client', title: 'Desktop VPN Client', file: 'desktop-client.md' },
            { slug: 'android-client', title: 'Android VPN Client', file: 'android-client.md' },
            { slug: 'ios-client', title: 'iOS VPN Client', file: 'ios-client.md' },
            { slug: 'proxmox-guide', title: 'Proxmox Deployment', file: 'proxmox-guide.md' },
        ]
    },
    {
        title: 'VPN Configuration',
        items: [
            { slug: 'vpn-wireguard', title: 'WireGuard Guide', file: 'vpn-wireguard.md' },
            { slug: 'vpn-openvpn', title: 'OpenVPN Guide', file: 'vpn-openvpn.md' },
            { slug: 'vpn-ipsec', title: 'IPSec / IKEv2 Guide', file: 'vpn-ipsec.md' },
            { slug: 'vpn-unified', title: 'Site-to-Site & Unified', file: 'vpn-unified.md' },
        ]
    },
    {
        title: 'Privacy & Overlay',
        items: [
            { slug: 'overlay-privacy', title: 'Privacy Overlay Guide', file: 'overlay-privacy.md' },
        ]
    },
    {
        title: 'Security & Compliance',
        items: [
            { slug: 'security-center', title: 'Security Center', file: 'security-center.md' },
            { slug: 'security-deployment', title: 'CrowdSec & Suricata', file: 'security-deployment.md' },
            { slug: 'pq-safety', title: 'PQ Safety', file: 'pq-safety.md' },
            { slug: 'compliance', title: 'Device Posture & Flows', file: 'compliance.md' },
            { slug: 'audit-log', title: 'Audit Log', file: 'audit-log.md' },
        ]
    },
    {
        title: 'Network & Connectivity',
        items: [
            { slug: 'connectivity', title: 'Connectivity & Routing', file: 'connectivity.md' },
            { slug: 'web-access', title: 'Web Access', file: 'web-access.md' },
        ]
    },
    {
        title: 'Users & Access',
        items: [
            { slug: 'users-access', title: 'Users & Access Control', file: 'users-access.md' },
        ]
    },
    {
        title: 'Monitoring',
        items: [
            { slug: 'monitoring', title: 'Monitoring & Analytics', file: 'monitoring.md' },
        ]
    },
    {
        title: 'Backup & Recovery',
        items: [
            { slug: 'backup-restore', title: 'Backup & Disaster Recovery', file: 'backup-restore.md' },
        ]
    },
    {
        title: 'Administration',
        items: [
            { slug: 'settings', title: 'Settings Reference', file: 'settings.md' },
            { slug: 'changelog', title: 'Changelog', file: 'changelog.md' },
            { slug: 'competitive-analysis', title: 'Competitive Analysis', file: 'competitive-analysis.md' },
        ]
    },
    {
        title: 'Legal',
        items: [
            { slug: 'legal-notice', title: 'Legal Notice', file: 'legal-notice.md' },
            { slug: 'privacy', title: 'Privacy Policy', file: 'privacy.md' },
            { slug: 'android-client-privacy', title: 'Android App Privacy Policy', file: 'android-client-privacy.md' },
            { slug: 'ios-client-privacy', title: 'iOS App Privacy Policy', file: 'ios-client-privacy.md' },
            { slug: 'desktop-client-privacy', title: 'Desktop App Privacy Policy', file: 'desktop-client-privacy.md' },
        ]
    },
]

export const techNav = [
    {
        title: 'Architecture',
        items: [
            { slug: 'tech-architecture', title: 'System Architecture', file: 'tech-architecture.md' },
        ]
    },
    {
        title: 'Backend',
        items: [
            { slug: 'tech-gateway', title: 'Gateway Internals', file: 'tech-gateway.md' },
            { slug: 'tech-agent', title: 'Agent Internals', file: 'tech-agent.md' },
            { slug: 'tech-connect', title: 'Privycs Connect Client', file: 'tech-connect.md' },
        ]
    },
    {
        title: 'Protocols',
        items: [
            { slug: 'tech-websocket', title: 'WebSocket Protocol', file: 'tech-websocket.md' },
            { slug: 'peer-health-reporting', title: 'Peer Health Reporting', file: 'peer-health-reporting.md' },
        ]
    },
    {
        title: 'Frontend',
        items: [
            { slug: 'tech-frontend', title: 'Frontend Architecture', file: 'tech-frontend.md' },
        ]
    },
    {
        title: 'Database',
        items: [
            { slug: 'tech-database', title: 'Schema & Retention', file: 'tech-database.md' },
        ]
    },
]

export const apiNav = [
    {
        title: 'Authentication',
        items: [
            { slug: 'api-authentication', title: 'Auth, MFA & OAuth', file: 'api-authentication.md' },
            { slug: 'api-users', title: 'Users & Agents', file: 'api-users.md' },
        ]
    },
    {
        title: 'VPN Management',
        items: [
            { slug: 'api-wireguard', title: 'WireGuard API', file: 'api-wireguard.md' },
            { slug: 'api-openvpn', title: 'OpenVPN API', file: 'api-openvpn.md' },
            { slug: 'api-ipsec', title: 'IPSec / IKEv2 API', file: 'api-ipsec.md' },
            { slug: 'api-vpn-unified', title: 'Unified VPN API', file: 'api-vpn-unified.md' },
        ]
    },
    {
        title: 'Overlay & Shields',
        items: [
            { slug: 'api-overlay', title: 'Overlay & Shield API', file: 'api-overlay.md' },
        ]
    },
    {
        title: 'Security & Access',
        items: [
            { slug: 'api-security', title: 'Security & Compliance', file: 'api-security.md' },
            { slug: 'api-access-control', title: 'Access Control & Groups', file: 'api-access-control.md' },
        ]
    },
    {
        title: 'Infrastructure',
        items: [
            { slug: 'api-connectivity', title: 'Connectivity & DNS', file: 'api-connectivity.md' },
            { slug: 'api-web-access', title: 'Web Access API', file: 'api-web-access.md' },
            { slug: 'api-system', title: 'System & Settings', file: 'api-system.md' },
            { slug: 'api-tools', title: 'Tools & Cloud IPs', file: 'api-tools.md' },
            { slug: 'api-connect', title: 'Connect Enrollment', file: 'api-connect.md' },
        ]
    },
]

// Build flat lookups and navigation helpers
function buildIndex(sections) {
    const bySlug = {}
    const allItems = sections.flatMap(g => g.items)
    sections.forEach(group => {
        group.items.forEach(item => {
            bySlug[item.slug] = item
        })
    })
    return { bySlug, allItems }
}

const adminIndex = buildIndex(adminNav)
const techIndex = buildIndex(techNav)
const apiIndex = buildIndex(apiNav)

// Combined slug lookup
export const docsBySlug = { ...adminIndex.bySlug, ...techIndex.bySlug, ...apiIndex.bySlug }

// Determine which guide a slug belongs to
export function getGuideType(slug) {
    if (adminIndex.bySlug[slug]) return 'admin'
    if (techIndex.bySlug[slug]) return 'tech'
    if (apiIndex.bySlug[slug]) return 'api'
    return 'admin'
}

// Get navigation for current guide
export function getNavForGuide(type) {
    if (type === 'tech') return techNav
    if (type === 'api') return apiNav
    return adminNav
}

// Build prev/next within same guide
export function getPrevNext(slug) {
    const guideType = getGuideType(slug)
    let items
    if (guideType === 'tech') items = techIndex.allItems
    else if (guideType === 'api') items = apiIndex.allItems
    else items = adminIndex.allItems
    const idx = items.findIndex(i => i.slug === slug)
    return {
        prev: idx > 0 ? items[idx - 1] : null,
        next: idx < items.length - 1 ? items[idx + 1] : null
    }
}

// Documentation structure - maps slugs to markdown files and navigation
export const docsNav = [
    {
        title: 'Getting Started',
        items: [
            { slug: 'overview', title: 'Platform Overview', file: 'overview.md' },
            { slug: 'getting-started', title: 'Getting Started', file: 'getting-started.md' },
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
            { slug: 'compliance', title: 'Device Posture & Flows', file: 'compliance.md' },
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
        title: 'Administration',
        items: [
            { slug: 'settings', title: 'Settings Reference', file: 'settings.md' },
            { slug: 'competitive-analysis', title: 'Competitive Analysis', file: 'competitive-analysis.md' },
        ]
    },
]

// Flat lookup: slug -> item
export const docsBySlug = {}
docsNav.forEach(group => {
    group.items.forEach(item => {
        docsBySlug[item.slug] = item
    })
})

// Build prev/next navigation
const allItems = docsNav.flatMap(g => g.items)
export function getPrevNext(slug) {
    const idx = allItems.findIndex(i => i.slug === slug)
    return {
        prev: idx > 0 ? allItems[idx - 1] : null,
        next: idx < allItems.length - 1 ? allItems[idx + 1] : null
    }
}

// Centralised SEO model. Used by App.vue (per-route <head> via
// @unhead/vue, rendered statically into every prerendered route by
// vite-ssg) and to enumerate routes for prerendering + the sitemap.

import { adminNav, techNav, apiNav } from './docs.js'
import { blogPosts } from './docs-blog.js'

export const SITE = {
  name: 'Privycs VPN',
  url: 'https://www.privycs.com',
  defaultTitle: 'Privycs VPN — One client for every protocol and every VPN server',
  defaultDescription:
    'Privycs VPN is a self-hosted-friendly VPN client for Android, Windows, macOS and Linux. Run WireGuard, AmneziaWG, OpenVPN and IPSec/IKEv2 from any provider or your own server, with VPN pools, fine-grained on-demand automation, automatic failover and a hardcore kill switch. No accounts, no tracking, no ads.',
  ogImage: '/privycs.png',
  twitter: '@privycs',
  locale: 'en',
}

// Marketing / static routes with hand-written, keyword-rich titles
// and ≤160-char meta descriptions.
const STATIC = {
  '/': {
    title: 'Privycs — Self-Hosted Multi-Protocol VPN Management Platform',
    description:
      'Self-hosted platform to manage WireGuard, AmneziaWG, OpenVPN & IPSec/IKEv2 across all sites from one gateway — threat detection, privacy overlay & compliance.',
  },
  '/app': {
    title: 'Privycs VPN Apps — Universal VPN client for every platform',
    description:
      'One app, four protocols, any provider or self-hosted server. VPN pools, fine-grained per-Wi-Fi on-demand rules and automatic failover on Android, Windows, macOS and Linux.',
  },
  '/app/android': {
    title: 'Privycs VPN for Android — 4 protocols, on-demand automation',
    description:
      'WireGuard, AmneziaWG, OpenVPN and IPSec/IKEv2 in one Android app. Fine-grained Connect-on-Demand by Wi-Fi name, widgets, Quick-Settings tile and a hardcore kill switch.',
  },
  '/app/ios': {
    title: 'Privycs VPN for iOS — 4 protocols in one NetworkExtension app',
    description:
      'WireGuard, AmneziaWG, OpenVPN and IPSec/IKEv2 in one iPhone & iPad app. On-demand rules by Wi-Fi name, VPN pools with rotation, encrypted cross-platform backup and a leak killswitch.',
  },
  '/app/windows': {
    title: 'Privycs VPN for Windows — every protocol in one signed app',
    description:
      'Windows 10/11 VPN client for WireGuard, AmneziaWG, OpenVPN and IPSec/IKEv2 with a WFP kill switch and a privileged helper that runs obfuscated tunnels for you.',
  },
  '/app/macos': {
    title: 'Privycs VPN for macOS — native, Apple Silicon & Intel',
    description:
      'macOS VPN client with WireGuard and AmneziaWG statically linked in-process (no Homebrew), plus OpenVPN and IPSec/IKEv2 and a pf-backed kill switch.',
  },
  '/app/linux': {
    title: 'Privycs VPN for Linux — native GTK, system tray',
    description:
      'Native Linux VPN client for WireGuard, OpenVPN and IPSec/IKEv2 out of the box, AmneziaWG via the system awg-quick userland, with an iptables kill switch.',
  },
  '/blog': {
    title: 'Privycs Blog — VPN engineering, protocols & privacy',
    description:
      'Deep dives on VPN protocols, post-quantum safety, split tunnel, connection pools and the engineering behind the Privycs clients and gateway.',
  },
  '/ipv6-test': {
    title: 'IPv6 Leak Test — Privycs',
    description:
      'Quick IPv6 connectivity and leak check to verify your VPN is not exposing your real IPv6 address.',
  },
  '/app/pricing': {
    title: 'Privycs VPN — Pricing & Pro features',
    description:
      'Free forever for one VPN. Pro (€9.99 one-time) adds multi-protocol failover, network rules, gateway download and connection pools. €19.99 cross-platform bundle unlocks Android, Desktop and iOS with a single license key.',
  },
}

// Flatten the docs navigation into slug → title.
function docsIndex() {
  const out = {}
  for (const nav of [adminNav, techNav, apiNav]) {
    if (!Array.isArray(nav)) continue
    for (const section of nav) {
      for (const item of section.items || []) {
        if (item.slug) out[item.slug] = item.title || item.slug
      }
    }
  }
  return out
}
const DOCS = docsIndex()
const BLOG = Object.fromEntries(blogPosts.map((p) => [p.slug, p]))

function clip(s, n = 160) {
  if (!s) return ''
  s = String(s).replace(/\s+/g, ' ').trim()
  return s.length <= n ? s : s.slice(0, n - 1).trimEnd() + '…'
}

// Resolve the SEO record for a given path. Pure + SSR-safe.
export function seoForPath(path) {
  const p = (path || '/').replace(/\/+$/, '') || '/'

  if (STATIC[p]) return { ...STATIC[p], path: p }

  const docMatch = p.match(/^\/docs\/(.+)$/)
  if (docMatch || p === '/docs') {
    const slug = docMatch ? docMatch[1] : 'overview'
    const title = DOCS[slug]
    return {
      path: p,
      title: title ? `${title} — Privycs Docs` : 'Privycs Documentation',
      description: title
        ? clip(`${title} — official Privycs documentation: setup, configuration and reference for the Privycs VPN platform.`)
        : SITE.defaultDescription,
      doc: true,
      docTitle: title || 'Documentation',
    }
  }

  const blogMatch = p.match(/^\/blog\/(.+)$/)
  if (blogMatch) {
    const post = BLOG[blogMatch[1]]
    if (post) {
      return {
        path: p,
        title: `${post.title} — Privycs Blog`,
        description: clip(post.excerpt || post.description || SITE.defaultDescription),
        blog: post,
      }
    }
  }

  return { path: p, title: SITE.defaultTitle, description: SITE.defaultDescription }
}

const ORG_ID = SITE.url + '/#org'
const WEBSITE_ID = SITE.url + '/#website'

function breadcrumb(items) {
  return {
    '@type': 'BreadcrumbList',
    itemListElement: items.map(([name, item], i) => ({
      '@type': 'ListItem',
      position: i + 1,
      name,
      item,
    })),
  }
}

// Build the JSON-LD @graph for a resolved SEO record. Always carries
// Organization + WebSite (sitewide identity, owned here so it is not
// duplicated elsewhere); adds the page-type-specific node.
function jsonLdGraph(s, url, img) {
  const graph = [
    {
      '@type': 'Organization',
      '@id': ORG_ID,
      name: SITE.name,
      url: SITE.url,
      logo: SITE.url + '/privycs.png',
      sameAs: ['https://github.com/hoep/privycs-vpn'],
    },
    {
      '@type': 'WebSite',
      '@id': WEBSITE_ID,
      name: SITE.name,
      url: SITE.url,
      publisher: { '@id': ORG_ID },
    },
  ]

  if (s.path === '/' || s.path === '/app' || s.path.startsWith('/app/')) {
    graph.push({
      '@type': 'SoftwareApplication',
      name: 'Privycs VPN',
      operatingSystem: 'Android, iOS, Windows, macOS, Linux',
      applicationCategory: 'SecurityApplication',
      url: SITE.url + '/app',
      description: SITE.defaultDescription,
      offers: { '@type': 'Offer', price: '0', priceCurrency: 'USD' },
      publisher: { '@id': ORG_ID },
    })
  }

  if (s.blog) {
    graph.push({
      '@type': 'BlogPosting',
      headline: s.blog.title,
      description: s.description,
      datePublished: s.blog.date,
      dateModified: s.blog.date,
      articleSection: s.blog.category,
      author: { '@id': ORG_ID },
      publisher: { '@id': ORG_ID },
      image: img,
      url,
      mainEntityOfPage: url,
    })
    graph.push(
      breadcrumb([
        ['Home', SITE.url + '/'],
        ['Blog', SITE.url + '/blog'],
        [s.blog.title, url],
      ]),
    )
  } else if (s.path === '/blog') {
    graph.push({
      '@type': 'Blog',
      '@id': SITE.url + '/blog#blog',
      name: 'Privycs Blog',
      url: SITE.url + '/blog',
      publisher: { '@id': ORG_ID },
    })
  }

  if (s.doc) {
    graph.push({
      '@type': 'TechArticle',
      headline: s.docTitle,
      description: s.description,
      url,
      mainEntityOfPage: url,
      author: { '@id': ORG_ID },
      publisher: { '@id': ORG_ID },
    })
    graph.push(
      breadcrumb([
        ['Home', SITE.url + '/'],
        ['Docs', SITE.url + '/docs'],
        [s.docTitle, url],
      ]),
    )
  }

  return { '@context': 'https://schema.org', '@graph': graph }
}

// Build the full <head> tag set for @unhead/vue for a given path.
export function headForPath(path) {
  const s = seoForPath(path)
  const url = SITE.url + (s.path === '/' ? '/' : s.path)
  // Per-post social image when available; otherwise the site default.
  const img =
    SITE.url + (s.blog && s.blog.image ? s.blog.image : SITE.ogImage)
  const isArticle = !!s.blog

  const meta = [
    { name: 'description', content: s.description },
    { name: 'robots', content: 'index,follow,max-image-preview:large' },
    { property: 'og:type', content: isArticle ? 'article' : 'website' },
    { property: 'og:site_name', content: SITE.name },
    { property: 'og:title', content: s.title },
    { property: 'og:description', content: s.description },
    { property: 'og:url', content: url },
    { property: 'og:image', content: img },
    { property: 'og:locale', content: 'en_US' },
    { name: 'twitter:card', content: 'summary_large_image' },
    { name: 'twitter:site', content: SITE.twitter },
    { name: 'twitter:creator', content: SITE.twitter },
    { name: 'twitter:title', content: s.title },
    { name: 'twitter:description', content: s.description },
    { name: 'twitter:image', content: img },
  ]

  if (isArticle) {
    meta.push(
      { property: 'article:published_time', content: s.blog.date },
      { property: 'article:modified_time', content: s.blog.date },
      { property: 'article:author', content: SITE.name },
      { property: 'article:section', content: s.blog.category || 'Engineering' },
    )
  }

  return {
    title: s.title,
    link: [{ rel: 'canonical', href: url }],
    meta,
    script: [
      {
        type: 'application/ld+json',
        children: JSON.stringify(jsonLdGraph(s, url, img)),
      },
    ],
  }
}

// Every route to statically prerender + list in the sitemap.
export function allPrerenderRoutes() {
  const routes = new Set(['/', '/app', '/blog', '/ipv6-test', '/app/pricing'])
  for (const os of ['android', 'ios', 'windows', 'macos', 'linux']) routes.add(`/app/${os}`)
  for (const slug of Object.keys(DOCS)) routes.add(`/docs/${slug}`)
  routes.add('/docs/overview')
  for (const slug of Object.keys(BLOG)) routes.add(`/blog/${slug}`)
  return [...routes]
}

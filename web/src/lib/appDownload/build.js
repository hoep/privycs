/* Privycs VPN app-download pages — page builder.
 *
 * Ported from the design package's renderer (app-download.js) so the markup
 * matches the namespaced stylesheet 1:1, but driven by the real content module
 * and wired to the site's routes (/app, /app/:os, /docs/*) instead of the
 * package's placeholder links/downloads. Returns an HTML string rendered via
 * v-html in setup (so vite-ssg pre-renders it for SEO). */
import { M } from './marks.js'
import {
  PLATFORM_ORDER, PLATFORMS, INCLUDED, PROTO_LINE,
  pricingTiers, PRICING_NOTE, FAQ,
  COMPARE_SECTIONS, COMPARE_TIERS, PRICING_FAQ,
} from './content.js'

const LOGO = '/privycs.png'
const GH = 'https://github.com/hoep/privycs-vpn'
const platLink = (k) => `/app/${k}`

function githubSVG() {
  return '<svg viewBox="0 0 24 24" fill="currentColor"><path d="M12 .5C5.7.5.5 5.7.5 12c0 5.1 3.3 9.4 7.9 10.9.6.1.8-.25.8-.56v-2c-3.2.7-3.9-1.5-3.9-1.5-.5-1.3-1.3-1.7-1.3-1.7-1-.7.1-.7.1-.7 1.2.1 1.8 1.2 1.8 1.2 1 1.8 2.7 1.3 3.4 1 .1-.8.4-1.3.7-1.6-2.6-.3-5.2-1.3-5.2-5.7 0-1.3.4-2.3 1.2-3.1-.1-.3-.5-1.5.1-3 0 0 1-.3 3.2 1.2a11 11 0 015.8 0c2.2-1.5 3.2-1.2 3.2-1.2.6 1.5.2 2.7.1 3 .8.8 1.2 1.8 1.2 3.1 0 4.4-2.7 5.4-5.2 5.7.4.3.8 1 .8 2.1v3.2c0 .3.2.7.8.5A11.5 11.5 0 0023.5 12C23.5 5.7 18.3.5 12 .5z"/></svg>'
}

function section(id, num, kick, h2, rmeta, body) {
  return '<section class="block" id="' + id + '"><div class="wrap">' +
    '<div class="sec-head reveal"><div class="l">' +
      '<span class="kicker"><span class="br">[</span> <span class="num">' + num + '</span> <span class="sl">//</span> ' + kick + ' <span class="br">]</span></span>' +
      '<h2 class="sec-h2">' + h2 + '</h2></div>' +
      (rmeta ? '<div class="r">' + rmeta + '</div>' : '') +
    '</div>' + body + '</div></section>'
}

function navHTML() {
  return '' +
  '<div class="strip"><div class="wrap">' +
    '<span class="live"><span class="dot"></span> client · 5 platforms · no account required</span>' +
    '<span class="right mono"><span><b>4</b> protocols</span><span><b>5</b> platforms</span><span>one-time</span><span>open source</span></span>' +
  '</div></div>' +
  '<nav><div class="wrap">' +
    '<a class="brand" href="/app"><img src="' + LOGO + '" alt="Privycs"><b>Privycs</b><span class="sub">VPN</span><span class="tag">CLIENT</span></a>' +
    '<div class="nav-links">' +
      '<a href="/app">Overview</a>' +
      PLATFORM_ORDER.map((k) => '<a href="' + platLink(k) + '">' + PLATFORMS[k].name + '</a>').join('') +
    '</div>' +
    '<div class="nav-cta">' +
      '<button class="theme-tgl" id="themeTgl" type="button" aria-label="Toggle light/dark"></button>' +
      '<a class="nav-switch" href="/"><span class="teal">◆</span> Server <span class="ar">↗</span></a>' +
      '<a class="btn btn-primary" href="#pricing">' + M.icon('star', 'i') + 'Pricing</a>' +
    '</div>' +
  '</div></nav>'
}

function mockHTML(p) {
  if (p.device === 'phone') {
    return '<div class="mock-wrap reveal"><div class="mock-glow"></div>' +
      '<div class="device"><div class="notch"></div><div class="screen">' +
        '<div class="scr-top"><span class="net">●●● Public Wi-Fi</span><span>21:04</span></div>' +
        '<div class="scr-head"><img src="' + LOGO + '" alt=""><div><b>Privycs VPN</b><small>' + p.name.toLowerCase() + ' · self-hosted · de-fra</small></div></div>' +
        '<div class="ring-wrap"><div class="ring">' +
          '<svg viewBox="0 0 148 148"><circle class="rc-track" cx="74" cy="74" r="64"/><circle class="rc-prog" cx="74" cy="74" r="64"/></svg>' +
          '<div class="spin"></div><div class="core">' +
            '<svg class="sh" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round"><path d="M12 3l8 3v5c0 5-3.4 8-8 10-4.6-2-8-5-8-10V6z"/><path d="M9 12l2 2 4-4"/></svg>' +
            '<span class="pct mono">AES-256</span></div></div>' +
          '<div class="scr-status"><div class="s1">Connected</div><div class="s2">AmneziaWG · auto-failover</div></div></div>' +
        '<div class="scr-pool">' +
          '<div class="p"><span class="pm">' + M.MARK.wireguard + '</span><small>wg</small></div>' +
          '<div class="p active"><span class="pm">' + M.MARK.amneziawg + '</span><small>awg</small></div>' +
          '<div class="p"><span class="pm">' + M.MARK.openvpn + '</span><small>ovpn</small></div>' +
          '<div class="p"><span class="pm">' + M.MARK.ipsec + '</span><small>ipsec</small></div>' +
        '</div>' +
        '<div class="scr-meta"><span>↓ <b>12.4 MB/s</b></span><span>pool · 4 nodes</span><span>↑ <b>1.3 MB/s</b></span></div>' +
        '<div class="scr-nav">' +
          '<i class="on"><svg viewBox="0 0 24 24"><path d="M12 3l8 3v5c0 5-3.4 8-8 10-4.6-2-8-5-8-10V6z"/></svg></i>' +
          '<i><svg viewBox="0 0 24 24"><path d="M4 7l8-4 8 4-8 4-8-4zM4 7v6l8 4 8-4V7"/></svg></i>' +
          '<i><svg viewBox="0 0 24 24"><path d="M10.5 6h9.75M3.75 6H7.5m3 12h9.75m-13.5 0H3.75m13.5-6H21M3.75 12H14"/></svg></i>' +
          '<i><svg viewBox="0 0 24 24"><circle cx="12" cy="12" r="3"/><path d="M19 12a7 7 0 00-.1-1l2-1.5-2-3.5-2.4 1a7 7 0 00-1.7-1l-.4-2.5h-4l-.4 2.5a7 7 0 00-1.7 1l-2.4-1-2 3.5 2 1.5a7 7 0 000 2l-2 1.5 2 3.5 2.4-1a7 7 0 001.7 1l.4 2.5h4l.4-2.5a7 7 0 001.7-1l2.4 1 2-3.5-2-1.5a7 7 0 00.1-1z"/></svg></i>' +
        '</div>' +
      '</div></div>' +
      '<div class="float-badge"><span class="dot"></span>kill switch · armed</div>' +
      '<div class="float-tag"><span class="teal">▍</span> on-demand · Public Wi-Fi</div>' +
    '</div>'
  }
  return '<div class="mock-wrap reveal"><div class="mock-glow"></div>' +
    '<div class="winmock">' +
      '<div class="wm-bar"><span class="tl3"><i></i><i></i><i></i></span><span class="wt">Privycs VPN · <b>' + p.name + '</b></span></div>' +
      '<div class="wm-body">' +
        '<div class="wm-side">' +
          '<div class="si on">' + M.icon('shield', 'd') + 'Connect</div>' +
          '<div class="si"><span class="pm">' + M.MARK.amneziawg + '</span>AmneziaWG</div>' +
          '<div class="si"><span class="pm">' + M.MARK.wireguard + '</span>WireGuard</div>' +
          '<div class="si"><span class="pm">' + M.MARK.openvpn + '</span>OpenVPN</div>' +
          '<div class="si"><span class="pm">' + M.MARK.ipsec + '</span>IPSec</div>' +
          '<div class="si">' + M.icon('cog', 'd') + 'Settings</div>' +
        '</div>' +
        '<div class="wm-main">' +
          '<div class="wm-ring"><svg viewBox="0 0 118 118"><circle class="t" cx="59" cy="59" r="51"/><circle class="p" cx="59" cy="59" r="51"/></svg>' +
            '<div class="core"><svg viewBox="0 0 24 24"><path d="M12 3l8 3v5c0 5-3.4 8-8 10-4.6-2-8-5-8-10V6z"/><path d="M9 12l2 2 4-4"/></svg></div></div>' +
          '<div class="wm-st">Connected</div><div class="wm-sub">AmneziaWG · de-fra · kill-switch</div>' +
          '<div class="wm-row"><span class="c"><span class="pm">' + M.MARK.amneziawg + '</span>pool EU</span><span class="c">↓ 12.4 MB/s</span><span class="c">↑ 1.3 MB/s</span></div>' +
        '</div>' +
      '</div>' +
    '</div>' +
    '<div class="wm-tray"><span class="dot"></span>tray · armed</div>' +
  '</div>'
}

function heroHTML(key, p) {
  return '<header class="hero" id="top"><div class="wrap">' +
    '<div class="crumb"><a href="/app">Privycs VPN</a><span class="sep">/</span><a href="/app">Get the app</a><span class="sep">/</span><span class="cur">' + p.name + '</span></div>' +
    '<div class="hero-grid"><div class="hero-copy">' +
      '<div class="plat-glyph"><span class="gi">' + M.plat(key) + '</span><span class="gt"><b>DOWNLOAD</b>' + p.store + ' · ' + p.tagline + '</span></div>' +
      '<h1 class="h1">Privycs VPN<br>for <span class="em">' + p.name + '</span>.</h1>' +
      '<p class="hero-lead">' + p.lead + '</p>' +
      '<div class="hero-cta">' +
        '<a class="btn btn-primary btn-lg" href="' + p.docs + '">' + M.icon(p.primaryIcon, 'i') + p.primaryLabel + '</a>' +
        '<a class="btn btn-ghost btn-lg" href="' + GH + '" target="_blank" rel="noopener">' + githubSVG() + 'View source</a>' +
      '</div>' +
      '<div class="dl-meta">' + p.meta.map((m) => '<span class="m">' + m[0] + ' <b>' + m[1] + '</b></span>').join('') +
        '<span class="m"><span class="teal">●</span> no account</span></div>' +
    '</div>' + mockHTML(p) + '</div>' +
  '</div></header>'
}

function switcherHTML(cur) {
  return '<div class="switcher"><div class="wrap">' + PLATFORM_ORDER.map((k) => {
    const pp = PLATFORMS[k]
    return '<a class="sw' + (k === cur ? ' active' : '') + '" href="' + platLink(k) + '">' +
      '<span class="si">' + M.plat(k) + '</span><span class="st"><b>' + pp.name + '</b><small>' + pp.tagline + '</small></span></a>'
  }).join('') + '</div></div>'
}

function stepsHTML(p) {
  return section('install', '01', 'INSTALL', 'Up and running in three steps.', p.name + ' · ' + p.store,
    '<div class="steps steps-3">' + p.steps.map((s, i) =>
      '<div class="step reveal"><div class="sn">/0' + (i + 1) + '</div>' + M.icon(s.ic, 'si') + '<h4>' + s.t + '</h4><p>' + s.d + '</p></div>',
    ).join('') + '</div>')
}

function reqHTML(p) {
  return section('requirements', '02', 'REQUIREMENTS & SECURITY', 'System requirements and a real kill switch.', 'AmneziaWG built in · GPL-3',
    '<div class="two">' +
      '<div class="panel reveal"><div class="ph"><b>System requirements</b><span class="tag">' + p.name + '</span></div>' +
        '<div class="verify">' + p.req.map((r) => '<div class="vrow">' + M.icon('check', 'ck') + r + '</div>').join('') + '</div></div>' +
      '<div class="panel reveal"><div class="ph"><b>Protocols &amp; security</b><span class="tag">built in</span></div>' +
        '<div class="verify">' + p.security.map((s) =>
          '<div class="vrow vrow-stack">' + M.icon('shield', 'ck') + '<span><b>' + s.t + '</b><small>' + s.d + '</small></span></div>',
        ).join('') + '</div></div>' +
    '</div>')
}

function inclHTML() {
  return section('included', '03', 'WHAT YOU GET', 'The same client. Every feature, everywhere.', '6 capabilities',
    '<div class="incl-grid">' + INCLUDED.map((x) =>
      '<div class="incl reveal"><div class="ih">' + M.icon(x.ic, 'ic') + '<b>' + x.t + '</b></div><p>' + x.d + '</p></div>',
    ).join('') + '</div>' +
    '<div class="protos-line">' + PROTO_LINE.map((m) =>
      '<span class="pc"><span class="pm">' + M.MARK[m[0]] + '</span>' + m[1] + ' <small>' + m[2] + '</small></span>',
    ).join('') + '</div>')
}

function cmpCell(v, best) {
  const cls = 'cell' + (best ? ' best' : '')
  if (v === true) return '<span class="' + cls + '"><span class="yes">' + M.icon('check', 'ck') + '</span></span>'
  if (v === false) return '<span class="' + cls + '"><span class="no">—</span></span>'
  return '<span class="' + cls + '"><span class="txt">' + v + '</span></span>'
}

function compareHTML() {
  const head = '<div class="cmp-row cmp-h"><span class="ft">Feature</span>' +
    COMPARE_TIERS.map((t) => '<span class="cell' + (t.best ? ' best' : '') + '">' + t.label + '</span>').join('') + '</div>'
  const body = COMPARE_SECTIONS.map((sec) =>
    '<div class="cmp-grp">' + sec.name + '</div>' +
    sec.features.map((f) =>
      '<div class="cmp-row"><span class="ft">' + f.name + '</span>' +
        COMPARE_TIERS.map((t) => cmpCell(f.tiers[t.id], t.best)).join('') + '</div>',
    ).join(''),
  ).join('')
  return '<div class="cmp-wrap reveal"><div class="cmp">' + head + body + '</div></div>'
}

function pricingHTML(key, p, num) {
  const tiers = pricingTiers(key)
  return section('pricing', num, 'PRICING', 'Pay once. Own it.', 'one-time · no subscription',
    '<div class="incl-grid pricing-grid">' + tiers.map((t) =>
      '<div class="incl reveal' + (t.best ? ' tier-best' : '') + '">' +
        '<div class="ih" style="justify-content:space-between">' +
          '<b style="font-size:17px">' + t.name + '</b>' + (t.best ? '<span class="pc" style="padding:4px 10px"><span class="teal">★</span> popular</span>' : '') + '</div>' +
        '<div class="tier-price">' + t.price + '</div>' +
        '<div class="tier-tag">' + t.tagline + '</div>' +
        '<div class="tier-feats">' + t.feats.map((f) =>
          '<div class="tf"><span class="teal" style="flex:none">✓</span>' + f + '</div>',
        ).join('') + '</div>' +
        '<a class="btn ' + (t.best ? 'btn-primary' : 'btn-ghost') + ' tier-cta" href="' + p.docs + '">' + t.cta + '</a>' +
      '</div>',
    ).join('') + '</div>' +
    '<p class="cta-note" style="text-align:left;margin-top:20px"><span class="teal">▍</span> ' + PRICING_NOTE + '</p>' +
    '<h3 class="cmp-title reveal">Compare every feature</h3>' +
    compareHTML() +
    '<h3 class="cmp-title reveal">Pricing questions</h3>' +
    '<div class="faq">' + PRICING_FAQ.map((q) =>
      '<details class="qa reveal"><summary class="q">' + q.q + '<span class="ax x">+</span></summary><div class="a">' + q.a + '</div></details>',
    ).join('') + '</div>')
}

function galleryHTML(p, num) {
  // Real app screenshots (dark + light both shipped; CSS swaps on theme).
  return section('gallery', num, 'INSIDE THE APP', 'A look inside the ' + p.name + ' app.', p.screenshots.length + ' screens',
    '<div class="gallery">' + p.screenshots.map((s) =>
      '<div class="shot reveal"><div class="frame">' +
        '<img class="ss-d" src="/img/app/' + s.key + '_d.png" alt="' + s.title + '" loading="lazy">' +
        '<img class="ss-l" src="/img/app/' + s.key + '_l.png" alt="' + s.title + '" loading="lazy">' +
      '</div><div class="cap"><b>' + s.title + '</b><small>' + s.caption + '</small></div></div>',
    ).join('') + '</div>')
}

function faqHTML(p, num) {
  const qs = [p.faqExtra, ...FAQ]
  return section('faq', num, 'FAQ', 'Questions about ' + p.name + '.', '',
    '<div class="faq">' + qs.map((q) =>
      '<details class="qa reveal"><summary class="q">' + q.q + '<span class="ax x">+</span></summary><div class="a">' + q.a + '</div></details>',
    ).join('') + '</div>')
}

function ctaHTML(p) {
  return '<section class="cta" id="get"><div class="wrap"><div class="cta-inner reveal">' +
    '<span class="kicker"><span class="br">[</span> GET IT <span class="br">]</span></span>' +
    '<h2 class="cta-h2">Get Privycs VPN for ' + p.name + '.</h2>' +
    '<p class="cta-sub">Free to start · Pro unlocks pools &amp; automation · one-time, no subscription, no account.</p>' +
    '<div class="cta-cta">' +
      '<a class="btn btn-primary btn-lg" href="' + p.docs + '">' + M.icon(p.primaryIcon, 'i') + p.primaryLabel + '</a>' +
      '<a class="btn btn-ghost btn-lg" href="/app">' + M.icon('grid', 'i') + 'All platforms</a>' +
    '</div>' +
    '<p class="cta-note"><span class="teal">no account</span> · <span class="teal">no tracking</span> · <span class="teal">no ads</span> · open source</p>' +
  '</div></div></section>'
}

function footerHTML() {
  const year = 2026
  return '<footer><div class="wrap"><div class="foot-grid">' +
    '<div class="foot-brand"><a class="brand" href="/app"><img src="' + LOGO + '" alt=""><b>Privycs</b><span class="sub">VPN</span></a>' +
      '<p>One client for every VPN you already use. Four protocols, pools, on-demand automation and failover — no accounts, no tracking, no ads.</p>' +
      '<div class="foot-tag">Secure. Private. Simple.</div></div>' +
    '<div class="foot-col"><h5>Platforms</h5>' + PLATFORM_ORDER.map((k) => '<a href="' + platLink(k) + '">' + PLATFORMS[k].name + '</a>').join('') + '</div>' +
    '<div class="foot-col"><h5>App</h5><a href="#included">Features</a><a href="#pricing">Pricing</a><a href="#faq">FAQ</a><a href="#requirements">Requirements</a></div>' +
    '<div class="foot-col"><h5>Project</h5><a href="' + GH + '" target="_blank" rel="noopener">GitHub</a><a href="/">Privycs Server</a><a href="/docs/legal-notice">Legal notice</a></div>' +
  '</div><div class="foot-bottom"><span>© ' + year + ' Privycs · GPL-3</span><span class="foot-cross">Need the gateway? <a href="/">Privycs Server ↗</a></span></div></div></footer>'
}

/* Background texture + HUD chrome (matches the design package). */
function bgHTML(p) {
  return '<div class="bg-dots"></div><div class="bg-bloom bloom-1"></div><div class="bg-bloom bloom-2"></div><div class="grain"></div>' +
    '<div class="hud"><span class="corner tl"></span><span class="corner tr"></span><span class="corner bl"></span><span class="corner br"></span>' +
    '<span class="crosshair ch-l">CLIENT · ' + p.name.toUpperCase() + '</span><span class="crosshair ch-r">NO ACCOUNT · NO TELEMETRY</span></div>' +
    '<div id="scrollProg"></div>'
}

/** Build the full inner HTML for a platform key, or null if unknown. */
export function buildAppPage(key) {
  const p = PLATFORMS[key]
  if (!p) return null
  // Section kicker numbers run sequentially; the gallery (Android only) shifts
  // the later numbers by one when present.
  const n = (i) => '0' + i
  let i = 3 // 01 install, 02 requirements are fixed below
  const gallery = p.screenshots ? galleryHTML(p, n(++i)) : ''
  const pricing = pricingHTML(key, p, n(++i))
  const faq = faqHTML(p, n(++i))
  return bgHTML(p) + navHTML() + heroHTML(key, p) + switcherHTML(key) +
    stepsHTML(p) + reqHTML(p) + inclHTML() + gallery + pricing +
    faq + ctaHTML(p) + footerHTML()
}

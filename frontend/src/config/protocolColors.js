// Single source of truth for VPN protocol brand colors in JS contexts
// (canvas, ECharts, geo maps) where the `proto-*` Tailwind color family or the
// raw CSS variables cannot be referenced directly.
//
// The authoritative definition lives in styles/themes/default.css as
// --color-proto-* (light in :root, dark in .dark). protocolColor() reads those
// live so it tracks the active theme; the fallback maps only apply if the CSS
// var cannot be resolved (e.g. SSR/prerender, very early boot).

const FALLBACK_LIGHT = {
  wireguard: '#88171a',
  openvpn: '#ea7e20',
  ipsec: '#2563eb',
  amneziawg: '#6366f1',
}
const FALLBACK_DARK = {
  wireguard: '#ff6b6b',
  openvpn: '#ffa94d',
  ipsec: '#60a5fa',
  amneziawg: '#818cf8',
}

// Map any protocol alias onto the four canonical brand keys.
export function normalizeProtocol(protocol) {
  const k = String(protocol || '').toLowerCase()
  if (k === 'ikev2' || k === 'l2tp') return 'ipsec'
  if (k === 'awg') return 'amneziawg'
  if (['wireguard', 'openvpn', 'ipsec', 'amneziawg'].includes(k)) return k
  return 'wireguard'
}

// Returns the live, theme-aware brand color as an `rgb(...)` string usable by
// canvas / chart libraries. Falls back to a static hex if the CSS var is
// unavailable.
export function protocolColor(protocol) {
  const key = normalizeProtocol(protocol)
  if (typeof window !== 'undefined' && typeof document !== 'undefined' && document.documentElement) {
    const v = getComputedStyle(document.documentElement)
      .getPropertyValue('--color-proto-' + key)
      .trim()
    if (v) return `rgb(${v})`
  }
  const isDark = typeof document !== 'undefined' && document.documentElement
    ? document.documentElement.classList.contains('dark')
    : false
  return (isDark ? FALLBACK_DARK : FALLBACK_LIGHT)[key]
}

// CSS-var reference for use in inline style bindings, e.g.
// :style="{ color: protocolCssVar(p) }".
export function protocolCssVar(protocol) {
  return `var(--color-proto-${normalizeProtocol(protocol)})`
}

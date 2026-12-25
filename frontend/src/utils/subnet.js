import { tr } from '@/i18n'
// smallSubnetWarning returns a human-readable warning when an interface address
// uses a very small IPv4 subnet (/30, /31 or /32), or '' when the subnet is fine.
//
// Accepts a CIDR like "10.0.0.1/24" or a dual-stack "10.0.0.1/24,fd00::/64"
// (the IPv4 part is used). The address count is 2^(32-prefix): /32=1, /31=2,
// /30=4 — i.e. room for only a handful of clients.
export function smallSubnetWarning(cidr) {
  if (!cidr) return ''
  // Pick the first comma-separated part that looks like IPv4.
  const v4 = String(cidr)
    .split(',')
    .map((s) => s.trim())
    .find((s) => s.includes('.'))
  if (!v4) return ''

  const m = v4.match(/\/(\d{1,2})\s*$/)
  if (!m) return ''

  const prefix = parseInt(m[1], 10)
  if (isNaN(prefix) || prefix < 30 || prefix > 32) return ''

  const total = Math.pow(2, 32 - prefix) // /32 -> 1, /31 -> 2, /30 -> 4
  return tr('Small subnet: a /{0} has only {1} address{2}, so only a handful of clients fit. Use a larger range (e.g. /24) for more clients.', [prefix, total, total > 1 ? 'es' : ''])
}

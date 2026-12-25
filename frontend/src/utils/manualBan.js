/**
 * Helpers for banning an address by hand. A manual ban applies to all sites;
 * the server answers with what happened at each of them.
 */
import { tr } from '@/i18n'
import { isValidIPv4, isInternalAddress } from '@/utils/ipValidation'

// The eight groups of an IPv6 address as numbers, null when it is none. The
// URL parser of the browser knows every notation, "::ffff:192.0.2.1" included.
function ipv6Groups(text) {
  if (!text.includes(':') || !/^[0-9a-fA-F:.]+$/.test(text)) return null
  let host
  try {
    host = new URL(`http://[${text}]/`).hostname.replace(/^\[|\]$/g, '')
  } catch {
    return null
  }
  const [head, tail] = host.split('::')
  const left = head ? head.split(':') : []
  const right = tail ? tail.split(':') : []
  const fill = host.includes('::') ? new Array(8 - left.length - right.length).fill('0') : []
  return [...left, ...fill, ...right].map(group => parseInt(group, 16))
}

/**
 * Check the input of the ban dialog: a single address or a network.
 * @returns {{valid: boolean, isNetwork: boolean, error: string}}
 */
export function checkBanTarget(input) {
  const text = String(input || '').trim()
  const fail = error => ({ valid: false, isNetwork: false, error })
  const [ip, prefix, ...rest] = text.split('/')
  const v4 = isValidIPv4(ip)
  if (!v4 && !ipv6Groups(ip)) return fail(tr('Not a valid IP address'))
  if (prefix === undefined) return { valid: true, isNetwork: false, error: '' }

  // The server refuses larger networks, see parseBanTarget.
  const [min, max] = v4 ? [8, 32] : [16, 128]
  if (rest.length > 0 || !/^\d{1,3}$/.test(prefix) || Number(prefix) < min || Number(prefix) > max) {
    return fail(tr('The prefix of a network must be between /{0} and /{1}', [min, max]))
  }
  return { valid: true, isNetwork: Number(prefix) < max, error: '' }
}

/** Whether the target lies in a private network, so own devices may be hit. */
export function isPrivateBanTarget(input) {
  return isInternalAddress(String(input || '').trim().split('/')[0])
}

/**
 * Key to sort addresses by value: IPv4 before IPv6, anything else first.
 * @returns {string}
 */
export function ipSortKey(address) {
  const ip = String(address || '').split('/')[0].trim()
  if (isValidIPv4(ip)) {
    return '1' + ip.split('.').map(octet => octet.padStart(3, '0')).join('')
  }
  const groups = ipv6Groups(ip)
  if (!groups) return '0' + ip
  return '2' + groups.map(group => group.toString(16).padStart(4, '0')).join('')
}

const plural = count => tr('{0} site{1}', [count, count === 1 ? '' : 's'])

/**
 * What the server's answer to a ban or its removal means for the sites.
 * @param {object} data response of .../crowdsec/block or .../crowdsec/unblock
 * @returns {{message: string, type: 'success'|'warning'}}
 */
export function banResult(data) {
  const parts = [data.message || tr('Done')]
  const failed = Object.keys(data.failed_agents || {})
  const offline = data.offline_agents || []
  const without = Object.keys(data.skipped_agents || {})
  if (failed.length > 0) parts.push(tr('Failed on {0}', [failed.join(', ')]))
  if (offline.length > 0) {
    parts.push(tr('{0} offline ({1}), applied when back online', [plural(offline.length), offline.join(', ')]))
  }
  if (without.length > 0) parts.push(tr('Not on {0}: no CrowdSec there', [without.join(', ')]))
  if (failed.length === 0 && without.length === 0 && offline.length === 0) parts.push(tr('Applied on all sites'))
  return { message: `${parts.join('. ')}.`.replace(/\.\./g, '.'), type: failed.length > 0 ? 'warning' : 'success' }
}

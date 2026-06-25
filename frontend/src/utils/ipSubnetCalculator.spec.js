import { describe, it, expect } from 'vitest'
import {
  parseNetwork,
  parseNetworkList,
  excludeNetworks,
  sortNetworks,
  calculateAllowedIPs,
  prefixToNetmask,
  formatAsOpenVPNPushRoutes,
  calculateOpenVPNPushRoutes,
  IPv4Network,
  IPv6Network,
  COMMON_EXCLUSIONS,
  DEFAULT_ALLOWED
} from './ipSubnetCalculator'

describe('ipSubnetCalculator', () => {
  describe('parseNetwork', () => {
    it('parses an IPv4 CIDR into an IPv4Network', () => {
      const n = parseNetwork('10.0.0.5/24')
      expect(n).toBeInstanceOf(IPv4Network)
      expect(n.version).toBe(4)
      // network address is masked
      expect(n.toString()).toBe('10.0.0.0/24')
    })

    it('parses an IPv6 CIDR into an IPv6Network', () => {
      const n = parseNetwork('2001:db8::1/32')
      expect(n).toBeInstanceOf(IPv6Network)
      expect(n.version).toBe(6)
      expect(n.toString()).toBe('2001:db8::/32')
    })

    it('returns null for non-string / empty / no-slash', () => {
      expect(parseNetwork(null)).toBeNull()
      expect(parseNetwork('')).toBeNull()
      expect(parseNetwork(42)).toBeNull()
      expect(parseNetwork('10.0.0.0')).toBeNull()
    })

    it('trims whitespace', () => {
      expect(parseNetwork('  10.0.0.0/8 ').toString()).toBe('10.0.0.0/8')
    })
  })

  describe('IPv4Network arithmetic', () => {
    it('computes network and broadcast', () => {
      const n = new IPv4Network('192.168.1.130/25')
      expect(n.toString()).toBe('192.168.1.128/25')
      expect(n.broadcastInt >>> 0).toBe(n.networkInt + 127)
    })

    it('handles /0 mask', () => {
      const n = new IPv4Network('1.2.3.4/0')
      expect(n.mask).toBe(0)
      expect(n.networkInt).toBe(0)
    })

    it('subnetOf detects containment', () => {
      const parent = new IPv4Network('10.0.0.0/8')
      const child = new IPv4Network('10.1.0.0/16')
      expect(child.subnetOf(parent)).toBe(true)
      expect(parent.subnetOf(child)).toBe(false)
    })

    it('subnetOf is false for equal-prefix and unrelated', () => {
      const a = new IPv4Network('10.0.0.0/8')
      const b = new IPv4Network('11.0.0.0/8')
      expect(a.subnetOf(b)).toBe(false)
    })

    it('overlaps detects adjacency vs disjoint', () => {
      const a = new IPv4Network('10.0.0.0/8')
      const inside = new IPv4Network('10.5.0.0/16')
      const outside = new IPv4Network('11.0.0.0/8')
      expect(a.overlaps(inside)).toBe(true)
      expect(a.overlaps(outside)).toBe(false)
    })

    it('equals compares version, network and prefix', () => {
      expect(new IPv4Network('10.0.0.0/8').equals(new IPv4Network('10.0.0.0/8'))).toBe(true)
      expect(new IPv4Network('10.0.0.0/8').equals(new IPv4Network('10.0.0.0/9'))).toBe(false)
    })

    it('cross-version comparisons are false', () => {
      const v4 = new IPv4Network('10.0.0.0/8')
      const v6 = new IPv6Network('2001:db8::/32')
      expect(v4.subnetOf(v6)).toBe(false)
      expect(v4.overlaps(v6)).toBe(false)
    })
  })

  describe('parseNetworkList', () => {
    it('separates valid networks from invalid CIDRs', () => {
      const r = parseNetworkList('10.0.0.0/8, garbage, 2001:db8::/32')
      expect(r.networks).toHaveLength(2)
      expect(r.invalidCIDRs).toEqual(['garbage'])
    })

    it('returns empty result for non-string input', () => {
      expect(parseNetworkList(null)).toEqual({ networks: [], invalidCIDRs: [] })
    })
  })

  describe('excludeNetworks', () => {
    it('removes a fully-contained network and splits the remainder', () => {
      const allowed = [new IPv4Network('0.0.0.0/0')]
      const disallowed = [new IPv4Network('10.0.0.0/8')]
      const remaining = excludeNetworks(allowed, disallowed)
      const cidrs = remaining.map(n => n.toString())
      // 10.0.0.0/8 should not be present in the result set
      expect(cidrs).not.toContain('10.0.0.0/8')
      expect(remaining.length).toBeGreaterThan(0)
    })

    it('drops an allowed network that is wholly inside a disallowed one', () => {
      const allowed = [new IPv4Network('10.1.0.0/16')]
      const disallowed = [new IPv4Network('10.0.0.0/8')]
      expect(excludeNetworks(allowed, disallowed)).toHaveLength(0)
    })

    it('keeps non-overlapping networks untouched', () => {
      const allowed = [new IPv4Network('192.168.0.0/16')]
      const disallowed = [new IPv4Network('10.0.0.0/8')]
      const remaining = excludeNetworks(allowed, disallowed)
      expect(remaining.map(n => n.toString())).toEqual(['192.168.0.0/16'])
    })

    it('ignores different IP versions', () => {
      const allowed = [new IPv4Network('10.0.0.0/8')]
      const disallowed = [new IPv6Network('2001:db8::/32')]
      expect(excludeNetworks(allowed, disallowed).map(n => n.toString())).toEqual(['10.0.0.0/8'])
    })
  })

  describe('sortNetworks', () => {
    it('orders IPv4 before IPv6 and by address', () => {
      const nets = [
        new IPv6Network('2001:db8::/32'),
        new IPv4Network('192.168.0.0/16'),
        new IPv4Network('10.0.0.0/8')
      ]
      const sorted = sortNetworks(nets)
      expect(sorted.map(n => n.toString())).toEqual([
        '10.0.0.0/8',
        '192.168.0.0/16',
        '2001:db8::/32'
      ])
    })

    it('orders IPv6 by big-integer value', () => {
      const sorted = sortNetworks([
        new IPv6Network('2001:db9::/32'),
        new IPv6Network('2001:db8::/32')
      ])
      expect(sorted.map(n => n.toString())).toEqual(['2001:db8::/32', '2001:db9::/32'])
    })
  })

  describe('calculateAllowedIPs', () => {
    it('returns sorted allowed when there are no exclusions', () => {
      const r = calculateAllowedIPs('192.168.0.0/16, 10.0.0.0/8', '')
      expect(r.error).toBeNull()
      expect(r.result).toBe('10.0.0.0/8, 192.168.0.0/16')
    })

    it('errors on invalid allowed IPs', () => {
      const r = calculateAllowedIPs('not-a-cidr', '')
      expect(r.result).toBe('')
      expect(r.error).toContain('Invalid allowed IPs')
    })

    it('errors on invalid excluded IPs', () => {
      const r = calculateAllowedIPs('0.0.0.0/0', 'bogus')
      expect(r.error).toContain('Invalid excluded IPs')
    })

    it('errors when no valid allowed IPs provided', () => {
      const r = calculateAllowedIPs('', '')
      expect(r.error).toBe('No valid allowed IPs provided')
    })

    it('errors when everything is excluded', () => {
      const r = calculateAllowedIPs('10.0.0.0/8', '10.0.0.0/8')
      expect(r.result).toBe('')
      expect(r.error).toBe('No IPs remaining after exclusions')
    })

    it('excludes a private range from a full tunnel', () => {
      const r = calculateAllowedIPs('0.0.0.0/0', '10.0.0.0/8')
      expect(r.error).toBeNull()
      expect(r.result).not.toContain('10.0.0.0/8')
      expect(r.networks.length).toBeGreaterThan(0)
    })
  })

  describe('prefixToNetmask', () => {
    it('maps common prefixes', () => {
      expect(prefixToNetmask(0)).toBe('0.0.0.0')
      expect(prefixToNetmask(8)).toBe('255.0.0.0')
      expect(prefixToNetmask(24)).toBe('255.255.255.0')
      expect(prefixToNetmask(32)).toBe('255.255.255.255')
    })

    it('returns 0.0.0.0 for out-of-range prefixes', () => {
      expect(prefixToNetmask(-1)).toBe('0.0.0.0')
      expect(prefixToNetmask(33)).toBe('0.0.0.0')
    })
  })

  describe('formatAsOpenVPNPushRoutes', () => {
    it('formats IPv4 networks as route lines, skipping IPv6', () => {
      const routes = formatAsOpenVPNPushRoutes([
        new IPv4Network('10.0.0.0/8'),
        new IPv6Network('2001:db8::/32')
      ])
      expect(routes).toEqual(['route 10.0.0.0 255.0.0.0'])
    })
  })

  describe('calculateOpenVPNPushRoutes', () => {
    it('returns push and CIDR routes on success', () => {
      const r = calculateOpenVPNPushRoutes('10.0.0.0/8', '')
      expect(r.error).toBeNull()
      expect(r.pushRoutes).toEqual(['route 10.0.0.0 255.0.0.0'])
      expect(r.cidrRoutes).toEqual(['10.0.0.0/8'])
    })

    it('propagates errors', () => {
      const r = calculateOpenVPNPushRoutes('bogus', '')
      expect(r.pushRoutes).toEqual([])
      expect(r.cidrRoutes).toEqual([])
      expect(r.error).toContain('Invalid allowed IPs')
    })
  })

  describe('constants', () => {
    it('expose preset exclusions and defaults', () => {
      expect(COMMON_EXCLUSIONS.privateNetworksIPv4).toContain('10.0.0.0/8')
      expect(DEFAULT_ALLOWED.fullTunnel).toBe('0.0.0.0/0, ::/0')
    })
  })
})

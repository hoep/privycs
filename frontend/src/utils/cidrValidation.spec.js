import { describe, it, expect } from 'vitest'
import {
  isValidIPv4CIDR,
  isValidIPv6CIDR,
  isValidCIDR,
  validateMultipleCIDRs,
  RFC1918_PRIVATE_NETWORKS,
  getExampleCIDRs,
  formatCIDRValidationError
} from './cidrValidation'

describe('cidrValidation', () => {
  describe('isValidIPv4CIDR', () => {
    it('accepts standard private and public CIDRs', () => {
      expect(isValidIPv4CIDR('10.0.0.0/24')).toBe(true)
      expect(isValidIPv4CIDR('192.168.1.0/16')).toBe(true)
      expect(isValidIPv4CIDR('8.8.8.8/32')).toBe(true)
    })

    it('accepts boundary prefixes /0 and /32', () => {
      expect(isValidIPv4CIDR('0.0.0.0/0')).toBe(true)
      expect(isValidIPv4CIDR('255.255.255.255/32')).toBe(true)
    })

    it('rejects octet greater than 255', () => {
      expect(isValidIPv4CIDR('256.0.0.0/24')).toBe(false)
      expect(isValidIPv4CIDR('10.0.0.300/24')).toBe(false)
    })

    it('rejects prefix greater than 32', () => {
      expect(isValidIPv4CIDR('10.0.0.0/33')).toBe(false)
    })

    it('rejects missing prefix / malformed input', () => {
      expect(isValidIPv4CIDR('10.0.0.0')).toBe(false)
      expect(isValidIPv4CIDR('10.0.0/24')).toBe(false)
      expect(isValidIPv4CIDR('not-an-ip')).toBe(false)
      expect(isValidIPv4CIDR('')).toBe(false)
    })
  })

  describe('isValidIPv6CIDR', () => {
    it('accepts compressed and full IPv6 CIDRs', () => {
      expect(isValidIPv6CIDR('2001:db8::/32')).toBe(true)
      expect(isValidIPv6CIDR('fc00::/7')).toBe(true)
      expect(isValidIPv6CIDR('::/0')).toBe(true)
      expect(isValidIPv6CIDR('::1/128')).toBe(true)
    })

    it('rejects prefix out of range', () => {
      expect(isValidIPv6CIDR('2001:db8::/129')).toBe(false)
      expect(isValidIPv6CIDR('2001:db8::/-1')).toBe(false)
    })

    it('rejects missing or extra slash', () => {
      expect(isValidIPv6CIDR('2001:db8::')).toBe(false)
      expect(isValidIPv6CIDR('2001:db8::/32/64')).toBe(false)
    })

    it('rejects non-hex address', () => {
      expect(isValidIPv6CIDR('zzzz::/32')).toBe(false)
    })

    it('rejects non-numeric prefix', () => {
      expect(isValidIPv6CIDR('2001:db8::/abc')).toBe(false)
    })
  })

  describe('isValidCIDR', () => {
    it('accepts both IPv4 and IPv6', () => {
      expect(isValidCIDR('10.0.0.0/8')).toBe(true)
      expect(isValidCIDR('2001:db8::/32')).toBe(true)
    })

    it('trims whitespace before validating', () => {
      expect(isValidCIDR('  10.0.0.0/24  ')).toBe(true)
    })

    it('rejects non-string and empty inputs', () => {
      expect(isValidCIDR(null)).toBe(false)
      expect(isValidCIDR(undefined)).toBe(false)
      expect(isValidCIDR(123)).toBe(false)
      expect(isValidCIDR('')).toBe(false)
      expect(isValidCIDR('   ')).toBe(false)
    })

    it('rejects strings without a slash', () => {
      expect(isValidCIDR('10.0.0.0')).toBe(false)
    })
  })

  describe('validateMultipleCIDRs', () => {
    it('returns valid for a comma-separated valid list', () => {
      const r = validateMultipleCIDRs('10.0.0.0/24, 192.168.1.0/24')
      expect(r.valid).toBe(true)
      expect(r.invalidCIDRs).toEqual([])
      expect(r.validCIDRs).toEqual(['10.0.0.0/24', '192.168.1.0/24'])
      expect(r.count).toBe(2)
    })

    it('splits on semicolon and newline too', () => {
      const r = validateMultipleCIDRs('10.0.0.0/24;192.168.1.0/24\n172.16.0.0/12')
      expect(r.valid).toBe(true)
      expect(r.count).toBe(3)
    })

    it('flags invalid entries', () => {
      const r = validateMultipleCIDRs('10.0.0.0/24, bogus, 1.2.3.4/40')
      expect(r.valid).toBe(false)
      expect(r.invalidCIDRs).toEqual(['bogus', '1.2.3.4/40'])
      expect(r.count).toBe(3)
    })

    it('returns invalid empty result for non-string', () => {
      expect(validateMultipleCIDRs(null)).toEqual({ valid: false, invalidCIDRs: [] })
      expect(validateMultipleCIDRs(42)).toEqual({ valid: false, invalidCIDRs: [] })
    })

    it('returns invalid empty result for blank string', () => {
      expect(validateMultipleCIDRs('   ,  ; ')).toEqual({ valid: false, invalidCIDRs: [] })
    })
  })

  describe('RFC1918_PRIVATE_NETWORKS', () => {
    it('exposes the expected IPv4 ranges', () => {
      expect(RFC1918_PRIVATE_NETWORKS.ipv4).toContain('10.0.0.0/8')
      expect(RFC1918_PRIVATE_NETWORKS.ipv4).toContain('172.16.0.0/12')
      expect(RFC1918_PRIVATE_NETWORKS.ipv4).toContain('192.168.0.0/16')
    })

    it('exposes the expected IPv6 ranges', () => {
      expect(RFC1918_PRIVATE_NETWORKS.ipv6).toContain('fc00::/7')
      expect(RFC1918_PRIVATE_NETWORKS.ipv6).toContain('fe80::/10')
    })
  })

  describe('getExampleCIDRs', () => {
    it('returns example values', () => {
      const ex = getExampleCIDRs()
      expect(ex.single).toBe('10.8.0.0/24')
      expect(ex.multiple).toContain('10.8.0.0/24')
      expect(ex.ipv6).toBe('2001:db8::/32')
      expect(ex.rfc1918).toContain('10.0.0.0/8')
    })
  })

  describe('formatCIDRValidationError', () => {
    it('returns empty string when valid', () => {
      expect(formatCIDRValidationError({ valid: true, invalidCIDRs: [] })).toBe('')
    })

    it('returns generic message when no invalid entries', () => {
      expect(formatCIDRValidationError({ valid: false, invalidCIDRs: [] }))
        .toBe('Please enter at least one valid CIDR notation')
    })

    it('returns single-CIDR message', () => {
      expect(formatCIDRValidationError({ valid: false, invalidCIDRs: ['bad/99'] }))
        .toBe('Invalid CIDR: bad/99')
    })

    it('returns multi-CIDR message', () => {
      expect(formatCIDRValidationError({ valid: false, invalidCIDRs: ['a', 'b'] }))
        .toBe('Invalid CIDRs: a, b')
    })
  })
})

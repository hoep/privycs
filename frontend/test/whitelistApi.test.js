// @vitest-environment jsdom
/**
 * Test suite for IPv6 validation in whitelistApi.js
 * Tests comprehensive IPv6 format support for CrowdSec whitelist management
 */

import { describe, it, expect } from 'vitest'
import { validateIPOrCIDR } from '../src/services/whitelistApi.js'

describe('IPv6 Validation - whitelistApi', () => {
  describe('validateIPOrCIDR - IPv6 Compressed Notation', () => {
    it('should validate compressed IPv6 - 2001:db8::1', () => {
      const result = validateIPOrCIDR('2001:db8::1')
      expect(result.valid).toBe(true)
      expect(result.type).toBe('ip')
    })

    it('should validate compressed IPv6 - fe80::1', () => {
      const result = validateIPOrCIDR('fe80::1')
      expect(result.valid).toBe(true)
      expect(result.type).toBe('ip')
    })

    it('should validate IPv6 loopback - ::1', () => {
      const result = validateIPOrCIDR('::1')
      expect(result.valid).toBe(true)
      expect(result.type).toBe('ip')
    })

    it('should validate IPv6 all zeros - ::', () => {
      const result = validateIPOrCIDR('::')
      expect(result.valid).toBe(true)
      expect(result.type).toBe('ip')
    })

    it('should validate compressed start - ::ffff:192.0.2.1', () => {
      const result = validateIPOrCIDR('::ffff:192.0.2.1')
      expect(result.valid).toBe(true)
      expect(result.type).toBe('ip')
    })

    it('should validate compressed middle - 2001:db8::8a2e:370:7334', () => {
      const result = validateIPOrCIDR('2001:db8::8a2e:370:7334')
      expect(result.valid).toBe(true)
      expect(result.type).toBe('ip')
    })
  })

  describe('validateIPOrCIDR - IPv6 Full Notation', () => {
    it('should validate full IPv6 notation', () => {
      const result = validateIPOrCIDR('2001:0db8:0000:0000:0000:0000:0000:0001')
      expect(result.valid).toBe(true)
      expect(result.type).toBe('ip')
    })

    it('should validate full IPv6 without leading zeros', () => {
      const result = validateIPOrCIDR('2001:db8:0:0:0:0:0:1')
      expect(result.valid).toBe(true)
      expect(result.type).toBe('ip')
    })

    it('should validate IPv6 loopback full', () => {
      const result = validateIPOrCIDR('0000:0000:0000:0000:0000:0000:0000:0001')
      expect(result.valid).toBe(true)
      expect(result.type).toBe('ip')
    })
  })

  describe('validateIPOrCIDR - IPv6 Mixed Notation', () => {
    it('should validate mixed notation - ::ffff:192.168.1.1', () => {
      const result = validateIPOrCIDR('::ffff:192.168.1.1')
      expect(result.valid).toBe(true)
      expect(result.type).toBe('ip')
    })

    it('should validate mixed notation - ::192.168.1.1', () => {
      const result = validateIPOrCIDR('::192.168.1.1')
      expect(result.valid).toBe(true)
      expect(result.type).toBe('ip')
    })

    it('should validate mixed notation - 64:ff9b::192.0.2.1', () => {
      const result = validateIPOrCIDR('64:ff9b::192.0.2.1')
      expect(result.valid).toBe(true)
      expect(result.type).toBe('ip')
    })
  })

  describe('validateIPOrCIDR - IPv6 Special Addresses', () => {
    it('should validate link-local - fe80::1', () => {
      const result = validateIPOrCIDR('fe80::1')
      expect(result.valid).toBe(true)
      expect(result.type).toBe('ip')
    })

    it('should validate link-local full', () => {
      const result = validateIPOrCIDR('fe80:0000:0000:0000:0000:0000:0000:0001')
      expect(result.valid).toBe(true)
      expect(result.type).toBe('ip')
    })

    it('should validate multicast - ff02::1', () => {
      const result = validateIPOrCIDR('ff02::1')
      expect(result.valid).toBe(true)
      expect(result.type).toBe('ip')
    })

    it('should validate unique local - fc00::1', () => {
      const result = validateIPOrCIDR('fc00::1')
      expect(result.valid).toBe(true)
      expect(result.type).toBe('ip')
    })

    it('should validate documentation - 2001:db8::1', () => {
      const result = validateIPOrCIDR('2001:db8::1')
      expect(result.valid).toBe(true)
      expect(result.type).toBe('ip')
    })
  })

  describe('validateIPOrCIDR - IPv6 CIDR Notation', () => {
    it('should validate IPv6 CIDR - 2001:db8::/32', () => {
      const result = validateIPOrCIDR('2001:db8::/32')
      expect(result.valid).toBe(true)
      expect(result.type).toBe('cidr')
    })

    it('should validate IPv6 CIDR - fe80::/10', () => {
      const result = validateIPOrCIDR('fe80::/10')
      expect(result.valid).toBe(true)
      expect(result.type).toBe('cidr')
    })

    it('should validate IPv6 CIDR - ::1/128', () => {
      const result = validateIPOrCIDR('::1/128')
      expect(result.valid).toBe(true)
      expect(result.type).toBe('cidr')
    })

    it('should validate IPv6 CIDR - ::/0', () => {
      const result = validateIPOrCIDR('::/0')
      expect(result.valid).toBe(true)
      expect(result.type).toBe('cidr')
    })

    it('should validate IPv6 CIDR - 2001:db8::/48', () => {
      const result = validateIPOrCIDR('2001:db8::/48')
      expect(result.valid).toBe(true)
      expect(result.type).toBe('cidr')
    })

    it('should validate IPv6 CIDR - fc00::/7', () => {
      const result = validateIPOrCIDR('fc00::/7')
      expect(result.valid).toBe(true)
      expect(result.type).toBe('cidr')
    })

    it('should validate IPv6 CIDR full notation', () => {
      const result = validateIPOrCIDR('2001:0db8:0000:0000:0000:0000:0000:0000/32')
      expect(result.valid).toBe(true)
      expect(result.type).toBe('cidr')
    })

    it('should validate IPv6 CIDR mixed notation', () => {
      const result = validateIPOrCIDR('::ffff:192.0.2.0/120')
      expect(result.valid).toBe(true)
      expect(result.type).toBe('cidr')
    })
  })

  describe('validateIPOrCIDR - IPv4 Backward Compatibility', () => {
    it('should validate IPv4 address - 192.168.1.1', () => {
      const result = validateIPOrCIDR('192.168.1.1')
      expect(result.valid).toBe(true)
      expect(result.type).toBe('ip')
    })

    it('should validate IPv4 address - 10.0.0.1', () => {
      const result = validateIPOrCIDR('10.0.0.1')
      expect(result.valid).toBe(true)
      expect(result.type).toBe('ip')
    })

    it('should validate IPv4 CIDR - 192.168.1.0/24', () => {
      const result = validateIPOrCIDR('192.168.1.0/24')
      expect(result.valid).toBe(true)
      expect(result.type).toBe('cidr')
    })

    it('should validate IPv4 CIDR - 10.0.0.0/8', () => {
      const result = validateIPOrCIDR('10.0.0.0/8')
      expect(result.valid).toBe(true)
      expect(result.type).toBe('cidr')
    })
  })

  describe('validateIPOrCIDR - Invalid Inputs', () => {
    it('should reject invalid IPv6 - too many groups', () => {
      const result = validateIPOrCIDR('2001:0db8:0000:0000:0000:0000:0000:0001:ffff')
      expect(result.valid).toBe(false)
    })

    it('should reject invalid IPv6 - invalid hex characters', () => {
      const result = validateIPOrCIDR('2001:xyz::1')
      expect(result.valid).toBe(false)
    })

    it('should reject invalid IPv6 - too many compressions', () => {
      const result = validateIPOrCIDR('2001::db8::1')
      expect(result.valid).toBe(false)
    })

    it('should reject invalid IPv6 CIDR - prefix too large', () => {
      const result = validateIPOrCIDR('2001:db8::/129')
      expect(result.valid).toBe(false)
    })

    it('should reject invalid IPv6 CIDR - negative prefix', () => {
      const result = validateIPOrCIDR('2001:db8::/-1')
      expect(result.valid).toBe(false)
    })

    it('should reject empty string', () => {
      const result = validateIPOrCIDR('')
      expect(result.valid).toBe(false)
    })

    it('should reject invalid format', () => {
      const result = validateIPOrCIDR('not-an-ip')
      expect(result.valid).toBe(false)
    })
  })

  describe('validateIPOrCIDR - CrowdSec Compatibility', () => {
    // Real-world IPv6 formats that CrowdSec IpInRange should accept
    const crowdsecFormats = [
      { input: '2001:db8::1', description: 'Compressed documentation prefix' },
      { input: 'fe80::1', description: 'Link-local' },
      { input: '::1', description: 'Loopback' },
      { input: '::ffff:192.0.2.1', description: 'IPv4-mapped IPv6' },
      { input: '2001:db8::/32', description: 'Documentation CIDR' },
      { input: 'fe80::/10', description: 'Link-local CIDR' },
      { input: 'fc00::/7', description: 'Unique local CIDR' },
      { input: '::/0', description: 'Default route' },
      { input: 'ff02::1', description: 'Multicast all nodes' },
      { input: '2001:0db8::1', description: 'With leading zeros' },
      { input: '2001:db8:0:0:0:0:0:1', description: 'Expanded without compression' }
    ]

    crowdsecFormats.forEach(({ input, description }) => {
      it(`should accept CrowdSec format: ${description} (${input})`, () => {
        const result = validateIPOrCIDR(input)
        expect(result.valid).toBe(true)
      })
    })
  })
})

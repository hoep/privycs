import { describe, it, expect } from 'vitest'
import {
  isValidIPv4,
  isValidIPv6,
  isValidIP,
  getIPVersion,
  formatIPValidationError, isInternalAddress, endpointHost } from './ipValidation'

describe('ipValidation', () => {
  describe('isValidIPv4', () => {
    it('accepts well-formed addresses', () => {
      expect(isValidIPv4('192.168.1.1')).toBe(true)
      expect(isValidIPv4('0.0.0.0')).toBe(true)
      expect(isValidIPv4('255.255.255.255')).toBe(true)
    })

    it('rejects octet over 255', () => {
      expect(isValidIPv4('256.1.1.1')).toBe(false)
      expect(isValidIPv4('1.1.1.999')).toBe(false)
    })

    it('rejects wrong segment count', () => {
      expect(isValidIPv4('1.2.3')).toBe(false)
      expect(isValidIPv4('1.2.3.4.5')).toBe(false)
    })

    it('rejects CIDR notation and garbage', () => {
      expect(isValidIPv4('10.0.0.0/24')).toBe(false)
      expect(isValidIPv4('abc')).toBe(false)
      expect(isValidIPv4('')).toBe(false)
    })
  })

  describe('isValidIPv6', () => {
    it('accepts compressed and full notation', () => {
      expect(isValidIPv6('::1')).toBe(true)
      expect(isValidIPv6('2001:db8::1')).toBe(true)
      expect(isValidIPv6('fe80::204:61ff:fe9d:f156')).toBe(true)
      expect(isValidIPv6('::')).toBe(true)
    })

    it('rejects IPv4 and invalid hex', () => {
      expect(isValidIPv6('192.168.1.1')).toBe(false)
      expect(isValidIPv6('gggg::1')).toBe(false)
      expect(isValidIPv6('')).toBe(false)
    })
  })

  describe('isValidIP', () => {
    it('accepts both families', () => {
      expect(isValidIP('192.168.1.1')).toBe(true)
      expect(isValidIP('2001:db8::1')).toBe(true)
    })

    it('trims whitespace', () => {
      expect(isValidIP('  10.0.0.1  ')).toBe(true)
    })

    it('rejects empty and non-string', () => {
      expect(isValidIP('')).toBe(false)
      expect(isValidIP('   ')).toBe(false)
      expect(isValidIP(null)).toBe(false)
      expect(isValidIP(undefined)).toBe(false)
      expect(isValidIP(5)).toBe(false)
    })
  })

  describe('getIPVersion', () => {
    it('returns 4 for IPv4', () => {
      expect(getIPVersion('192.168.1.1')).toBe(4)
    })

    it('returns 6 for IPv6', () => {
      expect(getIPVersion('2001:db8::1')).toBe(6)
    })

    it('returns null for invalid / empty / non-string', () => {
      expect(getIPVersion('nope')).toBeNull()
      expect(getIPVersion('')).toBeNull()
      expect(getIPVersion('   ')).toBeNull()
      expect(getIPVersion(null)).toBeNull()
      expect(getIPVersion(42)).toBeNull()
    })
  })

  describe('formatIPValidationError', () => {
    it('reports required when empty', () => {
      expect(formatIPValidationError('')).toBe('IP address is required')
      expect(formatIPValidationError('   ')).toBe('IP address is required')
    })

    it('echoes the invalid value', () => {
      expect(formatIPValidationError('999.1.1.1')).toBe('Invalid IP address: 999.1.1.1')
    })
  })
})

describe('isInternalAddress', () => {
  it('recognises internal addresses', () => {
    for (const h of ['10.100.10.151', '172.16.0.1', '172.31.255.1', '192.168.1.1', '100.64.0.1', '127.0.0.1', '169.254.1.1', 'fd00::1', 'fe80::1', '::1', '[fd45::4]']) {
      expect(isInternalAddress(h), h).toBe(true)
    }
  })
  it('treats public addresses and host names as reachable', () => {
    for (const h of ['203.0.113.7', '172.32.0.1', '100.128.0.1', '2a01:4f8::1', 'vpn.example.com', '']) {
      expect(isInternalAddress(h), h).toBe(false)
    }
  })
})

describe('endpointHost', () => {
  it('strips the port, keeps v6 literals and host names', () => {
    expect(endpointHost('10.0.0.5:51820')).toBe('10.0.0.5')
    expect(endpointHost('[fd00::1]:51820')).toBe('fd00::1')
    expect(endpointHost('vpn.example.com:51820')).toBe('vpn.example.com')
    expect(endpointHost('fd00::1')).toBe('fd00::1')
  })
})


import { describe, it, expect } from 'vitest'
import { compressIPv6, formatIP, isIPv6, isIPv4 } from './ipFormat'

describe('ipFormat', () => {
  describe('compressIPv6', () => {
    it('compresses an expanded address with a long zero run', () => {
      expect(compressIPv6('2a06:4880:0000:0000:0000:0000:0000:0004')).toBe('2a06:4880::4')
      expect(compressIPv6('fe80:0000:0000:0000:0204:61ff:fe9d:f156')).toBe('fe80::204:61ff:fe9d:f156')
    })

    it('compresses the longest zero run only', () => {
      expect(compressIPv6('2001:0db8:0000:0000:0001:0000:0000:0001')).toBe('2001:db8::1:0:0:1')
    })

    it('strips leading zeros from already-compressed addresses', () => {
      expect(compressIPv6('::1')).toBe('::1')
      expect(compressIPv6('fe80::0204')).toBe('fe80::204')
    })

    it('returns all-zero address as ::', () => {
      expect(compressIPv6('0000:0000:0000:0000:0000:0000:0000:0000')).toBe('::')
    })

    it('does not compress a single zero group', () => {
      // only one zero group -> no :: compression, just leading-zero strip
      expect(compressIPv6('2001:db8:1:1:1:1:0:1')).toBe('2001:db8:1:1:1:1:0:1')
    })

    it('returns non-IPv6 / falsy inputs unchanged', () => {
      expect(compressIPv6('')).toBe('')
      expect(compressIPv6(null)).toBeNull()
      expect(compressIPv6('192.168.1.1')).toBe('192.168.1.1')
    })
  })

  describe('formatIP', () => {
    it('compresses IPv6', () => {
      expect(formatIP('2a06:4880:0000:0000:0000:0000:0000:0004')).toBe('2a06:4880::4')
    })

    it('returns IPv4 as-is', () => {
      expect(formatIP('10.0.0.1')).toBe('10.0.0.1')
    })

    it('returns falsy input unchanged', () => {
      expect(formatIP('')).toBe('')
      expect(formatIP(null)).toBeNull()
    })
  })

  describe('isIPv6', () => {
    it('is true when colons present', () => {
      expect(isIPv6('2001:db8::1')).toBe(true)
    })

    it('is falsy for IPv4 and empty', () => {
      expect(isIPv6('10.0.0.1')).toBe(false)
      expect(isIPv6('')).toBeFalsy()
      expect(isIPv6(null)).toBeFalsy()
    })
  })

  describe('isIPv4', () => {
    it('is true for dotted address without colons', () => {
      expect(isIPv4('10.0.0.1')).toBe(true)
    })

    it('is false for IPv6 and empty', () => {
      expect(isIPv4('2001:db8::1')).toBe(false)
      expect(isIPv4('')).toBe(false)
      expect(isIPv4(null)).toBe(false)
    })
  })
})

import { describe, it, expect } from 'vitest'
import { parseOpenVPNVersion, supportsTLSCryptV2 } from './openvpnVersion'

describe('openvpnVersion', () => {
  describe('parseOpenVPNVersion', () => {
    it('parses a release-candidate version token', () => {
      expect(parseOpenVPNVersion('OpenVPN 2.7_rc3 x86_64-pc-linux-gnu')).toEqual({ major: 2, minor: 7 })
    })

    it('parses a three-part version, ignoring patch', () => {
      expect(parseOpenVPNVersion('OpenVPN 2.4.7 x86_64')).toEqual({ major: 2, minor: 4 })
    })

    it('defaults minor to 0 when absent', () => {
      expect(parseOpenVPNVersion('OpenVPN 3 something')).toEqual({ major: 3, minor: 0 })
    })

    it('is case-insensitive on the OpenVPN token', () => {
      expect(parseOpenVPNVersion('openvpn 2.5')).toEqual({ major: 2, minor: 5 })
    })

    it('returns null for missing OpenVPN marker', () => {
      expect(parseOpenVPNVersion('SomeOtherVPN 2.5')).toBeNull()
    })

    it('returns null for empty / non-string input', () => {
      expect(parseOpenVPNVersion('')).toBeNull()
      expect(parseOpenVPNVersion(null)).toBeNull()
      expect(parseOpenVPNVersion(undefined)).toBeNull()
      expect(parseOpenVPNVersion(123)).toBeNull()
    })

    it('returns null when major is not numeric', () => {
      expect(parseOpenVPNVersion('OpenVPN x.y')).toBeNull()
    })
  })

  describe('supportsTLSCryptV2', () => {
    it('is true for >= 2.5', () => {
      expect(supportsTLSCryptV2('OpenVPN 2.5')).toBe(true)
      expect(supportsTLSCryptV2('OpenVPN 2.7_rc3')).toBe(true)
      expect(supportsTLSCryptV2('OpenVPN 3.0')).toBe(true)
    })

    it('is false for positively-known older versions', () => {
      expect(supportsTLSCryptV2('OpenVPN 2.4.7')).toBe(false)
      expect(supportsTLSCryptV2('OpenVPN 2.0')).toBe(false)
    })

    it('defaults to true when unparseable (must not false-block)', () => {
      expect(supportsTLSCryptV2('')).toBe(true)
      expect(supportsTLSCryptV2(null)).toBe(true)
      expect(supportsTLSCryptV2('garbage string')).toBe(true)
    })
  })
})

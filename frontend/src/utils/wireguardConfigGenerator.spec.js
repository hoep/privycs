import { describe, it, expect } from 'vitest'
import {
  generateClientConfig,
  generateSetupInstructions,
  generateQRCodeData,
  formatEndpoint,
  endpointRouteLines
} from './wireguardConfigGenerator'

// Note: downloadConfig is intentionally not tested here -- it manipulates the
// DOM (creates an anchor, calls click) and is not a pure function.

describe('wireguardConfigGenerator', () => {
  describe('formatEndpoint', () => {
    it('brackets IPv6 literals only', () => {
      expect(formatEndpoint('2001:db8::1', 51820)).toBe('[2001:db8::1]:51820')
      expect(formatEndpoint('[2001:db8::1]', 51820)).toBe('[2001:db8::1]:51820')
      expect(formatEndpoint('203.0.113.42', 51820)).toBe('203.0.113.42:51820')
      expect(formatEndpoint('vpn.example.test', 443)).toBe('vpn.example.test:443')
    })
  })

  describe('endpointRouteLines', () => {
    it('uses the address family of the endpoint', () => {
      expect(endpointRouteLines('203.0.113.7')).toBe(
        "PostUp = ip route add 203.0.113.7/32 $(ip route show default | sed 's/default//') || true\n" +
        'PreDown = ip route del 203.0.113.7/32 || true\n')
      expect(endpointRouteLines('2001:db8::1')).toBe(
        "PostUp = ip -6 route add 2001:db8::1/128 $(ip -6 route show default | sed 's/default//') || true\n" +
        'PreDown = ip -6 route del 2001:db8::1/128 || true\n')
      expect(endpointRouteLines('')).toBe('')
    })
  })

  describe('generateClientConfig', () => {
    it('produces a complete config with defaults', () => {
      const cfg = generateClientConfig({
        clientPrivateKey: 'CLIENTPRIV',
        clientAddress: '10.8.0.2/32',
        serverPublicKey: 'SERVERPUB',
        serverEndpoint: 'vpn.example.com'
      })
      expect(cfg).toContain('[Interface]')
      expect(cfg).toContain('PrivateKey = CLIENTPRIV')
      expect(cfg).toContain('Address = 10.8.0.2/32')
      expect(cfg).toContain('DNS = 1.1.1.1, 1.0.0.1')
      expect(cfg).toContain('[Peer]')
      expect(cfg).toContain('PublicKey = SERVERPUB')
      expect(cfg).toContain('AllowedIPs = 0.0.0.0/0, ::/0')
      expect(cfg).toContain('Endpoint = vpn.example.com:51820')
      expect(cfg).toContain('PersistentKeepalive = 25')
    })

    it('omits Address when not provided', () => {
      const cfg = generateClientConfig({
        clientPrivateKey: 'K',
        serverPublicKey: 'P',
        serverEndpoint: 'host'
      })
      expect(cfg).not.toContain('Address =')
    })

    it('includes MTU and PresharedKey when provided', () => {
      const cfg = generateClientConfig({
        clientPrivateKey: 'K',
        clientAddress: '10.0.0.2/32',
        serverPublicKey: 'P',
        serverEndpoint: 'host',
        mtu: 1380,
        presharedKey: 'PSK'
      })
      expect(cfg).toContain('MTU = 1380')
      expect(cfg).toContain('PresharedKey = PSK')
    })

    it('adds endpoint route protection PostUp/PreDown', () => {
      const cfg = generateClientConfig({
        clientPrivateKey: 'K',
        clientAddress: '10.0.0.2/32',
        serverPublicKey: 'P',
        serverEndpoint: '203.0.113.5'
      })
      expect(cfg).toContain('PostUp = ip route add 203.0.113.5/32')
      expect(cfg).toContain('PreDown = ip route del 203.0.113.5/32')
    })

    it('honours an explicit endpointRouteIP override', () => {
      const cfg = generateClientConfig({
        clientPrivateKey: 'K',
        clientAddress: '10.0.0.2/32',
        serverPublicKey: 'P',
        serverEndpoint: 'vpn.example.com',
        endpointRouteIP: '198.51.100.7'
      })
      expect(cfg).toContain('ip route add 198.51.100.7/32')
    })

    it('honours custom port, allowedIPs, DNS and keepalive', () => {
      const cfg = generateClientConfig({
        clientPrivateKey: 'K',
        clientAddress: '10.0.0.2/32',
        serverPublicKey: 'P',
        serverEndpoint: 'host',
        serverPort: 443,
        allowedIPs: ['10.0.0.0/24'],
        clientDNS: ['9.9.9.9'],
        persistentKeepalive: 15
      })
      expect(cfg).toContain('Endpoint = host:443')
      expect(cfg).toContain('AllowedIPs = 10.0.0.0/24')
      expect(cfg).toContain('DNS = 9.9.9.9')
      expect(cfg).toContain('PersistentKeepalive = 15')
    })

    it('omits keepalive when set falsy', () => {
      const cfg = generateClientConfig({
        clientPrivateKey: 'K',
        clientAddress: '10.0.0.2/32',
        serverPublicKey: 'P',
        serverEndpoint: 'host',
        persistentKeepalive: 0
      })
      expect(cfg).not.toContain('PersistentKeepalive')
    })

    it('omits DNS when empty array given', () => {
      const cfg = generateClientConfig({
        clientPrivateKey: 'K',
        clientAddress: '10.0.0.2/32',
        serverPublicKey: 'P',
        serverEndpoint: 'host',
        clientDNS: []
      })
      expect(cfg).not.toContain('DNS =')
    })
  })

  describe('generateSetupInstructions', () => {
    it('returns platform-specific instructions', () => {
      expect(generateSetupInstructions('linux')).toContain('Linux Setup')
      expect(generateSetupInstructions('windows')).toContain('Windows Setup')
      expect(generateSetupInstructions('android')).toContain('Android Setup')
      expect(generateSetupInstructions('ios')).toContain('iOS/iPadOS Setup')
    })

    it('returns a fallback for unknown platforms', () => {
      expect(generateSetupInstructions('beos')).toBe('Platform not supported')
    })
  })

  describe('generateQRCodeData', () => {
    it('passes the config content through unchanged', () => {
      expect(generateQRCodeData('some config')).toBe('some config')
    })
  })
})

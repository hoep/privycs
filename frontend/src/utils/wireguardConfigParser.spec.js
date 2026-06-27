import { describe, it, expect } from 'vitest'
import {
  parseWireguardConfig,
  detectNAT,
  detectMode,
  detectRole,
  detectRoleAndMode,
  getConfigDescription
} from './wireguardConfigParser'

const SERVER_CONF = `
# A WireGuard server
[Interface]
PrivateKey = abc123
Address = 10.8.0.1/24
ListenPort = 51820
PostUp = iptables -t nat -A POSTROUTING -o eth0 -j MASQUERADE
PostDown = iptables -t nat -D POSTROUTING -o eth0 -j MASQUERADE

[Peer]
PublicKey = clientpub
AllowedIPs = 10.8.0.2/32
`

const CLIENT_CONF = `
[Interface]
PrivateKey = clientpriv
Address = 10.8.0.2/32

[Peer]
PublicKey = serverpub
Endpoint = vpn.example.com:51820
AllowedIPs = 0.0.0.0/0
`

const ROUTING_CONF = `
[Interface]
PrivateKey = sitepriv
Address = 10.0.0.1/24
ListenPort = 51820

[Peer]
PublicKey = remotepub
Endpoint = remote.example.com:51820
AllowedIPs = 192.168.50.0/24
`

describe('wireguardConfigParser', () => {
  describe('parseWireguardConfig', () => {
    it('parses interface, peers and PostUp/PostDown', () => {
      const cfg = parseWireguardConfig(SERVER_CONF)
      expect(cfg.interface.PrivateKey).toBe('abc123')
      expect(cfg.interface.ListenPort).toBe('51820')
      expect(cfg.peers).toHaveLength(1)
      expect(cfg.peers[0].PublicKey).toBe('clientpub')
      expect(cfg.peers[0].AllowedIPs).toBe('10.8.0.2/32')
      expect(cfg.postUpRules).toHaveLength(1)
      expect(cfg.postDownRules).toHaveLength(1)
    })

    it('skips comments and blank lines', () => {
      const cfg = parseWireguardConfig('# comment\n\n[Interface]\nPrivateKey = x\n')
      expect(cfg.interface.PrivateKey).toBe('x')
      expect(cfg.peers).toHaveLength(0)
    })

    it('handles values that contain equals signs', () => {
      const cfg = parseWireguardConfig('[Interface]\nDNS = 1.1.1.1\nPostUp = a = b\n')
      // PostUp goes to postUpRules with everything after the first =
      expect(cfg.postUpRules[0]).toBe('a = b')
      expect(cfg.interface.DNS).toBe('1.1.1.1')
    })

    it('produces empty structure for empty input', () => {
      const cfg = parseWireguardConfig('')
      expect(cfg.interface).toEqual({})
      expect(cfg.peers).toEqual([])
    })
  })

  describe('detectNAT', () => {
    it('detects IPv4 MASQUERADE', () => {
      const nat = detectNAT(['iptables -t nat -A POSTROUTING -j MASQUERADE'])
      expect(nat.hasIPv4NAT).toBe(true)
      expect(nat.hasIPv6NAT).toBe(false)
      expect(nat.natType).toBe('ipv4')
    })

    it('detects IPv6 SNAT', () => {
      const nat = detectNAT(['ip6tables -t nat -A POSTROUTING -j SNAT --to-source x'])
      expect(nat.hasIPv6NAT).toBe(true)
      expect(nat.natType).toBe('ipv6')
    })

    it('detects both families', () => {
      const nat = detectNAT([
        'iptables -t nat -A POSTROUTING -j MASQUERADE',
        'ip6tables -t nat -A POSTROUTING -j MASQUERADE'
      ])
      expect(nat.natType).toBe('both')
    })

    it('reports none when no nat rules', () => {
      const nat = detectNAT(['iptables -A FORWARD -j ACCEPT'])
      expect(nat.natType).toBe('none')
    })
  })

  describe('detectMode', () => {
    it('server: listen port, no endpoints', () => {
      expect(detectMode(parseWireguardConfig(SERVER_CONF))).toBe('server')
    })

    it('client: endpoints, no listen port', () => {
      expect(detectMode(parseWireguardConfig(CLIENT_CONF))).toBe('client')
    })

    it('hybrid: listen port and endpoints', () => {
      expect(detectMode(parseWireguardConfig(ROUTING_CONF))).toBe('hybrid')
    })

    it('defaults to server when neither present', () => {
      expect(detectMode({ interface: {}, peers: [] })).toBe('server')
    })
  })

  describe('detectRole', () => {
    it('server: NAT + single-host peers + no endpoints', () => {
      const cfg = parseWireguardConfig(SERVER_CONF)
      expect(detectRole(cfg, detectNAT(cfg.postUpRules))).toBe('server')
    })

    it('routing: no NAT + networks + endpoints', () => {
      const cfg = parseWireguardConfig(ROUTING_CONF)
      expect(detectRole(cfg, detectNAT(cfg.postUpRules))).toBe('routing')
    })

    it('overlay: endpoints, no NAT, no networks', () => {
      const cfg = parseWireguardConfig(CLIENT_CONF)
      // CLIENT_CONF peer AllowedIPs=0.0.0.0/0 -> not /24,/16,/8,/64 -> not isNetwork
      expect(detectRole(cfg, detectNAT(cfg.postUpRules))).toBe('overlay')
    })

    it('falls back to routing when no NAT and nothing else matches', () => {
      const cfg = { peers: [] }
      expect(detectRole(cfg, { hasIPv4NAT: false, hasIPv6NAT: false })).toBe('routing')
    })

    it('falls back to server when NAT but no clear pattern', () => {
      const cfg = { peers: [] }
      expect(detectRole(cfg, { hasIPv4NAT: true, hasIPv6NAT: false })).toBe('server')
    })
  })

  describe('detectRoleAndMode', () => {
    it('returns role, mode, nat, config and confidence', () => {
      const out = detectRoleAndMode(SERVER_CONF)
      expect(out.role).toBe('server')
      expect(out.mode).toBe('server')
      expect(out.nat.natType).toBe('ipv4')
      expect(out.config.peers).toHaveLength(1)
      expect(out.confidence).toBe('high')
    })

    it('reports low confidence when there are no peers', () => {
      const out = detectRoleAndMode('[Interface]\nPrivateKey = x\nListenPort = 51820\n')
      expect(out.confidence).toBe('low')
    })
  })

  describe('getConfigDescription', () => {
    it('describes a NAT server', () => {
      const out = detectRoleAndMode(SERVER_CONF)
      const desc = getConfigDescription(out)
      expect(desc).toContain('VPN Server with NAT')
      expect(desc).toContain('(IPv4 NAT)')
    })

    it('describes a no-NAT router', () => {
      const out = detectRoleAndMode(ROUTING_CONF)
      const desc = getConfigDescription(out)
      expect(desc).toContain('Site-to-Site Router')
      expect(desc).toContain('(No NAT)')
    })
  })
})

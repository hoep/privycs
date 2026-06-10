import { describe, it, expect } from 'vitest'
import {
  PROTOCOLS,
  getProtocolSpec,
  normalizeProtocol,
  matchEntities,
  buildRows,
  netStrings,
  setEqual,
} from './gapAnalyzer.logic'

// ---------------------------------------------------------------------------
// Helpers to pull a single row by field name out of a buildRows() result.
// ---------------------------------------------------------------------------
const rowFor = (rows, field) => rows.find((r) => r.field === field)
const gapFields = (rows) => rows.filter((r) => r.gap).map((r) => r.field)

describe('normalizeProtocol', () => {
  it('maps AmneziaWG aliases onto wireguard', () => {
    expect(normalizeProtocol('awg')).toBe('wireguard')
    expect(normalizeProtocol('amneziawg')).toBe('wireguard')
    expect(normalizeProtocol('amnezia-wg')).toBe('wireguard')
  })
  it('passes through the three real protocols and defaults empty to wireguard', () => {
    expect(normalizeProtocol('wireguard')).toBe('wireguard')
    expect(normalizeProtocol('openvpn')).toBe('openvpn')
    expect(normalizeProtocol('ipsec')).toBe('ipsec')
    expect(normalizeProtocol('')).toBe('wireguard')
    expect(normalizeProtocol(undefined)).toBe('wireguard')
  })
})

describe('getProtocolSpec', () => {
  it('returns the right spec per protocol and falls back to wireguard', () => {
    expect(getProtocolSpec('wireguard')).toBe(PROTOCOLS.wireguard)
    expect(getProtocolSpec('openvpn')).toBe(PROTOCOLS.openvpn)
    expect(getProtocolSpec('ipsec')).toBe(PROTOCOLS.ipsec)
    expect(getProtocolSpec('awg')).toBe(PROTOCOLS.wireguard)
    expect(getProtocolSpec('nonsense')).toBe(PROTOCOLS.wireguard)
  })
})

describe('netStrings', () => {
  it('normalises the many bypass/excluded response shapes', () => {
    expect(netStrings(['10.0.0.0/8'])).toEqual(['10.0.0.0/8'])
    expect(netStrings({ data: [{ network: '10.0.0.0/8' }] })).toEqual(['10.0.0.0/8'])
    expect(netStrings({ bypass_networks: [{ cidr: '192.168.0.0/16' }] })).toEqual(['192.168.0.0/16'])
    expect(netStrings({ networks: [{ network_cidr: '172.16.0.0/12' }] })).toEqual(['172.16.0.0/12'])
    expect(netStrings(null)).toEqual([])
    expect(netStrings({})).toEqual([])
  })
})

describe('setEqual', () => {
  it('is order- and case-insensitive set equality over CSV/array input', () => {
    expect(setEqual(['10.0.0.0/8', '192.168.0.0/16'], ['192.168.0.0/16', '10.0.0.0/8'])).toBe(true)
    expect(setEqual('10.0.0.0/8', ['10.0.0.0/8'])).toBe(true)
    expect(setEqual(['10.0.0.0/8'], ['10.0.0.0/24'])).toBe(false)
  })
})

// ===========================================================================
// matchEntities — per-protocol identity key.
// ===========================================================================
describe('matchEntities', () => {
  describe('WireGuard (match by public_key, name fallback)', () => {
    const spec = PROTOCOLS.wireguard
    it('pairs matched, only-parent, only-clone correctly by public_key', () => {
      // peer_name differs on purpose so the public_key tier does the matching.
      const parents = [
        { id: 1, peer_name: 'alice', public_key: 'KEY_A' },
        { id: 2, peer_name: 'bob', public_key: 'KEY_B' },
      ]
      const clones = [
        { id: 11, peer_name: 'alice-renamed', public_key: 'KEY_A' },
        { id: 12, peer_name: 'carol', public_key: 'KEY_C' },
      ]
      const { pairs, structural } = matchEntities(spec, parents, clones)
      expect(structural).toEqual({ peerPairs: 1, onlyParent: 1, onlyClone: 1 })
      // KEY_A paired
      const paired = pairs.find(([p, c]) => p && c)
      expect(paired[0].id).toBe(1)
      expect(paired[1].id).toBe(11)
      // KEY_B only parent, KEY_C only clone
      expect(pairs.some(([p, c]) => p?.id === 2 && c === null)).toBe(true)
      expect(pairs.some(([p, c]) => p === null && c?.id === 12)).toBe(true)
    })
    it('prefers steady-state name match when present', () => {
      const parents = [{ id: 1, peer_name: 'alice', public_key: 'KEY_A' }]
      const clones = [{ id: 11, peer_name: 'alice', public_key: 'KEY_DIFFERENT' }]
      const { structural } = matchEntities(spec, parents, clones)
      expect(structural.peerPairs).toBe(1)
    })
  })

  describe('IPSec (match by remote_id, NOT connection_name)', () => {
    const spec = PROTOCOLS.ipsec
    it('pairs by remote_id even when connection_name has been re-homed', () => {
      // connection_name differs (twin clones re-home the domain) — remote_id
      // is the stable identity. Note: name tier would NOT match here.
      const parents = [
        { id: 1, connection_name: 'phone@parent.example', remote_id: 'phone@parent.example' },
        { id: 2, connection_name: 'tablet@parent.example', remote_id: 'tablet@parent.example' },
      ]
      const clones = [
        { id: 21, connection_name: 'phone@clone.example', remote_id: 'phone@parent.example' },
      ]
      const { pairs, structural } = matchEntities(spec, parents, clones)
      expect(structural).toEqual({ peerPairs: 1, onlyParent: 1, onlyClone: 0 })
      const paired = pairs.find(([p, c]) => p && c)
      expect(paired[0].id).toBe(1)
      expect(paired[1].id).toBe(21)
      expect(pairs.some(([p, c]) => p?.id === 2 && c === null)).toBe(true)
    })
    it('reports only-clone connections', () => {
      const parents = [{ id: 1, connection_name: 'a', remote_id: 'a@x' }]
      const clones = [
        { id: 21, connection_name: 'a', remote_id: 'a@x' },
        { id: 22, connection_name: 'extra', remote_id: 'extra@x' },
      ]
      const { structural } = matchEntities(spec, parents, clones)
      expect(structural).toEqual({ peerPairs: 1, onlyParent: 0, onlyClone: 1 })
    })
  })

  describe('OpenVPN (match by certificate_serial)', () => {
    const spec = PROTOCOLS.openvpn
    it('pairs by certificate_serial with name fallback, counts structure', () => {
      const parents = [
        { id: 1, client_name: 'laptop', certificate_serial: 'SER_1' },
        { id: 2, client_name: 'desktop', certificate_serial: 'SER_2' },
      ]
      const clones = [
        // renamed but same serial → still matches via identity tier
        { id: 31, client_name: 'laptop-2', certificate_serial: 'SER_1' },
        { id: 32, client_name: 'phone', certificate_serial: 'SER_3' },
      ]
      const { pairs, structural } = matchEntities(spec, parents, clones)
      expect(structural).toEqual({ peerPairs: 1, onlyParent: 1, onlyClone: 1 })
      const paired = pairs.find(([p, c]) => p && c)
      expect(paired[0].id).toBe(1)
      expect(paired[1].id).toBe(31)
    })
  })
})

// ===========================================================================
// buildRows — per-protocol field comparison + gap flags.
// ===========================================================================
describe('buildRows', () => {
  // Interface address context: parent and clone live in different /24s but
  // the host octet is preserved between twins (subnet-shift = OK).
  const ctx = {
    parentIfaceAddr: ['10.10.0.1/24'],
    cloneIfaceAddr: ['10.20.0.1/24'],
  }

  describe('presence rows (only one side)', () => {
    it('emits a single only-in-parent gap row', () => {
      const spec = PROTOCOLS.wireguard
      const rows = buildRows(spec, ctx, { id: 1, peer_name: 'alice', public_key: 'K' }, null)
      expect(rows).toHaveLength(1)
      expect(rows[0].gap).toBe(true)
      expect(rows[0].note).toBe('only in parent')
      expect(rows[0].peer).toBe('alice')
    })
    it('emits a single only-in-clone gap row (IPSec)', () => {
      const spec = PROTOCOLS.ipsec
      const rows = buildRows(spec, ctx, null, { id: 9, connection_name: 'phone', remote_id: 'phone@x' })
      expect(rows).toHaveLength(1)
      expect(rows[0].gap).toBe(true)
      expect(rows[0].note).toBe('only in clone')
    })
  })

  describe('WireGuard field comparison', () => {
    const spec = PROTOCOLS.wireguard
    it('subnet-shifted VIP with preserved host octet is NOT a gap; differing routed nets ARE', () => {
      const parent = {
        id: 1,
        peer_name: 'alice',
        public_key: 'K',
        wg_interface_ip: '10.10.0.5/32',
        allowed_ips: '10.10.0.5/32, 192.168.50.0/24',
        peer_networks: ['172.16.0.0/24'],
        server_networks: [],
      }
      const clone = {
        id: 11,
        peer_name: 'alice',
        public_key: 'K',
        wg_interface_ip: '10.20.0.5/32',
        allowed_ips: '10.20.0.5/32, 192.168.99.0/24', // routed net differs
        peer_networks: ['172.16.0.0/24'],
        server_networks: [],
      }
      const rows = buildRows(spec, ctx, parent, clone, {}, {})
      const vip = rowFor(rows, 'VIP (IPv4)')
      expect(vip.gap).toBe(false)
      expect(vip.note).toBe('subnet-shifted (twin OK)')

      const routed = rowFor(rows, 'AllowedIPs (routed nets)')
      expect(routed.gap).toBe(true)

      const peerNets = rowFor(rows, 'Networks behind peers')
      expect(peerNets.gap).toBe(false)
    })
    it('flags a differing host octet as a VIP gap', () => {
      const parent = { id: 1, peer_name: 'a', public_key: 'K', allowed_ips: '10.10.0.5/32' }
      const clone = { id: 11, peer_name: 'a', public_key: 'K', allowed_ips: '10.20.0.6/32' }
      const rows = buildRows(spec, ctx, parent, clone, {}, {})
      const vip = rowFor(rows, 'VIP (IPv4)')
      expect(vip.gap).toBe(true)
      expect(vip.note).toContain('host octet differs')
    })
    it('compares bypass + excluded networks from the supplied maps', () => {
      const parent = { id: 1, peer_name: 'a', public_key: 'K', allowed_ips: '10.10.0.5/32' }
      const clone = { id: 11, peer_name: 'a', public_key: 'K', allowed_ips: '10.20.0.5/32' }
      const bypassMap = { 1: ['8.8.8.8/32'], 11: ['1.1.1.1/32'] } // differ → gap
      const excludedMap = { 1: ['192.168.0.0/16'], 11: ['192.168.0.0/16'] } // equal → no gap
      const rows = buildRows(spec, ctx, parent, clone, bypassMap, excludedMap)
      expect(rowFor(rows, 'Bypass Networks').gap).toBe(true)
      expect(rowFor(rows, 'Excluded Networks').gap).toBe(false)
    })
  })

  describe('IPSec field comparison', () => {
    const spec = PROTOCOLS.ipsec
    it('flags remote_id and TS gaps, treats subnet-shifted VIP as OK', () => {
      const parent = {
        id: 1,
        connection_name: 'phone@parent',
        remote_id: 'phone@parent.example',
        virtual_ip: '10.10.0.7',
        local_ts: ['0.0.0.0/0'],
        remote_ts: ['10.10.0.7/32'],
        peer_networks: ['172.20.0.0/24'],
        server_networks: ['10.0.0.0/8'],
      }
      const clone = {
        id: 21,
        connection_name: 'phone@clone',
        remote_id: 'phone@clone.example', // re-homed identity → gap
        virtual_ip: '10.20.0.7', // subnet-shift, host preserved → OK
        local_ts: ['0.0.0.0/0'],
        remote_ts: ['10.20.0.7/32'], // host octet preserved but prefix shifted
        peer_networks: ['172.20.0.0/24'],
        server_networks: ['10.0.0.0/8'],
      }
      const rows = buildRows(spec, ctx, parent, clone, {}, {})
      expect(rowFor(rows, 'remote_id (IKE identity)').gap).toBe(true)
      expect(rowFor(rows, 'VIP (IPv4)').gap).toBe(false)
      expect(rowFor(rows, 'VIP (IPv4)').note).toBe('subnet-shifted (twin OK)')
      // remote_ts differs as a raw set (10.10.x vs 10.20.x) → gap
      expect(rowFor(rows, 'remote_ts (client TS)').gap).toBe(true)
      expect(rowFor(rows, 'Networks behind peers').gap).toBe(false)
      expect(rowFor(rows, 'Networks behind server').gap).toBe(false)
    })
    it('reports no remote_id gap when IKE identity matches', () => {
      const base = {
        id: 1,
        connection_name: 'x',
        remote_id: 'x@same.example',
        virtual_ip: '10.10.0.9',
        local_ts: [],
        remote_ts: [],
        peer_networks: [],
        server_networks: [],
      }
      const clone = { ...base, id: 21, virtual_ip: '10.20.0.9' }
      const rows = buildRows(spec, ctx, base, clone, {}, {})
      expect(rowFor(rows, 'remote_id (IKE identity)').gap).toBe(false)
      expect(gapFields(rows)).toEqual([]) // a clean twin: no gaps at all
    })
    it('compares IPSec bypass/excluded from the maps', () => {
      const base = {
        id: 1,
        connection_name: 'x',
        remote_id: 'x@e',
        virtual_ip: '10.10.0.9',
        local_ts: [],
        remote_ts: [],
        peer_networks: [],
        server_networks: [],
      }
      const clone = { ...base, id: 21, virtual_ip: '10.20.0.9' }
      const bypassMap = { 1: [{ network: '8.8.8.8/32' }], 21: [{ network: '8.8.8.8/32' }] }
      const excludedMap = { 1: [{ network: '192.168.1.0/24' }], 21: [] }
      const rows = buildRows(spec, ctx, base, clone, bypassMap, excludedMap)
      expect(rowFor(rows, 'Bypass Networks').gap).toBe(false)
      expect(rowFor(rows, 'Excluded Networks').gap).toBe(true)
    })
  })

  describe('OpenVPN field comparison', () => {
    const spec = PROTOCOLS.openvpn
    it('compares assigned IPs, push routes, iroutes and bypass', () => {
      const parent = {
        id: 1,
        client_name: 'laptop',
        certificate_serial: 'S1',
        assigned_ip: '10.10.0.4',
        assigned_ip_ipv6: '',
        push_routes: ['192.168.10.0/24'],
        iroutes: [],
      }
      const clone = {
        id: 31,
        client_name: 'laptop',
        certificate_serial: 'S1',
        assigned_ip: '10.20.0.4', // subnet-shift, host preserved → OK
        assigned_ip_ipv6: '',
        push_routes: ['192.168.99.0/24'], // differs → gap
        iroutes: [],
      }
      const bypassMap = { 1: ['1.1.1.1/32'], 31: ['1.1.1.1/32'] } // equal
      const rows = buildRows(spec, ctx, parent, clone, bypassMap, {})
      expect(rowFor(rows, 'VIP (IPv4)').gap).toBe(false)
      expect(rowFor(rows, 'Push Routes').gap).toBe(true)
      expect(rowFor(rows, 'iroutes (client-side nets)').gap).toBe(false)
      expect(rowFor(rows, 'Bypass Networks').gap).toBe(false)
    })
    it('handles OpenVPN clients with no bypass data gracefully (omitted maps)', () => {
      const parent = {
        id: 1,
        client_name: 'a',
        certificate_serial: 'S',
        assigned_ip: '10.10.0.4',
        push_routes: [],
        iroutes: [],
      }
      const clone = { ...parent, id: 31, assigned_ip: '10.20.0.4' }
      // No bypassMap / excludedMap supplied at all.
      const rows = buildRows(spec, ctx, parent, clone)
      // Bypass/Excluded rows still render, both empty → no gap.
      expect(rowFor(rows, 'Bypass Networks').gap).toBe(false)
      expect(rowFor(rows, 'Excluded Networks').gap).toBe(false)
      expect(gapFields(rows)).toEqual([])
    })
  })
})

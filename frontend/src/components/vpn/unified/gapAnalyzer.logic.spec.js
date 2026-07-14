import { describe, it, expect } from 'vitest'
import {
  PROTOCOLS,
  UNREADABLE_SYNCED_FIELDS,
  getProtocolSpec,
  normalizeProtocol,
  unreadableSyncedFields,
  matchEntities,
  buildRows,
  netStrings,
  setEqual,
  scalarEqual,
  tsEqual,
} from './gapAnalyzer.logic'

// ---------------------------------------------------------------------------
// Helpers to pull rows out of a buildRows() result.
// ---------------------------------------------------------------------------
const rowFor = (rows, field) => rows.find((r) => r.field === field)
const gapFields = (rows) => rows.filter((r) => r.gap).map((r) => r.field)
const infoFields = (rows) => rows.filter((r) => r.info).map((r) => r.field)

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

// ===========================================================================
// NULL vs '' — the phantom-drift class.
//
// LIVE (2026-07-13, all seven WireGuard twin pairs): comparing
// wireguard_peers.country_code with a naive IS DISTINCT FROM reports 88
// diverging peer pairs; 0 of them survive COALESCE(x,''). Every one is a
// source NULL against a clone ''. Same class for peer_networks (37 -> 0) and
// server_networks (54 -> 12). Nothing in this module may reintroduce it.
// ===========================================================================
describe('NULL / empty-string normalisation', () => {
  it('scalarEqual treats null, undefined and the empty string as the same value', () => {
    expect(scalarEqual(null, '')).toBe(true)
    expect(scalarEqual(undefined, '')).toBe(true)
    expect(scalarEqual(null, undefined)).toBe(true)
    expect(scalarEqual('', '  ')).toBe(true)
    expect(scalarEqual('AT', 'at')).toBe(true)
    expect(scalarEqual(null, 'AT')).toBe(false)
  })
  it('setEqual treats null, undefined and the empty string as the empty set', () => {
    expect(setEqual(null, [])).toBe(true)
    expect(setEqual(undefined, '')).toBe(true)
    expect(setEqual('', [])).toBe(true)
    expect(setEqual(null, ['10.0.0.0/8'])).toBe(false)
  })
  it('setEqual is order- and case-insensitive set equality over CSV/array input', () => {
    // Retained from the pre-multi-protocol suite: setEqual still backs every
    // list-valued gap decision (listRow), so order-insensitivity, CSV-vs-array
    // cross-shape equality and CIDR discrimination must stay pinned.
    expect(setEqual(['10.0.0.0/8', '192.168.0.0/16'], ['192.168.0.0/16', '10.0.0.0/8'])).toBe(true)
    expect(setEqual('10.0.0.0/8', ['10.0.0.0/8'])).toBe(true)
    expect(setEqual(['10.0.0.0/8'], ['10.0.0.0/24'])).toBe(false)
  })
  it('tsEqual compares timestamps as instants, and both-NULL as equal', () => {
    expect(tsEqual(null, '')).toBe(true)
    expect(tsEqual('2026-07-13T10:00:00Z', '2026-07-13T12:00:00+02:00')).toBe(true)
    expect(tsEqual('2026-07-13T10:00:00Z', '2026-07-14T10:00:00Z')).toBe(false)
    expect(tsEqual('2026-07-13T10:00:00Z', null)).toBe(false)
  })
  it('emits NO gap for a source NULL against a clone empty string (the live 88-row case)', () => {
    const spec = PROTOCOLS.wireguard
    const ctx = { parentIfaceAddr: [], cloneIfaceAddr: [] }
    const parent = {
      id: 1, peer_name: 'p', public_key: 'K',
      user_id: null, peer_type: null, peer_networks: null, server_networks: null, expires_at: null,
    }
    const clone = {
      id: 11, peer_name: 'p', public_key: 'K',
      user_id: '', peer_type: '', peer_networks: '', server_networks: '', expires_at: '',
    }
    expect(gapFields(buildRows(spec, ctx, parent, clone))).toEqual([])
  })
})

// ===========================================================================
// netStrings — per network_type, tolerant of every response shape.
// ===========================================================================
describe('netStrings', () => {
  it('normalises the many bypass/excluded response shapes', () => {
    expect(netStrings(['10.0.0.0/8'])).toEqual(['10.0.0.0/8'])
    expect(netStrings({ data: [{ network: '10.0.0.0/8' }] })).toEqual(['10.0.0.0/8'])
    expect(netStrings({ bypass_networks: [{ cidr: '192.168.0.0/16' }] })).toEqual(['192.168.0.0/16'])
    expect(netStrings({ networks: [{ network_cidr: '172.16.0.0/12' }] })).toEqual(['172.16.0.0/12'])
    expect(netStrings(null)).toEqual([])
    expect(netStrings({})).toEqual([])
    // The live endpoint answers { networks: null, count: 0 } when empty.
    expect(netStrings({ success: true, networks: null, count: 0 })).toEqual([])
  })

  it('filters by network_type — the same CIDR may exist as BOTH bypass and excluded', () => {
    // peer_bypass_networks is ONE table with a (peer_id, network, network_type)
    // unique key: this row pair is legal, not a duplicate. Collapsing the two
    // types is what produced phantom drift in an earlier audit.
    const resp = {
      networks: [
        { network: '10.10.10.0/24', network_type: 'bypass', enabled: true },
        { network: '10.10.10.0/24', network_type: 'excluded', enabled: true },
        { network: '192.168.9.0/24', network_type: 'bypass', enabled: true },
      ],
    }
    expect(netStrings(resp, 'bypass')).toEqual(['10.10.10.0/24', '192.168.9.0/24'])
    expect(netStrings(resp, 'excluded')).toEqual(['10.10.10.0/24'])
    // No expected type -> no filtering (back-compatible).
    expect(netStrings(resp)).toHaveLength(3)
  })

  it('passes through entries that carry no network_type (the IPSec endpoint omits it)', () => {
    const resp = { networks: [{ network: '8.8.8.8/32', enabled: true }] }
    expect(netStrings(resp, 'bypass')).toEqual(['8.8.8.8/32'])
    expect(netStrings(resp, 'excluded')).toEqual(['8.8.8.8/32'])
  })

  it('marks a disabled entry — enabled is part of the reconciler diff key', () => {
    const resp = { networks: [{ network: '8.8.8.8/32', enabled: false, network_type: 'bypass' }] }
    expect(netStrings(resp, 'bypass')).toEqual(['8.8.8.8/32 (disabled)'])
  })
})

// ===========================================================================
// The synced-but-unreadable caveat lists.
// ===========================================================================
describe('UNREADABLE_SYNCED_FIELDS', () => {
  it('never overlaps with a field the row builders actually compare', () => {
    // A field cannot be both "compared" and "not readable" — that would mean
    // the analyzer is comparing something it admits it cannot read.
    const ctx = { parentIfaceAddr: ['10.10.0.1/24'], cloneIfaceAddr: ['10.20.0.1/24'] }
    const fixtures = {
      wireguard: [{ id: 1, peer_name: 'a', public_key: 'K' }, { id: 2, peer_name: 'a', public_key: 'K' }],
      openvpn: [{ id: 1, client_name: 'a' }, { id: 2, client_name: 'a' }],
      ipsec: [{ id: 1, connection_name: 'a', remote_id: 'a@x' }, { id: 2, connection_name: 'a', remote_id: 'a@x' }],
    }
    for (const [protocol, [p, c]] of Object.entries(fixtures)) {
      const emitted = new Set(buildRows(getProtocolSpec(protocol), ctx, p, c).map((r) => r.field))
      for (const f of UNREADABLE_SYNCED_FIELDS[protocol]) {
        expect(emitted.has(f), `${protocol}.${f} is both compared and declared unreadable`).toBe(false)
      }
    }
  })
  it('unreadableSyncedFields() resolves per protocol and normalises awg', () => {
    expect(unreadableSyncedFields('ipsec')).toContain('auth_method')
    expect(unreadableSyncedFields('awg')).toEqual(UNREADABLE_SYNCED_FIELDS.wireguard)
    expect(unreadableSyncedFields('nope')).toEqual([])
  })

  // The UI renders this list under "a sync copies them regardless". A column the
  // reconciler deliberately RE-HOMES must therefore never appear in it: claiming
  // a sync copies a pool-assigned address is the permanent-diff failure mode,
  // written in prose. assigned_ip* (OpenVPN) and virtual_ip* (IPSec) are
  // excluded from SyncClientFieldsToClone / SyncConnectionFieldsToClone by name.
  it('never lists a column that is re-homed by design as "synced"', () => {
    const REHOMED = [
      'assigned_ip', 'assigned_ip_ipv6', 'static_ip', 'ccd_config',
      'virtual_ip', 'virtual_ip_ipv6', 'remote_address', 'endpoint',
      'client_allowed_ips',
    ]
    for (const [protocol, fields] of Object.entries(UNREADABLE_SYNCED_FIELDS)) {
      for (const f of fields) {
        expect(REHOMED, `${protocol}: "${f}" is re-homed, not synced`).not.toContain(f)
      }
    }
  })

  // wireguard_peers.routing_policy is NOT peer_routing_rules.routing_policy —
  // the component fetches the latter from its own endpoint and DOES render it as
  // a row named "routing_policy". Naming the unreadable one bare would read as
  // "the routing_policy row you can see is not comparable", which is false.
  it('disambiguates the WireGuard peer routing_policy column from the rule row', () => {
    expect(UNREADABLE_SYNCED_FIELDS.wireguard).not.toContain('routing_policy')
    expect(UNREADABLE_SYNCED_FIELDS.wireguard).toContain('routing_policy (wireguard_peers column)')
  })

  // SyncBypassNetworksToClone diffs on (network, network_type, enabled,
  // priority). The WG/OpenVPN bypass endpoint projects network / network_name /
  // enabled / network_type but NOT priority — and it is the SAME endpoint for
  // both protocols, so the caveat belongs to both.
  it('names the bypass priority caveat for both protocols that share the endpoint', () => {
    expect(UNREADABLE_SYNCED_FIELDS.wireguard).toContain('bypass/excluded priority')
    expect(UNREADABLE_SYNCED_FIELDS.openvpn).toContain('bypass/excluded priority')
    // The IPSec endpoint DOES project priority (and description), so it must not
    // carry the caveat.
    expect(UNREADABLE_SYNCED_FIELDS.ipsec).not.toContain('bypass/excluded priority')
  })

  // All three rule reconcilers (SyncPeerRoutingRuleToClone /
  // SyncRoutingRuleToClone / SyncConnectionRoutingRuleToClone) copy
  // peer_routing_rules.protocol_preference and .priority, but
  // GetPeerRoutingRuleBy*Row projects neither — HandleGetPeerRouting answers only
  // routing_policy / exit_peer_id / exit_peer_name / region / interval_seconds /
  // current_index. routingRows() therefore cannot diff them, so every protocol
  // must disclose them as caveats. Without this the operator is told "no gaps"
  // while a manual sync silently rewrites protocol_preference (live: 'any' on 127
  // rules, 'wireguard' on 36 — it genuinely varies).
  it('discloses the peer_routing_rules columns the routing endpoint never projects', () => {
    for (const protocol of ['wireguard', 'openvpn', 'ipsec']) {
      expect(UNREADABLE_SYNCED_FIELDS[protocol],
        `${protocol} must disclose the unreadable protocol_preference`)
        .toContain('protocol_preference (peer_routing_rules)')
      expect(UNREADABLE_SYNCED_FIELDS[protocol],
        `${protocol} must disclose the unreadable rule priority`)
        .toContain('priority (peer_routing_rules)')
    }
    // Named in full, exactly like 'routing_policy (wireguard_peers column)': a bare
    // 'priority' would be read as the bypass/excluded priority caveat, a different
    // column on a different table.
    expect(UNREADABLE_SYNCED_FIELDS.ipsec).not.toContain('priority')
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
      const paired = pairs.find(([p, c]) => p && c)
      expect(paired[0].id).toBe(1)
      expect(paired[1].id).toBe(11)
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

  describe('OpenVPN (certificate_serial, name fallback)', () => {
    const spec = PROTOCOLS.openvpn
    it('pairs by certificate_serial with name fallback, counts structure', () => {
      const parents = [
        { id: 1, client_name: 'laptop', certificate_serial: 'SER_1' },
        { id: 2, client_name: 'desktop', certificate_serial: 'SER_2' },
      ]
      const clones = [
        { id: 31, client_name: 'laptop-2', certificate_serial: 'SER_1' },
        { id: 32, client_name: 'phone', certificate_serial: 'SER_3' },
      ]
      const { pairs, structural } = matchEntities(spec, parents, clones)
      expect(structural).toEqual({ peerPairs: 1, onlyParent: 1, onlyClone: 1 })
      const paired = pairs.find(([p, c]) => p && c)
      expect(paired[0].id).toBe(1)
      expect(paired[1].id).toBe(31)
    })
    it('still pairs on client_name alone — the live list endpoint omits certificate_serial', () => {
      // convertOpenVPNClientToResponse never assigns CertificateSerial, so the
      // identity tier is inert against real data and the name tier carries the
      // match. client_name IS synced by SyncClientFieldsToClone, so it agrees
      // in steady state.
      const parents = [{ id: 1, client_name: 'laptop' }]
      const clones = [{ id: 31, client_name: 'laptop' }]
      expect(matchEntities(spec, parents, clones).structural.peerPairs).toBe(1)
    })
  })
})

// ===========================================================================
// buildRows — per-protocol field coverage + gap-vs-info classification.
// ===========================================================================
describe('buildRows', () => {
  // Parent and clone live in different /24s but the host octet is preserved
  // between twins (subnet-shift = OK).
  const ctx = {
    parentIfaceAddr: ['10.10.0.1/24'],
    cloneIfaceAddr: ['10.20.0.1/24'],
  }

  describe('presence rows (only one side)', () => {
    it('emits a single only-in-parent gap row', () => {
      const rows = buildRows(PROTOCOLS.wireguard, ctx, { id: 1, peer_name: 'alice', public_key: 'K' }, null)
      expect(rows).toHaveLength(1)
      expect(rows[0].gap).toBe(true)
      expect(rows[0].note).toBe('only in parent')
      expect(rows[0].peer).toBe('alice')
    })
    it('emits a single only-in-clone gap row (IPSec)', () => {
      const rows = buildRows(PROTOCOLS.ipsec, ctx, null, { id: 9, connection_name: 'phone', remote_id: 'phone@x' })
      expect(rows).toHaveLength(1)
      expect(rows[0].gap).toBe(true)
      expect(rows[0].note).toBe('only in clone')
    })
  })

  // -------------------------------------------------------------------------
  describe('WireGuard field comparison', () => {
    const spec = PROTOCOLS.wireguard

    it('covers every column BuildPeerSyncPlan syncs and can read', () => {
      const rows = buildRows(spec, ctx, { id: 1, peer_name: 'a', public_key: 'K' }, { id: 2, peer_name: 'a', public_key: 'K' })
      const fields = rows.map((r) => r.field)
      for (const f of [
        'AllowedIPs (routed nets)',
        'Networks behind peers', 'Networks behind server',
        'Bypass Networks', 'Excluded Networks',
        'peer_name', 'peer_type', 'user_id', 'persistent_keepalive', 'dns_only', 'expires_at',
      ]) {
        expect(fields, `missing synced field ${f}`).toContain(f)
      }
    })

    it('subnet-shifted VIP with preserved host octet is NOT a gap; differing routed nets ARE', () => {
      const parent = {
        id: 1, peer_name: 'alice', public_key: 'K',
        wg_interface_ip: '10.10.0.5/32',
        allowed_ips: '10.10.0.5/32, 192.168.50.0/24',
        peer_networks: ['172.16.0.0/24'],
        server_networks: [],
      }
      const clone = {
        id: 11, peer_name: 'alice', public_key: 'K',
        wg_interface_ip: '10.20.0.5/32',
        allowed_ips: '10.20.0.5/32, 192.168.99.0/24', // routed net differs
        peer_networks: ['172.16.0.0/24'],
        server_networks: [],
      }
      const rows = buildRows(spec, ctx, parent, clone, {}, {})
      const vip = rowFor(rows, 'VIP (IPv4)')
      expect(vip.gap).toBe(false)
      expect(vip.note).toBe('subnet-shifted (twin OK)')
      expect(rowFor(rows, 'AllowedIPs (routed nets)').gap).toBe(true)
      expect(rowFor(rows, 'Networks behind peers').gap).toBe(false)
    })

    it('flags a differing host octet as a VIP gap — the WG VIP IS re-homed by the sync', () => {
      const parent = { id: 1, peer_name: 'a', public_key: 'K', allowed_ips: '10.10.0.5/32' }
      const clone = { id: 11, peer_name: 'a', public_key: 'K', allowed_ips: '10.20.0.6/32' }
      const vip = rowFor(buildRows(spec, ctx, parent, clone, {}, {}), 'VIP (IPv4)')
      expect(vip.gap).toBe(true)
      expect(vip.note).toContain('host octet differs')
    })

    it('compares bypass + excluded networks per network_type', () => {
      const parent = { id: 1, peer_name: 'a', public_key: 'K', allowed_ips: '10.10.0.5/32' }
      const clone = { id: 11, peer_name: 'a', public_key: 'K', allowed_ips: '10.20.0.5/32' }
      const bypassMap = { 1: ['8.8.8.8/32'], 11: ['1.1.1.1/32'] }        // differ -> gap
      const excludedMap = { 1: ['192.168.0.0/16'], 11: ['192.168.0.0/16'] } // equal -> no gap
      const rows = buildRows(spec, ctx, parent, clone, bypassMap, excludedMap)
      expect(rowFor(rows, 'Bypass Networks').gap).toBe(true)
      expect(rowFor(rows, 'Excluded Networks').gap).toBe(false)
    })

    it('does NOT cross-contaminate bypass and excluded when a CIDR exists under both types', () => {
      const parent = { id: 1, peer_name: 'a', public_key: 'K' }
      const clone = { id: 11, peer_name: 'a', public_key: 'K' }
      // Both sides hold the SAME CIDR as bypass AND as excluded. Converged.
      const both = {
        networks: [
          { network: '10.10.10.0/24', network_type: 'bypass', enabled: true },
          { network: '10.10.10.0/24', network_type: 'excluded', enabled: true },
        ],
      }
      const rows = buildRows(spec, ctx, parent, clone, { 1: both, 11: both }, { 1: both, 11: both })
      expect(rowFor(rows, 'Bypass Networks').gap).toBe(false)
      expect(rowFor(rows, 'Bypass Networks').parentItems).toEqual(['10.10.10.0/24'])
      expect(rowFor(rows, 'Excluded Networks').gap).toBe(false)
      expect(rowFor(rows, 'Excluded Networks').parentItems).toEqual(['10.10.10.0/24'])
    })

    it('flags the syncable settings columns when they drift', () => {
      const parent = {
        id: 1, peer_name: 'alice', public_key: 'K', peer_type: 'shielded',
        user_id: 'u-1', persistent_keepalive: 25, dns_only: false,
        expires_at: '2026-12-31T00:00:00Z',
      }
      const clone = {
        id: 11, peer_name: 'alice', public_key: 'K', peer_type: 'client',   // drift
        user_id: null,                                                       // drift (owner cleared)
        persistent_keepalive: 15,                                            // drift
        dns_only: true,                                                      // drift
        expires_at: '2027-01-31T00:00:00Z',                                  // drift
      }
      const rows = buildRows(spec, ctx, parent, clone)
      expect(gapFields(rows)).toEqual(
        expect.arrayContaining(['peer_type', 'user_id', 'persistent_keepalive', 'dns_only', 'expires_at'])
      )
      expect(rowFor(rows, 'peer_name').gap).toBe(false)
    })

    it('expires_at compares as an INSTANT, not as a string', () => {
      const parent = { id: 1, peer_name: 'a', public_key: 'K', expires_at: '2026-12-31T10:00:00Z' }
      const clone = { id: 11, peer_name: 'a', public_key: 'K', expires_at: '2026-12-31T12:00:00+02:00' }
      expect(rowFor(buildRows(spec, ctx, parent, clone), 'expires_at').gap).toBe(false)
    })

    // --- The exclusion list: these differ BY DESIGN and may never be a gap. ---
    it('endpoint is informational, never a gap — it is reclaimed from each agent', () => {
      // LIVE 2026-07-13: 21/24 matched peers on wgShield1 -> its clone carry a
      // different endpoint in steady state. A gap here would never close.
      const parent = { id: 1, peer_name: 'a', public_key: 'K', endpoint: '192.0.2.2:60179' }
      const clone = { id: 11, peer_name: 'a', public_key: 'K', endpoint: '[2001:db8:a:1c61::150]:51823' }
      const rows = buildRows(spec, ctx, parent, clone)
      const r = rowFor(rows, 'endpoint')
      expect(r.gap).toBe(false)
      expect(r.info).toBe(true)
      expect(r.note).toContain('never synced')
      expect(gapFields(rows)).not.toContain('endpoint')
    })

    it('client_allowed_ips is informational, never a gap — it is derived, not a column', () => {
      const parent = { id: 1, peer_name: 'a', public_key: 'K', client_allowed_ips: '10.10.0.0/24,0.0.0.0/0' }
      const clone = { id: 11, peer_name: 'a', public_key: 'K', client_allowed_ips: '10.20.0.0/24,0.0.0.0/0' }
      const rows = buildRows(spec, ctx, parent, clone)
      const r = rowFor(rows, 'client_allowed_ips')
      expect(r.gap).toBe(false)
      expect(r.info).toBe(true)
      expect(gapFields(rows)).not.toContain('client_allowed_ips')
      expect(infoFields(rows)).toEqual(expect.arrayContaining(['client_allowed_ips', 'endpoint']))
    })

    it('a converged WireGuard twin produces ZERO gaps (reconciler is a no-op in steady state)', () => {
      const parent = {
        id: 1, peer_name: 'alice', public_key: 'K', peer_type: 'shielded', user_id: 'u-1',
        persistent_keepalive: 25, dns_only: false, expires_at: null,
        wg_interface_ip: '10.10.0.5/32', allowed_ips: '10.10.0.5/32,192.168.50.0/24',
        peer_networks: '172.16.0.0/24', server_networks: null,
        // The three by-design divergences a real twin always carries:
        endpoint: '192.0.2.2:60179',
        client_allowed_ips: '10.10.0.0/24',
      }
      const clone = {
        ...parent, id: 11,
        wg_interface_ip: '10.20.0.5/32', allowed_ips: '10.20.0.5/32,192.168.50.0/24',
        server_networks: '',                                   // NULL vs '' — not drift
        endpoint: '[2001:db8:a:1c61::150]:51823',
        client_allowed_ips: '10.20.0.0/24',
      }
      expect(gapFields(buildRows(PROTOCOLS.wireguard, ctx, parent, clone))).toEqual([])
    })
  })

  // -------------------------------------------------------------------------
  describe('IPSec field comparison', () => {
    const spec = PROTOCOLS.ipsec

    it('covers every column SyncConnectionFieldsToClone syncs and can read', () => {
      const rows = buildRows(spec, ctx,
        { id: 1, connection_name: 'a', remote_id: 'a@x' },
        { id: 2, connection_name: 'a', remote_id: 'a@x' })
      const fields = rows.map((r) => r.field)
      for (const f of [
        'remote_id (IKE identity)', 'local_ts (server TS)', 'remote_ts (client TS)',
        'Networks behind peers', 'Networks behind server',
        'Bypass Networks', 'Excluded Networks',
        'connection_name', 'user_id', 'device_type',
      ]) {
        expect(fields, `missing synced field ${f}`).toContain(f)
      }
    })

    // rekey_time IS synced by SyncConnectionFieldsToClone but is NOT projected:
    // the `json:"rekey_time,omitempty"` tag sits on the internal IPSecConnection
    // model, NOT on IPSecConnectionResponse — which declares no such field, and
    // convertIPSecConnectionToResponse never assigns one. LIVE PROOF
    // (2026-07-13, GET /api/v1/ipsec/connections): the key is absent from every
    // response object. Emitting a row would therefore report "match" on a value
    // nobody read — the false all-clear. It belongs in the caveat list.
    it('does NOT emit a rekey_time row; declares it unreadable instead', () => {
      const rows = buildRows(spec, ctx,
        { id: 1, connection_name: 'a', remote_id: 'a@x' },
        { id: 2, connection_name: 'a', remote_id: 'a@x' })
      expect(rows.map((r) => r.field)).not.toContain('rekey_time')
      expect(UNREADABLE_SYNCED_FIELDS.ipsec).toContain('rekey_time')
    })

    it('flags remote_id and TS drift; the VIP is informational (pool-assigned)', () => {
      const parent = {
        id: 1, connection_name: 'phone', remote_id: 'phone@parent.example',
        virtual_ip: '10.10.0.7',
        local_ts: ['0.0.0.0/0'], remote_ts: ['10.10.0.7/32'],
        peer_networks: ['172.20.0.0/24'], server_networks: ['10.0.0.0/8'],
      }
      const clone = {
        id: 21, connection_name: 'phone', remote_id: 'phone@clone.example', // drift -> gap
        virtual_ip: '10.20.0.7',                                            // by design
        local_ts: ['0.0.0.0/0'], remote_ts: ['10.20.0.7/32'],               // drift -> gap
        peer_networks: ['172.20.0.0/24'], server_networks: ['10.0.0.0/8'],
      }
      const rows = buildRows(spec, ctx, parent, clone, {}, {})
      // remote_id IS copied verbatim by SyncConnectionFieldsToClone (it is the
      // INTERFACE's local_id that re-homes) -> a real, closable gap.
      expect(rowFor(rows, 'remote_id (IKE identity)').gap).toBe(true)
      expect(rowFor(rows, 'remote_id (IKE identity)').note).toContain('copied verbatim')
      // The IPSec VIP is NOT in the sync statement -> never a gap.
      expect(rowFor(rows, 'VIP (IPv4)').gap).toBe(false)
      expect(rowFor(rows, 'VIP (IPv4)').info).toBe(true)
      expect(rowFor(rows, 'VIP (IPv4)').note).toContain('never synced')
      // remote_ts IS synced verbatim -> a raw set difference is a real gap.
      expect(rowFor(rows, 'remote_ts (client TS)').gap).toBe(true)
      expect(rowFor(rows, 'Networks behind peers').gap).toBe(false)
      expect(rowFor(rows, 'Networks behind server').gap).toBe(false)
    })

    it('remote_address is informational, never a gap — it is agent-derived', () => {
      // SyncConnectionFieldsToClone excludes it by name: cmd/agent's
      // ipsec_sa_monitor reports the live SA peer address and the two twins are
      // hit by DIFFERENT agents. Copying it was a swanctl re-deploy loop; showing
      // it as a defect promises a fix that can never arrive.
      const parent = { id: 1, connection_name: 'x', remote_id: 'x@e', remote_address: '192.0.2.2' }
      const clone = { id: 21, connection_name: 'x', remote_id: 'x@e', remote_address: '192.0.2.46' }
      const rows = buildRows(spec, ctx, parent, clone, {}, {})
      const r = rowFor(rows, 'remote_address')
      expect(r.gap).toBe(false)
      expect(r.info).toBe(true)
      expect(r.note).toContain('never synced')
      expect(gapFields(rows)).toEqual([])
    })

    it('reports no gap at all for a converged IPSec twin', () => {
      const base = {
        id: 1, connection_name: 'x', remote_id: 'x@same.example', device_type: 'ios',
        user_id: 'u-9', virtual_ip: '10.10.0.9',
        local_ts: [], remote_ts: [], peer_networks: [], server_networks: null,
      }
      const clone = { ...base, id: 21, virtual_ip: '10.20.0.9', server_networks: '' }
      const rows = buildRows(spec, ctx, base, clone, {}, {})
      expect(rowFor(rows, 'remote_id (IKE identity)').gap).toBe(false)
      expect(gapFields(rows)).toEqual([])
    })

    it('compares IPSec bypass/excluded from the maps', () => {
      const base = {
        id: 1, connection_name: 'x', remote_id: 'x@e', virtual_ip: '10.10.0.9',
        local_ts: [], remote_ts: [], peer_networks: [], server_networks: [],
      }
      const clone = { ...base, id: 21, virtual_ip: '10.20.0.9' }
      // The IPSec endpoint filters server-side and its entries carry no
      // network_type — they must pass the type filter untouched.
      const bypassMap = { 1: [{ network: '8.8.8.8/32' }], 21: [{ network: '8.8.8.8/32' }] }
      const excludedMap = { 1: [{ network: '192.168.1.0/24' }], 21: [] }
      const rows = buildRows(spec, ctx, base, clone, bypassMap, excludedMap)
      expect(rowFor(rows, 'Bypass Networks').gap).toBe(false)
      expect(rowFor(rows, 'Excluded Networks').gap).toBe(true)
    })

    it('flags the syncable settings columns when they drift', () => {
      const base = { id: 1, connection_name: 'x', remote_id: 'x@e', device_type: 'ios', user_id: 'u-1' }
      const clone = { ...base, id: 21, device_type: 'android', user_id: 'u-2' }
      expect(gapFields(buildRows(spec, ctx, base, clone)))
        .toEqual(expect.arrayContaining(['device_type', 'user_id']))
    })
  })

  // -------------------------------------------------------------------------
  describe('OpenVPN field comparison', () => {
    const spec = PROTOCOLS.openvpn

    it('covers every column SyncClientFieldsToClone syncs and can read', () => {
      const rows = buildRows(spec, ctx, { id: 1, client_name: 'a' }, { id: 2, client_name: 'a' })
      const fields = rows.map((r) => r.field)
      for (const f of [
        'Push Routes', 'iroutes (client-side nets)', 'Bypass Networks', 'Excluded Networks',
        'client_name', 'client_type', 'user_id', 'persistent_tunnel',
        'certificate_revoked',
      ]) {
        expect(fields, `missing synced field ${f}`).toContain(f)
      }
    })

    // certificate_revoked_at / certificate_revoked_reason ARE in
    // SyncClientFieldsToClone, but convertOpenVPNClientToResponse never assigns
    // them (VERIFIED against the converter: it maps ID, InterfaceID, ClientName,
    // ClientType, CertificateRevoked, bytes, IsConnected, PersistentTunnel,
    // CanDownloadConfig, timestamps, UserID, AssignedIP, PushRoutes, IRoutes and
    // the connection state — and nothing else). Both sides therefore always read
    // as empty, so a row would report "match" on a value nobody read. That false
    // all-clear is the exact failure this analyzer exists to prevent, so the
    // columns are NAMED, not compared.
    it('does not fake a "match" for the revocation columns the DTO never projects', () => {
      const rows = buildRows(spec, ctx,
        { id: 1, client_name: 'a', certificate_revoked_reason: 'key-compromise' },
        { id: 2, client_name: 'a' })
      const fields = rows.map((r) => r.field)
      expect(fields).not.toContain('certificate_revoked_reason')
      expect(fields).not.toContain('certificate_revoked_at')
      expect(UNREADABLE_SYNCED_FIELDS.openvpn).toContain('certificate_revoked_reason')
      expect(UNREADABLE_SYNCED_FIELDS.openvpn).toContain('certificate_revoked_at')
    })

    it('the assigned IP is informational, never a gap — the clone owns its own pool', () => {
      // LIVE 2026-07-13 (ovnMobile1 -> its three clones): 8/8 matched clients
      // differ on assigned_ip AND assigned_ip_ipv6 on ALL THREE clones, in
      // steady state, host part preserved (10.100.121.2 -> 10.101.121.2,
      // fd47:42:42::2 -> fd57:42:42::2). 48 permanent phantom gaps if flagged.
      const parent = {
        id: 1, client_name: 'laptop',
        assigned_ip: '10.100.121.2', assigned_ip_ipv6: 'fd47:42:42::2',
      }
      const clone = {
        id: 31, client_name: 'laptop',
        assigned_ip: '10.101.121.2', assigned_ip_ipv6: 'fd57:42:42::2',
      }
      const rows = buildRows(spec, ctx, parent, clone)
      for (const f of ['VIP (IPv4)', 'VIP (IPv6)']) {
        expect(rowFor(rows, f).gap, `${f} must never be a gap`).toBe(false)
        expect(rowFor(rows, f).info).toBe(true)
        expect(rowFor(rows, f).note).toContain('never synced')
      }
      expect(gapFields(rows)).toEqual([])
    })

    it('stays informational even when the pool broke host-identity preservation', () => {
      // Different host octet is still NOT a gap: the sync does not touch the
      // column, so no button here could ever fix it.
      const parent = { id: 1, client_name: 'l', assigned_ip: '10.100.121.2' }
      const clone = { id: 31, client_name: 'l', assigned_ip: '10.101.121.9' }
      const r = rowFor(buildRows(spec, ctx, parent, clone), 'VIP (IPv4)')
      expect(r.gap).toBe(false)
      expect(r.info).toBe(true)
      expect(r.note).toContain('host octet differs') // diagnosis kept in the note
    })

    it('compares push routes, iroutes and bypass', () => {
      const parent = {
        id: 1, client_name: 'laptop', certificate_serial: 'S1',
        assigned_ip: '10.10.0.4', push_routes: ['192.168.10.0/24'], iroutes: [],
      }
      const clone = {
        id: 31, client_name: 'laptop', certificate_serial: 'S1',
        assigned_ip: '10.20.0.4', push_routes: ['192.168.99.0/24'], iroutes: [],
      }
      const bypassMap = { 1: ['1.1.1.1/32'], 31: ['1.1.1.1/32'] }
      const rows = buildRows(spec, ctx, parent, clone, bypassMap, {})
      expect(rowFor(rows, 'Push Routes').gap).toBe(true)
      expect(rowFor(rows, 'iroutes (client-side nets)').gap).toBe(false)
      expect(rowFor(rows, 'Bypass Networks').gap).toBe(false)
    })

    it('flags the syncable settings columns when they drift', () => {
      const parent = {
        id: 1, client_name: 'laptop', client_type: 'client', user_id: 'u-1',
        persistent_tunnel: true, certificate_revoked: false,
      }
      const clone = {
        id: 31, client_name: 'laptop', client_type: 'site', user_id: 'u-2',
        persistent_tunnel: false, certificate_revoked: true,
      }
      expect(gapFields(buildRows(spec, ctx, parent, clone))).toEqual(
        expect.arrayContaining([
          'client_type', 'user_id', 'persistent_tunnel', 'certificate_revoked',
        ])
      )
    })

    it('handles OpenVPN clients with no bypass data gracefully (omitted maps)', () => {
      const parent = { id: 1, client_name: 'a', certificate_serial: 'S', assigned_ip: '10.10.0.4', push_routes: [], iroutes: [] }
      const clone = { ...parent, id: 31, assigned_ip: '10.20.0.4' }
      const rows = buildRows(spec, ctx, parent, clone)
      expect(rowFor(rows, 'Bypass Networks').gap).toBe(false)
      expect(rowFor(rows, 'Excluded Networks').gap).toBe(false)
      expect(gapFields(rows)).toEqual([])
    })
  })

  // -------------------------------------------------------------------------
  // The governing invariant, stated once per protocol.
  // -------------------------------------------------------------------------
  describe('the governing invariant: an info row can never be a gap', () => {
    it('holds for every protocol and every fixture in this file', () => {
      const fixtures = [
        ['wireguard', { id: 1, peer_name: 'a', public_key: 'K', endpoint: 'x:1', client_allowed_ips: '10.0.0.0/8' },
          { id: 2, peer_name: 'a', public_key: 'K', endpoint: 'y:2', client_allowed_ips: '10.1.0.0/8' }],
        ['openvpn', { id: 1, client_name: 'a', assigned_ip: '10.0.0.2', assigned_ip_ipv6: 'fd47::2' },
          { id: 2, client_name: 'a', assigned_ip: '10.1.0.9', assigned_ip_ipv6: 'fd57::9' }],
        ['ipsec', { id: 1, connection_name: 'a', remote_id: 'a@x', virtual_ip: '10.0.0.2', remote_address: '1.1.1.1' },
          { id: 2, connection_name: 'a', remote_id: 'a@x', virtual_ip: '10.1.0.9', remote_address: '2.2.2.2' }],
      ]
      for (const [protocol, p, c] of fixtures) {
        const rows = buildRows(getProtocolSpec(protocol), ctx, p, c)
        expect(infoFields(rows).length, `${protocol} emits no info rows`).toBeGreaterThan(0)
        for (const r of rows) {
          if (r.info) expect(r.gap, `${protocol}.${r.field} is info AND gap`).toBe(false)
        }
      }
    })
  })
})

// @vitest-environment jsdom
import { describe, it, expect, beforeEach } from 'vitest'
import { useTwinLinks, groupTwinsAdjacent } from './useTwinLinks'

// useTwinLinks exposes a module-level `twins` ref plus a pure twinFor()
// resolver. We seed twins.value directly (no network) and assert twinFor's
// role resolution. groupTwinsAdjacent is a free pure function.

const wgIface = (id) => `wireguard-${id}`

describe('twinFor', () => {
  let twinFor, twins
  beforeEach(() => {
    const api = useTwinLinks()
    twinFor = api.twinFor
    twins = api.twins
    twins.value = []
  })

  it('returns null when there are no twins for the interface', () => {
    expect(twinFor('wireguard', 5)).toBeNull()
  })

  it('returns null for missing protocol or id', () => {
    twins.value = [
      { protocol: 'wireguard', source_interface_id: 1, clone_interface_id: 2 },
    ]
    expect(twinFor('', 1)).toBeNull()
    expect(twinFor('wireguard', 0)).toBeNull()
    expect(twinFor('wireguard', undefined)).toBeNull()
  })

  it('resolves the clone side with exactly one source counterpart', () => {
    twins.value = [
      {
        twin_id: 99,
        protocol: 'wireguard',
        source_interface_id: 1,
        source_interface_name: 'src',
        clone_interface_id: 2,
        clone_interface_name: 'clone',
        autosync: 1,
        last_sync_status: 'ok',
      },
    ]
    const link = twinFor('wireguard', 2)
    expect(link.role).toBe('clone')
    expect(link.selfName).toBe('clone')
    expect(link.counterparts).toHaveLength(1)
    expect(link.counterparts[0]).toMatchObject({
      interfaceId: 1,
      interfaceName: 'src',
      autosync: true,
      twinId: 99,
      lastSyncStatus: 'ok',
    })
  })

  it('resolves the source side with every clone as a counterpart (1:N)', () => {
    twins.value = [
      {
        twin_id: 10,
        protocol: 'wireguard',
        source_interface_id: 1,
        source_interface_name: 'src',
        clone_interface_id: 2,
        clone_interface_name: 'cloneA',
        autosync: 0,
      },
      {
        twin_id: 11,
        protocol: 'wireguard',
        source_interface_id: 1,
        source_interface_name: 'src',
        clone_interface_id: 3,
        clone_interface_name: 'cloneB',
        autosync: 1,
      },
    ]
    const link = twinFor('wireguard', 1)
    expect(link.role).toBe('source')
    expect(link.counterparts.map((c) => c.interfaceId).sort()).toEqual([2, 3])
    expect(link.counterparts.find((c) => c.interfaceId === 2).autosync).toBe(false)
    expect(link.counterparts.find((c) => c.interfaceId === 3).autosync).toBe(true)
    expect(link.counterparts[0].lastSyncStatus).toBe('')
  })

  it('matches on protocol, not just id', () => {
    twins.value = [
      { protocol: 'openvpn', source_interface_id: 1, clone_interface_id: 2 },
    ]
    expect(twinFor('wireguard', 1)).toBeNull()
    expect(twinFor('openvpn', 1).role).toBe('source')
  })

  it('coerces a string interface id to a number', () => {
    twins.value = [
      { protocol: 'wireguard', source_interface_id: 1, clone_interface_id: 2 },
    ]
    expect(twinFor('wireguard', '1').role).toBe('source')
  })
})

describe('groupTwinsAdjacent', () => {
  // A twinFor stub keyed off the seeded relationship for deterministic tests.
  const makeTwinFor = (sourceId, cloneIds) => (protocol, id) => {
    const nid = Number(id)
    if (nid === sourceId) {
      return {
        role: 'source',
        protocol,
        counterparts: cloneIds.map((cid) => ({ interfaceId: cid })),
      }
    }
    if (cloneIds.includes(nid)) {
      return { role: 'clone', protocol, counterparts: [{ interfaceId: sourceId }] }
    }
    return null
  }
  const protocolOf = () => 'wireguard'

  it('returns the list unchanged when there are fewer than two entries', () => {
    const one = [{ id: 1 }]
    expect(groupTwinsAdjacent(one, () => null, protocolOf)).toBe(one)
  })

  it('returns the list unchanged when no twin pairs are present', () => {
    const list = [{ id: 1 }, { id: 2 }]
    expect(groupTwinsAdjacent(list, () => null, protocolOf)).toBe(list)
  })

  it('moves a clone directly below its source', () => {
    const list = [{ id: 1 }, { id: 9 }, { id: 2 }]
    const result = groupTwinsAdjacent(list, makeTwinFor(1, [2]), protocolOf)
    expect(result.map((i) => i.id)).toEqual([1, 2, 9])
  })

  it('places every clone of a 1:N source after it', () => {
    const list = [{ id: 1 }, { id: 3 }, { id: 7 }, { id: 2 }]
    const result = groupTwinsAdjacent(list, makeTwinFor(1, [2, 3]), protocolOf)
    expect(result.map((i) => i.id)).toEqual([1, 2, 3, 7])
  })

  it('keeps a clone in place when its source is absent from the list', () => {
    // source id 1 not present; clone 2 must not be dropped
    const list = [{ id: 2 }, { id: 9 }]
    const result = groupTwinsAdjacent(list, makeTwinFor(1, [2]), protocolOf)
    expect(result.map((i) => i.id).sort()).toEqual([2, 9])
    expect(result).toHaveLength(2)
  })

  it('handles a non-array input by treating it as empty', () => {
    expect(groupTwinsAdjacent(null, () => null, protocolOf)).toEqual([])
  })

  it('does not drop or mislink rows when ids collide across protocols (unified list)', () => {
    // WireGuard/OpenVPN/IPSec use independent id sequences, so the same numeric
    // id exists in several protocols. Only the WireGuard pair (1 -> 2) is a twin;
    // the IPSec rows sharing ids 1 and 2 are standalone and must survive.
    const list = [
      { id: 1, protocol: 'wireguard' },
      { id: 1, protocol: 'ipsec' },
      { id: 2, protocol: 'wireguard' }, // WG clone of WG 1
      { id: 2, protocol: 'ipsec' },
    ]
    const protoOf = (i) => i.protocol
    const twinFor = (protocol, id) => {
      if (protocol !== 'wireguard') return null
      const nid = Number(id)
      if (nid === 1) return { role: 'source', protocol, counterparts: [{ interfaceId: 2 }] }
      if (nid === 2) return { role: 'clone', protocol, counterparts: [{ interfaceId: 1 }] }
      return null
    }
    const result = groupTwinsAdjacent(list, twinFor, protoOf)
    // Nothing vanishes: all four (protocol,id) pairs survive (regression: the
    // id-only keying dropped the colliding IPSec rows entirely).
    expect(result).toHaveLength(4)
    expect(result.map((i) => `${i.protocol}-${i.id}`).sort()).toEqual([
      'ipsec-1',
      'ipsec-2',
      'wireguard-1',
      'wireguard-2',
    ])
    // The WG clone sits directly below its WG source, not under the IPSec id 1.
    const srcIdx = result.findIndex((i) => i.protocol === 'wireguard' && i.id === 1)
    expect(result[srcIdx + 1]).toMatchObject({ protocol: 'wireguard', id: 2 })
  })
})

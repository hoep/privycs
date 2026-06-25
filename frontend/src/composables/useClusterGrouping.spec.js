import { describe, it, expect, beforeEach } from 'vitest'
import { ref } from 'vue'
import { shortAgentName, useClusterGrouping } from './useClusterGrouping'

describe('shortAgentName', () => {
  it('strips the well-known agent id prefix', () => {
    expect(shortAgentName('agent-privycs-alpha')).toBe('alpha')
  })

  it('leaves an id without the prefix untouched', () => {
    expect(shortAgentName('some-host')).toBe('some-host')
  })

  it('returns an empty string for falsy input', () => {
    expect(shortAgentName('')).toBe('')
    expect(shortAgentName(null)).toBe('')
    expect(shortAgentName(undefined)).toBe('')
  })

  it('coerces non-string ids', () => {
    expect(shortAgentName(123)).toBe('123')
  })
})

describe('useClusterGrouping', () => {
  // protocolOf reads iface.protocol; twinFor stub keyed off a source->clones map.
  const protocolOf = (iface) => iface.protocol
  const makeTwinFor = (relations) => (protocol, id) => {
    const nid = Number(id)
    for (const r of relations) {
      if (r.protocol === protocol && r.sourceId === nid) {
        return {
          role: 'source',
          protocol,
          counterparts: r.cloneIds.map((cid) => ({ interfaceId: cid })),
        }
      }
      if (r.protocol === protocol && r.cloneIds.includes(nid)) {
        return {
          role: 'clone',
          protocol,
          counterparts: [{ interfaceId: r.sourceId, interfaceName: 'src-name' }],
        }
      }
    }
    return null
  }

  beforeEach(() => {
    localStorage.clear()
  })

  it('returns an empty array for an empty interface list', () => {
    const { clusters } = useClusterGrouping(ref([]), () => null, protocolOf)
    expect(clusters.value).toEqual([])
  })

  it('emits standalone interfaces as single-item clusters with empty twins', () => {
    const list = ref([
      { id: 1, protocol: 'wireguard' },
      { id: 2, protocol: 'wireguard' },
    ])
    const { clusters } = useClusterGrouping(list, () => null, protocolOf)
    expect(clusters.value).toHaveLength(2)
    expect(clusters.value[0]).toMatchObject({
      master: { id: 1 },
      twins: [],
      key: 'wireguard-1',
      isTwinOnly: false,
    })
  })

  it('nests a clone under its source master', () => {
    const list = ref([
      { id: 1, protocol: 'wireguard' },
      { id: 2, protocol: 'wireguard' },
    ])
    const twinFor = makeTwinFor([{ protocol: 'wireguard', sourceId: 1, cloneIds: [2] }])
    const { clusters } = useClusterGrouping(list, twinFor, protocolOf)
    expect(clusters.value).toHaveLength(1)
    expect(clusters.value[0].master.id).toBe(1)
    expect(clusters.value[0].twins.map((t) => t.id)).toEqual([2])
    expect(clusters.value[0].isTwinOnly).toBe(false)
  })

  it('renders a clone whose source is absent as a twin-only entry', () => {
    const list = ref([{ id: 2, protocol: 'wireguard' }])
    const twinFor = makeTwinFor([{ protocol: 'wireguard', sourceId: 1, cloneIds: [2] }])
    const { clusters } = useClusterGrouping(list, twinFor, protocolOf)
    expect(clusters.value).toHaveLength(1)
    expect(clusters.value[0]).toMatchObject({
      isTwinOnly: true,
      twinOfName: 'src-name',
    })
    expect(clusters.value[0].master.id).toBe(2)
  })

  it('disables clustering (one cluster per interface) when disabledRef is true', () => {
    const list = ref([
      { id: 1, protocol: 'wireguard' },
      { id: 2, protocol: 'wireguard' },
    ])
    const twinFor = makeTwinFor([{ protocol: 'wireguard', sourceId: 1, cloneIds: [2] }])
    const { clusters } = useClusterGrouping(list, twinFor, protocolOf, ref(true))
    expect(clusters.value).toHaveLength(2)
    expect(clusters.value.every((c) => c.twins.length === 0)).toBe(true)
    expect(clusters.value.map((c) => c.master.id)).toEqual([1, 2])
  })

  it('persists collapse state through toggleCollapsed / isCollapsed', () => {
    const list = ref([{ id: 1, protocol: 'wireguard' }])
    const { isCollapsed, toggleCollapsed } = useClusterGrouping(list, () => null, protocolOf)
    expect(isCollapsed('wireguard-1')).toBe(false)
    toggleCollapsed('wireguard-1')
    expect(isCollapsed('wireguard-1')).toBe(true)
    expect(localStorage.getItem('privycs.twinCluster.collapsed.wireguard-1')).toBe('true')
    toggleCollapsed('wireguard-1')
    expect(isCollapsed('wireguard-1')).toBe(false)
    expect(localStorage.getItem('privycs.twinCluster.collapsed.wireguard-1')).toBeNull()
  })

  it('reads an already-persisted collapsed flag from localStorage', () => {
    localStorage.setItem('privycs.twinCluster.collapsed.wireguard-7', 'true')
    const list = ref([{ id: 7, protocol: 'wireguard' }])
    const { isCollapsed } = useClusterGrouping(list, () => null, protocolOf)
    expect(isCollapsed('wireguard-7')).toBe(true)
  })
})

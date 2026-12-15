// @vitest-environment jsdom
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
    const { clusters } = useClusterGrouping(list, twinFor, protocolOf, { disabledRef: ref(true) })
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

  // --- Site-to-site grouping (groupSiteToSite option) ---------------------
  it('folds a same-name interface on two agents into one site-to-site cluster', () => {
    const list = ref([
      { id: 1, protocol: 'wireguard', interface_name: 'wg_DC1_DC2', agent_id: 'agent-a' },
      { id: 2, protocol: 'wireguard', interface_name: 'wg_DC1_DC2', agent_id: 'agent-b' },
      { id: 3, protocol: 'wireguard', interface_name: 'wgOther', agent_id: 'agent-a' },
    ])
    const { clusters } = useClusterGrouping(list, () => null, protocolOf, { groupSiteToSite: true })
    expect(clusters.value).toHaveLength(2)
    const s2s = clusters.value.find((c) => c.isSiteToSite)
    expect(s2s).toBeTruthy()
    // master + one folded peer endpoint, agent order deterministic (a before b)
    expect(s2s.master.agent_id).toBe('agent-a')
    expect(s2s.twins.map((t) => t.agent_id)).toEqual(['agent-b'])
  })

  it('folds the two ends of a link by the link, although their names differ', () => {
    const list = ref([
      { id: 1, protocol: 'wireguard', interface_name: 'wg_HQ_to_Branch', agent_id: 'agent-a' },
      { id: 2, protocol: 'wireguard', interface_name: 'wg_Branch_to_HQ', agent_id: 'agent-b' },
      { id: 3, protocol: 'wireguard', interface_name: 'wgOther', agent_id: 'agent-b' },
    ])
    const links = new Map([[1, 'link-1'], [2, 'link-1']])
    const { clusters } = useClusterGrouping(list, () => null, protocolOf, {
      groupSiteToSite: true,
      s2sLinkOf: (i) => links.get(i.id) ?? null,
    })
    expect(clusters.value).toHaveLength(2)
    const s2s = clusters.value.find((c) => c.isSiteToSite)
    expect(s2s.master.interface_name).toBe('wg_HQ_to_Branch')
    expect(s2s.twins.map((t) => t.interface_name)).toEqual(['wg_Branch_to_HQ'])
  })

  it('does not fold different names without a common link', () => {
    const list = ref([
      { id: 1, protocol: 'wireguard', interface_name: 'wg_HQ_to_Branch', agent_id: 'agent-a' },
      { id: 2, protocol: 'wireguard', interface_name: 'wg_Branch_to_HQ', agent_id: 'agent-b' },
    ])
    const { clusters } = useClusterGrouping(list, () => null, protocolOf, {
      groupSiteToSite: true,
      s2sLinkOf: () => null,
    })
    expect(clusters.value.some((c) => c.isSiteToSite)).toBe(false)
  })

  it('does NOT fold a same-name interface that lives on only one agent', () => {
    const list = ref([
      { id: 1, protocol: 'wireguard', interface_name: 'wg0', agent_id: 'agent-a' },
      { id: 2, protocol: 'wireguard', interface_name: 'wg1', agent_id: 'agent-a' },
    ])
    const { clusters } = useClusterGrouping(list, () => null, protocolOf, { groupSiteToSite: true })
    expect(clusters.value).toHaveLength(2)
    expect(clusters.value.some((c) => c.isSiteToSite)).toBe(false)
  })

  it('leaves interfaces ungrouped when groupSiteToSite is not set', () => {
    const list = ref([
      { id: 1, protocol: 'wireguard', interface_name: 'wg_DC1_DC2', agent_id: 'agent-a' },
      { id: 2, protocol: 'wireguard', interface_name: 'wg_DC1_DC2', agent_id: 'agent-b' },
    ])
    const { clusters } = useClusterGrouping(list, () => null, protocolOf)
    expect(clusters.value).toHaveLength(2)
    expect(clusters.value.some((c) => c.isSiteToSite)).toBe(false)
  })
})

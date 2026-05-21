import { ref } from 'vue'
import { apiRequest } from '@/config/api'

// ============================================================================
// DIGITAL-TWIN LINK OVERLAY
// ============================================================================
//
// One shared fetch of GET /api/v1/interfaces/twins feeds the twin-pair
// connector pill in every interface list — the unified view AND the
// per-protocol (WireGuard/OpenVPN/IPSec) views, whose own interface
// DTOs carry no twin fields. twinFor(protocol, id) resolves an interface
// to its twin role and named counterpart(s); a 1:N source returns every
// clone, so the pill and its menu handle one-parent-many-clones.
//
// twins/loaded are module-level refs: the overlay is a singleton, so a
// view that mounts after another reuses the already-fetched links and
// every view re-renders reactively when refresh() lands.

const twins = ref([])
const loaded = ref(false)

export function useTwinLinks() {
  // refresh re-pulls the overlay. Safe to call after any twin mutation
  // (link / unlink / autosync toggle) so the pills reflect the change.
  const refresh = async () => {
    try {
      const res = await apiRequest('/api/v1/interfaces/twins')
      // filter(Boolean): a malformed row must never put an undefined
      // element into twins.value, or twinFor's find/filter would throw
      // mid-render across every interface list that consumes it.
      twins.value = (Array.isArray(res?.twins) ? res.twins : []).filter(Boolean)
    } catch {
      twins.value = []
    } finally {
      loaded.value = true
    }
  }

  // twinFor resolves one interface to a twin-link descriptor, or null
  // when it is not part of any twin.
  //   role 'clone'  -> exactly one counterpart (its source)
  //   role 'source' -> one or more counterparts (each clone)
  // selfName/counterpart names come straight from the backend overlay
  // so the pill never needs the interface object itself.
  const twinFor = (protocol, interfaceId) => {
    const id = Number(interfaceId)
    if (!protocol || !id) return null

    // Clone side: this interface IS the managed clone of one source.
    const asClone = twins.value.find(
      (t) => t.protocol === protocol && t.clone_interface_id === id
    )
    if (asClone) {
      return {
        role: 'clone',
        protocol,
        selfId: id,
        selfName: asClone.clone_interface_name,
        counterparts: [
          {
            interfaceId: asClone.source_interface_id,
            interfaceName: asClone.source_interface_name,
            autosync: !!asClone.autosync,
            twinId: asClone.twin_id,
            lastSyncStatus: asClone.last_sync_status || '',
          },
        ],
      }
    }

    // Source side: this interface is the source of zero..N clones.
    const asSource = twins.value.filter(
      (t) => t.protocol === protocol && t.source_interface_id === id
    )
    if (asSource.length > 0) {
      return {
        role: 'source',
        protocol,
        selfId: id,
        selfName: asSource[0].source_interface_name,
        counterparts: asSource.map((t) => ({
          interfaceId: t.clone_interface_id,
          interfaceName: t.clone_interface_name,
          autosync: !!t.autosync,
          twinId: t.twin_id,
          lastSyncStatus: t.last_sync_status || '',
        })),
      }
    }

    return null
  }

  return { twins, loaded, refresh, twinFor }
}

// groupTwinsAdjacent reorders an interface list so every managed clone
// sits in the row directly below its source. Non-twin interfaces keep
// their incoming order; a 1:N source is followed by all of its clones.
// A clone whose source is absent from the list (filtered / paginated
// out) is kept in place rather than dropped. protocolOf extracts an
// interface's protocol — the unified list mixes protocols, so it reads
// iface.protocol; the per-protocol views pass a constant.
export function groupTwinsAdjacent(interfaces, twinFor, protocolOf) {
  const list = Array.isArray(interfaces) ? interfaces : []
  if (list.length < 2) return list

  const byId = new Map(list.map((i) => [Number(i.id), i]))
  // clone id -> source id, only for clones whose source is in the list.
  const cloneSourcePresent = new Set()
  for (const iface of list) {
    const link = twinFor(protocolOf(iface), iface.id)
    if (link && link.role === 'clone') {
      const srcId = Number(link.counterparts[0]?.interfaceId)
      if (byId.has(srcId)) cloneSourcePresent.add(Number(iface.id))
    }
  }
  if (cloneSourcePresent.size === 0) return list // no twin pairs to regroup

  const result = []
  const emitted = new Set()
  for (const iface of list) {
    const id = Number(iface.id)
    if (emitted.has(id) || cloneSourcePresent.has(id)) continue
    result.push(iface)
    emitted.add(id)
    const link = twinFor(protocolOf(iface), iface.id)
    if (link && link.role === 'source') {
      for (const cp of link.counterparts) {
        const clone = byId.get(Number(cp.interfaceId))
        if (clone && !emitted.has(Number(clone.id))) {
          result.push(clone)
          emitted.add(Number(clone.id))
        }
      }
    }
  }
  // Safety net: append anything not yet emitted so nothing vanishes.
  for (const iface of list) {
    if (!emitted.has(Number(iface.id))) {
      result.push(iface)
      emitted.add(Number(iface.id))
    }
  }
  return result
}

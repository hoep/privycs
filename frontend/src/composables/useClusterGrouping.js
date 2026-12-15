// useClusterGrouping — groups a flat interface list into twin clusters for
// the nested master+twin display pattern.
//
// Each cluster has the shape:
//   { master: <interface>, twins: <interface[]>, key: <string>, isTwinOnly: false }
//
// "Standalone" interfaces (no twin relationship) are returned as single-item
// clusters with an empty twins array so the outer v-for stays uniform.
//
// "Twin-only" entries (interface whose master is on a different agent and
// therefore absent from the current list) are returned as:
//   { master: <interface>, twins: [], key: <string>, isTwinOnly: true,
//     twinOfName: <string>, twinOfAgent: <string> }
//
// Parameters
//   interfaces   — flat array of interface objects (already sorted/filtered)
//   twinForFn    — the twinFor(protocol, id) function from useTwinLinks()
//   protocolOf   — fn(iface) => protocol string  (unified view: iface.protocol,
//                  per-protocol views: () => 'openvpn' / () => 'ipsec' / etc.)
//
// Collapse state is persisted per cluster in localStorage under
//   privycs.twinCluster.collapsed.<masterKey>
// where masterKey is `<protocol>-<masterId>`.

import { ref, computed, watch } from 'vue'

// Strip the well-known agent-id prefix so labels stay compact.
// Full id is preserved in the tooltip via title attribute in the template.
export function shortAgentName(agentId) {
  if (!agentId) return ''
  return String(agentId).replace(/^agent-privycs-/, '')
}

// Read/write a per-cluster collapsed flag from localStorage.
const LS_PREFIX = 'privycs.twinCluster.collapsed.'

function isCollapsedInLS(key) {
  try {
    return localStorage.getItem(LS_PREFIX + key) === 'true'
  } catch {
    return false
  }
}

function setCollapsedInLS(key, value) {
  try {
    if (value) {
      localStorage.setItem(LS_PREFIX + key, 'true')
    } else {
      localStorage.removeItem(LS_PREFIX + key)
    }
  } catch {
    // ignore storage errors (private mode, quota, etc.)
  }
}

// collapsed is a reactive map from cluster-key -> bool.  We keep it at
// module level so it survives reactive re-computation without resetting.
const collapsedMap = ref({})

export function useClusterGrouping(interfacesRef, twinForFn, protocolOf, options = {}) {
  // Backward compatible: the 4th arg used to be `disabledRef`; it is now an
  // options object { disabledRef, groupSiteToSite }. No caller passed the old
  // ref form, so a plain-object options is safe.
  // s2sLinkOf(iface) returns the id of the site-to-site link an interface is an
  // end of (or null). Ends of a link have different names (interface names are
  // unique), so they are paired by the link; links that still name both ends
  // alike are paired by that name.
  const { disabledRef, groupSiteToSite, s2sLinkOf } = options

  // Build the cluster array reactively from the interface list.
  const clusters = computed(() => {
    const list = Array.isArray(interfacesRef.value)
      ? interfacesRef.value
      : interfacesRef

    if (!list || list.length === 0) return []

    // When clustering is disabled (e.g. the user sorts by a column like
    // interface_name where strict row order matters), emit every interface as
    // its OWN standalone cluster so the input order is preserved EXACTLY --
    // twin clones are not pulled out of their sorted position into a parent.
    if (disabledRef && disabledRef.value) {
      return list.map((iface) => ({
        master: iface,
        twins: [],
        key: `${protocolOf(iface)}-${iface.id}`,
        isTwinOnly: false,
        twinOfName: null,
        twinOfAgent: null
      }))
    }

    const byKey = new Map()
    list.forEach((iface) => {
      byKey.set(`${protocolOf(iface)}-${iface.id}`, iface)
    })

    const result = []
    const emitted = new Set()

    for (const iface of list) {
      const ifaceKey = `${protocolOf(iface)}-${iface.id}`
      if (emitted.has(ifaceKey)) continue

      const link = twinForFn(protocolOf(iface), iface.id)

      // --- CASE 1: This interface is a CLONE whose source is IN this list.
      // It will be rendered below its master — skip here, handled when
      // we reach the master.
      if (link && link.role === 'clone') {
        const srcKey = `${link.protocol}-${link.counterparts[0]?.interfaceId}`
        if (byKey.has(srcKey)) {
          // Will be picked up by the master iteration below
          continue
        }
        // Source is absent from this list (different agent / filtered out):
        // render as a standalone twin-only entry
        emitted.add(ifaceKey)
        const masterKey = `orphan-${ifaceKey}`
        result.push({
          master: iface,
          twins: [],
          key: masterKey,
          isTwinOnly: true,
          twinOfName: link.counterparts[0]?.interfaceName || `interface #${link.counterparts[0]?.interfaceId}`,
          twinOfAgent: null // not available from twinFor data, shown blank
        })
        continue
      }

      // --- CASE 2: Source interface (has clones) OR standalone.
      emitted.add(ifaceKey)
      const masterKey = `${protocolOf(iface)}-${iface.id}`

      const twins = []
      if (link && link.role === 'source') {
        for (const cp of link.counterparts) {
          const cloneKey = `${link.protocol}-${cp.interfaceId}`
          const clone = byKey.get(cloneKey)
          if (clone && !emitted.has(cloneKey)) {
            twins.push(clone)
            emitted.add(cloneKey)
          }
        }
      }

      result.push({
        master: iface,
        twins,
        key: masterKey,
        isTwinOnly: false,
        twinOfName: null,
        twinOfAgent: null
      })
    }

    // Safety: emit anything not yet placed (e.g., clones whose source came
    // after them in a weird ordering).
    for (const iface of list) {
      const k = `${protocolOf(iface)}-${iface.id}`
      if (!emitted.has(k)) {
        result.push({ master: iface, twins: [], key: `stray-${k}`, isTwinOnly: false, twinOfName: null, twinOfAgent: null })
      }
    }

    // --- Site-to-site grouping ------------------------------------------------
    // Interfaces with the SAME name on DIFFERENT agents are the two (or more)
    // endpoints of ONE site-to-site tunnel (e.g. wg_DC1_DC2_ARM on both peers).
    // Unlike digital twins (which have distinct names + an interface_twins
    // link), s2s endpoints share a name and have no twin link, so they were
    // rendered as duplicate rows. Fold each such name into a single cluster --
    // first endpoint = master, the rest = peers rendered like twin rows -- and
    // flag it isSiteToSite so the row can label it "site2site" instead of "twin".
    if (!groupSiteToSite) return result

    const foldable = (c) =>
      !c.isTwinOnly && c.twins.length === 0 &&
      !twinForFn(protocolOf(c.master), c.master.id) &&
      !!c.master.interface_name

    const pairKey = (iface) => {
      const link = typeof s2sLinkOf === 'function' ? s2sLinkOf(iface) : null
      return link ? `link:${link}` : `name:${iface.interface_name}`
    }
    const byName = new Map()
    for (const c of result) {
      if (!foldable(c)) continue
      const name = pairKey(c.master)
      if (!byName.has(name)) byName.set(name, [])
      byName.get(name).push(c)
    }
    // Only names present on >= 2 distinct agents are genuine s2s pairs.
    const s2sNames = new Set()
    for (const [name, group] of byName) {
      if (new Set(group.map((c) => c.master.agent_id)).size >= 2) s2sNames.add(name)
    }
    if (s2sNames.size === 0) return result

    const out = []
    const done = new Set()
    for (const c of result) {
      const name = pairKey(c.master)
      if (!(foldable(c) && s2sNames.has(name))) {
        out.push(c)
        continue
      }
      if (done.has(name)) continue // a later endpoint of an already-folded pair
      done.add(name)
      // deterministic order so the master endpoint is stable across renders
      const group = byName
        .get(name)
        .slice()
        .sort((a, b) => String(a.master.agent_id).localeCompare(String(b.master.agent_id)))
      out.push({
        master: group[0].master,
        twins: group.slice(1).map((x) => x.master),
        key: `s2s-${protocolOf(group[0].master)}-${name}`,
        isTwinOnly: false,
        isSiteToSite: true,
        twinOfName: null,
        twinOfAgent: null
      })
    }
    return out
  })

  // Initialise collapse state from localStorage for any cluster that has
  // twins.  Done lazily on first render via isCollapsed / toggleCollapsed.
  function isCollapsed(clusterKey) {
    if (!(clusterKey in collapsedMap.value)) {
      // Default: expanded (false).  Check LS for persisted state.
      collapsedMap.value[clusterKey] = isCollapsedInLS(clusterKey)
    }
    return collapsedMap.value[clusterKey]
  }

  function toggleCollapsed(clusterKey) {
    const next = !isCollapsed(clusterKey)
    collapsedMap.value[clusterKey] = next
    setCollapsedInLS(clusterKey, next)
  }

  return { clusters, isCollapsed, toggleCollapsed }
}

import { ref } from 'vue'
import { apiRequest } from '@/config/api'

// The two ends of a site-to-site link have different interface names (names
// are unique across all sites), so interface lists pair them by the link's
// stored interface ids. s2sLinkOf(iface) returns the link id of a WireGuard
// interface that is an end of a link, otherwise null.
export function useS2SLinkPairs() {
  const linkByInterfaceId = ref(new Map())

  const loadS2SLinks = async () => {
    try {
      const data = await apiRequest('/api/v1/site-to-site/links')
      const map = new Map()
      for (const link of data?.links || []) {
        for (const id of [link.site_a_interface_id, link.site_b_interface_id]) {
          if (id != null) map.set(Number(id), link.id)
        }
      }
      linkByInterfaceId.value = map
    } catch {
      // Without the links, ends are paired by an equal name (older links).
    }
  }

  const s2sLinkOf = (iface) => {
    if (!iface || (iface.protocol && iface.protocol !== 'wireguard')) return null
    return linkByInterfaceId.value.get(Number(iface.id)) ?? null
  }

  return { s2sLinkOf, loadS2SLinks }
}

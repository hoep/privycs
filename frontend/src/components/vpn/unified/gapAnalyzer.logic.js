/**
 * Gap-Analyzer pure logic — protocol-aware.
 *
 * This module holds the side-effect-free core of the Digital Twin / Gap
 * Analyzer so it can be unit-tested without mounting the Vue component.
 * It covers the three things that differ per VPN protocol:
 *
 *   1. PROTOCOLS table — per-protocol metadata: how to normalize a raw
 *      entity (peer / connection / client) into a common shape, which key
 *      pairs a parent entity with its clone, and which field rows the
 *      comparison emits.
 *   2. matchEntities() — pairs parent<->clone entity lists using the
 *      protocol's identity key (WG public_key, OpenVPN certificate_serial,
 *      IPSec remote_id), with a peer-name fallback identical to the
 *      backend twin autosync (matchTwinEntity).
 *   3. buildRows() — produces the row/gap objects the template renders,
 *      using the protocol's field definitions.
 *
 * The WireGuard path is intentionally byte-for-byte equivalent to the
 * original component logic so existing behaviour is preserved.
 */

// ---------------------------------------------------------------------------
// IP / subnet helpers (pure) — copied verbatim from the original component.
// ---------------------------------------------------------------------------
export const asList = (v) => {
  if (v === null || v === undefined || v === '') return []
  if (Array.isArray(v)) return v.map((x) => String(x).trim()).filter(Boolean)
  return String(v)
    .split(',')
    .map((x) => x.trim())
    .filter(Boolean)
}
export const stripMask = (ip) => String(ip || '').split('/')[0].trim()
export const firstV4 = (v) => {
  for (const t of asList(v)) {
    const h = stripMask(t)
    if (h.includes('.') && !h.includes(':')) return h
  }
  return ''
}
export const firstV6 = (v) => {
  for (const t of asList(v)) {
    const h = stripMask(t)
    if (h.includes(':')) return h
  }
  return ''
}
export const v4Octet = (ip) => (ip ? ip.split('.')[3] || '' : '')
export const v4Prefix = (ip) => {
  const p = String(ip || '').split('.')
  return p.length === 4 ? `${p[0]}.${p[1]}.${p[2]}.` : ''
}
export const v6Prefix = (ip) => {
  const i = String(ip || '').indexOf('::')
  if (i >= 0) return ip.slice(0, i + 2)
  const j = String(ip || '').lastIndexOf(':')
  return j >= 0 ? ip.slice(0, j + 1) : ''
}
export const v6Suffix = (ip) => {
  const i = String(ip || '').indexOf('::')
  return i >= 0 ? ip.slice(i + 2) : ip || ''
}
export const ifaceV4 = (addr) => firstV4(addr)
export const ifaceV6 = (addr) => firstV6(addr)
export const isHostCidr = (cidr) => /\/(32|128)\s*$/.test(String(cidr).trim())
export const setEqual = (a, b) => {
  const sa = [...new Set(asList(a).map((s) => s.toLowerCase()))].sort()
  const sb = [...new Set(asList(b).map((s) => s.toLowerCase()))].sort()
  return sa.length === sb.length && sa.every((x, i) => x === sb[i])
}
export const fmt = (v) => {
  const l = asList(v)
  return l.length ? l.join('\n') : '—'
}

/**
 * netStrings normalises a bypass/excluded-networks API response into a flat
 * list of CIDR strings. Tolerant of the many shapes the various endpoints
 * return (raw array, {data}, {networks}, {bypass_networks}, …) and of entry
 * objects ({network} / {cidr} / {destination} / {network_cidr}).
 */
export const netStrings = (resp) => {
  const arr = Array.isArray(resp)
    ? resp
    : resp?.data || resp?.networks || resp?.bypass_networks || resp?.excluded_networks || []
  return (Array.isArray(arr) ? arr : [])
    .map((x) =>
      typeof x === 'string'
        ? x
        : x?.network || x?.cidr || x?.destination || x?.network_cidr || ''
    )
    .map((s) => String(s).trim())
    .filter(Boolean)
}

/**
 * vipRow builds the VIP (virtual IP) comparison row. A twin is expected to
 * keep the HOST part of the address and shift only the subnet PREFIX, so a
 * differing prefix is "subnet-shifted (twin OK)" while a differing host
 * octet/suffix is a real gap.
 *
 * @param {object} ctx { parentIfaceAddr, cloneIfaceAddr } interface address
 *        lists used to verify the VIP lives inside its own interface subnet.
 */
export const vipRow = (ctx, peer, label, pVip, cVip, isV6) => {
  const prefix = isV6 ? v6Prefix : v4Prefix
  const host = isV6 ? v6Suffix : v4Octet
  const pIf = isV6 ? ifaceV6(ctx.parentIfaceAddr) : ifaceV4(ctx.parentIfaceAddr)
  const cIf = isV6 ? ifaceV6(ctx.cloneIfaceAddr) : ifaceV4(ctx.cloneIfaceAddr)
  if (!pVip && !cVip) return null
  let gap = false
  let note = ''
  if (!pVip || !cVip) {
    gap = true
    note = `VIP missing on ${!pVip ? 'parent' : 'clone'} side`
  } else if (host(pVip) !== host(cVip)) {
    gap = true
    note = `host ${isV6 ? 'suffix' : 'octet'} differs (parent ${host(pVip) || '?'} / clone ${host(cVip) || '?'})`
  } else {
    const pIn = pIf ? prefix(pVip) === prefix(pIf) : true
    const cIn = cIf ? prefix(cVip) === prefix(cIf) : true
    if (!pIn || !cIn) {
      gap = true
      note = `VIP outside its interface subnet (${[!pIn ? 'parent' : null, !cIn ? 'clone' : null]
        .filter(Boolean)
        .join(' & ')})`
    } else if (prefix(pVip) !== prefix(cVip)) {
      note = 'subnet-shifted (twin OK)'
    } else {
      note = 'match'
    }
  }
  return {
    peer,
    field: label,
    parent: pVip || '—',
    clone: cVip || '—',
    parentItems: pVip ? [pVip] : [],
    cloneItems: cVip ? [cVip] : [],
    gap,
    note,
  }
}

// ---------------------------------------------------------------------------
// Per-protocol metadata.
//
// Each protocol entry provides:
//   list:        endpoint kind used by the component dispatcher (see
//                fetchEntities in the component).
//   matchKey(e): the rename-stable identity used to pair parent<->clone.
//   nameOf(e):   the human label / steady-state name (fallback match key).
//   idOf(e):     the entity primary key (used for bypass/excluded lookups
//                and for sync action targets).
//   label(e):    display label for a row.
//   rows(...):   field rows for a matched pair (see buildRows).
// ---------------------------------------------------------------------------

// WireGuard / AmneziaWG ------------------------------------------------------
const wgRows = (ctx, pPeer, cPeer, bypassMap, excludedMap) => {
  const label =
    pPeer?.peer_name ||
    cPeer?.peer_name ||
    (pPeer?.public_key || cPeer?.public_key || '').slice(0, 16) ||
    '(unnamed)'
  const rows = []
  const r4 = vipRow(
    ctx,
    label,
    'VIP (IPv4)',
    firstV4(pPeer.wg_interface_ip || pPeer.allowed_ips),
    firstV4(cPeer.wg_interface_ip || cPeer.allowed_ips),
    false
  )
  if (r4) rows.push(r4)
  const r6 = vipRow(
    ctx,
    label,
    'VIP (IPv6)',
    firstV6(pPeer.allowed_ips || pPeer.wg_interface_ip),
    firstV6(cPeer.allowed_ips || cPeer.wg_interface_ip),
    true
  )
  if (r6) rows.push(r6)

  const pRouted = asList(pPeer.allowed_ips).filter((x) => !isHostCidr(x))
  const cRouted = asList(cPeer.allowed_ips).filter((x) => !isHostCidr(x))
  const rEq = setEqual(pRouted, cRouted)
  rows.push({
    peer: label,
    field: 'AllowedIPs (routed nets)',
    parent: fmt(pRouted),
    clone: fmt(cRouted),
    parentItems: pRouted,
    cloneItems: cRouted,
    gap: !rEq,
    note: rEq ? 'match' : 'routed nets differ',
  })

  const defs = [
    ['Bypass Networks', netStrings(bypassMap[pPeer.id]), netStrings(bypassMap[cPeer.id])],
    ['Excluded Networks', netStrings(excludedMap[pPeer.id]), netStrings(excludedMap[cPeer.id])],
    ['Networks behind peers', asList(pPeer.peer_networks), asList(cPeer.peer_networks)],
    ['Networks behind server', asList(pPeer.server_networks), asList(cPeer.server_networks)],
    ['client_allowed_ips', asList(pPeer.client_allowed_ips), asList(cPeer.client_allowed_ips)],
  ]
  for (const [field, p, c] of defs) {
    const eq = setEqual(p, c)
    rows.push({
      peer: label,
      field,
      parent: fmt(p),
      clone: fmt(c),
      parentItems: p,
      cloneItems: c,
      gap: !eq,
      note: eq ? 'match' : 'definition differs',
    })
  }
  return rows
}

// IPSec ----------------------------------------------------------------------
const ipsecRows = (ctx, pConn, cConn, bypassMap, excludedMap) => {
  const label =
    pConn?.connection_name ||
    cConn?.connection_name ||
    pConn?.remote_id ||
    cConn?.remote_id ||
    '(unnamed)'
  const rows = []

  // VIP — IPSec carries a single virtual_ip that may hold a v4 and/or v6
  // address; split it into the two VIP rows so the host-preservation /
  // subnet-shift logic applies uniformly with WG.
  const r4 = vipRow(ctx, label, 'VIP (IPv4)', firstV4(pConn.virtual_ip), firstV4(cConn.virtual_ip), false)
  if (r4) rows.push(r4)
  const r6 = vipRow(ctx, label, 'VIP (IPv6)', firstV6(pConn.virtual_ip), firstV6(cConn.virtual_ip), true)
  if (r6) rows.push(r6)

  // remote_id is the IKE identity (the match key); a difference here is a
  // real, intentional gap (twin clones re-home onto their own FQDN domain).
  const pRid = pConn.remote_id || ''
  const cRid = cConn.remote_id || ''
  rows.push({
    peer: label,
    field: 'remote_id (IKE identity)',
    parent: pRid || '—',
    clone: cRid || '—',
    parentItems: pRid ? [pRid] : [],
    cloneItems: cRid ? [cRid] : [],
    gap: pRid !== cRid,
    note: pRid === cRid ? 'match' : 'IKE identity differs (twin re-homes domain)',
  })

  const defs = [
    ['local_ts (server TS)', asList(pConn.local_ts), asList(cConn.local_ts)],
    ['remote_ts (client TS)', asList(pConn.remote_ts), asList(cConn.remote_ts)],
    ['Networks behind peers', asList(pConn.peer_networks), asList(cConn.peer_networks)],
    ['Networks behind server', asList(pConn.server_networks), asList(cConn.server_networks)],
    ['Bypass Networks', netStrings(bypassMap[pConn.id]), netStrings(bypassMap[cConn.id])],
    ['Excluded Networks', netStrings(excludedMap[pConn.id]), netStrings(excludedMap[cConn.id])],
  ]
  for (const [field, p, c] of defs) {
    const eq = setEqual(p, c)
    rows.push({
      peer: label,
      field,
      parent: fmt(p),
      clone: fmt(c),
      parentItems: p,
      cloneItems: c,
      gap: !eq,
      note: eq ? 'match' : 'definition differs',
    })
  }
  return rows
}

// OpenVPN --------------------------------------------------------------------
const openvpnRows = (ctx, pClient, cClient, bypassMap, excludedMap) => {
  const label =
    pClient?.client_name ||
    cClient?.client_name ||
    pClient?.certificate_serial ||
    cClient?.certificate_serial ||
    '(unnamed)'
  const rows = []

  const r4 = vipRow(ctx, label, 'VIP (IPv4)', firstV4(pClient.assigned_ip), firstV4(cClient.assigned_ip), false)
  if (r4) rows.push(r4)
  const r6 = vipRow(
    ctx,
    label,
    'VIP (IPv6)',
    firstV6(pClient.assigned_ip_ipv6),
    firstV6(cClient.assigned_ip_ipv6),
    true
  )
  if (r6) rows.push(r6)

  const defs = [
    ['Push Routes', asList(pClient.push_routes), asList(cClient.push_routes)],
    ['iroutes (client-side nets)', asList(pClient.iroutes), asList(cClient.iroutes)],
    // OpenVPN per-client bypass/excluded networks live in the same
    // peer_bypass_networks table as WG (client type auto-detected by the
    // overlay routing endpoint), so they are compared identically.
    ['Bypass Networks', netStrings(bypassMap[pClient.id]), netStrings(bypassMap[cClient.id])],
    ['Excluded Networks', netStrings(excludedMap[pClient.id]), netStrings(excludedMap[cClient.id])],
  ]
  for (const [field, p, c] of defs) {
    const eq = setEqual(p, c)
    rows.push({
      peer: label,
      field,
      parent: fmt(p),
      clone: fmt(c),
      parentItems: p,
      cloneItems: c,
      gap: !eq,
      note: eq ? 'match' : 'definition differs',
    })
  }
  return rows
}

export const PROTOCOLS = {
  wireguard: {
    entityKind: 'wireguard',
    matchKey: (e) => e?.public_key || '',
    nameOf: (e) => e?.peer_name || '',
    idOf: (e) => e?.id,
    label: (e) =>
      e?.peer_name || (e?.public_key || '').slice(0, 16) || `peer ${e?.id}`,
    rows: wgRows,
  },
  ipsec: {
    entityKind: 'ipsec',
    matchKey: (e) => e?.remote_id || '',
    nameOf: (e) => e?.connection_name || '',
    idOf: (e) => e?.id,
    label: (e) => e?.connection_name || e?.remote_id || `connection ${e?.id}`,
    rows: ipsecRows,
  },
  openvpn: {
    entityKind: 'openvpn',
    matchKey: (e) => e?.certificate_serial || '',
    nameOf: (e) => e?.client_name || '',
    idOf: (e) => e?.id,
    label: (e) =>
      e?.client_name || e?.certificate_serial || `client ${e?.id}`,
    rows: openvpnRows,
  },
}

/** AmneziaWG interfaces report protocol "wireguard"; obfuscation_enabled is a
 * display flag only. normalizeProtocol maps any awg alias onto wireguard. */
export const normalizeProtocol = (p) => {
  const v = String(p || '').toLowerCase()
  if (v === 'awg' || v === 'amneziawg' || v === 'amnezia-wg') return 'wireguard'
  return v || 'wireguard'
}

export const getProtocolSpec = (protocol) =>
  PROTOCOLS[normalizeProtocol(protocol)] || PROTOCOLS.wireguard

/**
 * matchEntities pairs parent entities with clone entities for a protocol.
 * Mirrors the backend twin autosync matchTwinEntity ordering:
 *   1. by steady-state name (nameOf), when present and equal;
 *   2. by rename-stable identity (matchKey), when present and equal.
 *
 * Returns { pairs, structural } where pairs is an array of [parent|null,
 * clone|null] tuples and structural counts the three categories.
 */
export const matchEntities = (spec, parentEnts, cloneEnts) => {
  const pairs = []
  const usedClone = new Set()
  for (const pe of parentEnts) {
    const name = spec.nameOf(pe)
    const key = spec.matchKey(pe)
    let idx = -1
    if (name) idx = cloneEnts.findIndex((c, i) => !usedClone.has(i) && spec.nameOf(c) === name)
    if (idx === -1 && key) {
      idx = cloneEnts.findIndex((c, i) => !usedClone.has(i) && spec.matchKey(c) === key)
    }
    const ce = idx !== -1 ? cloneEnts[idx] : null
    if (idx !== -1) usedClone.add(idx)
    pairs.push([pe, ce])
  }
  cloneEnts.forEach((ce, i) => {
    if (!usedClone.has(i)) pairs.push([null, ce])
  })

  const structural = {
    peerPairs: pairs.filter(([p, c]) => p && c).length,
    onlyParent: pairs.filter(([p, c]) => p && !c).length,
    onlyClone: pairs.filter(([p, c]) => !p && c).length,
  }
  return { pairs, structural }
}

/**
 * buildRows produces the comparison rows for one parent/clone entity pair.
 * For an only-one-side pair it emits a single "presence" gap row (identical
 * shape across protocols). For a matched pair it delegates to the protocol's
 * field comparison.
 *
 * @param {object} spec   protocol spec from PROTOCOLS
 * @param {object} ctx    { parentIfaceAddr, cloneIfaceAddr }
 */
export const buildRows = (spec, ctx, pEnt, cEnt, bypassMap = {}, excludedMap = {}) => {
  const label = spec.label(pEnt || cEnt)
  if (!pEnt || !cEnt) {
    return [
      {
        peer: label,
        field: 'peer presence',
        parent: pEnt ? 'present' : '—',
        clone: cEnt ? 'present' : '—',
        parentItems: pEnt ? ['present'] : [],
        cloneItems: cEnt ? ['present'] : [],
        gap: true,
        note: !pEnt ? 'only in clone' : 'only in parent',
      },
    ]
  }
  return spec.rows(ctx, pEnt, cEnt, bypassMap, excludedMap)
}

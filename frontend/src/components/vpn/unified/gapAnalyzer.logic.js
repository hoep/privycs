import { tr } from '@/i18n'
/**
 * Gap-Analyzer pure logic — protocol-aware.
 *
 * This module holds the side-effect-free core of the Digital Twin / Gap
 * Analyzer so it can be unit-tested without mounting the Vue component.
 * It covers the four things that differ per VPN protocol:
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
 *   4. UNREADABLE_SYNCED_FIELDS — the columns the reconciler DOES sync but
 *      the list endpoints do not project, so they cannot be compared here.
 *
 * ===========================================================================
 * THE ONE RULE THIS FILE EXISTS TO ENFORCE
 * ===========================================================================
 * A twin reconciler is a NO-OP in steady state. Therefore:
 *
 *   - A field the reconciler SYNCS and that differs  -> a real GAP. Show it,
 *     offer the sync; the sync will close it and the next compare is clean.
 *   - A field the reconciler deliberately EXCLUDES   -> NEVER a gap. Its clone
 *     value is SUPPOSED to differ (re-homed onto the clone's own subnet/pool,
 *     reclaimed from the clone's own agent, or derived at response time from
 *     the clone's own interface). Showing it as a defect promises a fix that
 *     can never arrive: every compare would report it again, forever. Such a
 *     field is emitted as an INFORMATIONAL row (info: true, gap: false) whose
 *     note says WHY it differs by design.
 *   - A field the reconciler SYNCS but the read API does not project -> it
 *     cannot be compared. It must NOT be emitted as a silent "match" row: an
 *     all-clear the data cannot support is exactly the lie this analyzer
 *     exists to prevent. Those live in UNREADABLE_SYNCED_FIELDS and are
 *     surfaced by the component as a caveat, not as rows.
 *
 * SOURCES OF TRUTH — the field tables below are transcriptions of these, and
 * nothing else. Re-read them before adding or removing any field:
 *   wireguard  internal/gateway/services/peer_sync_evaluator_service.go
 *                (PeerSyncShape + BuildPeerSyncPlan)
 *              internal/gateway/repository/wireguard_sqlimpl.go
 *                (SyncPeerRoutingRuleToClone)
 *   openvpn    internal/gateway/repository/openvpn_sqlimpl.go
 *                (SyncClientFieldsToClone, SyncBypassNetworksToClone,
 *                 SetClientRehomedFields, SyncRoutingRuleToClone)
 *   ipsec      internal/gateway/repository/ipsec_sqlimpl.go
 *                (SyncConnectionFieldsToClone, SyncBypassNetworksToClone,
 *                 SyncConnectionRoutingRuleToClone, SyncEAPUsersToClone)
 *
 * peer_routing_rules is per-entity state OUTSIDE the peer/client/connection
 * row and is reconciled for all three protocols, but it arrives from its own
 * endpoint (getPeerRouting) — the component diffs it (routingRows) and this
 * module never sees it.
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

// ---------------------------------------------------------------------------
// NULL / '' NORMALISATION.
//
// PostgreSQL keeps NULL and '' apart; the twin does not. LIVE PROOF (all seven
// WireGuard twin pairs, 2026-07-13): comparing wireguard_peers.country_code
// with IS DISTINCT FROM reports 88 diverging peer pairs — of which 0 survive
// COALESCE(x,''): every single one is a source NULL against a clone ''. Same
// class for peer_networks (37 -> 0) and server_networks (54 -> 12).
//
// Every scalar comparison in this file therefore goes through scalarText, and
// every set comparison through asList (which already maps null/'' onto []).
// ---------------------------------------------------------------------------
export const scalarText = (v) => {
  if (v === null || v === undefined) return ''
  if (typeof v === 'boolean') return v ? 'true' : 'false'
  return String(v).trim()
}

/** scalarEqual — NULL == '' == undefined, and case-insensitive. */
export const scalarEqual = (a, b) => scalarText(a).toLowerCase() === scalarText(b).toLowerCase()

/**
 * tsEqual compares two timestamps as INSTANTS: the two sides of a twin are
 * written by different code paths and may serialise the same moment with a
 * different offset or precision. Both empty == equal (a NULL expiry means
 * "never expires" on both sides).
 */
export const tsEqual = (a, b) => {
  const p = scalarText(a)
  const c = scalarText(b)
  if (!p && !c) return true
  const tp = Date.parse(p)
  const tc = Date.parse(c)
  if (!Number.isNaN(tp) && !Number.isNaN(tc)) return tp === tc
  return p.toLowerCase() === c.toLowerCase()
}

/**
 * netStrings normalises a bypass/excluded-networks API response into a flat
 * list of entries. Tolerant of the many shapes the various endpoints return
 * (raw array, {data}, {networks}, {bypass_networks}, …) and of entry objects
 * ({network} / {cidr} / {destination} / {network_cidr}).
 *
 * expectedType FILTERS BY network_type. peer_bypass_networks and
 * ipsec_bypass_networks are ONE table per protocol holding BOTH kinds of row,
 * and their unique keys are (peer_id, network, network_type) /
 * (connection_id, network, network_type) — i.e. the SAME CIDR may legitimately
 * exist as a 'bypass' AND as an 'excluded' row, and the reconciler
 * (SyncBypassNetworksToClone) diffs on the (network, network_type, enabled,
 * priority) tuple, never on the CIDR alone. Collapsing the two types makes a
 * legitimate pair look like drift on one side and a duplicate on the other —
 * that is the phantom drift an earlier audit hit. Entries that carry a
 * network_type are therefore dropped when it does not match; entries without
 * one (the IPSec endpoint filters server-side and omits the column) pass
 * through, because the caller already fetched a single type.
 *
 * The `enabled` flag is part of the reconciler's diff key, so a disabled entry
 * renders as "cidr (disabled)": flipping enabled IS drift the sync will close.
 * `priority` is also in the reconciler's diff key but is not projected by the
 * WireGuard/OpenVPN endpoint, so it cannot be compared here — see
 * UNREADABLE_SYNCED_FIELDS.
 */
export const netStrings = (resp, expectedType = '') => {
  const arr = Array.isArray(resp)
    ? resp
    : resp?.data || resp?.networks || resp?.bypass_networks || resp?.excluded_networks || []
  const want = String(expectedType || '').toLowerCase()
  return (Array.isArray(arr) ? arr : [])
    .filter((x) => {
      if (!want || typeof x === 'string' || x === null || x === undefined) return true
      const t = String(x?.network_type ?? '').toLowerCase()
      return t === '' || t === want
    })
    .map((x) => {
      if (typeof x === 'string') return String(x).trim()
      const cidr = String(x?.network || x?.cidr || x?.destination || x?.network_cidr || '').trim()
      if (!cidr) return ''
      // `enabled` defaults to true when the endpoint omits it.
      return x?.enabled === false ? tr('{0} (disabled)', [cidr]) : cidr
    })
    .filter(Boolean)
}

/**
 * vipRow builds the VIP (virtual IP) comparison row. A twin is expected to
 * keep the HOST part of the address and shift only the subnet PREFIX, so a
 * differing prefix is "subnet-shifted (twin OK)" while a differing host
 * octet/suffix is a real gap.
 *
 * opts.info marks the row as "differs by design" — set for the protocols whose
 * VIP the reconciler does NOT sync at all (OpenVPN assigned_ip*, IPSec
 * virtual_ip*: both pool-assigned on the clone's own agent). Such a row can
 * never be a gap; only its note changes.
 *
 * @param {object} ctx { parentIfaceAddr, cloneIfaceAddr } interface address
 *        lists used to verify the VIP lives inside its own interface subnet.
 */
export const vipRow = (ctx, peer, label, pVip, cVip, isV6, opts = {}) => {
  const prefix = isV6 ? v6Prefix : v4Prefix
  const host = isV6 ? v6Suffix : v4Octet
  const pIf = isV6 ? ifaceV6(ctx.parentIfaceAddr) : ifaceV4(ctx.parentIfaceAddr)
  const cIf = isV6 ? ifaceV6(ctx.cloneIfaceAddr) : ifaceV4(ctx.cloneIfaceAddr)
  if (!pVip && !cVip) return null
  let gap = false
  let note = ''
  if (!pVip || !cVip) {
    gap = true
    note = tr('VIP missing on {0} side', [!pVip ? tr('parent') : tr('clone')])
  } else if (host(pVip) !== host(cVip)) {
    gap = true
    note = tr('host {0} differs (parent {1} / clone {2})', [isV6 ? tr('suffix') : tr('octet'), host(pVip) || '?', host(cVip) || '?'])
  } else {
    const pIn = pIf ? prefix(pVip) === prefix(pIf) : true
    const cIn = cIf ? prefix(cVip) === prefix(cIf) : true
    if (!pIn || !cIn) {
      gap = true
      note = tr('VIP outside its interface subnet ({0})', [[!pIn ? tr('parent') : null, !cIn ? tr('clone') : null]
        .filter(Boolean)
        .join(' & ')])
    } else if (prefix(pVip) !== prefix(cVip)) {
      note = tr('subnet-shifted (twin OK)')
    } else {
      note = 'match'
    }
  }
  // A VIP the reconciler never touches can never be a defect, however it
  // differs: the clone owns its own pool. Keep the diagnosis in the note.
  if (opts.info) {
    return {
      peer,
      field: label,
      parent: pVip || '—',
      clone: cVip || '—',
      parentItems: pVip ? [pVip] : [],
      cloneItems: cVip ? [cVip] : [],
      gap: false,
      info: true,
      note: gap ? `${opts.note} — ${note}` : opts.note,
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
// Row emitters shared by the three protocols.
// ---------------------------------------------------------------------------

/** listRow — set comparison (CSV or array). NULL/'' both normalise to []. */
const listRow = (peer, field, p, c, opts = {}) => {
  const pl = asList(p)
  const cl = asList(c)
  const eq = setEqual(pl, cl)
  if (opts.info) {
    return {
      peer, field, parent: fmt(pl), clone: fmt(cl),
      parentItems: pl, cloneItems: cl,
      gap: false, info: true,
      note: eq ? 'match' : opts.note,
    }
  }
  return {
    peer, field, parent: fmt(pl), clone: fmt(cl),
    parentItems: pl, cloneItems: cl,
    gap: !eq,
    note: eq ? 'match' : (opts.note || tr('definition differs')),
  }
}

/** scalarRow — single-value comparison. NULL == '' (see scalarText). */
const scalarRow = (peer, field, p, c, opts = {}) => {
  const pt = scalarText(p)
  const ct = scalarText(c)
  const eq = opts.ts ? tsEqual(p, c) : scalarEqual(p, c)
  return {
    peer, field,
    parent: pt || '—',
    clone: ct || '—',
    parentItems: pt ? [pt] : [],
    cloneItems: ct ? [ct] : [],
    gap: !eq && !opts.info,
    ...(opts.info ? { info: true } : {}),
    note: eq ? 'match' : (opts.note || tr('setting differs (synced by the reconciler)')),
  }
}

// ---------------------------------------------------------------------------
// Columns the reconciler DOES sync but the list endpoints the analyzer reads
// do not project. Verified against the Go response structs, not guessed:
//   wireguard  GET /api/v1/peers          (cmd/gateway peer list projection)
//   openvpn    OpenVPNClientResponse      (cmd/gateway/openvpn_types.go) —
//              and convertOpenVPNClientToResponse, which additionally never
//              assigns AssignedIPIPv6 or CertificateSerial at all.
//   ipsec      IPSecConnectionResponse    (cmd/gateway/ipsec_types.go)
//
// They are NOT emitted as rows: a "match" row for a value nobody read is a
// false all-clear. The component surfaces this list as a caveat instead.
// ---------------------------------------------------------------------------
// A field belongs here ONLY if the reconciler really copies it (the UI renders
// this list under "a sync copies them regardless"). A column that is re-homed by
// design must never appear here — saying a sync copies a pool-assigned address
// is the permanent-diff failure mode, in prose.
//
// PEER_ROUTING_RULES CAVEAT (all three protocols). routingRows() in the
// component diffs the rule columns the routing endpoint actually projects —
// routing_policy, round_robin_region, round_robin_interval_seconds. But all
// three reconcilers ALSO sync protocol_preference and priority
// (SyncPeerRoutingRuleToClone / SyncRoutingRuleToClone /
// SyncConnectionRoutingRuleToClone), and GetPeerRoutingRuleBy*Row projects
// neither: HandleGetPeerRouting answers exactly routing_policy, exit_peer_id,
// exit_peer_name, region, interval_seconds, current_index. So they are synced,
// they really do drift (live: protocol_preference is 'any' on 127 rules and
// 'wireguard' on 36), and they cannot be compared here. Emitting them as rows
// would report "match" on a value nobody read — the false all-clear. They are
// declared as caveats instead, on every protocol whose reconciler copies them.
//
// client_protocol is likewise synced by the WG and OpenVPN rule reconcilers but
// is NOT listed: it is the protocol discriminator of the rule row, identical on
// both sides of a same-protocol twin pair, so it cannot drift. A caveat for a
// column that cannot differ would be noise.
const ROUTING_RULE_CAVEATS = [
  'protocol_preference (peer_routing_rules)',
  'priority (peer_routing_rules)',
]

export const UNREADABLE_SYNCED_FIELDS = {
  wireguard: [
    // wireguard_peers.routing_policy — NOT peer_routing_rules.routing_policy,
    // which the component fetches separately and DOES render as a row. Named in
    // full so the two are not read as one field.
    'routing_policy (wireguard_peers column)',
    'country_code', 'encryption_method',
    'obfuscation_overrides', 'overlay_autostart',
    // SyncBypassNetworksToClone diffs on (network, network_type, enabled,
    // priority); the WG/OpenVPN bypass endpoint projects network, network_name,
    // enabled and network_type — but not priority. Same endpoint, same gap, so
    // this belongs to BOTH protocols.
    'bypass/excluded priority',
    ...ROUTING_RULE_CAVEATS,
  ],
  openvpn: [
    'push_reset', 'ifconfig_push_netmask', 'client_country_code', 'expires_at',
    // convertOpenVPNClientToResponse assigns neither of these (nor
    // CertificateSerial), so they are synced but never readable here.
    'certificate_revoked_at', 'certificate_revoked_reason',
    'bypass/excluded priority',
    ...ROUTING_RULE_CAVEATS,
  ],
  ipsec: [
    'description', 'remote_id_type', 'remote_port', 'connection_type', 'start_action',
    'close_action', 'dpd_action', 'auth_method', 'eap_identity', 'request_virtual_ip',
    // rekey_time is in SyncConnectionFieldsToClone, but IPSecConnectionResponse
    // carries no such field (the json tag is on the internal model only), so it
    // can never be compared here — see ipsecRows.
    'rekey_time', 'expires_at',
    ...ROUTING_RULE_CAVEATS,
  ],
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
//
// Synced (BuildPeerSyncPlan / PeerSyncShape): the VIP (re-homed, host identity
// preserved), the routed AllowedIPs, peer_networks, server_networks, the
// bypass and excluded sets, and the plain settings columns.
//
// Excluded by PeerSyncShape, and therefore informational here:
//   endpoint  — continuously reclaimed from the agent's wg-show report, so the
//               two sides of a twin carry two different live NAT mappings of
//               the same client. LIVE (2026-07-13, wgShield1 -> its 3 clones):
//               21/24, 16/24 and 17/24 matched peers have a different endpoint
//               in steady state. Diffing it means a redeploy on every tick.
//   client_allowed_ips — not a column at all: computed at response time from
//               peer_type + server_networks + the OWNING interface's address
//               (services.ComputeWGClientAllowedIPsBase). A twin has a
//               different interface address by definition.
const wgRows = (ctx, pPeer, cPeer, bypassMap, excludedMap) => {
  const label =
    pPeer?.peer_name ||
    cPeer?.peer_name ||
    (pPeer?.public_key || cPeer?.public_key || '').slice(0, 16) ||
    '(unnamed)'
  const rows = []

  // --- Addressing: re-homed by the sync (host identity kept, subnet shifted).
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

  // --- Absolute network definitions: copied verbatim by the sync.
  const pRouted = asList(pPeer.allowed_ips).filter((x) => !isHostCidr(x))
  const cRouted = asList(cPeer.allowed_ips).filter((x) => !isHostCidr(x))
  rows.push(listRow(label, tr('AllowedIPs (routed nets)'), pRouted, cRouted, { note: tr('routed nets differ') }))
  rows.push(listRow(label, tr('Networks behind peers'), pPeer.peer_networks, cPeer.peer_networks))
  rows.push(listRow(label, tr('Networks behind server'), pPeer.server_networks, cPeer.server_networks))
  rows.push(listRow(label, tr('Bypass Networks'),
    netStrings(bypassMap[pPeer.id], 'bypass'), netStrings(bypassMap[cPeer.id], 'bypass')))
  rows.push(listRow(label, tr('Excluded Networks'),
    netStrings(excludedMap[pPeer.id], 'excluded'), netStrings(excludedMap[cPeer.id], 'excluded')))

  // --- Plain settings columns: copied verbatim by the sync.
  rows.push(scalarRow(label, 'peer_name', pPeer.peer_name, cPeer.peer_name))
  rows.push(scalarRow(label, 'peer_type', pPeer.peer_type, cPeer.peer_type))
  rows.push(scalarRow(label, 'user_id', pPeer.user_id, cPeer.user_id))
  rows.push(scalarRow(label, 'persistent_keepalive', pPeer.persistent_keepalive, cPeer.persistent_keepalive))
  rows.push(scalarRow(label, 'dns_only', pPeer.dns_only, cPeer.dns_only))
  rows.push(scalarRow(label, 'expires_at', pPeer.expires_at, cPeer.expires_at, { ts: true }))

  // --- Differs by design: never a gap.
  rows.push(listRow(label, 'client_allowed_ips', pPeer.client_allowed_ips, cPeer.client_allowed_ips, {
    info: true,
    note: tr('derived from the interface address at response time — not a column, never synced'),
  }))
  rows.push(scalarRow(label, 'endpoint', pPeer.endpoint, cPeer.endpoint, {
    info: true,
    note: tr('reclaimed from the agent wg-show report — each twin sees its own NAT mapping, never synced'),
  }))
  return rows
}

// IPSec ----------------------------------------------------------------------
//
// Synced (SyncConnectionFieldsToClone): connection_name, remote_id (+type),
// remote_port, local_ts, remote_ts, peer_networks, server_networks, user_id,
// device_type and the connection actions/lifetimes. Plus the bypass/excluded
// sets (SyncBypassNetworksToClone). EAP users are INTERFACE-level
// (SyncEAPUsersToClone), not per-connection, so they produce no row here.
//
// Explicitly NOT synced, and therefore informational here:
//   virtual_ip / virtual_ip_ipv6 — pool-assigned; the clone owns its own
//               virtual_ip_pool and SetConnectionConnected writes the real
//               pool-assigned VIP back at connect time.
//   remote_address — AGENT-DERIVED: cmd/agent's ipsec_sa_monitor reports the
//               live SA's peer address and the gateway writes it on three
//               paths (connect, roaming, IP-change). Source and clone are hit
//               by DIFFERENT agents and see whichever public IP the client
//               presents to THEM. Copying it produced a self-sustaining loop —
//               and IPSec has no incremental agent command, so every tick was a
//               full swanctl re-deploy of the clone.
const ipsecRows = (ctx, pConn, cConn, bypassMap, excludedMap) => {
  const label =
    pConn?.connection_name ||
    cConn?.connection_name ||
    pConn?.remote_id ||
    cConn?.remote_id ||
    '(unnamed)'
  const rows = []

  // The IPSec VIP is pool-assigned on the clone's own agent. It is expected to
  // differ; it is never synced. Informational only.
  const vipNote = tr('assigned from the clone virtual_ip_pool — re-homed by design, never synced')
  const r4 = vipRow(ctx, label, 'VIP (IPv4)', firstV4(pConn.virtual_ip), firstV4(cConn.virtual_ip),
    false, { info: true, note: vipNote })
  if (r4) rows.push(r4)
  const r6 = vipRow(ctx, label, 'VIP (IPv6)',
    firstV6(pConn.virtual_ip_ipv6 || pConn.virtual_ip),
    firstV6(cConn.virtual_ip_ipv6 || cConn.virtual_ip),
    true, { info: true, note: vipNote })
  if (r6) rows.push(r6)

  // remote_id is the CLIENT's IKE identity and IS copied verbatim by
  // SyncConnectionFieldsToClone (it is the INTERFACE's local_id that re-homes
  // onto the clone's own FQDN — a different column, on a different table).
  // A difference here is therefore a real, closable gap.
  rows.push(scalarRow(label, 'remote_id (IKE identity)', pConn.remote_id, cConn.remote_id, {
    note: tr('IKE identity differs — copied verbatim by the sync'),
  }))

  // --- Absolute network definitions: copied verbatim by the sync.
  rows.push(listRow(label, tr('local_ts (server TS)'), pConn.local_ts, cConn.local_ts))
  rows.push(listRow(label, tr('remote_ts (client TS)'), pConn.remote_ts, cConn.remote_ts))
  rows.push(listRow(label, tr('Networks behind peers'), pConn.peer_networks, cConn.peer_networks))
  rows.push(listRow(label, tr('Networks behind server'), pConn.server_networks, cConn.server_networks))
  rows.push(listRow(label, tr('Bypass Networks'),
    netStrings(bypassMap[pConn.id], 'bypass'), netStrings(bypassMap[cConn.id], 'bypass')))
  rows.push(listRow(label, tr('Excluded Networks'),
    netStrings(excludedMap[pConn.id], 'excluded'), netStrings(excludedMap[cConn.id], 'excluded')))

  // --- Plain settings columns: copied verbatim by the sync.
  rows.push(scalarRow(label, 'connection_name', pConn.connection_name, cConn.connection_name))
  rows.push(scalarRow(label, 'user_id', pConn.user_id, cConn.user_id))
  rows.push(scalarRow(label, 'device_type', pConn.device_type, cConn.device_type))
  // rekey_time is SYNCED (SyncConnectionFieldsToClone) but NOT projected: the
  // json:"rekey_time,omitempty" tag lives on the internal IPSecConnection model
  // (cmd/gateway/ipsec_types.go), NOT on IPSecConnectionResponse — which has no
  // such field, and convertIPSecConnectionToResponse never assigns one. LIVE
  // PROOF (2026-07-13, GET /api/v1/ipsec/connections): the key is absent from
  // every response object. A row here would read "— vs — : match" forever — the
  // false all-clear. It is declared in UNREADABLE_SYNCED_FIELDS.ipsec instead.

  // --- Differs by design: never a gap.
  rows.push(scalarRow(label, 'remote_address', pConn.remote_address, cConn.remote_address, {
    info: true,
    note: tr('observed by each twin\'s own agent from the live SA — agent-derived, never synced'),
  }))
  return rows
}

// OpenVPN --------------------------------------------------------------------
//
// Synced (SyncClientFieldsToClone): client_name, push_routes, iroute,
// push_reset, ifconfig_push_netmask, persistent_tunnel, user_id,
// client_country_code, client_type, expires_at and the certificate-revocation
// columns. Plus the bypass/excluded sets (SyncBypassNetworksToClone).
//
// Explicitly NOT synced, and therefore informational here:
//   assigned_ip / assigned_ip_ipv6 — the clone owns its own IP pools and
//               rehomeOpenVPNClientToTarget re-homes them at clone time. LIVE
//               (2026-07-13, ovnMobile1 -> its 3 clones): 8/8 matched clients
//               differ on BOTH columns on ALL three clones, permanently, with
//               the host part preserved (10.100.121.2 -> 10.101.121.2,
//               fd47:42:42::2 -> fd57:42:42::2). Reporting that as a defect
//               would be 48 permanent phantom gaps.
//   static_ip / ccd_config — same reason; written by SetClientRehomedFields
//               from values the caller already rebased onto the clone's subnet.
const openvpnRows = (ctx, pClient, cClient, bypassMap, excludedMap) => {
  const label =
    pClient?.client_name ||
    cClient?.client_name ||
    pClient?.certificate_serial ||
    cClient?.certificate_serial ||
    '(unnamed)'
  const rows = []

  const vipNote = tr('assigned from the clone IP pool — re-homed by design, never synced')
  const r4 = vipRow(ctx, label, 'VIP (IPv4)', firstV4(pClient.assigned_ip), firstV4(cClient.assigned_ip),
    false, { info: true, note: vipNote })
  if (r4) rows.push(r4)
  const r6 = vipRow(ctx, label, 'VIP (IPv6)',
    firstV6(pClient.assigned_ip_ipv6), firstV6(cClient.assigned_ip_ipv6),
    true, { info: true, note: vipNote })
  if (r6) rows.push(r6)

  // --- Absolute network definitions: copied verbatim by the sync.
  rows.push(listRow(label, tr('Push Routes'), pClient.push_routes, cClient.push_routes))
  rows.push(listRow(label, tr('iroutes (client-side nets)'), pClient.iroutes, cClient.iroutes))
  // OpenVPN per-client bypass/excluded live in the same peer_bypass_networks
  // table as WireGuard, keyed on openvpn_client_id instead of peer_id — the
  // overlay routing endpoint auto-detects the client type, so the maps arrive
  // in the identical shape and are compared identically (per network_type).
  rows.push(listRow(label, tr('Bypass Networks'),
    netStrings(bypassMap[pClient.id], 'bypass'), netStrings(bypassMap[cClient.id], 'bypass')))
  rows.push(listRow(label, tr('Excluded Networks'),
    netStrings(excludedMap[pClient.id], 'excluded'), netStrings(excludedMap[cClient.id], 'excluded')))

  // --- Plain settings columns: copied verbatim by the sync.
  rows.push(scalarRow(label, 'client_name', pClient.client_name, cClient.client_name))
  rows.push(scalarRow(label, 'client_type', pClient.client_type, cClient.client_type))
  rows.push(scalarRow(label, 'user_id', pClient.user_id, cClient.user_id))
  rows.push(scalarRow(label, 'persistent_tunnel', pClient.persistent_tunnel, cClient.persistent_tunnel))
  rows.push(scalarRow(label, 'certificate_revoked', pClient.certificate_revoked, cClient.certificate_revoked))
  // certificate_revoked_at / certificate_revoked_reason ARE synced, but
  // convertOpenVPNClientToResponse never assigns them, so both sides always read
  // as empty. Emitting the row would report "match" on a value nobody read — the
  // false all-clear this file exists to prevent. They are named in
  // UNREADABLE_SYNCED_FIELDS instead.
  return rows
}

export const PROTOCOLS = {
  wireguard: {
    entityKind: 'wireguard',
    matchKey: (e) => e?.public_key || '',
    nameOf: (e) => e?.peer_name || '',
    idOf: (e) => e?.id,
    label: (e) =>
      e?.peer_name || (e?.public_key || '').slice(0, 16) || tr('peer {0}', [e?.id]),
    rows: wgRows,
  },
  ipsec: {
    entityKind: 'ipsec',
    matchKey: (e) => e?.remote_id || '',
    nameOf: (e) => e?.connection_name || '',
    idOf: (e) => e?.id,
    label: (e) => e?.connection_name || e?.remote_id || tr('connection {0}', [e?.id]),
    rows: ipsecRows,
  },
  openvpn: {
    entityKind: 'openvpn',
    // NOTE: convertOpenVPNClientToResponse never assigns CertificateSerial, so
    // the list endpoint the analyzer reads does not carry it and this identity
    // tier is currently inert — matching falls back to client_name (which the
    // reconciler syncs, so it agrees in steady state). Kept as the declared
    // identity so the tier lights up the moment the projection is fixed.
    matchKey: (e) => e?.certificate_serial || '',
    nameOf: (e) => e?.client_name || '',
    idOf: (e) => e?.id,
    label: (e) =>
      e?.client_name || e?.certificate_serial || tr('client {0}', [e?.id]),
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

/** unreadableSyncedFields — the synced-but-unprojected columns for a protocol. */
export const unreadableSyncedFields = (protocol) =>
  UNREADABLE_SYNCED_FIELDS[normalizeProtocol(protocol)] || []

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
        field: tr('peer presence'),
        parent: pEnt ? 'present' : '—',
        clone: cEnt ? 'present' : '—',
        parentItems: pEnt ? ['present'] : [],
        cloneItems: cEnt ? ['present'] : [],
        gap: true,
        note: !pEnt ? tr('only in clone') : tr('only in parent'),
      },
    ]
  }
  return spec.rows(ctx, pEnt, cEnt, bypassMap, excludedMap)
}

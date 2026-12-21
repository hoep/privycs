// Builds the initial data for the WireGuard/AmneziaWG edit modal
// (InterfaceRoleModeModal) from GET /api/v1/interfaces/{id}.
//
// One mapping for every view that opens the edit modal. The WireGuard list
// page used to build its own reduced object without obfuscation, description,
// autostart, hooks or overlay fields; the modal then sent
// obfuscation_enabled=false and an empty description, which turned an
// AmneziaWG interface into plain WireGuard on save.
//
// `detailed` is the detail API response, `fallback` the list row (used only
// for identity fields the detail response may lack).
export function buildWireGuardEditData(detailed, fallback = {}) {
  const d = detailed || {}
  const addressArray = d.address || []
  const ipv4 = addressArray.find(addr => addr && addr.includes('.')) || ''
  const ipv6 = addressArray.find(addr => addr && addr.includes(':')) || ''
  const dnsArray = d.dns || []

  return {
    agentId: d.agent_id || fallback.agent_id || '',
    interfaceName: d.interface_name || fallback.interface_name || '',
    role: d.interface_role || fallback.interface_role || 'server',
    mode: d.interface_mode || fallback.interface_mode || 'server',
    listenPort: d.listen_port ?? fallback.listen_port ?? 51820,
    address: ipv4,
    ipv6Address: ipv6,
    dns: dnsArray.join(', '),
    mtu: d.mtu || 1420,
    // The NAT switches take effect for server/Shield roles. Without stored
    // rules (nat_config absent) default to what the backend generates:
    // IPv4 on, IPv6 on for a dual-stack interface. A plain "IPv6 off"
    // default would drop IPv6 NAT on the next save.
    natConfig: {
      enableIPv4NAT: d.nat_config?.enable_ipv4_nat ?? true,
      enableIPv6NAT: d.nat_config?.enable_ipv6_nat ?? (ipv6 !== '')
    },
    fwMark: d.fw_mark || 0,
    table: d.table || 'auto',
    description: d.description || '',
    autostart: d.autostart ?? true,
    preUp: d.pre_up || '',
    // Only the operator's own commands (custom_*); post_up etc. mirror the
    // generated conf and would be duplicated if edited and sent back.
    postUp: d.custom_post_up || '',
    preDown: d.custom_pre_down || '',
    postDown: d.custom_post_down || '',
    overlayProviderInterfaceId: d.overlay_provider_interface_id || null,
    overlayRoutingPolicy: d.overlay_routing_policy || 'lowest_latency',
    // AmneziaWG state: pre-fills the obfuscation section and lets the modal
    // detect (and warn about) a variant switch. Must always be defined here.
    obfuscation_enabled: d.obfuscation_enabled === true,
    obfuscation_config: d.obfuscation_config || null
  }
}

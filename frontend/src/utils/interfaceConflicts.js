/**
 * Conflict checks of the interface edit dialogs against the unified
 * interface list (items carry protocol "wireguard" | "openvpn" | "ipsec").
 *
 * IDs are numbered per protocol, so "this interface itself" is the same
 * protocol AND the same id: comparing the id alone skipped a real conflict
 * with another protocol's interface that had the same number.
 */
export function isSameInterface(iface, protocol, id) {
  return iface.protocol === protocol && iface.id === id
}

/**
 * The interface on the same site that already listens on `port`, or
 * undefined. IPsec interfaces never conflict with each other: strongSwan owns
 * ports 500/4500 for all connections on a site, which are told apart by their
 * identities (the gateway checks the same way).
 */
export function findPortConflict(interfaces, { port, agentId, protocol, id }) {
  return interfaces.find((i) =>
    i.listen_port === port &&
    !isSameInterface(i, protocol, id) &&
    (!agentId || i.agent_id === agentId) &&
    !(protocol === 'ipsec' && i.protocol === 'ipsec'),
  )
}

import { tr } from '@/i18n'
import { apiRequest } from '../config/api'

/**
 * Agent DNS Stack API
 *
 * Manages the deployable DNS stack on an agent: dnsmasq (the base resolver
 * required for domain routing / ipset DNAT) and the optional CoreDNS resolver
 * (internal-domain resolution, DoT, split DNS).
 *
 * Architecture: Frontend -> Gateway (REST API) -> Agent (WebSocket -> apt/dnf install + service setup)
 */

/**
 * Deploy (install + enable) the DNS stack on an agent.
 *
 * Always installs dnsmasq. When `installCoredns` is true, CoreDNS is installed
 * alongside it so the agent gains internal-domain resolution / DoT support.
 *
 * @param {string} agentId - Agent ID (required)
 * @param {Object} [opts]
 * @param {boolean} [opts.installCoredns=false] - Also install the optional CoreDNS resolver
 * @returns {Promise<Object>} Status map:
 *   { dnsmasq, coredns, dns_routing_capable, coredns_installed }
 */
export const deployDnsStack = async (agentId, { installCoredns = false } = {}) => {
  if (!agentId) {
    throw new Error(tr('agentId is required'))
  }
  return await apiRequest(`/api/v1/agents/${agentId}/dns/deploy-stack`, {
    method: 'POST',
    data: { install_coredns: installCoredns }
  })
}

export default {
  deployDnsStack
}

import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import {
  getProviders,
  getProvider,
  createProvider,
  updateProvider,
  deleteProvider,
  toggleProvider,
  getExits,
  createExit,
  activateExit,
  deactivateExit,
  getExitHistory,
  multiDeleteExits,
  renameExit,
  getUnifiedExits,
  getUnifiedExitsForUI,
  getExitsByProtocol,
  getExitSummary,
  selectExit,
  setRoutingPolicy
} from './openvpnOverlayApi'

// openvpnOverlayApi.js imports apiRequest from '../config/api' (app-local) -- safe to mock.
vi.mock('../config/api', () => ({
  apiRequest: vi.fn()
}))

import { apiRequest } from '../config/api'

const mockedApiRequest = vi.mocked(apiRequest)
const lastUrl = () => mockedApiRequest.mock.calls[mockedApiRequest.mock.calls.length - 1][0]
const lastOpts = () => mockedApiRequest.mock.calls[mockedApiRequest.mock.calls.length - 1][1]

describe('openvpnOverlayApi', () => {
  beforeEach(() => {
    mockedApiRequest.mockResolvedValue({ ok: true })
  })

  afterEach(() => {
    vi.clearAllMocks()
  })

  describe('providers', () => {
    it('getProviders without an agent id hits the unfiltered endpoint', async () => {
      await getProviders()
      expect(lastUrl()).toBe('/api/v1/openvpn-overlay/providers')
      expect(lastOpts()).toEqual({ method: 'GET' })
    })

    it('getProviders appends agent_id as a query param when provided', async () => {
      await getProviders('agent-123')
      expect(lastUrl()).toBe('/api/v1/openvpn-overlay/providers?agent_id=agent-123')
    })

    it('getProvider GETs a single provider by id', async () => {
      await getProvider(5)
      expect(lastUrl()).toBe('/api/v1/openvpn-overlay/providers/5')
      expect(lastOpts()).toEqual({ method: 'GET' })
    })

    it('createProvider throws synchronously when agentId is missing', async () => {
      await expect(createProvider(null, { name: 'x' })).rejects.toThrow('agent_id is required')
      expect(mockedApiRequest).not.toHaveBeenCalled()
    })

    it('createProvider merges agent_id into the request body', async () => {
      await createProvider('agent-9', { name: 'p', provider_type: 'self_hosted' })
      expect(lastUrl()).toBe('/api/v1/openvpn-overlay/providers')
      expect(lastOpts()).toEqual({
        method: 'POST',
        data: { name: 'p', provider_type: 'self_hosted', agent_id: 'agent-9' }
      })
    })

    it('updateProvider PUTs the supplied data', async () => {
      await updateProvider(3, { name: 'renamed' })
      expect(lastUrl()).toBe('/api/v1/openvpn-overlay/providers/3')
      expect(lastOpts()).toEqual({ method: 'PUT', data: { name: 'renamed' } })
    })

    it('deleteProvider DELETEs and toggleProvider POSTs the toggle path', async () => {
      await deleteProvider(3)
      expect(lastUrl()).toBe('/api/v1/openvpn-overlay/providers/3')
      expect(lastOpts()).toEqual({ method: 'DELETE' })

      await toggleProvider(3)
      expect(lastUrl()).toBe('/api/v1/openvpn-overlay/providers/3/toggle')
      expect(lastOpts()).toEqual({ method: 'POST' })
    })
  })

  describe('exits', () => {
    it('getExits lists exits scoped to a provider', async () => {
      await getExits(11)
      expect(lastUrl()).toBe('/api/v1/openvpn-overlay/providers/11/exits')
    })

    it('createExit POSTs the exit data to the exits collection', async () => {
      const data = { provider_id: 11, exit_name: 'us-east', remote_host: 'h', remote_port: 1194 }
      await createExit(data)
      expect(lastUrl()).toBe('/api/v1/openvpn-overlay/exits')
      expect(lastOpts()).toEqual({ method: 'POST', data })
    })

    it('activateExit and deactivateExit POST to their action subpaths', async () => {
      await activateExit(7)
      expect(lastUrl()).toBe('/api/v1/openvpn-overlay/exits/7/activate')
      await deactivateExit(7)
      expect(lastUrl()).toBe('/api/v1/openvpn-overlay/exits/7/deactivate')
    })

    it('getExitHistory builds a query string from hours and event_type', async () => {
      await getExitHistory({ hours: 48, event_type: 'connect' })
      expect(lastUrl()).toBe('/api/v1/openvpn-overlay/exits/history?hours=48&event_type=connect')
    })

    it('getExitHistory omits the query string entirely when no params are given', async () => {
      await getExitHistory()
      expect(lastUrl()).toBe('/api/v1/openvpn-overlay/exits/history')
    })

    it('multiDeleteExits wraps the ids array in an exit_ids body', async () => {
      await multiDeleteExits([1, 2, 3])
      expect(lastUrl()).toBe('/api/v1/openvpn-overlay/exits/multi-delete')
      expect(lastOpts()).toEqual({ method: 'POST', data: { exit_ids: [1, 2, 3] } })
    })

    it('renameExit PUTs only the exit_name field', async () => {
      await renameExit(8, 'new-name')
      expect(lastUrl()).toBe('/api/v1/openvpn-overlay/exits/8')
      expect(lastOpts()).toEqual({ method: 'PUT', data: { exit_name: 'new-name' } })
    })
  })

  describe('unified routing', () => {
    it('getUnifiedExits requires an agent id', async () => {
      await expect(getUnifiedExits()).rejects.toThrow('agent_id is required')
      expect(mockedApiRequest).not.toHaveBeenCalled()
    })

    it('getUnifiedExits and getUnifiedExitsForUI target distinct endpoints', async () => {
      await getUnifiedExits('a1')
      expect(lastUrl()).toBe('/api/v1/unified-routing/agents/a1/exits')
      await getUnifiedExitsForUI('a1')
      expect(lastUrl()).toBe('/api/v1/unified-routing/agents/a1/exits-ui')
    })

    it('getExitsByProtocol embeds the protocol segment', async () => {
      await getExitsByProtocol('a1', 'wireguard')
      expect(lastUrl()).toBe('/api/v1/unified-routing/agents/a1/exits/wireguard')
    })

    it('getExitSummary hits the per-agent summary endpoint', async () => {
      await getExitSummary('a1')
      expect(lastUrl()).toBe('/api/v1/unified-routing/agents/a1/summary')
    })

    it('selectExit throws when data.agent_id is missing and POSTs otherwise', async () => {
      await expect(selectExit({ policy: 'geo' })).rejects.toThrow('agent_id is required')

      const data = { agent_id: 'a1', policy: 'geo' }
      await selectExit(data)
      expect(lastUrl()).toBe('/api/v1/unified-routing/select')
      expect(lastOpts()).toEqual({ method: 'POST', data })
    })

    it('setRoutingPolicy PUTs the policy data under the peer id', async () => {
      await setRoutingPolicy(55, { policy: 'manual', exit_id: 3 })
      expect(lastUrl()).toBe('/api/v1/unified-routing/peers/55/policy')
      expect(lastOpts()).toEqual({ method: 'PUT', data: { policy: 'manual', exit_id: 3 } })
    })
  })
})

import { describe, it, expect, vi, beforeEach } from 'vitest'
import {
  getProviderInterfaces,
  getProviders,
  getProvider,
  updateProvider,
  healthCheckProvider,
  activateProvider,
  deactivateProvider,
  selectBestProvider,
  getRoutingRules,
  setRoutingRule,
  deleteRoutingRule,
  importProvider,
  importOverlayInterface,
  setRoutingPolicy,
  getRoutingPolicy,
  selectBestEndpoint,
  getEndpointHistory,
  listNamespaces,
  deletePeer,
  renameExit
} from './overlayApi'

// overlayApi.js imports from '../config/api' -- mock that exact specifier.
vi.mock('../config/api', () => ({
  apiRequest: vi.fn()
}))

import { apiRequest } from '../config/api'

describe('overlayApi', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  it('getProviderInterfaces GETs interfaces', async () => {
    apiRequest.mockResolvedValue({ ok: true })
    const res = await getProviderInterfaces()
    expect(apiRequest).toHaveBeenCalledWith('/api/v1/overlay/interfaces', { method: 'GET' })
    expect(res).toEqual({ ok: true })
  })

  it('getProviders forwards params', async () => {
    apiRequest.mockResolvedValue({})
    await getProviders({ country_code: 'DE', healthy_only: true })
    expect(apiRequest).toHaveBeenCalledWith('/api/v1/overlay/providers', {
      method: 'GET',
      params: { country_code: 'DE', healthy_only: true }
    })
  })

  it('getProvider fetches by id', async () => {
    apiRequest.mockResolvedValue({})
    await getProvider(42)
    expect(apiRequest).toHaveBeenCalledWith('/api/v1/overlay/providers/42', { method: 'GET' })
  })

  it('updateProvider PATCHes metadata', async () => {
    apiRequest.mockResolvedValue({})
    const data = { country_code: 'AT', city: 'Vienna', latency_ms: 12 }
    await updateProvider(42, data)
    expect(apiRequest).toHaveBeenCalledWith('/api/v1/overlay/providers/42', { method: 'PATCH', data })
  })

  it('healthCheckProvider POSTs to health endpoint', async () => {
    apiRequest.mockResolvedValue({})
    await healthCheckProvider(42)
    expect(apiRequest).toHaveBeenCalledWith('/api/v1/overlay/providers/42/health', { method: 'POST' })
  })

  it('activateProvider POSTs peer_id in body', async () => {
    apiRequest.mockResolvedValue({})
    await activateProvider(42)
    expect(apiRequest).toHaveBeenCalledWith('/api/v1/overlay/providers/activate', {
      method: 'POST',
      data: { peer_id: 42 }
    })
  })

  it('deactivateProvider POSTs to deactivate endpoint', async () => {
    apiRequest.mockResolvedValue({})
    await deactivateProvider(42)
    expect(apiRequest).toHaveBeenCalledWith('/api/v1/overlay/providers/42/deactivate', { method: 'POST' })
  })

  it('selectBestProvider POSTs policy data', async () => {
    apiRequest.mockResolvedValue({})
    await selectBestProvider(7, 'geo_nearest', 'DE')
    expect(apiRequest).toHaveBeenCalledWith('/api/v1/overlay/select-provider', {
      method: 'POST',
      data: { provider_interface_id: 7, policy: 'geo_nearest', country_code: 'DE' }
    })
  })

  it('selectBestProvider defaults country_code to null', async () => {
    apiRequest.mockResolvedValue({})
    await selectBestProvider(7, 'lowest_latency')
    expect(apiRequest).toHaveBeenCalledWith('/api/v1/overlay/select-provider', {
      method: 'POST',
      data: { provider_interface_id: 7, policy: 'lowest_latency', country_code: null }
    })
  })

  it('getRoutingRules passes interface_id param', async () => {
    apiRequest.mockResolvedValue({})
    await getRoutingRules(99)
    expect(apiRequest).toHaveBeenCalledWith('/api/v1/overlay/routing-rules', {
      method: 'GET',
      params: { interface_id: 99 }
    })
  })

  it('setRoutingRule POSTs rule data', async () => {
    apiRequest.mockResolvedValue({})
    const data = { server_interface_id: 1, peer_id: 2, routing_policy: 'manual' }
    await setRoutingRule(data)
    expect(apiRequest).toHaveBeenCalledWith('/api/v1/overlay/routing-rules', { method: 'POST', data })
  })

  it('deleteRoutingRule DELETEs by id', async () => {
    apiRequest.mockResolvedValue({})
    await deleteRoutingRule(5)
    expect(apiRequest).toHaveBeenCalledWith('/api/v1/overlay/routing-rules/5', { method: 'DELETE' })
  })

  it('getEndpointHistory builds query string from params', async () => {
    apiRequest.mockResolvedValue({ items: [] })
    await getEndpointHistory({ limit: 10, offset: 5, event_type: 'health_change', hours: 24 })
    expect(apiRequest).toHaveBeenCalledWith(
      '/api/v1/overlay/endpoint-history/unified?limit=10&offset=5&event_type=health_change&hours=24'
    )
  })

  it('getEndpointHistory omits query string when no params', async () => {
    apiRequest.mockResolvedValue({})
    await getEndpointHistory()
    expect(apiRequest).toHaveBeenCalledWith('/api/v1/overlay/endpoint-history/unified')
  })

  it('listNamespaces GETs namespaces', async () => {
    apiRequest.mockResolvedValue({})
    await listNamespaces()
    expect(apiRequest).toHaveBeenCalledWith('/api/v1/overlay/namespaces')
  })

  it('deletePeer DELETEs the peer', async () => {
    apiRequest.mockResolvedValue({})
    await deletePeer(11)
    expect(apiRequest).toHaveBeenCalledWith('/api/v1/peers/11', { method: 'DELETE' })
  })

  it('renameExit PUTs new_peer_name', async () => {
    apiRequest.mockResolvedValue({})
    await renameExit(11, 'Exit-A')
    expect(apiRequest).toHaveBeenCalledWith('/api/v1/peers/11/rename', {
      method: 'PUT',
      data: { new_peer_name: 'Exit-A' }
    })
  })

  describe('deprecated/legacy shims', () => {
    it('importProvider resolves a no-op without hitting the API', async () => {
      const warn = vi.spyOn(console, 'warn').mockImplementation(() => {})
      const res = await importProvider()
      expect(res).toEqual({ success: false, message: 'Use standard peer import' })
      expect(apiRequest).not.toHaveBeenCalled()
      warn.mockRestore()
    })

    it('importOverlayInterface resolves a no-op without hitting the API', async () => {
      const warn = vi.spyOn(console, 'warn').mockImplementation(() => {})
      const res = await importOverlayInterface()
      expect(res).toEqual({ success: false, message: 'Use standard interface import' })
      expect(apiRequest).not.toHaveBeenCalled()
      warn.mockRestore()
    })

    it('setRoutingPolicy is a deprecated no-op', async () => {
      const warn = vi.spyOn(console, 'warn').mockImplementation(() => {})
      const res = await setRoutingPolicy({})
      expect(res).toEqual({ success: false, message: 'Use setRoutingRule instead' })
      expect(apiRequest).not.toHaveBeenCalled()
      warn.mockRestore()
    })

    it('getRoutingPolicy delegates to getRoutingRules', async () => {
      const warn = vi.spyOn(console, 'warn').mockImplementation(() => {})
      apiRequest.mockResolvedValue({ rules: [] })
      await getRoutingPolicy(99)
      expect(apiRequest).toHaveBeenCalledWith('/api/v1/overlay/routing-rules', {
        method: 'GET',
        params: { interface_id: 99 }
      })
      warn.mockRestore()
    })

    it('selectBestEndpoint delegates to selectBestProvider with lowest_latency', async () => {
      const warn = vi.spyOn(console, 'warn').mockImplementation(() => {})
      apiRequest.mockResolvedValue({})
      await selectBestEndpoint(7)
      expect(apiRequest).toHaveBeenCalledWith('/api/v1/overlay/select-provider', {
        method: 'POST',
        data: { provider_interface_id: 7, policy: 'lowest_latency', country_code: null }
      })
      warn.mockRestore()
    })
  })

  it('propagates apiRequest errors', async () => {
    apiRequest.mockRejectedValue(new Error('net down'))
    await expect(getProviders()).rejects.toThrow('net down')
  })
})

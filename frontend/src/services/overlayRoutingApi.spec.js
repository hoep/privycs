import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import {
  listRoutingInterfaces,
  linkRoutingInterfaces,
  unlinkRoutingInterface,
  configureGeoRules,
  listGeoRules
} from './overlayRoutingApi'

// overlayRoutingApi.js imports apiRequest from '../config/api' (app-local) -- safe to mock.
vi.mock('../config/api', () => ({
  apiRequest: vi.fn()
}))

import { apiRequest } from '../config/api'

const mockedApiRequest = vi.mocked(apiRequest)

describe('overlayRoutingApi', () => {
  beforeEach(() => {
    mockedApiRequest.mockResolvedValue({ ok: true })
  })

  afterEach(() => {
    vi.clearAllMocks()
  })

  it('listRoutingInterfaces issues a GET against the global pool endpoint', async () => {
    mockedApiRequest.mockResolvedValue({ interfaces: [] })
    const res = await listRoutingInterfaces()
    expect(mockedApiRequest).toHaveBeenCalledWith('/api/v1/overlay/routing-interfaces', {
      method: 'GET'
    })
    expect(res).toEqual({ interfaces: [] })
  })

  it('linkRoutingInterfaces POSTs the link payload under the interface id', async () => {
    const payload = {
      routing_interface_ids: ['uuid-a', 'uuid-b'],
      routing_strategy: 'failover'
    }
    await linkRoutingInterfaces(42, payload)
    expect(mockedApiRequest).toHaveBeenCalledWith('/api/v1/interfaces/42/overlay/links', {
      method: 'POST',
      data: payload
    })
  })

  it('linkRoutingInterfaces interpolates the numeric interface id into the path', async () => {
    await linkRoutingInterfaces(7, { routing_strategy: 'round-robin' })
    const [url] = mockedApiRequest.mock.calls[0]
    expect(url).toBe('/api/v1/interfaces/7/overlay/links')
  })

  it('unlinkRoutingInterface DELETEs the specific provider link', async () => {
    await unlinkRoutingInterface(42, 'provider-uuid-1')
    expect(mockedApiRequest).toHaveBeenCalledWith(
      '/api/v1/interfaces/42/overlay/links/provider-uuid-1',
      { method: 'DELETE' }
    )
  })

  it('configureGeoRules POSTs the rules payload to the geo-rules endpoint', async () => {
    const data = {
      rules: [{ country_code: 'AT', routing_interface_id: 'uuid-a', priority: 1 }],
      replace_existing: true
    }
    await configureGeoRules(99, data)
    expect(mockedApiRequest).toHaveBeenCalledWith('/api/v1/interfaces/99/overlay/geo-rules', {
      method: 'POST',
      data
    })
  })

  it('listGeoRules GETs the geo-rules for the given interface', async () => {
    mockedApiRequest.mockResolvedValue({ rules: [], total: 0 })
    const res = await listGeoRules(99)
    expect(mockedApiRequest).toHaveBeenCalledWith('/api/v1/interfaces/99/overlay/geo-rules', {
      method: 'GET'
    })
    expect(res).toEqual({ rules: [], total: 0 })
  })

  it('returns the raw resolved value from apiRequest unchanged', async () => {
    const sentinel = Symbol('passthrough')
    mockedApiRequest.mockResolvedValue(sentinel)
    expect(await listGeoRules(1)).toBe(sentinel)
  })

  it('propagates rejection from apiRequest to the caller', async () => {
    mockedApiRequest.mockRejectedValue(new Error('network down'))
    await expect(listRoutingInterfaces()).rejects.toThrow('network down')
  })
})

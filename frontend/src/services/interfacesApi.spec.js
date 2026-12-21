import { describe, it, expect, vi, beforeEach } from 'vitest'
import {
  renameInterfaceIfChanged,
  getInterfaces,
  getInterface,
  createInterface,
  updateInterface,
  deleteInterface,
  startInterface,
  stopInterface,
  restartInterface,
  getRecommendedObfuscation
} from './interfacesApi'

// interfacesApi.js imports from '../config/api' -- mock that exact specifier.
vi.mock('../config/api', () => ({
  apiRequest: vi.fn()
}))

import { apiRequest } from '../config/api'

describe('interfacesApi', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  it('getInterfaces forwards params', async () => {
    apiRequest.mockResolvedValue({ data: [] })
    await getInterfaces({ agent_id: 'a1', type: 'server' })
    expect(apiRequest).toHaveBeenCalledWith('/api/v1/interfaces', {
      method: 'GET',
      params: { agent_id: 'a1', type: 'server' }
    })
  })

  it('getInterfaces defaults params to empty object', async () => {
    apiRequest.mockResolvedValue({})
    await getInterfaces()
    expect(apiRequest).toHaveBeenCalledWith('/api/v1/interfaces', { method: 'GET', params: {} })
  })

  it('getInterface fetches by id', async () => {
    apiRequest.mockResolvedValue({})
    await getInterface('if-1')
    expect(apiRequest).toHaveBeenCalledWith('/api/v1/interfaces/if-1', { method: 'GET' })
  })

  it('createInterface POSTs data', async () => {
    apiRequest.mockResolvedValue({})
    const data = { agent_id: 'a1', interface_name: 'wg0' }
    await createInterface(data)
    expect(apiRequest).toHaveBeenCalledWith('/api/v1/interfaces', { method: 'POST', data })
  })

  it('updateInterface PUTs data', async () => {
    apiRequest.mockResolvedValue({})
    const data = { mtu: 1380 }
    await updateInterface('if-1', data)
    expect(apiRequest).toHaveBeenCalledWith('/api/v1/interfaces/if-1', { method: 'PUT', data })
  })

  it('deleteInterface DELETEs', async () => {
    apiRequest.mockResolvedValue({})
    await deleteInterface('if-1')
    expect(apiRequest).toHaveBeenCalledWith('/api/v1/interfaces/if-1', { method: 'DELETE' })
  })

  it.each([
    ['startInterface', startInterface, 'start'],
    ['stopInterface', stopInterface, 'stop'],
    ['restartInterface', restartInterface, 'restart']
  ])('%s POSTs to the control endpoint', async (_name, fn, action) => {
    apiRequest.mockResolvedValue({})
    await fn('if-1')
    expect(apiRequest).toHaveBeenCalledWith(`/api/v1/interfaces/if-1/${action}`, { method: 'POST' })
  })

  it('getRecommendedObfuscation defaults to no profile query', async () => {
    apiRequest.mockResolvedValue({})
    await getRecommendedObfuscation()
    expect(apiRequest).toHaveBeenCalledWith('/api/v1/wireguard/amneziawg/recommended', { method: 'GET' })
  })

  it('getRecommendedObfuscation appends aggressive profile query', async () => {
    apiRequest.mockResolvedValue({})
    await getRecommendedObfuscation('aggressive')
    expect(apiRequest).toHaveBeenCalledWith(
      '/api/v1/wireguard/amneziawg/recommended?profile=aggressive',
      { method: 'GET' }
    )
  })

  it('getRecommendedObfuscation ignores unknown profile (no query)', async () => {
    apiRequest.mockResolvedValue({})
    await getRecommendedObfuscation('default')
    expect(apiRequest).toHaveBeenCalledWith('/api/v1/wireguard/amneziawg/recommended', { method: 'GET' })
  })

  it('propagates apiRequest errors', async () => {
    apiRequest.mockRejectedValue(new Error('boom'))
    await expect(getInterfaces()).rejects.toThrow('boom')
  })
})

describe('renameInterfaceIfChanged', () => {
  beforeEach(() => { apiRequest.mockReset(); apiRequest.mockResolvedValue({}) })

  it('posts a rename when the name changed', async () => {
    expect(await renameInterfaceIfChanged(7, 'wg0', ' wgNew ')).toBe(true)
    expect(apiRequest).toHaveBeenCalledWith('/api/v1/interfaces/7/rename', { method: 'POST', data: { new_name: 'wgNew' } })
  })

  it('does nothing when the name is unchanged or empty', async () => {
    expect(await renameInterfaceIfChanged(7, 'wg0', 'wg0')).toBe(false)
    expect(await renameInterfaceIfChanged(7, 'wg0', '')).toBe(false)
    expect(apiRequest).not.toHaveBeenCalled()
  })
})

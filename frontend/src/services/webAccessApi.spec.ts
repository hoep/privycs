// @vitest-environment node
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'

// Mock the app-local API boundary only. webAccessApi imports { apiRequest } from '@/config/api'.
vi.mock('@/config/api', () => ({
  apiRequest: vi.fn()
}))

import { apiRequest } from '@/config/api'
import * as api from './webAccessApi'

const BASE = '/api/v1/web-access'
const mockApiRequest = vi.mocked(apiRequest)

describe('webAccessApi', () => {
  beforeEach(() => {
    mockApiRequest.mockReset()
  })

  afterEach(() => {
    vi.clearAllMocks()
  })

  describe('resources', () => {
    it('getResources passes search and status params and unwraps resources', async () => {
      mockApiRequest.mockResolvedValue({ resources: [{ id: 1 }] })
      const res = await api.getResources('nginx', 'healthy')
      expect(mockApiRequest).toHaveBeenCalledWith(`${BASE}/resources`, {
        params: { search: 'nginx', status: 'healthy' }
      })
      expect(res).toEqual([{ id: 1 }])
    })

    it('getResources omits empty filters and defaults to [] when no resources', async () => {
      mockApiRequest.mockResolvedValue({})
      const res = await api.getResources()
      expect(mockApiRequest).toHaveBeenCalledWith(`${BASE}/resources`, { params: {} })
      expect(res).toEqual([])
    })

    it('getResource unwraps response.resource', async () => {
      mockApiRequest.mockResolvedValue({ resource: { id: 7, name: 'app' } })
      const res = await api.getResource(7)
      expect(mockApiRequest).toHaveBeenCalledWith(`${BASE}/resources/7`)
      expect(res).toEqual({ id: 7, name: 'app' })
    })

    it('createResource POSTs a JSON body and unwraps resource', async () => {
      mockApiRequest.mockResolvedValue({ resource: { id: 9 } })
      const res = await api.createResource({ name: 'svc', subdomain: 'svc' })
      expect(mockApiRequest).toHaveBeenCalledWith(`${BASE}/resources`, {
        method: 'POST',
        body: JSON.stringify({ name: 'svc', subdomain: 'svc' })
      })
      expect(res).toEqual({ id: 9 })
    })

    it('updateResource PUTs to the id route', async () => {
      mockApiRequest.mockResolvedValue({ resource: { id: 3, name: 'updated' } })
      const res = await api.updateResource(3, { name: 'updated' })
      expect(mockApiRequest).toHaveBeenCalledWith(`${BASE}/resources/3`, {
        method: 'PUT',
        body: JSON.stringify({ name: 'updated' })
      })
      expect(res).toEqual({ id: 3, name: 'updated' })
    })

    it('deleteResource DELETEs the id route', async () => {
      mockApiRequest.mockResolvedValue({})
      await api.deleteResource(5)
      expect(mockApiRequest).toHaveBeenCalledWith(`${BASE}/resources/5`, { method: 'DELETE' })
    })

    it('triggerHealthCheck returns the health_status field', async () => {
      mockApiRequest.mockResolvedValue({ health_status: 'unhealthy' })
      const res = await api.triggerHealthCheck(2)
      expect(mockApiRequest).toHaveBeenCalledWith(`${BASE}/resources/2/health-check`, { method: 'POST' })
      expect(res).toBe('unhealthy')
    })

    it('getStats unwraps response.stats', async () => {
      mockApiRequest.mockResolvedValue({ stats: { total: 4, active: 2, healthy: 2, unhealthy: 0 } })
      const res = await api.getStats()
      expect(res).toEqual({ total: 4, active: 2, healthy: 2, unhealthy: 0 })
    })
  })

  describe('domains', () => {
    it('getDomains defaults to [] when absent', async () => {
      mockApiRequest.mockResolvedValue({})
      expect(await api.getDomains()).toEqual([])
    })

    it('createDomain sends base_domain and explicit auto_renew', async () => {
      mockApiRequest.mockResolvedValue({ domain: { id: 1 } })
      await api.createDomain('example.com', false)
      expect(mockApiRequest).toHaveBeenCalledWith(`${BASE}/domains`, {
        method: 'POST',
        body: JSON.stringify({ base_domain: 'example.com', auto_renew: false })
      })
    })

    it('createDomain defaults auto_renew to true', async () => {
      mockApiRequest.mockResolvedValue({ domain: { id: 1 } })
      await api.createDomain('example.com')
      expect(mockApiRequest).toHaveBeenCalledWith(`${BASE}/domains`, {
        method: 'POST',
        body: JSON.stringify({ base_domain: 'example.com', auto_renew: true })
      })
    })

    it('generateCert reshapes cert/key/expiry from the response', async () => {
      mockApiRequest.mockResolvedValue({ cert_path: '/c', key_path: '/k', expiry: '2030', extra: 'x' })
      const res = await api.generateCert(8)
      expect(mockApiRequest).toHaveBeenCalledWith(`${BASE}/domains/8/generate-cert`, { method: 'POST' })
      expect(res).toEqual({ cert_path: '/c', key_path: '/k', expiry: '2030' })
    })

    it('checkDNSStatus defaults records to [] and forwards dns_status', async () => {
      mockApiRequest.mockResolvedValue({ dns_status: 'ok' })
      const res = await api.checkDNSStatus(2)
      expect(res).toEqual({ dns_status: 'ok', records: [] })
    })

    it('removeDNS defaults removed to 0', async () => {
      mockApiRequest.mockResolvedValue({})
      const res = await api.removeDNS(2)
      expect(mockApiRequest).toHaveBeenCalledWith(`${BASE}/domains/2/remove-dns`, { method: 'DELETE' })
      expect(res).toEqual({ removed: 0 })
    })

    it('getHealthHistory stringifies the limit param', async () => {
      mockApiRequest.mockResolvedValue({ history: [{ time: 't' }] })
      const res = await api.getHealthHistory(4, 10)
      expect(mockApiRequest).toHaveBeenCalledWith(`${BASE}/resources/4/health-history`, {
        params: { limit: '10' }
      })
      expect(res).toEqual([{ time: 't' }])
    })
  })
})

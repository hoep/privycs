import { describe, it, expect, vi, beforeEach } from 'vitest'
import {
  listIPSecTemplates,
  getIPSecTemplate,
  createIPSecTemplate,
  updateIPSecTemplate,
  deleteIPSecTemplate,
  listTemplatesByInterface,
  TEMPLATE_TYPES,
  AUTH_METHODS,
  DEFAULT_TEMPLATE
} from './ipsecTemplatesApi'

// ipsecTemplatesApi.js imports apiRequest from '@/config/api' (no extension).
vi.mock('@/config/api', () => ({
  apiRequest: vi.fn()
}))

import { apiRequest } from '@/config/api'

const BASE_URL = '/api/v1/ipsec/templates'

describe('ipsecTemplatesApi', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  describe('listIPSecTemplates', () => {
    it('GETs the templates base url and returns the response', async () => {
      const response = { templates: [{ id: 1 }], count: 1 }
      apiRequest.mockResolvedValue(response)

      const result = await listIPSecTemplates()

      expect(apiRequest).toHaveBeenCalledWith(BASE_URL)
      expect(result).toEqual(response)
    })

    it('propagates errors', async () => {
      apiRequest.mockRejectedValue(new Error('fail'))
      await expect(listIPSecTemplates()).rejects.toThrow('fail')
    })
  })

  describe('getIPSecTemplate', () => {
    it('GETs a single template by id', async () => {
      apiRequest.mockResolvedValue({ id: 7 })
      await getIPSecTemplate(7)
      expect(apiRequest).toHaveBeenCalledWith(`${BASE_URL}/7`)
    })
  })

  describe('createIPSecTemplate', () => {
    it('POSTs JSON-stringified body', async () => {
      const data = { template_name: 'site', auth_method: 'psk' }
      apiRequest.mockResolvedValue({ id: 9 })

      await createIPSecTemplate(data)

      expect(apiRequest).toHaveBeenCalledWith(BASE_URL, {
        method: 'POST',
        body: JSON.stringify(data)
      })
    })
  })

  describe('updateIPSecTemplate', () => {
    it('PUTs JSON-stringified body to the template id', async () => {
      const data = { description: 'updated' }
      apiRequest.mockResolvedValue({ id: 3 })

      await updateIPSecTemplate(3, data)

      expect(apiRequest).toHaveBeenCalledWith(`${BASE_URL}/3`, {
        method: 'PUT',
        body: JSON.stringify(data)
      })
    })
  })

  describe('deleteIPSecTemplate', () => {
    it('DELETEs the template id', async () => {
      apiRequest.mockResolvedValue({ success: true })
      await deleteIPSecTemplate(5)
      expect(apiRequest).toHaveBeenCalledWith(`${BASE_URL}/5`, { method: 'DELETE' })
    })
  })

  describe('listTemplatesByInterface', () => {
    it('GETs the interface-scoped templates endpoint', async () => {
      apiRequest.mockResolvedValue({ templates: [], count: 0 })
      await listTemplatesByInterface(42)
      expect(apiRequest).toHaveBeenCalledWith('/api/v1/ipsec/interfaces/42/templates')
    })
  })

  describe('exported constants', () => {
    it('exposes template type and auth method option lists', () => {
      expect(TEMPLATE_TYPES.map(t => t.value)).toContain('site-to-site')
      expect(AUTH_METHODS.map(a => a.value)).toContain('psk')
    })

    it('provides a sane default template shape', () => {
      expect(DEFAULT_TEMPLATE.auth_method).toBe('psk')
      expect(DEFAULT_TEMPLATE.ike_version).toBe(2)
      expect(DEFAULT_TEMPLATE.mode).toBe('tunnel')
    })
  })
})

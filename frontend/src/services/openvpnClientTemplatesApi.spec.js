import { describe, it, expect, vi, beforeEach } from 'vitest'
import {
  listClientTemplates,
  listTemplatesByInterface,
  getClientTemplate,
  createClientTemplate,
  updateClientTemplate,
  deleteClientTemplate,
  generateCCDFromTemplate
} from './openvpnClientTemplatesApi'

// openvpnClientTemplatesApi.js imports apiRequest from '../config/api'.
vi.mock('../config/api', () => ({
  apiRequest: vi.fn()
}))

import { apiRequest } from '../config/api'

describe('openvpnClientTemplatesApi', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  describe('listClientTemplates', () => {
    it('GETs the client-templates list endpoint', async () => {
      apiRequest.mockResolvedValue({ templates: [], count: 0 })

      const result = await listClientTemplates()

      expect(apiRequest).toHaveBeenCalledWith('/api/v1/openvpn/client-templates', { method: 'GET' })
      expect(result).toEqual({ templates: [], count: 0 })
    })

    it('propagates errors', async () => {
      apiRequest.mockRejectedValue(new Error('err'))
      await expect(listClientTemplates()).rejects.toThrow('err')
    })
  })

  describe('listTemplatesByInterface', () => {
    it('GETs templates scoped to the interface id', async () => {
      apiRequest.mockResolvedValue({ templates: [] })
      await listTemplatesByInterface(21)
      expect(apiRequest).toHaveBeenCalledWith('/api/v1/openvpn/interfaces/21/templates', { method: 'GET' })
    })
  })

  describe('getClientTemplate', () => {
    it('GETs a single template by id', async () => {
      apiRequest.mockResolvedValue({ id: 6 })
      await getClientTemplate(6)
      expect(apiRequest).toHaveBeenCalledWith('/api/v1/openvpn/client-templates/6', { method: 'GET' })
    })
  })

  describe('createClientTemplate', () => {
    it('POSTs the template data', async () => {
      const data = { template_name: 'mobile', interface_id: 2, tunnel_type: 'full' }
      apiRequest.mockResolvedValue({ id: 10 })

      await createClientTemplate(data)

      expect(apiRequest).toHaveBeenCalledWith('/api/v1/openvpn/client-templates', {
        method: 'POST',
        data
      })
    })
  })

  describe('updateClientTemplate', () => {
    it('PUTs updates to the template id', async () => {
      const data = { redirect_gateway: true }
      apiRequest.mockResolvedValue({ success: true })

      await updateClientTemplate(10, data)

      expect(apiRequest).toHaveBeenCalledWith('/api/v1/openvpn/client-templates/10', {
        method: 'PUT',
        data
      })
    })
  })

  describe('deleteClientTemplate', () => {
    it('DELETEs the template id', async () => {
      apiRequest.mockResolvedValue({ success: true })
      await deleteClientTemplate(10)
      expect(apiRequest).toHaveBeenCalledWith('/api/v1/openvpn/client-templates/10', { method: 'DELETE' })
    })
  })

  describe('generateCCDFromTemplate', () => {
    it('GETs the ccd sub-resource for the template', async () => {
      apiRequest.mockResolvedValue({ ccd: 'iroute 10.0.0.0 255.255.255.0' })
      await generateCCDFromTemplate(10)
      expect(apiRequest).toHaveBeenCalledWith('/api/v1/openvpn/client-templates/10/ccd', { method: 'GET' })
    })
  })
})

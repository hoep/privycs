import { describe, it, expect, vi, beforeEach } from 'vitest'
import {
  listGroups,
  listAllGroups,
  getGroup,
  createGroup,
  updateGroup,
  deleteGroup,
  addRule,
  removeRule,
  syncGroup,
  testGroup,
  copyGroupToAgent,
  syncLearnedIPs,
  getPresets,
  createFromPreset,
  listTemplates,
  getTemplate,
  createTemplate,
  updateTemplate,
  deleteTemplate,
  addTemplateDomain,
  removeTemplateDomain,
  listDohProviders,
  createDohProvider,
  updateDohProvider,
  deleteDohProvider,
  resetDohProviders
} from './domainRoutingApi'

// domainRoutingApi.js imports apiRequest from '../config/api'.
vi.mock('../config/api', () => ({
  apiRequest: vi.fn()
}))

import { apiRequest } from '../config/api'

const BASE = '/api/v1/domain-routing'

describe('domainRoutingApi', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    apiRequest.mockResolvedValue({ ok: true })
  })

  describe('groups', () => {
    it('listGroups GETs the per-agent groups endpoint', async () => {
      await listGroups('agent-1')
      expect(apiRequest).toHaveBeenCalledWith(`${BASE}/agents/agent-1/groups`, { method: 'GET' })
    })

    it('listGroups throws when agentId missing', async () => {
      await expect(listGroups()).rejects.toThrow('agent_id is required')
      expect(apiRequest).not.toHaveBeenCalled()
    })

    it('listAllGroups GETs the global groups endpoint', async () => {
      await listAllGroups()
      expect(apiRequest).toHaveBeenCalledWith(`${BASE}/groups`, { method: 'GET' })
    })

    it('getGroup GETs the single group by id', async () => {
      await getGroup(42)
      expect(apiRequest).toHaveBeenCalledWith(`${BASE}/groups/42`, { method: 'GET' })
    })

    it('createGroup POSTs payload to the per-agent endpoint', async () => {
      const data = { group_name: 'streaming', exit_protocol: 'wireguard', exit_id: 1, enabled: true }
      await createGroup('agent-9', data)
      expect(apiRequest).toHaveBeenCalledWith(`${BASE}/agents/agent-9/groups`, { method: 'POST', data })
    })

    it('createGroup throws when agentId missing', async () => {
      await expect(createGroup('', {})).rejects.toThrow('agent_id is required')
    })

    it('updateGroup PUTs payload to the group id', async () => {
      const data = { group_name: 'renamed', enabled: false }
      await updateGroup(5, data)
      expect(apiRequest).toHaveBeenCalledWith(`${BASE}/groups/5`, { method: 'PUT', data })
    })

    it('deleteGroup DELETEs the group id', async () => {
      await deleteGroup(8)
      expect(apiRequest).toHaveBeenCalledWith(`${BASE}/groups/8`, { method: 'DELETE' })
    })
  })

  describe('rules', () => {
    it('addRule POSTs domain_pattern and default rule_type domain', async () => {
      await addRule(3, 'netflix.com')
      expect(apiRequest).toHaveBeenCalledWith(`${BASE}/groups/3/rules`, {
        method: 'POST',
        data: { domain_pattern: 'netflix.com', rule_type: 'domain' }
      })
    })

    it('addRule passes an explicit rule_type', async () => {
      await addRule(3, '10.0.0.0/8', 'ip_range')
      expect(apiRequest).toHaveBeenCalledWith(`${BASE}/groups/3/rules`, {
        method: 'POST',
        data: { domain_pattern: '10.0.0.0/8', rule_type: 'ip_range' }
      })
    })

    it('removeRule DELETEs the rule id', async () => {
      await removeRule(77)
      expect(apiRequest).toHaveBeenCalledWith(`${BASE}/rules/77`, { method: 'DELETE' })
    })
  })

  describe('sync and presets', () => {
    it('syncGroup POSTs to the sync endpoint', async () => {
      await syncGroup(4)
      expect(apiRequest).toHaveBeenCalledWith(`${BASE}/groups/4/sync`, { method: 'POST' })
    })

    it('testGroup POSTs to the test endpoint', async () => {
      await testGroup(4)
      expect(apiRequest).toHaveBeenCalledWith(`${BASE}/groups/4/test`, { method: 'POST' })
    })

    it('copyGroupToAgent POSTs the copy payload', async () => {
      const data = { target_agent_id: 'agent-b', exit_protocol: 'openvpn', exit_id: 2 }
      await copyGroupToAgent(6, data)
      expect(apiRequest).toHaveBeenCalledWith(`${BASE}/groups/6/copy-to-agent`, { method: 'POST', data })
    })

    it('syncLearnedIPs POSTs to the sync-learned endpoint', async () => {
      await syncLearnedIPs(6)
      expect(apiRequest).toHaveBeenCalledWith(`${BASE}/groups/6/sync-learned`, { method: 'POST' })
    })

    it('getPresets GETs the presets endpoint', async () => {
      await getPresets()
      expect(apiRequest).toHaveBeenCalledWith(`${BASE}/presets`, { method: 'GET' })
    })

    it('createFromPreset POSTs to the per-agent from-preset endpoint', async () => {
      const data = { preset: 'netflix', exit_protocol: 'default', exit_id: 0 }
      await createFromPreset('agent-7', data)
      expect(apiRequest).toHaveBeenCalledWith(`${BASE}/agents/agent-7/from-preset`, { method: 'POST', data })
    })

    it('createFromPreset throws when agentId missing', async () => {
      await expect(createFromPreset(undefined, {})).rejects.toThrow('agent_id is required')
    })
  })

  describe('templates', () => {
    it('listTemplates GETs the templates endpoint', async () => {
      await listTemplates()
      expect(apiRequest).toHaveBeenCalledWith(`${BASE}/templates`, { method: 'GET' })
    })

    it('getTemplate GETs a single template', async () => {
      await getTemplate(11)
      expect(apiRequest).toHaveBeenCalledWith(`${BASE}/templates/11`, { method: 'GET' })
    })

    it('createTemplate POSTs the payload', async () => {
      const data = { name: 'mine', display_name: 'Mine', category: 'custom' }
      await createTemplate(data)
      expect(apiRequest).toHaveBeenCalledWith(`${BASE}/templates`, { method: 'POST', data })
    })

    it('updateTemplate PUTs to a template id', async () => {
      const data = { display_name: 'New' }
      await updateTemplate(11, data)
      expect(apiRequest).toHaveBeenCalledWith(`${BASE}/templates/11`, { method: 'PUT', data })
    })

    it('deleteTemplate DELETEs a template id', async () => {
      await deleteTemplate(11)
      expect(apiRequest).toHaveBeenCalledWith(`${BASE}/templates/11`, { method: 'DELETE' })
    })

    it('addTemplateDomain POSTs domain_pattern to a template', async () => {
      await addTemplateDomain(11, 'foo.com')
      expect(apiRequest).toHaveBeenCalledWith(`${BASE}/templates/11/domains`, {
        method: 'POST',
        data: { domain_pattern: 'foo.com' }
      })
    })

    it('removeTemplateDomain DELETEs a template-domain id', async () => {
      await removeTemplateDomain(99)
      expect(apiRequest).toHaveBeenCalledWith(`${BASE}/template-domains/99`, { method: 'DELETE' })
    })
  })

  describe('DoH providers', () => {
    it('listDohProviders GETs the providers endpoint', async () => {
      await listDohProviders()
      expect(apiRequest).toHaveBeenCalledWith(`${BASE}/doh-providers`, { method: 'GET' })
    })

    it('createDohProvider POSTs the payload', async () => {
      const data = { provider_name: 'X', ip_or_cidr: '1.1.1.1', category: 'custom', enabled: true }
      await createDohProvider(data)
      expect(apiRequest).toHaveBeenCalledWith(`${BASE}/doh-providers`, { method: 'POST', data })
    })

    it('updateDohProvider PUTs to a provider id', async () => {
      const data = { enabled: false }
      await updateDohProvider(2, data)
      expect(apiRequest).toHaveBeenCalledWith(`${BASE}/doh-providers/2`, { method: 'PUT', data })
    })

    it('deleteDohProvider DELETEs a provider id', async () => {
      await deleteDohProvider(2)
      expect(apiRequest).toHaveBeenCalledWith(`${BASE}/doh-providers/2`, { method: 'DELETE' })
    })

    it('resetDohProviders POSTs to the reset endpoint', async () => {
      await resetDohProviders()
      expect(apiRequest).toHaveBeenCalledWith(`${BASE}/doh-providers/reset`, { method: 'POST' })
    })
  })

  describe('error propagation', () => {
    it('propagates apiRequest rejections', async () => {
      apiRequest.mockRejectedValue(new Error('upstream failure'))
      await expect(getGroup(1)).rejects.toThrow('upstream failure')
    })
  })
})

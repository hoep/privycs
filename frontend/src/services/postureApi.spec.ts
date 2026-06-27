// @vitest-environment node
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'

vi.mock('@/config/api', () => ({
  apiRequest: vi.fn()
}))

import { apiRequest } from '@/config/api'
import * as api from './postureApi'

const BASE = '/api/v1/posture'
const mockApiRequest = vi.mocked(apiRequest)

describe('postureApi', () => {
  beforeEach(() => {
    mockApiRequest.mockReset()
  })

  afterEach(() => {
    vi.clearAllMocks()
  })

  it('listPolicies unwraps response.policies and defaults to []', async () => {
    mockApiRequest.mockResolvedValueOnce({ policies: [{ id: 1, name: 'p' }] })
    expect(await api.listPolicies()).toEqual([{ id: 1, name: 'p' }])
    expect(mockApiRequest).toHaveBeenCalledWith(`${BASE}/policies`)

    mockApiRequest.mockResolvedValueOnce({})
    expect(await api.listPolicies()).toEqual([])
  })

  it('createPolicy POSTs a JSON body and returns the new id', async () => {
    mockApiRequest.mockResolvedValue({ id: 42 })
    const id = await api.createPolicy({ name: 'strict', action: 'block' })
    expect(mockApiRequest).toHaveBeenCalledWith(`${BASE}/policies`, {
      method: 'POST',
      body: JSON.stringify({ name: 'strict', action: 'block' })
    })
    expect(id).toBe(42)
  })

  it('getPolicy unwraps response.policy', async () => {
    mockApiRequest.mockResolvedValue({ policy: { id: 3, name: 'x' } })
    expect(await api.getPolicy(3)).toEqual({ id: 3, name: 'x' })
    expect(mockApiRequest).toHaveBeenCalledWith(`${BASE}/policies/3`)
  })

  it('updatePolicy PUTs to the id route with a JSON body', async () => {
    mockApiRequest.mockResolvedValue({})
    await api.updatePolicy(5, { enabled: false })
    expect(mockApiRequest).toHaveBeenCalledWith(`${BASE}/policies/5`, {
      method: 'PUT',
      body: JSON.stringify({ enabled: false })
    })
  })

  it('deletePolicy DELETEs the id route', async () => {
    mockApiRequest.mockResolvedValue({})
    await api.deletePolicy(9)
    expect(mockApiRequest).toHaveBeenCalledWith(`${BASE}/policies/9`, { method: 'DELETE' })
  })

  it('listPolicyRules unwraps rules and defaults to []', async () => {
    mockApiRequest.mockResolvedValueOnce({ rules: [{ id: 1 }] })
    expect(await api.listPolicyRules(2)).toEqual([{ id: 1 }])
    expect(mockApiRequest).toHaveBeenCalledWith(`${BASE}/policies/2/rules`)

    mockApiRequest.mockResolvedValueOnce({})
    expect(await api.listPolicyRules(2)).toEqual([])
  })

  it('addPolicyRule POSTs to the nested rules route and returns id', async () => {
    mockApiRequest.mockResolvedValue({ id: 11 })
    const id = await api.addPolicyRule(7, { check_type: 'os', operator: 'eq', expected_value: 'linux' })
    expect(mockApiRequest).toHaveBeenCalledWith(`${BASE}/policies/7/rules`, {
      method: 'POST',
      body: JSON.stringify({ check_type: 'os', operator: 'eq', expected_value: 'linux' })
    })
    expect(id).toBe(11)
  })

  it('deletePolicyRule DELETEs the nested rule route', async () => {
    mockApiRequest.mockResolvedValue({})
    await api.deletePolicyRule(7, 3)
    expect(mockApiRequest).toHaveBeenCalledWith(`${BASE}/policies/7/rules/3`, { method: 'DELETE' })
  })

  it('listReports / getAgentReport / getComplianceSummary unwrap their fields', async () => {
    mockApiRequest.mockResolvedValueOnce({ reports: [{ agent_id: 'a' }] })
    expect(await api.listReports()).toEqual([{ agent_id: 'a' }])

    mockApiRequest.mockResolvedValueOnce({ report: { agent_id: 'a', hostname: 'h' } })
    expect(await api.getAgentReport('a')).toEqual({ agent_id: 'a', hostname: 'h' })
    expect(mockApiRequest).toHaveBeenCalledWith(`${BASE}/reports/a`)

    mockApiRequest.mockResolvedValueOnce({ summary: { compliant: 1, non_compliant: 0, unknown: 0, total: 1 } })
    expect(await api.getComplianceSummary()).toEqual({ compliant: 1, non_compliant: 0, unknown: 0, total: 1 })
  })

  it('triggerPostureCheck POSTs to the check route', async () => {
    mockApiRequest.mockResolvedValue({})
    await api.triggerPostureCheck('agent-1')
    expect(mockApiRequest).toHaveBeenCalledWith(`${BASE}/check/agent-1`, { method: 'POST' })
  })

  it('setPostureInterval PUTs the interval as interval_seconds', async () => {
    mockApiRequest.mockResolvedValue({})
    await api.setPostureInterval(300)
    expect(mockApiRequest).toHaveBeenCalledWith(`${BASE}/config/interval`, {
      method: 'PUT',
      body: JSON.stringify({ interval_seconds: 300 })
    })
  })
})

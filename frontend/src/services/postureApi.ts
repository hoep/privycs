// Posture Policy API Service - Device Compliance Management
import { apiRequest } from '@/config/api'

const BASE = '/api/v1/posture'

// --- Types ---

export interface PosturePolicy {
  id: number
  name: string
  description: string
  action: string
  enabled: boolean
  priority: number
  rule_count?: number
  rules?: PosturePolicyRule[]
  created_at: string
  updated_at: string
}

export interface PosturePolicyRule {
  id: number
  check_type: string
  operator: string
  expected_value: string
  created_at: string
}

export interface PostureReport {
  agent_id: string
  hostname: string
  report_data: Record<string, any>
  compliance_status: string
  violations: PostureViolation[]
  last_checked: string
  history?: PostureHistoryEntry[]
}

export interface PostureViolation {
  policy_id: number
  policy_name: string
  policy_action: string
  check_type: string
  operator: string
  expected_value: string
  actual_value: string
}

export interface PostureHistoryEntry {
  time: string
  compliance_status: string
  violations: PostureViolation[]
}

export interface ComplianceSummary {
  compliant: number
  non_compliant: number
  unknown: number
  total: number
}

// --- Policy API ---

export async function listPolicies(): Promise<PosturePolicy[]> {
  const response = await apiRequest(`${BASE}/policies`)
  return response.policies || []
}

export async function createPolicy(policy: Partial<PosturePolicy>): Promise<number> {
  const response = await apiRequest(`${BASE}/policies`, {
    method: 'POST',
    body: JSON.stringify(policy)
  })
  return response.id
}

export async function getPolicy(id: number): Promise<PosturePolicy> {
  const response = await apiRequest(`${BASE}/policies/${id}`)
  return response.policy
}

export async function updatePolicy(id: number, policy: Partial<PosturePolicy>): Promise<void> {
  await apiRequest(`${BASE}/policies/${id}`, {
    method: 'PUT',
    body: JSON.stringify(policy)
  })
}

export async function deletePolicy(id: number): Promise<void> {
  await apiRequest(`${BASE}/policies/${id}`, { method: 'DELETE' })
}

// --- Rule API ---

export async function listPolicyRules(policyId: number): Promise<PosturePolicyRule[]> {
  const response = await apiRequest(`${BASE}/policies/${policyId}/rules`)
  return response.rules || []
}

export async function addPolicyRule(policyId: number, rule: Partial<PosturePolicyRule>): Promise<number> {
  const response = await apiRequest(`${BASE}/policies/${policyId}/rules`, {
    method: 'POST',
    body: JSON.stringify(rule)
  })
  return response.id
}

// replacePolicyRules sets all rules of a policy in one transaction. Deleting
// and re-adding them one request at a time left a policy without rules when
// a request failed half-way.
export async function replacePolicyRules(policyId: number, rules: Partial<PosturePolicyRule>[]): Promise<void> {
  await apiRequest(`${BASE}/policies/${policyId}/rules`, {
    method: 'PUT',
    body: JSON.stringify({ rules })
  })
}

export async function deletePolicyRule(policyId: number, ruleId: number): Promise<void> {
  await apiRequest(`${BASE}/policies/${policyId}/rules/${ruleId}`, { method: 'DELETE' })
}

// --- Report API ---

export async function listReports(): Promise<PostureReport[]> {
  const response = await apiRequest(`${BASE}/reports`)
  return response.reports || []
}

export async function getAgentReport(agentId: string): Promise<PostureReport> {
  const response = await apiRequest(`${BASE}/reports/${agentId}`)
  return response.report
}

// --- Compliance API ---

export async function getComplianceSummary(): Promise<ComplianceSummary> {
  const response = await apiRequest(`${BASE}/compliance/summary`)
  return response.summary
}

// --- Manual Check + Config ---

export async function triggerPostureCheck(agentId: string): Promise<void> {
  await apiRequest(`${BASE}/check/${agentId}`, { method: 'POST' })
}

export async function getPostureInterval(): Promise<number> {
  const response = await apiRequest(`${BASE}/config/interval`)
  return response.interval
}

export async function setPostureInterval(intervalSeconds: number): Promise<void> {
  await apiRequest(`${BASE}/config/interval`, {
    method: 'PUT',
    body: JSON.stringify({ interval_seconds: intervalSeconds })
  })
}

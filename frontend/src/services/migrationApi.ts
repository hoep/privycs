import { apiRequest } from '@/config/api'

export interface MigrationRequest {
  source_agent_id: string
  target_agent_id: string
  protocol: string
  interface_id: number
  mode: 'clone' | 'move'
  name_override?: string
  port_override?: number
  address_override?: string
  ipv6_address_override?: string
  regenerate_keys?: boolean
  include_overlay_providers?: boolean
  include_connect_clients?: boolean
  include_enrollment_tokens?: boolean
  target_overlay_provider_id?: number
}

export interface MigrationPreview {
  interface: {
    name: string
    role: string
    protocol: string
    current_port: number
  }
  target_port: number
  suggested_name: string
  peers_count: number
  connect_clients_count: number
  overlay_providers_count: number
  enrollment_tokens_count: number
  pki_items_count: number
  conflicts: { type: string; message: string }[]
  warnings: string[]
  estimated_steps: number
}

export interface MigrationJob {
  id: string
  source_agent_id: string
  target_agent_id: string
  protocol: string
  source_interface_id: number
  target_interface_id: number | null
  migration_mode: string
  status: string
  progress: number
  progress_detail: string
  error_message: string
  items_total: number
  items_completed: number
  created_by: string
  created_at: string
  started_at: string | null
  completed_at: string | null
}

export async function previewMigration(req: MigrationRequest): Promise<{ success: boolean; preview: MigrationPreview }> {
  return apiRequest('/api/v1/admin/migrate/preview', { method: 'POST', data: req })
}

export async function executeMigration(req: MigrationRequest): Promise<{ success: boolean; job: MigrationJob }> {
  return apiRequest('/api/v1/admin/migrate/execute', { method: 'POST', data: req })
}

export async function getMigrationJobs(): Promise<{ success: boolean; jobs: MigrationJob[] }> {
  return apiRequest('/api/v1/admin/migrate/jobs')
}

export async function getMigrationJobStatus(jobId: string): Promise<{ success: boolean; job: MigrationJob }> {
  return apiRequest(`/api/v1/admin/migrate/jobs/${jobId}`)
}

export async function rollbackMigration(jobId: string): Promise<{ success: boolean; message: string }> {
  return apiRequest(`/api/v1/admin/migrate/jobs/${jobId}/rollback`, { method: 'POST' })
}

export async function cancelMigration(jobId: string): Promise<{ success: boolean; message: string }> {
  return apiRequest(`/api/v1/admin/migrate/jobs/${jobId}`, { method: 'DELETE' })
}

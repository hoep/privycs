import { apiRequest } from '@/config/api'

export interface PeerCloneMoveRequest {
  peer_ids: number[]
  target_interface_id: number
  mode: 'clone' | 'move'
  protocol?: 'wireguard' | 'openvpn' | 'ipsec'
  allow_reassign?: boolean
}

export interface PeerCloneMovePreviewItem {
  peer_id: number
  peer_name: string
  source_ip: string
  target_ip: string
  status: 'ok' | 'ip_conflict' | 'reassigned' | 'error'
  error?: string
  source_agent: string
  target_agent: string
}

export interface PeerCloneMovePreview {
  mode: string
  target_interface: string
  target_agent: string
  allow_reassign: boolean
  peers: PeerCloneMovePreviewItem[]
}

export interface PeerCloneMoveResultItem {
  source_peer_id: number
  new_peer_id?: number
  peer_name: string
  source_ip: string
  target_ip: string
  status: 'ok' | 'ip_conflict' | 'error'
  error?: string
}

export interface PeerCloneMoveResponse {
  mode: string
  results: PeerCloneMoveResultItem[]
  summary: {
    total: number
    success: number
    failed: number
  }
}

export async function previewPeerCloneMove(req: PeerCloneMoveRequest): Promise<PeerCloneMovePreview> {
  return apiRequest('/api/v1/peers/clone-move/preview', { method: 'POST', data: req })
}

export async function executePeerCloneMove(req: PeerCloneMoveRequest): Promise<PeerCloneMoveResponse> {
  return apiRequest('/api/v1/peers/clone-move/execute', { method: 'POST', data: req })
}

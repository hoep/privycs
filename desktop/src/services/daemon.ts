// ============================================================================
// Daemon Service — communicates with privycs-connect daemon via Tauri IPC
// ============================================================================

import { invoke } from '@tauri-apps/api/core'

export interface DaemonStatus {
  version: string
  enrolled: boolean
  gateway_url?: string
  agent_id?: string
  peer_id?: number
  active_protocol: string
  available_protocols: string[]
  connection: ConnectionStatus
  kill_switch_enabled: boolean
  auto_connect_enabled: boolean
}

export interface ConnectionStatus {
  connected: boolean
  protocol: string
  server_address?: string
  local_address?: string
  bytes_rx: number
  bytes_tx: number
  connected_at?: string
  last_handshake?: string
  latency_ms?: number
  error?: string
}

export interface AutoConnectConfig {
  enabled: boolean
  on_app_start: boolean
  on_untrusted_wifi: boolean
  on_cellular: boolean
  on_ethernet: boolean
  trusted_ssids: string[]
  reconnect_on_drop: boolean
  reconnect_delay_ms: number
}

export interface GatewayInfo {
  agent_id: string
  name: string
  fqdn?: string
  ipv4?: string
  country_code?: string
  protocols: string[]
  latency_ms?: number
  is_connected: boolean
}

export const daemon = {
  async getStatus(): Promise<DaemonStatus> {
    return await invoke('daemon_status')
  },

  async connect(protocol?: string): Promise<ConnectionStatus> {
    return await invoke('vpn_connect', { protocol })
  },

  async disconnect(): Promise<void> {
    await invoke('vpn_disconnect')
  },

  async setProtocol(protocol: string): Promise<void> {
    await invoke('set_protocol', { protocol })
  },

  async enroll(gatewayUrl: string, token: string): Promise<any> {
    return await invoke('enroll', { gatewayUrl, token })
  },

  async unenroll(): Promise<void> {
    await invoke('unenroll')
  },

  async setKillSwitch(enabled: boolean): Promise<void> {
    await invoke('set_kill_switch', { enabled })
  },

  async setAutoConnect(config: AutoConnectConfig): Promise<void> {
    await invoke('set_auto_connect', { config })
  },

  async getLogs(): Promise<string[]> {
    return await invoke('get_logs')
  },

  async getGateways(): Promise<GatewayInfo[]> {
    return await invoke('get_gateways')
  },
}

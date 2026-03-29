// ============================================================================
// VPN Service — direct Tauri invoke calls (no daemon)
// ============================================================================

import { invoke } from '@tauri-apps/api/core'

export interface VpnStatus {
  connected: boolean
  tunnel_name: string
  config_loaded: boolean
  config_filename: string
  endpoint: string
  address: string
  dns: string
  allowed_ips: string
  transfer_rx: string
  transfer_tx: string
  last_handshake: string
  wireguard_installed: boolean
}

export const vpn = {
  async getStatus(): Promise<VpnStatus> {
    return await invoke('vpn_status')
  },

  async connect(): Promise<string> {
    return await invoke('vpn_connect')
  },

  async disconnect(): Promise<string> {
    return await invoke('vpn_disconnect')
  },

  async importConfig(content: string, filename: string): Promise<string> {
    return await invoke('import_config', { content, filename })
  },

  async clearConfig(): Promise<string> {
    return await invoke('clear_config')
  },

  async readDroppedFile(path: string): Promise<string> {
    return await invoke('read_dropped_file', { path })
  },
}

// ============================================================================
// Daemon Service — communicates with privycs-connect daemon via Tauri IPC
// ============================================================================

// Safe invoke wrapper — returns null if Tauri runtime is not available
// (e.g., running in browser during dev, or Tauri not yet initialized)
async function safeInvoke<T>(cmd: string, args?: Record<string, unknown>): Promise<T> {
  try {
    const { invoke } = await import('@tauri-apps/api/core')
    return await invoke<T>(cmd, args)
  } catch (e: any) {
    console.warn(`Tauri invoke '${cmd}' failed:`, e?.message || e)
    throw e
  }
}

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
    return await safeInvoke('daemon_status')
  },

  async connect(protocol?: string): Promise<ConnectionStatus> {
    return await safeInvoke('vpn_connect', { protocol })
  },

  async disconnect(): Promise<void> {
    await safeInvoke('vpn_disconnect')
  },

  async setProtocol(protocol: string): Promise<void> {
    await safeInvoke('set_protocol', { protocol })
  },

  async enroll(gatewayUrl: string, token: string): Promise<any> {
    return await safeInvoke('enroll', { gatewayUrl, token })
  },

  async unenroll(): Promise<void> {
    await safeInvoke('unenroll')
  },

  async setKillSwitch(enabled: boolean): Promise<void> {
    await safeInvoke('set_kill_switch', { enabled })
  },

  async setAutoConnect(config: AutoConnectConfig): Promise<void> {
    await safeInvoke('set_auto_connect', { config })
  },

  async importConfig(protocol: string, content: string, filename: string): Promise<any> {
    return await safeInvoke('import_config', { protocol, content, filename })
  },

  async getLogs(): Promise<string[]> {
    return await safeInvoke('get_logs')
  },

  async getGateways(): Promise<GatewayInfo[]> {
    return await safeInvoke('get_gateways')
  },
}

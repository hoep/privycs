<template>
  <div class="set-pane">
    <div class="pane-h">
      <div class="l">
        <span class="pk">[ SYSTEM ]</span>
        <h2>NAT Traversal</h2>
        <p>STUN/TURN relay server for clients behind restrictive NATs, firewalls, and CGNAT.</p>
      </div>
      <div class="btnbar" style="margin:0">
        <span class="st" :class="status.server_running ? 'active' : ''">
          {{ status.server_running ? 'Running' : 'Stopped' }}
        </span>
        <button @click="loadData" :disabled="loading" class="btn btn-ghost btn-sm">
          <ArrowPathIcon :class="['h-4 w-4', loading && 'animate-spin']" />
          Refresh
        </button>
      </div>
    </div>

    <!-- Loading State -->
    <div v-if="loading" class="scard">
      <div class="scard-b" style="text-align:center;padding:48px 24px">
        <ArrowPathIcon class="mx-auto h-8 w-8 animate-spin" style="color:var(--teal)" />
        <p class="fh" style="margin-top:10px">Loading configuration…</p>
      </div>
    </div>

    <template v-else>
      <!-- STUN Server -->
      <div class="scard">
        <div class="scard-h">
          <span class="ci"><SignalIcon class="h-5 w-5" /></span>
          <div><b>STUN Server</b><div class="sub">Endpoint discovery for NAT type detection (RFC 5389)</div></div>
          <span class="st" :class="config.stun_enabled ? 'active' : ''" style="margin-left:auto">{{ config.stun_enabled ? 'Enabled' : 'Disabled' }}</span>
          <AppSwitch v-model="config.stun_enabled" size="md" />
        </div>
        <div v-if="config.stun_enabled" class="scard-b">
          <div style="max-width:280px">
            <label class="fl">STUN Port</label>
            <NumberInput v-model="config.stun_port" :min="1" :max="65535" :step="1" placeholder="3478" inputClass="w-full" />
            <p class="fh">Standard STUN/TURN shared port (RFC default: 3478)</p>
          </div>
        </div>
      </div>

      <!-- TURN Relay Server -->
      <div class="scard">
        <div class="scard-h">
          <span class="ci"><ArrowsRightLeftIcon class="h-5 w-5" /></span>
          <div><b>TURN Relay Server</b><div class="sub">UDP/TCP relay for clients that cannot connect directly (symmetric NAT, firewalls)</div></div>
          <span class="st" :class="config.turn_enabled ? 'active' : ''" style="margin-left:auto">{{ config.turn_enabled ? 'Enabled' : 'Disabled' }}</span>
          <AppSwitch v-model="config.turn_enabled" size="md" />
        </div>

        <div v-if="config.turn_enabled" class="scard-b">
          <!-- Network Configuration -->
          <h4 class="fl" style="margin-bottom:14px">Network Configuration</h4>
          <div class="sgrid3">
            <div>
              <label class="fl">Relay Port Min</label>
              <NumberInput v-model="config.turn_relay_port_min" :min="1024" :max="65535" :step="1" placeholder="49152" inputClass="w-full" />
            </div>
            <div>
              <label class="fl">Relay Port Max</label>
              <NumberInput v-model="config.turn_relay_port_max" :min="1024" :max="65535" :step="1" placeholder="65535" inputClass="w-full" />
            </div>
            <div>
              <label class="fl">External IP</label>
              <input type="text" v-model="config.turn_external_ip" class="inp mono" placeholder="Auto-detect" />
              <p class="fh">Public IP for relay addresses (auto-detected if empty)</p>
            </div>
          </div>

          <!-- TURNS (TLS) Sub-Section -->
          <div class="setrow" style="margin-top:18px;border-top:1px solid var(--line);padding-top:16px">
            <div style="display:flex;align-items:center;gap:12px">
              <LockClosedIcon class="h-5 w-5" style="color:var(--fg-3)" />
              <div>
                <div class="t">TURNS (TLS Encryption)</div>
                <div class="d">Encrypt TURN traffic to bypass deep packet inspection</div>
              </div>
            </div>
            <AppSwitch v-model="config.turn_tls_enabled" size="md" />
          </div>
          <div v-if="config.turn_tls_enabled" class="sgrid2" style="margin-top:14px">
            <div>
              <label class="fl">TLS Hostname</label>
              <input type="text" v-model="config.turn_tls_hostname" class="inp mono" placeholder="turn.example.com" autocomplete="off" />
              <p class="fh">Must resolve to this gateway and have a Let's Encrypt certificate on the SSL page (its own or a wildcard).</p>
            </div>
            <div>
              <label class="fl">TURNS Port</label>
              <NumberInput v-model="config.turn_tls_port" :min="1" :max="65535" :step="1" placeholder="5349" inputClass="w-full" />
              <p class="fh">TCP. Must be reachable from the internet.</p>
            </div>
          </div>

          <!-- Limits & Credentials -->
          <h4 class="fl" style="margin:22px 0 14px">Limits &amp; Credentials</h4>
          <div class="sgrid2">
            <div>
              <label class="fl">Max Allocations</label>
              <NumberInput v-model="config.turn_max_allocations" :min="1" :max="10000" :step="10" inputClass="w-full" />
              <p class="fh">Maximum concurrent relay sessions, across all users</p>
            </div>
            <div>
              <label class="fl">Credential TTL</label>
              <NumberInput v-model="config.turn_credential_ttl_seconds" :min="300" :max="604800" :step="3600" suffix="sec" inputClass="w-full" />
              <p class="fh">How long TURN credentials remain valid</p>
            </div>
          </div>

          <!-- Realm -->
          <div style="max-width:420px;margin-top:18px">
            <label class="fl">Realm</label>
            <input type="text" v-model="config.turn_realm" class="inp mono" placeholder="privycs" />
            <p class="fh">TURN realm identifier ("privycs" if empty)</p>
          </div>
        </div>
      </div>

      <!-- Save Button -->
      <div class="btnbar" style="justify-content:flex-end">
        <button @click="saveConfig" :disabled="saving" class="btn btn-primary btn-sm">
          <ArrowPathIcon v-if="saving" class="animate-spin h-4 w-4" />
          <CheckIcon v-else class="h-4 w-4" />
          {{ saving ? 'Saving…' : 'Save Configuration' }}
        </button>
      </div>

      <!-- Server Status & Sessions -->
      <div class="scard">
        <div class="scard-h">
          <span class="ci"><ChartBarIcon class="h-5 w-5" /></span>
          <div><b>Server Status</b><div class="sub">Real-time STUN/TURN server metrics and active relay sessions</div></div>
        </div>

        <div class="scard-b">
          <!-- Stat Tiles -->
          <div class="stiles" style="margin-bottom:20px">
            <div class="stile">
              <div class="l">Active Sessions</div>
              <div class="v">{{ status.active_allocations || 0 }}</div>
            </div>
            <div class="stile">
              <div class="l">Total Relayed</div>
              <div class="v sm">{{ formatBytes(status.total_bytes_relayed || 0) }}</div>
            </div>
            <div class="stile">
              <div class="l">Listen Address</div>
              <div class="v xs mono">{{ status.listen_address || '-' }}</div>
            </div>
            <div class="stile" v-if="config.turn_tls_enabled">
              <div class="l">TURNS (TLS)</div>
              <div class="v xs mono">{{ status.tls_running ? status.tls_address : 'not running' }}</div>
            </div>
            <div class="stile">
              <div class="l">Uptime</div>
              <div class="v sm">{{ formatUptime(status.uptime_seconds || 0) }}</div>
            </div>
          </div>

          <div v-if="config.turn_tls_enabled && status.tls_error" class="text-sm text-warning-700 bg-warning-50 dark:bg-warning-900/20 border border-warning-200 dark:border-warning-800 rounded-lg p-3" style="margin-bottom:16px">
            TURN over TLS is not running: {{ status.tls_error }}
          </div>

          <!-- Active Sessions Table -->
          <div v-if="sessions.length > 0">
            <h4 class="fl" style="margin-bottom:12px">Active Relay Sessions</h4>
            <div class="overflow-x-auto rounded-xl border" style="border-color:var(--line)">
              <table class="stbl min-w-full">
                <thead>
                  <tr>
                    <th v-for="h in ['Client','Agent','Protocol','NAT Type','Method','Traffic','Duration']" :key="h">{{ h }}</th>
                    <th class="r">Action</th>
                  </tr>
                </thead>
                <tbody>
                  <tr v-for="s in sessions" :key="s.id">
                    <td class="mono" style="white-space:nowrap">{{ s.client_ip }}:{{ s.client_port }}</td>
                    <td style="white-space:nowrap">{{ s.agent_id }}</td>
                    <td style="white-space:nowrap">{{ s.protocol || '-' }}</td>
                    <td style="white-space:nowrap"><span :class="natTypeBadgeClass(s.nat_type)">{{ formatNATType(s.nat_type) }}</span></td>
                    <td style="white-space:nowrap"><span :class="methodBadgeClass(s.connection_method)">{{ formatMethod(s.connection_method) }}</span></td>
                    <td class="mono" style="white-space:nowrap">{{ formatBytes(s.bytes_relayed_rx + s.bytes_relayed_tx) }}</td>
                    <td class="dim" style="white-space:nowrap">{{ formatDuration(s.started_at) }}</td>
                    <td class="r" style="white-space:nowrap">
                      <button @click="closeSession(s.id)" class="btn btn-ghost btn-sm" style="color:var(--danger-fg)">
                        <XMarkIcon class="h-3.5 w-3.5" /> Close
                      </button>
                    </td>
                  </tr>
                </tbody>
              </table>
              <div class="px-4 py-3" style="border-top:1px solid var(--line)">
                <span class="fh">{{ sessions.length }} item(s)</span>
              </div>
            </div>
          </div>
          <div v-else style="text-align:center;padding:32px 0">
            <SignalSlashIcon class="mx-auto h-8 w-8" style="color:var(--fg-4)" />
            <p class="fh" style="margin-top:8px">No active relay sessions</p>
          </div>
        </div>
      </div>
    </template>
  </div>
</template>

<script setup>
import { tr } from '@/i18n'
import { ref, onMounted } from 'vue'
import {
  ArrowPathIcon,
  ArrowsRightLeftIcon,
  ChartBarIcon,
  CheckIcon,
  LockClosedIcon,
  SignalIcon,
  SignalSlashIcon,
  XMarkIcon
} from '@heroicons/vue/24/outline'
import AppSwitch from '@/components/ui/AppSwitch.vue'
import NumberInput from '@/components/ui/NumberInput.vue'
import * as natTraversalApi from '@/services/natTraversalApi'
import { useToast } from '@/composables/useToast'

const { showToast } = useToast()

const loading = ref(true)
const saving = ref(false)
const config = ref({
  stun_enabled: true,
  stun_port: 3478,
  turn_enabled: false,
  turn_relay_port_min: 49152,
  turn_relay_port_max: 65535,
  turn_tls_enabled: false,
  turn_tls_port: 5349,
  turn_external_ip: '',
  turn_realm: '',
  turn_tls_hostname: '',
  turn_max_allocations: 500,
  turn_credential_ttl_seconds: 86400
})
const status = ref({})
const sessions = ref([])

async function loadData() {
  loading.value = true
  try {
    const [cfgData, statusData, sessionsData] = await Promise.all([
      natTraversalApi.getConfig(),
      natTraversalApi.getStatus(),
      natTraversalApi.getSessions()
    ])
    config.value = cfgData
    status.value = statusData
    sessions.value = sessionsData.sessions || []
  } catch (err) {
    console.error('Failed to load NAT traversal data:', err)
    showToast(tr('Failed to load NAT traversal configuration'), 'error')
  } finally {
    loading.value = false
  }
}

async function saveConfig() {
  saving.value = true
  try {
    const result = await natTraversalApi.updateConfig({
      stun_enabled: config.value.stun_enabled,
      stun_port: config.value.stun_port,
      turn_enabled: config.value.turn_enabled,
      turn_relay_port_min: config.value.turn_relay_port_min,
      turn_relay_port_max: config.value.turn_relay_port_max,
      turn_tls_enabled: config.value.turn_tls_enabled,
      turn_tls_port: config.value.turn_tls_port,
      turn_external_ip: config.value.turn_external_ip || null,
      turn_realm: config.value.turn_realm || null,
      turn_tls_hostname: config.value.turn_tls_hostname || '',
      turn_max_allocations: config.value.turn_max_allocations,
      turn_credential_ttl_seconds: config.value.turn_credential_ttl_seconds
    })
    const { warning, ...saved } = result
    config.value = saved
    if (warning) {
      showToast(tr('Saved with a problem'), warning, 'warning')
    } else {
      showToast(tr('NAT traversal configuration saved'), 'success')
    }

    // Refresh status after config change
    const statusData = await natTraversalApi.getStatus()
    status.value = statusData
  } catch (err) {
    console.error('Failed to save config:', err)
    showToast(tr('Failed to save configuration'), err?.message || tr('Unknown error'), 'error')
    // The settings may be saved even when the server could not start.
    try {
      config.value = await natTraversalApi.getConfig()
      status.value = await natTraversalApi.getStatus()
    } catch (reloadErr) {
      console.error('Failed to reload NAT traversal data:', reloadErr)
    }
  } finally {
    saving.value = false
  }
}

async function closeSession(sessionId) {
  try {
    await natTraversalApi.closeSession(sessionId)
    sessions.value = sessions.value.filter(s => s.id !== sessionId)
    showToast(tr('Session closed'), 'success')
  } catch (err) {
    showToast(tr('Failed to close session'), 'error')
  }
}

function formatBytes(bytes) {
  if (!bytes || bytes === 0) return '0 B'
  const units = ['B', 'KB', 'MB', 'GB', 'TB']
  const i = Math.floor(Math.log(bytes) / Math.log(1024))
  return (bytes / Math.pow(1024, i)).toFixed(1) + ' ' + units[i]
}

function formatUptime(seconds) {
  if (!seconds) return '-'
  const d = Math.floor(seconds / 86400)
  const h = Math.floor((seconds % 86400) / 3600)
  const m = Math.floor((seconds % 3600) / 60)
  if (d > 0) return `${d}d ${h}h`
  if (h > 0) return `${h}h ${m}m`
  return `${m}m`
}

function formatDuration(startedAt) {
  if (!startedAt) return '-'
  const ms = Date.now() - new Date(startedAt).getTime()
  const minutes = Math.floor(ms / 60000)
  if (minutes < 60) return tr('{0}m ago', [minutes])
  const hours = Math.floor(minutes / 60)
  return tr('{0}h {1}m ago', [hours, minutes % 60])
}

function formatNATType(type) {
  const labels = {
    full_cone: tr('Full Cone'),
    restricted_cone: tr('Restricted'),
    port_restricted: tr('Port Restricted'),
    symmetric: tr('Symmetric')
  }
  return labels[type] || tr('Unknown')
}

function formatMethod(method) {
  const labels = {
    direct: tr('Direct'),
    stun_assisted: tr('STUN'),
    turn_relay: tr('TURN Relay'),
    tcp_tunnel: tr('TCP Tunnel')
  }
  return labels[method] || method || '-'
}

function natTypeBadgeClass(type) {
  const base = 'inline-flex items-center rounded-full px-2 py-0.5 text-xs font-medium ring-1 ring-inset'
  switch (type) {
    case 'full_cone': return `${base} bg-success-50 text-success-700 ring-success-600/20 dark:bg-success-400/10 dark:text-success-400 dark:ring-success-400/30`
    case 'restricted_cone': return `${base} bg-info-50 text-info-700 ring-info-600/20 dark:bg-info-400/10 dark:text-info-400 dark:ring-info-400/30`
    case 'port_restricted': return `${base} bg-warning-50 text-warning-700 ring-warning-600/20 dark:bg-warning-400/10 dark:text-warning-400 dark:ring-warning-400/30`
    case 'symmetric': return `${base} bg-error-50 text-error-700 ring-error-600/20 dark:bg-error-400/10 dark:text-error-400 dark:ring-error-400/30`
    default: return `${base} bg-surface-secondary text-text-tertiary ring-border`
  }
}

function methodBadgeClass(method) {
  const base = 'inline-flex items-center rounded-full px-2 py-0.5 text-xs font-medium ring-1 ring-inset'
  switch (method) {
    case 'direct': return `${base} bg-success-50 text-success-700 ring-success-600/20 dark:bg-success-400/10 dark:text-success-400 dark:ring-success-400/30`
    case 'stun_assisted': return `${base} bg-info-50 text-info-700 ring-info-600/20 dark:bg-info-400/10 dark:text-info-400 dark:ring-info-400/30`
    case 'turn_relay': return `${base} bg-warning-50 text-warning-700 ring-warning-600/20 dark:bg-warning-400/10 dark:text-warning-400 dark:ring-warning-400/30`
    case 'tcp_tunnel': return `${base} bg-error-50 text-error-700 ring-error-600/20 dark:bg-error-400/10 dark:text-error-400 dark:ring-error-400/30`
    default: return `${base} bg-surface-secondary text-text-tertiary ring-border`
  }
}

onMounted(() => {
  loadData()
})
</script>

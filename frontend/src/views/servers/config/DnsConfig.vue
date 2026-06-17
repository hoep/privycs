<template>
  <div>
    <!-- Header -->
    <div class="sec-head" style="display:flex;align-items:flex-start;justify-content:space-between;gap:16px">
      <div>
        <h2>DNS Configuration</h2>
        <p>Configure CoreDNS resolver settings for this site. Changes are automatically synced to the agent.</p>
      </div>
      <div style="display:flex;align-items:center;gap:12px;flex:none">
        <!-- Sync Status Badge -->
        <span class="dx-live" :class="'cfg-sync-' + config.sync_status">
          <span class="pdot"></span>
          {{ getSyncStatusLabel(config.sync_status) }} · v{{ config.config_version }}
        </span>
        <!-- Sync Button -->
        <button
          @click="forceSync"
          :disabled="isSyncing"
          class="btn btn-primary btn-sm"
        >
          <ArrowPathIcon :class="['h-4 w-4', isSyncing ? 'animate-spin' : '']" />
          {{ isSyncing ? 'Syncing...' : 'Force Sync' }}
        </button>
      </div>
    </div>

    <!-- Loading State -->
    <div v-if="isLoading" class="flex items-center justify-center py-12">
      <div class="animate-spin rounded-full h-8 w-8 border-2 border-[color:var(--teal)] border-t-transparent"></div>
    </div>

    <!-- Content -->
    <div v-else>

      <!-- VPN Client DNS Server Mode -->
      <div class="pnl">
        <div class="pnl-h">
          <span class="pi"><GlobeAltIcon /></span>
          <div class="pt">
            <b>VPN Client DNS Server</b>
            <span>Choose which DNS server VPN clients (WireGuard, OpenVPN, IPSec) will use</span>
          </div>
          <div class="ph-act">
            <span class="dx-live"><span class="pdot"></span> {{ getSyncStatusLabel(config.sync_status) }} v{{ config.config_version }}</span>
          </div>
        </div>
        <div class="pnl-b">
          <!-- Mode Selection -->
          <div class="row2">
            <div
              class="rcard"
              :class="{ on: dnsServerMode === 'privycs' }"
              @click="dnsServerMode = 'privycs'"
            >
              <span class="rd"></span>
              <div class="rt">
                <b>Privycs DNS (CoreDNS)</b>
                <span>CoreDNS on this agent handles all VPN client DNS queries. Enables internal domain resolution.</span>
              </div>
            </div>
            <div
              class="rcard"
              :class="{ on: dnsServerMode === 'custom' }"
              @click="dnsServerMode = 'custom'"
            >
              <span class="rd"></span>
              <div class="rt">
                <b>Custom DNS Servers</b>
                <span>Specify custom DNS servers for VPN clients. Internal domain resolution may not work.</span>
              </div>
            </div>
          </div>

          <!-- Privycs mode: resolved DNS server -->
          <div v-if="dnsServerMode === 'privycs'" class="calc" style="margin-top:6px">
            <div class="crow"><span>DNS Server</span><b>{{ dnsIPv4Primary || 'auto-detected' }}</b></div>
          </div>

          <!-- Custom DNS Inputs (only when custom mode) -->
          <div v-if="dnsServerMode === 'custom'" class="row2" style="margin-top:14px">
            <div class="fld">
              <label class="fl">Primary DNS</label>
              <input
                v-model="dnsIPv4Primary"
                type="text"
                placeholder="e.g., 8.8.8.8"
                class="inp mono"
              />
            </div>
            <div class="fld">
              <label class="fl">Secondary DNS</label>
              <input
                v-model="dnsIPv4Secondary"
                type="text"
                placeholder="e.g., 8.8.4.4"
                class="inp mono"
              />
            </div>
          </div>

          <!-- DNS Test Button + Result -->
          <div class="btnrow" style="justify-content:flex-start;align-items:center">
            <button
              @click="runDNSTest"
              :disabled="isTesting || !currentDNSServer"
              class="btn btn-ghost btn-sm"
            >
              <div v-if="isTesting" class="animate-spin rounded-full h-4 w-4 border-2 border-[color:var(--teal)] border-t-transparent"></div>
              <SignalIcon v-else class="h-4 w-4" />
              Test DNS
            </button>
            <!-- Test Result -->
            <div v-if="dnsTestResult" class="flex items-center gap-2" style="font-size:13px">
              <CheckCircleIcon v-if="dnsTestResult.success" class="h-5 w-5" style="color:var(--ok-fg)" />
              <XCircleIcon v-else class="h-5 w-5" style="color:var(--danger-fg)" />
              <span :style="{ color: dnsTestResult.success ? 'var(--ok-fg)' : 'var(--danger-fg)' }">
                <template v-if="dnsTestResult.success">
                  {{ dnsTestResult.result }} ({{ dnsTestResult.latency_ms.toFixed(1) }}ms)
                </template>
                <template v-else>
                  {{ dnsTestResult.error || 'DNS test failed' }}
                </template>
              </span>
            </div>
          </div>
        </div>
      </div>

      <!-- IPv4 Upstream DNS Servers -->
      <div class="pnl">
        <div class="pnl-h">
          <span class="pi"><ServerStackIcon /></span>
          <div class="pt">
            <b>IPv4 Upstream DNS Servers</b>
            <span>IPv4 DNS servers CoreDNS forwards queries to (site-specific)</span>
          </div>
        </div>
        <div class="pnl-b">
          <div v-for="(server, index) in config.upstream_servers" :key="index" class="lpath">
            <input
              v-model="config.upstream_servers[index]"
              type="text"
              placeholder="10.100.10.8"
              class="inp mono"
            />
            <button @click="removeUpstreamServer(index)" class="del" aria-label="Remove server">
              <TrashIcon />
            </button>
          </div>
          <button @click="addUpstreamServer" class="addbtn">
            <PlusIcon />
            Add IPv4 Server
          </button>
        </div>
      </div>

      <!-- IPv6 Upstream DNS Servers -->
      <div class="pnl">
        <div class="pnl-h">
          <span class="pi"><ServerStackIcon /></span>
          <div class="pt">
            <b>IPv6 Upstream DNS Servers</b>
            <span>IPv6 DNS servers for dual-stack DNS resolution</span>
          </div>
        </div>
        <div class="pnl-b">
          <p v-if="config.upstream_servers_ipv6.length === 0" class="note" style="margin-bottom:10px">
            <span class="nb">No IPv6 upstream servers configured. Add servers for dual-stack DNS support.</span>
          </p>
          <div v-for="(server, index) in config.upstream_servers_ipv6" :key="'ipv6-' + index" class="lpath">
            <input
              v-model="config.upstream_servers_ipv6[index]"
              type="text"
              placeholder="2001:4860:4860::8888"
              class="inp mono"
            />
            <button @click="removeUpstreamServerIPv6(index)" class="del" aria-label="Remove IPv6 server">
              <TrashIcon />
            </button>
          </div>
          <button @click="addUpstreamServerIPv6" class="addbtn">
            <PlusIcon />
            Add IPv6 Server
          </button>
        </div>
      </div>

      <!-- Cache Settings -->
      <div class="pnl">
        <div class="pnl-h">
          <span class="pi"><CircleStackIcon /></span>
          <div class="pt">
            <b>DNS Cache</b>
            <span>Cache DNS responses for faster lookups</span>
          </div>
          <div class="ph-act">
            <AppSwitch v-model="config.cache_enabled" size="md" />
          </div>
        </div>
        <div v-if="config.cache_enabled" class="pnl-b">
          <div class="row2">
            <!-- Cache TTL -->
            <div class="fld">
              <label class="fl">Cache TTL (seconds)</label>
              <NumberInput
                v-model="config.cache_ttl_seconds"
                :min="60"
                :max="86400"
                :step="60"
                input-class="inp mono"
              />
            </div>
            <!-- Max Cache Size -->
            <div class="fld">
              <label class="fl">Max Cache Size</label>
              <NumberInput
                v-model="config.cache_max_size"
                :min="1000"
                :max="100000"
                :step="1000"
                input-class="inp mono"
              />
            </div>
          </div>
        </div>
      </div>

      <!-- Security Settings -->
      <div class="pnl">
        <div class="pnl-h">
          <span class="pi"><ShieldCheckIcon /></span>
          <div class="pt">
            <b>Security &amp; Validation</b>
            <span>DNSSEC validation and query logging</span>
          </div>
        </div>
        <div class="pnl-b">
          <div class="setrow" style="padding-top:0">
            <div class="si">
              <b>DNSSEC Validation</b>
              <span>Validate DNS responses using DNSSEC</span>
            </div>
            <AppSwitch v-model="config.dnssec_enabled" size="md" />
          </div>
          <div class="setrow">
            <div class="si">
              <b>Query Logging</b>
              <span>Log DNS queries (denial and errors)</span>
            </div>
            <AppSwitch v-model="config.logging_enabled" size="md" />
          </div>
        </div>
      </div>

      <!-- Advanced Settings -->
      <div class="pnl">
        <div class="pnl-h">
          <span class="pi"><CogIcon /></span>
          <div class="pt">
            <b>Advanced Settings</b>
            <span>Port configuration and bind mode</span>
          </div>
        </div>
        <div class="pnl-b">
          <div class="row3">
            <!-- CoreDNS Port -->
            <div class="fld">
              <label class="fl">CoreDNS Port</label>
              <NumberInput
                v-model="config.coredns_port"
                :min="1"
                :max="65535"
                input-class="inp mono"
              />
            </div>
            <!-- Prometheus Port -->
            <div class="fld">
              <label class="fl">Prometheus Port</label>
              <NumberInput
                v-model="config.prometheus_port"
                :min="1"
                :max="65535"
                input-class="inp mono"
              />
            </div>
            <!-- Health Port -->
            <div class="fld">
              <label class="fl">Health Port</label>
              <NumberInput
                v-model="config.health_port"
                :min="1"
                :max="65535"
                input-class="inp mono"
              />
            </div>
          </div>
          <!-- Bind Mode Dropdown -->
          <div class="fld" style="max-width:400px;margin-bottom:0">
            <label class="fl">Bind Mode</label>
            <AppListbox
              v-model="config.bind_mode"
              :options="bindModeListboxOptions"
              placeholder="Select bind mode"
            />
            <div v-if="selectedBindModeDescription" class="fh">
              <span class="teal">{{ selectedBindModeDescription }}</span>
            </div>
          </div>
        </div>
      </div>

      <!-- Save Button -->
      <div class="btnrow">
        <button
          @click="saveConfig"
          :disabled="isSaving"
          class="btn btn-primary btn-sm"
        >
          <CheckIcon v-if="!isSaving" class="h-4 w-4" />
          <div v-else class="animate-spin rounded-full h-4 w-4 border-2 border-white border-t-transparent"></div>
          {{ isSaving ? 'Saving...' : 'Save Configuration' }}
        </button>
      </div>

      <!-- ===========================================================
           DNS Bypass Enforcement (v0.8.3.0)
           Per-agent iptables enforcement that drops DoT (TCP/UDP 853)
           and DoH (TCP/UDP 443 to known public-DNS resolver IPs).
           Without this, smartphone OS Private DNS / browser Secure-DNS
           silently bypass the gateway's pushed DNS, defeating local
           AdGuard / blocklist filtering.
           =========================================================== -->
      <div class="pnl">
        <div class="pnl-h">
          <span class="pi"><ShieldCheckIcon /></span>
          <div class="pt">
            <b>DNS Bypass Enforcement</b>
            <span>Block client-side DoT/DoH attempts so all DNS goes through this resolver</span>
          </div>
        </div>
        <div class="pnl-b">
          <div
            v-for="option in enforcementModeOptions"
            :key="option.value"
            class="rcard"
            :class="{ on: enforcement.dns_enforcement_mode === option.value }"
            @click="enforcement.dns_enforcement_mode = option.value"
          >
            <span class="rd"></span>
            <div class="rt">
              <b>{{ option.label }}</b>
              <span>{{ option.description }}</span>
            </div>
          </div>

          <div class="note">
            <span class="ni">
              <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8"><circle cx="12" cy="12" r="9"/><path d="M12 11v5M12 8h.01"/></svg>
            </span>
            <div class="nb">
              <b>How this works:</b> the agent maintains an iptables chain
              <code>PRIVYCS_DNS_ENFORCE</code> in <code>FORWARD</code>
              plus an ipset of well-known public DoH resolver IPs (Cloudflare, Google, Quad9, AdGuard public, AliDNS, NextDNS, OpenDNS).
              Only forwarded VPN-client traffic is filtered; the gateway's own outbound is unaffected.
              Hardcoded-DoH apps that use IPs not in the curated set may still bypass — check the changelog for the current list and propose additions.
            </div>
          </div>

          <div class="btnrow">
            <button
              @click="saveDnsEnforcement"
              :disabled="isSavingEnforcement || !agentId"
              class="btn btn-primary btn-sm"
            >
              <CheckIcon v-if="!isSavingEnforcement" class="h-4 w-4" />
              <div v-else class="animate-spin rounded-full h-4 w-4 border-2 border-white border-t-transparent"></div>
              {{ isSavingEnforcement ? 'Applying...' : 'Apply Enforcement' }}
            </button>
          </div>

          <p v-if="enforcementSavedAt" class="fh" style="text-align:right">
            <span class="teal">Applied — agent rebuilt iptables chain at {{ enforcementSavedAt }}</span>
          </p>
          <p v-if="enforcementError" class="fh" style="text-align:right;color:var(--danger-fg)">
            {{ enforcementError }}
          </p>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, computed } from 'vue'
import { useRoute } from 'vue-router'
import { apiRequest } from '@/config/api'
import AppSwitch from '@/components/ui/AppSwitch.vue'
import AppListbox from '@/components/ui/AppListbox.vue'
import {
  ServerStackIcon,
  CircleStackIcon,
  ShieldCheckIcon,
  CogIcon,
  ArrowPathIcon,
  PlusIcon,
  TrashIcon,
  CheckIcon,
  GlobeAltIcon,
  SignalIcon,
  CheckCircleIcon,
  XCircleIcon
} from '@heroicons/vue/24/outline'
import NumberInput from '@/components/ui/NumberInput.vue'

const route = useRoute()

// Reactive state
const isLoading = ref(true)
const isSaving = ref(false)
const isSyncing = ref(false)
const isTesting = ref(false)

// DNS server mode state
const dnsServerMode = ref('custom')
const dnsIPv4Primary = ref('')
const dnsIPv4Secondary = ref('')

// DNS test result
const dnsTestResult = ref<{ success: boolean; latency_ms: number; result: string; error?: string } | null>(null)

interface DnsConfig {
  upstream_servers: string[]
  upstream_servers_ipv6: string[]
  bind_mode: string
  coredns_port: number
  prometheus_port: number
  health_port: number
  cache_enabled: boolean
  cache_ttl_seconds: number
  cache_max_size: number
  dnssec_enabled: boolean
  logging_enabled: boolean
  log_queries: boolean
  config_version: number
  sync_status: string
}

const config = ref<DnsConfig>({
  upstream_servers: ['10.100.10.8', '10.100.11.8'],
  upstream_servers_ipv6: [],
  bind_mode: 'all',
  coredns_port: 5353,
  prometheus_port: 9153,
  health_port: 8180,
  cache_enabled: true,
  cache_ttl_seconds: 600,
  cache_max_size: 10000,
  dnssec_enabled: true,
  logging_enabled: true,
  log_queries: false,
  config_version: 0,
  sync_status: 'pending'
})

// Computed: current DNS server for testing
const currentDNSServer = computed(() => {
  return dnsIPv4Primary.value || ''
})

// Load configuration
async function loadConfig() {
  isLoading.value = true
  try {
    const serverId = route.params.serverId
    const response = await apiRequest(`/api/v1/sites/${serverId}/dns`)
    if (response && response.config) {
      config.value = {
        ...config.value,
        ...response.config
      }
    }
    // Load dns_server_mode fields from extended response
    if (response) {
      dnsServerMode.value = response.dns_server_mode || 'custom'
      dnsIPv4Primary.value = response.dns_ipv4_primary || ''
      dnsIPv4Secondary.value = response.dns_ipv4_secondary || ''
    }
  } catch (error) {
    console.error('Failed to load DNS config:', error)
  } finally {
    isLoading.value = false
  }
}

// Save configuration
async function saveConfig() {
  isSaving.value = true
  try {
    const serverId = route.params.serverId
    await apiRequest(`/api/v1/sites/${serverId}/dns`, {
      method: 'PUT',
      body: JSON.stringify({
        ...config.value,
        dns_server_mode: dnsServerMode.value,
        custom_dns_primary: dnsIPv4Primary.value,
        custom_dns_secondary: dnsIPv4Secondary.value
      })
    })
    // Reload to get updated version
    await loadConfig()
  } catch (error) {
    console.error('Failed to save DNS config:', error)
  } finally {
    isSaving.value = false
  }
}

// Run DNS test
async function runDNSTest() {
  isTesting.value = true
  dnsTestResult.value = null
  try {
    const serverId = route.params.serverId
    const result = await apiRequest(`/api/v1/sites/${serverId}/dns/test`, {
      method: 'POST',
      body: JSON.stringify({
        dns_server: currentDNSServer.value,
        test_domain: 'google.com'
      })
    })
    dnsTestResult.value = result
  } catch (error) {
    console.error('DNS test failed:', error)
    dnsTestResult.value = { success: false, latency_ms: 0, result: '', error: 'Request failed' }
  } finally {
    isTesting.value = false
  }
}

// Get sync status label
function getSyncStatusLabel(status: string): string {
  switch (status) {
    case 'synced': return 'Synced'
    case 'syncing': return 'Syncing...'
    case 'pending': return 'Pending Sync'
    case 'failed': return 'Sync Failed'
    default: return 'Unknown'
  }
}

// Force sync to agent
async function forceSync() {
  isSyncing.value = true
  try {
    const serverId = route.params.serverId
    await apiRequest(`/api/v1/sites/${serverId}/dns/sync`, {
      method: 'POST'
    })
    // Poll for sync completion (agent needs time to acknowledge)
    let attempts = 0
    const maxAttempts = 10
    while (attempts < maxAttempts) {
      await new Promise(resolve => setTimeout(resolve, 500))
      await loadConfig()
      if (config.value.sync_status === 'synced' || config.value.sync_status === 'failed') {
        break
      }
      attempts++
    }
  } catch (error) {
    console.error('Failed to sync DNS config:', error)
  } finally {
    isSyncing.value = false
  }
}

// IPv4 Upstream server management
function addUpstreamServer() {
  config.value.upstream_servers.push('')
}

function removeUpstreamServer(index: number) {
  config.value.upstream_servers.splice(index, 1)
}

// IPv6 Upstream server management
function addUpstreamServerIPv6() {
  config.value.upstream_servers_ipv6.push('')
}

function removeUpstreamServerIPv6(index: number) {
  config.value.upstream_servers_ipv6.splice(index, 1)
}

// Bind mode options
const bindModeOptions = [
  { value: 'all', label: 'All Interfaces', description: 'Required for namespace DNS' },
  { value: 'localhost', label: 'Localhost Only', description: '127.0.0.1' },
  { value: 'veth', label: 'VPN Interfaces Only', description: 'WireGuard/OpenVPN interfaces' }
]

// Options shaped for AppListbox ({ value, label }).
const bindModeListboxOptions = computed(() =>
  bindModeOptions.map(o => ({ value: o.value, label: o.label }))
)

const selectedBindModeDescription = computed(() => {
  const option = bindModeOptions.find(o => o.value === config.value.bind_mode)
  return option ? option.description : ''
})

// ============================================================================
// DNS Bypass Enforcement (v0.8.3.0)
// ============================================================================

interface DNSEnforcementConfig {
  dns_enforcement_mode: 'off' | 'block_bypass' | 'force_via_redirect'
  dns_ipv4_primary?: string
  dns_ipv6_primary?: string
  dns_ipv4_secondary?: string
  dns_ipv6_secondary?: string
}

interface ModeOption {
  value: 'off' | 'block_bypass' | 'force_via_redirect'
  label: string
  description: string
}

const enforcementModeOptions: ModeOption[] = [
  {
    value: 'off',
    label: 'Off',
    description: 'No enforcement — clients are free to use any DNS server, including public DoH/DoT resolvers.'
  },
  {
    value: 'block_bypass',
    label: 'Block bypass',
    description: 'Drop DoT (TCP/UDP 853) and DoH (TCP/UDP 443 to known public-DNS resolver IPs) from forwarded VPN-client traffic. Clients can still use any plain-DNS server they configure; only the encrypted-DNS escape paths are closed.'
  },
  {
    value: 'force_via_redirect',
    label: 'Force via redirect',
    description: 'Same as Block bypass plus DNAT — every UDP/TCP 53 from VPN-client subnets is redirected to the agent\'s pushed DNS server, regardless of what the client thinks it\'s talking to. (Currently behaves identically to Block bypass; broad DNAT path is shipped piecewise — see changelog.)'
  }
]

const enforcement = ref<DNSEnforcementConfig>({ dns_enforcement_mode: 'off' })
const agentId = ref('')
const isSavingEnforcement = ref(false)
const enforcementSavedAt = ref('')
const enforcementError = ref('')

async function loadDnsEnforcement() {
  try {
    const serverId = route.params.serverId as string
    // Resolve agent_id from the site row (sites have agent_id; the URL
    // uses serverId which IS the agent ID for self-hosted gateway sites).
    // If your deployment maps differently, replace this with whatever
    // GET /api/v1/sites/{id} returns as agent_id.
    agentId.value = serverId
    const r = await apiRequest(`/api/v1/agent/${agentId.value}/dns-enforcement`)
    if (r && r.config) {
      enforcement.value = {
        dns_enforcement_mode: r.config.dns_enforcement_mode || 'off',
        dns_ipv4_primary: r.config.dns_ipv4_primary || '',
        dns_ipv6_primary: r.config.dns_ipv6_primary || '',
        dns_ipv4_secondary: r.config.dns_ipv4_secondary || '',
        dns_ipv6_secondary: r.config.dns_ipv6_secondary || ''
      }
    }
  } catch (e) {
    console.warn('Failed to load DNS enforcement config (non-fatal):', e)
  }
}

async function saveDnsEnforcement() {
  if (!agentId.value) return
  isSavingEnforcement.value = true
  enforcementError.value = ''
  enforcementSavedAt.value = ''
  try {
    // Carry the existing primary/secondary DNS values so the PUT is a
    // pure mode-change without nulling the resolver IPs already set
    // elsewhere (e.g. by the upstream-server form above).
    const body = {
      dns_enforcement_mode: enforcement.value.dns_enforcement_mode,
      dns_ipv4_primary: enforcement.value.dns_ipv4_primary || dnsIPv4Primary.value || '',
      dns_ipv6_primary: enforcement.value.dns_ipv6_primary || '',
      dns_ipv4_secondary: enforcement.value.dns_ipv4_secondary || dnsIPv4Secondary.value || '',
      dns_ipv6_secondary: enforcement.value.dns_ipv6_secondary || ''
    }
    await apiRequest(`/api/v1/agent/${agentId.value}/dns-enforcement`, {
      method: 'PUT',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(body)
    })
    enforcementSavedAt.value = new Date().toLocaleTimeString()
  } catch (e: any) {
    enforcementError.value = e?.message || 'Failed to apply enforcement'
    console.error('saveDnsEnforcement:', e)
  } finally {
    isSavingEnforcement.value = false
  }
}

onMounted(() => {
  loadConfig()
  loadDnsEnforcement()
})
</script>

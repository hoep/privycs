<template>
  <div class="ldap-sync">
    <div class="mb-6">
      <h2 class="text-2xl font-bold text-text">LDAP / Active Directory Sync</h2>
      <p class="mt-2 text-sm text-text-secondary">Synchronize users from an LDAP or Active Directory server</p>
    </div>

    <!-- Status Messages -->
    <div v-if="message" :class="[
      'mb-6 rounded-lg px-4 py-3 text-sm',
      messageType === 'success' ? 'bg-success-50 text-success-800 dark:bg-success-900/20 dark:text-success-300' :
      messageType === 'error' ? 'bg-error-50 text-error-800 dark:bg-error-900/20 dark:text-error-300' :
      'bg-warning-50 text-warning-800 dark:bg-warning-900/20 dark:text-warning-300'
    ]">
      {{ message }}
    </div>

    <div v-if="loading" class="flex items-center justify-center py-12">
      <ArrowPathIcon class="h-8 w-8 animate-spin text-text-tertiary" />
    </div>

    <div v-else>

      <!-- Configuration accordion -->
      <div class="cfg-acc">
        <div :class="['cfg-h', showSettings ? 'open' : '']" @click="showSettings = !showSettings">
          <span class="ci"><ServerStackIcon /></span>
          <b>Configuration</b>
          <span v-if="config.enabled" class="en">Enabled</span>
          <span v-else class="en dis">Disabled</span>
          <ChevronDownIcon class="chev" />
        </div>

        <div :class="['cfg-body', showSettings ? 'open' : '']">
          <!-- sub-tabs -->
          <div class="cfg-subtabs">
            <button :class="['cst', activeSubtab === 'conn' ? 'active' : '']" @click="activeSubtab = 'conn'">
              <ServerStackIcon /> Connection
            </button>
            <button :class="['cst', activeSubtab === 'search' ? 'active' : '']" @click="activeSubtab = 'search'">
              <MagnifyingGlassIcon /> Search
            </button>
            <button :class="['cst', activeSubtab === 'mapping' ? 'active' : '']" @click="activeSubtab = 'mapping'">
              <UserGroupIcon /> Mapping
            </button>
            <button :class="['cst', activeSubtab === 'schedule' ? 'active' : '']" @click="activeSubtab = 'schedule'">
              <ClockIcon /> Schedule
            </button>
          </div>

          <!-- Connection -->
          <div :class="['cst-pane', activeSubtab === 'conn' ? 'active' : '']">
            <div class="lf lf-row">
              <div><b>Enable LDAP Sync</b><small>Activate synchronization with your directory server</small></div>
              <span :class="['tog', config.enabled ? '' : 'off']" @click="config.enabled = !config.enabled"></span>
            </div>
            <div class="lf">
              <label>Server URL</label>
              <input v-model="config.server_url" type="text" class="linp mono" placeholder="ldaps://dc.example.com:636" />
              <small>Use ldaps:// for secure connections or ldap:// with StartTLS</small>
            </div>
            <div class="lf">
              <label>Bind DN</label>
              <input v-model="config.bind_dn" type="text" class="linp mono" placeholder="CN=svc-privycs,OU=Service Accounts,DC=example,DC=com" />
              <small>Distinguished name of the service account used for binding</small>
            </div>
            <div class="lf">
              <label>Bind Password</label>
              <div class="linp-pw">
                <input v-model="config.bind_password" :type="showPassword ? 'text' : 'password'" class="linp mono"
                  :placeholder="config.has_password ? '(encrypted, enter new to change)' : 'Enter bind password'" />
                <button type="button" class="pwshow" @click="showPassword = !showPassword">{{ showPassword ? 'Hide' : 'Show' }}</button>
              </div>
            </div>
            <div class="lf lf-row">
              <div><b>Use TLS</b><small>Enable TLS encryption for the connection</small></div>
              <span :class="['tog', config.use_tls ? '' : 'off']" @click="config.use_tls = !config.use_tls"></span>
            </div>
            <div class="lf lf-row">
              <div><b>Skip TLS Verify</b><small>Skip certificate verification (not recommended for production)</small></div>
              <span :class="['tog warn', config.skip_tls_verify ? '' : 'off']" @click="config.skip_tls_verify = !config.skip_tls_verify"></span>
            </div>
          </div>

          <!-- Search -->
          <div :class="['cst-pane', activeSubtab === 'search' ? 'active' : '']">
            <div class="lf">
              <label>Base DN</label>
              <input v-model="config.base_dn" type="text" class="linp mono" placeholder="OU=Users,DC=example,DC=com" />
              <small>The base distinguished name to search for users</small>
            </div>
            <div class="lf">
              <label>Search Filter</label>
              <input v-model="config.search_filter" type="text" class="linp mono" placeholder="(objectClass=user)" />
              <small>LDAP search filter to match user objects</small>
            </div>
            <div class="lf2">
              <div class="lf">
                <label>Username Attribute</label>
                <div class="lddrop">
                  <select v-model="config.username_attr" class="lsel">
                    <option v-for="attr in usernameAttrs" :key="attr" :value="attr">{{ attr }}</option>
                  </select>
                </div>
                <small>LDAP attribute used as the username</small>
              </div>
              <div class="lf">
                <label>Email Attribute</label>
                <div class="lddrop">
                  <select v-model="config.email_attr" class="lsel">
                    <option v-for="attr in emailAttrs" :key="attr" :value="attr">{{ attr }}</option>
                  </select>
                </div>
                <small>LDAP attribute containing the user email address</small>
              </div>
            </div>
            <div class="lf2">
              <div class="lf">
                <label>First Name Attribute</label>
                <div class="lddrop">
                  <select v-model="config.firstname_attr" class="lsel">
                    <option v-for="attr in firstnameAttrs" :key="attr" :value="attr">{{ attr }}</option>
                  </select>
                </div>
                <small>LDAP attribute for the user first name</small>
              </div>
              <div class="lf">
                <label>Last Name Attribute</label>
                <div class="lddrop">
                  <select v-model="config.lastname_attr" class="lsel">
                    <option v-for="attr in lastnameAttrs" :key="attr" :value="attr">{{ attr }}</option>
                  </select>
                </div>
                <small>LDAP attribute for the user last name</small>
              </div>
            </div>
          </div>

          <!-- Mapping -->
          <div :class="['cst-pane', activeSubtab === 'mapping' ? 'active' : '']">
            <div class="lf lf-row">
              <div><b>Enable Group Filter</b><small>Only sync users who are members of a specific group</small></div>
              <span :class="['tog', config.group_filter_enabled ? '' : 'off']" @click="config.group_filter_enabled = !config.group_filter_enabled"></span>
            </div>
            <div v-if="config.group_filter_enabled" class="lf">
              <label>Group DN</label>
              <input v-model="config.group_dn" type="text" class="linp mono" placeholder="CN=VPN-Users,OU=Groups,DC=example,DC=com" />
              <small>Distinguished name of the group to filter users by</small>
            </div>
            <div class="lf">
              <label>Admin Group DN</label>
              <input v-model="config.admin_group_dn" type="text" class="linp mono" placeholder="CN=VPN-Admins,OU=Groups,DC=example,DC=com" />
              <small>Members of this group will be assigned the admin role</small>
            </div>
            <div class="lf" style="max-width:300px">
              <label>Default Role</label>
              <div class="lddrop">
                <select v-model="config.default_role" class="lsel">
                  <option v-for="role in roles" :key="role" :value="role">{{ role }}</option>
                </select>
              </div>
              <small>Role assigned to synced users who are not in the admin group</small>
            </div>
          </div>

          <!-- Schedule -->
          <div :class="['cst-pane', activeSubtab === 'schedule' ? 'active' : '']">
            <div class="lf lf-row">
              <div><b>Enable Auto-Sync</b><small>Automatically synchronize users on a schedule</small></div>
              <span :class="['tog', config.auto_sync_enabled ? '' : 'off']" @click="config.auto_sync_enabled = !config.auto_sync_enabled"></span>
            </div>
            <div v-if="config.auto_sync_enabled" class="lf" style="max-width:320px">
              <label>Sync Interval</label>
              <div class="lddrop">
                <select v-model.number="config.sync_interval_hours" class="lsel">
                  <option v-for="interval in syncIntervals" :key="interval" :value="interval">
                    Every {{ interval }} {{ interval === 1 ? 'hour' : 'hours' }}
                  </option>
                </select>
              </div>
              <small>How often to synchronize users from the directory</small>
            </div>
            <div class="lf">
              <label>Sync Status</label>
              <div class="syncstatus">
                <div v-if="syncStatus.sync_running" class="ss-running">
                  <ArrowPathIcon class="animate-spin" />
                  <span>Sync in progress...</span>
                </div>
                <div class="ss-row"><span>Last sync:</span><b>{{ syncStatus.last_sync_at ? formatDate(syncStatus.last_sync_at) : 'Never' }}</b></div>
                <div v-if="syncStatus.last_sync_result" :class="['ss-ok', syncStatus.last_sync_error ? 'err' : '']">
                  <CheckCircleIcon v-if="!syncStatus.last_sync_error" />
                  <ExclamationCircleIcon v-else />
                  {{ syncStatus.last_sync_result }}
                </div>
                <div v-if="syncStatus.last_sync_error" class="ss-errbox">{{ syncStatus.last_sync_error }}</div>
              </div>
            </div>
          </div>

          <!-- Footer actions -->
          <div class="cfg-foot">
            <button class="btn btn-ghost btn-sm" @click="triggerSync" :disabled="syncing || syncStatus.sync_running">
              <ArrowPathIcon v-if="syncing || syncStatus.sync_running" class="animate-spin" />
              <UserGroupIcon v-else />
              {{ syncing || syncStatus.sync_running ? 'Syncing...' : 'Sync Now' }}
            </button>
            <button class="btn btn-ghost btn-sm" @click="testConnection" :disabled="testingConnection">
              <ArrowPathIcon v-if="testingConnection" class="animate-spin" />
              <ServerStackIcon v-else />
              {{ testingConnection ? 'Testing...' : 'Test Connection' }}
            </button>
            <button class="btn btn-primary btn-sm" @click="saveConfig" :disabled="saving">
              <CheckCircleIcon v-if="!saving" />
              {{ saving ? 'Saving...' : 'Save Settings' }}
            </button>
          </div>
        </div>
      </div>

      <!-- Synced summary line -->
      <div v-if="syncStatus.last_sync_at" class="synced-note">
        <CheckCircleIcon v-if="!syncStatus.last_sync_error" />
        <ExclamationCircleIcon v-else />
        <span>Last sync: {{ formatDate(syncStatus.last_sync_at) }}<template v-if="syncStatus.last_sync_result"> &nbsp;·&nbsp; <b>{{ syncStatus.last_sync_result }}</b></template></span>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted, onUnmounted } from 'vue'
import { apiRequest } from '@/config/api'
import { Menu, MenuButton, MenuItem, MenuItems } from '@headlessui/vue'
import {
  ServerStackIcon,
  MagnifyingGlassIcon,
  UserGroupIcon,
  ClockIcon,
  ChevronDownIcon,
  CheckCircleIcon,
  ExclamationCircleIcon,
  ArrowPathIcon
} from '@heroicons/vue/24/outline'

const loading = ref(true)
const saving = ref(false)
const showSettings = ref(false)
const activeSubtab = ref('conn')
const syncing = ref(false)
const testingConnection = ref(false)
const showPassword = ref(false)
const message = ref('')
const messageType = ref('success')
const testResult = ref(null)

const config = reactive({
  enabled: false,
  server_url: '',
  bind_dn: '',
  bind_password: '',
  has_password: false,
  base_dn: '',
  search_filter: '(objectClass=user)',
  username_attr: 'sAMAccountName',
  email_attr: 'mail',
  firstname_attr: 'givenName',
  lastname_attr: 'sn',
  group_filter_enabled: false,
  group_dn: '',
  admin_group_dn: '',
  default_role: 'user',
  sync_interval_hours: 6,
  auto_sync_enabled: true,
  use_tls: true,
  skip_tls_verify: false,
})

const syncStatus = reactive({
  last_sync_at: null,
  last_sync_result: '',
  last_sync_error: '',
  sync_running: false,
})

const usernameAttrs = ['sAMAccountName', 'uid', 'cn', 'userPrincipalName']
const emailAttrs = ['mail', 'email', 'userPrincipalName']
const firstnameAttrs = ['givenName', 'cn', 'displayName']
const lastnameAttrs = ['sn', 'surname']
const syncIntervals = [1, 3, 6, 12, 24]
const roles = ['user', 'admin']

function formatDate(dateStr) {
  if (!dateStr) return 'Never'
  try {
    const d = new Date(dateStr)
    return d.toLocaleString()
  } catch {
    return dateStr
  }
}

function showMessage(text, type = 'success', duration = 5000) {
  message.value = text
  messageType.value = type
  if (duration > 0) {
    setTimeout(() => { message.value = '' }, duration)
  }
}

async function loadConfig() {
  loading.value = true
  try {
    const response = await apiRequest('/api/v1/settings/ldap')
    const data = response?.data || response?.config || response
    if (data) {
      Object.keys(config).forEach(key => {
        if (key in data && data[key] !== null && data[key] !== undefined) {
          config[key] = data[key]
        }
      })
    }
  } catch (error) {
    showMessage(error.message || 'Failed to load settings', 'error')
  } finally {
    loading.value = false
  }
}

async function saveConfig() {
  saving.value = true
  try {
    const payload = {
      enabled: config.enabled,
      server_url: config.server_url,
      bind_dn: config.bind_dn,
      base_dn: config.base_dn,
      search_filter: config.search_filter,
      username_attr: config.username_attr,
      email_attr: config.email_attr,
      firstname_attr: config.firstname_attr,
      lastname_attr: config.lastname_attr,
      group_filter_enabled: config.group_filter_enabled,
      group_dn: config.group_dn,
      admin_group_dn: config.admin_group_dn,
      default_role: config.default_role,
      sync_interval_hours: config.sync_interval_hours,
      auto_sync_enabled: config.auto_sync_enabled,
      use_tls: config.use_tls,
      skip_tls_verify: config.skip_tls_verify,
    }
    // Only send password if user entered a new one
    if (config.bind_password) {
      payload.bind_password = config.bind_password
    }
    const response = await apiRequest('/api/v1/settings/ldap', {
      method: 'PUT',
      data: payload
    })
    if (response.success) {
      showMessage('LDAP settings saved successfully')
      // Clear password field after save
      config.bind_password = ''
      config.has_password = true
    } else {
      showMessage(response.message || 'Failed to save settings', 'error')
    }
  } catch (error) {
    showMessage(error.message || 'Failed to save settings', 'error')
  } finally {
    saving.value = false
  }
}

async function testConnection() {
  testingConnection.value = true
  testResult.value = null
  try {
    // Save config first so the backend uses current values
    await saveConfig()
    const response = await apiRequest('/api/v1/settings/ldap/test', {
      method: 'POST',
    })
    testResult.value = {
      success: response.success,
      message: response.message || (response.success ? 'Connection successful' : 'Connection failed')
    }
  } catch (error) {
    testResult.value = {
      success: false,
      message: error.message || 'Connection test failed'
    }
  } finally {
    testingConnection.value = false
  }
}

async function triggerSync() {
  syncing.value = true
  try {
    const response = await apiRequest('/api/v1/settings/ldap/sync', {
      method: 'POST'
    })
    if (response.success) {
      showMessage('LDAP sync triggered successfully')
      // Reload status after a short delay
      setTimeout(() => loadStatus(), 2000)
    } else {
      showMessage(response.message || 'Failed to trigger sync', 'error')
    }
  } catch (error) {
    showMessage(error.message || 'Failed to trigger sync', 'error')
  } finally {
    syncing.value = false
  }
}

// Tell the page when a sync has finished, so it reloads its list of directory
// users. The first status load only records the starting point.
const emit = defineEmits(['synced'])
let lastSyncSeen

async function loadStatus() {
  try {
    const response = await apiRequest('/api/v1/settings/ldap/status')
    const data = response?.data || response?.status || response
    if (data) {
      Object.keys(syncStatus).forEach(key => {
        if (key in data) {
          syncStatus[key] = data[key]
        }
      })
      const now = syncStatus.last_sync_at ?? null
      if (lastSyncSeen !== undefined && now && now !== lastSyncSeen) emit('synced')
      lastSyncSeen = now
    }
  } catch {
    // Silently ignore status polling errors
  }
}

let statusInterval = null


onMounted(() => {
  loadConfig()
  loadStatus()
  statusInterval = setInterval(loadStatus, 10000)
})

onUnmounted(() => {
  if (statusInterval) clearInterval(statusInterval)
})
</script>

<style scoped>
/* config accordion (LDAP) — ported verbatim from the console redesign pack */
.cfg-acc{border:1px solid var(--line);border-radius:14px;background:var(--surface-2);overflow:hidden}
:global(body.light) .cfg-acc{background:#f6faf9}
.cfg-h{display:flex;align-items:center;gap:14px;padding:18px 20px;cursor:pointer}
.cfg-h .ci{width:40px;height:40px;border-radius:11px;background:var(--teal);color:#04231d;display:flex;align-items:center;justify-content:center;flex:none}
.cfg-h .ci :deep(svg){width:20px;height:20px}
.cfg-h b{font-size:15px;font-weight:600;color:var(--fg)}
.cfg-h .en{font-family:var(--mono);font-size:11px;font-weight:600;color:var(--teal);background:rgba(0,205,171,.12);border:1px solid var(--line-teal);border-radius:7px;padding:3px 10px;margin-left:4px}
.cfg-h .en.dis{color:var(--fg-3);background:transparent;border-color:var(--line-2)}
.cfg-h .chev{margin-left:auto;width:20px;height:20px;color:var(--fg-3);transition:transform .2s}
.cfg-h.open .chev{transform:rotate(180deg)}
.cfg-body{display:none;border-top:1px solid var(--line);padding:18px 20px 20px}
.cfg-body.open{display:block}
.cfg-subtabs{display:flex;gap:8px;margin-bottom:22px;flex-wrap:wrap}
.cst{display:inline-flex;align-items:center;gap:8px;font-family:var(--sans);font-size:13.5px;font-weight:600;color:var(--fg-3);background:transparent;border:1px solid var(--line-2);border-radius:10px;padding:9px 15px;cursor:pointer;transition:.18s}
.cst :deep(svg){width:15px;height:15px}
.cst:hover{border-color:var(--line-teal);color:var(--fg)}
.cst.active{color:var(--teal);background:rgba(0,205,171,.1);border-color:var(--line-teal)}
.cst-pane{display:none;animation:fade .3s ease}
.cst-pane.active{display:block}
@keyframes fade{from{opacity:0;transform:translateY(6px)}to{opacity:1;transform:none}}
.lf{margin-bottom:18px}
.lf>label{display:block;font-size:13px;font-weight:600;color:var(--fg);margin-bottom:8px}
.lf>small{display:block;font-family:var(--mono);font-size:11px;color:var(--fg-4);margin-top:7px}
.lf2{display:grid;grid-template-columns:1fr 1fr;gap:18px}
.lf-row{display:flex;align-items:center;justify-content:space-between;gap:18px;border:1px solid var(--line);border-radius:13px;background:var(--surface-2);padding:15px 18px}
:global(body.light) .lf-row{background:#fff}
.lf-row b{font-size:14px;font-weight:600;display:block;color:var(--fg)}
.lf-row small{display:block;font-size:12px;color:var(--fg-3);margin-top:4px}
.linp{width:100%;font-family:var(--sans);font-size:14px;color:var(--fg);background:var(--surface-2);border:1px solid var(--line-2);border-radius:11px;padding:11px 14px;outline:none;transition:.2s}
:global(body.light) .linp{background:#fff}
.linp.mono{font-family:var(--mono);font-size:13px}
.linp:focus{border-color:var(--teal);box-shadow:0 0 0 3px rgba(0,205,171,.15)}
.linp-pw{position:relative}
.linp-pw .pwshow{position:absolute;right:6px;top:6px;bottom:6px;padding:0 12px;font-family:var(--mono);font-size:12px;color:var(--fg-3);background:transparent;border:0;cursor:pointer}
.linp-pw .pwshow:hover{color:var(--teal)}
.lddrop{position:relative}
.lsel{width:100%;appearance:none;font-family:var(--mono);font-size:13px;color:var(--fg);background:var(--surface-2);border:1px solid var(--line-2);border-radius:11px;padding:11px 38px 11px 14px;cursor:pointer;outline:none;background-image:url("data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' width='12' height='12' viewBox='0 0 24 24' fill='none' stroke='%235C7280' stroke-width='2.5'%3E%3Cpath d='M6 9l6 6 6-6'/%3E%3C/svg%3E");background-repeat:no-repeat;background-position:right 13px center}
:global(body.light) .lsel{background-color:#fff}
.lsel:focus{border-color:var(--teal);box-shadow:0 0 0 3px rgba(0,205,171,.15)}
.tog.warn{background:var(--warn-fg)}
.tog.warn.off{background:var(--line-2)}
.syncstatus{border:1px solid var(--line);border-radius:13px;background:var(--surface-2);padding:16px 18px}
:global(body.light) .syncstatus{background:#fff}
.ss-running{display:flex;align-items:center;gap:9px;margin-bottom:10px;font-size:13px;font-weight:600;color:var(--teal)}
.ss-running :deep(svg){width:17px;height:17px;flex:none}
.ss-row{font-size:13px;color:var(--fg-3)}
.ss-row b{color:var(--fg);font-family:var(--mono);font-weight:500;margin-left:6px}
.ss-ok{display:flex;align-items:center;gap:9px;margin-top:12px;font-family:var(--mono);font-size:12.5px;color:var(--ok-fg)}
.ss-ok.err{color:var(--danger-fg)}
.ss-ok :deep(svg){width:17px;height:17px;flex:none}
.ss-errbox{margin-top:10px;font-size:12.5px;color:var(--danger-fg);background:rgba(238,66,61,.1);border:1px solid rgba(238,66,61,.25);border-radius:9px;padding:9px 12px}
.cfg-foot{display:flex;justify-content:flex-end;gap:12px;margin-top:24px;padding-top:18px;border-top:1px solid var(--line)}
@media(max-width:680px){.lf2{grid-template-columns:1fr}}
.synced-note{display:flex;align-items:center;gap:11px;border:1px solid var(--line);border-radius:12px;background:var(--surface-2);padding:14px 18px;margin-top:14px;font-family:var(--mono);font-size:12.5px;color:var(--fg-2)}
:global(body.light) .synced-note{background:#f6faf9}
.synced-note :deep(svg){width:18px;height:18px;color:var(--ok-fg);flex:none}
.synced-note b{color:var(--fg);font-weight:500}

/* buttons — kit .btn family (not globally ported, scoped here) */
.btn{display:inline-flex;align-items:center;gap:8px;font-family:var(--sans);font-weight:600;font-size:13.5px;border:0;cursor:pointer;border-radius:11px;padding:10px 17px;transition:.2s;text-decoration:none;white-space:nowrap}
.btn :deep(svg){width:16px;height:16px}
.btn:disabled{opacity:.6;cursor:not-allowed;transform:none}
.btn-sm{padding:7px 13px;font-size:12.5px;border-radius:9px}
.btn-ghost{background:transparent;color:var(--fg);border:1px solid var(--line-2)}
.btn-ghost:hover{border-color:var(--line-teal);background:rgba(0,205,171,.06)}
.btn-primary{background:var(--teal);color:#04231d;box-shadow:0 10px 24px -10px rgba(0,205,171,.6)}
.btn-primary:hover{background:var(--teal-2);transform:translateY(-1px)}
</style>

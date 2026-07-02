<template>
  <div class="set-pane">
    <div class="pane-h">
      <div class="l">
        <span class="pk">[ SYSTEM ]</span>
        <h2>Database Replication &amp; Failover</h2>
        <p>Configure the PostgreSQL hot-standby, test its connection, and promote it on failover</p>
      </div>
      <div class="btnbar" style="margin:0">
        <button @click="loadAll" :disabled="loading" class="btn btn-ghost btn-sm">
          <ArrowPathIcon class="h-4 w-4" :class="{ 'animate-spin': loading }" />
          <span>Refresh</span>
        </button>
        <button @click="save" :disabled="saving || loading" class="btn btn-primary btn-sm">
          <span v-if="saving">Saving...</span><span v-else>Save Settings</span>
        </button>
      </div>
    </div>

    <div v-if="loading" class="flex items-center justify-center py-12">
      <ArrowPathIcon class="h-8 w-8 animate-spin text-text-tertiary" />
    </div>

    <div v-else class="set-list">
      <!-- Live status -->
      <section class="scard">
        <div class="scard-h">
          <span class="ci"><CircleStackIcon /></span>
          <div>
            <b>Replication Status</b>
            <div class="sub">Live view of this database and its standby</div>
          </div>
          <span class="st" :class="status.healthy ? 'ok' : 'warn'" style="margin-left:auto">
            {{ status.healthy ? 'Healthy' : (status.role === 'primary' ? 'No standby' : 'Degraded') }}
          </span>
        </div>
        <div class="scard-b">
          <div class="stiles">
            <div class="stile">
              <div class="l">This node</div>
              <div class="v sm" :class="status.role === 'primary' ? 'teal' : 'warn'">{{ status.role || 'unknown' }}</div>
              <div class="d">pg role</div>
            </div>
            <div class="stile">
              <div class="l">Standby state</div>
              <div class="v sm" :class="primaryStandby ? 'teal' : 'warn'">{{ primaryStandby ? primaryStandby.state : '—' }}</div>
              <div class="d">{{ primaryStandby ? primaryStandby.client_addr : 'not connected' }}</div>
            </div>
            <div class="stile">
              <div class="l">Replay lag</div>
              <div class="v sm">{{ primaryStandby ? fmtLag(primaryStandby.replay_lag_seconds) : '—' }}</div>
              <div class="d">{{ primaryStandby ? primaryStandby.sync_state : 'streaming' }}</div>
            </div>
            <div class="stile">
              <div class="l">Slot</div>
              <div class="v sm" :class="status.slot_wal_status === 'lost' ? 'danger' : (status.slot_active ? 'teal' : 'warn')">
                {{ status.slot_wal_status || '—' }}
              </div>
              <div class="d">{{ status.slot_active ? 'active' : 'inactive' }}</div>
            </div>
          </div>
          <div v-if="status.slot_wal_status === 'lost'" class="mt-4 flex items-center space-x-2 text-error-600 dark:text-error-400">
            <ExclamationTriangleIcon class="h-5 w-5" />
            <span class="text-sm font-medium">Replication slot invalidated — the standby must be rebuilt (see runbook).</span>
          </div>
        </div>
      </section>

      <!-- Config -->
      <section class="scard">
        <div class="scard-h">
          <span class="ci"><Cog6ToothIcon /></span>
          <div>
            <b>Standby &amp; Failover Configuration</b>
            <div class="sub">Where the standby lives and how failover is performed</div>
          </div>
        </div>
        <div class="scard-b">
          <div class="setrow">
            <div>
              <div class="t">Enable replication management</div>
              <div class="d">Show status, allow connection tests and (assisted) promotion</div>
            </div>
            <AppSwitch v-model="config.enabled" size="md" />
          </div>

          <div class="sgrid2 mt-4">
            <div>
              <label class="fl">Standby host</label>
              <input class="inp" v-model="config.standby_host" placeholder="10.100.10.151" />
              <p class="fh">IP/hostname of the standby PostgreSQL node</p>
            </div>
            <div>
              <label class="fl">Standby port</label>
              <input class="inp" type="number" v-model.number="config.standby_port" placeholder="5432" />
              <p class="fh">Default 5432</p>
            </div>
          </div>

          <div class="mt-4">
            <label class="fl">Failover mode</label>
            <AppListbox v-model="config.failover_mode" :options="modeOptions" button-class="inp" style="max-width:340px" />
            <p class="fh">{{ modeHelp }}</p>
          </div>

          <div class="mt-4 btnbar" style="margin:0">
            <button @click="test" :disabled="testing || !config.standby_host" class="btn btn-ghost btn-sm">
              <span v-if="testing">Testing...</span><span v-else>Test Connection</span>
            </button>
          </div>
          <div v-if="testResult" class="mt-3 rounded-lg px-4 py-3 text-sm"
               :class="testResult.reachable ? 'bg-success-50 text-success-800 dark:bg-success-900/20 dark:text-success-300'
                                             : 'bg-error-50 text-error-800 dark:bg-error-900/20 dark:text-error-300'">
            <template v-if="testResult.reachable">
              Reachable · {{ testResult.is_standby ? 'is a standby' : 'WARNING: not a standby (already primary?)' }}
              <span v-if="testResult.replay_age_seconds != null"> · replay age {{ fmtLag(testResult.replay_age_seconds) }}</span>
              <div class="mt-1 opacity-70" style="font-family:var(--mono);font-size:11px">{{ testResult.version }}</div>
            </template>
            <template v-else>Not reachable: {{ testResult.error }}</template>
          </div>
        </div>
      </section>

      <!-- Assisted failover -->
      <section class="scard" v-if="config.enabled && config.failover_mode === 'assisted'">
        <div class="scard-h">
          <span class="ci"><BoltIcon /></span>
          <div>
            <b>Assisted Failover</b>
            <div class="sub">Promote the standby to primary and repoint the gateway live</div>
          </div>
        </div>
        <div class="scard-b">
          <div class="rounded-lg px-4 py-3 text-sm bg-warning-50 text-warning-800 dark:bg-warning-900/20 dark:text-warning-300">
            This promotes <b>{{ config.standby_host }}</b> to primary (irreversible without a rebuild) and hot-swaps the
            gateway's database connection to it. Existing VPN tunnels are unaffected. Only run this during a real
            failover or a planned drill.
          </div>
          <div v-if="!confirmPromote" class="mt-4">
            <button @click="confirmPromote = true" :disabled="promoting" class="btn btn-danger btn-sm">
              Promote standby to primary…
            </button>
          </div>
          <div v-else class="mt-4 rounded-lg border border-error-300 dark:border-error-700 p-4">
            <p class="text-sm font-medium mb-3">Type the standby host to confirm promotion:</p>
            <input class="inp" v-model="confirmText" :placeholder="config.standby_host" style="max-width:280px" />
            <div class="btnbar mt-3" style="margin:0">
              <button @click="confirmPromote = false; confirmText = ''" class="btn btn-ghost btn-sm">Cancel</button>
              <button @click="promote" :disabled="promoting || confirmText !== config.standby_host" class="btn btn-danger btn-sm">
                <span v-if="promoting">Promoting…</span><span v-else>Confirm promotion</span>
              </button>
            </div>
          </div>
        </div>
      </section>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { apiRequest } from '@/config/api'
import { useToast } from '@/composables/useToast'
import {
  CircleStackIcon, Cog6ToothIcon, ArrowPathIcon, ExclamationTriangleIcon, BoltIcon,
} from '@heroicons/vue/24/outline'
import AppSwitch from '@/components/ui/AppSwitch.vue'
import AppListbox from '@/components/ui/AppListbox.vue'

const { showToast } = useToast()

const loading = ref(true)
const saving = ref(false)
const testing = ref(false)
const promoting = ref(false)
const confirmPromote = ref(false)
const confirmText = ref('')
const testResult = ref(null)

const config = ref({ enabled: false, standby_host: '', standby_port: 5432, failover_mode: 'manual' })
const status = ref({ role: 'unknown', standbys: [], healthy: false })

const modeOptions = [
  { value: 'manual', label: 'Manual — promote via runbook (CLI)' },
  { value: 'assisted', label: 'Assisted — one-click promote from this UI' },
]
const modeHelp = computed(() =>
  config.value.failover_mode === 'assisted'
    ? 'Enables the guarded one-click promotion below. Promotion is still operator-triggered.'
    : 'Failover is performed manually per docs/postgres_replication_runbook.md. No UI promote button.')

const primaryStandby = computed(() => (status.value.standbys && status.value.standbys[0]) || null)

function fmtLag(s) {
  if (s == null) return '—'
  if (s < 1) return Math.round(s * 1000) + ' ms'
  if (s < 60) return s.toFixed(1) + ' s'
  return Math.round(s / 60) + ' min'
}

async function loadAll() {
  loading.value = true
  try {
    const r = await apiRequest('/api/v1/server/replication', { method: 'GET' })
    if (r.config) config.value = { ...config.value, ...r.config }
    if (r.status) status.value = r.status
  } catch (e) {
    showToast('Failed to load replication status: ' + (e.message || e), 'error')
  } finally {
    loading.value = false
  }
}

async function save() {
  saving.value = true
  try {
    await apiRequest('/api/v1/server/replication/config', { method: 'POST', data: config.value })
    showToast('Replication settings saved', 'success')
    await loadAll()
  } catch (e) {
    showToast('Save failed: ' + (e.message || e), 'error')
  } finally {
    saving.value = false
  }
}

async function test() {
  testing.value = true
  testResult.value = null
  try {
    testResult.value = await apiRequest('/api/v1/server/replication/test', { method: 'POST' })
  } catch (e) {
    testResult.value = { reachable: false, error: e.message || String(e) }
  } finally {
    testing.value = false
  }
}

async function promote() {
  promoting.value = true
  try {
    const r = await apiRequest('/api/v1/server/replication/promote', {
      method: 'POST', data: { confirm: true },
    })
    if (r.promoted && r.repointed) {
      showToast('Standby promoted and gateway repointed to the new primary', 'success')
    } else if (r.promoted) {
      showToast('Standby promoted but live repoint failed — ' + (r.error || 'repoint manually'), 'warning')
    }
    confirmPromote.value = false
    confirmText.value = ''
    await loadAll()
  } catch (e) {
    showToast('Promotion failed: ' + (e.message || e), 'error')
  } finally {
    promoting.value = false
  }
}

onMounted(loadAll)
</script>

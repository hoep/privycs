<template>
  <div class="min-h-screen">
    <div class="phead">
      <div>
        <span class="k">[ NOTIFICATIONS ]</span>
        <h1>Notifications</h1>
        <p class="sub">Alerts of the system, and what was sent to whom.</p>
      </div>
      <div class="phact">
        <button class="btn btn-ghost btn-sm" :disabled="loading" @click="load">
          <ArrowPathIcon :class="['h-4 w-4', loading && 'animate-spin']" /> Refresh
        </button>
      </div>
    </div>

    <div class="tools">
      <div class="seg" role="tablist">
        <button v-for="t in TABS" :key="t.value" role="tab" :aria-selected="tab === t.value" :class="{ on: tab === t.value }" @click="tab = t.value">{{ t.label }}</button>
      </div>
      <template v-if="tab === 'alerts'">
        <AppListbox v-model="severity" :options="severityOptions" aria-label="Severity" class="pick" />
        <AppListbox v-model="category" :options="categoryOptions" aria-label="Category" class="pick" />
      </template>
      <template v-else>
        <AppListbox v-model="channel" :options="CHANNELS" aria-label="Channel" class="pick" />
        <AppListbox v-model="status" :options="STATUSES" aria-label="Status" class="pick" />
      </template>
      <div class="seg ml">
        <button v-for="r in RANGES" :key="r.hours" :class="{ on: hours === r.hours }" @click="hours = r.hours">{{ r.label }}</button>
      </div>
    </div>

    <div class="panel" style="margin:0">
      <div class="ph">
        <h3>{{ tab === 'alerts' ? 'Alerts' : 'Delivery log' }}</h3>
        <div class="pager">
          <span class="pinfo">{{ pageText }}</span>
          <button aria-label="Newer entries" :disabled="offset === 0" @click="goTo(offset - PAGE)"><ChevronLeftIcon /></button>
          <button aria-label="Older entries" :disabled="offset + PAGE >= total" @click="goTo(offset + PAGE)"><ChevronRightIcon /></button>
        </div>
      </div>

      <p v-if="error" class="note err" role="alert">{{ error }}</p>
      <p v-else-if="loading && !rows.length" class="note">Loading…</p>
      <p v-else-if="!rows.length" class="note">{{ emptyText }}</p>
      <div v-else class="overflow-x-auto">
        <table class="tbl">
          <thead v-if="shownTab === 'alerts'"><tr><th>Time</th><th>Severity</th><th>Alert</th><th>Category</th><th>State</th></tr></thead>
          <thead v-else><tr><th>Time</th><th>Status</th><th>Channel</th><th>Notification</th><th>Recipient</th></tr></thead>
          <tbody>
            <tr v-for="row in rows" :key="row.id">
              <td class="time">{{ when(row.created_at) }}</td>
              <template v-if="shownTab === 'alerts'">
                <td><span class="tag" :class="row.severity">{{ row.severity }}</span></td>
                <td class="text"><b>{{ serverText(row.title) }}</b><span>{{ row.message }}</span></td>
                <td>{{ readable(row.category) }}</td>
                <td>{{ stateOf(row) }}</td>
              </template>
              <template v-else>
                <td><span class="tag" :class="row.status === 'failed' ? 'critical' : 'success'">{{ row.status }}</span></td>
                <td>{{ channelName(row.channel) }}</td>
                <td class="text"><b>{{ serverText(row.title) }}</b><span v-if="row.error" class="reason">{{ row.error }}</span><span v-else>{{ serverText(plainText(row.message)) }}</span></td>
                <td>{{ row.user_email || row.user_id }}</td>
              </template>
            </tr>
          </tbody>
        </table>
      </div>
    </div>
  </div>
</template>

<script setup>
import { serverText, tr, wordTitle } from '@/i18n'
import { showDateTime } from '@/utils/dateTime'
import { ref, computed, watch, onMounted } from 'vue'
import { ArrowPathIcon, ChevronLeftIcon, ChevronRightIcon } from '@heroicons/vue/24/outline'
import AppListbox from '@/components/ui/AppListbox.vue'
import { usePersistedRef } from '@/composables/usePersistedRef'
import { apiRequest } from '@/config/api'
import { apiErrorText } from '@/utils/apiErrorText'

const PAGE = 50
const TABS = [{ value: 'alerts', label: tr('Alerts') }, { value: 'deliveries', label: tr('Delivery log') }]
const RANGES = [{ label: '24H', hours: 24 }, { label: '7D', hours: 168 }, { label: '30D', hours: 720 }, { label: '1Y', hours: 8760 }]
const SEVERITIES = ['critical', 'warning', 'info', 'success']
const CHANNELS = [
  { value: '', label: tr('All channels') },
  { value: 'email', label: tr('E-mail') },
  { value: 'pushover', label: tr('Pushover') },
  { value: 'telegram', label: tr('Telegram') },
  { value: 'webhook', label: tr('Webhook') }
]
const STATUSES = [{ value: '', label: tr('Sent and failed') }, { value: 'sent', label: tr('Sent') }, { value: 'failed', label: tr('Failed') }]

const tab = ref('alerts')
const hours = usePersistedRef('privycs:notifications-hours', 168)
const severity = ref('')
const category = ref('')
const channel = ref('')
const status = ref('')

const counts = ref([])
const rows = ref([])
const shownTab = ref('alerts') // the list the rows belong to
const total = ref(0)
const offset = ref(0)
const loading = ref(false)
const error = ref('')

const readable = (name) => {
  const text = String(name || '-').replace(/_/g, ' ')
  return (wordTitle(text)).replace(/^Vpn/, 'VPN')
}
const channelName = (value) => CHANNELS.find((c) => c.value === value)?.label || value
const when = (t) => (t ? showDateTime(t) : '-')
const stateOf = (a) => (a.resolved ? tr('Resolved') : a.acknowledged_at ? tr('Acknowledged') : tr('Open'))

// Pushover messages are stored as they were sent, with markup.
const plainText = (message) => {
  const text = String(message || '')
  if (!text.includes('<')) return text
  return new DOMParser().parseFromString(text.replace(/<br\s*\/?>/gi, ' '), 'text/html').body.textContent.trim()
}

const sum = (list) => list.reduce((n, c) => n + c.count, 0)
const severityOptions = computed(() => [
  { value: '', label: tr('All severities') },
  ...SEVERITIES.map((s) => ({ value: s, label: `${readable(s)} (${sum(counts.value.filter((c) => c.severity === s))})` }))
])
const categoryOptions = computed(() => {
  const names = new Set(counts.value.map((c) => c.category).filter(Boolean))
  if (category.value) names.add(category.value)
  return [{ value: '', label: tr('All categories') }, ...[...names].sort().map((n) => ({ value: n, label: readable(n) }))]
})
const pageText = computed(() => rows.value.length
  ? tr('{0}-{1} of {2}', [(offset.value + 1).toLocaleString(), (offset.value + rows.value.length).toLocaleString(), total.value.toLocaleString()])
  : '')
const emptyText = computed(() => tab.value === 'alerts' ? tr('No alerts for this selection') : tr('Nothing was sent for this selection'))

async function fetchAlerts(page) {
  const query = new URLSearchParams({ hours: hours.value, ...page })
  if (severity.value) query.set('severity', severity.value)
  if (category.value) query.set('category', category.value)
  const [list, numbers] = await Promise.all([
    apiRequest(`/api/v1/alerts/history?${query}`),
    apiRequest(`/api/v1/alerts/history/counts?hours=${hours.value}`)
  ])
  const all = numbers?.counts || []
  return {
    rows: list?.alerts || [],
    counts: all,
    total: sum(all.filter((c) => (!severity.value || c.severity === severity.value) && (!category.value || c.category === category.value)))
  }
}

async function fetchDeliveries(page) {
  const query = new URLSearchParams({ hours: hours.value, ...page })
  if (channel.value) query.set('channel', channel.value)
  if (status.value) query.set('status', status.value)
  const answer = await apiRequest(`/api/v1/alerts/deliveries?${query}`)
  return { rows: answer?.deliveries || [], total: answer?.total || 0 }
}

// A late answer to an older selection must not replace the newer one.
let latest = 0
async function load() {
  const request = ++latest
  const wanted = tab.value
  loading.value = true
  try {
    const page = { limit: PAGE, offset: offset.value }
    const answer = await (wanted === 'alerts' ? fetchAlerts(page) : fetchDeliveries(page))
    if (request !== latest) return
    rows.value = answer.rows
    total.value = answer.total
    if (answer.counts) counts.value = answer.counts
    shownTab.value = wanted
    error.value = ''
  } catch (e) {
    if (request !== latest) return
    rows.value = []
    total.value = 0
    error.value = tr('The list could not be loaded: {0}', [apiErrorText(e)])
  } finally {
    if (request === latest) loading.value = false
  }
}

function goTo(position) {
  offset.value = Math.max(0, position)
  load()
}

watch([tab, hours, severity, category, channel, status], () => goTo(0))
watch(tab, () => { rows.value = [] })
onMounted(load)
</script>

<style scoped>
.tools{display:flex;align-items:center;gap:12px;margin-bottom:20px;flex-wrap:wrap}
.pick{min-width:180px}
.ml{margin-left:auto}
.seg{display:flex;border:1px solid var(--line-2);border-radius:11px;overflow:hidden}
.seg button{font-family:var(--mono);font-size:12.5px;font-weight:600;color:var(--fg-3);background:transparent;border:0;padding:11px 14px;cursor:pointer;transition:.18s;white-space:nowrap}
.seg button:hover{color:var(--fg)}
.seg button.on{background:var(--teal);color:#04231d}
.note{padding:40px 18px;text-align:center;font-size:13px;color:var(--fg-3)}
.note.err{color:var(--danger-fg)}
.time{font-family:var(--mono);font-size:12.5px;color:var(--fg-3);white-space:nowrap}
.text{min-width:260px;max-width:560px;white-space:normal}
.text b{display:block;font-size:13px;font-weight:600;color:var(--fg)}
.text span{display:block;font-size:12.5px;color:var(--fg-3);margin-top:3px;overflow-wrap:anywhere}
.text .reason{color:var(--danger-fg)}
.tag{font-family:var(--mono);font-size:12px;font-weight:600;color:var(--fg-3)}
.tag.critical{color:var(--danger-fg)}
.tag.warning{color:var(--warn-fg)}
.tag.success{color:var(--ok-fg)}
.pager{display:flex;align-items:center;gap:10px}
.pager .pinfo{font-family:var(--mono);font-size:12px;color:var(--fg-3);white-space:nowrap}
.pager button{width:32px;height:32px;border-radius:9px;border:1px solid var(--line-2);background:transparent;color:var(--fg-3);cursor:pointer;display:flex;align-items:center;justify-content:center;transition:.15s}
.pager button:hover:not(:disabled){border-color:var(--line-teal);color:var(--teal)}
.pager button:disabled{opacity:.4;cursor:not-allowed}
.pager button svg{width:15px;height:15px}
@media (max-width:640px){.ml{margin-left:0}.pick{flex:1;min-width:140px}.time{white-space:normal;min-width:84px}}
</style>

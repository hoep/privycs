<template>
  <div class="min-h-screen">
    <div>
      <!-- Header -->
      <div class="phead">
        <div>
          <span class="k">[ AUDIT LOG ]</span>
          <h1>Audit Log</h1>
          <p class="sub">Sign-ins, changes made by users, and security incidents.</p>
        </div>
        <div class="phact">
          <button @click="exportCSV" :disabled="exporting" class="btn btn-ghost btn-sm">
            <ArrowDownTrayIcon class="h-4 w-4" /> Export CSV
          </button>
          <button @click="loadData" :disabled="loading" class="btn btn-ghost btn-sm">
            <ArrowPathIcon :class="['h-4 w-4', loading && 'animate-spin']" /> Refresh
          </button>
        </div>
      </div>

      <!-- KPI cards. The first three own one filters.success value each; clicking
           filters the event table below, clicking the active card clears back to
           all. Event Types counts distinct categories, not rows, so it is inert. -->
      <div class="dx-kpis" v-if="stats">
        <button type="button" class="dx-kpi is-clickable" v-bind="statCard('')">
          <div class="top"><span class="l">Total Events</span><span class="mk" style="background:rgba(0,205,171,.1);color:var(--teal)"><ClipboardDocumentListIcon /></span></div>
          <div class="v tabular-nums">{{ stats.total || 0 }}</div>
          <div class="d">In selected time range</div>
        </button>
        <button type="button" class="dx-kpi is-clickable" v-bind="statCard('true')">
          <div class="top"><span class="l">Successful</span><span class="mk" style="background:rgba(0,205,171,.1);color:var(--teal)"><CheckCircleIcon /></span></div>
          <div class="v tabular-nums" style="color:var(--teal)">{{ stats.success_count || 0 }}</div>
          <div class="d">Authenticated actions</div>
        </button>
        <button type="button" class="dx-kpi is-clickable" style="--acc:linear-gradient(90deg,var(--danger-fg),transparent)" v-bind="statCard('false')">
          <div class="top"><span class="l">Failed</span><span class="mk" style="background:rgba(238,66,61,.12);color:var(--danger-fg)"><ExclamationTriangleIcon /></span></div>
          <div class="v tabular-nums" style="color:var(--danger-fg)">{{ stats.failure_count || 0 }}</div>
          <div class="d">Failed authentications</div>
        </button>
        <div class="dx-kpi">
          <div class="top"><span class="l">Event Types</span><span class="mk" style="background:rgba(0,205,171,.1);color:var(--teal)"><TagIcon /></span></div>
          <div class="v tabular-nums">{{ Object.keys(stats.by_event_type || {}).length }}</div>
          <div class="d">Distinct action categories</div>
        </div>
      </div>

      <!-- Toolbar -->
      <div class="dx-tools">
        <div class="dx-search">
          <MagnifyingGlassIcon />
          <input v-model="filters.search" @input="debouncedLoad" type="text" placeholder="Search user, IP, action, site or entry..." />
        </div>

        <!-- Event type filter -->
        <Menu as="div" class="relative inline-block">
          <MenuButton class="dx-sel">{{ filters.event_type ? filters.event_type : 'All Events' }} <ChevronDownIcon /></MenuButton>
          <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform opacity-100 scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform opacity-100 scale-100" leave-to-class="transform opacity-0 scale-95">
            <MenuItems class="absolute left-0 z-20 mt-2 w-52 origin-top-left dx-menu max-h-72 overflow-y-auto">
              <MenuItem v-slot="{ active }">
                <button :class="{ active }" @click="filters.event_type = ''; reload()">All Events</button>
              </MenuItem>
              <MenuItem v-for="et in sortedEventTypes" :key="et" v-slot="{ active }">
                <button :class="{ active }" @click="filters.event_type = et; reload()">
                  <span class="dot" :class="eventTypeColor(et)"></span>{{ et }}
                </button>
              </MenuItem>
            </MenuItems>
          </transition>
        </Menu>

        <!-- Status filter -->
        <Menu as="div" class="relative inline-block">
          <MenuButton class="dx-sel">{{ filters.success === '' ? 'All Status' : filters.success === 'true' ? 'Success' : 'Failed' }} <ChevronDownIcon /></MenuButton>
          <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform opacity-100 scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform opacity-100 scale-100" leave-to-class="transform opacity-0 scale-95">
            <MenuItems class="absolute left-0 z-20 mt-2 w-40 origin-top-left dx-menu">
              <MenuItem v-slot="{ active }"><button :class="{ active }" @click="filters.success = ''; reload()">All Status</button></MenuItem>
              <MenuItem v-slot="{ active }"><button :class="{ active }" @click="filters.success = 'true'; reload()">Success</button></MenuItem>
              <MenuItem v-slot="{ active }"><button :class="{ active }" @click="filters.success = 'false'; reload()">Failed</button></MenuItem>
            </MenuItems>
          </transition>
        </Menu>

        <label class="dx-sel" style="cursor:pointer;gap:8px">
          <input type="checkbox" v-model="filters.include_system" @change="reload()" />
          System events
        </label>

        <div class="dx-spacer"></div>

        <!-- Time range -->
        <div class="timeseg">
          <button
            v-for="tr in timeRanges"
            :key="tr.value"
            :class="{ on: filters.range === tr.value }"
            @click="filters.range = tr.value; reload()"
          >{{ tr.label }}</button>
        </div>
      </div>

      <!-- Events panel -->
      <div class="panel" style="margin:0">
        <div class="ph">
          <div>
            <h3>Audit Events</h3>
            <div style="font-size:12px;color:var(--fg-3);margin-top:3px">{{ total }} event(s) total</div>
          </div>
          <div v-if="totalPages > 1" class="pager">
            <button @click="prevPage" :disabled="filters.offset === 0"><ChevronLeftIcon /></button>
            <span class="pinfo">{{ filters.offset + 1 }}-{{ Math.min(filters.offset + filters.limit, total) }} of {{ total }}</span>
            <button @click="nextPage" :disabled="filters.offset + filters.limit >= total"><ChevronRightIcon /></button>
          </div>
        </div>

        <div v-if="loadError" class="px-4 pt-4"><p class="load-error" role="alert">{{ loadError }}</p></div>
        <div v-if="loading" class="px-4 py-16 text-center">
          <div class="inline-block h-8 w-8 animate-spin rounded-full border-4 border-solid border-r-transparent" style="border-color:var(--teal);border-right-color:transparent"></div>
        </div>

        <div v-else class="overflow-x-auto">
          <table class="tbl">
            <thead>
              <tr>
                <th><button class="th-sort" @click="toggleSort('created_at')">Time<ChevronDownIcon v-if="filters.sort_by === 'created_at' && filters.sort_order === 'DESC'" /><ChevronUpIcon v-else-if="filters.sort_by === 'created_at' && filters.sort_order === 'ASC'" /></button></th>
                <th><button class="th-sort" @click="toggleSort('email')">User<ChevronDownIcon v-if="filters.sort_by === 'email' && filters.sort_order === 'DESC'" /><ChevronUpIcon v-else-if="filters.sort_by === 'email' && filters.sort_order === 'ASC'" /></button></th>
                <th><button class="th-sort" @click="toggleSort('event_type')">Event<ChevronDownIcon v-if="filters.sort_by === 'event_type' && filters.sort_order === 'DESC'" /><ChevronUpIcon v-else-if="filters.sort_by === 'event_type' && filters.sort_order === 'ASC'" /></button></th>
                <th>Target</th>
                <th>IP Address</th>
                <th><button class="th-sort" @click="toggleSort('success')">Status<ChevronDownIcon v-if="filters.sort_by === 'success' && filters.sort_order === 'DESC'" /><ChevronUpIcon v-else-if="filters.sort_by === 'success' && filters.sort_order === 'ASC'" /></button></th>
                <th>Error</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="event in events" :key="event.id" class="is-row" tabindex="0" title="Show details" @click="selectedEvent = event" @keydown.enter="selectedEvent = event">
                <td class="time-cell">{{ formatTime(event.created_at) }}</td>
                <td class="user-cell" :title="event.email || event.user_id || '-'">{{ formatUserDisplay(event) }}</td>
                <td><span class="ev-dot" :class="{ fail: !event.success }">{{ event.event_type || event.action }}</span></td>
                <td class="target-cell" :title="targetOf(event)">{{ targetOf(event) || '-' }}</td>
                <td class="ip-cell">{{ ['127.0.0.1/32', '127.0.0.1', '::1'].includes(event.ip_address) ? 'system' : (event.ip_address || '-') }}</td>
                <td><span :class="event.success ? 'st-ok' : 'st-fail'">{{ event.success ? 'Success' : 'Failed' }}</span></td>
                <td class="err-cell">{{ event.error_message || '' }}</td>
              </tr>
              <tr v-if="events.length === 0 && !loading">
                <td colspan="7" style="text-align:center;padding:48px 18px;color:var(--fg-3);font-size:13px">{{ loadError ? 'The audit log could not be loaded' : 'No audit events found' }}</td>
              </tr>
            </tbody>
          </table>
        </div>

        <div v-if="!loading && total > 0" class="tbl-tools" style="border-top:1px solid var(--line);border-bottom:0">
          <span class="mono" style="font-size:11px;color:var(--fg-4)">
            Showing {{ filters.offset + 1 }} to {{ Math.min(filters.offset + filters.limit, total) }} of {{ total }} event(s)
          </span>
        </div>
      </div>
    </div>

    <!-- Detail Modal -->
    <TransitionRoot as="template" :show="!!selectedEvent">
      <Dialog as="div" class="relative z-50" @close="selectedEvent = null">
        <TransitionChild
          as="template"
          enter="ease-out duration-300"
          enter-from="opacity-0"
          enter-to="opacity-100"
          leave="ease-in duration-200"
          leave-from="opacity-100"
          leave-to="opacity-0"
        >
          <div class="fixed inset-0 bg-overlay transition-opacity" />
        </TransitionChild>

        <div class="fixed inset-0 z-10 overflow-y-auto">
          <div class="flex min-h-full items-end justify-center p-4 text-center sm:items-center sm:p-0">
            <TransitionChild
              as="template"
              enter="ease-out duration-300"
              enter-from="opacity-0 translate-y-4 sm:translate-y-0 sm:scale-95"
              enter-to="opacity-100 translate-y-0 sm:scale-100"
              leave="ease-in duration-200"
              leave-from="opacity-100 translate-y-0 sm:scale-100"
              leave-to="opacity-0 translate-y-4 sm:translate-y-0 sm:scale-95"
            >
              <DialogPanel class="dlg dlg--md">
                <div class="dlg-head">
                  <span class="gi"><DocumentMagnifyingGlassIcon aria-hidden="true" /></span>
                  <div>
                    <span class="k"><span class="br">[</span> AUDIT LOG <span class="br">]</span></span>
                    <DialogTitle as="h3">Event Details</DialogTitle>
                    <p class="sub">Full detail record for this audit log entry.</p>
                  </div>
                  <button type="button" class="x" aria-label="Close" @click="selectedEvent = null">
                    <XMarkIcon aria-hidden="true" />
                  </button>
                </div>

                <div class="dlg-body">
                  <div v-if="selectedEvent" class="space-y-3 text-sm">
                    <div class="grid grid-cols-2 gap-3">
                      <div><span class="text-text-tertiary">Event:</span> <span class="text-text font-medium ml-1">{{ selectedEvent.event_type }}</span></div>
                      <div><span class="text-text-tertiary">Status:</span> <span class="ml-1 font-medium" :class="selectedEvent.success ? 'text-success-600' : 'text-danger-600'">{{ selectedEvent.success ? 'Success' : 'Failed' }}</span></div>
                      <div><span class="text-text-tertiary">User:</span> <span class="text-text ml-1">{{ selectedEvent.email || '-' }}</span></div>
                      <div><span class="text-text-tertiary">IP:</span> <span class="text-text font-mono ml-1">{{ selectedEvent.ip_address || '-' }}</span></div>
                      <div v-if="targetOf(selectedEvent)"><span class="text-text-tertiary">Target:</span> <span class="text-text ml-1 break-all">{{ targetOf(selectedEvent) }}</span></div>
                      <div v-if="selectedEvent.agent_id"><span class="text-text-tertiary">Site:</span> <span class="text-text ml-1">{{ selectedEvent.agent_id }}</span></div>
                      <div class="col-span-2"><span class="text-text-tertiary">Time:</span> <span class="text-text ml-1">{{ showDateTime(selectedEvent.created_at) }}</span></div>
                    </div>
                    <div v-if="selectedEvent.error_message" class="bg-danger-50 dark:bg-danger-900/20 border border-danger-200 dark:border-danger-800 rounded-lg p-3">
                      <p class="text-xs font-medium text-danger-700 dark:text-danger-300">{{ selectedEvent.error_message }}</p>
                    </div>
                    <div v-if="selectedEvent.user_agent" class="text-xs text-text-tertiary truncate">{{ selectedEvent.user_agent }}</div>
                    <div v-if="changes.length" class="bg-surface-secondary rounded-lg p-3 overflow-x-auto">
                      <p class="text-xs font-medium text-text-secondary mb-1">Changes</p>
                      <table class="chg">
                        <thead><tr><th>Field</th><th>Before</th><th>After</th></tr></thead>
                        <tbody>
                          <tr v-for="c in changes" :key="c.field"><td>{{ c.field }}</td><td>{{ c.before }}</td><td>{{ c.after }}</td></tr>
                        </tbody>
                      </table>
                    </div>
                    <div v-if="selectedEvent.metadata" class="bg-surface-secondary rounded-lg p-3">
                      <p class="text-xs font-medium text-text-secondary mb-1">Metadata</p>
                      <pre class="text-xs font-mono text-text-secondary overflow-x-auto">{{ JSON.stringify(selectedEvent.metadata, null, 2) }}</pre>
                    </div>
                  </div>
                </div>

                <div class="dlg-foot dlg-foot--end">
                  <div class="foot-btns">
                    <button type="button" class="btn btn-ghost" @click="selectedEvent = null">Close</button>
                  </div>
                </div>
              </DialogPanel>
            </TransitionChild>
          </div>
        </div>
      </Dialog>
    </TransitionRoot>
  </div>
</template>

<script setup>
import { serverText, tr } from '@/i18n'
import { showDate, showDateTime, showTime } from '@/utils/dateTime'
import { ref, reactive, computed, onMounted, onUnmounted, toRef, watch } from 'vue'
import { Menu, MenuButton, MenuItem, MenuItems, TransitionRoot, TransitionChild, Dialog, DialogPanel, DialogTitle } from '@headlessui/vue'
import { ClipboardDocumentListIcon, ArrowPathIcon, ArrowDownTrayIcon, MagnifyingGlassIcon, ChevronDownIcon, ChevronUpIcon, ChevronUpDownIcon, ChevronLeftIcon, ChevronRightIcon, CheckCircleIcon, ExclamationTriangleIcon, TagIcon, DocumentMagnifyingGlassIcon, XMarkIcon } from '@heroicons/vue/24/outline'
import { apiRequest } from '@/config/api'
import { useStatCardFilter } from '@/composables/useStatCardFilter.js'
import { useToast } from '@/composables/useToast'
import { apiErrorText } from '@/utils/apiErrorText'
import { auditChanges } from '@/utils/auditChanges'

const toast = useToast()

const loading = ref(true)
const events = ref([])
const total = ref(0)
const stats = ref(null)
const selectedEvent = ref(null)
const loadError = ref('')
const exporting = ref(false)
const changes = computed(() => auditChanges(selectedEvent.value))
const eventTypes = ref(['login', 'logout', 'failed_login', 'user_updated'])
// Distinct event types (real DB values) rendered A->Z, case-insensitive.
const sortedEventTypes = computed(() =>
  [...(eventTypes.value ?? [])].sort((a, b) =>
    String(a).localeCompare(String(b), undefined, { sensitivity: 'base', numeric: true }))
)

const timeRanges = [
  { label: '1H', value: '1h' },
  { label: '24H', value: '24h' },
  { label: '7D', value: '7d' },
  { label: '30D', value: '30d' },
  { label: '90D', value: '90d' },
  { label: tr('ALL'), value: 'all' },
]

// Persist the selected time range across reloads/navigation.
const AUDIT_RANGE_KEY = 'privycs:audit-time-range'
const loadStoredRange = () => {
  try {
    const s = localStorage.getItem(AUDIT_RANGE_KEY)
    if (s) return JSON.parse(s)
  } catch { /* ignore corrupt/inaccessible storage */ }
  return '7d'
}

const filters = reactive({
  search: '',
  event_type: '',
  success: '',
  range: loadStoredRange(),
  sort_by: 'created_at',
  sort_order: 'DESC',
  limit: 20,
  offset: 0,
  // Automatic commands of the built-in "system" user (DNS sync and the
  // like) are hidden unless asked for; they outnumber everything else.
  include_system: false,
})

// KPI cards drive the same filters.success as the toolbar status dropdown. The
// table is server-paginated, so a filter change has to rewind the offset and
// refetch -- there is no watcher doing it.
const { statCard } = useStatCardFilter(toRef(filters, 'success'), {
  onChange: () => reload(),
})

watch(() => filters.range, (v) => {
  try { localStorage.setItem(AUDIT_RANGE_KEY, JSON.stringify(v)) } catch { /* ignore quota/availability */ }
})

const totalPages = computed(() => Math.ceil(total.value / filters.limit))

let searchTimeout = null
function debouncedLoad() {
  clearTimeout(searchTimeout)
  searchTimeout = setTimeout(reload, 300)
}
onUnmounted(() => clearTimeout(searchTimeout))

// Every changed filter starts at the first page: a later page of the old list
// may not exist in the new one.
function reload() {
  filters.offset = 0
  loadData()
}

function targetOf(event) {
  return event.resource_name || event.resource_id || event.agent_id || ''
}

function toggleSort(col) {
  if (filters.sort_by === col) {
    filters.sort_order = filters.sort_order === 'DESC' ? 'ASC' : 'DESC'
  } else {
    filters.sort_by = col
    filters.sort_order = 'DESC'
  }
  reload()
}

function prevPage() {
  filters.offset = Math.max(0, filters.offset - filters.limit)
  loadData()
}
function nextPage() {
  filters.offset += filters.limit
  loadData()
}

// Compress a user identifier so the audit-log User column stays inside its
// header width even with long emails. Emails get a head…@domain pattern;
// non-emails just get a hard cap. The full value is exposed via a title
// attribute on the cell so hovering reveals the original string.
function formatUserDisplay(event) {
  const raw = event.email || event.user_id || '-'
  if (raw === '-' || raw.length <= 24) return raw
  const at = raw.indexOf('@')
  if (at > 0) {
    const local = raw.slice(0, at)
    const domain = raw.slice(at)
    const localBudget = Math.max(1, 24 - domain.length - 1)
    if (local.length > localBudget) {
      return local.slice(0, localBudget) + '…' + domain
    }
    return raw
  }
  return raw.slice(0, 23) + '…'
}

function formatTime(t) {
  if (!t) return '-'
  const d = new Date(t)
  const now = new Date()
  const diff = (now - d) / 1000
  if (diff < 60) return tr('just now')
  if (diff < 3600) return tr('{0}m ago', [Math.floor(diff / 60)])
  if (diff < 86400) return tr('{0}h ago', [Math.floor(diff / 3600)])
  return showDate(d) + ' ' + showTime(d, { seconds: false })
}

function eventTypeColor(type) {
  switch (type) {
    case 'login': return 'bg-success-500'
    case 'logout': return 'bg-info-500'
    case 'failed_login': return 'bg-danger-500'
    case 'user_updated': return 'bg-warning-500'
    default: return 'bg-text-tertiary'
  }
}

const RANGE_HOURS = { '1h': 1, '24h': 24, '7d': 7 * 24, '30d': 30 * 24, '90d': 90 * 24 }

// The filters of the page, for the list, its numbers and the export alike.
function filterParams() {
  const params = new URLSearchParams()
  if (filters.search) params.set('search', filters.search)
  if (filters.event_type) params.set('event_type', filters.event_type)
  if (filters.success) params.set('success', filters.success)
  if (filters.include_system) params.set('include_system', 'true')
  const hours = RANGE_HOURS[filters.range]
  params.set('start', hours ? new Date(Date.now() - hours * 3600 * 1000).toISOString() : '1970-01-01T00:00:00Z')
  return params
}

// Only the answer to the latest request counts: a slow older one must not
// replace the list of the filter chosen since.
let latestLoad = 0

async function loadData() {
  const load = ++latestLoad
  loading.value = true
  try {
    const page = filterParams()
    for (const key of ['limit', 'offset', 'sort_by', 'sort_order']) page.set(key, filters[key])
    const [eventsData, statsData] = await Promise.all([
      apiRequest(`/api/v1/audit/log?${page}`),
      apiRequest(`/api/v1/audit/stats?${filterParams()}`)
    ])
    if (load !== latestLoad) return

    loadError.value = ''
    events.value = eventsData.events || []
    total.value = eventsData.total || 0
    stats.value = statsData
    const types = Object.keys(statsData.by_event_type || {})
    if (types.length > 0) eventTypes.value = types
  } catch (e) {
    if (load !== latestLoad) return
    // No entries is a statement about the log; it must not stand for a failure.
    events.value = []
    total.value = 0
    stats.value = null
    loadError.value = apiErrorText(e)
  } finally {
    if (load === latestLoad) loading.value = false
  }
}

async function exportCSV() {
  exporting.value = true
  try {
    const response = await fetch(`/api/v1/audit/export?${filterParams()}`, { credentials: 'include' })
    if (!response.ok) {
      const body = await response.json().catch(() => ({}))
      throw new Error(serverText(body.message || body.error) || `HTTP ${response.status}`)
    }
    const url = URL.createObjectURL(await response.blob())
    const link = document.createElement('a')
    link.href = url
    link.download = 'audit_log.csv'
    link.click()
    URL.revokeObjectURL(url)
    const count = Number(response.headers.get('X-Audit-Total'))
    const limit = Number(response.headers.get('X-Audit-Limit'))
    if (limit && count > limit) {
      toast.warning(tr('{0} entries match, the file holds only the newest {1}. Choose a shorter period for the rest.', [count, limit]))
    }
  } catch (e) {
    toast.error(tr('Export failed: {0}', [apiErrorText(e)]))
  } finally {
    exporting.value = false
  }
}

onMounted(loadData)
</script>

<style scoped>
/* ===== Audit Log (mock) — .dx-kpi/.panel/.tbl/.tbl-tools are global ===== */
/* Toolbar */
.dx-tools{display:flex;align-items:center;gap:12px;margin-bottom:20px;flex-wrap:wrap}
.dx-search{position:relative;flex:1;min-width:200px;max-width:380px}
.dx-search svg{position:absolute;left:14px;top:50%;transform:translateY(-50%);width:16px;height:16px;color:var(--fg-4)}
.dx-search input{width:100%;font-family:var(--sans);font-size:14px;color:var(--fg);background:var(--surface-2);border:1px solid var(--line-2);border-radius:11px;padding:12px 14px 12px 40px;outline:none}
:global(body.light) .dx-search input{background:#fff}
.dx-search input:focus{border-color:var(--teal);box-shadow:0 0 0 3px rgba(0,205,171,.15)}
.dx-spacer{flex:1}
.dx-sel{display:inline-flex;align-items:center;gap:9px;font-size:14px;color:var(--fg-2);background:var(--surface-2);border:1px solid var(--line-2);border-radius:11px;padding:12px 15px;cursor:pointer;transition:.2s;white-space:nowrap}
:global(body.light) .dx-sel{background:#fff}
.dx-sel:hover{border-color:var(--line-teal)}
.dx-sel svg{width:14px;height:14px;color:var(--fg-4)}
.timeseg{display:flex;border:1px solid var(--line-2);border-radius:11px;overflow:hidden}
.timeseg button{font-family:var(--mono);font-size:12.5px;font-weight:600;color:var(--fg-3);background:transparent;border:0;padding:11px 14px;cursor:pointer;transition:.18s}
.timeseg button:hover{color:var(--fg)}
.timeseg button.on{background:var(--teal);color:#04231d}

/* Filter dropdown */
.dx-menu{min-width:180px;background:var(--card);border:1px solid var(--line-2);border-radius:12px;box-shadow:0 22px 50px -18px rgba(0,0,0,.6);overflow:hidden;padding:7px}
:global(body.light) .dx-menu{background:#fff}
.dx-menu :deep(button){display:flex;align-items:center;gap:9px;width:100%;font-size:13.5px;color:var(--fg-2);padding:11px 13px;border-radius:9px;background:transparent;border:0;cursor:pointer;text-align:left;transition:.15s}
.dx-menu :deep(button:hover),.dx-menu :deep(.active){background:rgba(0,205,171,.1);color:var(--teal)}
.dx-menu :deep(.dot){width:8px;height:8px;border-radius:50%;flex:none}

/* Sortable headers */
.th-sort{display:inline-flex;align-items:center;gap:6px;background:transparent;border:0;cursor:pointer;font:inherit;color:inherit;letter-spacing:inherit;text-transform:inherit;padding:0}
.th-sort:hover{color:var(--fg-2)}
.th-sort svg{width:13px;height:13px;color:var(--fg-4)}

/* Table cells */
.ev-dot{display:inline-flex;align-items:center;gap:8px;font-family:var(--mono);font-size:13px;color:var(--fg)}
.ev-dot::before{content:"";width:7px;height:7px;border-radius:50%;background:var(--teal);box-shadow:0 0 6px var(--teal);flex:none}
.ev-dot.fail::before{background:var(--danger-fg);box-shadow:0 0 6px var(--danger-fg)}
.user-cell{font-family:var(--mono);font-size:13px;color:var(--fg);max-width:14rem;overflow:hidden;text-overflow:ellipsis;white-space:nowrap}
.ip-cell{font-family:var(--mono);font-size:12.5px;color:var(--fg-2)}
.time-cell{font-family:var(--mono);font-size:12.5px;color:var(--fg-3);white-space:nowrap}
.st-ok{font-family:var(--mono);font-size:12.5px;font-weight:600;color:var(--ok-fg)}
.st-fail{font-family:var(--mono);font-size:12.5px;font-weight:600;color:var(--danger-fg)}
.err-cell{font-family:var(--mono);font-size:12px;color:var(--danger-fg);max-width:220px;overflow:hidden;text-overflow:ellipsis;white-space:nowrap}

.target-cell{font-size:13px;color:var(--fg-2);max-width:14rem;overflow:hidden;text-overflow:ellipsis;white-space:nowrap}
.is-row{cursor:pointer}
.load-error{color:var(--danger-fg);font-size:13px}
.chg{width:100%;font-family:var(--mono);font-size:12px;color:var(--fg-2)}
.chg th{text-align:left;color:var(--fg-3);font-weight:500}
.chg th,.chg td{padding:3px 10px 3px 0;vertical-align:top;word-break:break-word}

/* Pager */
.pager{display:flex;align-items:center;gap:10px}
.pager .pinfo{font-family:var(--mono);font-size:12px;color:var(--fg-3);white-space:nowrap}
.pager button{width:32px;height:32px;border-radius:9px;border:1px solid var(--line-2);background:transparent;color:var(--fg-3);cursor:pointer;display:flex;align-items:center;justify-content:center;transition:.15s}
.pager button:hover:not(:disabled){border-color:var(--line-teal);color:var(--teal)}
.pager button:disabled{opacity:.4;cursor:not-allowed}
.pager button svg{width:15px;height:15px}
</style>

<template>
  <div>
    <!-- KPI strip (4 cards: Total Flows, Unique Destinations, TCP, UDP) -->
    <div class="dx-kpis">
      <div class="dx-kpi">
        <div class="top">
          <span class="l">Total Flows</span>
          <span class="mk"><ArrowsRightLeftIcon /></span>
        </div>
        <div class="v">{{ formatNumber(flowSummary.total_flows) }}</div>
        <div class="d">Total connections in time range</div>
      </div>
      <div class="dx-kpi">
        <div class="top">
          <span class="l">Unique Destinations</span>
          <span class="mk"><GlobeAltIcon /></span>
        </div>
        <div class="v">{{ formatNumber(flowSummary.unique_destinations) }}</div>
        <div class="d">Distinct destination IPs</div>
      </div>
      <div class="dx-kpi">
        <div class="top">
          <span class="l">TCP Flows</span>
          <span class="mk"><SignalIcon /></span>
        </div>
        <div class="v">{{ formatNumber(flowSummary.protocols?.tcp || 0) }}</div>
        <div class="d">TCP connection flows</div>
      </div>
      <div class="dx-kpi">
        <div class="top">
          <span class="l">UDP Flows</span>
          <span class="mk"><SignalIcon /></span>
        </div>
        <div class="v">{{ formatNumber(flowSummary.protocols?.udp || 0) }}</div>
        <div class="d">UDP connection flows</div>
      </div>
    </div>

    <!-- Toolbar -->
    <div class="dx-tools">
      <!-- Agent Filter (HeadlessUI Menu) -->
      <Menu as="div" class="relative inline-block">
        <MenuButton class="dx-sel">
          {{ selectedAgentLabel }}
          <ChevronDownIcon />
        </MenuButton>
        <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform scale-100" leave-to-class="transform opacity-0 scale-95">
          <MenuItems class="absolute left-0 z-[9999] mt-2 w-56 origin-top-left dx-menu max-h-72">
            <MenuItem v-slot="{ active }">
              <button @click="filters.agent_id = ''; fetchData()" :class="[{ active }]">
                <ServerIcon />
                All Agents
              </button>
            </MenuItem>
            <MenuItem v-for="a in sortedAgents" :key="a.agent_id" v-slot="{ active }">
              <button @click="filters.agent_id = a.agent_id; fetchData()" :class="[{ active }]">
                <ServerIcon />
                {{ a.agent_id }}
              </button>
            </MenuItem>
          </MenuItems>
        </transition>
      </Menu>

      <!-- Protocol Filter (HeadlessUI Menu) -->
      <Menu as="div" class="relative inline-block">
        <MenuButton class="dx-sel">
          {{ filters.protocol ? filters.protocol.toUpperCase() : 'All Protocols' }}
          <ChevronDownIcon />
        </MenuButton>
        <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform scale-100" leave-to-class="transform opacity-0 scale-95">
          <MenuItems class="absolute left-0 z-[9999] mt-2 w-44 origin-top-left dx-menu">
            <MenuItem v-slot="{ active }">
              <button @click="filters.protocol = ''; fetchData()" :class="[{ active }]">
                <SignalIcon />
                All Protocols
              </button>
            </MenuItem>
            <MenuItem v-slot="{ active }">
              <button @click="filters.protocol = 'tcp'; fetchData()" :class="[{ active }]">
                <SignalIcon />
                TCP
              </button>
            </MenuItem>
            <MenuItem v-slot="{ active }">
              <button @click="filters.protocol = 'udp'; fetchData()" :class="[{ active }]">
                <SignalIcon />
                UDP
              </button>
            </MenuItem>
            <MenuItem v-slot="{ active }">
              <button @click="filters.protocol = 'icmp'; fetchData()" :class="[{ active }]">
                <SignalIcon />
                ICMP
              </button>
            </MenuItem>
          </MenuItems>
        </transition>
      </Menu>

      <!-- Port Filter -->
      <div class="dx-search" style="max-width:140px">
        <MagnifyingGlassIcon />
        <input v-model="filters.dst_port" type="text" placeholder="Port..." @keyup.enter="fetchData()" />
      </div>

      <div class="dx-spacer"></div>

      <!-- Time Range Selector (1H/1D/1W/1M/1Y) -->
      <div class="timeseg">
        <button
          v-for="range in timeRanges"
          :key="range.value"
          @click="selectTimeRange(range.value)"
          :class="{ on: filters.time_range === range.value }"
        >
          {{ range.label }}
        </button>
      </div>

      <!-- Data Source Badge -->
      <span class="dx-sel">
        <Bars3BottomLeftIcon />
        {{ flowData.table === 'traffic_flows_timeseries' ? 'Raw Data' : 'Aggregated' }}
        <span style="color:var(--fg-4)">({{ sortedFlows.length }})</span>
      </span>

      <!-- Refresh -->
      <button @click="fetchData()" class="dx-sel">
        <ArrowPathIcon :class="refreshing && 'animate-spin'" />
        Refresh
      </button>
    </div>

    <!-- Flows Table (header sorting, pagination 20/page) -->
    <div class="panel" style="margin:0 0 18px">
      <div class="ph">
        <div>
          <h3>Traffic Flows <span style="font-family:var(--mono);font-size:12px;color:var(--fg-4);font-weight:400">({{ flowData.table }})</span></h3>
        </div>
        <div v-if="totalPages > 1" class="pager">
          <button @click="currentPage = Math.max(1, currentPage - 1)" :disabled="currentPage === 1">
            <ChevronLeftIcon />
          </button>
          <span class="pinfo">
            {{ ((currentPage - 1) * pageSize) + 1 }}-{{ Math.min(currentPage * pageSize, sortedFlows.length) }} of {{ sortedFlows.length }}
          </span>
          <button @click="currentPage = Math.min(totalPages, currentPage + 1)" :disabled="currentPage === totalPages">
            <ChevronRightIcon />
          </button>
        </div>
      </div>
      <table class="tbl">
        <thead>
          <tr>
            <th>
              <button @click="sortBy('time')" class="sortbtn">
                Time
                <ChevronDownIcon v-if="sortColumn === 'time' && sortOrder === 'desc'" class="sortic" />
                <ChevronUpIcon v-else-if="sortColumn === 'time' && sortOrder === 'asc'" class="sortic" />
                <ChevronUpDownIcon v-else class="sortic dim" />
              </button>
            </th>
            <th>
              <button @click="sortBy('agent_id')" class="sortbtn">
                Agent
                <ChevronDownIcon v-if="sortColumn === 'agent_id' && sortOrder === 'desc'" class="sortic" />
                <ChevronUpIcon v-else-if="sortColumn === 'agent_id' && sortOrder === 'asc'" class="sortic" />
                <ChevronUpDownIcon v-else class="sortic dim" />
              </button>
            </th>
            <th>
              <button @click="sortBy('protocol')" class="sortbtn">
                Protocol
                <ChevronDownIcon v-if="sortColumn === 'protocol' && sortOrder === 'desc'" class="sortic" />
                <ChevronUpIcon v-else-if="sortColumn === 'protocol' && sortOrder === 'asc'" class="sortic" />
                <ChevronUpDownIcon v-else class="sortic dim" />
              </button>
            </th>
            <th>
              <button @click="sortBy('src_ip')" class="sortbtn">
                Source
                <ChevronDownIcon v-if="sortColumn === 'src_ip' && sortOrder === 'desc'" class="sortic" />
                <ChevronUpIcon v-else-if="sortColumn === 'src_ip' && sortOrder === 'asc'" class="sortic" />
                <ChevronUpDownIcon v-else class="sortic dim" />
              </button>
            </th>
            <th>
              <button @click="sortBy('dst_ip')" class="sortbtn">
                Destination:Port
                <ChevronDownIcon v-if="sortColumn === 'dst_ip' && sortOrder === 'desc'" class="sortic" />
                <ChevronUpIcon v-else-if="sortColumn === 'dst_ip' && sortOrder === 'asc'" class="sortic" />
                <ChevronUpDownIcon v-else class="sortic dim" />
              </button>
            </th>
            <th>Process</th>
            <th style="text-align:right">
              <button @click="sortBy('rx_bytes')" class="sortbtn">
                RX
                <ChevronDownIcon v-if="sortColumn === 'rx_bytes' && sortOrder === 'desc'" class="sortic" />
                <ChevronUpIcon v-else-if="sortColumn === 'rx_bytes' && sortOrder === 'asc'" class="sortic" />
                <ChevronUpDownIcon v-else class="sortic dim" />
              </button>
            </th>
            <th style="text-align:right">
              <button @click="sortBy('tx_bytes')" class="sortbtn">
                TX
                <ChevronDownIcon v-if="sortColumn === 'tx_bytes' && sortOrder === 'desc'" class="sortic" />
                <ChevronUpIcon v-else-if="sortColumn === 'tx_bytes' && sortOrder === 'asc'" class="sortic" />
                <ChevronUpDownIcon v-else class="sortic dim" />
              </button>
            </th>
            <th style="text-align:right">
              <button @click="sortBy('connection_count')" class="sortbtn">
                Conns
                <ChevronDownIcon v-if="sortColumn === 'connection_count' && sortOrder === 'desc'" class="sortic" />
                <ChevronUpIcon v-else-if="sortColumn === 'connection_count' && sortOrder === 'asc'" class="sortic" />
                <ChevronUpDownIcon v-else class="sortic dim" />
              </button>
            </th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="(flow, idx) in paginatedFlows" :key="idx">
            <td class="mono-cell" style="white-space:nowrap">{{ formatFlowTime(flow.time) }}</td>
            <td class="mono-cell" style="color:var(--fg)">{{ getAgentName(flow.agent_id) }}</td>
            <td>
              <span class="proto" :class="flow.protocol">{{ flow.protocol }}</span>
            </td>
            <td class="mono-cell">
              <template v-if="flow.src_device_name">
                <span style="color:var(--fg);font-family:var(--sans)">{{ flow.src_device_name }}</span>
                <span class="flow-ip-sub">{{ flow.src_ip }}</span>
              </template>
              <template v-else>{{ flow.src_ip || '-' }}</template>
            </td>
            <td class="mono-cell">
              <template v-if="flow.dst_device_name">
                <span style="color:var(--fg);font-family:var(--sans)">{{ flow.dst_device_name }}</span>
                <span class="flow-ip-sub">{{ flow.dst_ip }}:{{ flow.dst_port }}</span>
              </template>
              <template v-else>{{ flow.dst_ip }}:{{ flow.dst_port }}</template>
            </td>
            <td class="mono-cell">{{ flow.process_name || '-' }}</td>
            <td class="mono-cell" style="text-align:right">{{ formatBytes(flow.rx_bytes) }}</td>
            <td class="mono-cell" style="text-align:right">{{ formatBytes(flow.tx_bytes) }}</td>
            <td class="mono-cell" style="text-align:right;color:var(--fg)">{{ flow.connection_count }}</td>
          </tr>
          <tr v-if="flows.length === 0">
            <td colspan="9" style="text-align:center;color:var(--fg-3);padding:34px 18px">
              No traffic flows found for the selected filters and time range.
            </td>
          </tr>
        </tbody>
      </table>
      <div class="tbl-tools" style="border-top:1px solid var(--line);border-bottom:0">
        <span class="mono" style="font-size:11px;color:var(--fg-4)">{{ sortedFlows.length }} item(s)</span>
      </div>
    </div>

    <!-- Top Destinations -->
    <div class="panel" style="margin:0">
      <div class="ph"><h3>Top Destinations</h3></div>
      <div class="pb">
        <div class="topdst">
          <div v-for="(dest, idx) in topDestinations" :key="idx" class="td-row">
            <span class="td-rank">#{{ idx + 1 }}</span>
            <div class="td-body">
              <div class="td-head">
                <span class="td-ip">{{ dest.dst_ip }}:{{ dest.dst_port }}</span>
                <span class="td-conns">{{ formatNumber(dest.connection_count) }} connections</span>
              </div>
              <div class="td-bar"><i :style="{ width: destBarWidth(dest) }"></i></div>
            </div>
          </div>
          <div v-if="topDestinations.length === 0" style="text-align:center;color:var(--fg-3);font-size:13px;padding:18px 0">
            No destination data available.
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, watch } from 'vue'
import { Menu, MenuButton, MenuItem, MenuItems } from '@headlessui/vue'
import {
  ArrowsRightLeftIcon,
  GlobeAltIcon,
  SignalIcon,
  ArrowPathIcon,
  ChevronDownIcon,
  ChevronUpIcon,
  ChevronUpDownIcon,
  ChevronLeftIcon,
  ChevronRightIcon,
  ServerIcon,
  MagnifyingGlassIcon,
  Bars3BottomLeftIcon
} from '@heroicons/vue/24/outline'
import {
  listFlows, getTopDestinations, getFlowSummary,
  type TrafficFlow, type TopDestination, type FlowSummary
} from '@/services/trafficFlowApi'

const flows = ref<TrafficFlow[]>([])
const topDestinations = ref<TopDestination[]>([])
const flowSummary = ref<FlowSummary>({
  total_flows: 0, unique_destinations: 0, total_rx_bytes: 0, total_tx_bytes: 0, protocols: {}, table: ''
})
const flowData = ref({ table: '' })
const agents = ref<{ agent_id: string; hostname: string }[]>([])
const refreshing = ref(false)

const filters = ref({
  agent_id: '',
  protocol: '',
  time_range: '1h',
  dst_port: ''
})

const timeRanges = [
  { label: '1H', value: '1h' },
  { label: '1D', value: '24h' },
  { label: '1W', value: '7d' },
  { label: '1M', value: '30d' },
  { label: '1Y', value: '365d' }
]

// --- Sorting (3-state: asc -> desc -> clear) ---
const sortColumn = ref<string | null>(null)
const sortOrder = ref<'asc' | 'desc' | null>(null)
const pageSize = 20
const currentPage = ref(1)

const sortBy = (column: string) => {
  if (sortColumn.value === column) {
    if (sortOrder.value === 'asc') sortOrder.value = 'desc'
    else if (sortOrder.value === 'desc') { sortColumn.value = null; sortOrder.value = null }
  } else {
    sortColumn.value = column; sortOrder.value = 'asc'
  }
  currentPage.value = 1
}

const sortedFlows = computed(() => {
  let result = [...flows.value]
  if (sortColumn.value && sortOrder.value) {
    const col = sortColumn.value
    const dir = sortOrder.value === 'asc' ? 1 : -1
    result.sort((a: any, b: any) => {
      const av = a[col] ?? ''
      const bv = b[col] ?? ''
      if (typeof av === 'number' && typeof bv === 'number') return (av - bv) * dir
      return String(av).localeCompare(String(bv)) * dir
    })
  }
  return result
})

const totalPages = computed(() => Math.ceil(sortedFlows.value.length / pageSize))
const paginatedFlows = computed(() => {
  const start = (currentPage.value - 1) * pageSize
  return sortedFlows.value.slice(start, start + pageSize)
})

watch(sortColumn, () => { currentPage.value = 1 })

const sortedAgents = computed(() =>
  [...agents.value].sort((a, b) =>
    String(a.agent_id ?? '').localeCompare(String(b.agent_id ?? ''), undefined, { sensitivity: 'base', numeric: true })
  )
)

const selectedAgentLabel = computed(() => {
  if (!filters.value.agent_id) return 'All Agents'
  const agent = agents.value.find(a => a.agent_id === filters.value.agent_id)
  return agent?.agent_id || filters.value.agent_id
})

// --- Formatting ---
const formatNumber = (n: number) => {
  if (n >= 1000000) return (n / 1000000).toFixed(1) + 'M'
  if (n >= 1000) return (n / 1000).toFixed(1) + 'K'
  return String(n || 0)
}

const formatBytes = (bytes: number) => {
  if (!bytes) return '0 B'
  const units = ['B', 'KB', 'MB', 'GB']
  let i = 0; let val = bytes
  while (val >= 1024 && i < units.length - 1) { val /= 1024; i++ }
  return val.toFixed(i > 0 ? 1 : 0) + ' ' + units[i]
}

const formatFlowTime = (t: string) => {
  if (!t) return '-'
  return new Date(t).toLocaleString()
}

const getAgentName = (agentId: string) => {
  const agent = agents.value.find(a => a.agent_id === agentId)
  return agent?.agent_id || agentId
}

const destBarWidth = (dest: TopDestination) => {
  if (topDestinations.value.length === 0) return '0%'
  const max = topDestinations.value[0].connection_count
  return max > 0 ? Math.max(5, (dest.connection_count / max) * 100) + '%' : '0%'
}

const selectTimeRange = (value: string) => {
  filters.value.time_range = value
  currentPage.value = 1
  fetchData()
}

// --- Data fetching ---
const fetchFlows = async () => {
  try {
    const result = await listFlows({
      agent_id: filters.value.agent_id || undefined,
      protocol: filters.value.protocol || undefined,
      dst_port: filters.value.dst_port || undefined,
      time_range: filters.value.time_range
    })
    flows.value = result.flows
    flowData.value = { table: result.table }
  } catch (err: any) {
    console.error('Failed to load flows:', err)
  }
}

const fetchData = async () => {
  refreshing.value = true
  currentPage.value = 1
  try {
    const agentFilter = filters.value.agent_id || undefined
    const protoFilter = filters.value.protocol || undefined
    const [, destsData, summaryData] = await Promise.all([
      fetchFlows(),
      getTopDestinations(filters.value.time_range, agentFilter, protoFilter),
      getFlowSummary(filters.value.time_range, agentFilter, protoFilter)
    ])
    topDestinations.value = destsData
    flowSummary.value = summaryData

    // Load agents for dropdown -- use agent_id as display name (consistent with Sites, Posture views)
    try {
      const { apiRequest } = await import('@/config/api')
      const resp = await apiRequest('/api/v1/agents/status')
      agents.value = (resp.agents || []).map((a: any) => ({
        agent_id: a.agent_id,
        hostname: a.agent_id
      }))
    } catch {
      agents.value = []
    }
  } catch (err: any) {
    console.error('Failed to load traffic flow data:', err)
  } finally {
    refreshing.value = false
  }
}

onMounted(fetchData)

defineExpose({ refresh: fetchData })
</script>

<style scoped>
/* ===== KPI sub-elements (mockup .dx-kpi .l/.mk/.v/.d/::after — not in global console-kit) ===== */
.dx-kpi{padding:20px 20px 22px}
.dx-kpi::after{content:"";position:absolute;left:0;right:0;bottom:0;height:3px;background:var(--acc,linear-gradient(90deg,var(--teal),transparent))}
.dx-kpi .top{display:flex;align-items:flex-start;justify-content:space-between}
.dx-kpi .l{font-family:var(--mono);font-size:11px;letter-spacing:.08em;text-transform:uppercase;color:var(--fg-3)}
.dx-kpi .mk{width:34px;height:34px;border-radius:10px;background:rgba(0,205,171,.1);color:var(--teal);display:flex;align-items:center;justify-content:center;flex:none}
.dx-kpi .mk :deep(svg){width:18px;height:18px}
.dx-kpi .v{font-size:36px;font-weight:700;letter-spacing:-.03em;line-height:1;margin:16px 0 6px;color:var(--fg)}
.dx-kpi .v.sm{font-size:24px;font-weight:600}
.dx-kpi .d{font-size:11.5px;color:var(--fg-4)}

/* ===== toolbar (mockup .dx-tools / .dx-search / .dx-sel / .timeseg) ===== */
.dx-tools{display:flex;align-items:center;gap:12px;margin-bottom:20px;flex-wrap:wrap}
.dx-search{position:relative;flex:1;min-width:200px;max-width:320px}
.dx-search :deep(svg){position:absolute;left:14px;top:50%;transform:translateY(-50%);width:16px;height:16px;color:var(--fg-4)}
.dx-search input{width:100%;font-family:var(--sans);font-size:14px;color:var(--fg);background:var(--surface-2);border:1px solid var(--line-2);border-radius:11px;padding:11px 14px 11px 40px;outline:none}
:global(body.light) .dx-search input{background:#fff}
.dx-search input:focus{border-color:var(--teal);box-shadow:0 0 0 3px rgba(0,205,171,.15)}
.dx-sel{display:inline-flex;align-items:center;gap:9px;font-size:14px;color:var(--fg-2);background:var(--surface-2);border:1px solid var(--line-2);border-radius:11px;padding:11px 15px;cursor:pointer;transition:.2s;white-space:nowrap}
:global(body.light) .dx-sel{background:#fff}
.dx-sel:hover{border-color:var(--line-teal)}
.dx-sel :deep(svg){width:14px;height:14px;color:var(--fg-4)}
.dx-spacer{flex:1}
.timeseg{display:flex;border:1px solid var(--line-2);border-radius:11px;overflow:hidden}
.timeseg button{font-family:var(--mono);font-size:12.5px;font-weight:600;color:var(--fg-3);background:transparent;border:0;padding:10px 15px;cursor:pointer;transition:.18s}
.timeseg button.on{background:var(--teal);color:#04231d}

/* ===== Headless-UI dropdown panels — console look ===== */
.dx-menu{min-width:200px;background:var(--card);border:1px solid var(--line-2);border-radius:12px;box-shadow:0 22px 50px -18px rgba(0,0,0,.6);overflow:auto;padding:7px}
:global(body.light) .dx-menu{background:#fff}
.dx-menu :deep(button){display:flex;align-items:center;gap:11px;width:100%;font-size:13.5px;color:var(--fg-2);padding:11px 13px;border-radius:9px;background:transparent;border:0;cursor:pointer;text-align:left;transition:.15s}
.dx-menu :deep(button:hover),.dx-menu :deep(button.active){background:rgba(0,205,171,.1);color:var(--teal)}
.dx-menu :deep(svg){width:16px;height:16px;flex:none}

/* ===== pager (mockup) ===== */
.pager{display:flex;align-items:center;gap:10px}
.pager button{width:32px;height:32px;border-radius:9px;border:1px solid var(--line-2);background:transparent;color:var(--fg-3);cursor:pointer;display:flex;align-items:center;justify-content:center;transition:.2s}
.pager button:hover:not(:disabled){border-color:var(--line-teal);color:var(--teal)}
.pager button:disabled{opacity:.4;cursor:not-allowed}
.pager button :deep(svg){width:15px;height:15px}
.pager .pinfo{font-family:var(--mono);font-size:12px;color:var(--fg-3)}

/* ===== table sort headers ===== */
.sortbtn{display:inline-flex;align-items:center;gap:6px;background:transparent;border:0;cursor:pointer;color:inherit;font:inherit;letter-spacing:inherit;text-transform:inherit;padding:0}
.sortbtn .sortic{width:14px;height:14px;color:var(--fg-4)}
.sortbtn .sortic.dim{visibility:hidden}
.sortbtn:hover .sortic.dim{visibility:visible}

/* ===== row cells (mockup .mono-cell) ===== */
.mono-cell{font-family:var(--mono);font-size:12.5px;color:var(--fg-2)}
/* the raw IP shown under a resolved device name */
.flow-ip-sub{display:block;font-family:var(--mono);font-size:11px;color:var(--fg-3);margin-top:1px}

/* protocol tag (mockup pp()) */
.proto{font-family:var(--mono);font-size:10.5px;font-weight:600;padding:3px 8px;border-radius:6px;border:1px solid;text-transform:lowercase}
.proto.tcp{color:var(--ok-fg);background:rgba(34,197,94,.12);border-color:rgba(34,197,94,.3)}
.proto.udp{color:#7fd0ff;background:rgba(59,130,246,.12);border-color:rgba(59,130,246,.3)}
.proto.icmp{color:var(--warn-fg);background:rgba(245,158,11,.12);border-color:rgba(245,158,11,.3)}

/* ===== top destinations (mockup .topdst / .td-*) ===== */
.topdst{display:flex;flex-direction:column;gap:14px}
.td-row{display:flex;align-items:center;gap:14px}
.td-rank{font-family:var(--mono);font-size:12px;color:var(--fg-4);width:28px;flex:none}
.td-body{flex:1;min-width:0}
.td-head{display:flex;align-items:center;justify-content:space-between;margin-bottom:6px}
.td-ip{font-family:var(--mono);font-size:12.5px;color:var(--fg)}
.td-conns{font-family:var(--mono);font-size:11.5px;color:var(--fg-3)}
.td-bar{height:8px;border-radius:5px;background:rgba(0,205,171,.12);overflow:hidden}
.td-bar i{display:block;height:100%;border-radius:5px;background:linear-gradient(90deg,var(--teal-deep),var(--teal))}
</style>

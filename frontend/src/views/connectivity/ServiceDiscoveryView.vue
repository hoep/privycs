<template>
  <div class="min-h-screen">
    <!-- Page Header -->
    <div>
      <div>
        <div class="phead">
          <div>
            <span class="k">[ CONNECTIVITY ]</span>
            <h1>Connectivity</h1>
            <p class="sub">Manage networks, routing templates, and agent assignments</p>
          </div>
        </div>

        <!-- Tabs -->
        <nav class="tabs">
          <router-link to="/connectivity/networks" class="tab" :class="{ active: $route.path === '/connectivity/networks' }">
            <svg viewBox="0 0 24 24" width="15" height="15" fill="none" stroke="currentColor" stroke-width="1.7"><circle cx="12" cy="12" r="9"/><path d="M3 12h18M12 3a14 14 0 0 1 0 18M12 3a14 14 0 0 0 0 18"/></svg>
            <span>Networks</span>
          </router-link>
          <router-link to="/connectivity/network-groups" class="tab" :class="{ active: $route.path === '/connectivity/network-groups' }">
            <svg viewBox="0 0 24 24" width="15" height="15" fill="none" stroke="currentColor" stroke-width="1.7"><path d="M12 3l9 5-9 5-9-5zM3 13l9 5 9-5"/></svg>
            <span>Network Groups</span>
          </router-link>
          <router-link to="/connectivity/templates" class="tab" :class="{ active: $route.path === '/connectivity/templates' }">
            <svg viewBox="0 0 24 24" width="15" height="15" fill="none" stroke="currentColor" stroke-width="1.7"><path d="M9 4v16M15 4v16M3 9h18M3 15h18"/></svg>
            <span>Route Templates</span>
          </router-link>
          <router-link to="/connectivity/groups" class="tab" :class="{ active: $route.path === '/connectivity/groups' }">
            <svg viewBox="0 0 24 24" width="15" height="15" fill="none" stroke="currentColor" stroke-width="1.7"><rect x="4" y="4" width="16" height="7" rx="1.5"/><rect x="4" y="14" width="16" height="6" rx="1.5"/></svg>
            <span>Agent Groups</span>
          </router-link>
          <router-link to="/connectivity/assignments" class="tab" :class="{ active: $route.path === '/connectivity/assignments' }">
            <svg viewBox="0 0 24 24" width="15" height="15" fill="none" stroke="currentColor" stroke-width="1.7"><path d="M7 7h11l-3-3M17 17H6l3 3"/></svg>
            <span>Assignments</span>
          </router-link>
          <router-link to="/connectivity/domain-routing" class="tab" :class="{ active: $route.path === '/connectivity/domain-routing' }">
            <svg viewBox="0 0 24 24" width="15" height="15" fill="none" stroke="currentColor" stroke-width="1.7"><circle cx="12" cy="12" r="9"/><path d="M3 12h18M12 3a14 14 0 0 1 0 18"/></svg>
            <span>Domain Routing</span>
          </router-link>
          <router-link to="/connectivity/services" class="tab" :class="{ active: $route.path === '/connectivity/services' }">
            <svg viewBox="0 0 24 24" width="15" height="15" fill="none" stroke="currentColor" stroke-width="1.7"><ellipse cx="12" cy="6" rx="8" ry="3"/><path d="M4 6v6c0 1.7 3.6 3 8 3s8-1.3 8-3V6M4 12v6c0 1.7 3.6 3 8 3s8-1.3 8-3v-6"/></svg>
            <span>Services</span>
          </router-link>
        </nav>
      </div>
    </div>

    <!-- Content -->
    <div class="pb-8">
      <!-- KPI strip -->
      <div class="dx-kpis" style="grid-template-columns:repeat(4,1fr)">
        <button type="button" class="dx-kpi is-clickable" v-bind="statCard('')">
          <div class="top">
            <span class="l">Total Services</span>
            <span class="mk"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8"><ellipse cx="12" cy="6" rx="8" ry="3"/><path d="M4 6v12c0 1.7 3.6 3 8 3s8-1.3 8-3V6"/></svg></span>
          </div>
          <div class="v">{{ dashboardStats.total_services }}</div>
          <div class="d">{{ dashboardStats.network_count }} networks</div>
        </button>
        <button type="button" class="dx-kpi is-clickable" v-bind="statCard('healthy')">
          <div class="top">
            <span class="l">Healthy</span>
            <span class="mk"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8"><circle cx="12" cy="12" r="9"/><path d="M8 12l3 3 5-6"/></svg></span>
          </div>
          <div class="v">{{ dashboardStats.healthy_count }}</div>
          <div class="d">All checks passing</div>
        </button>
        <button type="button" class="dx-kpi is-clickable" style="--acc:linear-gradient(90deg,var(--danger-fg),transparent)" v-bind="statCard('unhealthy')">
          <div class="top">
            <span class="l">Unhealthy</span>
            <span class="mk" style="background:rgba(238,66,61,.12);color:var(--danger-fg)"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8"><circle cx="12" cy="12" r="9"/><path d="M12 8v5M12 16h.01"/></svg></span>
          </div>
          <div class="v">{{ dashboardStats.unhealthy_count }}</div>
          <div class="d">Health checks failing</div>
        </button>
        <!-- Not clickable: this card sums two health statuses (unknown + degraded),
             which the single-valued filterStatus ref cannot express as one value. -->
        <div class="dx-kpi" style="--acc:linear-gradient(90deg,var(--fg-3),transparent)">
          <div class="top">
            <span class="l">Unknown</span>
            <span class="mk" style="background:rgba(120,130,140,.14);color:var(--fg-3)"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8"><circle cx="12" cy="12" r="9"/><path d="M9.5 9a2.5 2.5 0 1 1 3.5 2.3c-.8.4-1 .8-1 1.7M12 17h.01"/></svg></span>
          </div>
          <div class="v">{{ dashboardStats.unknown_count + dashboardStats.degraded_count }}</div>
          <div class="d">No check configured or degraded</div>
        </div>
      </div>

      <!-- Toolbar -->
      <div class="dx-tools">
        <!-- Network Filter Dropdown -->
        <Menu as="div" class="relative inline-block">
          <MenuButton class="dx-sel">
            {{ filterNetwork ? networkLabel(filterNetwork) : 'All Networks' }}
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.4"><path d="M6 9l6 6 6-6"/></svg>
          </MenuButton>
          <transition
            enter-active-class="transition ease-out duration-100"
            enter-from-class="transform opacity-0 scale-95"
            enter-to-class="transform opacity-100 scale-100"
            leave-active-class="transition ease-in duration-75"
            leave-from-class="transform opacity-100 scale-100"
            leave-to-class="transform opacity-0 scale-95"
          >
            <MenuItems class="absolute left-0 z-20 mt-2 w-56 origin-top-left dx-menu max-h-64 overflow-y-auto">
              <MenuItem v-slot="{ active }">
                <button @click="filterNetwork = ''" :class="{ active }">All Networks</button>
              </MenuItem>
              <MenuItem v-for="net in sortedNetworks" :key="net.id" v-slot="{ active }">
                <button @click="filterNetwork = net.id" :class="{ active }">{{ net.name }}</button>
              </MenuItem>
            </MenuItems>
          </transition>
        </Menu>

        <!-- Status Filter Dropdown -->
        <Menu as="div" class="relative inline-block">
          <MenuButton class="dx-sel">
            {{ filterStatus ? statusLabel(filterStatus) : 'All Status' }}
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.4"><path d="M6 9l6 6 6-6"/></svg>
          </MenuButton>
          <transition
            enter-active-class="transition ease-out duration-100"
            enter-from-class="transform opacity-0 scale-95"
            enter-to-class="transform opacity-100 scale-100"
            leave-active-class="transition ease-in duration-75"
            leave-from-class="transform opacity-100 scale-100"
            leave-to-class="transform opacity-0 scale-95"
          >
            <MenuItems class="absolute left-0 z-20 mt-2 w-56 origin-top-left dx-menu max-h-64 overflow-y-auto">
              <MenuItem v-slot="{ active }">
                <button @click="filterStatus = ''" :class="{ active }">All Status</button>
              </MenuItem>
              <MenuItem v-for="st in statusOptions" :key="st.value" v-slot="{ active }">
                <button @click="filterStatus = st.value" :class="{ active }">{{ st.label }}</button>
              </MenuItem>
            </MenuItems>
          </transition>
        </Menu>

        <!-- Search -->
        <div class="dx-search">
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><circle cx="11" cy="11" r="7"/><path d="M21 21l-4-4"/></svg>
          <input type="text" v-model="searchQuery" placeholder="Search services..." />
        </div>

        <div class="dx-spacer"></div>

        <button @click="showCreateModal = true" class="btn btn-primary btn-sm">
          <svg viewBox="0 0 24 24" width="16" height="16" fill="none" stroke="currentColor" stroke-width="2"><path d="M12 5v14M5 12h14"/></svg>
          Add Service
        </button>
      </div>

      <!-- Service Table -->
      <div class="panel" style="margin:0">
        <div class="overflow-x-auto">
          <table class="tbl">
            <thead>
              <tr>
                <th>
                  <button @click="sortByColumn('service_name')" class="sort-th">
                    Service
                    <ChevronDownIcon v-if="sortColumn === 'service_name' && sortOrder === 'desc'" class="h-3.5 w-3.5" />
                    <ChevronUpIcon v-else-if="sortColumn === 'service_name' && sortOrder === 'asc'" class="h-3.5 w-3.5" />
                    <ChevronUpDownIcon v-else class="h-3.5 w-3.5" />
                  </button>
                </th>
                <th>
                  <button @click="sortByColumn('network_name')" class="sort-th">
                    Network
                    <ChevronDownIcon v-if="sortColumn === 'network_name' && sortOrder === 'desc'" class="h-3.5 w-3.5" />
                    <ChevronUpIcon v-else-if="sortColumn === 'network_name' && sortOrder === 'asc'" class="h-3.5 w-3.5" />
                    <ChevronUpDownIcon v-else class="h-3.5 w-3.5" />
                  </button>
                </th>
                <th>
                  <button @click="sortByColumn('protocol')" class="sort-th">
                    Protocol
                    <ChevronDownIcon v-if="sortColumn === 'protocol' && sortOrder === 'desc'" class="h-3.5 w-3.5" />
                    <ChevronUpIcon v-else-if="sortColumn === 'protocol' && sortOrder === 'asc'" class="h-3.5 w-3.5" />
                    <ChevronUpDownIcon v-else class="h-3.5 w-3.5" />
                  </button>
                </th>
                <th>
                  <button @click="sortByColumn('port')" class="sort-th">
                    Port
                    <ChevronDownIcon v-if="sortColumn === 'port' && sortOrder === 'desc'" class="h-3.5 w-3.5" />
                    <ChevronUpIcon v-else-if="sortColumn === 'port' && sortOrder === 'asc'" class="h-3.5 w-3.5" />
                    <ChevronUpDownIcon v-else class="h-3.5 w-3.5" />
                  </button>
                </th>
                <th>
                  <button @click="sortByColumn('dns_name')" class="sort-th">
                    DNS Name
                    <ChevronDownIcon v-if="sortColumn === 'dns_name' && sortOrder === 'desc'" class="h-3.5 w-3.5" />
                    <ChevronUpIcon v-else-if="sortColumn === 'dns_name' && sortOrder === 'asc'" class="h-3.5 w-3.5" />
                    <ChevronUpDownIcon v-else class="h-3.5 w-3.5" />
                  </button>
                </th>
              </tr>
            </thead>
            <tbody>
              <tr v-if="loading">
                <td colspan="5" style="text-align:center;color:var(--fg-3)">Loading services...</td>
              </tr>
              <tr v-else-if="paginatedServices.length === 0">
                <td colspan="5" style="text-align:center;color:var(--fg-3)">No services found. Add one to get started.</td>
              </tr>
              <tr
                v-for="svc in paginatedServices"
                :key="svc.id"
                @click="openDetail(svc)"
                class="svc-row"
              >
                <td>
                  <div class="svc-name">
                    <span class="hd" :class="healthDotKind(svc.health_status)"></span>
                    <div>
                      <b>{{ svc.service_name }}</b>
                      <div class="svc-sub">{{ svc.description || svc.internal_ip }}</div>
                    </div>
                  </div>
                </td>
                <td class="mono-cell">{{ svc.network_name || '--' }}</td>
                <td><span class="proto-pill">{{ (svc.protocol || '').toUpperCase() }}</span></td>
                <td class="mono-cell fg">{{ svc.port }}</td>
                <td class="mono-cell" style="color:var(--teal)">{{ svc.dns_name }}</td>
              </tr>
            </tbody>
          </table>
        </div>

        <div class="tbl-tools" style="border-top:1px solid var(--line);border-bottom:0">
          <span class="mono" style="font-size:11px;color:var(--fg-4)">{{ sortedServices.length }} item(s)</span>
          <!-- Pagination -->
          <div v-if="totalPages > 1" class="pager">
            <button @click="currentPage = currentPage - 1" :disabled="currentPage === 1">
              <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2"><path d="M15 6l-6 6 6 6"/></svg>
            </button>
            <span class="pinfo">Page {{ currentPage }} of {{ totalPages }}</span>
            <button @click="currentPage = currentPage + 1" :disabled="currentPage === totalPages">
              <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2"><path d="M9 6l6 6-6 6"/></svg>
            </button>
          </div>
        </div>
      </div>
    </div>

    <!-- Modals -->
    <CreateServiceModal
      :open="showCreateModal"
      @close="showCreateModal = false"
      @created="onServiceCreated"
    />
    <ServiceDetailModal
      :open="showDetailModal"
      :service="selectedService"
      @close="showDetailModal = false"
      @deleted="onServiceDeleted"
      @updated="onServiceUpdated"
    />
  </div>
</template>

<script setup>
import { tr } from '@/i18n'
import { ref, reactive, computed, onMounted, onUnmounted, watch } from 'vue'
import { Menu, MenuButton, MenuItem, MenuItems } from '@headlessui/vue'
import {
  ChevronUpIcon,
  ChevronDownIcon,
  ChevronUpDownIcon
} from '@heroicons/vue/24/outline'
import { apiRequest } from '@/config/api.js'
import { useWebSocket } from '@/composables/useWebSocket.js'
import { useStatCardFilter } from '@/composables/useStatCardFilter.js'
import CreateServiceModal from '@/components/services/CreateServiceModal.vue'
import ServiceDetailModal from '@/components/services/ServiceDetailModal.vue'

const loading = ref(true)
const services = ref([])
const networks = ref([])
const dashboardStats = reactive({
  total_services: 0,
  healthy_count: 0,
  unhealthy_count: 0,
  degraded_count: 0,
  unknown_count: 0,
  network_count: 0
})

const filterNetwork = ref('')
const filterStatus = ref('')
const { statCard } = useStatCardFilter(filterStatus, { allValue: '', onChange: () => { currentPage.value = 1 } })
const searchQuery = ref('')
const showCreateModal = ref(false)
const showDetailModal = ref(false)
const selectedService = ref(null)

// Sorting
const sortColumn = ref(null)
const sortOrder = ref(null)

const sortByColumn = (column) => {
  if (sortColumn.value === column) {
    if (sortOrder.value === 'asc') sortOrder.value = 'desc'
    else { sortColumn.value = null; sortOrder.value = null }
  } else {
    sortColumn.value = column
    sortOrder.value = 'asc'
  }
}

const statusOptions = [
  { value: 'healthy', label: tr('Healthy') },
  { value: 'unhealthy', label: tr('Unhealthy') },
  { value: 'degraded', label: tr('Degraded') },
  { value: 'unknown', label: tr('Unknown') }
]

const networkLabel = (id) => {
  const net = networks.value.find(n => n.id === id)
  return net ? net.name : tr('Unknown')
}

// Alphabetically sorted networks for the filter dropdown (A->Z, case-insensitive)
const sortedNetworks = computed(() =>
  [...(networks.value ?? [])].sort((a, b) =>
    String(a.name ?? '').localeCompare(String(b.name ?? ''), undefined, { sensitivity: 'base', numeric: true })
  )
)

const statusLabel = (value) => {
  const st = statusOptions.find(s => s.value === value)
  return st ? st.label : value
}

const filteredServices = computed(() => {
  let result = services.value
  if (filterNetwork.value) {
    result = result.filter(s => s.network_id === filterNetwork.value)
  }
  if (filterStatus.value) {
    result = result.filter(s => s.health_status === filterStatus.value)
  }
  if (searchQuery.value) {
    const q = searchQuery.value.toLowerCase()
    result = result.filter(s =>
      s.service_name.toLowerCase().includes(q) ||
      (s.dns_name && s.dns_name.toLowerCase().includes(q)) ||
      (s.description && s.description.toLowerCase().includes(q))
    )
  }
  return result
})

const sortedServices = computed(() => {
  if (!sortColumn.value || !sortOrder.value) return filteredServices.value
  const col = sortColumn.value
  const order = sortOrder.value === 'asc' ? 1 : -1
  return [...filteredServices.value].sort((a, b) => {
    if (col === 'port') {
      return (a.port - b.port) * order
    }
    const aVal = (a[col] || '').toString().toLowerCase()
    const bVal = (b[col] || '').toString().toLowerCase()
    return aVal.localeCompare(bVal) * order
  })
})

// Pagination
const currentPage = ref(1)
watch([filterNetwork, filterStatus, searchQuery], () => { currentPage.value = 1 })
const pageSize = 20
const totalPages = computed(() => Math.ceil(sortedServices.value.length / pageSize))
watch(totalPages, (pages) => { currentPage.value = Math.min(currentPage.value, Math.max(pages, 1)) })
const paginatedServices = computed(() => {
  const start = (currentPage.value - 1) * pageSize
  return sortedServices.value.slice(start, start + pageSize)
})

const loadServices = async () => {
  try {
    loading.value = true
    const [servicesResp, statsResp, networksResp] = await Promise.all([
      apiRequest('/api/v1/services'),
      apiRequest('/api/v1/services/dashboard'),
      apiRequest('/api/v1/networks').catch(() => ({ networks: [] }))
    ])

    services.value = servicesResp.services || []
    networks.value = networksResp.networks || networksResp || []

    if (statsResp) {
      dashboardStats.total_services = statsResp.total_services || 0
      dashboardStats.healthy_count = statsResp.healthy_count || 0
      dashboardStats.unhealthy_count = statsResp.unhealthy_count || 0
      dashboardStats.degraded_count = statsResp.degraded_count || 0
      dashboardStats.unknown_count = statsResp.unknown_count || 0
      dashboardStats.network_count = statsResp.network_count || 0
    }
  } catch (err) {
    console.error('Failed to load services:', err)
  } finally {
    loading.value = false
  }
}

const openDetail = async (svc) => {
  try {
    const detail = await apiRequest(`/api/v1/services/${svc.id}`)
    selectedService.value = detail
    showDetailModal.value = true
  } catch (err) {
    console.error('Failed to load service detail:', err)
  }
}

const onServiceCreated = () => {
  loadServices()
}

const onServiceDeleted = () => {
  showDetailModal.value = false
  loadServices()
}

const onServiceUpdated = () => {
  showDetailModal.value = false
  loadServices()
}

const getHealthDotClass = (status) => {
  switch (status) {
    case 'healthy': return 'bg-success-500'
    case 'unhealthy': return 'bg-error-500'
    case 'degraded': return 'bg-warning-500'
    default: return 'bg-text-tertiary'
  }
}

// Maps health status to the mockup .hd health-dot modifier class (.ok / .bad)
const healthDotKind = (status) => {
  switch (status) {
    case 'healthy': return 'ok'
    case 'unhealthy': return 'bad'
    case 'degraded': return 'warn'
    default: return 'unknown'
  }
}

// WebSocket real-time health updates
const { connect, on } = useWebSocket()
let unsubscribe = null

const handleHealthUpdate = (data) => {
  if (!data || !data.results) return
  let statsChanged = false

  for (const result of data.results) {
    const svc = services.value.find(s => s.id === result.service_id)
    if (svc) {
      const oldStatus = svc.health_status
      // The gateway has put the results of all sites together already.
      svc.health_status = result.status
      svc.health_consecutive_failures = result.consecutive_failures || 0
      svc.health_last_checked_at = result.checked_at
      svc.health_last_error = result.error || ''

      if (oldStatus !== svc.health_status) {
        statsChanged = true
      }
    }
  }

  // Recalculate dashboard stats from current service data
  if (statsChanged) {
    let healthy = 0, unhealthy = 0, degraded = 0, unknown = 0
    for (const s of services.value) {
      switch (s.health_status) {
        case 'healthy': healthy++; break
        case 'unhealthy': unhealthy++; break
        case 'degraded': degraded++; break
        default: unknown++; break
      }
    }
    dashboardStats.healthy_count = healthy
    dashboardStats.unhealthy_count = unhealthy
    dashboardStats.degraded_count = degraded
    dashboardStats.unknown_count = unknown
  }
}

onMounted(() => {
  loadServices()
  connect()
  unsubscribe = on('service_health_update', handleHealthUpdate)
})

onUnmounted(() => {
  if (unsubscribe) unsubscribe()
})
</script>

<style scoped>
/* ===== toolbar (mockup .dx-tools / .dx-search / .dx-sel) ===== */
.dx-tools{display:flex;align-items:center;gap:12px;margin-bottom:20px;flex-wrap:wrap}
.dx-search{position:relative;flex:1;min-width:200px;max-width:320px}
.dx-search svg{position:absolute;left:14px;top:50%;transform:translateY(-50%);width:16px;height:16px;color:var(--fg-4)}
.dx-search input{width:100%;font-family:var(--sans);font-size:14px;color:var(--fg);background:var(--surface-2);border:1px solid var(--line-2);border-radius:11px;padding:11px 14px 11px 40px;outline:none}
:global(body.light) .dx-search input{background:#fff}
.dx-search input:focus{border-color:var(--teal);box-shadow:0 0 0 3px rgba(0,205,171,.15)}
.dx-sel{display:inline-flex;align-items:center;gap:9px;font-size:14px;color:var(--fg-2);background:var(--surface-2);border:1px solid var(--line-2);border-radius:11px;padding:11px 15px;cursor:pointer;transition:.2s;white-space:nowrap}
:global(body.light) .dx-sel{background:#fff}
.dx-sel:hover{border-color:var(--line-teal)}
.dx-sel svg{width:14px;height:14px;color:var(--fg-4)}
.dx-spacer{flex:1}

/* ===== service rows (mockup .svc-name / .hd / .proto-pill / .svc-ico / .mono-cell) ===== */
.svc-row{cursor:pointer;transition:.15s}
.svc-row:hover{background:rgba(0,205,171,.04)}
.svc-name{display:flex;align-items:center;gap:13px}
.svc-name .hd{width:9px;height:9px;border-radius:50%;flex:none}
.svc-name .hd.ok{background:var(--ok-fg);box-shadow:0 0 7px var(--ok-fg)}
.svc-name .hd.bad{background:var(--danger-fg);box-shadow:0 0 7px var(--danger-fg)}
.svc-name .hd.warn{background:var(--warn-fg);box-shadow:0 0 7px var(--warn-fg)}
.svc-name .hd.unknown{background:var(--fg-4)}
.svc-name b{font-size:13.5px;font-weight:600;color:var(--fg);display:block}
.svc-sub{font-size:11.5px;color:var(--fg-4);margin-top:2px}
.proto-pill{font-family:var(--mono);font-size:11px;font-weight:600;color:var(--fg-2);background:var(--surface-2);border:1px solid var(--line);border-radius:7px;padding:4px 9px}
:global(body.light) .proto-pill{background:#f4f8f7}
.svc-ico{width:30px;height:30px;border-radius:8px;background:var(--surface-2);border:1px solid var(--line);display:flex;align-items:center;justify-content:center;flex:none;color:var(--fg-2)}
:global(body.light) .svc-ico{background:#f4f8f7}
.svc-ico svg{width:16px;height:16px}
.mono-cell{font-family:var(--mono);font-size:12.5px;color:var(--fg-2)}
.mono-cell.fg{color:var(--fg)}
.rowacts{display:flex;align-items:center;gap:3px;justify-content:flex-end}
.rowacts button{width:28px;height:28px;border-radius:7px;border:0;background:transparent;color:var(--fg-4);cursor:pointer;display:flex;align-items:center;justify-content:center;transition:.15s}
.rowacts button svg{width:15px;height:15px}
.rowacts button:hover{background:rgba(0,205,171,.1);color:var(--teal)}
.rowacts button.del:hover{background:rgba(238,66,61,.12);color:var(--danger-fg)}

/* ===== sortable table headers ===== */
.sort-th{display:inline-flex;align-items:center;gap:5px;font:inherit;color:inherit;letter-spacing:inherit;text-transform:inherit;background:transparent;border:0;cursor:pointer;padding:0}
.sort-th:hover{color:var(--fg-2)}

/* ===== dropdown menu (mockup .dx-menu — copied from NetworkAccessMatrix) ===== */
.dx-menu{min-width:220px;background:var(--card);border:1px solid var(--line-2);border-radius:12px;box-shadow:0 22px 50px -18px rgba(0,0,0,.6);overflow:hidden;padding:7px}
:global(body.light) .dx-menu{background:#fff}
.dx-menu :deep(button),.dx-menu :deep(a){display:flex;align-items:center;gap:11px;width:100%;font-size:13.5px;color:var(--fg-2);padding:11px 13px;border-radius:9px;background:transparent;border:0;cursor:pointer;text-align:left;transition:.15s;text-decoration:none}
.dx-menu :deep(button:hover),.dx-menu :deep(a:hover),.dx-menu :deep(.active){background:rgba(0,205,171,.1);color:var(--teal)}
.dx-menu :deep(svg){width:16px;height:16px;flex:none}

/* ===== pager (mockup .pager) ===== */
.pager{display:flex;align-items:center;gap:10px}
.pager .pinfo{font-family:var(--mono);font-size:12px;color:var(--fg-3)}
.pager button{width:32px;height:32px;border-radius:9px;border:1px solid var(--line-2);background:transparent;color:var(--fg-3);cursor:pointer;display:flex;align-items:center;justify-content:center;transition:.2s}
.pager button:hover:not(:disabled){border-color:var(--line-teal);color:var(--teal)}
.pager button:disabled{opacity:.4;cursor:not-allowed}
.pager button svg{width:16px;height:16px}

@media(max-width:1100px){.dx-kpis{grid-template-columns:1fr 1fr !important}}
@media(max-width:680px){.dx-kpis{grid-template-columns:1fr !important}}
</style>

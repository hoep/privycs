<template>
  <div class="min-h-screen">
    <div>
      <!-- Page header -->
      <div class="phead">
        <div>
          <span class="k">[ WEB ACCESS ]</span>
          <h1>Web Access</h1>
          <p class="sub">Browser-based access to internal resources without VPN client.</p>
        </div>
        <div class="phact">
          <span class="dx-live"><span class="pdot"></span> Live</span>
          <button @click="openAddDialog" class="btn btn-primary btn-sm">
            <PlusIcon class="h-4 w-4" />
            Add Resource
          </button>
        </div>
      </div>

      <!-- KPI cards. Each card owns one statusFilter value; clicking filters the
           table below, clicking the active card clears back to all. -->
      <div class="dx-kpis">
        <button type="button" class="dx-kpi is-clickable" v-bind="statCard('')">
          <div class="top">
            <span class="l">Total Resources</span>
            <span class="mk"><ComputerDesktopIcon /></span>
          </div>
          <div class="v tabular-nums">{{ stats.total }}</div>
          <div class="d">All configured resources</div>
        </button>
        <button type="button" class="dx-kpi is-clickable" v-bind="statCard('active')">
          <div class="top">
            <span class="l">Active</span>
            <span class="mk"><CheckCircleIcon /></span>
          </div>
          <div class="v tabular-nums">{{ stats.active }}</div>
          <div class="d">Currently enabled</div>
        </button>
        <button type="button" class="dx-kpi is-clickable" v-bind="statCard('healthy')">
          <div class="top">
            <span class="l">Healthy</span>
            <span class="mk"><HeartIcon /></span>
          </div>
          <div class="v tabular-nums">{{ stats.healthy }}</div>
          <div class="d">Passing health checks</div>
        </button>
        <button type="button" class="dx-kpi is-clickable" style="--acc:linear-gradient(90deg,var(--danger-fg),transparent)" v-bind="statCard('unhealthy')">
          <div class="top">
            <span class="l">Unhealthy</span>
            <span class="mk" style="background:rgba(238,66,61,.12);color:var(--danger-fg)"><ExclamationTriangleIcon /></span>
          </div>
          <div class="v tabular-nums">{{ stats.unhealthy }}</div>
          <div class="d">Failing health checks</div>
        </button>
      </div>

      <!-- Toolbar -->
      <div class="dx-tools">
        <div class="dx-search">
          <MagnifyingGlassIcon />
          <input v-model="searchQuery" placeholder="Search resources..." />
        </div>
        <div class="dx-spacer"></div>
        <Menu as="div" class="relative inline-block">
          <MenuButton class="dx-sel">
            {{ statusLabel }}
            <ChevronDownIcon />
          </MenuButton>
          <transition
            enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform opacity-100 scale-100"
            leave-active-class="transition ease-in duration-75" leave-from-class="transform opacity-100 scale-100" leave-to-class="transform opacity-0 scale-95"
          >
            <MenuItems class="absolute right-0 z-20 mt-2 w-48 origin-top-right dx-menu">
              <MenuItem v-for="opt in statusOptions" :key="opt.value" v-slot="{ active }">
                <button :class="[{ active }, statusFilter === opt.value ? 'font-semibold' : '']" @click="statusFilter = opt.value">
                  {{ opt.label }}
                </button>
              </MenuItem>
            </MenuItems>
          </transition>
        </Menu>
      </div>

      <!-- Loading -->
      <div v-if="loading" class="panel" style="margin:0">
        <div class="px-4 py-12 text-center">
          <div class="inline-block h-8 w-8 animate-spin rounded-full border-4 border-solid border-r-transparent" style="border-color:var(--teal);border-right-color:transparent"></div>
          <p class="mt-2 text-sm" style="color:var(--fg-3)">Loading resources...</p>
        </div>
      </div>

      <!-- Resources table -->
      <div v-else-if="filteredResources.length > 0" class="panel" style="margin:0">
        <div class="ph">
          <div>
            <h3>Resources</h3>
            <div style="font-size:12px;color:var(--fg-3);margin-top:3px">{{ filteredResources.length }} resource(s)</div>
          </div>
        </div>
        <div class="overflow-x-auto">
          <table class="tbl">
            <thead>
              <tr>
                <th>
                  <button class="th-sort" @click="toggleSort('name')">
                    Name
                    <ChevronDownIcon v-if="sortField === 'name' && !sortAsc" />
                    <ChevronUpIcon v-else-if="sortField === 'name' && sortAsc" />
                  </button>
                </th>
                <th>
                  <button class="th-sort" @click="toggleSort('subdomain')">
                    URL
                    <ChevronDownIcon v-if="sortField === 'subdomain' && !sortAsc" />
                    <ChevronUpIcon v-else-if="sortField === 'subdomain' && sortAsc" />
                  </button>
                </th>
                <th>Target</th>
                <th>
                  <button class="th-sort" @click="toggleSort('created_at')">
                    Created
                    <ChevronDownIcon v-if="sortField === 'created_at' && !sortAsc" />
                    <ChevronUpIcon v-else-if="sortField === 'created_at' && sortAsc" />
                  </button>
                </th>
                <th style="text-align:right">Actions</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="resource in paginatedResources" :key="resource.id">
                <td>
                  <div class="res-name">
                    <span class="hd" :class="healthDot(resource.health_status)"></span>
                    <span class="ic"><GlobeAltIcon /></span>
                    <div class="cursor-pointer" @click="openEditDialog(resource)">
                      <b>{{ resource.name }}</b>
                      <small v-if="resource.description">{{ resource.description }}</small>
                    </div>
                  </div>
                </td>
                <td>
                  <a class="url-link" :href="`https://${resource.subdomain}.${resource.base_domain}`" target="_blank">
                    {{ resource.subdomain }}.{{ resource.base_domain }}
                    <ArrowTopRightOnSquareIcon />
                  </a>
                </td>
                <td class="mono-cell">{{ resource.target_protocol }}://{{ resource.target_host }}:{{ resource.target_port }}</td>
                <td class="date-cell">{{ formatDate(resource.created_at) }}</td>
                <td>
                  <div class="rowacts">
                    <AppTooltip text="Edit">
                      <button title="Edit" @click="openEditDialog(resource)"><PencilIcon /></button>
                    </AppTooltip>
                    <AppTooltip text="Open in browser">
                      <a :href="`https://${resource.subdomain}.${resource.base_domain}`" target="_blank" title="Open"><ArrowTopRightOnSquareIcon /></a>
                    </AppTooltip>
                    <AppTooltip text="Health check">
                      <button title="Health check" @click="handleHealthCheck(resource)"><HeartIcon /></button>
                    </AppTooltip>
                    <AppTooltip text="Delete">
                      <button class="del" title="Delete" @click="confirmDelete(resource)"><TrashIcon /></button>
                    </AppTooltip>
                  </div>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
        <div class="tbl-tools" style="border-top:1px solid var(--line);border-bottom:0">
          <span class="mono" style="font-size:11px;color:var(--fg-4)">
            Showing {{ filteredResources.length === 0 ? 0 : (currentPage - 1) * pageSize + 1 }} to {{ Math.min(currentPage * pageSize, filteredResources.length) }} of {{ filteredResources.length }} resource(s)
          </span>
          <div v-if="totalPages > 1" class="flex items-center gap-2">
            <button @click="currentPage = Math.max(1, currentPage - 1)" :disabled="currentPage <= 1" class="btn btn-sm btn-ghost">
              <ChevronLeftIcon class="h-4 w-4" /> Previous
            </button>
            <span style="font-size:12px;color:var(--fg-3)">{{ currentPage }} / {{ totalPages }}</span>
            <button @click="currentPage = Math.min(totalPages, currentPage + 1)" :disabled="currentPage >= totalPages" class="btn btn-sm btn-ghost">
              Next <ChevronRightIcon class="h-4 w-4" />
            </button>
          </div>
        </div>
      </div>

      <!-- Empty state -->
      <div v-else class="panel" style="margin:0">
        <div class="px-4 py-12 text-center">
          <ComputerDesktopIcon class="mx-auto h-12 w-12" style="color:var(--fg-4)" />
          <h3 class="mt-2 text-sm font-semibold" style="color:var(--fg)">No resources configured</h3>
          <p class="mt-1 text-sm" style="color:var(--fg-3)">Add a resource to enable browser-based access to internal services.</p>
          <div class="mt-6">
            <button @click="openAddDialog" class="btn btn-sm btn-primary">
              <PlusIcon class="h-4 w-4" />
              Add Resource
            </button>
          </div>
        </div>
      </div>
    </div>

    <!-- Add/Edit Resource Dialog (tabbed NPM-style editor) -->
    <WebAccessResourceDialog
      :show="showResourceDialog"
      :resource="editingResource"
      :domains="domains"
      :users="accessUsers"
      :groups="accessGroups"
      :saving="saving"
      :health-checking="dialogHealthChecking"
      @close="showResourceDialog = false"
      @save="handleSaveFromDialog"
      @delete="confirmDeleteFromDialog"
      @health-check="handleHealthCheckInDialog"
    />

    <!-- Delete Confirmation -->
    <TransitionRoot as="template" :show="showDeleteConfirm">
      <Dialog as="div" class="relative z-50" @close="showDeleteConfirm = false">
        <TransitionChild
          as="template"
          enter="ease-out duration-300" enter-from="opacity-0" enter-to="opacity-100"
          leave="ease-in duration-200" leave-from="opacity-100" leave-to="opacity-0"
        >
          <div class="fixed inset-0 bg-overlay transition-opacity" />
        </TransitionChild>
        <div class="fixed inset-0 z-10 overflow-y-auto">
          <div class="flex min-h-full items-end justify-center p-4 text-center sm:items-center sm:p-0">
            <TransitionChild
              as="template"
              enter="ease-out duration-300" enter-from="opacity-0 translate-y-4 sm:translate-y-0 sm:scale-95" enter-to="opacity-100 translate-y-0 sm:scale-100"
              leave="ease-in duration-200" leave-from="opacity-100 translate-y-0 sm:scale-100" leave-to="opacity-0 translate-y-4 sm:translate-y-0 sm:scale-95"
            >
              <DialogPanel class="dlg dlg--sm">
                <div class="dlg-head">
                  <span class="gi" style="background:rgba(238,66,61,.12);color:var(--danger-fg);border-color:rgba(238,66,61,.35)">
                    <ExclamationTriangleIcon aria-hidden="true" />
                  </span>
                  <div>
                    <span class="k"><span class="br">[</span> DELETE RESOURCE <span class="br">]</span></span>
                    <DialogTitle as="h3">Delete Resource</DialogTitle>
                    <p class="sub">
                      Are you sure you want to delete <strong>{{ resourceToDelete?.name }}</strong>?
                      Browser access to this resource will be immediately disabled.
                    </p>
                  </div>
                  <button type="button" class="x" aria-label="Close" @click="showDeleteConfirm = false">
                    <XMarkIcon aria-hidden="true" />
                  </button>
                </div>
                <div class="dlg-foot dlg-foot--end">
                  <div class="foot-btns">
                    <button type="button" class="btn btn-ghost" @click="showDeleteConfirm = false">Cancel</button>
                    <button type="button" class="btn btn-danger" @click="handleDeleteResource">Delete</button>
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

<script setup lang="ts">
import { tr } from '@/i18n'
import { showDate } from '@/utils/dateTime'
import { useToast } from '@/composables/useToast'
import { ref, computed, onMounted, watch } from 'vue'
import { Dialog, DialogPanel, DialogTitle, TransitionRoot, TransitionChild, Menu, MenuButton, MenuItem, MenuItems } from '@headlessui/vue'
import {
  ComputerDesktopIcon,
  GlobeAltIcon,
  PlusIcon,
  CheckCircleIcon,
  HeartIcon,
  ExclamationTriangleIcon,
  MagnifyingGlassIcon,
  ChevronDownIcon,
  ChevronUpIcon,
  ChevronLeftIcon,
  ChevronRightIcon,
  PencilIcon,
  ArrowTopRightOnSquareIcon,
  TrashIcon,
  XMarkIcon,
} from '@heroicons/vue/24/outline'
import {
  getResources, createResource, updateResource, deleteResource, getStats,
  getDomains, triggerHealthCheck, getHealthHistory as fetchHealthHistory
} from '@/services/webAccessApi'
import type { WebAccessResource, WebAccessDomain, WebAccessStats } from '@/services/webAccessApi'
import AppTooltip from '@/components/ui/AppTooltip.vue'
import WebAccessResourceDialog from '@/components/web-access/WebAccessResourceDialog.vue'
import { apiRequest } from '@/config/api'
import { useStatCardFilter } from '@/composables/useStatCardFilter.js'

// State
const resources = ref<WebAccessResource[]>([])
const domains = ref<WebAccessDomain[]>([])
// Users and user groups for the per-resource access list.
const accessUsers = ref<{ id: string; name: string }[]>([])
const accessGroups = ref<{ id: string; name: string }[]>([])
const stats = ref<WebAccessStats>({ total: 0, active: 0, healthy: 0, unhealthy: 0 })
const loading = ref(true)
const saving = ref(false)
const searchQuery = ref('')
const statusFilter = ref('')
const sortField = ref('created_at')
const sortAsc = ref(false)
const currentPage = ref(1)
const pageSize = 20

const statusOptions = [
  { value: '', label: tr('All Status') },
  { value: 'active', label: tr('Active') },
  { value: 'inactive', label: tr('Inactive') },
  { value: 'healthy', label: tr('Healthy') },
  { value: 'unhealthy', label: tr('Unhealthy') },
]
const statusLabel = computed(() => statusOptions.find(o => o.value === statusFilter.value)?.label || tr('All Status'))

// KPI cards drive the same statusFilter as the toolbar dropdown; a filtered
// list can be shorter than the current page, so rewind pagination.
const { statCard } = useStatCardFilter(statusFilter, { onChange: () => { currentPage.value = 1 } })

// Dialogs
const showResourceDialog = ref(false)
const showDeleteConfirm = ref(false)
const dialogHealthChecking = ref(false)
const healthHistory = ref<any[]>([])
const editingResource = ref<WebAccessResource | null>(null)
const resourceToDelete = ref<WebAccessResource | null>(null)

// Computed
const filteredResources = computed(() => {
  let result = [...resources.value]

  // Search filter
  if (searchQuery.value) {
    const q = searchQuery.value.toLowerCase()
    result = result.filter(r =>
      r.name.toLowerCase().includes(q) ||
      r.subdomain.toLowerCase().includes(q) ||
      r.target_host.toLowerCase().includes(q)
    )
  }

  // Status filter
  if (statusFilter.value === 'active') result = result.filter(r => r.is_active)
  else if (statusFilter.value === 'inactive') result = result.filter(r => !r.is_active)
  else if (statusFilter.value === 'healthy') result = result.filter(r => r.health_status === 'healthy')
  else if (statusFilter.value === 'unhealthy') result = result.filter(r => r.health_status === 'unhealthy')

  // Sort
  result.sort((a, b) => {
    const aVal = (a as any)[sortField.value] || ''
    const bVal = (b as any)[sortField.value] || ''
    const cmp = aVal < bVal ? -1 : aVal > bVal ? 1 : 0
    return sortAsc.value ? cmp : -cmp
  })

  return result
})

const totalPages = computed(() => Math.ceil(filteredResources.value.length / pageSize) || 1)

const paginatedResources = computed(() => {
  const start = (currentPage.value - 1) * pageSize
  return filteredResources.value.slice(start, start + pageSize)
})

// Methods
const loadData = async () => {
  loading.value = true
  try {
    const [res, dom, st] = await Promise.all([
      getResources(),
      getDomains(),
      getStats()
    ])
    resources.value = res
    domains.value = dom
    stats.value = st
    loadAccessUsers()
    loadAccessGroups()
  } catch (error) {
    console.error('Failed to load web access data:', error)
    showToast(tr('Failed to load Web Access'), errText(error), 'error')
  } finally {
    loading.value = false
  }
}

const loadAccessUsers = async () => {
  try {
    const data = await apiRequest('/api/v1/users')
    accessUsers.value = (data?.users || [])
      .filter((u: any) => u.id && u.id !== 'system')
      .map((u: any) => ({
        id: String(u.id),
        name: [u.first_name, u.last_name].filter(Boolean).join(' ') || u.email || String(u.id),
      }))
  } catch (error) {
    console.error('Failed to load users for web access:', error)
  }
}

const loadAccessGroups = async () => {
  try {
    const data = await apiRequest('/api/v1/user-groups')
    accessGroups.value = (data?.data || [])
      .filter((g: any) => g.id && g.is_active !== false)
      .map((g: any) => ({ id: String(g.id), name: g.group_name || String(g.id) }))
  } catch (error) {
    console.error('Failed to load user groups for web access:', error)
  }
}

const openAddDialog = () => {
  editingResource.value = null
  healthHistory.value = []
  showResourceDialog.value = true
}

const openEditDialog = async (resource: WebAccessResource) => {
  editingResource.value = resource
  try {
    healthHistory.value = await fetchHealthHistory(resource.id, 20)
  } catch {
    healthHistory.value = []
  }
  showResourceDialog.value = true
}

const { showToast } = useToast()
const errText = (e: any) => e?.message || tr('Unknown error')

// Receives the built payload from WebAccessResourceDialog
const handleSaveFromDialog = async (payload: Record<string, unknown>) => {
  saving.value = true
  try {
    if (editingResource.value) {
      await updateResource(editingResource.value.id, payload as any)
    } else {
      await createResource(payload as any)
    }
    showResourceDialog.value = false
    await loadData()
    window.dispatchEvent(new CustomEvent('web-access-changed'))
  } catch (error) {
    console.error('Failed to save resource:', error)
    showToast(tr('Failed to save resource'), errText(error), 'error')
  } finally {
    saving.value = false
  }
}

const confirmDeleteFromDialog = () => {
  if (editingResource.value) {
    showResourceDialog.value = false
    confirmDelete(editingResource.value)
  }
}

const confirmDelete = (resource: WebAccessResource) => {
  resourceToDelete.value = resource
  showDeleteConfirm.value = true
}

const handleDeleteResource = async () => {
  if (!resourceToDelete.value) return
  try {
    await deleteResource(resourceToDelete.value.id)
    showDeleteConfirm.value = false
    resourceToDelete.value = null
    await loadData()
    window.dispatchEvent(new CustomEvent('web-access-changed'))
  } catch (error) {
    console.error('Failed to delete resource:', error)
    showToast(tr('Failed to delete resource'), errText(error), 'error')
  }
}

const handleHealthCheckInDialog = async () => {
  if (!editingResource.value) return
  dialogHealthChecking.value = true
  try {
    const status = await triggerHealthCheck(editingResource.value.id)
    editingResource.value.health_status = status
    const idx = resources.value.findIndex(r => r.id === editingResource.value!.id)
    if (idx !== -1) resources.value[idx].health_status = status
  } catch (error) {
    console.error('Failed to trigger health check:', error)
    showToast(tr('Health check failed'), errText(error), 'error')
  } finally {
    dialogHealthChecking.value = false
  }
}

const handleHealthCheck = async (resource: WebAccessResource) => {
  try {
    const status = await triggerHealthCheck(resource.id)
    const idx = resources.value.findIndex(r => r.id === resource.id)
    if (idx !== -1) {
      resources.value[idx].health_status = status
    }
    // The healthy/unhealthy cards count from the server; refresh them too.
    stats.value = await getStats()
  } catch (error) {
    console.error('Failed to trigger health check:', error)
    showToast(tr('Health check failed'), errText(error), 'error')
  }
}

const toggleSort = (field: string) => {
  if (sortField.value === field) {
    sortAsc.value = !sortAsc.value
  } else {
    sortField.value = field
    sortAsc.value = true
  }
  currentPage.value = 1
}

const healthDot = (status: string) => {
  switch (status) {
    case 'healthy': return 'ok'
    case 'unhealthy': return 'bad'
    default: return 'unknown'
  }
}

const formatDate = (dateStr: string) => {
  return showDate(dateStr)
}

// Debounced search reload
let searchTimeout: number | undefined
watch(searchQuery, () => {
  currentPage.value = 1
  clearTimeout(searchTimeout)
  searchTimeout = window.setTimeout(() => loadData(), 300)
})

watch(statusFilter, () => {
  currentPage.value = 1
  loadData()
})

onMounted(loadData)
</script>

<style scoped>
/* ===== toolbar (mockup .dx-tools / .dx-search / .dx-sel) ===== */
.dx-tools{display:flex;align-items:center;gap:12px;margin-bottom:20px;flex-wrap:wrap}
.dx-search{position:relative;flex:1;min-width:200px;max-width:420px}
.dx-search svg{position:absolute;left:14px;top:50%;transform:translateY(-50%);width:16px;height:16px;color:var(--fg-4)}
.dx-search input{width:100%;font-family:var(--sans);font-size:14px;color:var(--fg);background:var(--surface-2);border:1px solid var(--line-2);border-radius:11px;padding:12px 14px 12px 40px;outline:none}
:global(body.light) .dx-search input{background:#fff}
.dx-search input:focus{border-color:var(--teal);box-shadow:0 0 0 3px rgba(0,205,171,.15)}
.dx-spacer{flex:1}
.dx-sel{display:inline-flex;align-items:center;gap:9px;font-size:14px;color:var(--fg-2);background:var(--surface-2);border:1px solid var(--line-2);border-radius:11px;padding:12px 15px;cursor:pointer;transition:.2s;white-space:nowrap}
:global(body.light) .dx-sel{background:#fff}
.dx-sel:hover{border-color:var(--line-teal)}
.dx-sel svg{width:14px;height:14px;color:var(--fg-4)}

/* ===== dropdown menu (mockup .dx-menu) ===== */
.dx-menu{min-width:200px;background:var(--card);border:1px solid var(--line-2);border-radius:12px;box-shadow:0 22px 50px -18px rgba(0,0,0,.6);overflow:hidden;padding:7px}
:global(body.light) .dx-menu{background:#fff}
.dx-menu :deep(button),.dx-menu :deep(a){display:flex;align-items:center;gap:11px;width:100%;font-size:13.5px;color:var(--fg-2);padding:11px 13px;border-radius:9px;background:transparent;border:0;cursor:pointer;text-align:left;transition:.15s;text-decoration:none}
.dx-menu :deep(button:hover),.dx-menu :deep(a:hover),.dx-menu :deep(.active){background:rgba(0,205,171,.1);color:var(--teal)}

/* ===== sortable table headers ===== */
.th-sort{display:inline-flex;align-items:center;gap:6px;background:transparent;border:0;cursor:pointer;font:inherit;color:inherit;letter-spacing:inherit;text-transform:inherit;padding:0}
.th-sort:hover{color:var(--fg-2)}
.th-sort svg{width:13px;height:13px;color:var(--fg-4)}

/* ===== resource cells (verbatim from mockup) ===== */
.res-name{display:flex;align-items:center;gap:13px}
.res-name .hd{width:9px;height:9px;border-radius:50%;flex:none}
.res-name .hd.ok{background:var(--ok-fg);box-shadow:0 0 7px var(--ok-fg)}
.res-name .hd.bad{background:var(--danger-fg);box-shadow:0 0 7px var(--danger-fg)}
.res-name .hd.unknown{background:var(--fg-4)}
.res-name .ic{width:34px;height:34px;border-radius:10px;background:rgba(0,205,171,.1);color:var(--teal);display:flex;align-items:center;justify-content:center;flex:none}
.res-name .ic svg{width:18px;height:18px}
.res-name b{font-size:13.5px;font-weight:600;color:var(--fg);display:block}
.res-name small{font-size:11.5px;color:var(--fg-4)}
.url-link{display:inline-flex;align-items:center;gap:8px;font-family:var(--mono);font-size:12.5px;color:var(--teal);text-decoration:none}
.url-link:hover{text-decoration:underline}
.url-link svg{width:13px;height:13px;opacity:.7}
.mono-cell{font-family:var(--mono);font-size:12.5px;color:var(--fg-2)}
.date-cell{font-size:13px;color:var(--fg-2)}
.rowacts{display:flex;align-items:center;gap:3px;justify-content:flex-end}
.rowacts button,.rowacts a{width:28px;height:28px;border-radius:7px;border:0;background:transparent;color:var(--fg-4);cursor:pointer;display:flex;align-items:center;justify-content:center;transition:.15s}
.rowacts button svg,.rowacts a svg{width:15px;height:15px}
.rowacts button:hover,.rowacts a:hover{background:rgba(0,205,171,.1);color:var(--teal)}
.rowacts button.del:hover{background:rgba(238,66,61,.12);color:var(--danger-fg)}
</style>

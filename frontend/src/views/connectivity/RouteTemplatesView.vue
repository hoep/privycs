<template>
  <div class="min-h-screen">
    <!-- Modern Clean Header -->
    <div class="pt-2">
      <div class="py-6">
        <div class="phead">
          <div>
            <span class="k">[ CONNECTIVITY ]</span>
            <h1>Connectivity</h1>
            <p class="sub">Manage networks, routing templates, and agent assignments</p>
          </div>
          <div class="phact">
            <button @click="openCreateModal" class="btn btn-primary btn-sm">
              <PlusIcon aria-hidden="true" />
              Create Template
            </button>
          </div>
        </div>

        <!-- Tabs -->
        <nav data-tabs="conn" class="tabs">
          <router-link to="/connectivity/networks" class="tab" :class="{ active: $route.path === '/connectivity/networks' }">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7"><circle cx="12" cy="12" r="9"/><path d="M3 12h18M12 3a14 14 0 0 1 0 18M12 3a14 14 0 0 0 0 18"/></svg>
            Networks
          </router-link>
          <router-link to="/connectivity/network-groups" class="tab" :class="{ active: $route.path === '/connectivity/network-groups' }">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7"><path d="M12 3l9 5-9 5-9-5zM3 13l9 5 9-5"/></svg>
            Network Groups
          </router-link>
          <router-link to="/connectivity/templates" class="tab" :class="{ active: $route.path === '/connectivity/templates' }">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7"><path d="M9 4v16M15 4v16M3 9h18M3 15h18"/></svg>
            Route Templates
          </router-link>
          <router-link to="/connectivity/groups" class="tab" :class="{ active: $route.path === '/connectivity/groups' }">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7"><rect x="4" y="4" width="16" height="7" rx="1.5"/><rect x="4" y="14" width="16" height="6" rx="1.5"/></svg>
            Agent Groups
          </router-link>
          <router-link to="/connectivity/assignments" class="tab" :class="{ active: $route.path === '/connectivity/assignments' }">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7"><path d="M7 7h11l-3-3M17 17H6l3 3"/></svg>
            Assignments
          </router-link>
          <router-link to="/connectivity/domain-routing" class="tab" :class="{ active: $route.path === '/connectivity/domain-routing' }">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7"><circle cx="12" cy="12" r="9"/><path d="M3 12h18M12 3a14 14 0 0 1 0 18"/></svg>
            Domain Routing
          </router-link>
          <router-link to="/connectivity/services" class="tab" :class="{ active: $route.path === '/connectivity/services' }">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7"><ellipse cx="12" cy="6" rx="8" ry="3"/><path d="M4 6v6c0 1.7 3.6 3 8 3s8-1.3 8-3V6M4 12v6c0 1.7 3.6 3 8 3s8-1.3 8-3v-6"/></svg>
            Services
          </router-link>
        </nav>
      </div>
    </div>

    <!-- Main Content -->
    <div class="py-8">
      <!-- KPI strip -->
      <div class="dx-kpis" style="grid-template-columns:repeat(3,1fr)">
        <!-- Total Templates -->
        <div class="dx-kpi">
          <div class="top"><span class="l">Total Templates</span><span class="mk"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8"><rect x="9" y="9" width="12" height="12" rx="2"/><path d="M5 15V5a2 2 0 0 1 2-2h10"/></svg></span></div>
          <div class="v">{{ templates.length }}</div>
          <div class="d">Route templates defined</div>
        </div>

        <!-- Active Templates -->
        <div class="dx-kpi">
          <div class="top"><span class="l">Active Templates</span><span class="mk"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8"><circle cx="12" cy="12" r="9"/><path d="M8 12l3 3 5-6"/></svg></span></div>
          <div class="v">{{ activeTemplateCount }}</div>
          <div class="d">Templates currently active</div>
        </div>

        <!-- Networks Covered -->
        <div class="dx-kpi">
          <div class="top"><span class="l">Networks Covered</span><span class="mk"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8"><circle cx="12" cy="12" r="9"/><path d="M3 12h18M12 3a14 14 0 0 1 0 18"/></svg></span></div>
          <div class="v">{{ networksCoveredCount }}</div>
          <div class="d">Unique networks referenced by templates</div>
        </div>
      </div>

      <!-- Persistence-behaviour info -->
      <div class="infobar">
        <span class="ii"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><circle cx="12" cy="12" r="9"/><path d="M12 8v5M12 16h.01"/></svg></span>
        <p>Route templates are applied by the connected agents via <code>ip route add</code>. They live in the kernel routing table only — there is no <code>/etc/network/interfaces</code> persistence. On agent restart or reboot, the gateway re-pushes every active assignment on the agent's re-authentication, so routes come back automatically. <b>Sync is add-only:</b> a route deleted from a template is removed from the agent only when you delete the assignment via this UI (otherwise it stays until the next reboot).</p>
      </div>

      <!-- Route Templates Panel -->
      <div class="panel" style="margin:0">
        <div class="ph">
          <div>
            <h3>Templates</h3>
            <div style="font-size:12px;color:var(--fg-3);margin-top:3px">{{ templates.length }} template(s) defined</div>
          </div>
          <button @click="loadTemplates" :disabled="loading" class="btn btn-ghost btn-sm">
            <ArrowPathIcon :class="loading ? 'animate-spin' : ''" />
            Refresh
          </button>
        </div>

        <!-- Loading State -->
        <div v-if="loading" class="px-4 py-12 text-center">
          <div class="inline-block h-8 w-8 animate-spin rounded-full border-4 border-solid border-r-transparent" style="border-color:var(--teal);border-right-color:transparent"></div>
          <p class="mt-2 text-sm" style="color:var(--fg-3)">Loading templates...</p>
        </div>

        <!-- Empty State -->
        <div v-else-if="templates.length === 0" class="px-4 py-12 text-center">
          <MapIcon class="mx-auto h-12 w-12" style="color:var(--fg-4)" />
          <h3 class="mt-2 text-sm font-semibold text-text">No route templates</h3>
          <p class="mt-1 text-sm" style="color:var(--fg-3)">Get started by creating your first route template.</p>
          <div class="mt-6">
            <button @click="openCreateModal" class="btn btn-sm btn-primary">
              <PlusIcon aria-hidden="true" />
              Create First Template
            </button>
          </div>
        </div>

        <!-- Templates Table -->
        <div v-else class="overflow-x-auto">
          <table class="tbl">
            <thead>
              <tr>
                <th>Template Name</th>
                <th>Destination</th>
                <th>Gateway</th>
                <th>Interface</th>
                <th>Metric</th>
                <th>Network</th>
                <th>Assignments</th>
                <th style="text-align:right">Actions</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="template in templates" :key="template.id">
                <td>
                  <div class="ent">
                    <div>
                      <b>{{ template.template_name }}</b>
                      <small v-if="template.description">{{ template.description }}</small>
                    </div>
                  </div>
                </td>
                <td>
                  <span class="mono-cell fg">{{ template.destination_cidr || '' }}</span>
                </td>
                <td>
                  <span v-if="template.gateway" class="mono-cell fg">{{ template.gateway }}</span>
                  <span v-else class="mono-cell" style="font-style:italic;color:var(--fg-4)">N/A</span>
                </td>
                <td>
                  <span v-if="template.interface_name" class="cnt-pill">{{ template.interface_name }}</span>
                  <span v-else class="mono-cell" style="font-style:italic;color:var(--fg-4)">N/A</span>
                </td>
                <td class="mono-cell">{{ template.metric || '-' }}</td>
                <td>
                  <!-- v0.9.0.11: render the multi-network list. Prefer
                       template.network_ids (junction); fall back to the
                       legacy single destination_network_id when junction
                       is empty. -->
                  <template v-if="(template.network_ids?.length || 0) > 0">
                    <div class="netlist">
                      <span v-for="nid in template.network_ids" :key="nid" class="mono-cell">
                        {{ getNetworkName(nid) || nid }}
                      </span>
                    </div>
                  </template>
                  <span v-else-if="getNetworkName(template.destination_network_id)" class="mono-cell">
                    {{ getNetworkName(template.destination_network_id) }}
                  </span>
                  <span v-else class="mono-cell">-</span>
                </td>
                <td>
                  <!-- v0.9.0.11: column header already says "Assignments";
                       just the count. -->
                  <span class="mono-cell fg">{{ template.assignment_count || 0 }}</span>
                </td>
                <td>
                  <div class="rowacts">
                    <button title="Edit" @click="openEditModal(template)">
                      <PencilIcon />
                    </button>
                    <button title="Delete" class="del" @click="confirmDelete(template)">
                      <TrashIcon />
                    </button>
                  </div>
                </td>
              </tr>
            </tbody>
          </table>
          <div class="tbl-tools" style="border-top:1px solid var(--line);border-bottom:0">
            <span class="mono" style="font-size:11px;color:var(--fg-4)">{{ templates.length }} item(s)</span>
          </div>
        </div>
      </div>
    </div>

    <!-- Validation Error Modal -->
    <div v-if="showValidationError" class="fixed inset-0 z-50 overflow-y-auto" aria-labelledby="validation-modal-title" role="dialog" aria-modal="true">
      <div class="flex min-h-screen items-end justify-center px-4 pb-20 pt-4 text-center sm:block sm:p-0">
        <div class="fixed inset-0 bg-overlay transition-opacity" aria-hidden="true" @click="showValidationError = false"></div>
        <span class="hidden sm:inline-block sm:h-screen sm:align-middle" aria-hidden="true">&#8203;</span>
        <div class="relative inline-block transform text-left align-bottom transition-all sm:my-8 sm:w-full sm:max-w-md sm:align-middle rounded-2xl bg-surface border border-border shadow-2xl">
          <div class="px-6 py-4 border-b border-border">
            <div class="flex items-start justify-between">
              <div>
                <div style="font-family:var(--mono);font-size:10px;letter-spacing:.16em;text-transform:uppercase;color:var(--teal);margin-bottom:6px">[ ROUTE TEMPLATE ]</div>
                <h3 class="text-lg font-semibold text-text" id="validation-modal-title">Validation Error</h3>
                <p class="mt-1 text-sm" style="color:var(--fg-3)">Please review the details below</p>
              </div>
              <button type="button" class="rounded-[8px] focus:outline-none focus:ring-2 focus:ring-[var(--teal)]" style="color:var(--fg-3)" @mouseover="$event.currentTarget.style.color='var(--fg)'" @mouseout="$event.currentTarget.style.color='var(--fg-3)'" @click="showValidationError = false">
                <XMarkIcon class="h-6 w-6" />
              </button>
            </div>
          </div>
          <div class="px-6 py-6">
            <div class="flex items-start gap-3">
              <ExclamationTriangleIcon class="h-6 w-6 flex-shrink-0" style="color:var(--warn-fg)" />
              <p class="text-sm whitespace-pre-line" style="color:var(--fg-2)">{{ validationErrorMessage }}</p>
            </div>
          </div>
          <div class="px-6 py-4 border-t border-border flex justify-end items-center gap-3">
            <button type="button" @click="showValidationError = false" class="btn btn-sm btn-primary">
              OK
            </button>
          </div>
        </div>
      </div>
    </div>

    <!-- Create/Edit Modal -->
    <div v-if="isModalOpen" class="fixed inset-0 z-50 overflow-y-auto" aria-labelledby="template-modal-title" role="dialog" aria-modal="true">
      <div class="flex min-h-screen items-end justify-center px-4 pb-20 pt-4 text-center sm:block sm:p-0" style="overflow:visible">
        <div class="fixed inset-0 bg-overlay transition-opacity" aria-hidden="true" @click="closeModal"></div>
        <span class="hidden sm:inline-block sm:h-screen sm:align-middle" aria-hidden="true">&#8203;</span>
        <div class="relative inline-block transform text-left align-bottom transition-all sm:my-8 sm:w-full sm:max-w-2xl sm:align-middle rounded-2xl bg-surface border border-border shadow-2xl" style="overflow:visible">
          <div class="px-6 py-4 border-b border-border">
            <div class="flex items-start justify-between">
              <div>
                <div style="font-family:var(--mono);font-size:10px;letter-spacing:.16em;text-transform:uppercase;color:var(--teal);margin-bottom:6px">[ ROUTE TEMPLATE ]</div>
                <h3 class="text-lg font-semibold text-text" id="template-modal-title">{{ isEditMode ? 'Edit Route Template' : 'Create Route Template' }}</h3>
                <p class="mt-1 text-sm" style="color:var(--fg-3)">Define a kernel route pushed to assigned agents</p>
              </div>
              <button type="button" class="rounded-[8px] focus:outline-none focus:ring-2 focus:ring-[var(--teal)]" style="color:var(--fg-3)" @mouseover="$event.currentTarget.style.color='var(--fg)'" @mouseout="$event.currentTarget.style.color='var(--fg-3)'" @click="closeModal">
                <XMarkIcon class="h-6 w-6" />
              </button>
            </div>
          </div>

          <form @submit.prevent="handleSubmit" class="px-6 py-6">
            <!-- Template Name -->
            <div class="lf">
              <label>Template Name <span style="color:var(--danger-fg)">*</span></label>
              <input
                v-model="formData.template_name"
                type="text"
                required
                class="linp"
                placeholder="e.g., Corporate Network Route"
              />
            </div>

            <!-- Description -->
            <div class="lf">
              <label>Description</label>
              <textarea
                v-model="formData.description"
                rows="2"
                class="linp"
                placeholder="Optional description for this route template"
              ></textarea>
            </div>

            <!-- Networks (multi-select) -- PRIMARY destination picker. -->
            <div class="lf">
              <label>Networks</label>
              <Listbox v-model="formData.network_ids" multiple>
                <div class="relative w-full">
                  <ListboxButton class="linp relative cursor-pointer text-left flex items-center justify-between" style="padding-right:36px">
                    <span :class="formData.network_ids?.length ? '' : 'text-text-secondary'">
                      {{ getNetworksLabel }}
                    </span>
                    <span class="pointer-events-none absolute inset-y-0 right-0 flex items-center pr-3">
                      <ChevronDownIcon class="h-5 w-5" style="color:var(--fg-4)" aria-hidden="true" />
                    </span>
                  </ListboxButton>
                  <transition
                    enter-active-class="transition ease-out duration-100"
                    enter-from-class="transform opacity-0 scale-95"
                    enter-to-class="transform opacity-100 scale-100"
                    leave-active-class="transition ease-in duration-75"
                    leave-from-class="transform opacity-100 scale-100"
                    leave-to-class="transform opacity-0 scale-95"
                  >
                    <ListboxOptions class="absolute left-0 right-0 z-[9999] mt-2 origin-top-left dx-menu max-h-60 overflow-auto focus:outline-none">
                      <ListboxOption v-for="network in sortedNetworks" :key="network.id" :value="network.id" v-slot="{ active, selected }">
                        <button type="button" :class="[{ active }, selected ? 'font-semibold' : '']">
                          <span class="flex-1 min-w-0 block truncate">{{ network.network_name }} ({{ network.network_cidr }})</span>
                          <CheckIcon v-if="selected" class="ml-auto h-5 w-5" />
                        </button>
                      </ListboxOption>
                    </ListboxOptions>
                  </transition>
                </div>
              </Listbox>
              <p class="mt-1 text-xs" style="color:var(--fg-3)">
                Pick one or more networks. The template will install one route per network on every assigned agent.
              </p>
            </div>

            <!-- Custom Destination CIDR (FALLBACK, only when no Networks picked). -->
            <div v-if="!formData.network_ids?.length" class="lf">
              <label>
                Custom Destination CIDR
                <span style="font-size:11px;color:var(--fg-4);font-weight:400">(only used when no Networks selected)</span>
              </label>
              <input
                v-model="formData.destination_cidr"
                type="text"
                class="linp"
                style="font-family:var(--mono)"
                placeholder="e.g., 10.0.0.0/8"
              />
              <p class="mt-1 text-xs" style="color:var(--fg-3)">
                Use this for one-off routes (e.g. <code style="font-family:var(--mono)">192.168.1.0/24</code>) where none of the defined Networks fit.
              </p>
            </div>

            <!-- Gateway IP -->
            <div class="lf">
              <label>Gateway IP</label>
              <input
                v-model="formData.gateway"
                type="text"
                class="linp"
                :class="gatewayError ? 'linp-error' : ''"
                style="font-family:var(--mono)"
                placeholder="e.g., 192.168.1.1 or 2001:db8::1"
              />
              <p v-if="gatewayError" class="mt-1 text-xs" style="color:var(--danger-fg)">{{ gatewayError }}</p>
              <p v-else class="mt-1 text-xs" style="color:var(--fg-3)">IPv4 or IPv6 address</p>
            </div>

            <!-- Interface Name -->
            <div class="lf">
              <label>Interface Name</label>
              <input
                v-model="formData.interface_name"
                type="text"
                class="linp"
                placeholder="e.g., eth0, wg0"
              />
            </div>

            <!-- Metric -->
            <div class="lf" style="margin-bottom:0">
              <label>Metric</label>
              <NumberInput
                v-model="formData.metric"
                :min="0"
                :max="999"
                placeholder="0"
              />
              <p class="mt-1 text-xs" style="color:var(--fg-3)">Lower values have higher priority (0-999)</p>
            </div>

            <!-- (v0.9.0.11) Network selection moved up to the Networks
                 multi-select above; the old single-select Network listbox
                 is removed. -->
          </form>

          <div class="px-6 py-4 border-t border-border flex justify-end items-center gap-3">
            <button type="button" @click="closeModal" class="btn btn-sm btn-ghost">
              Cancel
            </button>
            <button type="button" @click="handleSubmit" :disabled="isSaving" class="btn btn-sm btn-primary">
              <ArrowPathIcon v-if="isSaving" class="animate-spin" />
              {{ isSaving ? 'Saving...' : (isEditMode ? 'Update Template' : 'Create Template') }}
            </button>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import {
  listRouteTemplates,
  createRouteTemplate,
  updateRouteTemplate,
  deleteRouteTemplate,
  listNetworks,
  type RouteTemplate,
  type Network
} from '@/services/routingApi'
import { useDialog } from '@/composables/useDialog'
import { useToast } from '@/composables/useToast'
import {
  Listbox,
  ListboxButton,
  ListboxOptions,
  ListboxOption
} from '@headlessui/vue'
import {
  MapIcon,
  PlusIcon,
  ArrowPathIcon,
  PencilIcon,
  TrashIcon,
  GlobeAltIcon,
  ServerIcon,
  ArrowsRightLeftIcon,
  ChevronUpIcon,
  ChevronDownIcon,
  CheckIcon,
  ExclamationTriangleIcon,
  Square3Stack3DIcon,
  CircleStackIcon,
  DocumentDuplicateIcon,
  CheckCircleIcon,
  InformationCircleIcon,
  XMarkIcon
} from '@heroicons/vue/24/outline'
import { isValidIP } from '@/utils/ipValidation'
import NumberInput from '@/components/ui/NumberInput.vue'

const { showConfirm } = useDialog()
const { showToast } = useToast()

interface RouteTemplateExtended extends RouteTemplate {
  assignment_count?: number
}

const templates = ref<RouteTemplateExtended[]>([])
const networks = ref<Network[]>([])
const loading = ref(false)
const isSaving = ref(false)
const isModalOpen = ref(false)
const isEditMode = ref(false)
const currentEditId = ref<string | null>(null)

// Validation error modal state
const showValidationError = ref(false)
const validationErrorMessage = ref('')

const formData = ref({
  template_name: '',
  description: '',
  destination_cidr: '',
  gateway: '',
  interface_name: '',
  metric: 0,
  // v0.9.0.11: network_ids is the multi-select destination set. When
  // populated, destination_cidr is ignored on submit. destination_network_id
  // is retained for one-shot back-compat read from older templates but the
  // junction (network_ids -> route_template_networks) is the canonical
  // source written to the backend.
  network_ids: [] as string[],
  destination_network_id: null as string | null,
  routing_table_id: 0, // Main routing table (0-252 allowed by DB constraint)
  failover_enabled: false,
  failover_gateway: '',
  health_check_enabled: false,
  health_check_interval: 30,
  health_check_timeout: 5,
  tags: [] as string[],
  is_active: true
})

// Alphabetically sorted networks for the multi-select dropdown (A->Z, case-insensitive)
const sortedNetworks = computed(() =>
  [...(networks.value ?? [])].sort((a, b) =>
    String(a.network_name ?? '').localeCompare(String(b.network_name ?? ''), undefined, { sensitivity: 'base', numeric: true })
  )
)

// Stat card computeds
const activeTemplateCount = computed(() => templates.value.filter(t => t.is_active !== false).length)
const networksCoveredCount = computed(() => {
  const networkIds = new Set<string>()
  templates.value.forEach(t => {
    // Count both: legacy single destination_network_id AND multi network_ids
    if (t.destination_network_id) networkIds.add(t.destination_network_id)
    ;(t.network_ids || []).forEach((id: string) => networkIds.add(id))
  })
  return networkIds.size
})

// Multi-select label: "Select networks..." | "AcmeLAN" | "AcmeLAN, ProdVPN" |
// "3 networks selected" (>3 abbreviates to a count to keep the button compact).
const getNetworksLabel = computed(() => {
  const ids = formData.value.network_ids || []
  if (!ids.length) return 'Select networks...'
  if (ids.length > 3) return `${ids.length} networks selected`
  return ids
    .map(id => {
      const n = networks.value.find(x => x.id === id)
      return n ? n.network_name : '?'
    })
    .join(', ')
})

// IP validation computed properties
const gatewayError = computed(() => {
  if (!formData.value.gateway || formData.value.gateway.trim() === '') return ''
  return isValidIP(formData.value.gateway) ? '' : 'Invalid IP address (IPv4 or IPv6)'
})

const failoverGatewayError = computed(() => {
  if (!formData.value.failover_gateway || formData.value.failover_gateway.trim() === '') return ''
  return isValidIP(formData.value.failover_gateway) ? '' : 'Invalid IP address (IPv4 or IPv6)'
})

function showValidationModal(message: string) {
  validationErrorMessage.value = message
  showValidationError.value = true
}

function getNetworkName(networkId: string | null | undefined): string {
  if (!networkId) return ''
  const network = networks.value.find(n => n.id === networkId)
  return network?.network_name || ''
}

async function loadTemplates() {
  loading.value = true
  try {
    templates.value = await listRouteTemplates()
  } catch (error) {
    console.error('Failed to load templates:', error)
  } finally {
    loading.value = false
  }
}

async function loadNetworks() {
  try {
    networks.value = await listNetworks()
  } catch (error) {
    console.error('Failed to load networks:', error)
  }
}

function openCreateModal() {
  isEditMode.value = false
  currentEditId.value = null
  formData.value = {
    template_name: '',
    description: '',
    destination_cidr: '',
    gateway: '',
    interface_name: '',
    metric: 0,
    network_ids: [],
    destination_network_id: null,
    routing_table_id: 0, // Main routing table (0-252 allowed by DB constraint)
    failover_enabled: false,
    failover_gateway: '',
    health_check_enabled: false,
    health_check_interval: 30,
    health_check_timeout: 5,
    tags: [],
    is_active: true
  }
  isModalOpen.value = true
}

function openEditModal(template: RouteTemplateExtended) {
  isEditMode.value = true
  currentEditId.value = template.id
  // v0.9.0.11: prefer template.network_ids (junction-hydrated); fall back to
  // the legacy single destination_network_id so older templates still show
  // their network pre-selected in the multi-select.
  const initialNetworkIds: string[] =
    (template.network_ids && template.network_ids.length > 0)
      ? [...template.network_ids]
      : (template.destination_network_id ? [template.destination_network_id] : [])
  formData.value = {
    template_name: template.template_name,
    description: template.description || '',
    destination_cidr: template.destination_cidr || '',
    gateway: template.gateway || '',
    interface_name: template.interface_name || '',
    metric: template.metric,
    network_ids: initialNetworkIds,
    destination_network_id: template.destination_network_id || null,
    routing_table_id: template.routing_table_id || 0, // Main routing table (0-252 allowed by DB constraint)
    failover_enabled: template.failover_enabled || false,
    failover_gateway: template.failover_gateway || '',
    health_check_enabled: template.health_check_enabled || false,
    health_check_interval: template.health_check_interval || 30,
    health_check_timeout: template.health_check_timeout || 5,
    tags: template.tags || [],
    is_active: template.is_active !== undefined ? template.is_active : true
  }
  isModalOpen.value = true
}

function closeModal() {
  isModalOpen.value = false
}

async function handleSubmit() {
  // Validate template name
  if (!formData.value.template_name) {
    showValidationModal('Please fill in Template Name')
    return
  }

  // v0.9.0.11: at least ONE of Networks OR Custom CIDR must be set. Networks
  // wins if both are set (Custom CIDR field is hidden in that case anyway).
  const hasNetworks = (formData.value.network_ids?.length || 0) > 0
  const hasCidr = !!formData.value.destination_cidr && formData.value.destination_cidr.trim() !== ''

  if (!hasNetworks && !hasCidr) {
    showValidationModal('Please pick one or more Networks, or enter a Custom Destination CIDR.\n\nThe template needs at least one destination.')
    return
  }

  // Validate Gateway IP if provided
  if (formData.value.gateway && formData.value.gateway.trim() !== '') {
    if (!isValidIP(formData.value.gateway)) {
      showValidationModal('Invalid Gateway IP address.\n\nPlease enter a valid IPv4 or IPv6 address.')
      return
    }
  }

  // Validate Failover Gateway IP if provided
  if (formData.value.failover_gateway && formData.value.failover_gateway.trim() !== '') {
    if (!isValidIP(formData.value.failover_gateway)) {
      showValidationModal('Invalid Failover Gateway IP address.\n\nPlease enter a valid IPv4 or IPv6 address.')
      return
    }
  }

  isSaving.value = true
  try {
    // v0.9.0.11 payload shape:
    //   - network_ids (multi) is sent if non-empty -> backend writes
    //     route_template_networks junction; view fans out one route per
    //     network per agent assignment.
    //   - destination_network_id is intentionally NOT sent on multi-network
    //     templates (the backend nulls it anyway when network_ids is set,
    //     to keep the agent_routes_expanded Path A/Path B selector clean).
    //   - destination_cidr is only sent when NO networks are picked.
    const payload = {
      template_name: formData.value.template_name,
      description: formData.value.description || '',
      network_ids: hasNetworks ? formData.value.network_ids : [],
      destination_cidr: hasNetworks ? null : (formData.value.destination_cidr || null),
      destination_network_id: null,
      gateway: (formData.value.gateway && formData.value.gateway.trim() !== '') ? formData.value.gateway : null,
      interface_name: (formData.value.interface_name && formData.value.interface_name.trim() !== '') ? formData.value.interface_name : null,
      metric: formData.value.metric || 0,
      routing_table_id: formData.value.routing_table_id,
      failover_enabled: formData.value.failover_enabled,
      failover_gateway: (formData.value.failover_gateway && formData.value.failover_gateway.trim() !== '') ? formData.value.failover_gateway : null,
      health_check_enabled: formData.value.health_check_enabled,
      health_check_interval: formData.value.health_check_interval,
      health_check_timeout: formData.value.health_check_timeout,
      tags: formData.value.tags || [],
      is_active: formData.value.is_active
    }

    if (isEditMode.value && currentEditId.value) {
      await updateRouteTemplate(currentEditId.value, payload)
    } else {
      await createRouteTemplate(payload)
    }
    await loadTemplates()
    closeModal()
  } catch (error) {
    console.error('Failed to save template:', error)
    showValidationModal(`Failed to ${isEditMode.value ? 'update' : 'create'} template.\n\nPlease check the console for details.`)
  } finally {
    isSaving.value = false
  }
}

async function confirmDelete(template: RouteTemplateExtended) {
  const confirmed = await showConfirm({
    title: 'Delete Template',
    message: `Are you sure you want to delete template "${template.template_name}"? This action cannot be undone.`,
    confirmText: 'Delete',
    cancelText: 'Cancel',
    danger: true
  })
  if (!confirmed) return

  try {
    await deleteRouteTemplate(template.id)
    await loadTemplates()
  } catch (error) {
    console.error('Failed to delete template:', error)
    showToast('Failed to delete template', 'error')
  }
}

// REVERTED in v0.9.0.10: the v0.9.0.9 auto-fill watcher copied the chosen
// network's CIDR into destination_cidr, which then collided with the
// "exactly ONE of (network_id, cidr) must be set" validation -> Edit-Save
// always errored. Picking a network is a self-contained choice; the form
// passes destination_network_id and leaves destination_cidr empty.

onMounted(() => {
  loadTemplates()
  loadNetworks()
})
</script>

<style scoped>
/* ===== Tabs nav (console-kit .tabs/.tab is global; ensure router-link tabs render inline with icon) ===== */
.tabs{margin-top:24px}
.tab{text-decoration:none}
.tab svg{width:15px;height:15px;vertical-align:-3px}

/* ===== KPI strip children (verbatim from mockup inline style; .dx-kpis/.dx-kpi shell is global) ===== */
.dx-kpis{margin-bottom:20px}
.dx-kpi::after{content:"";position:absolute;left:0;right:0;bottom:0;height:3px;background:var(--acc,linear-gradient(90deg,var(--teal),transparent))}
.dx-kpi .top{display:flex;align-items:flex-start;justify-content:space-between}
.dx-kpi .l{font-family:var(--mono);font-size:11px;letter-spacing:.08em;text-transform:uppercase;color:var(--fg-3)}
.dx-kpi .mk{width:34px;height:34px;border-radius:10px;background:rgba(0,205,171,.1);color:var(--teal);display:flex;align-items:center;justify-content:center;flex:none}
.dx-kpi .mk svg{width:18px;height:18px}
.dx-kpi .v{font-size:36px;font-weight:700;letter-spacing:-.03em;line-height:1;margin:16px 0 6px;color:var(--fg)}
.dx-kpi .d{font-size:11.5px;color:var(--fg-4)}

/* ===== info banner (verbatim from mockup) ===== */
.infobar{display:flex;align-items:flex-start;gap:13px;border:1px solid var(--line-teal);border-radius:14px;background:rgba(0,205,171,.05);padding:16px 18px;margin-bottom:20px}
.infobar .ii{width:24px;height:24px;border-radius:7px;background:rgba(0,205,171,.14);color:var(--teal);display:flex;align-items:center;justify-content:center;flex:none}
.infobar .ii svg{width:15px;height:15px}
.infobar p{font-size:13px;line-height:1.6;color:var(--fg-2);margin:0}
.infobar code{font-family:var(--mono);font-size:11.5px;color:var(--teal);background:rgba(0,205,171,.1);padding:1px 6px;border-radius:5px}
.infobar b{color:var(--fg);font-weight:600}

/* ===== entity name cell (verbatim from mockup) ===== */
.ent{display:flex;align-items:center;gap:13px}
.ent b{font-size:13.5px;font-weight:600;color:var(--fg);display:block}
.ent small{font-size:11.5px;color:var(--fg-4);white-space:pre-line}

/* ===== cell utilities (verbatim from mockup) ===== */
.mono-cell{font-family:var(--mono);font-size:12.5px;color:var(--fg-2)}
.mono-cell.fg{color:var(--fg)}
.cnt-pill{font-family:var(--mono);font-size:12px;color:var(--fg-2);background:var(--surface-2);border:1px solid var(--line);border-radius:8px;padding:4px 10px}
:global(body.light) .cnt-pill{background:#f4f8f7}
.netlist{display:flex;flex-direction:column;gap:2px}

/* ===== row actions (verbatim from mockup) ===== */
.rowacts{display:flex;align-items:center;gap:3px;justify-content:flex-end}
.rowacts button{width:28px;height:28px;border-radius:7px;border:0;background:transparent;color:var(--fg-4);cursor:pointer;display:flex;align-items:center;justify-content:center;transition:.15s}
.rowacts button svg{width:15px;height:15px}
.rowacts button:hover{background:rgba(0,205,171,.1);color:var(--teal)}
.rowacts button.del:hover{background:rgba(238,66,61,.12);color:var(--danger-fg)}

/* ===== buttons (mockup admin-kit: inline, auto-width — overrides console-kit full-width .btn) ===== */
.btn{width:auto;display:inline-flex;align-items:center;justify-content:center;gap:8px;font-family:var(--sans);font-weight:600;font-size:13.5px;border:0;cursor:pointer;border-radius:11px;padding:10px 17px;transition:.2s;white-space:nowrap}
.btn :deep(svg),.btn svg{width:16px;height:16px;margin:0}
.btn-sm{padding:7px 13px;font-size:12.5px;border-radius:9px}
.btn-primary{background:var(--teal);color:#04231d;box-shadow:0 10px 24px -10px rgba(0,205,171,.6)}
.btn-primary:hover{background:var(--teal-2);transform:translateY(-1px)}
.btn-primary:disabled{opacity:.6;cursor:not-allowed;transform:none}
.btn-ghost{background:transparent;color:var(--fg);border:1px solid var(--line-2)}
.btn-ghost:hover{border-color:var(--line-teal);background:rgba(0,205,171,.06)}
.btn-ghost:disabled{opacity:.6;cursor:not-allowed}

/* ===== form fields (modals) — mockup .lf / .linp ===== */
.lf>label{display:block;font-size:12.5px;font-weight:500;color:var(--fg-2);margin-bottom:7px}
.linp{width:100%;font-family:var(--sans);font-size:14px;color:var(--fg);background:var(--surface-2);border:1px solid var(--line-2);border-radius:10px;padding:11px 13px;transition:border-color .2s,box-shadow .2s;outline:none}
:global(body.light) .linp{background:#fff}
.linp::placeholder{color:var(--fg-4)}
.linp:focus{border-color:var(--teal);box-shadow:0 0 0 3px rgba(0,205,171,.16)}
.linp-error{border-color:var(--danger-fg)}
.linp-error:focus{border-color:var(--danger-fg);box-shadow:0 0 0 3px rgba(238,66,61,.16)}
.lf{margin-bottom:18px}
textarea.linp{resize:vertical}

/* ===== Headless-UI dropdown panels — console look ===== */
.dx-menu{min-width:220px;background:var(--card);border:1px solid var(--line-2);border-radius:12px;box-shadow:0 22px 50px -18px rgba(0,0,0,.6);overflow:hidden;padding:7px}
:global(body.light) .dx-menu{background:#fff}
.dx-menu :deep(button),.dx-menu :deep(a){display:flex;align-items:center;gap:11px;width:100%;font-size:13.5px;color:var(--fg-2);padding:11px 13px;border-radius:9px;background:transparent;border:0;cursor:pointer;text-align:left;transition:.15s;text-decoration:none}
.dx-menu :deep(button:hover),.dx-menu :deep(a:hover),.dx-menu :deep(.active){background:rgba(0,205,171,.1);color:var(--teal)}
.dx-menu :deep(svg){width:16px;height:16px;flex:none}
</style>

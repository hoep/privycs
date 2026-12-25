<template>
  <div class="min-h-screen">
    <!-- Modern Clean Header -->
    <div>
      <div>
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
    <div class="pb-8">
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
        <span class="ii"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><circle cx="12" cy="12" r="9" /><path d="M12 8v5M12 16h.01" /></svg></span>
        <p>An assigned template puts its routes on the sites and keeps them there: a change of the template, the assignment, a group or a network reaches the connected sites at once, the others when they connect, and a route that is no longer assigned is removed. <b>A site's own routes are never changed:</b> if it already has a route to a destination, that one stays. What became of each route is shown under Assignments.</p>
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
    <TransitionRoot as="template" :show="showValidationError">
      <Dialog as="div" class="relative z-50" @close="showValidationError = false">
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
              <DialogPanel class="dlg dlg--sm">
                <div class="dlg-head">
                  <span class="gi">
                    <ExclamationTriangleIcon aria-hidden="true" />
                  </span>
                  <div>
                    <span class="k"><span class="br">[</span> ROUTE TEMPLATE <span class="br">]</span></span>
                    <DialogTitle as="h3">Validation Error</DialogTitle>
                    <p class="sub">Please review the details below</p>
                  </div>
                  <button type="button" class="x" aria-label="Close" @click="showValidationError = false">
                    <XMarkIcon aria-hidden="true" />
                  </button>
                </div>
                <div class="dlg-body">
                  <div class="flex items-start gap-3">
                    <ExclamationTriangleIcon class="h-6 w-6 flex-shrink-0" style="color:var(--warn-fg)" aria-hidden="true" />
                    <p class="text-sm whitespace-pre-line" style="color:var(--fg-2)">{{ validationErrorMessage }}</p>
                  </div>
                </div>
                <div class="dlg-foot dlg-foot--end">
                  <div class="foot-btns">
                    <button type="button" @click="showValidationError = false" class="btn btn-primary">
                      OK
                    </button>
                  </div>
                </div>
              </DialogPanel>
            </TransitionChild>
          </div>
        </div>
      </Dialog>
    </TransitionRoot>

    <!-- Create/Edit Modal -->
    <TransitionRoot as="template" :show="isModalOpen">
      <Dialog as="div" class="relative z-50" @close="closeModal">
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
                  <span class="gi">
                    <MapIcon aria-hidden="true" />
                  </span>
                  <div>
                    <span class="k"><span class="br">[</span> ROUTE TEMPLATE <span class="br">]</span></span>
                    <DialogTitle as="h3">{{ isEditMode ? 'Edit Route Template' : 'Create Route Template' }}</DialogTitle>
                    <p class="sub">Define a kernel route pushed to assigned agents</p>
                  </div>
                  <button type="button" class="x" aria-label="Close" @click="closeModal">
                    <XMarkIcon aria-hidden="true" />
                  </button>
                </div>

                <div class="dlg-body">
                  <form @submit.prevent="handleSubmit">
                    <!-- Template Name -->
                    <div class="lf">
                      <label class="flabel">Template Name <span class="req">*</span></label>
                      <input
                        v-model="formData.template_name"
                        type="text"
                        required
                        class="inp"
                        placeholder="e.g., Corporate Network Route"
                      />
                    </div>

                    <!-- Description -->
                    <div class="lf">
                      <label class="flabel">Description</label>
                      <textarea
                        v-model="formData.description"
                        rows="2"
                        class="inp"
                        placeholder="Optional description for this route template"
                      ></textarea>
                    </div>

                    <!-- Networks (multi-select) -- PRIMARY destination picker. -->
                    <div class="lf">
                      <label class="flabel">Networks</label>
                      <Listbox v-model="formData.network_ids" multiple>
                        <div class="relative w-full">
                          <ListboxButton class="sel selbtn">
                            <span class="truncate" :class="formData.network_ids?.length ? '' : 'text-text-secondary'">
                              {{ getNetworksLabel }}
                            </span>
                            <ChevronDownIcon class="selchev" aria-hidden="true" />
                          </ListboxButton>
                          <transition
                            enter-active-class="transition ease-out duration-100"
                            enter-from-class="transform opacity-0 scale-95"
                            enter-to-class="transform opacity-100 scale-100"
                            leave-active-class="transition ease-in duration-75"
                            leave-from-class="transform opacity-100 scale-100"
                            leave-to-class="transform opacity-0 scale-95"
                          >
                            <ListboxOptions class="seldrop">
                              <ListboxOption v-for="network in sortedNetworks" :key="network.id" :value="network.id" v-slot="{ active, selected }">
                                <button type="button" :class="['selopt', active ? 'selopt-active' : '', selected ? 'selopt-sel' : '']">
                                  <span class="truncate">{{ network.network_name }} ({{ network.network_cidr }})</span>
                                  <CheckIcon v-if="selected" class="selopt-check" aria-hidden="true" />
                                </button>
                              </ListboxOption>
                            </ListboxOptions>
                          </transition>
                        </div>
                      </Listbox>
                      <p class="fhint">
                        Pick one or more networks. The template will install one route per network on every assigned agent.
                      </p>
                    </div>

                    <!-- Custom Destination CIDR (FALLBACK, only when no Networks picked). -->
                    <div v-if="!formData.network_ids?.length" class="lf">
                      <label class="flabel">
                        Custom Destination CIDR
                        <span class="opt">(only used when no Networks selected)</span>
                      </label>
                      <input
                        v-model="formData.destination_cidr"
                        type="text"
                        class="inp mono"
                        placeholder="e.g., 10.0.0.0/8"
                      />
                      <p class="fhint">
                        Use this for one-off routes (e.g. <code style="font-family:var(--mono)">192.168.1.0/24</code>) where none of the defined Networks fit.
                      </p>
                    </div>

                    <!-- Gateway IP -->
                    <div class="lf">
                      <label class="flabel">Gateway IP</label>
                      <input
                        v-model="formData.gateway"
                        type="text"
                        :class="['inp', 'mono', gatewayError ? 'inp-err' : '']"
                        placeholder="e.g., 192.168.1.1 or 2001:db8::1"
                      />
                      <p v-if="gatewayError" class="fhint fhint-err">{{ gatewayError }}</p>
                      <p v-else class="fhint">IPv4 or IPv6 address</p>
                    </div>

                    <!-- Interface Name -->
                    <div class="lf">
                      <label class="flabel">Interface Name</label>
                      <input
                        v-model="formData.interface_name"
                        type="text"
                        class="inp"
                        placeholder="e.g., eth0, wg0"
                      />
                    </div>

                    <!-- Metric -->
                    <div class="lf" style="margin-bottom:0">
                      <label class="flabel">Metric</label>
                      <NumberInput
                        v-model="formData.metric"
                        :min="0"
                        :max="65535"
                        placeholder="0"
                      />
                      <p class="fhint">Lower values have higher priority</p>
                    </div>

                    <!-- (v0.9.0.11) Network selection moved up to the Networks
                         multi-select above; the old single-select Network listbox
                         is removed. -->
                  </form>
                </div>

                <div class="dlg-foot dlg-foot--end">
                  <div class="foot-btns">
                    <button type="button" @click="closeModal" class="btn btn-ghost">
                      Cancel
                    </button>
                    <button type="button" @click="handleSubmit" :disabled="isSaving" class="btn btn-primary">
                      <ArrowPathIcon v-if="isSaving" class="animate-spin" />
                      {{ isSaving ? 'Saving...' : (isEditMode ? 'Update Template' : 'Create Template') }}
                    </button>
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
import { apiErrorText } from '@/utils/apiErrorText'
import {
  Dialog,
  DialogPanel,
  DialogTitle,
  TransitionChild,
  TransitionRoot,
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
  if (!ids.length) return tr('Select networks...')
  if (ids.length > 3) return tr('{0} networks selected', [ids.length])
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
  return isValidIP(formData.value.gateway) ? '' : tr('Invalid IP address (IPv4 or IPv6)')
})

const failoverGatewayError = computed(() => {
  if (!formData.value.failover_gateway || formData.value.failover_gateway.trim() === '') return ''
  return isValidIP(formData.value.failover_gateway) ? '' : tr('Invalid IP address (IPv4 or IPv6)')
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
    showToast(tr('Failed to load templates: {0}', [apiErrorText(error)]), 'error')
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
    showValidationModal(tr('Please fill in Template Name'))
    return
  }

  // v0.9.0.11: at least ONE of Networks OR Custom CIDR must be set. Networks
  // wins if both are set (Custom CIDR field is hidden in that case anyway).
  const hasNetworks = (formData.value.network_ids?.length || 0) > 0
  const hasCidr = !!formData.value.destination_cidr && formData.value.destination_cidr.trim() !== ''

  if (!hasNetworks && !hasCidr) {
    showValidationModal(tr('Please pick one or more Networks, or enter a Custom Destination CIDR.\n\nThe template needs at least one destination.'))
    return
  }

  // Validate Gateway IP if provided
  if (formData.value.gateway && formData.value.gateway.trim() !== '') {
    if (!isValidIP(formData.value.gateway)) {
      showValidationModal(tr('Invalid Gateway IP address.\n\nPlease enter a valid IPv4 or IPv6 address.'))
      return
    }
  }

  // Validate Failover Gateway IP if provided
  if (formData.value.failover_gateway && formData.value.failover_gateway.trim() !== '') {
    if (!isValidIP(formData.value.failover_gateway)) {
      showValidationModal(tr('Invalid Failover Gateway IP address.\n\nPlease enter a valid IPv4 or IPv6 address.'))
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
    showValidationModal(`${isEditMode.value ? tr('Failed to update template.') : tr('Failed to create template.')}\n\n${apiErrorText(error)}`)
  } finally {
    isSaving.value = false
  }
}

async function confirmDelete(template: RouteTemplateExtended) {
  const confirmed = await showConfirm({
    title: tr('Delete Template'),
    message: tr('Are you sure you want to delete template "{0}"? This action cannot be undone.', [template.template_name]),
    confirmText: tr('Delete'),
    cancelText: tr('Cancel'),
    danger: true
  })
  if (!confirmed) return

  try {
    await deleteRouteTemplate(template.id)
    await loadTemplates()
  } catch (error) {
    console.error('Failed to delete template:', error)
    showToast(tr('Failed to delete template: {0}', [apiErrorText(error)]), 'error')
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

/* ===== form field spacing (modal body now uses dlg-kit .flabel/.inp/.fhint) ===== */
.lf{margin-bottom:18px}
</style>

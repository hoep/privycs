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

    <!-- Main Content -->
    <div class="pb-8">

    <!-- KPI strip -->
    <div class="dx-kpis" style="grid-template-columns:repeat(4,1fr)">
      <button type="button" class="dx-kpi is-clickable" v-bind="statCard('')">
        <div class="top">
          <span class="l">Total Networks</span>
          <span class="mk"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8"><circle cx="12" cy="12" r="9"/><path d="M3 12h18M12 3a14 14 0 0 1 0 18M12 3a14 14 0 0 0 0 18"/></svg></span>
        </div>
        <div class="v">{{ networks.length }}</div>
        <div class="d">All defined network entries</div>
      </button>
      <button type="button" class="dx-kpi is-clickable" v-bind="statCard('ipv4')">
        <div class="top">
          <span class="l">IPv4 Networks</span>
          <span class="mk"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8"><rect x="3" y="4" width="18" height="7" rx="2"/><rect x="3" y="14" width="18" height="6" rx="2"/></svg></span>
        </div>
        <div class="v">{{ ipv4Count }}</div>
        <div class="d">Networks using IPv4 addressing</div>
      </button>
      <button type="button" class="dx-kpi is-clickable" v-bind="statCard('ipv6')">
        <div class="top">
          <span class="l">IPv6 Networks</span>
          <span class="mk"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8"><path d="M4 15a4 4 0 0 0 4 4h10a4 4 0 0 0 0-8 6 6 0 0 0-11.3-2A4 4 0 0 0 4 15z"/></svg></span>
        </div>
        <div class="v">{{ ipv6Count }}</div>
        <div class="d">Networks using IPv6 addressing</div>
      </button>
      <!-- Not clickable: a count of DISTINCT CIDRs is an aggregate, not a subset of
           the rows below, so there is nothing for a click to filter to. -->
      <div class="dx-kpi" style="--acc:linear-gradient(90deg,var(--warn-fg),transparent)">
        <div class="top">
          <span class="l">CIDR Ranges</span>
          <span class="mk" style="background:rgba(245,158,11,.12);color:var(--warn-fg)"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8"><path d="M12 21s7-5 7-11a7 7 0 0 0-14 0c0 6 7 11 7 11z"/><circle cx="12" cy="10" r="2.5"/></svg></span>
        </div>
        <div class="v">{{ uniqueCidrCount }}</div>
        <div class="d">Unique CIDR ranges defined</div>
      </div>
    </div>

    <div class="dx-tools">
      <!-- Type Filter -->
      <Menu as="div" class="relative inline-block">
        <MenuButton class="dx-sel">
          {{ filterType ? typeLabel(filterType) : 'All Types' }}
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
              <button @click="filterType = ''" :class="{ active }">All Types</button>
            </MenuItem>
            <MenuItem v-for="t in availableTypes" :key="t.value" v-slot="{ active }">
              <button @click="filterType = t.value" :class="{ active }">{{ t.label }}</button>
            </MenuItem>
          </MenuItems>
        </transition>
      </Menu>

      <!-- Status Filter -->
      <Menu as="div" class="relative inline-block">
        <MenuButton class="dx-sel">
          {{ filterStatus ? (filterStatus === 'active' ? 'Active' : 'Inactive') : 'All Status' }}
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
          <MenuItems class="absolute left-0 z-20 mt-2 w-56 origin-top-left dx-menu">
            <MenuItem v-slot="{ active }">
              <button @click="filterStatus = ''" :class="{ active }">All Status</button>
            </MenuItem>
            <MenuItem v-slot="{ active }">
              <button @click="filterStatus = 'active'" :class="{ active }">Active</button>
            </MenuItem>
            <MenuItem v-slot="{ active }">
              <button @click="filterStatus = 'inactive'" :class="{ active }">Inactive</button>
            </MenuItem>
          </MenuItems>
        </transition>
      </Menu>

      <!-- Search -->
      <div class="dx-search">
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><circle cx="11" cy="11" r="7"/><path d="M21 21l-4-4"/></svg>
        <input type="text" v-model="searchQuery" placeholder="Search name, CIDR, description..." />
      </div>

      <button v-if="filtersActive" type="button" class="dx-sel" @click="clearFilters">
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M18 6L6 18M6 6l12 12"/></svg>
        Clear
      </button>
    </div>

    <!-- Networks Table -->
    <div class="panel" style="margin:0">
      <div class="ph">
        <div>
          <h3>Networks</h3>
          <div style="font-size:12px;color:var(--fg-3);margin-top:3px">Manage network definitions for routing</div>
        </div>
        <div style="display:flex;align-items:center;gap:14px">
          <!-- Pagination Controls -->
          <div v-if="totalPages > 1" class="pager">
            <button
              @click="currentPage = Math.max(1, currentPage - 1)"
              :disabled="currentPage === 1"
            >
              <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2"><path d="M15 6l-6 6 6 6"/></svg>
            </button>
            <span class="pinfo">Page {{ currentPage }} of {{ totalPages }}</span>
            <button
              @click="currentPage = Math.min(totalPages, currentPage + 1)"
              :disabled="currentPage === totalPages"
            >
              <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2"><path d="M9 6l6 6-6 6"/></svg>
            </button>
          </div>

          <button @click="openCreateModal" class="btn btn-primary btn-sm">
            <PlusIcon class="h-4 w-4" />
            Add Network
          </button>
          <button @click="loadNetworks" :disabled="isLoading" class="btn btn-ghost btn-sm">
            <ArrowPathIcon :class="['h-4 w-4', isLoading && 'animate-spin']" />
            Refresh
          </button>
        </div>
      </div>

      <div class="overflow-x-auto">
        <table class="tbl">
          <thead>
            <tr>
              <th>
                <button @click="sortBy('network_name')" class="thsort">
                  Network Name
                  <ChevronDownIcon v-if="sortColumn === 'network_name' && sortOrder === 'desc'" class="h-3.5 w-3.5" />
                  <ChevronUpIcon v-else-if="sortColumn === 'network_name' && sortOrder === 'asc'" class="h-3.5 w-3.5" />
                  <ChevronUpDownIcon v-else class="h-3.5 w-3.5 opacity-40" />
                </button>
              </th>
              <th>
                <button @click="sortBy('network_cidr')" class="thsort">
                  CIDR
                  <ChevronDownIcon v-if="sortColumn === 'network_cidr' && sortOrder === 'desc'" class="h-3.5 w-3.5" />
                  <ChevronUpIcon v-else-if="sortColumn === 'network_cidr' && sortOrder === 'asc'" class="h-3.5 w-3.5" />
                  <ChevronUpDownIcon v-else class="h-3.5 w-3.5 opacity-40" />
                </button>
              </th>
              <th>
                <button @click="sortBy('network_type')" class="thsort">
                  Type
                  <ChevronDownIcon v-if="sortColumn === 'network_type' && sortOrder === 'desc'" class="h-3.5 w-3.5" />
                  <ChevronUpIcon v-else-if="sortColumn === 'network_type' && sortOrder === 'asc'" class="h-3.5 w-3.5" />
                  <ChevronUpDownIcon v-else class="h-3.5 w-3.5 opacity-40" />
                </button>
              </th>
              <th>Location</th>
              <th>Status</th>
              <th style="text-align:right">Actions</th>
            </tr>
          </thead>
          <tbody>
            <tr v-if="sortedNetworks.length === 0 && !isLoading">
              <td colspan="6" style="text-align:center;padding:48px 18px">
                <GlobeAltIcon class="mx-auto h-12 w-12" style="color:var(--fg-4)" />
                <template v-if="filtersActive">
                  <p class="mt-2 text-sm" style="color:var(--fg-3)">No networks match the current filters</p>
                  <p class="text-xs" style="color:var(--fg-4)">{{ networks.length }} network(s) are hidden by the filters</p>
                </template>
                <template v-else>
                  <p class="mt-2 text-sm" style="color:var(--fg-3)">No networks defined</p>
                  <p class="text-xs" style="color:var(--fg-4)">Click "Add Network" to create your first network</p>
                </template>
              </td>
            </tr>
            <tr v-if="isLoading">
              <td colspan="6" style="text-align:center;padding:48px 18px">
                <ArrowPathIcon class="mx-auto h-12 w-12 animate-spin" style="color:var(--fg-4)" />
                <p class="mt-2 text-sm" style="color:var(--fg-3)">Loading networks...</p>
              </td>
            </tr>
            <tr v-for="network in paginatedNetworks" :key="network.id">
              <td>
                <div class="ent">
                  <span class="ei">
                    <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7"><circle cx="12" cy="12" r="9"/><path d="M3 12h18M12 3a14 14 0 0 1 0 18M12 3a14 14 0 0 0 0 18"/></svg>
                  </span>
                  <div>
                    <b>{{ network.network_name }}</b>
                    <small v-if="network.description">{{ network.description }}</small>
                  </div>
                </div>
              </td>
              <td class="mono-cell fg">{{ network.network_cidr }}</td>
              <td>
                <span class="typ" :class="getTypeClass(network.network_type)">{{ network.network_type }}</span>
              </td>
              <td class="mono-cell">{{ network.location || '-' }}</td>
              <td>
                <span v-if="network.is_active" class="st-active">Active</span>
                <span v-else class="st-inactive">Inactive</span>
              </td>
              <td>
                <div class="rowacts">
                  <AppTooltip text="Edit network">
                    <button @click="openEditModal(network)">
                      <PencilIcon class="h-[15px] w-[15px]" />
                    </button>
                  </AppTooltip>
                  <AppTooltip text="Delete network">
                    <button class="del" @click="confirmDelete(network)">
                      <TrashIcon class="h-[15px] w-[15px]" />
                    </button>
                  </AppTooltip>
                </div>
              </td>
            </tr>
          </tbody>
        </table>
      </div>

      <div v-if="sortedNetworks.length > 0" class="tbl-tools" style="border-top:1px solid var(--line);border-bottom:0">
        <span class="mono" style="font-size:11px;color:var(--fg-4)">
          Showing {{ ((currentPage - 1) * itemsPerPage) + 1 }} to {{ Math.min(currentPage * itemsPerPage, sortedNetworks.length) }} of {{ sortedNetworks.length }} network(s)
        </span>
      </div>
    </div>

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
                    <GlobeAltIcon aria-hidden="true" />
                  </span>
                  <div>
                    <span class="k"><span class="br">[</span> NETWORK <span class="br">]</span></span>
                    <DialogTitle as="h3">{{ isEditMode ? 'Edit Network' : 'Create Network' }}</DialogTitle>
                    <p class="sub">Define a network range for routing and assignments</p>
                  </div>
                  <button type="button" class="x" aria-label="Close" @click="closeModal">
                    <XMarkIcon aria-hidden="true" />
                  </button>
                </div>

                <div class="dlg-body">
                  <form @submit.prevent="handleSubmit">
                    <!-- Network Name -->
                    <div>
                      <label class="flabel">Network Name <span class="req">*</span></label>
                      <input
                        v-model="formData.network_name"
                        type="text"
                        required
                        class="inp"
                        placeholder="e.g., Corporate LAN"
                      />
                    </div>

                    <!-- Network CIDR -->
                    <div style="margin-top:18px">
                      <label class="flabel">Network CIDR <span class="req">*</span></label>
                      <input
                        v-model="formData.network_cidr"
                        type="text"
                        required
                        :class="['inp', cidrError ? 'inp-err' : '']"
                        placeholder="e.g., 10.0.0.0/8 or 2001:db8::/32"
                        @input="validateCidrInput"
                      />
                      <div v-if="cidrError" class="fhint fhint-err">{{ cidrError }}</div>
                      <div v-else-if="isEditMode && formData.network_cidr.trim() !== originalCidr" class="fhint">
                        Routes and access rules follow the new range. Bypass lists of interfaces keep the old one, change them there.
                      </div>
                      <div v-else class="fhint">Use CIDR notation (IPv4: 192.168.1.0/24, IPv6: 2a01:4f8::/32)</div>
                    </div>

                    <!-- Network Type -->
                    <div style="margin-top:18px">
                      <label class="flabel">Network Type <span class="req">*</span></label>
                      <Listbox v-model="formData.network_type">
                        <div class="relative w-full">
                          <ListboxButton class="sel selbtn">
                            <span class="truncate" :class="formData.network_type ? '' : 'opacity-60'">{{ getNetworkTypeLabel }}</span>
                            <ChevronUpDownIcon class="selchev" aria-hidden="true" />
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
                              <ListboxOption
                                v-for="type in networkTypes"
                                :key="type.value"
                                :value="type.value"
                                v-slot="{ active, selected }"
                                as="template"
                              >
                                <button type="button" :class="['selopt', active ? 'selopt-active' : '', selected ? 'selopt-sel' : '']">
                                  <span class="truncate" style="display:flex;align-items:center;gap:8px">
                                    <component :is="type.icon" style="width:16px;height:16px;flex:none" />
                                    {{ type.label }}
                                  </span>
                                  <CheckIcon v-if="selected" class="selopt-check" aria-hidden="true" />
                                </button>
                              </ListboxOption>
                            </ListboxOptions>
                          </transition>
                        </div>
                      </Listbox>
                    </div>

                    <!-- Location -->
                    <div style="margin-top:18px">
                      <label class="flabel">Location</label>
                      <input
                        v-model="formData.location"
                        type="text"
                        class="inp"
                        placeholder="e.g., Headquarters - Floor 3"
                      />
                    </div>

                    <!-- Description -->
                    <div style="margin-top:18px">
                      <label class="flabel">Description</label>
                      <textarea
                        v-model="formData.description"
                        rows="3"
                        class="inp"
                        placeholder="Optional description for this network"
                      ></textarea>
                    </div>

                    <!-- VLAN ID (optional) -->
                    <div style="margin-top:18px">
                      <label class="flabel">VLAN ID <span class="opt">(optional)</span></label>
                      <NumberInput
                        v-model="formData.vlan_id"
                        :min="1"
                        :max="4094"
                        placeholder="Leave empty for no VLAN"
                      />
                      <div class="fhint">Valid range: 1-4094 (leave empty if not using VLAN)</div>
                    </div>

                    <!-- Active Status -->
                    <div style="margin-top:18px">
                      <AppSwitch v-model="formData.is_active" label="Network is active" />
                    </div>
                  </form>
                </div>

                <div class="dlg-foot dlg-foot--end">
                  <div class="foot-btns">
                    <button type="button" @click="closeModal" class="btn btn-ghost">
                      Cancel
                    </button>
                    <button type="button" @click="handleSubmit" :disabled="isSaving" class="btn btn-primary">
                      <ArrowPathIcon v-if="isSaving" class="h-4 w-4 animate-spin" />
                      {{ isSaving ? 'Saving...' : (isEditMode ? 'Update Network' : 'Create Network') }}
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
  </div>
</template>

<script setup lang="ts">
import { tr } from '@/i18n'
import { ref, computed, watch, onMounted } from 'vue'
import { listNetworks, createNetwork, updateNetwork, deleteNetwork as deleteNetworkApi, type Network } from '@/services/routingApi'
import AppSwitch from '@/components/ui/AppSwitch.vue'
import { isValidCIDR } from '@/utils/cidrValidation'
import { useDialog } from '@/composables/useDialog'
import { useToast } from '@/composables/useToast'
import { apiErrorText } from '@/utils/apiErrorText'
import { useStatCardFilter } from '@/composables/useStatCardFilter.js'
import {
  Dialog,
  DialogPanel,
  DialogTitle,
  TransitionChild,
  TransitionRoot,
  Listbox,
  ListboxButton,
  ListboxOptions,
  ListboxOption,
  Menu,
  MenuButton,
  MenuItems,
  MenuItem
} from '@headlessui/vue'
import {
  GlobeAltIcon,
  PlusIcon,
  PencilIcon,
  TrashIcon,
  ArrowPathIcon,
  ChevronUpDownIcon,
  ChevronUpIcon,
  ChevronDownIcon,
  BuildingOfficeIcon,
  CloudIcon,
  ShieldCheckIcon,
  ServerIcon,
  WifiIcon,
  CpuChipIcon,
  UserGroupIcon,
  XMarkIcon,
  CheckIcon
} from '@heroicons/vue/24/outline'
import NumberInput from '@/components/ui/NumberInput.vue'
import AppTooltip from '@/components/ui/AppTooltip.vue'

const { showConfirm } = useDialog()
const { showToast } = useToast()

// State
const networks = ref<Network[]>([])
const isLoading = ref(false)
const isSaving = ref(false)
const isModalOpen = ref(false)
const isEditMode = ref(false)
const currentEditId = ref<string | null>(null)
const cidrError = ref<string | null>(null)
const originalCidr = ref('')

// Pagination
const currentPage = ref(1)
const itemsPerPage = 20

// Sorting
const sortColumn = ref<keyof Network>('network_name')
const sortOrder = ref<'asc' | 'desc'>('asc')

// Network Types Configuration
const networkTypes = [
  { value: 'datacenter', label: tr('Datacenter'), icon: ServerIcon },
  { value: 'office', label: tr('Office'), icon: BuildingOfficeIcon },
  { value: 'remote_office', label: tr('Remote Office'), icon: BuildingOfficeIcon },
  { value: 'cloud_vpc', label: tr('Cloud VPC'), icon: CloudIcon },
  { value: 'vpn_subnet', label: tr('VPN Subnet'), icon: ShieldCheckIcon },
  { value: 'management', label: tr('Management'), icon: CpuChipIcon },
  { value: 'dmz', label: tr('DMZ'), icon: ShieldCheckIcon },
  { value: 'customer_network', label: tr('Customer Network'), icon: UserGroupIcon },
  { value: 'partner_network', label: tr('Partner Network'), icon: WifiIcon },
  { value: 'other', label: tr('Other'), icon: GlobeAltIcon }
]

// Form Data
const formData = ref({
  network_name: '',
  network_cidr: '',
  network_type: '',
  location: '',
  description: '',
  vlan_id: null as number | null,
  is_active: true
})

// Get network type label for display
const getNetworkTypeLabel = computed(() => {
  const type = networkTypes.find(t => t.value === formData.value.network_type)
  return type ? type.label : tr('Select type...')
})

// Toolbar filters. familyFilter is the one the stat cards drive ('' = show all);
// the rest come from the toolbar. All of them AND together.
const searchQuery = ref('')
const filterType = ref('')
const filterStatus = ref('')
const familyFilter = ref('')

const isIPv6 = (n) => !!n.network_cidr && n.network_cidr.includes(':')

// Only offer types that actually occur -- a dropdown entry that can never match a
// row is noise. Labels come from the same networkTypes list the create form uses.
const availableTypes = computed(() => {
  const present = new Set(networks.value.map(n => n.network_type).filter(Boolean))
  return networkTypes.filter(t => present.has(t.value))
})

const typeLabel = (value) => networkTypes.find(t => t.value === value)?.label || value

const filteredNetworks = computed(() => {
  const q = searchQuery.value.trim().toLowerCase()
  return networks.value.filter((n) => {
    if (familyFilter.value === 'ipv4' && (!n.network_cidr || isIPv6(n))) return false
    if (familyFilter.value === 'ipv6' && !isIPv6(n)) return false

    if (filterType.value && n.network_type !== filterType.value) return false

    if (filterStatus.value === 'active' && !n.is_active) return false
    if (filterStatus.value === 'inactive' && n.is_active) return false

    if (q) {
      const hay = [n.network_name, n.network_cidr, n.description, n.location]
        .filter(Boolean).join(' ').toLowerCase()
      if (!hay.includes(q)) return false
    }
    return true
  })
})

const filtersActive = computed(() =>
  !!(searchQuery.value.trim() || filterType.value || filterStatus.value || familyFilter.value)
)

const clearFilters = () => {
  searchQuery.value = ''
  filterType.value = ''
  filterStatus.value = ''
  familyFilter.value = ''
}

// A shorter list can leave a held page number past the end.
const { statCard } = useStatCardFilter(familyFilter, {
  onChange: () => { currentPage.value = 1 }
})
watch([searchQuery, filterType, filterStatus], () => { currentPage.value = 1 })

// Computed
const sortedNetworks = computed(() => {
  const sorted = [...filteredNetworks.value].sort((a, b) => {
    const aVal = a[sortColumn.value]
    const bVal = b[sortColumn.value]

    if (aVal === null || aVal === undefined) return 1
    if (bVal === null || bVal === undefined) return -1

    if (typeof aVal === 'string' && typeof bVal === 'string') {
      return sortOrder.value === 'asc'
        ? aVal.localeCompare(bVal)
        : bVal.localeCompare(aVal)
    }

    return sortOrder.value === 'asc'
      ? (aVal < bVal ? -1 : 1)
      : (aVal > bVal ? -1 : 1)
  })
  return sorted
})

// Stat card computeds
const ipv4Count = computed(() => networks.value.filter(n => n.network_cidr && !n.network_cidr.includes(':')).length)
const ipv6Count = computed(() => networks.value.filter(n => n.network_cidr && n.network_cidr.includes(':')).length)
const uniqueCidrCount = computed(() => new Set(networks.value.map(n => n.network_cidr)).size)

const totalPages = computed(() => Math.ceil(sortedNetworks.value.length / itemsPerPage))

const paginatedNetworks = computed(() => {
  const start = (currentPage.value - 1) * itemsPerPage
  const end = start + itemsPerPage
  return sortedNetworks.value.slice(start, end)
})

// Methods
async function loadNetworks() {
  isLoading.value = true
  try {
    networks.value = await listNetworks(true)
  } catch (error) {
    console.error('Failed to load networks:', error)
    showToast(tr('Failed to load networks: {0}', [apiErrorText(error)]), 'error')
  } finally {
    isLoading.value = false
  }
}

function sortBy(column: keyof Network) {
  if (sortColumn.value === column) {
    sortOrder.value = sortOrder.value === 'asc' ? 'desc' : 'asc'
  } else {
    sortColumn.value = column
    sortOrder.value = 'asc'
  }
}

// CIDR Validation
function validateCidrInput() {
  const cidr = formData.value.network_cidr.trim()
  if (!cidr) {
    cidrError.value = null
    return
  }
  if (!isValidCIDR(cidr)) {
    cidrError.value = tr('Invalid CIDR notation. Use IPv4 (e.g., 10.0.0.0/8) or IPv6 (e.g., 2a01:4f8::/32)')
  } else {
    cidrError.value = null
  }
}

function getTypeColor(type: string): string {
  const colors: Record<string, string> = {
    lan: 'bg-info-100 text-info-800 dark:bg-info-900/30 dark:text-info-300',
    wan: 'bg-secondary-100 text-secondary-800 dark:bg-secondary-900/30 dark:text-secondary-300',
    vpn: 'bg-success-100 text-success-800 dark:bg-success-900/30 dark:text-success-300',
    datacenter: 'bg-secondary-100 text-secondary-800 dark:bg-secondary-900/30 dark:text-secondary-300',
    cloud: 'bg-secondary-100 text-secondary-800 dark:bg-secondary-900/30 dark:text-secondary-300',
    dmz: 'bg-warning-100 text-warning-800 dark:bg-warning-900/30 dark:text-warning-300',
    management: 'bg-secondary-100 text-secondary-800 dark:bg-secondary-900/30 dark:text-secondary-300',
    guest: 'bg-warning-100 text-warning-800 dark:bg-warning-900/30 dark:text-warning-300',
    iot: 'bg-secondary-100 text-secondary-800 dark:bg-secondary-900/30 dark:text-secondary-300',
    other: 'bg-surface-secondary text-text dark:bg-surface-tertiary dark:text-text-secondary'
  }
  return colors[type] || colors.other
}

// Maps the network_type to a console .typ variant class (presentation only)
function getTypeClass(type: string): string {
  const variants: Record<string, string> = {
    datacenter: 'dc',
    cloud_vpc: 'cloud',
    vpn_subnet: 'vpn',
    dmz: 'cloud',
    management: 'dc',
    office: 'remote',
    remote_office: 'remote',
    customer_network: 'remote',
    partner_network: 'remote'
  }
  return variants[type] || 'remote'
}

function openCreateModal() {
  isEditMode.value = false
  currentEditId.value = null
  cidrError.value = null
  formData.value = {
    network_name: '',
    network_cidr: '',
    network_type: '',
    location: '',
    description: '',
    vlan_id: null,
    is_active: true
  }
  isModalOpen.value = true
}

function openEditModal(network: Network) {
  isEditMode.value = true
  currentEditId.value = network.id
  originalCidr.value = network.network_cidr
  cidrError.value = null
  formData.value = {
    network_name: network.network_name,
    network_cidr: network.network_cidr,
    network_type: network.network_type,
    location: network.location || '',
    description: network.description || '',
    vlan_id: network.vlan_id,
    is_active: network.is_active
  }
  isModalOpen.value = true
}

function closeModal() {
  isModalOpen.value = false
}

async function handleSubmit() {
  // Validate CIDR before submit
  validateCidrInput()
  if (cidrError.value) {
    return
  }

  // Prepare data - convert empty VLAN ID to null
  const submitData = {
    ...formData.value,
    vlan_id: formData.value.vlan_id || null
  }

  // Validate VLAN ID if provided
  if (submitData.vlan_id !== null && (submitData.vlan_id < 1 || submitData.vlan_id > 4094)) {
    showToast(tr('VLAN ID must be between 1 and 4094'), 'error')
    return
  }

  isSaving.value = true
  try {
    if (isEditMode.value && currentEditId.value) {
      await updateNetwork(currentEditId.value, submitData)
    } else {
      await createNetwork(submitData)
    }
    await loadNetworks()
    closeModal()
  } catch (error) {
    console.error('Failed to save network:', error)
    showToast(isEditMode.value ? tr('Failed to update network: {0}', [apiErrorText(error)]) : tr('Failed to create network: {0}', [apiErrorText(error)]), 'error')
  } finally {
    isSaving.value = false
  }
}

async function confirmDelete(network: Network) {
  const confirmed = await showConfirm({
    title: tr('Delete Network'),
    message: tr('Are you sure you want to delete network "{0}"? This action cannot be undone.', [network.network_name]),
    confirmText: tr('Delete'),
    cancelText: tr('Cancel'),
    danger: true
  })
  if (!confirmed) return

  try {
    await deleteNetworkApi(network.id)
    await loadNetworks()
  } catch (error) {
    console.error('Failed to delete network:', error)
    showToast(tr('Failed to delete network: {0}', [apiErrorText(error)]), 'error')
  }
}

// Lifecycle
onMounted(loadNetworks)
</script>

<style scoped>
/* ===== toolbar (same rules as ServiceDiscoveryView: .dx-tools / .dx-search / .dx-sel) ===== */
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

/* ===== table sort-header button ===== */
.thsort{display:inline-flex;align-items:center;gap:6px;font-family:var(--mono);font-size:10.5px;letter-spacing:.06em;text-transform:uppercase;color:var(--fg-4);font-weight:500;background:transparent;border:0;cursor:pointer;padding:0}
.thsort:hover{color:var(--teal)}

/* ===== entity name cell (mockup .ent / .ei) ===== */
.ent{display:flex;align-items:center;gap:13px}
.ent .ei{width:34px;height:34px;border-radius:10px;background:rgba(0,205,171,.1);color:var(--teal);display:flex;align-items:center;justify-content:center;flex:none}
.ent .ei svg{width:18px;height:18px}
.ent b{font-size:13.5px;font-weight:600;color:var(--fg);display:block}
.ent small{font-size:11.5px;color:var(--fg-4)}

/* ===== type pill (mockup .typ + variants) ===== */
.typ{font-family:var(--mono);font-size:11px;font-weight:600;padding:5px 10px;border-radius:8px;border:1px solid;display:inline-block;white-space:nowrap}
.typ.remote{color:#7fd0ff;background:rgba(59,130,246,.1);border-color:rgba(59,130,246,.28)}
.typ.vpn{color:var(--teal);background:rgba(0,205,171,.1);border-color:var(--line-teal)}
.typ.dc{color:#c89bf5;background:rgba(168,85,247,.12);border-color:rgba(168,85,247,.3)}
.typ.cloud{color:var(--warn-fg);background:rgba(245,158,11,.12);border-color:rgba(245,158,11,.3)}

/* ===== status (mockup .st-active) ===== */
.st-active{display:inline-flex;align-items:center;gap:8px;font-family:var(--mono);font-size:12.5px;font-weight:600;color:var(--ok-fg)}
.st-active::before{content:"";width:7px;height:7px;border-radius:50%;background:var(--ok-fg);box-shadow:0 0 7px var(--ok-fg)}
.st-inactive{display:inline-flex;align-items:center;gap:8px;font-family:var(--mono);font-size:12.5px;font-weight:600;color:var(--fg-3)}
.st-inactive::before{content:"";width:7px;height:7px;border-radius:50%;background:var(--fg-3)}

/* ===== mono cell ===== */
.mono-cell{font-family:var(--mono);font-size:12.5px;color:var(--fg-2)}
.mono-cell.fg{color:var(--fg)}

/* ===== row actions (mockup .rowacts) ===== */
.rowacts{display:flex;align-items:center;gap:3px;justify-content:flex-end}
.rowacts button{width:28px;height:28px;border-radius:7px;border:0;background:transparent;color:var(--fg-4);cursor:pointer;display:flex;align-items:center;justify-content:center;transition:.15s}
.rowacts button svg{width:15px;height:15px}
.rowacts button:hover{background:rgba(0,205,171,.1);color:var(--teal)}
.rowacts button.del:hover{background:rgba(238,66,61,.12);color:var(--danger-fg)}

/* ===== pager (mockup .pager) ===== */
.pager{display:flex;align-items:center;gap:10px}
.pager .pinfo{font-family:var(--mono);font-size:12px;color:var(--fg-3)}
.pager button{width:32px;height:32px;border-radius:9px;border:1px solid var(--line-2);background:transparent;color:var(--fg-3);cursor:pointer;display:flex;align-items:center;justify-content:center;transition:.2s}
.pager button:hover:not(:disabled){border-color:var(--line-teal);color:var(--teal)}
.pager button:disabled{opacity:.4;cursor:not-allowed}
.pager button svg{width:15px;height:15px}

/* ===== tabs as router-links (reuse global .tab look) ===== */
.tabs :deep(a.tab){text-decoration:none}
.tab>svg{vertical-align:-3px}
</style>

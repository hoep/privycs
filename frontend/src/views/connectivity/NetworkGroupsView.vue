<template>
  <div class="min-h-screen">
    <!-- Console Header -->
    <div>
      <div>
        <div class="phead">
          <div>
            <span class="k">[ NETWORK GROUPS ]</span>
            <h1>Network Groups</h1>
            <p class="sub">Organize networks into logical groups for access control</p>
          </div>
          <button class="btn btn-primary btn-sm" @click="openCreateModal">
            <PlusIcon /> Create Group
          </button>
        </div>

        <!-- Tabs -->
        <nav class="tabs">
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
    <div class="pb-10">
      <!-- KPI strip -->
      <div class="dx-kpis" style="grid-template-columns:repeat(3,1fr)">
        <div class="dx-kpi">
          <div class="top">
            <span class="l">Total Groups</span>
            <span class="mk"><FolderIcon /></span>
          </div>
          <div class="v">{{ networkGroups.length }}</div>
          <div class="d">Network groups defined</div>
        </div>
        <div class="dx-kpi">
          <div class="top">
            <span class="l">Total Networks</span>
            <span class="mk"><GlobeAltIcon /></span>
          </div>
          <div class="v">{{ totalNetworksInGroups }}</div>
          <div class="d">Networks assigned across all groups</div>
        </div>
        <div class="dx-kpi">
          <div class="top">
            <span class="l">Avg Networks/Group</span>
            <span class="mk"><ChartBarIcon /></span>
          </div>
          <div class="v">{{ avgNetworksPerGroup }}</div>
          <div class="d">Average networks per group</div>
        </div>
      </div>

      <!-- Loading State -->
      <div v-if="loading" class="flex items-center justify-center py-12">
        <div class="animate-spin rounded-full h-12 w-12 border-b-2 border-primary-600"></div>
      </div>

      <!-- Empty State -->
      <div v-else-if="networkGroups.length === 0" class="panel" style="margin:0">
        <div class="empty">
          <div class="ic"><Square3Stack3DIcon /></div>
          <h3>No network groups</h3>
          <p>Get started by creating a network group.</p>
          <button class="btn btn-primary btn-sm" style="margin-top:18px" @click="openCreateModal">
            <PlusIcon /> Create Network Group
          </button>
        </div>
      </div>

      <!-- Network Groups Table -->
      <div v-else class="panel" style="margin:0">
        <div class="ph">
          <div>
            <h3>Network Groups</h3>
            <div style="font-size:12px;color:var(--fg-3);margin-top:3px">{{ sortedGroups.length }} group(s)</div>
          </div>
          <div class="ph-tools">
            <div v-if="totalPages > 1" class="pager">
              <button @click="currentPage = Math.max(1, currentPage - 1)" :disabled="currentPage === 1">
                <ChevronLeftIcon />
              </button>
              <span class="pinfo">Page {{ currentPage }} of {{ totalPages }}</span>
              <button @click="currentPage = Math.min(totalPages, currentPage + 1)" :disabled="currentPage === totalPages">
                <ChevronRightIcon />
              </button>
            </div>
          </div>
        </div>

        <div class="overflow-x-auto"><table class="tbl">
          <thead>
            <tr>
              <th>
                <button @click="sortBy('group_name')" class="sorthead">
                  Group Name
                  <ChevronDownIcon v-if="sortColumn === 'group_name' && sortOrder === 'desc'" class="sorticon" />
                  <ChevronUpIcon v-else-if="sortColumn === 'group_name' && sortOrder === 'asc'" class="sorticon" />
                  <ChevronUpDownIcon v-else class="sorticon sortable" />
                </button>
              </th>
              <th>Description</th>
              <th>Color</th>
              <th>
                <button @click="sortBy('member_count')" class="sorthead">
                  Members
                  <ChevronDownIcon v-if="sortColumn === 'member_count' && sortOrder === 'desc'" class="sorticon" />
                  <ChevronUpIcon v-else-if="sortColumn === 'member_count' && sortOrder === 'asc'" class="sorticon" />
                  <ChevronUpDownIcon v-else class="sorticon sortable" />
                </button>
              </th>
              <th>Status</th>
              <th style="text-align:right">Actions</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="group in paginatedGroups" :key="group.id">
              <td>
                <div class="ent">
                  <span class="ei" style="background:transparent">
                    <component
                      :is="getIcon(group.icon)"
                      :style="{ color: group.color || '#3B82F6' }"
                    />
                  </span>
                  <b>{{ group.group_name }}</b>
                </div>
              </td>
              <td class="mono-cell">{{ group.description || '-' }}</td>
              <td>
                <span class="colorchip">
                  <span class="sw" :style="{ background: group.color || '#3B82F6' }"></span>
                  {{ group.color || '#3B82F6' }}
                </span>
              </td>
              <td>
                <span class="cnt-pill">{{ group.member_count || 0 }} networks</span>
              </td>
              <td>
                <span class="badge-on">Active</span>
              </td>
              <td>
                <div class="rowacts">
                  <AppTooltip text="Edit group">
                    <button @click="editGroup(group)">
                      <PencilIcon />
                    </button>
                  </AppTooltip>
                  <AppTooltip text="Manage members">
                    <button @click="openManageModal(group)">
                      <UsersIcon />
                    </button>
                  </AppTooltip>
                  <AppTooltip text="Delete group">
                    <button class="del" @click="deleteGroup(group)">
                      <TrashIcon />
                    </button>
                  </AppTooltip>
                </div>
              </td>
            </tr>
          </tbody>
        </table></div>

        <div v-if="sortedGroups.length > 0" class="tbl-tools" style="border-top:1px solid var(--line);border-bottom:0">
          <span class="mono" style="font-size:11px;color:var(--fg-4)">
            Showing {{ ((currentPage - 1) * itemsPerPage) + 1 }} to {{ Math.min(currentPage * itemsPerPage, sortedGroups.length) }} of {{ sortedGroups.length }} group(s)
          </span>
          <div v-if="totalPages > 1" class="pager">
            <button @click="currentPage = Math.max(1, currentPage - 1)" :disabled="currentPage === 1">
              <ChevronLeftIcon />
            </button>
            <span class="pinfo">Page {{ currentPage }} of {{ totalPages }}</span>
            <button @click="currentPage = Math.min(totalPages, currentPage + 1)" :disabled="currentPage === totalPages">
              <ChevronRightIcon />
            </button>
          </div>
        </div>
      </div>
    </div>

    <!-- Create/Edit Network Group Modal -->
    <TransitionRoot as="template" :show="showCreateModal">
      <Dialog as="div" class="relative z-50" @close="showCreateModal = false">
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
              <DialogPanel class="dlg dlg--sm" style="overflow:visible">
                <!-- ================= HEADER ================= -->
                <div class="dlg-head">
                  <span class="gi">
                    <FolderIcon aria-hidden="true" />
                  </span>
                  <div>
                    <span class="k"><span class="br">[</span> NETWORK GROUP <span class="br">]</span></span>
                    <DialogTitle as="h3">{{ isEditMode ? 'Edit Network Group' : 'Create Network Group' }}</DialogTitle>
                    <p class="sub">
                      {{ isEditMode ? 'Update this network group definition' : 'Group networks together for access control' }}
                    </p>
                  </div>
                  <button type="button" class="x" aria-label="Close" @click="showCreateModal = false">
                    <XMarkIcon aria-hidden="true" />
                  </button>
                </div>

                <!-- ================= BODY ================= -->
                <div class="dlg-body" style="overflow:visible">
                  <div style="margin-bottom:18px">
                    <label class="flabel">Group Name *</label>
                    <input
                      v-model="newGroup.group_name"
                      type="text"
                      class="inp"
                      placeholder="e.g., Cloud Networks"
                    />
                  </div>

                  <div style="margin-bottom:18px">
                    <label class="flabel">Description</label>
                    <textarea
                      v-model="newGroup.description"
                      rows="3"
                      class="inp"
                      placeholder="Optional description"
                    ></textarea>
                  </div>

                  <div class="f2">
                    <div>
                      <label class="flabel">Color</label>
                      <AppColorPicker v-model="newGroup.color" />
                    </div>

                    <div>
                      <label class="flabel">Icon</label>
                      <Menu as="div" class="relative">
                        <MenuButton class="sel selbtn">
                          <span class="truncate" style="display:flex;align-items:center;gap:8px">
                            <component :is="getIconComponent(newGroup.icon)" class="h-5 w-5" aria-hidden="true" />
                            {{ getIconLabel(newGroup.icon) }}
                          </span>
                          <ChevronDownIcon class="selchev" aria-hidden="true" />
                        </MenuButton>
                        <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform opacity-100 scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform opacity-100 scale-100" leave-to-class="transform opacity-0 scale-95">
                          <MenuItems class="seldrop">
                            <MenuItem v-slot="{ active }">
                              <button type="button" @click="newGroup.icon = 'CloudIcon'" :class="['selopt', active ? 'selopt-active' : '', newGroup.icon === 'CloudIcon' ? 'selopt-sel' : '']">
                                <span class="truncate" style="display:flex;align-items:center;gap:8px">
                                  <CloudIcon class="h-5 w-5" aria-hidden="true" />
                                  Cloud
                                </span>
                                <CheckIcon v-if="newGroup.icon === 'CloudIcon'" class="selopt-check" aria-hidden="true" />
                              </button>
                            </MenuItem>
                            <MenuItem v-slot="{ active }">
                              <button type="button" @click="newGroup.icon = 'ServerIcon'" :class="['selopt', active ? 'selopt-active' : '', newGroup.icon === 'ServerIcon' ? 'selopt-sel' : '']">
                                <span class="truncate" style="display:flex;align-items:center;gap:8px">
                                  <ServerIcon class="h-5 w-5" aria-hidden="true" />
                                  Server
                                </span>
                                <CheckIcon v-if="newGroup.icon === 'ServerIcon'" class="selopt-check" aria-hidden="true" />
                              </button>
                            </MenuItem>
                            <MenuItem v-slot="{ active }">
                              <button type="button" @click="newGroup.icon = 'GlobeAltIcon'" :class="['selopt', active ? 'selopt-active' : '', newGroup.icon === 'GlobeAltIcon' ? 'selopt-sel' : '']">
                                <span class="truncate" style="display:flex;align-items:center;gap:8px">
                                  <GlobeAltIcon class="h-5 w-5" aria-hidden="true" />
                                  Globe
                                </span>
                                <CheckIcon v-if="newGroup.icon === 'GlobeAltIcon'" class="selopt-check" aria-hidden="true" />
                              </button>
                            </MenuItem>
                            <MenuItem v-slot="{ active }">
                              <button type="button" @click="newGroup.icon = 'ShieldCheckIcon'" :class="['selopt', active ? 'selopt-active' : '', newGroup.icon === 'ShieldCheckIcon' ? 'selopt-sel' : '']">
                                <span class="truncate" style="display:flex;align-items:center;gap:8px">
                                  <ShieldCheckIcon class="h-5 w-5" aria-hidden="true" />
                                  Shield
                                </span>
                                <CheckIcon v-if="newGroup.icon === 'ShieldCheckIcon'" class="selopt-check" aria-hidden="true" />
                              </button>
                            </MenuItem>
                            <MenuItem v-slot="{ active }">
                              <button type="button" @click="newGroup.icon = 'BuildingOfficeIcon'" :class="['selopt', active ? 'selopt-active' : '', newGroup.icon === 'BuildingOfficeIcon' ? 'selopt-sel' : '']">
                                <span class="truncate" style="display:flex;align-items:center;gap:8px">
                                  <BuildingOfficeIcon class="h-5 w-5" aria-hidden="true" />
                                  Office
                                </span>
                                <CheckIcon v-if="newGroup.icon === 'BuildingOfficeIcon'" class="selopt-check" aria-hidden="true" />
                              </button>
                            </MenuItem>
                          </MenuItems>
                        </transition>
                      </Menu>
                    </div>
                  </div>
                </div>

                <!-- ================= FOOTER ================= -->
                <div class="dlg-foot dlg-foot--end">
                  <div class="foot-btns">
                    <button type="button" class="btn btn-ghost" @click="showCreateModal = false">
                      Cancel
                    </button>
                    <button
                      type="button"
                      class="btn btn-primary"
                      :disabled="!newGroup.group_name"
                      @click="createGroup"
                    >
                      {{ isEditMode ? 'Update Group' : 'Create Group' }}
                    </button>
                  </div>
                </div>
              </DialogPanel>
            </TransitionChild>
          </div>
        </div>
      </Dialog>
    </TransitionRoot>

    <!-- Manage Networks Modal -->
    <TransitionRoot as="template" :show="showManageModal">
      <Dialog as="div" class="relative z-50" @close="showManageModal = false">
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
              <DialogPanel class="dlg dlg--lg">
                <!-- ================= HEADER ================= -->
                <div class="dlg-head">
                  <span class="gi">
                    <UsersIcon aria-hidden="true" />
                  </span>
                  <div>
                    <span class="k"><span class="br">[</span> NETWORK GROUP <span class="br">]</span></span>
                    <DialogTitle as="h3">Manage Networks - {{ selectedGroup?.group_name }}</DialogTitle>
                    <p class="sub">Assign and remove networks from this group</p>
                  </div>
                  <button type="button" class="x" aria-label="Close" @click="showManageModal = false">
                    <XMarkIcon aria-hidden="true" />
                  </button>
                </div>

                <!-- ================= BODY ================= -->
                <div class="dlg-body">
                  <!-- Two Column Layout: Available Networks (Left) and Assigned Networks (Right) -->
                  <div class="f2">
                    <!-- Available Networks (LEFT) -->
                    <div>
                      <h4 class="netcol-title">
                        Available Networks ({{ availableNetworks.length }})
                      </h4>
                      <div class="netcol">
                        <div v-if="availableNetworks.length === 0" class="netcol-empty">
                          All networks are assigned
                        </div>
                        <div
                          v-for="network in availableNetworks"
                          :key="network.id"
                          class="netrow"
                        >
                          <div class="flex items-center space-x-3">
                            <GlobeAltIcon class="h-5 w-5" style="color:var(--fg-3)" />
                            <div>
                              <div class="flex items-center space-x-2">
                                <p class="text-sm font-medium text-text">{{ network.network_name || network.name }}</p>
                                <span v-if="network.description && network.description.startsWith('Auto-discovered')" class="disc-pill">
                                  discovered
                                </span>
                              </div>
                              <p class="text-xs" style="color:var(--fg-4);font-family:var(--mono)">{{ network.network_cidr || network.cidr }}</p>
                            </div>
                          </div>
                          <AppTooltip text="Add to group">
                            <button @click="addNetworkToGroup(network)" class="netbtn add">
                              <PlusCircleIcon class="h-5 w-5" />
                            </button>
                          </AppTooltip>
                        </div>
                      </div>
                    </div>

                    <!-- Assigned Networks (RIGHT) -->
                    <div>
                      <h4 class="netcol-title">
                        Assigned Networks ({{ assignedNetworks.length }})
                      </h4>
                      <div class="netcol">
                        <div v-if="assignedNetworks.length === 0" class="netcol-empty">
                          No networks assigned
                        </div>
                        <div
                          v-for="network in sortedAssignedNetworks"
                          :key="network.id"
                          class="netrow"
                        >
                          <div class="flex items-center space-x-3">
                            <GlobeAltIcon class="h-5 w-5" style="color:var(--teal)" />
                            <div>
                              <div class="flex items-center space-x-2">
                                <p class="text-sm font-medium text-text">{{ network.network_name || network.name }}</p>
                                <span v-if="network.description && network.description.startsWith('Auto-discovered')" class="disc-pill">
                                  discovered
                                </span>
                              </div>
                              <p class="text-xs" style="color:var(--fg-4);font-family:var(--mono)">{{ network.network_cidr || network.cidr }}</p>
                            </div>
                          </div>
                          <AppTooltip text="Remove from group">
                            <button @click="removeNetworkFromGroup(network)" class="netbtn remove">
                              <MinusCircleIcon class="h-5 w-5" />
                            </button>
                          </AppTooltip>
                        </div>
                      </div>
                    </div>
                  </div>
                </div>

                <!-- ================= FOOTER ================= -->
                <div class="dlg-foot dlg-foot--end">
                  <div class="foot-btns">
                    <button type="button" class="btn btn-primary" @click="showManageModal = false">
                      Done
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

<script setup>
import { tr } from '@/i18n'
import { ref, computed, onMounted } from 'vue'
import { Dialog, DialogPanel, DialogTitle, TransitionRoot, TransitionChild, Menu, MenuButton, MenuItems, MenuItem } from '@headlessui/vue'
import { useDialog } from '@/composables/useDialog'
import { useToast } from '@/composables/useToast'
import {
  Square3Stack3DIcon,
  GlobeAltIcon,
  MapIcon,
  ServerIcon,
  ArrowsRightLeftIcon,
  PlusIcon,
  PencilIcon,
  TrashIcon,
  ArrowPathIcon,
  CloudIcon,
  ShieldCheckIcon,
  BuildingOfficeIcon,
  PlusCircleIcon,
  MinusCircleIcon,
  ChevronDownIcon,
  ChevronUpIcon,
  ChevronUpDownIcon,
  ChevronLeftIcon,
  ChevronRightIcon,
  UsersIcon,
  CircleStackIcon,
  FolderIcon,
  ChartBarIcon,
  XMarkIcon,
  CheckIcon
} from '@heroicons/vue/24/outline'
import { apiRequest, buildApiUrl } from '@/config/api'
import { apiErrorText } from '@/utils/apiErrorText'
import AppTooltip from '@/components/ui/AppTooltip.vue'
import AppColorPicker from '@/components/ui/AppColorPicker.vue'

const { showConfirm } = useDialog()
const { showToast } = useToast()

const networkGroups = ref([])
const allNetworks = ref([])
const loading = ref(true)
const showCreateModal = ref(false)
const showManageModal = ref(false)
const selectedGroup = ref(null)
const assignedNetworks = ref([])
const loadingMembers = ref(false)
const isEditMode = ref(false)
const currentEditId = ref(null)

// Pagination
const currentPage = ref(1)
const itemsPerPage = 20

// Sorting
const sortColumn = ref('group_name')
const sortOrder = ref('asc')

const newGroup = ref({
  group_name: '',
  description: '',
  color: '#3B82F6',
  icon: 'ServerIcon'
})

const getIcon = (iconName) => {
  const icons = {
    CloudIcon,
    ServerIcon,
    GlobeAltIcon,
    ShieldCheckIcon,
    BuildingOfficeIcon
  }
  return icons[iconName] || ServerIcon
}

// Stat card computeds
const totalNetworksInGroups = computed(() => networkGroups.value.reduce((sum, g) => sum + (g.member_count || 0), 0))
const avgNetworksPerGroup = computed(() => {
  if (networkGroups.value.length === 0) return '0'
  return (totalNetworksInGroups.value / networkGroups.value.length).toFixed(1)
})

const networkLabel = (n) => n.network_name || n.name || ''

const availableNetworks = computed(() => {
  const assignedIds = new Set(assignedNetworks.value.map(n => n.id))
  return allNetworks.value
    .filter(n => !assignedIds.has(n.id))
    .sort((a, b) => networkLabel(a).localeCompare(networkLabel(b), undefined, { sensitivity: 'base', numeric: true }))
})

const sortedAssignedNetworks = computed(() =>
  [...(assignedNetworks.value ?? [])].sort((a, b) =>
    networkLabel(a).localeCompare(networkLabel(b), undefined, { sensitivity: 'base', numeric: true })
  )
)

const sortedGroups = computed(() => {
  const sorted = [...networkGroups.value].sort((a, b) => {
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

const totalPages = computed(() => Math.ceil(sortedGroups.value.length / itemsPerPage))

const paginatedGroups = computed(() => {
  const start = (currentPage.value - 1) * itemsPerPage
  const end = start + itemsPerPage
  return sortedGroups.value.slice(start, end)
})

const sortBy = (column) => {
  if (sortColumn.value === column) {
    sortOrder.value = sortOrder.value === 'asc' ? 'desc' : 'asc'
  } else {
    sortColumn.value = column
    sortOrder.value = 'asc'
  }
}

const loadNetworkGroups = async () => {
  loading.value = true
  try {
    const url = buildApiUrl('/api/v1/network-groups')
    const data = await apiRequest(url)
    networkGroups.value = data.data || []
  } catch (error) {
    console.error('Failed to load network groups:', error)
    showToast(tr('Failed to load network groups: {0}', [apiErrorText(error)]), 'error')
  } finally {
    loading.value = false
  }
}

const loadAllNetworks = async () => {
  try {
    const url = buildApiUrl('/api/v1/networks')
    const data = await apiRequest(url)
    allNetworks.value = data.networks || []
  } catch (error) {
    console.error('Failed to load networks:', error)
  }
}

const openCreateModal = () => {
  isEditMode.value = false
  currentEditId.value = null
  newGroup.value = {
    group_name: '',
    description: '',
    color: '#3B82F6',
    icon: 'ServerIcon'
  }
  showCreateModal.value = true
}

const editGroup = (group) => {
  isEditMode.value = true
  currentEditId.value = group.id
  newGroup.value = {
    group_name: group.group_name,
    description: group.description || '',
    color: group.color || '#3B82F6',
    icon: group.icon || 'ServerIcon'
  }
  showCreateModal.value = true
}

const createGroup = async () => {
  try {
    const url = buildApiUrl(isEditMode.value ? `/api/v1/network-groups/${currentEditId.value}` : '/api/v1/network-groups')
    await apiRequest(url, {
      method: isEditMode.value ? 'PUT' : 'POST',
      body: JSON.stringify(newGroup.value)
    })
    showCreateModal.value = false
    newGroup.value = {
      group_name: '',
      description: '',
      color: '#3B82F6',
      icon: 'ServerIcon'
    }
    await loadNetworkGroups()
  } catch (error) {
    console.error('Failed to save network group:', error)
    showToast(tr('Failed to save network group: {0}', [apiErrorText(error)]), 'error')
  }
}

const openManageModal = async (group) => {
  selectedGroup.value = group
  showManageModal.value = true
  loadingMembers.value = true
  try {
    const url = buildApiUrl(`/api/v1/network-groups/${group.id}/members`)
    const data = await apiRequest(url)
    assignedNetworks.value = data.data || []
  } catch (error) {
    console.error('Failed to load group members:', error)
    showToast(tr('Failed to load the networks of the group: {0}', [apiErrorText(error)]), 'error')
    assignedNetworks.value = []
  } finally {
    loadingMembers.value = false
  }
}

const addNetworkToGroup = async (network) => {
  try {
    const url = buildApiUrl(`/api/v1/network-groups/${selectedGroup.value.id}/members`)
    await apiRequest(url, {
      method: 'POST',
      body: JSON.stringify({ network_id: network.id })
    })
    assignedNetworks.value.push(network)
    await loadNetworkGroups()
  } catch (error) {
    console.error('Failed to add network to group:', error)
    showToast(tr('Failed to add network to group: {0}', [apiErrorText(error)]), 'error')
  }
}

const removeNetworkFromGroup = async (network) => {
  const confirmed = await showConfirm({
    title: tr('Remove Network from Group'),
    message: tr('Remove "{0}" from "{1}"? The access rules of the group no longer cover this network: users lose access they had through the group, and a deny rule of the group no longer blocks it.', [networkLabel(network), selectedGroup.value.group_name]),
    confirmText: tr('Remove'),
    cancelText: tr('Cancel'),
    danger: true
  })
  if (!confirmed) return

  try {
    const url = buildApiUrl(`/api/v1/network-groups/${selectedGroup.value.id}/members/${network.id}`)
    await apiRequest(url, { method: 'DELETE' })
    assignedNetworks.value = assignedNetworks.value.filter(n => n.id !== network.id)
    await loadNetworkGroups()
  } catch (error) {
    console.error('Failed to remove network from group:', error)
    showToast(tr('Failed to remove network from group: {0}', [apiErrorText(error)]), 'error')
  }
}

const deleteGroup = async (group) => {
  const confirmed = await showConfirm({
    title: tr('Delete Network Group'),
    message: tr('Are you sure you want to delete network group "{0}"? This action cannot be undone.', [group.group_name]),
    confirmText: tr('Delete'),
    cancelText: tr('Cancel'),
    danger: true
  })
  if (!confirmed) return

  try {
    const url = buildApiUrl(`/api/v1/network-groups/${group.id}`)
    await apiRequest(url, { method: 'DELETE' })
    await loadNetworkGroups()
  } catch (error) {
    console.error('Failed to delete network group:', error)
    showToast(tr('Failed to delete network group: {0}', [apiErrorText(error)]), 'error')
  }
}

// Helper functions for icon dropdown
const getIconComponent = (iconName) => {
  const iconMap = {
    'CloudIcon': CloudIcon,
    'ServerIcon': ServerIcon,
    'GlobeAltIcon': GlobeAltIcon,
    'ShieldCheckIcon': ShieldCheckIcon,
    'BuildingOfficeIcon': BuildingOfficeIcon
  }
  return iconMap[iconName] || ServerIcon
}

const getIconLabel = (iconName) => {
  const labelMap = {
    'CloudIcon': tr('Cloud'),
    'ServerIcon': tr('Server'),
    'GlobeAltIcon': tr('Globe'),
    'ShieldCheckIcon': tr('Shield'),
    'BuildingOfficeIcon': tr('Office')
  }
  return labelMap[iconName] || tr('Server')
}

onMounted(async () => {
  await Promise.all([loadNetworkGroups(), loadAllNetworks()])
})
</script>

<style scoped>
/* ===== KPI strip children (.dx-kpis / .dx-kpi shells are global) ===== */
.dx-kpi .top{display:flex;align-items:flex-start;justify-content:space-between}
.dx-kpi .l{font-family:var(--mono);font-size:11px;letter-spacing:.08em;text-transform:uppercase;color:var(--fg-3)}
.dx-kpi .mk{width:34px;height:34px;border-radius:10px;background:rgba(0,205,171,.1);color:var(--teal);display:flex;align-items:center;justify-content:center;flex:none}
.dx-kpi .mk svg{width:18px;height:18px}
.dx-kpi .v{font-size:36px;font-weight:700;letter-spacing:-.03em;line-height:1;margin:16px 0 6px;color:var(--fg)}
.dx-kpi .d{font-size:11.5px;color:var(--fg-4)}

/* ===== entity name cell (verbatim from mockup) ===== */
.ent{display:flex;align-items:center;gap:13px}
.ent .ei{width:34px;height:34px;border-radius:10px;background:rgba(0,205,171,.1);color:var(--teal);display:flex;align-items:center;justify-content:center;flex:none}
.ent .ei svg{width:18px;height:18px}
.ent b{font-size:14px;font-weight:600;color:var(--fg);display:block}

/* ===== color chip + members pill + status badge (verbatim from mockup) ===== */
.colorchip{display:inline-flex;align-items:center;gap:10px;font-family:var(--mono);font-size:12.5px;color:var(--fg-2)}
.colorchip .sw{width:18px;height:18px;border-radius:5px;flex:none;border:1px solid rgba(255,255,255,.15)}
.cnt-pill{font-family:var(--mono);font-size:12px;color:var(--fg-2);background:var(--surface-2);border:1px solid var(--line);border-radius:8px;padding:4px 10px}
:global(body.light) .cnt-pill{background:#f4f8f7}
.badge-on{font-family:var(--mono);font-size:11px;font-weight:600;color:var(--ok-fg);background:rgba(34,197,94,.12);border:1px solid rgba(34,197,94,.3);border-radius:7px;padding:4px 10px}
.mono-cell{font-family:var(--mono);font-size:12.5px;color:var(--fg-2)}

/* ===== row actions (verbatim from mockup) ===== */
.rowacts{display:flex;align-items:center;gap:3px;justify-content:flex-end}
.rowacts button{width:28px;height:28px;border-radius:7px;border:0;background:transparent;color:var(--fg-4);cursor:pointer;display:flex;align-items:center;justify-content:center;transition:.15s}
.rowacts button svg{width:15px;height:15px}
.rowacts button:hover{background:rgba(0,205,171,.1);color:var(--teal)}
.rowacts button.del:hover{background:rgba(238,66,61,.12);color:var(--danger-fg)}

/* ===== sortable column header buttons ===== */
.sorthead{display:inline-flex;align-items:center;gap:6px;font-family:var(--mono);font-size:10.5px;letter-spacing:.06em;text-transform:uppercase;color:var(--fg-4);font-weight:500;background:transparent;border:0;cursor:pointer;padding:0}
.sorthead:hover{color:var(--fg-2)}
.sorticon{width:14px;height:14px;color:var(--fg-4)}
.sorticon.sortable{visibility:hidden}
.sorthead:hover .sorticon.sortable{visibility:visible}

/* ===== panel header tools + pager ===== */
.ph-tools{display:flex;align-items:center;gap:12px}
.pager{display:flex;align-items:center;gap:10px}
.pager .pinfo{font-family:var(--mono);font-size:12px;color:var(--fg-3)}
.pager button{width:32px;height:32px;border-radius:9px;border:1px solid var(--line-2);background:transparent;color:var(--fg-3);cursor:pointer;display:flex;align-items:center;justify-content:center;transition:.2s}
.pager button:hover:not(:disabled){border-color:var(--line-teal);color:var(--teal)}
.pager button:disabled{opacity:.4;cursor:not-allowed}
.pager button svg{width:15px;height:15px}

/* ===== empty state ===== */
.empty{text-align:center;padding:56px 20px}
.empty .ic{width:56px;height:56px;border-radius:16px;background:rgba(0,205,171,.1);color:var(--teal);display:flex;align-items:center;justify-content:center;margin:0 auto 16px}
.empty .ic svg{width:28px;height:28px}
.empty h3{font-size:15px;font-weight:600;color:var(--fg);margin:0 0 6px}
.empty p{font-size:13px;color:var(--fg-3);margin:0 auto}
.empty .btn{margin-left:auto;margin-right:auto}

/* ===== buttons (mockup admin-kit: inline, auto-width — overrides console-kit full-width .btn) ===== */
.btn{width:auto;display:inline-flex;align-items:center;justify-content:center;gap:8px;font-family:var(--sans);font-weight:600;font-size:13.5px;border:0;cursor:pointer;border-radius:11px;padding:10px 17px;transition:.2s;white-space:nowrap}
.btn :deep(svg),.btn svg{width:16px;height:16px;margin:0}
.btn-sm{padding:7px 13px;font-size:12.5px;border-radius:9px}
.btn-primary{background:var(--teal);color:#04231d;box-shadow:0 10px 24px -10px rgba(0,205,171,.6)}
.btn-primary:hover:not(:disabled){background:var(--teal-2);transform:translateY(-1px)}
.btn-primary:disabled{opacity:.5;cursor:not-allowed;box-shadow:none}
.btn-ghost{background:transparent;color:var(--fg);border:1px solid var(--line-2)}
.btn-ghost:hover{border-color:var(--line-teal);background:rgba(0,205,171,.06)}

/* ===== manage-networks two-column lists ===== */
.netcol-title{font-size:13px;font-weight:600;color:var(--fg-2);margin:0 0 12px}
.netcol{border:1px solid var(--line);border-radius:12px;max-height:24rem;overflow-y:auto;background:var(--surface-2)}
:global(body.light) .netcol{background:#fff}
.netcol-empty{padding:16px;text-align:center;font-size:13px;color:var(--fg-3)}
.netrow{padding:12px 14px;border-bottom:1px solid var(--line);display:flex;align-items:center;justify-content:space-between}
.netrow:last-child{border-bottom:0}
.netrow:hover{background:rgba(127,140,150,.06)}
.disc-pill{display:inline-flex;align-items:center;padding:1px 6px;border-radius:5px;font-size:10px;font-weight:600;color:#7fd0ff;background:rgba(59,130,246,.12);border:1px solid rgba(59,130,246,.28);font-family:var(--mono)}
.netbtn{width:30px;height:30px;border-radius:8px;border:0;background:transparent;cursor:pointer;display:flex;align-items:center;justify-content:center;transition:.15s}
.netbtn.add{color:var(--ok-fg)}
.netbtn.add:hover{background:rgba(34,197,94,.12)}
.netbtn.remove{color:var(--danger-fg)}
.netbtn.remove:hover{background:rgba(238,66,61,.12)}
</style>

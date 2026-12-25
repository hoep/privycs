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
              Create Assignment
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
        <!-- Total Assignments -->
        <div class="dx-kpi">
          <div class="top"><span class="l">Total Assignments</span><span class="mk"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8"><path d="M7 7h11l-3-3M17 17H6l3 3"/></svg></span></div>
          <div class="v">{{ assignments.length }}</div>
          <div class="d">All route assignments</div>
        </div>

        <!-- Active -->
        <div class="dx-kpi">
          <div class="top"><span class="l">Active</span><span class="mk"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8"><circle cx="12" cy="12" r="9"/><path d="M8 12l3 3 5-6"/></svg></span></div>
          <div class="v">{{ activeAssignmentCount }}</div>
          <div class="d">Enabled assignments</div>
        </div>

        <!-- Pending -->
        <div class="dx-kpi" style="--acc:linear-gradient(90deg,var(--fg-3),transparent)">
          <div class="top"><span class="l">Disabled</span><span class="mk" style="background:rgba(120,130,140,.14);color:var(--fg-3)"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8"><circle cx="12" cy="12" r="9" /><path d="M12 7v5l3 2" /></svg></span></div>
          <div class="v">{{ pendingAssignmentCount }}</div>
          <div class="d">Their routes are not on the sites</div>
        </div>
      </div>

      <!-- Filters -->
      <div class="panel" style="margin:0 0 18px">
        <div class="pb" style="display:flex;gap:16px;align-items:flex-end;flex-wrap:wrap">
          <!-- Filter by Template -->
          <div style="flex:1;min-width:200px">
            <label style="display:block;font-size:13px;font-weight:600;color:var(--fg);margin-bottom:8px">Filter by Template</label>
            <Listbox v-model="filters.templateId">
              <div class="relative w-full">
                <ListboxButton class="dx-sel" style="width:100%;justify-content:space-between">
                  <span :class="filters.templateId ? '' : 'fg-muted'">
                    {{ getTemplateFilterLabel }}
                  </span>
                  <ChevronDownIcon class="h-5 w-5" style="color:var(--fg-4)" />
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
                    <ListboxOption :value="null" v-slot="{ active, selected }">
                      <button type="button" :class="[{ active }, selected ? 'font-semibold' : '']">
                        <span class="flex-1 min-w-0 block truncate">All Templates</span>
                        <CheckIcon v-if="selected" class="ml-auto h-5 w-5" />
                      </button>
                    </ListboxOption>
                    <ListboxOption v-for="template in sortedTemplates" :key="template.id" :value="template.id" v-slot="{ active, selected }">
                      <button type="button" :class="[{ active }, selected ? 'font-semibold' : '']">
                        <span class="flex-1 min-w-0 block truncate">{{ template.template_name }}</span>
                        <CheckIcon v-if="selected" class="ml-auto h-5 w-5" />
                      </button>
                    </ListboxOption>
                  </ListboxOptions>
                </transition>
              </div>
            </Listbox>
          </div>

          <!-- Filter by Group -->
          <div style="flex:1;min-width:200px">
            <label style="display:block;font-size:13px;font-weight:600;color:var(--fg);margin-bottom:8px">Filter by Group</label>
            <Listbox v-model="filters.groupId">
              <div class="relative w-full">
                <ListboxButton class="dx-sel" style="width:100%;justify-content:space-between">
                  <span :class="filters.groupId ? '' : 'fg-muted'">
                    {{ getGroupFilterLabel }}
                  </span>
                  <ChevronDownIcon class="h-5 w-5" style="color:var(--fg-4)" />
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
                    <ListboxOption :value="null" v-slot="{ active, selected }">
                      <button type="button" :class="[{ active }, selected ? 'font-semibold' : '']">
                        <span class="flex-1 min-w-0 block truncate">All Groups</span>
                        <CheckIcon v-if="selected" class="ml-auto h-5 w-5" />
                      </button>
                    </ListboxOption>
                    <ListboxOption v-for="group in sortedGroups" :key="group.id" :value="group.id" v-slot="{ active, selected }">
                      <button type="button" :class="[{ active }, selected ? 'font-semibold' : '']">
                        <span class="flex-1 min-w-0 block truncate">{{ group.group_name }}</span>
                        <CheckIcon v-if="selected" class="ml-auto h-5 w-5" />
                      </button>
                    </ListboxOption>
                  </ListboxOptions>
                </transition>
              </div>
            </Listbox>
          </div>

          <!-- Apply Filters -->
          <button @click="applyFilters" class="btn btn-primary" style="height:42px">
            Apply Filters
          </button>
        </div>
      </div>

      <!-- Assignments Panel -->
      <div class="panel" style="margin:0">
        <div class="ph">
          <div>
            <h3>Assignments</h3>
            <div style="font-size:12px;color:var(--fg-3);margin-top:3px">{{ visibleAssignments.length }} assignment(s)</div>
          </div>
          <button :disabled="loading" class="btn btn-ghost btn-sm" @click="loadAssignments()">
            <ArrowPathIcon :class="loading ? 'animate-spin' : ''" />
            Refresh
          </button>
        </div>

        <!-- Loading -->
        <div v-if="loading" class="px-4 py-12 text-center">
          <div class="inline-block h-8 w-8 animate-spin rounded-full border-4 border-solid border-r-transparent" style="border-color:var(--teal);border-right-color:transparent"></div>
          <p class="mt-2 text-sm" style="color:var(--fg-3)">Loading assignments...</p>
        </div>

        <!-- Empty State -->
        <div v-else-if="visibleAssignments.length === 0 && assignments.length > 0" class="px-4 py-12 text-center">
          <p class="text-sm" style="color:var(--fg-3)">No assignment matches the filters</p>
        </div>
        <div v-else-if="assignments.length === 0" class="px-4 py-12 text-center">
          <ArrowsRightLeftIcon class="mx-auto h-12 w-12" style="color:var(--fg-4)" />
          <h3 class="mt-2 text-sm font-semibold text-text">No route assignments</h3>
          <p class="mt-1 text-sm" style="color:var(--fg-3)">Assign route templates to agents or groups.</p>
          <div class="mt-6">
            <button @click="openCreateModal" class="btn btn-sm btn-primary">
              <PlusIcon aria-hidden="true" />
              Create First Assignment
            </button>
          </div>
        </div>

        <!-- Assignments Table -->
        <div v-else class="overflow-x-auto">
          <table class="tbl">
            <thead>
              <tr>
                <th>Route Template</th>
                <th>Target Type</th>
                <th>Target</th>
                <th>Status</th>
                <th>Created</th>
                <th style="text-align:right">Actions</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="assignment in visibleAssignments" :key="assignment.id">
                <td>
                  <div class="ent">
                    <b>{{ assignment.template_name }}</b>
                  </div>
                </td>
                <td>
                  <span :class="['typ', assignment.target_type === 'agent' ? 'dc' : 'vpn']">
                    {{ assignment.target_type === 'agent' ? 'Server/Agent' : 'Group' }}
                  </span>
                </td>
                <td>
                  <span class="mono-cell fg">{{ assignment.target_name }}</span>
                </td>
                <td>
                  <span v-if="assignment.enabled" class="badge-on">Enabled</span>
                  <span v-else class="badge-off">Disabled</span>
                  <div v-if="assignment.enabled" class="rstates">
                    <div v-for="line in routeLines(assignment.id)" :key="line.text" :class="line.tone">{{ line.text }}</div>
                  </div>
                </td>
                <td>
                  <span class="mono-cell">{{ formatDate(assignment.created_at) }}</span>
                </td>
                <td>
                  <div class="rowacts">
                    <button title="Edit" @click="openEditModal(assignment)">
                      <PencilIcon />
                    </button>
                    <button
                      :title="assignment.enabled ? 'Disable assignment' : 'Enable assignment'"
                      @click="toggleAssignment(assignment.id, !assignment.enabled)"
                    >
                      <PauseCircleIcon v-if="assignment.enabled" />
                      <PlayCircleIcon v-else />
                    </button>
                    <button title="Delete" class="del" @click="confirmDelete(assignment)">
                      <TrashIcon />
                    </button>
                  </div>
                </td>
              </tr>
            </tbody>
          </table>
          <div class="tbl-tools" style="border-top:1px solid var(--line);border-bottom:0">
            <span class="mono" style="font-size:11px;color:var(--fg-4)">{{ visibleAssignments.length }} item(s)</span>
          </div>
        </div>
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
                <!-- ================= HEADER ================= -->
                <div class="dlg-head">
                  <span class="gi">
                    <ArrowsRightLeftIcon aria-hidden="true" />
                  </span>
                  <div>
                    <span class="k"><span class="br">[</span> ROUTE ASSIGNMENT <span class="br">]</span></span>
                    <DialogTitle as="h3">{{ isEditMode ? 'Edit Route Assignment' : 'Create Route Assignment' }}</DialogTitle>
                    <p class="sub">Assign a route template to an agent or group</p>
                  </div>
                  <button type="button" class="x" aria-label="Close" @click="closeModal">
                    <XMarkIcon aria-hidden="true" />
                  </button>
                </div>

                <form @submit.prevent="handleSubmit">
                  <div class="dlg-body">
                    <!-- Route Template -->
                    <div>
                      <label class="flabel">Route Template <span class="req">*</span></label>
                      <Listbox v-model="formData.route_template_id">
                        <div class="relative">
                          <ListboxButton class="sel selbtn">
                            <span class="truncate">{{ getTemplateLabel }}</span>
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
                              <ListboxOption v-for="template in sortedTemplates" :key="template.id" :value="template.id" v-slot="{ active, selected }" as="template">
                                <li :class="['selopt', active ? 'selopt-active' : '', selected ? 'selopt-sel' : '']">
                                  <span class="truncate">{{ template.template_name }}</span>
                                  <CheckIcon v-if="selected" class="selopt-check" aria-hidden="true" />
                                </li>
                              </ListboxOption>
                            </ListboxOptions>
                          </transition>
                        </div>
                      </Listbox>
                    </div>

                    <!-- Assignment Type -->
                    <div style="margin-top:18px">
                      <label class="flabel">Assignment Type <span class="req">*</span></label>
                      <Listbox v-model="formData.target_type">
                        <div class="relative">
                          <ListboxButton class="sel selbtn">
                            <span class="truncate">{{ formData.target_type === 'agent' ? 'Single Server/Agent' : formData.target_type === 'agent_group' ? 'Agent Group' : 'Select type...' }}</span>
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
                              <ListboxOption value="agent" v-slot="{ active, selected }" as="template">
                                <li :class="['selopt', active ? 'selopt-active' : '', selected ? 'selopt-sel' : '']">
                                  <span class="truncate">Single Server/Agent</span>
                                  <CheckIcon v-if="selected" class="selopt-check" aria-hidden="true" />
                                </li>
                              </ListboxOption>
                              <ListboxOption value="agent_group" v-slot="{ active, selected }" as="template">
                                <li :class="['selopt', active ? 'selopt-active' : '', selected ? 'selopt-sel' : '']">
                                  <span class="truncate">Agent Group</span>
                                  <CheckIcon v-if="selected" class="selopt-check" aria-hidden="true" />
                                </li>
                              </ListboxOption>
                            </ListboxOptions>
                          </transition>
                        </div>
                      </Listbox>
                    </div>

                    <!-- Agent Group Selection -->
                    <div v-if="formData.target_type === 'agent_group'" style="margin-top:18px">
                      <label class="flabel">Agent Group <span class="req">*</span></label>
                      <Listbox v-model="formData.target_agent_group_id">
                        <div class="relative">
                          <ListboxButton class="sel selbtn">
                            <span class="truncate">{{ getGroupLabelForm }}</span>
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
                              <ListboxOption v-for="group in sortedGroups" :key="group.id" :value="group.id" v-slot="{ active, selected }" as="template">
                                <li :class="['selopt', active ? 'selopt-active' : '', selected ? 'selopt-sel' : '']">
                                  <span class="truncate">{{ group.group_name }}</span>
                                  <CheckIcon v-if="selected" class="selopt-check" aria-hidden="true" />
                                </li>
                              </ListboxOption>
                            </ListboxOptions>
                          </transition>
                        </div>
                      </Listbox>
                    </div>

                    <!-- Server/Agent Selection -->
                    <div v-else-if="formData.target_type === 'agent'" style="margin-top:18px">
                      <label class="flabel">Server/Agent <span class="req">*</span></label>
                      <Listbox v-model="formData.target_agent_id">
                        <div class="relative">
                          <ListboxButton class="sel selbtn">
                            <span class="truncate">{{ getAgentLabel }}</span>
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
                              <ListboxOption v-for="agent in sortedAvailableAgents" :key="agent.id" :value="agent.id" v-slot="{ active, selected }" as="template">
                                <li :class="['selopt', active ? 'selopt-active' : '', selected ? 'selopt-sel' : '']">
                                  <span class="truncate">{{ agent.name }}</span>
                                  <CheckIcon v-if="selected" class="selopt-check" aria-hidden="true" />
                                </li>
                              </ListboxOption>
                            </ListboxOptions>
                          </transition>
                        </div>
                      </Listbox>
                    </div>

                    <!-- Priority -->
                    <div style="margin-top:18px">
                      <label class="flabel">Priority <span class="opt">(metric)</span></label>
                      <NumberInput
                        v-model="formData.priority"
                        :min="0"
                        :max="65535"
                        placeholder="As in the template"
                      />
                      <p class="fhint">Lower values have higher priority. Leave empty to use the metric of the template.</p>
                    </div>

                    <!-- Enabled Toggle -->
                    <div style="margin-top:18px">
                      <AppSwitch v-model="formData.is_enabled" label="Assignment is enabled" />
                    </div>
                  </div>

                  <!-- ================= FOOTER ================= -->
                  <div class="dlg-foot dlg-foot--end">
                    <div class="foot-btns">
                      <button type="button" class="btn btn-ghost" @click="closeModal">Cancel</button>
                      <button
                        type="submit"
                        :disabled="isSaving || !isFormValid"
                        class="btn btn-primary"
                        :class="(isSaving || !isFormValid) ? 'btn-disabled' : ''"
                      >
                        <ArrowPathIcon v-if="isSaving" class="animate-spin" aria-hidden="true" />
                        {{ isSaving ? (isEditMode ? 'Updating...' : 'Creating...') : (isEditMode ? 'Update Assignment' : 'Create Assignment') }}
                      </button>
                    </div>
                  </div>
                </form>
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
import { ref, computed, onMounted, onUnmounted } from 'vue'
import {
  listRouteAssignments,
  createRouteAssignment,
  updateRouteAssignment,
  setRouteAssignmentEnabled,
  deleteRouteAssignment,
  listRouteTemplates,
  listAgentGroups,
  type RouteAssignment,
  type AssignedRouteStatus,
  type RouteTemplate,
  type AgentGroup
} from '@/services/routingApi'
import { apiRequest } from '@/config/api'
import { apiErrorText } from '@/utils/apiErrorText'
import { useDialog } from '@/composables/useDialog'
import { useToast } from '@/composables/useToast'
import AppSwitch from '@/components/ui/AppSwitch.vue'
import {
  Dialog,
  DialogPanel,
  DialogTitle,
  TransitionRoot,
  TransitionChild,
  Listbox,
  ListboxButton,
  ListboxOptions,
  ListboxOption
} from '@headlessui/vue'
import { PlusIcon, ArrowPathIcon, TrashIcon, PencilIcon, GlobeAltIcon, MapIcon, ServerIcon, ArrowsRightLeftIcon, ChevronDownIcon, CheckIcon, PauseCircleIcon, PlayCircleIcon, Square3Stack3DIcon, CircleStackIcon, CheckCircleIcon, ClockIcon, XMarkIcon } from '@heroicons/vue/24/outline'
import NumberInput from '@/components/ui/NumberInput.vue'

const { showConfirm } = useDialog()
const { showToast } = useToast()

interface RouteAssignmentExtended extends RouteAssignment {
  template_name?: string
  target_name?: string
}

interface Agent {
  id: string
  name: string
}

const assignments = ref<RouteAssignmentExtended[]>([])
const routeStates = ref<AssignedRouteStatus[]>([])
const templates = ref<RouteTemplate[]>([])
const groups = ref<AgentGroup[]>([])
const availableAgents = ref<Agent[]>([])
const loading = ref(false)
const isSaving = ref(false)
const isModalOpen = ref(false)
const isEditMode = ref(false)
const editingAssignmentId = ref<string | null>(null)

const filters = ref({
  templateId: null as string | null,
  groupId: null as string | null
})
const appliedFilters = ref({ ...filters.value })

const visibleAssignments = computed(() => assignments.value.filter(a =>
  (!appliedFilters.value.templateId || a.route_template_id === appliedFilters.value.templateId) &&
  (!appliedFilters.value.groupId || a.agent_group_id === appliedFilters.value.groupId)
))

// One summary line, and one line for each route that is not in place.
function routeLines(assignmentId: string): { text: string; tone: string }[] {
  const mine = routeStates.value.filter(r => r.assignment_id === assignmentId)
  if (mine.length === 0) return [{ text: tr('no routes: the group has no site, or the template no active network'), tone: 'warn' }]
  const inPlace = mine.filter(r => r.state === 'active' || r.state === 'present').length
  const lines = [{ text: tr('{0} of {1} route(s) in place', [inPlace, mine.length]), tone: inPlace === mine.length ? 'ok' : 'mut' }]
  const rest = mine.filter(r => r.state !== 'active' && r.state !== 'present')
  for (const r of rest.slice(0, 6)) {
    const what = r.detail || (r.state === 'pending' ? tr('waiting for the site') : r.state)
    lines.push({ text: `${r.agent_id}, ${r.destination_cidr}: ${what}`, tone: r.state === 'failed' ? 'bad' : 'mut' })
  }
  if (rest.length > 6) lines.push({ text: tr('and {0} more', [rest.length - 6]), tone: 'mut' })
  return lines
}

const formData = ref({
  route_template_id: '',
  target_type: '' as 'agent' | 'agent_group' | '',
  target_agent_id: '',
  target_agent_group_id: '',
  priority: null as number | null,
  is_enabled: true
})

// Stat card computeds
const activeAssignmentCount = computed(() => assignments.value.filter(a => a.enabled).length)
const pendingAssignmentCount = computed(() => assignments.value.filter(a => !a.enabled).length)

// Alphabetically sorted entity collections for dropdowns (A->Z, case-insensitive)
const sortedTemplates = computed(() =>
  [...(templates.value ?? [])].sort((a, b) =>
    String(a.template_name ?? '').localeCompare(String(b.template_name ?? ''), undefined, { sensitivity: 'base', numeric: true })
  )
)
const sortedGroups = computed(() =>
  [...(groups.value ?? [])].sort((a, b) =>
    String(a.group_name ?? '').localeCompare(String(b.group_name ?? ''), undefined, { sensitivity: 'base', numeric: true })
  )
)
// Preserve the leading "Gateway (Local Server)" sentinel first; sort the rest by name
const sortedAvailableAgents = computed(() => {
  const list = availableAgents.value ?? []
  const gateway = list.filter(a => a.id === 'gateway')
  const rest = list.filter(a => a.id !== 'gateway')
    .sort((a, b) => String(a.name ?? '').localeCompare(String(b.name ?? ''), undefined, { sensitivity: 'base', numeric: true }))
  return [...gateway, ...rest]
})

const getTemplateFilterLabel = computed(() => {
  if (!filters.value.templateId) return tr('All Templates')
  const template = templates.value.find(t => t.id === filters.value.templateId)
  return template?.template_name || tr('All Templates')
})

const getGroupFilterLabel = computed(() => {
  if (!filters.value.groupId) return tr('All Groups')
  const group = groups.value.find(g => g.id === filters.value.groupId)
  return group?.group_name || tr('All Groups')
})

const getTemplateLabel = computed(() => {
  if (!formData.value.route_template_id) return tr('Select template...')
  const template = templates.value.find(t => t.id === formData.value.route_template_id)
  return template?.template_name || tr('Select template...')
})

const getAgentLabel = computed(() => {
  if (!formData.value.target_agent_id) return tr('Select agent...')
  const agent = availableAgents.value.find(a => a.id === formData.value.target_agent_id)
  return agent?.name || tr('Select agent...')
})

const getGroupLabelForm = computed(() => {
  if (!formData.value.target_agent_group_id) return tr('Select group...')
  const group = groups.value.find(g => g.id === formData.value.target_agent_group_id)
  return group?.group_name || tr('Select group...')
})

const isFormValid = computed(() => {
  if (!formData.value.route_template_id || !formData.value.target_type) return false
  if (formData.value.target_type === 'agent' && !formData.value.target_agent_id) return false
  if (formData.value.target_type === 'agent_group' && !formData.value.target_agent_group_id) return false
  return true
})

async function loadAssignments(quiet = false) {
  if (!quiet) loading.value = true
  try {
    const { assignments: rawAssignments, routes } = await listRouteAssignments()
    routeStates.value = routes

    // Enrich assignments with template names and target names
    assignments.value = rawAssignments.map((assignment: RouteAssignment) => {
      const template = templates.value.find(t => t.id === assignment.route_template_id)
      let targetName = tr('Unknown')

      if (assignment.target_type === 'agent') {
        const agent = availableAgents.value.find(a => a.id === assignment.agent_id)
        targetName = agent?.name || assignment.agent_id || tr('Unknown Agent')
      } else if (assignment.target_type === 'agent_group') {
        const group = groups.value.find(g => g.id === assignment.agent_group_id)
        targetName = group?.group_name || tr('Unknown Group')
      }

      return {
        ...assignment,
        template_name: template?.template_name || tr('Unknown Template'),
        target_name: targetName
      } as RouteAssignmentExtended
    })
  } catch (error) {
    console.error('Failed to load assignments:', error)
    if (!quiet) showToast(tr('Failed to load assignments: {0}', [apiErrorText(error)]), 'error')
  } finally {
    loading.value = false
  }
}

// The sites answer after the change was saved, so look again shortly after.
let recheckTimer: ReturnType<typeof setTimeout> | undefined
async function reloadAfterChange() {
  await loadAssignments()
  clearTimeout(recheckTimer)
  recheckTimer = setTimeout(() => loadAssignments(true), 2500)
}
onUnmounted(() => clearTimeout(recheckTimer))

async function loadTemplates() {
  try {
    templates.value = await listRouteTemplates()
  } catch (error) {
    console.error('Failed to load templates:', error)
  }
}

async function loadGroups() {
  try {
    groups.value = await listAgentGroups()
  } catch (error) {
    console.error('Failed to load groups:', error)
  }
}

async function loadAvailableAgents() {
  try {
    // Add Gateway/Server as first option for local routing
    availableAgents.value = [
      { id: 'gateway', name: tr('Gateway (Local Server)') }
    ]

    // All sites, also those that are offline: they get the routes when they connect
    const agentsData = await apiRequest('/api/servers')
    const agents = agentsData.map((agent: any) => ({
      id: agent.id,
      name: agent.id
    }))

    availableAgents.value = [...availableAgents.value, ...agents]
  } catch (error) {
    console.error('Failed to load agents:', error)
    // Keep Gateway option even if agent loading fails
    availableAgents.value = [
      { id: 'gateway', name: tr('Gateway (Local Server)') }
    ]
  }
}

function applyFilters() {
  appliedFilters.value = { ...filters.value }
}

function openCreateModal() {
  isEditMode.value = false
  editingAssignmentId.value = null
  formData.value = {
    route_template_id: '',
    target_type: '',
    target_agent_id: '',
    target_agent_group_id: '',
    priority: null,
    is_enabled: true
  }
  isModalOpen.value = true
}

function openEditModal(assignment: RouteAssignmentExtended) {
  isEditMode.value = true
  editingAssignmentId.value = assignment.id
  formData.value = {
    route_template_id: assignment.route_template_id,
    target_type: assignment.target_type as 'agent' | 'agent_group',
    target_agent_id: assignment.agent_id || '',
    target_agent_group_id: assignment.agent_group_id || '',
    priority: assignment.override_metric ?? null,
    is_enabled: assignment.enabled
  }
  isModalOpen.value = true
}

function closeModal() {
  isModalOpen.value = false
  isEditMode.value = false
  editingAssignmentId.value = null
}

async function handleSubmit() {
  if (!isFormValid.value) return

  isSaving.value = true
  try {
    const payload: Partial<RouteAssignment> = {
      route_template_id: formData.value.route_template_id,
      target_type: formData.value.target_type as 'agent' | 'agent_group',
      agent_id: formData.value.target_type === 'agent' ? formData.value.target_agent_id : null,
      agent_group_id: formData.value.target_type === 'agent_group' ? formData.value.target_agent_group_id : null,
      override_metric: typeof formData.value.priority === 'number' ? formData.value.priority : null,
      enabled: formData.value.is_enabled
    }

    if (isEditMode.value && editingAssignmentId.value) {
      await updateRouteAssignment(editingAssignmentId.value, payload)
    } else {
      await createRouteAssignment(payload)
    }

    closeModal()
    await reloadAfterChange()
  } catch (error) {
    console.error('Failed to save assignment:', error)
    showToast(tr('Failed to save assignment: {0}', [apiErrorText(error)]), 'error')
  } finally {
    isSaving.value = false
  }
}

async function toggleAssignment(id: string, is_enabled: boolean) {
  try {
    await setRouteAssignmentEnabled(id, is_enabled)
    await reloadAfterChange()
  } catch (error) {
    console.error('Failed to toggle assignment:', error)
    showToast(is_enabled ? tr('Failed to enable assignment: {0}', [apiErrorText(error)]) : tr('Failed to disable assignment: {0}', [apiErrorText(error)]), 'error')
  }
}

async function confirmDelete(assignment: RouteAssignmentExtended) {
  const confirmed = await showConfirm({
    title: tr('Delete Assignment'),
    message: tr(`Delete this assignment? Its routes are removed from the sites. This cannot be undone.`),
    confirmText: tr('Delete'),
    cancelText: tr('Cancel'),
    danger: true
  })
  if (!confirmed) return

  try {
    await deleteRouteAssignment(assignment.id)
    await reloadAfterChange()
  } catch (error) {
    console.error('Failed to delete assignment:', error)
    showToast(tr('Failed to delete assignment: {0}', [apiErrorText(error)]), 'error')
  }
}

function formatDate(date: string): string {
  return showDate(date)
}

onMounted(async () => {
  // Load templates, groups, and agents first (needed for enrichment)
  await Promise.all([
    loadTemplates(),
    loadGroups(),
    loadAvailableAgents()
  ])
  // Then load assignments with enriched data
  await loadAssignments()
})
</script>

<style scoped>
/* ===== Tabs nav (console-kit .tabs/.tab is global; ensure router-link tabs render inline with icon) ===== */
.tabs{margin-top:24px}
.tab{text-decoration:none}
.tab svg{width:15px;height:15px;vertical-align:-3px}

/* ===== KPI strip children (verbatim from mockup; .dx-kpis/.dx-kpi shell is global) ===== */
.dx-kpis{margin-bottom:22px}
.dx-kpi::after{content:"";position:absolute;left:0;right:0;bottom:0;height:3px;background:var(--acc,linear-gradient(90deg,var(--teal),transparent))}
.dx-kpi .top{display:flex;align-items:flex-start;justify-content:space-between}
.dx-kpi .l{font-family:var(--mono);font-size:11px;letter-spacing:.08em;text-transform:uppercase;color:var(--fg-3)}
.dx-kpi .mk{width:34px;height:34px;border-radius:10px;background:rgba(0,205,171,.1);color:var(--teal);display:flex;align-items:center;justify-content:center;flex:none}
.dx-kpi .mk svg{width:18px;height:18px}
.dx-kpi .v{font-size:36px;font-weight:700;letter-spacing:-.03em;line-height:1;margin:16px 0 6px;color:var(--fg)}
.dx-kpi .d{font-size:11.5px;color:var(--fg-4)}

/* ===== filter panel body + dx-sel select control (verbatim from mockup) ===== */
.pb{padding:18px}
.dx-sel{display:inline-flex;align-items:center;gap:9px;font-size:14px;color:var(--fg-2);background:var(--surface-2);border:1px solid var(--line-2);border-radius:11px;padding:11px 15px;cursor:pointer;transition:.2s;white-space:nowrap}
:global(body.light) .dx-sel{background:#fff}
.dx-sel:hover{border-color:var(--line-teal)}
.dx-sel svg{width:14px;height:14px;color:var(--fg-4)}
.fg-muted{color:var(--fg-4)}

/* ===== entity name cell (verbatim from mockup) ===== */
.ent{display:flex;align-items:center;gap:13px}
.ent b{font-size:13.5px;font-weight:600;color:var(--fg);display:block}
.ent small{font-size:11.5px;color:var(--fg-4)}

/* ===== type pill (verbatim from mockup) ===== */
.typ{font-family:var(--mono);font-size:11px;font-weight:600;padding:5px 10px;border-radius:8px;border:1px solid;display:inline-block;white-space:nowrap}
.typ.vpn{color:var(--teal);background:rgba(0,205,171,.1);border-color:var(--line-teal)}
.typ.dc{color:#c89bf5;background:rgba(168,85,247,.12);border-color:rgba(168,85,247,.3)}

/* ===== status badges (verbatim from mockup) ===== */
.badge-on{font-family:var(--mono);font-size:11px;font-weight:600;color:var(--ok-fg);background:rgba(34,197,94,.12);border:1px solid rgba(34,197,94,.3);border-radius:7px;padding:4px 10px}
.badge-off{font-family:var(--mono);font-size:11px;font-weight:600;color:var(--fg-3);background:rgba(120,130,140,.12);border:1px solid var(--line);border-radius:7px;padding:4px 10px}

.rstates{margin-top:6px;font-size:11.5px;line-height:1.5;max-width:420px;color:var(--fg-3)}
.rstates .ok{color:var(--ok-fg)}
.rstates .warn{color:var(--warn-fg)}
.rstates .bad{color:var(--danger-fg)}

/* ===== cell utilities (verbatim from mockup) ===== */
.mono-cell{font-family:var(--mono);font-size:12.5px;color:var(--fg-2)}
.mono-cell.fg{color:var(--fg)}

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

/* ===== Headless-UI dropdown panels — console look (filter bar only; the
   Create/Edit modal's Listboxes use the shared .dlg .sel/.seldrop classes
   from dlg-kit.css) ===== */
.dx-menu{min-width:220px;background:var(--card);border:1px solid var(--line-2);border-radius:12px;box-shadow:0 22px 50px -18px rgba(0,0,0,.6);overflow:hidden;padding:7px}
:global(body.light) .dx-menu{background:#fff}
.dx-menu :deep(button),.dx-menu :deep(a){display:flex;align-items:center;gap:11px;width:100%;font-size:13.5px;color:var(--fg-2);padding:11px 13px;border-radius:9px;background:transparent;border:0;cursor:pointer;text-align:left;transition:.15s;text-decoration:none}
.dx-menu :deep(button:hover),.dx-menu :deep(a:hover),.dx-menu :deep(.active){background:rgba(0,205,171,.1);color:var(--teal)}
.dx-menu :deep(svg){width:16px;height:16px;flex:none}
</style>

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
    <div class="py-8">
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
          <div class="top"><span class="l">Pending</span><span class="mk" style="background:rgba(120,130,140,.14);color:var(--fg-3)"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8"><circle cx="12" cy="12" r="9"/><path d="M12 7v5l3 2"/></svg></span></div>
          <div class="v">{{ pendingAssignmentCount }}</div>
          <div class="d">Disabled assignments</div>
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
            <div style="font-size:12px;color:var(--fg-3);margin-top:3px">{{ assignments.length }} assignment(s)</div>
          </div>
          <button @click="loadAssignments" :disabled="loading" class="btn btn-ghost btn-sm">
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
              <tr v-for="assignment in assignments" :key="assignment.id">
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
            <span class="mono" style="font-size:11px;color:var(--fg-4)">{{ assignments.length }} item(s)</span>
          </div>
        </div>
      </div>
    </div>

    <!-- Create/Edit Modal -->
    <TransitionRoot appear :show="isModalOpen" as="template">
      <Dialog as="div" @close="closeModal" class="relative z-50">
        <TransitionChild
          as="template"
          enter="duration-300 ease-out"
          enter-from="opacity-0"
          enter-to="opacity-100"
          leave="duration-200 ease-in"
          leave-from="opacity-100"
          leave-to="opacity-0"
        >
          <div class="fixed inset-0 bg-overlay" />
        </TransitionChild>

        <div class="fixed inset-0 overflow-y-auto">
          <div class="flex min-h-full items-center justify-center p-4 text-center">
            <TransitionChild
              as="template"
              enter="duration-300 ease-out"
              enter-from="opacity-0 scale-95"
              enter-to="opacity-100 scale-100"
              leave="duration-200 ease-in"
              leave-from="opacity-100 scale-100"
              leave-to="opacity-0 scale-95"
            >
              <!-- overflow-visible so the in-modal Listbox dropdowns are not
                   clipped by the panel. -->
              <DialogPanel class="w-full max-w-2xl transform text-left align-middle transition-all rounded-2xl bg-surface border border-border shadow-2xl" style="overflow:visible">
                <div class="px-6 py-4 border-b border-border">
                  <div class="flex items-start justify-between">
                    <div>
                      <div style="font-family:var(--mono);font-size:10px;letter-spacing:.16em;text-transform:uppercase;color:var(--teal);margin-bottom:6px">[ ROUTE ASSIGNMENT ]</div>
                      <DialogTitle as="h3" class="text-lg font-semibold text-text">{{ isEditMode ? 'Edit Route Assignment' : 'Create Route Assignment' }}</DialogTitle>
                      <p class="mt-1 text-sm" style="color:var(--fg-3)">Assign a route template to an agent or group</p>
                    </div>
                    <button type="button" class="rounded-[8px] focus:outline-none focus:ring-2 focus:ring-[var(--teal)]" style="color:var(--fg-3)" @mouseover="$event.currentTarget.style.color='var(--fg)'" @mouseout="$event.currentTarget.style.color='var(--fg-3)'" @click="closeModal">
                      <XMarkIcon class="h-6 w-6" />
                    </button>
                  </div>
                </div>

                <form @submit.prevent="handleSubmit" class="px-6 py-6">
                  <!-- Route Template -->
                  <div class="lf">
                    <label>Route Template <span style="color:var(--danger-fg)">*</span></label>
                    <Listbox v-model="formData.route_template_id">
                      <div class="relative w-full">
                        <ListboxButton class="linp relative cursor-pointer text-left flex items-center justify-between" style="padding-right:36px">
                          <span :class="formData.route_template_id ? '' : 'fg-muted'">
                            {{ getTemplateLabel }}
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

                  <!-- Assignment Type -->
                  <div class="lf">
                    <label>Assignment Type <span style="color:var(--danger-fg)">*</span></label>
                    <Listbox v-model="formData.target_type">
                      <div class="relative w-full">
                        <ListboxButton class="linp relative cursor-pointer text-left flex items-center justify-between" style="padding-right:36px">
                          <span :class="formData.target_type ? '' : 'fg-muted'">
                            {{ formData.target_type === 'agent' ? 'Single Server/Agent' : formData.target_type === 'agent_group' ? 'Agent Group' : 'Select type...' }}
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
                          <ListboxOptions class="absolute left-0 right-0 z-[9999] mt-2 origin-top-left dx-menu overflow-auto focus:outline-none">
                            <ListboxOption value="agent" v-slot="{ active, selected }">
                              <button type="button" :class="[{ active }, selected ? 'font-semibold' : '']">
                                <span class="flex-1 min-w-0 block truncate">Single Server/Agent</span>
                                <CheckIcon v-if="selected" class="ml-auto h-5 w-5" />
                              </button>
                            </ListboxOption>
                            <ListboxOption value="agent_group" v-slot="{ active, selected }">
                              <button type="button" :class="[{ active }, selected ? 'font-semibold' : '']">
                                <span class="flex-1 min-w-0 block truncate">Agent Group</span>
                                <CheckIcon v-if="selected" class="ml-auto h-5 w-5" />
                              </button>
                            </ListboxOption>
                          </ListboxOptions>
                        </transition>
                      </div>
                    </Listbox>
                  </div>

                  <!-- Agent Group Selection -->
                  <div v-if="formData.target_type === 'agent_group'" class="lf">
                    <label>Agent Group <span style="color:var(--danger-fg)">*</span></label>
                    <Listbox v-model="formData.target_agent_group_id">
                      <div class="relative w-full">
                        <ListboxButton class="linp relative cursor-pointer text-left flex items-center justify-between" style="padding-right:36px">
                          <span :class="formData.target_agent_group_id ? '' : 'fg-muted'">
                            {{ getGroupLabelForm }}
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

                  <!-- Server/Agent Selection -->
                  <div v-else-if="formData.target_type === 'agent'" class="lf">
                    <label>Server/Agent <span style="color:var(--danger-fg)">*</span></label>
                    <Listbox v-model="formData.target_agent_id">
                      <div class="relative w-full">
                        <ListboxButton class="linp relative cursor-pointer text-left flex items-center justify-between" style="padding-right:36px">
                          <span :class="formData.target_agent_id ? '' : 'fg-muted'">
                            {{ getAgentLabel }}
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
                            <ListboxOption v-for="agent in sortedAvailableAgents" :key="agent.id" :value="agent.id" v-slot="{ active, selected }">
                              <button type="button" :class="[{ active }, selected ? 'font-semibold' : '']">
                                <span class="flex-1 min-w-0 block truncate">{{ agent.name }}</span>
                                <CheckIcon v-if="selected" class="ml-auto h-5 w-5" />
                              </button>
                            </ListboxOption>
                          </ListboxOptions>
                        </transition>
                      </div>
                    </Listbox>
                  </div>

                  <!-- Priority -->
                  <div class="lf">
                    <label>Priority</label>
                    <NumberInput
                      v-model="formData.priority"
                      :min="0"
                      :max="999"
                      placeholder="100"
                    />
                    <p class="mt-1 text-xs" style="color:var(--fg-3)">Lower values have higher priority</p>
                  </div>

                  <!-- Enabled Toggle -->
                  <div class="lf" style="margin-bottom:0">
                    <AppSwitch v-model="formData.is_enabled" label="Assignment is enabled" />
                  </div>
                </form>

                <div class="px-6 py-4 border-t border-border flex justify-end items-center gap-3">
                  <button type="button" @click="closeModal" class="btn btn-sm btn-ghost">
                    Cancel
                  </button>
                  <button type="button" @click="handleSubmit" :disabled="isSaving || !isFormValid" class="btn btn-sm btn-primary">
                    <ArrowPathIcon v-if="isSaving" class="animate-spin" />
                    {{ isSaving ? (isEditMode ? 'Updating...' : 'Creating...') : (isEditMode ? 'Update Assignment' : 'Create Assignment') }}
                  </button>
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
import { ref, computed, onMounted } from 'vue'
import {
  listRouteAssignments,
  createRouteAssignment,
  updateRouteAssignment,
  deleteRouteAssignment,
  listRouteTemplates,
  listAgentGroups,
  type RouteAssignment,
  type RouteTemplate,
  type AgentGroup
} from '@/services/routingApi'
import { apiRequest } from '@/config/api'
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

const formData = ref({
  route_template_id: '',
  target_type: '' as 'agent' | 'agent_group' | '',
  target_agent_id: '',
  target_agent_group_id: '',
  priority: 100,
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
  if (!filters.value.templateId) return 'All Templates'
  const template = templates.value.find(t => t.id === filters.value.templateId)
  return template?.template_name || 'All Templates'
})

const getGroupFilterLabel = computed(() => {
  if (!filters.value.groupId) return 'All Groups'
  const group = groups.value.find(g => g.id === filters.value.groupId)
  return group?.group_name || 'All Groups'
})

const getTemplateLabel = computed(() => {
  if (!formData.value.route_template_id) return 'Select template...'
  const template = templates.value.find(t => t.id === formData.value.route_template_id)
  return template?.template_name || 'Select template...'
})

const getAgentLabel = computed(() => {
  if (!formData.value.target_agent_id) return 'Select agent...'
  const agent = availableAgents.value.find(a => a.id === formData.value.target_agent_id)
  return agent?.name || 'Select agent...'
})

const getGroupLabelForm = computed(() => {
  if (!formData.value.target_agent_group_id) return 'Select group...'
  const group = groups.value.find(g => g.id === formData.value.target_agent_group_id)
  return group?.group_name || 'Select group...'
})

const isFormValid = computed(() => {
  if (!formData.value.route_template_id || !formData.value.target_type) return false
  if (formData.value.target_type === 'agent' && !formData.value.target_agent_id) return false
  if (formData.value.target_type === 'agent_group' && !formData.value.target_agent_group_id) return false
  return true
})

async function loadAssignments() {
  loading.value = true
  try {
    const rawAssignments = await listRouteAssignments()

    // Enrich assignments with template names and target names
    assignments.value = rawAssignments.map((assignment: RouteAssignment) => {
      const template = templates.value.find(t => t.id === assignment.route_template_id)
      let targetName = 'Unknown'

      if (assignment.target_type === 'agent') {
        const agent = availableAgents.value.find(a => a.id === assignment.agent_id)
        targetName = agent?.name || assignment.agent_id || 'Unknown Agent'
      } else if (assignment.target_type === 'agent_group') {
        const group = groups.value.find(g => g.id === assignment.agent_group_id)
        targetName = group?.group_name || 'Unknown Group'
      }

      return {
        ...assignment,
        template_name: template?.template_name || 'Unknown Template',
        target_name: targetName
      } as RouteAssignmentExtended
    })
  } catch (error) {
    console.error('Failed to load assignments:', error)
  } finally {
    loading.value = false
  }
}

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
      { id: 'gateway', name: 'Gateway (Local Server)' }
    ]

    // Load real agents from database
    const agentsData = await apiRequest('/api/agents', 'GET')
    const agents = agentsData.map((agent: any) => ({
      id: agent.id,
      name: agent.id
    }))

    availableAgents.value = [...availableAgents.value, ...agents]
  } catch (error) {
    console.error('Failed to load agents:', error)
    // Keep Gateway option even if agent loading fails
    availableAgents.value = [
      { id: 'gateway', name: 'Gateway (Local Server)' }
    ]
  }
}

function applyFilters() {
  loadAssignments()
}

function openCreateModal() {
  isEditMode.value = false
  editingAssignmentId.value = null
  formData.value = {
    route_template_id: '',
    target_type: '',
    target_agent_id: '',
    target_agent_group_id: '',
    priority: 100,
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
    priority: 100,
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
      enabled: formData.value.is_enabled
    }

    if (isEditMode.value && editingAssignmentId.value) {
      await updateRouteAssignment(editingAssignmentId.value, payload)
    } else {
      await createRouteAssignment(payload)
    }

    await loadAssignments()
    closeModal()
  } catch (error) {
    console.error('Failed to save assignment:', error)
    showToast('Failed to save assignment', 'error')
  } finally {
    isSaving.value = false
  }
}

async function toggleAssignment(id: string, is_enabled: boolean) {
  try {
    await updateRouteAssignment(id, { is_enabled })
    await loadAssignments()
  } catch (error) {
    console.error('Failed to toggle assignment:', error)
    showToast('Failed to toggle assignment status', 'error')
  }
}

async function confirmDelete(assignment: RouteAssignmentExtended) {
  const confirmed = await showConfirm({
    title: 'Delete Assignment',
    message: `Are you sure you want to delete this assignment? This action cannot be undone.`,
    confirmText: 'Delete',
    cancelText: 'Cancel',
    danger: true
  })
  if (!confirmed) return

  try {
    await deleteRouteAssignment(assignment.id)
    await loadAssignments()
  } catch (error) {
    console.error('Failed to delete assignment:', error)
    showToast('Failed to delete assignment', 'error')
  }
}

function formatDate(date: string): string {
  return new Date(date).toLocaleDateString()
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

/* ===== form fields (modals) — mockup .lf / .linp ===== */
.lf>label{display:block;font-size:12.5px;font-weight:500;color:var(--fg-2);margin-bottom:7px}
.linp{width:100%;font-family:var(--sans);font-size:14px;color:var(--fg);background:var(--surface-2);border:1px solid var(--line-2);border-radius:10px;padding:11px 13px;transition:border-color .2s,box-shadow .2s;outline:none}
:global(body.light) .linp{background:#fff}
.linp::placeholder{color:var(--fg-4)}
.linp:focus{border-color:var(--teal);box-shadow:0 0 0 3px rgba(0,205,171,.16)}
.lf{margin-bottom:18px}

/* ===== Headless-UI dropdown panels — console look ===== */
.dx-menu{min-width:220px;background:var(--card);border:1px solid var(--line-2);border-radius:12px;box-shadow:0 22px 50px -18px rgba(0,0,0,.6);overflow:hidden;padding:7px}
:global(body.light) .dx-menu{background:#fff}
.dx-menu :deep(button),.dx-menu :deep(a){display:flex;align-items:center;gap:11px;width:100%;font-size:13.5px;color:var(--fg-2);padding:11px 13px;border-radius:9px;background:transparent;border:0;cursor:pointer;text-align:left;transition:.15s;text-decoration:none}
.dx-menu :deep(button:hover),.dx-menu :deep(a:hover),.dx-menu :deep(.active){background:rgba(0,205,171,.1);color:var(--teal)}
.dx-menu :deep(svg){width:16px;height:16px;flex:none}
</style>

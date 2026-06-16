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
          <button @click="openCreateModal" class="btn btn-sm btn-primary">
            <PlusIcon class="h-5 w-5" />
            Create Group
          </button>
        </div>

        <!-- Tabs -->
        <div class="mt-6">
          <nav class="tabs">
            <router-link
              to="/connectivity/networks"
              :class="[
                $route.path === '/connectivity/networks'
                  ? 'text-primary-600 dark:text-primary-400 font-semibold bg-primary-50 dark:bg-primary-900/20'
                  : 'text-text-secondary hover:text-text',
                'flex items-center space-x-2 whitespace-nowrap py-2 px-3 rounded-lg font-medium text-sm transition-colors'
              ]"
            >
              <GlobeAltIcon class="h-4 w-4" />
              <span>Networks</span>
            </router-link>
            <router-link
              to="/connectivity/network-groups"
              :class="[
                $route.path === '/connectivity/network-groups'
                  ? 'text-primary-600 dark:text-primary-400 font-semibold bg-primary-50 dark:bg-primary-900/20'
                  : 'text-text-secondary hover:text-text',
                'flex items-center space-x-2 whitespace-nowrap py-2 px-3 rounded-lg font-medium text-sm transition-colors'
              ]"
            >
              <Square3Stack3DIcon class="h-4 w-4" />
              <span>Network Groups</span>
            </router-link>
            <router-link
              to="/connectivity/templates"
              :class="[
                $route.path === '/connectivity/templates'
                  ? 'text-primary-600 dark:text-primary-400 font-semibold bg-primary-50 dark:bg-primary-900/20'
                  : 'text-text-secondary hover:text-text',
                'flex items-center space-x-2 whitespace-nowrap py-2 px-3 rounded-lg font-medium text-sm transition-colors'
              ]"
            >
              <MapIcon class="h-4 w-4" />
              <span>Route Templates</span>
            </router-link>
            <router-link
              to="/connectivity/groups"
              :class="[
                $route.path === '/connectivity/groups'
                  ? 'text-primary-600 dark:text-primary-400 font-semibold bg-primary-50 dark:bg-primary-900/20'
                  : 'text-text-secondary hover:text-text',
                'flex items-center space-x-2 whitespace-nowrap py-2 px-3 rounded-lg font-medium text-sm transition-colors'
              ]"
            >
              <ServerIcon class="h-4 w-4" />
              <span>Agent Groups</span>
            </router-link>
            <router-link
              to="/connectivity/assignments"
              :class="[
                $route.path === '/connectivity/assignments'
                  ? 'text-primary-600 dark:text-primary-400 font-semibold bg-primary-50 dark:bg-primary-900/20'
                  : 'text-text-secondary hover:text-text',
                'flex items-center space-x-2 whitespace-nowrap py-2 px-3 rounded-lg font-medium text-sm transition-colors'
              ]"
            >
              <ArrowsRightLeftIcon class="h-4 w-4" />
              <span>Assignments</span>
            </router-link>
            <router-link
              to="/connectivity/domain-routing"
              :class="[
                $route.path === '/connectivity/domain-routing'
                  ? 'text-primary-600 dark:text-primary-400 font-semibold bg-primary-50 dark:bg-primary-900/20'
                  : 'text-text-secondary hover:text-text',
                'flex items-center space-x-2 whitespace-nowrap py-2 px-3 rounded-lg font-medium text-sm transition-colors'
              ]"
            >
              <GlobeAltIcon class="h-4 w-4" />
              <span>Domain Routing</span>
            </router-link>
            <router-link
              to="/connectivity/services"
              :class="[
                $route.path === '/connectivity/services'
                  ? 'text-primary-600 dark:text-primary-400 font-semibold bg-primary-50 dark:bg-primary-900/20'
                  : 'text-text-secondary hover:text-text',
                'flex items-center space-x-2 whitespace-nowrap py-2 px-3 rounded-lg font-medium text-sm transition-colors'
              ]"
            >
              <CircleStackIcon class="h-4 w-4" />
              <span>Services</span>
            </router-link>
          </nav>
        </div>
      </div>
    </div>

    <!-- Main Content -->
    <div class="py-8">
      <!-- KPI Strip -->
      <div class="dx-kpis" style="grid-template-columns:repeat(3,1fr)">
        <div class="dx-kpi">
          <div class="top">
            <span class="l">Total Groups</span>
            <span class="mk"><UserGroupIcon /></span>
          </div>
          <div class="v">{{ groups.length }}</div>
          <div class="d">Agent groups defined</div>
        </div>
        <div class="dx-kpi">
          <div class="top">
            <span class="l">Total Agents</span>
            <span class="mk"><ServerIcon /></span>
          </div>
          <div class="v">{{ totalAgentsInGroups }}</div>
          <div class="d">Agents assigned across all groups</div>
        </div>
        <div class="dx-kpi">
          <div class="top">
            <span class="l">Avg Agents/Group</span>
            <span class="mk"><ChartBarIcon /></span>
          </div>
          <div class="v">{{ avgAgentsPerGroup }}</div>
          <div class="d">Average agents per group</div>
        </div>
      </div>

      <div class="panel" style="margin:0">
        <div class="ph">
          <div>
            <h3>Groups</h3>
            <div style="font-size:12px;color:var(--fg-3);margin-top:3px">{{ groups.length }} group(s)</div>
          </div>
          <button @click="loadGroups" :disabled="loading" class="btn btn-ghost btn-sm">
            <ArrowPathIcon :class="['h-4 w-4', loading ? 'animate-spin' : '']" />
            Refresh
          </button>
        </div>

        <!-- Loading -->
        <div v-if="loading" class="p-12 text-center">
          <div class="animate-spin rounded-full h-12 w-12 border-b-2 border-primary-600 mx-auto"></div>
          <p class="mt-4 text-text-secondary">Loading groups...</p>
        </div>

        <!-- Empty State -->
        <div v-else-if="groups.length === 0" class="p-12 text-center">
          <ServerIcon class="mx-auto h-12 w-12 text-text-tertiary" />
          <h3 class="mt-2 text-sm font-semibold text-text">No agent groups</h3>
          <p class="mt-1 text-sm text-text-secondary">Create groups to organize agents for bulk assignments.</p>
          <div class="mt-6">
            <button @click="openCreateModal" class="btn btn-sm btn-primary">
              <PlusIcon class="h-4 w-4" />
              Create First Group
            </button>
          </div>
        </div>

        <!-- Groups Table -->
        <template v-else>
          <table class="tbl">
            <thead>
              <tr>
                <th>Group Name</th>
                <th>Description</th>
                <th>Agents</th>
                <th>Assignments</th>
                <th style="text-align:right">Actions</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="group in groups" :key="group.id">
                <td>
                  <b style="font-size:13.5px;font-weight:600;color:var(--fg)">{{ group.group_name }}</b>
                </td>
                <td class="mono-cell">{{ group.description || '-' }}</td>
                <td>
                  <span class="cnt-pill">{{ group.member_count || 0 }} agents</span>
                </td>
                <td class="mono-cell">{{ group.assignment_count || 0 }} routes</td>
                <td>
                  <div class="rowacts">
                    <button title="Edit" @click="openEditModal(group)">
                      <PencilIcon />
                    </button>
                    <button class="del" title="Delete" @click="confirmDelete(group)">
                      <TrashIcon />
                    </button>
                  </div>
                </td>
              </tr>
            </tbody>
          </table>
          <div class="tbl-tools" style="border-top:1px solid var(--line);border-bottom:0">
            <span class="mono" style="font-size:11px;color:var(--fg-4)">{{ groups.length }} item(s)</span>
          </div>
        </template>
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
              <DialogPanel class="w-full max-w-2xl transform rounded-2xl bg-surface border border-border shadow-2xl text-left align-middle transition-all" style="overflow:visible">
                <div class="px-6 py-4 border-b border-border">
                  <div class="flex items-start justify-between">
                    <div>
                      <div style="font-family:var(--mono);font-size:10px;letter-spacing:.16em;text-transform:uppercase;color:var(--teal);margin-bottom:6px">[ AGENT GROUP ]</div>
                      <DialogTitle as="h3" class="text-lg font-semibold text-text">
                        {{ isEditMode ? 'Edit Agent Group' : 'Create Agent Group' }}
                      </DialogTitle>
                      <p class="mt-1 text-sm" style="color:var(--fg-3)">Organize agents into a group for bulk route assignments</p>
                    </div>
                    <button
                      type="button"
                      class="rounded-[8px] focus:outline-none focus:ring-2 focus:ring-[var(--teal)]"
                      style="color:var(--fg-3)"
                      @mouseover="$event.currentTarget.style.color='var(--fg)'"
                      @mouseout="$event.currentTarget.style.color='var(--fg-3)'"
                      @click="closeModal"
                    >
                      <XMarkIcon class="h-6 w-6" />
                    </button>
                  </div>
                </div>

                <form @submit.prevent="handleSubmit" class="px-6 py-6">
                  <!-- Group Name -->
                  <div class="lf">
                    <label>Group Name <span class="text-error-500">*</span></label>
                    <input
                      v-model="formData.group_name"
                      type="text"
                      required
                      class="linp"
                      placeholder="e.g., Production Servers"
                    />
                  </div>

                  <!-- Description -->
                  <div class="lf">
                    <label>Description</label>
                    <textarea
                      v-model="formData.description"
                      rows="2"
                      class="linp"
                      placeholder="Optional description for this group"
                    ></textarea>
                  </div>

                  <!-- Agents Selection -->
                  <div class="lf" style="margin-bottom:0">
                    <label>Agents</label>
                    <Listbox v-model="formData.agent_ids" multiple>
                      <div class="relative w-full">
                        <ListboxButton class="linp relative cursor-pointer text-left flex items-center justify-between" style="padding-right:36px">
                          <span :class="formData.agent_ids.length > 0 ? '' : 'text-text-secondary'">
                            {{ getAgentsLabel }}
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
                          <ListboxOptions class="absolute left-0 right-0 z-[9999] mt-1 max-h-60 w-full overflow-auto dx-menu">
                            <ListboxOption v-for="agent in sortedAvailableAgents" :key="agent.id" :value="agent.id" v-slot="{ active, selected }">
                              <button type="button" :class="[{ active }, selected ? 'font-semibold' : '']">
                                <span class="block truncate flex-1">{{ agent.name }}</span>
                                <CheckIcon v-if="selected" class="ml-auto" />
                              </button>
                            </ListboxOption>
                          </ListboxOptions>
                        </transition>
                      </div>
                    </Listbox>
                    <p class="mt-2 text-xs" style="color:var(--fg-4)">
                      {{ formData.agent_ids.length }} agent(s) selected
                    </p>
                  </div>
                </form>

                <div class="px-6 py-4 border-t border-border flex justify-end items-center gap-3">
                  <button type="button" @click="closeModal" class="btn btn-sm btn-ghost">
                    Cancel
                  </button>
                  <button type="button" @click="handleSubmit" :disabled="isSaving" class="btn btn-sm btn-primary">
                    <ArrowPathIcon v-if="isSaving" class="h-4 w-4 animate-spin" />
                    {{ isSaving ? 'Saving...' : (isEditMode ? 'Update Group' : 'Create Group') }}
                  </button>
                </div>
              </DialogPanel>
            </TransitionChild>
          </div>
        </div>
      </Dialog>
    </TransitionRoot>

    <!-- Delete Confirmation Modal -->
    <TransitionRoot appear :show="isDeleteModalOpen" as="template">
      <Dialog as="div" @close="cancelDelete" class="relative z-50">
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
              <DialogPanel class="w-full max-w-md transform overflow-hidden rounded-2xl bg-surface border border-border shadow-2xl text-left align-middle transition-all">
                <div class="px-6 py-4 border-b border-border">
                  <div class="flex items-start justify-between">
                    <div>
                      <div style="font-family:var(--mono);font-size:10px;letter-spacing:.16em;text-transform:uppercase;color:var(--teal);margin-bottom:6px">[ AGENT GROUP ]</div>
                      <DialogTitle as="h3" class="text-lg font-semibold text-text">
                        Delete Agent Group
                      </DialogTitle>
                      <p class="mt-1 text-sm" style="color:var(--fg-3)">This action cannot be undone</p>
                    </div>
                    <button
                      type="button"
                      class="rounded-[8px] focus:outline-none focus:ring-2 focus:ring-[var(--teal)]"
                      style="color:var(--fg-3)"
                      @mouseover="$event.currentTarget.style.color='var(--fg)'"
                      @mouseout="$event.currentTarget.style.color='var(--fg-3)'"
                      @click="cancelDelete"
                    >
                      <XMarkIcon class="h-6 w-6" />
                    </button>
                  </div>
                </div>

                <div class="px-6 py-6">
                  <div class="flex items-start space-x-3">
                    <div class="flex-shrink-0">
                      <div class="flex h-12 w-12 items-center justify-center rounded-full bg-error-100 dark:bg-error-900/30">
                        <ExclamationTriangleIcon class="h-6 w-6 text-error-600 dark:text-error-400" />
                      </div>
                    </div>
                    <div class="flex-1">
                      <p class="text-sm text-text">
                        Are you sure you want to delete the group <span class="font-semibold">"{{ groupToDelete?.group_name }}"</span>?
                      </p>
                      <p class="mt-2 text-sm text-text-secondary">
                        This action cannot be undone. All route assignments to this group will remain but will no longer affect any agents.
                      </p>
                    </div>
                  </div>
                </div>

                <div class="px-6 py-4 border-t border-border flex justify-end items-center gap-3">
                  <button type="button" @click="cancelDelete" class="btn btn-sm btn-ghost">
                    Cancel
                  </button>
                  <button type="button" @click="handleDelete" class="btn btn-sm btn-danger">
                    <TrashIcon class="h-4 w-4" />
                    Delete Group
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
  listAgentGroups,
  createAgentGroup,
  updateAgentGroup,
  deleteAgentGroup,
  listGroupMembers,
  addAgentToGroup,
  removeAgentFromGroup,
  type AgentGroup
} from '@/services/routingApi'
import { apiRequest } from '@/config/api'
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
import { PlusIcon, ArrowPathIcon, PencilIcon, TrashIcon, GlobeAltIcon, MapIcon, ServerIcon, ArrowsRightLeftIcon, ChevronDownIcon, CheckIcon, ExclamationTriangleIcon, Square3Stack3DIcon, CircleStackIcon, UserGroupIcon, ChartBarIcon, XMarkIcon } from '@heroicons/vue/24/outline'
import { useToast } from '@/composables/useToast'

const { showToast } = useToast()

interface AgentGroupExtended extends AgentGroup {
  assignment_count?: number
}

interface Agent {
  id: string
  name: string
}

const groups = ref<AgentGroupExtended[]>([])
const availableAgents = ref<Agent[]>([])
// Alphabetical (case-insensitive) agent list for the agent-select dropdown.
const sortedAvailableAgents = computed(() =>
  [...(availableAgents.value ?? [])].sort((a, b) =>
    String(a.name || '').localeCompare(String(b.name || ''), undefined, { sensitivity: 'base', numeric: true }))
)
const loading = ref(false)
const isDeleteModalOpen = ref(false)
const groupToDelete = ref<AgentGroupExtended | null>(null)
const isSaving = ref(false)
const isModalOpen = ref(false)
const isEditMode = ref(false)
const currentEditId = ref<string | null>(null)

const formData = ref({
  group_name: '',
  description: '',
  agent_ids: [] as string[],
  tags: [] as string[],
  is_active: true
})

// Stat card computeds
const totalAgentsInGroups = computed(() => groups.value.reduce((sum, g) => sum + (g.member_count || 0), 0))
const avgAgentsPerGroup = computed(() => {
  if (groups.value.length === 0) return '0'
  return (totalAgentsInGroups.value / groups.value.length).toFixed(1)
})

const getAgentsLabel = computed(() => {
  if (formData.value.agent_ids.length === 0) return 'Select agents...'
  if (formData.value.agent_ids.length === 1) {
    const agent = availableAgents.value.find(a => a.id === formData.value.agent_ids[0])
    return agent?.name || 'Select agents...'
  }
  return `${formData.value.agent_ids.length} agents selected`
})

async function loadGroups() {
  loading.value = true
  try {
    groups.value = await listAgentGroups()
  } catch (error) {
    console.error('Failed to load groups:', error)
  } finally {
    loading.value = false
  }
}

async function loadAvailableAgents() {
  try {
    // Load real agents from database
    const agents = await apiRequest('/api/agents', 'GET')
    availableAgents.value = agents.map((agent: any) => ({
      id: agent.id,
      name: agent.id
    }))
  } catch (error) {
    console.error('Failed to load agents:', error)
    availableAgents.value = []
  }
}

function openCreateModal() {
  isEditMode.value = false
  currentEditId.value = null
  formData.value = {
    group_name: '',
    description: '',
    agent_ids: [],
    tags: [],
    is_active: true
  }
  isModalOpen.value = true
}

async function openEditModal(group: AgentGroupExtended) {
  isEditMode.value = true
  currentEditId.value = group.id
  formData.value = {
    group_name: group.group_name,
    description: group.description || '',
    agent_ids: [],
    tags: group.tags || [],
    is_active: group.is_active !== undefined ? group.is_active : true
  }

  // Load current group members
  try {
    formData.value.agent_ids = await listGroupMembers(group.id)
  } catch (error) {
    console.error('Failed to load group members:', error)
  }

  isModalOpen.value = true
}

function closeModal() {
  isModalOpen.value = false
}

async function handleSubmit() {
  isSaving.value = true
  try {
    const payload = {
      group_name: formData.value.group_name,
      description: formData.value.description || '',
      tags: formData.value.tags || [],
      is_active: formData.value.is_active
    }

    let groupId: string

    if (isEditMode.value && currentEditId.value) {
      await updateAgentGroup(currentEditId.value, payload)
      groupId = currentEditId.value
    } else {
      const newGroup = await createAgentGroup(payload)
      groupId = newGroup.id
    }

    // Update group members if in edit mode
    if (isEditMode.value && currentEditId.value) {
      const currentMembers = await listGroupMembers(currentEditId.value)

      // Remove agents that were deselected
      for (const agentId of currentMembers) {
        if (!formData.value.agent_ids.includes(agentId)) {
          await removeAgentFromGroup(currentEditId.value, agentId)
        }
      }

      // Add newly selected agents
      for (const agentId of formData.value.agent_ids) {
        if (!currentMembers.includes(agentId)) {
          await addAgentToGroup(currentEditId.value, agentId)
        }
      }
    } else {
      // Add all selected agents to new group
      for (const agentId of formData.value.agent_ids) {
        await addAgentToGroup(groupId, agentId)
      }
    }

    await loadGroups()
    closeModal()
  } catch (error) {
    console.error('Failed to save group:', error)
    showToast(`Failed to ${isEditMode.value ? 'update' : 'create'} group`, 'error')
  } finally {
    isSaving.value = false
  }
}

function confirmDelete(group: AgentGroupExtended) {
  groupToDelete.value = group
  isDeleteModalOpen.value = true
}

async function handleDelete() {
  if (!groupToDelete.value) return

  try {
    await deleteAgentGroup(groupToDelete.value.id)
    await loadGroups()
    isDeleteModalOpen.value = false
    groupToDelete.value = null
  } catch (error) {
    console.error('Failed to delete group:', error)
    showToast('Failed to delete group', 'error')
  }
}

function cancelDelete() {
  isDeleteModalOpen.value = false
  groupToDelete.value = null
}

onMounted(() => {
  loadGroups()
  loadAvailableAgents()
})
</script>

<style scoped>
/* entity name cell (copied from mockup) */
.ent{display:flex;align-items:center;gap:13px}
.ent .ei{width:34px;height:34px;border-radius:10px;background:rgba(0,205,171,.1);color:var(--teal);display:flex;align-items:center;justify-content:center;flex:none}
.ent .ei svg{width:18px;height:18px}
.ent b{font-size:13.5px;font-weight:600;color:var(--fg);display:block}
.ent small{font-size:11.5px;color:var(--fg-4)}
.ent small.mono{font-family:var(--mono);font-size:11px}

.mono-cell{font-family:var(--mono);font-size:12.5px;color:var(--fg-2)}
.mono-cell.fg{color:var(--fg)}
.cnt-pill{font-family:var(--mono);font-size:12px;color:var(--fg-2);background:var(--surface-2);border:1px solid var(--line);border-radius:8px;padding:4px 10px}
:global(body.light) .cnt-pill{background:#f4f8f7}

.rowacts{display:flex;align-items:center;gap:3px;justify-content:flex-end}
.rowacts button{width:28px;height:28px;border-radius:7px;border:0;background:transparent;color:var(--fg-4);cursor:pointer;display:flex;align-items:center;justify-content:center;transition:.15s}
.rowacts button svg{width:15px;height:15px}
.rowacts button:hover{background:rgba(0,205,171,.1);color:var(--teal)}
.rowacts button.del:hover{background:rgba(238,66,61,.12);color:var(--danger-fg)}
</style>

<template>
  <div class="min-h-screen bg-surface-secondary">
    <!-- Modern Clean Header -->
    <div class="bg-surface border-b border-border">
      <div class="max-w-7xl mx-auto px-6 py-6">
        <div class="flex items-center justify-between">
          <div class="flex items-center space-x-4">
            <div class="flex items-center space-x-3">
              <div class="w-10 h-10 bg-primary-600 rounded-lg flex items-center justify-center">
                <GlobeAltIcon class="w-6 h-6 text-white" />
              </div>
              <div>
                <h1 class="text-2xl font-semibold text-text">
                  Connectivity
                </h1>
                <p class="text-sm text-text-secondary">
                  Manage networks, routing templates, and agent assignments
                </p>
              </div>
            </div>
          </div>
          <button
            @click="openCreateModal"
            class="inline-flex items-center px-4 py-2 border border-transparent rounded-lg text-sm font-medium text-white bg-primary-600 hover:bg-primary-700"
          >
            <PlusIcon class="h-5 w-5 mr-2" />
            Create Group
          </button>
        </div>

        <!-- Tabs -->
        <div class="mt-6">
          <nav class="flex space-x-8">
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
    <div class="max-w-7xl mx-auto px-6 py-8">
      <!-- Stat Cards -->
      <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-6 mb-8">
        <div class="relative overflow-hidden card hover:shadow-md transition-shadow">
          <div class="p-6 h-[150px] flex flex-col justify-between">
            <div class="flex items-start justify-between">
              <div class="flex-1 min-w-0">
                <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Total Groups</p>
                <p class="mt-3 text-4xl font-bold text-text tabular-nums leading-tight">{{ groups.length }}</p>
              </div>
              <div class="flex-shrink-0 ml-4">
                <div class="p-2.5 bg-primary-100 dark:bg-primary-900/30 rounded-lg">
                  <UserGroupIcon class="h-7 w-7 text-primary-600 dark:text-primary-400" />
                </div>
              </div>
            </div>
            <p class="text-xs text-text-secondary truncate">Agent groups defined</p>
          </div>
          <div class="h-1 bg-primary-500"></div>
        </div>

        <div class="relative overflow-hidden card hover:shadow-md transition-shadow">
          <div class="p-6 h-[150px] flex flex-col justify-between">
            <div class="flex items-start justify-between">
              <div class="flex-1 min-w-0">
                <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Total Agents</p>
                <p class="mt-3 text-4xl font-bold text-text tabular-nums leading-tight">{{ totalAgentsInGroups }}</p>
              </div>
              <div class="flex-shrink-0 ml-4">
                <div class="p-2.5 bg-secondary-100 dark:bg-secondary-900/30 rounded-lg">
                  <ServerIcon class="h-7 w-7 text-secondary-600 dark:text-secondary-400" />
                </div>
              </div>
            </div>
            <p class="text-xs text-text-secondary truncate">Agents assigned across all groups</p>
          </div>
          <div class="h-1 bg-secondary-500"></div>
        </div>

        <div class="relative overflow-hidden card hover:shadow-md transition-shadow">
          <div class="p-6 h-[150px] flex flex-col justify-between">
            <div class="flex items-start justify-between">
              <div class="flex-1 min-w-0">
                <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Avg Agents/Group</p>
                <p class="mt-3 text-4xl font-bold text-text tabular-nums leading-tight">{{ avgAgentsPerGroup }}</p>
              </div>
              <div class="flex-shrink-0 ml-4">
                <div class="p-2.5 bg-success-100 dark:bg-success-900/30 rounded-lg">
                  <ChartBarIcon class="h-7 w-7 text-success-600 dark:text-success-400" />
                </div>
              </div>
            </div>
            <p class="text-xs text-text-secondary truncate">Average agents per group</p>
          </div>
          <div class="h-1 bg-success-500"></div>
        </div>
      </div>

      <div class="card">
        <div class="p-6 border-b border-border">
          <div class="flex items-center justify-between">
            <div>
              <h3 class="text-lg font-semibold text-text">Groups</h3>
              <p class="mt-1 text-sm text-text-secondary">{{ groups.length }} group(s)</p>
            </div>
            <button @click="loadGroups" :disabled="loading" class="inline-flex items-center px-3 py-2 border border-border rounded-lg text-sm font-medium text-text bg-surface hover:bg-surface-tertiary disabled:opacity-50">
              <ArrowPathIcon :class="['h-4 w-4 mr-2', loading ? 'animate-spin' : '']" />
              Refresh
            </button>
          </div>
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
            <button @click="openCreateModal" class="inline-flex items-center px-4 py-2 border border-transparent rounded-lg text-sm font-medium text-white bg-primary-600 hover:bg-primary-700">
              <PlusIcon class="h-4 w-4 mr-2" />
              Create First Group
            </button>
          </div>
        </div>

        <!-- Groups Table -->
        <div v-else class="overflow-x-auto">
          <table class="min-w-full divide-y divide-border">
            <thead class="bg-surface-secondary">
              <tr>
                <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase">Group Name</th>
                <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase">Description</th>
                <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase">Agents</th>
                <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase">Assignments</th>
                <th class="px-6 py-3 text-right text-xs font-medium text-text-secondary uppercase">Actions</th>
              </tr>
            </thead>
            <tbody class="bg-surface divide-y divide-border">
              <tr v-for="group in groups" :key="group.id" class="hover:bg-surface-tertiary transition-colors">
                <td class="px-6 py-4 whitespace-nowrap">
                  <div class="text-sm font-medium text-text">{{ group.group_name }}</div>
                </td>
                <td class="px-6 py-4">
                  <div class="text-sm text-text">{{ group.description || '-' }}</div>
                </td>
                <td class="px-6 py-4 whitespace-nowrap">
                  <span class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium bg-info-100 text-info-800 dark:bg-info-900/30 dark:text-info-300">
                    {{ group.member_count || 0 }} agents
                  </span>
                </td>
                <td class="px-6 py-4 whitespace-nowrap">
                  <span class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium bg-surface-secondary text-text dark:bg-surface-tertiary dark:text-text-secondary">
                    {{ group.assignment_count || 0 }} routes
                  </span>
                </td>
                <td class="px-6 py-4 whitespace-nowrap text-right text-sm font-medium space-x-2">
                  <button @click="openEditModal(group)" class="text-info-600 hover:text-info-900 dark:text-info-400">
                    <PencilIcon class="h-5 w-5" />
                  </button>
                  <button @click="confirmDelete(group)" class="text-error-600 hover:text-error-900 dark:text-error-400">
                    <TrashIcon class="h-5 w-5" />
                  </button>
                </td>
              </tr>
            </tbody>
          </table>
          <div class="px-6 py-4 border-t border-border">
            <div class="flex items-center justify-between">
              <span class="text-sm text-text-secondary">
                {{ groups.length }} item(s)
              </span>
            </div>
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
          <div class="fixed inset-0 bg-black/30" />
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
              <DialogPanel class="w-full max-w-2xl transform overflow-hidden rounded-2xl card p-6 text-left align-middle shadow-xl transition-all">
                <DialogTitle as="h3" class="text-lg font-semibold leading-6 text-text">
                  {{ isEditMode ? 'Edit Agent Group' : 'Create Agent Group' }}
                </DialogTitle>

                <form @submit.prevent="handleSubmit" class="mt-6 space-y-4">
                  <!-- Group Name -->
                  <div>
                    <label class="block text-sm font-medium text-text mb-1">
                      Group Name <span class="text-error-500">*</span>
                    </label>
                    <input
                      v-model="formData.group_name"
                      type="text"
                      required
                      class="w-full px-3 py-2 border border-border rounded-lg bg-surface text-text focus:ring-2 focus:ring-primary-500 focus:border-transparent"
                      placeholder="e.g., Production Servers"
                    />
                  </div>

                  <!-- Description -->
                  <div>
                    <label class="block text-sm font-medium text-text mb-1">
                      Description
                    </label>
                    <textarea
                      v-model="formData.description"
                      rows="2"
                      class="w-full px-3 py-2 border border-border rounded-lg bg-surface text-text focus:ring-2 focus:ring-primary-500 focus:border-transparent"
                      placeholder="Optional description for this group"
                    ></textarea>
                  </div>

                  <!-- Agents Selection -->
                  <div>
                    <label class="block text-sm font-medium text-text mb-1">
                      Agents
                    </label>
                    <Listbox v-model="formData.agent_ids" multiple>
                      <div class="relative w-full">
                        <ListboxButton class="inline-flex w-full justify-between gap-x-1.5 rounded-lg bg-surface px-3 py-2 text-sm font-medium text-text ring-1 ring-inset ring-border hover:bg-surface-tertiary focus:ring-2 focus:ring-primary-500">
                          <span :class="formData.agent_ids.length > 0 ? '' : 'text-text-secondary'">
                            {{ getAgentsLabel }}
                          </span>
                          <ChevronDownIcon class="-mr-1 size-5 text-text-secondary" aria-hidden="true" />
                        </ListboxButton>
                        <transition
                          enter-active-class="transition ease-out duration-100"
                          enter-from-class="transform opacity-0 scale-95"
                          enter-to-class="transform opacity-100 scale-100"
                          leave-active-class="transition ease-in duration-75"
                          leave-from-class="transform opacity-100 scale-100"
                          leave-to-class="transform opacity-0 scale-95"
                        >
                          <ListboxOptions class="absolute left-0 right-0 z-10 mt-2 origin-top-left rounded-md card shadow-lg max-h-60 overflow-auto focus:outline-none">
                            <ListboxOption v-for="agent in availableAgents" :key="agent.id" :value="agent.id" v-slot="{ active, selected }">
                              <div :class="[active ? 'bg-surface-tertiary' : '', 'cursor-pointer select-none relative py-2 pl-10 pr-4']">
                                <span :class="[selected ? 'font-semibold' : 'font-normal', 'block truncate']">
                                  {{ agent.name }}
                                </span>
                                <span v-if="selected" class="absolute inset-y-0 left-0 flex items-center pl-3">
                                  <CheckIcon class="h-5 w-5 text-primary-600 dark:text-primary-400" />
                                </span>
                              </div>
                            </ListboxOption>
                          </ListboxOptions>
                        </transition>
                      </div>
                    </Listbox>
                    <p class="mt-1 text-xs text-text-secondary">
                      {{ formData.agent_ids.length }} agent(s) selected
                    </p>
                  </div>

                  <!-- Form Actions -->
                  <div class="mt-6 flex justify-end space-x-3">
                    <button
                      type="button"
                      @click="closeModal"
                      class="px-4 py-2 text-sm font-medium text-text bg-surface border border-border rounded-lg hover:bg-surface-tertiary focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500"
                    >
                      Cancel
                    </button>
                    <button
                      type="submit"
                      :disabled="isSaving"
                      class="inline-flex items-center px-4 py-2 text-sm font-medium text-white bg-primary-600 border border-transparent rounded-lg hover:bg-primary-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500 disabled:opacity-50 disabled:cursor-not-allowed"
                    >
                      <ArrowPathIcon v-if="isSaving" class="h-4 w-4 mr-2 animate-spin" />
                      {{ isSaving ? 'Saving...' : (isEditMode ? 'Update Group' : 'Create Group') }}
                    </button>
                  </div>
                </form>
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
          <div class="fixed inset-0 bg-black/30" />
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
              <DialogPanel class="w-full max-w-md transform overflow-hidden rounded-2xl card p-6 text-left align-middle shadow-xl transition-all">
                <div class="flex items-start space-x-3">
                  <div class="flex-shrink-0">
                    <div class="flex h-12 w-12 items-center justify-center rounded-full bg-primary-100 dark:bg-primary-900/30">
                      <ExclamationTriangleIcon class="h-6 w-6 text-primary-600 dark:text-primary-400" />
                    </div>
                  </div>
                  <div class="flex-1">
                    <DialogTitle as="h3" class="text-lg font-semibold leading-6 text-text">
                      Delete Agent Group
                    </DialogTitle>
                    <div class="mt-2">
                      <p class="text-sm text-text">
                        Are you sure you want to delete the group <span class="font-semibold">"{{ groupToDelete?.group_name }}"</span>?
                      </p>
                      <p class="mt-2 text-sm text-text-secondary">
                        This action cannot be undone. All route assignments to this group will remain but will no longer affect any agents.
                      </p>
                    </div>
                  </div>
                </div>

                <div class="mt-6 flex justify-end space-x-3">
                  <button
                    type="button"
                    @click="cancelDelete"
                    class="inline-flex items-center px-4 py-2 text-sm font-medium text-text bg-surface border border-border rounded-lg hover:bg-surface-tertiary focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500"
                  >
                    Cancel
                  </button>
                  <button
                    type="button"
                    @click="handleDelete"
                    class="inline-flex items-center px-4 py-2 text-sm font-medium text-white bg-error-600 border border-transparent rounded-lg hover:bg-error-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-error-500"
                  >
                    <TrashIcon class="h-4 w-4 mr-2" />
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
import { PlusIcon, ArrowPathIcon, PencilIcon, TrashIcon, GlobeAltIcon, MapIcon, ServerIcon, ArrowsRightLeftIcon, ChevronDownIcon, CheckIcon, ExclamationTriangleIcon, Square3Stack3DIcon, CircleStackIcon, UserGroupIcon, ChartBarIcon } from '@heroicons/vue/24/outline'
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

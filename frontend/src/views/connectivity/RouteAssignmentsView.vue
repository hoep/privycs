<template>
  <div class="min-h-screen bg-gray-50 dark:bg-gray-900">
    <!-- Page Header -->
    <div class="bg-white dark:bg-gray-900 border-b border-gray-200 dark:border-gray-700">
      <div class="max-w-7xl mx-auto px-6 py-6">
        <div class="flex items-center justify-between">
          <div>
            <h1 class="text-2xl font-bold text-gray-900 dark:text-white">Route Assignments</h1>
            <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">
              Manage which route templates are assigned to agents and groups
            </p>
          </div>
          <button
            @click="openCreateModal"
            class="inline-flex items-center px-4 py-2 border border-transparent rounded-lg text-sm font-medium text-white bg-blue-600 hover:bg-blue-700"
          >
            <PlusIcon class="h-5 w-5 mr-2" />
            Create Assignment
          </button>
        </div>
      </div>
    </div>

    <!-- Sub Navigation -->
    <div class="bg-white dark:bg-gray-900 border-b border-gray-200 dark:border-gray-700">
      <div class="max-w-7xl mx-auto px-6">
        <nav class="flex space-x-8">
          <router-link to="/connectivity/networks" class="flex items-center space-x-2 py-4 px-1 border-b-2 border-transparent text-gray-500 dark:text-gray-400 hover:text-gray-700 dark:hover:text-gray-300">
            <GlobeAltIcon class="h-5 w-5" />
            <span class="font-medium text-sm">Networks</span>
          </router-link>
          <router-link to="/connectivity/templates" class="flex items-center space-x-2 py-4 px-1 border-b-2 border-transparent text-gray-500 dark:text-gray-400 hover:text-gray-700 dark:hover:text-gray-300">
            <MapIcon class="h-5 w-5" />
            <span class="font-medium text-sm">Route Templates</span>
          </router-link>
          <router-link to="/connectivity/groups" class="flex items-center space-x-2 py-4 px-1 border-b-2 border-transparent text-gray-500 dark:text-gray-400 hover:text-gray-700 dark:hover:text-gray-300">
            <ServerIcon class="h-5 w-5" />
            <span class="font-medium text-sm">Agent Groups</span>
          </router-link>
          <router-link to="/connectivity/assignments" class="flex items-center space-x-2 py-4 px-1 border-b-2 border-blue-500 text-blue-600 dark:text-blue-400">
            <ArrowsRightLeftIcon class="h-5 w-5" />
            <span class="font-medium text-sm">Assignments</span>
          </router-link>
        </nav>
      </div>
    </div>

    <!-- Main Content -->
    <div class="max-w-7xl mx-auto px-6 py-8">
      <!-- Filters -->
      <div class="bg-white dark:bg-gray-800 rounded-lg shadow-sm border border-gray-200 dark:border-gray-700 p-4 mb-6">
        <div class="grid grid-cols-3 gap-4">
          <div>
            <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-1">Filter by Target</label>
            <select v-model="filters.targetType" class="w-full px-3 py-2 border border-gray-300 dark:border-gray-600 rounded-lg bg-white dark:bg-gray-700 text-gray-900 dark:text-white">
              <option value="">All Targets</option>
              <option value="agent">Agents</option>
              <option value="agent_group">Agent Groups</option>
              <option value="interface">Interfaces</option>
            </select>
          </div>
          <div>
            <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-1">Filter by Status</label>
            <select v-model="filters.enabled" class="w-full px-3 py-2 border border-gray-300 dark:border-gray-600 rounded-lg bg-white dark:bg-gray-700 text-gray-900 dark:text-white">
              <option value="">All</option>
              <option value="true">Enabled</option>
              <option value="false">Disabled</option>
            </select>
          </div>
          <div class="flex items-end">
            <button @click="applyFilters" class="w-full px-4 py-2 bg-blue-600 text-white rounded-lg hover:bg-blue-700">
              Apply Filters
            </button>
          </div>
        </div>
      </div>

      <!-- Assignments Table -->
      <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700">
        <div class="p-6 border-b border-gray-200 dark:border-gray-700">
          <div class="flex items-center justify-between">
            <div>
              <h3 class="text-lg font-semibold text-gray-900 dark:text-white">Assignments</h3>
              <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">{{ assignments.length }} assignment(s)</p>
            </div>
            <button @click="loadAssignments" :disabled="loading" class="inline-flex items-center px-3 py-2 border border-gray-300 dark:border-gray-600 rounded-lg text-sm font-medium text-gray-700 dark:text-gray-300 bg-white dark:bg-gray-700 hover:bg-gray-50 dark:hover:bg-gray-600 disabled:opacity-50">
              <ArrowPathIcon :class="['h-4 w-4 mr-2', loading ? 'animate-spin' : '']" />
              Refresh
            </button>
          </div>
        </div>

        <!-- Loading -->
        <div v-if="loading" class="p-12 text-center">
          <div class="animate-spin rounded-full h-12 w-12 border-b-2 border-blue-600 mx-auto"></div>
          <p class="mt-4 text-gray-500 dark:text-gray-400">Loading assignments...</p>
        </div>

        <!-- Empty State -->
        <div v-else-if="assignments.length === 0" class="p-12 text-center">
          <ArrowsRightLeftIcon class="mx-auto h-12 w-12 text-gray-400" />
          <h3 class="mt-2 text-sm font-semibold text-gray-900 dark:text-white">No route assignments</h3>
          <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">Assign route templates to agents or groups.</p>
          <div class="mt-6">
            <button @click="openCreateModal" class="inline-flex items-center px-4 py-2 border border-transparent rounded-lg text-sm font-medium text-white bg-blue-600 hover:bg-blue-700">
              <PlusIcon class="h-4 w-4 mr-2" />
              Create First Assignment
            </button>
          </div>
        </div>

        <!-- Assignments Table -->
        <div v-else class="overflow-x-auto">
          <table class="min-w-full divide-y divide-gray-200 dark:divide-gray-700">
            <thead class="bg-gray-50 dark:bg-gray-900/50">
              <tr>
                <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase">Route Template</th>
                <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase">Target Type</th>
                <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase">Target</th>
                <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase">Overrides</th>
                <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase">Status</th>
                <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase">Created</th>
                <th class="px-6 py-3 text-right text-xs font-medium text-gray-500 dark:text-gray-400 uppercase">Actions</th>
              </tr>
            </thead>
            <tbody class="bg-white dark:bg-gray-800 divide-y divide-gray-200 dark:divide-gray-700">
              <tr v-for="assignment in assignments" :key="assignment.id" class="hover:bg-gray-50 dark:hover:bg-gray-700/50 transition-colors">
                <td class="px-6 py-4 whitespace-nowrap">
                  <div class="text-sm font-medium text-gray-900 dark:text-white">{{ assignment.template_name }}</div>
                  <div class="text-xs text-gray-500 dark:text-gray-400">{{ assignment.destination_cidr }}</div>
                </td>
                <td class="px-6 py-4 whitespace-nowrap">
                  <span :class="[
                    'inline-flex items-center px-2.5 py-0.5 rounded-md text-xs font-medium',
                    assignment.target_type === 'agent' ? 'bg-blue-100 text-blue-800 dark:bg-blue-900/30 dark:text-blue-300' :
                    assignment.target_type === 'agent_group' ? 'bg-purple-100 text-purple-800 dark:bg-purple-900/30 dark:text-purple-300' :
                    'bg-green-100 text-green-800 dark:bg-green-900/30 dark:text-green-300'
                  ]">
                    {{ assignment.target_type }}
                  </span>
                </td>
                <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-700 dark:text-gray-300">
                  {{ assignment.target_name }}
                </td>
                <td class="px-6 py-4 whitespace-nowrap">
                  <span v-if="assignment.has_overrides" class="text-xs text-amber-600 dark:text-amber-400">
                    Has overrides
                  </span>
                  <span v-else class="text-xs text-gray-400">-</span>
                </td>
                <td class="px-6 py-4 whitespace-nowrap">
                  <span :class="[
                    'inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium',
                    assignment.enabled ? 'bg-green-100 text-green-800 dark:bg-green-900/30 dark:text-green-300' : 'bg-gray-100 text-gray-800 dark:bg-gray-900/30 dark:text-gray-300'
                  ]">
                    <span :class="['w-1.5 h-1.5 rounded-full mr-1.5', assignment.enabled ? 'bg-green-500' : 'bg-gray-400']"></span>
                    {{ assignment.enabled ? 'Enabled' : 'Disabled' }}
                  </span>
                </td>
                <td class="px-6 py-4 whitespace-nowrap text-xs text-gray-500 dark:text-gray-400">
                  {{ formatDate(assignment.created_at) }}
                </td>
                <td class="px-6 py-4 whitespace-nowrap text-right text-sm font-medium space-x-2">
                  <button @click="toggleAssignment(assignment.id, !assignment.enabled)" :class="assignment.enabled ? 'text-amber-600 hover:text-amber-900' : 'text-green-600 hover:text-green-900'">
                    <span v-if="assignment.enabled">Disable</span>
                    <span v-else>Enable</span>
                  </button>
                  <button @click="deleteAssignment(assignment.id)" class="text-red-600 hover:text-red-900 dark:text-red-400">
                    <TrashIcon class="h-5 w-5" />
                  </button>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { PlusIcon, ArrowPathIcon, TrashIcon, GlobeAltIcon, MapIcon, ServerIcon, ArrowsRightLeftIcon } from '@heroicons/vue/24/outline'

interface RouteAssignment {
  id: string
  template_name: string
  destination_cidr: string
  target_type: 'agent' | 'agent_group' | 'interface'
  target_name: string
  has_overrides: boolean
  enabled: boolean
  created_at: string
}

const assignments = ref<RouteAssignment[]>([])
const loading = ref(false)
const filters = ref({
  targetType: '',
  enabled: ''
})

async function loadAssignments() {
  loading.value = true
  try {
    // TODO: API call
    assignments.value = []
  } catch (error) {
    console.error('Failed to load assignments:', error)
  } finally {
    loading.value = false
  }
}

function applyFilters() {
  loadAssignments()
}

function openCreateModal() {
  alert('Create assignment modal - TODO')
}

async function toggleAssignment(id: string, enabled: boolean) {
  // TODO: API call
  await loadAssignments()
}

async function deleteAssignment(id: string) {
  if (!confirm('Delete this assignment?')) return
  // TODO: API call
  await loadAssignments()
}

function formatDate(date: string): string {
  return new Date(date).toLocaleDateString()
}

onMounted(loadAssignments)
</script>

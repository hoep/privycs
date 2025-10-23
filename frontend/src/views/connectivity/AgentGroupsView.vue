<template>
  <div class="min-h-screen bg-gray-50 dark:bg-gray-900">
    <!-- Page Header -->
    <div class="bg-white dark:bg-gray-900 border-b border-gray-200 dark:border-gray-700">
      <div class="max-w-7xl mx-auto px-6 py-6">
        <div class="flex items-center justify-between">
          <div>
            <h1 class="text-2xl font-bold text-gray-900 dark:text-white">Agent Groups</h1>
            <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">
              Organize agents into groups for bulk route assignments
            </p>
          </div>
          <button
            @click="openCreateModal"
            class="inline-flex items-center px-4 py-2 border border-transparent rounded-lg text-sm font-medium text-white bg-blue-600 hover:bg-blue-700"
          >
            <PlusIcon class="h-5 w-5 mr-2" />
            Create Group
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
          <router-link to="/connectivity/groups" class="flex items-center space-x-2 py-4 px-1 border-b-2 border-blue-500 text-blue-600 dark:text-blue-400">
            <ServerIcon class="h-5 w-5" />
            <span class="font-medium text-sm">Agent Groups</span>
          </router-link>
          <router-link to="/connectivity/assignments" class="flex items-center space-x-2 py-4 px-1 border-b-2 border-transparent text-gray-500 dark:text-gray-400 hover:text-gray-700 dark:hover:text-gray-300">
            <ArrowsRightLeftIcon class="h-5 w-5" />
            <span class="font-medium text-sm">Assignments</span>
          </router-link>
        </nav>
      </div>
    </div>

    <!-- Main Content -->
    <div class="max-w-7xl mx-auto px-6 py-8">
      <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700">
        <div class="p-6 border-b border-gray-200 dark:border-gray-700">
          <div class="flex items-center justify-between">
            <div>
              <h3 class="text-lg font-semibold text-gray-900 dark:text-white">Groups</h3>
              <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">{{ groups.length }} group(s)</p>
            </div>
            <button @click="loadGroups" :disabled="loading" class="inline-flex items-center px-3 py-2 border border-gray-300 dark:border-gray-600 rounded-lg text-sm font-medium text-gray-700 dark:text-gray-300 bg-white dark:bg-gray-700 hover:bg-gray-50 dark:hover:bg-gray-600 disabled:opacity-50">
              <ArrowPathIcon :class="['h-4 w-4 mr-2', loading ? 'animate-spin' : '']" />
              Refresh
            </button>
          </div>
        </div>

        <!-- Loading -->
        <div v-if="loading" class="p-12 text-center">
          <div class="animate-spin rounded-full h-12 w-12 border-b-2 border-blue-600 mx-auto"></div>
          <p class="mt-4 text-gray-500 dark:text-gray-400">Loading groups...</p>
        </div>

        <!-- Empty State -->
        <div v-else-if="groups.length === 0" class="p-12 text-center">
          <ServerIcon class="mx-auto h-12 w-12 text-gray-400" />
          <h3 class="mt-2 text-sm font-semibold text-gray-900 dark:text-white">No agent groups</h3>
          <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">Create groups to organize agents for bulk assignments.</p>
          <div class="mt-6">
            <button @click="openCreateModal" class="inline-flex items-center px-4 py-2 border border-transparent rounded-lg text-sm font-medium text-white bg-blue-600 hover:bg-blue-700">
              <PlusIcon class="h-4 w-4 mr-2" />
              Create First Group
            </button>
          </div>
        </div>

        <!-- Groups Table -->
        <div v-else class="overflow-x-auto">
          <table class="min-w-full divide-y divide-gray-200 dark:divide-gray-700">
            <thead class="bg-gray-50 dark:bg-gray-900/50">
              <tr>
                <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase">Group Name</th>
                <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase">Description</th>
                <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase">Agents</th>
                <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase">Assignments</th>
                <th class="px-6 py-3 text-right text-xs font-medium text-gray-500 dark:text-gray-400 uppercase">Actions</th>
              </tr>
            </thead>
            <tbody class="bg-white dark:bg-gray-800 divide-y divide-gray-200 dark:divide-gray-700">
              <tr v-for="group in groups" :key="group.id" class="hover:bg-gray-50 dark:hover:bg-gray-700/50 transition-colors">
                <td class="px-6 py-4 whitespace-nowrap">
                  <div class="text-sm font-medium text-gray-900 dark:text-white">{{ group.group_name }}</div>
                </td>
                <td class="px-6 py-4">
                  <div class="text-sm text-gray-700 dark:text-gray-300">{{ group.description || '-' }}</div>
                </td>
                <td class="px-6 py-4 whitespace-nowrap">
                  <span class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium bg-blue-100 text-blue-800 dark:bg-blue-900/30 dark:text-blue-300">
                    {{ group.member_count || 0 }} agents
                  </span>
                </td>
                <td class="px-6 py-4 whitespace-nowrap">
                  <span class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium bg-gray-100 text-gray-800 dark:bg-gray-900/30 dark:text-gray-300">
                    {{ group.assignment_count || 0 }} routes
                  </span>
                </td>
                <td class="px-6 py-4 whitespace-nowrap text-right text-sm font-medium space-x-2">
                  <button @click="openEditModal(group)" class="text-blue-600 hover:text-blue-900 dark:text-blue-400">
                    <PencilIcon class="h-5 w-5" />
                  </button>
                  <button @click="deleteGroup(group.id)" class="text-red-600 hover:text-red-900 dark:text-red-400">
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
import { PlusIcon, ArrowPathIcon, PencilIcon, TrashIcon, GlobeAltIcon, MapIcon, ServerIcon, ArrowsRightLeftIcon } from '@heroicons/vue/24/outline'

interface AgentGroup {
  id: string
  group_name: string
  description: string | null
  member_count: number
  assignment_count: number
}

const groups = ref<AgentGroup[]>([])
const loading = ref(false)

async function loadGroups() {
  loading.value = true
  try {
    // TODO: API call
    groups.value = []
  } catch (error) {
    console.error('Failed to load groups:', error)
  } finally {
    loading.value = false
  }
}

function openCreateModal() {
  alert('Create group modal - TODO')
}

function openEditModal(group: AgentGroup) {
  alert(`Edit ${group.group_name} - TODO`)
}

async function deleteGroup(groupId: string) {
  if (!confirm('Delete this group?')) return
  // TODO: API call
  await loadGroups()
}

onMounted(loadGroups)
</script>

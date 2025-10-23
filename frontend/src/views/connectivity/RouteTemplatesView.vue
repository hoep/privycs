<template>
  <div class="min-h-screen bg-gray-50 dark:bg-gray-900">
    <!-- Page Header -->
    <div class="bg-white dark:bg-gray-900 border-b border-gray-200 dark:border-gray-700">
      <div class="max-w-7xl mx-auto px-6 py-6">
        <div class="flex items-center justify-between">
          <div>
            <h1 class="text-2xl font-bold text-gray-900 dark:text-white">Route Templates</h1>
            <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">
              Define reusable route templates and assign them to agents or groups
            </p>
          </div>
          <button
            @click="openCreateModal"
            class="inline-flex items-center px-4 py-2 border border-transparent rounded-lg text-sm font-medium text-white bg-blue-600 hover:bg-blue-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-blue-500"
          >
            <PlusIcon class="h-5 w-5 mr-2" />
            Create Template
          </button>
        </div>
      </div>
    </div>

    <!-- Sub Navigation Tabs -->
    <div class="bg-white dark:bg-gray-900 border-b border-gray-200 dark:border-gray-700">
      <div class="max-w-7xl mx-auto px-6">
        <nav class="flex space-x-8">
          <router-link
            to="/connectivity/networks"
            class="flex items-center space-x-2 py-4 px-1 border-b-2 transition-colors border-transparent text-gray-500 dark:text-gray-400 hover:text-gray-700 dark:hover:text-gray-300 hover:border-gray-300"
          >
            <GlobeAltIcon class="h-5 w-5" />
            <span class="font-medium text-sm">Networks</span>
          </router-link>
          <router-link
            to="/connectivity/templates"
            class="flex items-center space-x-2 py-4 px-1 border-b-2 transition-colors border-blue-500 text-blue-600 dark:text-blue-400"
          >
            <MapIcon class="h-5 w-5" />
            <span class="font-medium text-sm">Route Templates</span>
          </router-link>
          <router-link
            to="/connectivity/groups"
            class="flex items-center space-x-2 py-4 px-1 border-b-2 transition-colors border-transparent text-gray-500 dark:text-gray-400 hover:text-gray-700 dark:hover:text-gray-300 hover:border-gray-300"
          >
            <ServerIcon class="h-5 w-5" />
            <span class="font-medium text-sm">Agent Groups</span>
          </router-link>
          <router-link
            to="/connectivity/assignments"
            class="flex items-center space-x-2 py-4 px-1 border-b-2 transition-colors border-transparent text-gray-500 dark:text-gray-400 hover:text-gray-700 dark:hover:text-gray-300 hover:border-gray-300"
          >
            <ArrowsRightLeftIcon class="h-5 w-5" />
            <span class="font-medium text-sm">Assignments</span>
          </router-link>
        </nav>
      </div>
    </div>

    <!-- Main Content -->
    <div class="max-w-7xl mx-auto px-6 py-8">
      <!-- Route Templates Table -->
      <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700">
        <div class="p-6 border-b border-gray-200 dark:border-gray-700">
          <div class="flex items-center justify-between">
            <div>
              <h3 class="text-lg font-semibold text-gray-900 dark:text-white">Templates</h3>
              <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">
                {{ templates.length }} template(s) defined
              </p>
            </div>
            <button
              @click="loadTemplates"
              :disabled="loading"
              class="inline-flex items-center px-3 py-2 border border-gray-300 dark:border-gray-600 rounded-lg text-sm font-medium text-gray-700 dark:text-gray-300 bg-white dark:bg-gray-700 hover:bg-gray-50 dark:hover:bg-gray-600 disabled:opacity-50"
            >
              <ArrowPathIcon :class="['h-4 w-4 mr-2', loading ? 'animate-spin' : '']" />
              Refresh
            </button>
          </div>
        </div>

        <!-- Loading State -->
        <div v-if="loading" class="p-12 text-center">
          <div class="animate-spin rounded-full h-12 w-12 border-b-2 border-blue-600 mx-auto"></div>
          <p class="mt-4 text-gray-500 dark:text-gray-400">Loading templates...</p>
        </div>

        <!-- Empty State -->
        <div v-else-if="templates.length === 0" class="p-12 text-center">
          <MapIcon class="mx-auto h-12 w-12 text-gray-400" />
          <h3 class="mt-2 text-sm font-semibold text-gray-900 dark:text-white">No route templates</h3>
          <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">
            Get started by creating your first route template.
          </p>
          <div class="mt-6">
            <button
              @click="openCreateModal"
              class="inline-flex items-center px-4 py-2 border border-transparent rounded-lg text-sm font-medium text-white bg-blue-600 hover:bg-blue-700"
            >
              <PlusIcon class="h-4 w-4 mr-2" />
              Create First Template
            </button>
          </div>
        </div>

        <!-- Templates Table -->
        <div v-else class="overflow-x-auto">
          <table class="min-w-full divide-y divide-gray-200 dark:divide-gray-700">
            <thead class="bg-gray-50 dark:bg-gray-900/50">
              <tr>
                <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">
                  Template Name
                </th>
                <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">
                  Destination
                </th>
                <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">
                  Gateway
                </th>
                <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">
                  Interface
                </th>
                <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">
                  Metric
                </th>
                <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">
                  Network
                </th>
                <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">
                  Assignments
                </th>
                <th scope="col" class="px-6 py-3 text-right text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">
                  Actions
                </th>
              </tr>
            </thead>
            <tbody class="bg-white dark:bg-gray-800 divide-y divide-gray-200 dark:divide-gray-700">
              <tr
                v-for="template in templates"
                :key="template.id"
                class="hover:bg-gray-50 dark:hover:bg-gray-700/50 transition-colors"
              >
                <td class="px-6 py-4 whitespace-nowrap">
                  <div class="text-sm font-medium text-gray-900 dark:text-white">
                    {{ template.template_name }}
                  </div>
                  <div v-if="template.description" class="text-xs text-gray-500 dark:text-gray-400">
                    {{ template.description }}
                  </div>
                </td>
                <td class="px-6 py-4 whitespace-nowrap">
                  <code class="text-sm font-mono text-gray-900 dark:text-white">
                    {{ template.destination_cidr }}
                  </code>
                </td>
                <td class="px-6 py-4 whitespace-nowrap">
                  <code v-if="template.gateway" class="text-sm font-mono text-gray-700 dark:text-gray-300">
                    {{ template.gateway }}
                  </code>
                  <span v-else class="text-sm text-gray-400 italic">N/A</span>
                </td>
                <td class="px-6 py-4 whitespace-nowrap">
                  <span v-if="template.interface_name" class="inline-flex items-center px-2.5 py-0.5 rounded-md text-xs font-medium bg-blue-100 text-blue-800 dark:bg-blue-900/30 dark:text-blue-300">
                    {{ template.interface_name }}
                  </span>
                  <span v-else class="text-sm text-gray-400 italic">N/A</span>
                </td>
                <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-700 dark:text-gray-300">
                  {{ template.metric || '-' }}
                </td>
                <td class="px-6 py-4 whitespace-nowrap">
                  <span v-if="template.network_name" class="text-sm text-gray-700 dark:text-gray-300">
                    {{ template.network_name }}
                  </span>
                  <span v-else class="text-sm text-gray-400 italic">-</span>
                </td>
                <td class="px-6 py-4 whitespace-nowrap">
                  <span class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium bg-gray-100 text-gray-800 dark:bg-gray-900/30 dark:text-gray-300">
                    {{ template.assignment_count || 0 }} assignments
                  </span>
                </td>
                <td class="px-6 py-4 whitespace-nowrap text-right text-sm font-medium space-x-2">
                  <button
                    @click="openEditModal(template)"
                    class="text-blue-600 hover:text-blue-900 dark:text-blue-400 dark:hover:text-blue-300"
                  >
                    <PencilIcon class="h-5 w-5" />
                  </button>
                  <button
                    @click="deleteTemplate(template.id)"
                    class="text-red-600 hover:text-red-900 dark:text-red-400 dark:hover:text-red-300"
                  >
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
import {
  MapIcon,
  PlusIcon,
  ArrowPathIcon,
  PencilIcon,
  TrashIcon,
  GlobeAltIcon,
  ServerIcon,
  ArrowsRightLeftIcon
} from '@heroicons/vue/24/outline'

interface RouteTemplate {
  id: string
  template_name: string
  description: string | null
  destination_cidr: string
  gateway: string | null
  interface_name: string | null
  metric: number | null
  network_id: string | null
  network_name: string | null
  assignment_count: number
}

const templates = ref<RouteTemplate[]>([])
const loading = ref(false)

async function loadTemplates() {
  loading.value = true
  try {
    // TODO: API call
    templates.value = []
  } catch (error) {
    console.error('Failed to load templates:', error)
  } finally {
    loading.value = false
  }
}

function openCreateModal() {
  alert('Create modal - TODO')
}

function openEditModal(template: RouteTemplate) {
  alert(`Edit ${template.template_name} - TODO`)
}

async function deleteTemplate(templateId: string) {
  if (!confirm('Delete this template?')) return
  // TODO: API call
  await loadTemplates()
}

onMounted(loadTemplates)
</script>

<template>
  <div class="min-h-screen bg-surface-secondary">
    <!-- Header -->
    <div class="bg-surface border-b border-border">
      <div class="max-w-7xl mx-auto px-6 py-6">
        <div class="flex items-center justify-between">
          <div class="flex items-center space-x-3">
            <div class="w-10 h-10 bg-primary-600 rounded-lg flex items-center justify-center">
              <LinkIcon class="w-6 h-6 text-white" />
            </div>
            <div>
              <h1 class="text-2xl font-semibold text-text">Site-to-Site Links</h1>
              <p class="text-sm text-text-secondary">Quick WireGuard tunnels between agents</p>
            </div>
          </div>
          <button @click="showWizard = true"
            class="inline-flex items-center px-4 py-2 bg-primary-600 text-white rounded-lg text-sm font-medium hover:bg-primary-700 transition-colors shadow-sm">
            <PlusIcon class="h-4 w-4 mr-2" />
            New Link
          </button>
        </div>
      </div>
    </div>

    <div class="max-w-7xl mx-auto px-6 py-8">
      <!-- Loading -->
      <div v-if="loading" class="flex items-center justify-center py-12">
        <div class="animate-spin rounded-full h-12 w-12 border-b-2 border-primary-600"></div>
      </div>

      <!-- Empty State -->
      <div v-else-if="links.length === 0" class="text-center py-16">
        <LinkIcon class="h-16 w-16 text-text-tertiary mx-auto mb-4" />
        <h3 class="text-lg font-semibold text-text mb-2">No site-to-site links</h3>
        <p class="text-sm text-text-secondary mb-6">Connect two agents with a WireGuard tunnel in seconds.</p>
        <button @click="showWizard = true"
          class="inline-flex items-center px-4 py-2 bg-primary-600 text-white rounded-lg text-sm font-medium hover:bg-primary-700 transition-colors">
          <PlusIcon class="h-4 w-4 mr-2" />
          Create First Link
        </button>
      </div>

      <!-- Links Table -->
      <div v-else class="card rounded-xl shadow-sm">
        <div class="px-6 py-4 border-b border-border flex items-center justify-between">
          <h3 class="text-lg font-semibold text-text">Active Links</h3>
          <button @click="fetchLinks"
            class="inline-flex items-center px-3 py-1.5 card border border-border rounded-lg text-xs font-medium text-text hover:bg-surface-tertiary transition-colors">
            <ArrowPathIcon :class="['h-3.5 w-3.5 mr-1.5', refreshing && 'animate-spin']" />
            Refresh
          </button>
        </div>
        <div class="overflow-x-auto">
          <table class="min-w-full divide-y divide-border">
            <thead class="bg-surface-secondary">
              <tr>
                <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">Link</th>
                <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">Site A</th>
                <th class="px-6 py-3 text-center text-xs font-medium text-text-secondary uppercase tracking-wider">Status</th>
                <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">Site B</th>
                <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">Created</th>
                <th class="px-6 py-3 text-right text-xs font-medium text-text-secondary uppercase tracking-wider">Actions</th>
              </tr>
            </thead>
            <tbody class="divide-y divide-border">
              <tr v-for="link in links" :key="link.id" class="hover:bg-surface-hover transition-colors">
                <td class="px-6 py-4">
                  <div class="text-sm font-medium text-text">{{ link.link_name }}</div>
                </td>
                <td class="px-6 py-4">
                  <div class="text-sm font-medium text-text">{{ link.site_a_hostname }}</div>
                  <div class="text-xs text-text-secondary font-mono">{{ link.site_a_subnet }}</div>
                </td>
                <td class="px-6 py-4 text-center">
                  <span :class="[
                    'inline-flex items-center space-x-1.5 rounded-full px-2.5 py-0.5 text-xs font-medium',
                    link.status === 'connected' ? 'bg-success-50 text-success-700 dark:bg-success-900/20 dark:text-success-300' :
                    link.status === 'deploying' ? 'bg-primary-50 text-primary-700 dark:bg-primary-900/20 dark:text-primary-300' :
                    link.status === 'error' ? 'bg-error-50 text-error-700 dark:bg-error-900/20 dark:text-error-300' :
                    'bg-surface-tertiary text-text-secondary'
                  ]">
                    <span :class="[
                      'w-1.5 h-1.5 rounded-full',
                      link.status === 'connected' ? 'bg-success-500 animate-pulse' :
                      link.status === 'deploying' ? 'bg-primary-500 animate-pulse' :
                      link.status === 'error' ? 'bg-error-500' : 'bg-text-tertiary'
                    ]"></span>
                    <span>{{ link.status }}</span>
                  </span>
                </td>
                <td class="px-6 py-4">
                  <div class="text-sm font-medium text-text">{{ link.site_b_hostname }}</div>
                  <div class="text-xs text-text-secondary font-mono">{{ link.site_b_subnet }}</div>
                </td>
                <td class="px-6 py-4 text-sm text-text-secondary">{{ formatTime(link.created_at) }}</td>
                <td class="px-6 py-4 whitespace-nowrap text-sm font-medium text-right space-x-3">
                  <button @click="confirmDelete(link)"
                    class="inline-flex items-center text-error-600 hover:text-error-900 dark:text-error-400 dark:hover:text-error-300 transition-colors"
                    title="Delete link">
                    <TrashIcon class="h-4 w-4" />
                  </button>
                </td>
              </tr>
            </tbody>
          </table>
          <div class="px-6 py-4 bg-surface-secondary border-t border-border">
            <div class="flex items-center justify-between">
              <span class="text-sm text-text-secondary">
                {{ links.length }} item(s)
              </span>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- Wizard Modal -->
    <SiteToSiteLinkWizard
      :is-open="showWizard"
      @close="showWizard = false"
      @created="onLinkCreated"
    />
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import {
  LinkIcon,
  PlusIcon,
  ArrowPathIcon,
  TrashIcon
} from '@heroicons/vue/24/outline'
import SiteToSiteLinkWizard from '@/components/connectivity/SiteToSiteLinkWizard.vue'
import { listLinks, deleteLink, type SiteToSiteLink } from '@/services/siteToSiteApi'

const links = ref<SiteToSiteLink[]>([])
const loading = ref(true)
const refreshing = ref(false)
const showWizard = ref(false)

const formatTime = (t: string) => {
  if (!t) return '-'
  return new Date(t).toLocaleString()
}

const fetchLinks = async () => {
  refreshing.value = true
  try {
    links.value = await listLinks()
  } catch (err) {
    console.error('Failed to load links:', err)
  } finally {
    loading.value = false
    refreshing.value = false
  }
}

const onLinkCreated = () => {
  setTimeout(fetchLinks, 1000)
}

const confirmDelete = async (link: SiteToSiteLink) => {
  if (confirm(`Delete site-to-site link "${link.link_name}"? This will remove interfaces on both agents.`)) {
    try {
      await deleteLink(link.id)
      await fetchLinks()
    } catch (err: any) {
      console.error('Failed to delete link:', err)
    }
  }
}

onMounted(fetchLinks)
</script>

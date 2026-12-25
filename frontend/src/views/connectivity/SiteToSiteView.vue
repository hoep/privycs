<template>
  <div class="min-h-screen">
    <!-- Header -->
    <div class="pt-2">
      <div class="py-6">
        <div class="flex items-center justify-between">
          <div class="flex items-center space-x-3">
            <div class="w-10 h-10 bg-primary-600 rounded-lg flex items-center justify-center">
              <LinkIcon class="w-6 h-6 text-white" />
            </div>
            <div>
              <span class="ekg">// SITE-TO-SITE LINKS</span>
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

    <div class="py-8">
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
                <th @click="toggleSort('link_name')" class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider cursor-pointer hover:text-text select-none">
                  Link
                  <span v-if="s2sSortField === 'link_name'">{{ s2sSortDirection === 'asc' ? ' ↑' : ' ↓' }}</span>
                </th>
                <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">Site A</th>
                <th @click="toggleSort('status')" class="px-6 py-3 text-center text-xs font-medium text-text-secondary uppercase tracking-wider cursor-pointer hover:text-text select-none">
                  Status
                  <span v-if="s2sSortField === 'status'">{{ s2sSortDirection === 'asc' ? ' ↑' : ' ↓' }}</span>
                </th>
                <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">Site B</th>
                <th @click="toggleSort('created_at')" class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider cursor-pointer hover:text-text select-none">
                  Created
                  <span v-if="s2sSortField === 'created_at'">{{ s2sSortDirection === 'asc' ? ' ↑' : ' ↓' }}</span>
                </th>
                <th class="px-6 py-3 text-right text-xs font-medium text-text-secondary uppercase tracking-wider">Actions</th>
              </tr>
            </thead>
            <tbody class="divide-y divide-border">
              <tr v-for="link in paginatedLinks" :key="link.id" class="hover:bg-surface-hover transition-colors">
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
                  <AppTooltip text="Delete link">
                  <button @click="confirmDelete(link)"
                    class="inline-flex items-center text-error-600 hover:text-error-900 dark:text-error-400 dark:hover:text-error-300 transition-colors"
                   >
                    <TrashIcon class="h-4 w-4" />
                  </button>
                  </AppTooltip>
                </td>
              </tr>
            </tbody>
          </table>
          <div class="px-6 py-4 border-t border-border flex items-center justify-between">
            <p class="text-sm text-text-secondary">
              Showing {{ ((s2sCurrentPage - 1) * s2sPageSize) + 1 }} to {{ Math.min(s2sCurrentPage * s2sPageSize, sortedLinks.length) }} of {{ sortedLinks.length }} link(s)
            </p>
            <div v-if="s2sTotalPages > 1" class="flex items-center space-x-2">
              <button @click="s2sCurrentPage = Math.max(1, s2sCurrentPage - 1)" :disabled="s2sCurrentPage <= 1"
                class="px-3 py-1 text-sm font-medium rounded-md bg-surface border border-border text-text hover:bg-surface-tertiary disabled:opacity-50 disabled:cursor-not-allowed">Previous</button>
              <button @click="s2sCurrentPage = Math.min(s2sTotalPages, s2sCurrentPage + 1)" :disabled="s2sCurrentPage >= s2sTotalPages"
                class="px-3 py-1 text-sm font-medium rounded-md bg-surface border border-border text-text hover:bg-surface-tertiary disabled:opacity-50 disabled:cursor-not-allowed">Next</button>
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

    <ConfirmationModal
      :is-open="deleteConfirmOpen"
      title="Delete site-to-site link"
      :message="`Delete site-to-site link &quot;${deleteTarget?.link_name || ''}&quot;? This will remove interfaces on both agents.`"
      confirm-text="Delete"
      variant="danger"
      @confirm="executeDelete"
      @cancel="deleteConfirmOpen = false"
    />
  </div>
</template>

<script setup lang="ts">
import { tr } from '@/i18n'
import { showDateTime } from '@/utils/dateTime'
import { ref, computed, onMounted } from 'vue'
import {
  LinkIcon,
  PlusIcon,
  ArrowPathIcon,
  TrashIcon
} from '@heroicons/vue/24/outline'
import SiteToSiteLinkWizard from '@/components/connectivity/SiteToSiteLinkWizard.vue'
import { listLinks, deleteLink, type SiteToSiteLink } from '@/services/siteToSiteApi'
import ConfirmationModal from '@/components/ui/ConfirmationModal.vue'
import AppTooltip from '@/components/ui/AppTooltip.vue'
import { useToast } from '@/composables/useToast'
import { useDialog } from '@/composables/useDialog'
import { apiErrorText } from '@/utils/apiErrorText'

const { showToast } = useToast()
const { showConfirm } = useDialog()

const links = ref<SiteToSiteLink[]>([])
const loading = ref(true)
const refreshing = ref(false)
const showWizard = ref(false)

const s2sPageSize = 20
const s2sCurrentPage = ref(1)
const s2sSortField = ref<'link_name' | 'status' | 'created_at'>('link_name')
const s2sSortDirection = ref<'asc' | 'desc'>('asc')

const sortedLinks = computed(() => {
  return [...links.value].sort((a, b) => {
    const field = s2sSortField.value
    const aVal = (a[field] ?? '').toString().toLowerCase()
    const bVal = (b[field] ?? '').toString().toLowerCase()
    const cmp = aVal.localeCompare(bVal)
    return s2sSortDirection.value === 'asc' ? cmp : -cmp
  })
})

const s2sTotalPages = computed(() => Math.max(1, Math.ceil(sortedLinks.value.length / s2sPageSize)))

const paginatedLinks = computed(() => {
  const start = (s2sCurrentPage.value - 1) * s2sPageSize
  return sortedLinks.value.slice(start, start + s2sPageSize)
})

const toggleSort = (field: 'link_name' | 'status' | 'created_at') => {
  if (s2sSortField.value === field) {
    s2sSortDirection.value = s2sSortDirection.value === 'asc' ? 'desc' : 'asc'
  } else {
    s2sSortField.value = field
    s2sSortDirection.value = 'asc'
  }
  s2sCurrentPage.value = 1
}

const formatTime = (t: string) => {
  if (!t) return '-'
  return showDateTime(t)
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

// v0.9.0.15 Headless-UI sweep: confirm via ConfirmationModal.
const deleteConfirmOpen = ref(false)
const deleteTarget = ref<SiteToSiteLink | null>(null)
const confirmDelete = (link: SiteToSiteLink) => {
  deleteTarget.value = link
  deleteConfirmOpen.value = true
}
const executeDelete = async () => {
  deleteConfirmOpen.value = false
  const t = deleteTarget.value
  if (!t) return
  try {
    await deleteLink(t.id)
    await fetchLinks()
  } catch (err: any) {
    console.error('Failed to delete link:', err)
    // An offline site would keep the tunnel; the server refuses (409) and
    // the operator may delete anyway, e.g. for a site that is gone for good.
    if (err?.status === 409) {
      const force = await showConfirm({
        title: tr('Site offline'),
        message: tr('{0} Delete the link anyway?', [apiErrorText(err)]),
        confirmText: tr('Delete anyway'),
        danger: true
      })
      if (force) {
        try {
          await deleteLink(t.id, true)
          await fetchLinks()
        } catch (e2: any) {
          showToast(tr('Failed to delete the link: {0}', [apiErrorText(e2)]), 'error')
        }
      }
    } else {
      showToast(tr('Failed to delete the link: {0}', [apiErrorText(err)]), 'error')
    }
  } finally {
    deleteTarget.value = null
  }
}

onMounted(fetchLinks)
</script>

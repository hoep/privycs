<template>
  <div class="space-y-6">
    <!-- Header with Create Button -->
    <div class="flex items-center justify-between">
      <div>
        <h3 class="text-lg font-semibold text-text">Site-to-Site Links</h3>
        <p class="text-sm text-text-secondary">WireGuard tunnels between agents for inter-site routing</p>
      </div>
      <button @click="showWizard = true"
        class="inline-flex items-center px-4 py-2 bg-primary-600 text-white rounded-lg text-sm font-medium hover:bg-primary-700 transition-colors shadow-sm">
        <PlusIcon class="h-4 w-4 mr-2" />
        New Link
      </button>
    </div>

    <!-- Empty State -->
    <div v-if="!loading && links.length === 0" class="text-center py-12 card rounded-xl">
      <LinkIcon class="h-12 w-12 text-text-tertiary mx-auto mb-3" />
      <h4 class="text-base font-semibold text-text mb-1">No site-to-site links</h4>
      <p class="text-sm text-text-secondary mb-4">Connect two agents with an encrypted tunnel in seconds.</p>
      <button @click="showWizard = true"
        class="inline-flex items-center px-3 py-1.5 bg-primary-600 text-white rounded-lg text-sm font-medium hover:bg-primary-700 transition-colors">
        <PlusIcon class="h-4 w-4 mr-1.5" />
        Create First Link
      </button>
    </div>

    <!-- Links Cards -->
    <div v-else class="grid grid-cols-1 lg:grid-cols-2 gap-4">
      <div v-for="link in links" :key="link.id" class="card rounded-xl shadow-sm hover:shadow-md transition-shadow">
        <div class="p-5">
          <!-- Link Header -->
          <div class="flex items-center justify-between mb-4">
            <div class="flex items-center space-x-2">
              <LinkIcon class="h-4 w-4 text-primary-600 dark:text-primary-400" />
              <span class="text-sm font-semibold text-text">{{ link.link_name }}</span>
            </div>
            <div class="flex items-center space-x-2">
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
              <AppTooltip text="Delete link">
              <button @click="confirmDelete(link)"
                class="inline-flex items-center text-error-500 hover:text-error-700 dark:text-error-400 dark:hover:text-error-300 transition-colors p-1"
               >
                <TrashIcon class="h-4 w-4" />
              </button>
              </AppTooltip>
            </div>
          </div>

          <!-- Visual Diagram -->
          <div class="flex items-center justify-between">
            <div class="text-center flex-1">
              <ServerIcon class="h-6 w-6 text-text-secondary mx-auto mb-1" />
              <p class="text-xs font-semibold text-text">{{ link.site_a_hostname }}</p>
              <p class="text-xs text-text-tertiary font-mono">{{ link.site_a_subnet }}</p>
            </div>
            <div class="px-3">
              <ArrowsRightLeftIcon class="h-5 w-5 text-primary-500" />
            </div>
            <div class="text-center flex-1">
              <ServerIcon class="h-6 w-6 text-text-secondary mx-auto mb-1" />
              <p class="text-xs font-semibold text-text">{{ link.site_b_hostname }}</p>
              <p class="text-xs text-text-tertiary font-mono">{{ link.site_b_subnet }}</p>
            </div>
          </div>

          <!-- Error -->
          <div v-if="link.error_message" class="mt-3 p-2 bg-error-50 dark:bg-error-900/10 rounded text-xs text-error-600 dark:text-error-400">
            {{ link.error_message }}
          </div>
        </div>
      </div>
    </div>

    <!-- Wizard Modal -->
    <SiteToSiteLinkWizard
      :is-open="showWizard"
      @close="showWizard = false"
      @created="onCreated"
    />

    <ConfirmationModal
      :is-open="deleteConfirmOpen"
      title="Delete site-to-site link"
      :message="`Delete link &quot;${deleteTarget?.link_name || ''}&quot;? This removes interfaces on both agents.`"
      confirm-text="Delete"
      variant="danger"
      @confirm="executeDelete"
      @cancel="deleteConfirmOpen = false"
    />
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, watch } from 'vue'
import {
  PlusIcon,
  LinkIcon,
  ServerIcon,
  ArrowsRightLeftIcon,
  TrashIcon
} from '@heroicons/vue/24/outline'
import SiteToSiteLinkWizard from '@/components/connectivity/SiteToSiteLinkWizard.vue'
import { listLinks, deleteLink, type SiteToSiteLink } from '@/services/siteToSiteApi'
import ConfirmationModal from '@/components/ui/ConfirmationModal.vue'
import AppTooltip from '@/components/ui/AppTooltip.vue'

const emit = defineEmits(['count-updated'])

const links = ref<SiteToSiteLink[]>([])
const loading = ref(true)
const showWizard = ref(false)

const fetchLinks = async () => {
  loading.value = true
  try {
    links.value = await listLinks()
    emit('count-updated', links.value.length)
  } catch (err) {
    console.error('Failed to load S2S links:', err)
  } finally {
    loading.value = false
  }
}

const onCreated = () => {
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
  } finally {
    deleteTarget.value = null
  }
}

watch(() => links.value.length, (count) => {
  emit('count-updated', count)
})

onMounted(fetchLinks)

defineExpose({ refresh: fetchLinks })
</script>

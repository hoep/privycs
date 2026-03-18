<template>
  <div>
    <!-- Header -->
    <div class="flex items-center justify-between mb-6">
      <div>
        <h2 class="text-xl font-semibold text-text">Web Access Domains</h2>
        <p class="text-sm text-text-secondary mt-1">Manage base domains and wildcard certificates for browser-based access</p>
      </div>
      <button
        @click="showAddDomain = true"
        class="inline-flex items-center px-4 py-2 bg-primary-600 hover:bg-primary-700 text-white text-sm font-medium rounded-lg transition-colors"
      >
        <PlusIcon class="h-5 w-5 mr-2" />
        Add Domain
      </button>
    </div>

    <!-- Loading State -->
    <div v-if="loading" class="flex justify-center py-12">
      <div class="animate-spin rounded-full h-8 w-8 border-b-2 border-primary-600"></div>
    </div>

    <!-- Domains Table -->
    <div v-else-if="domains.length > 0" class="card overflow-hidden">
      <table class="min-w-full divide-y divide-border">
        <thead class="bg-surface-secondary">
          <tr>
            <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">Domain</th>
            <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">Certificate</th>
            <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">Expiry</th>
            <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">Auto Renew</th>
            <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">Status</th>
            <th class="px-6 py-3 text-right text-xs font-medium text-text-secondary uppercase tracking-wider">Actions</th>
          </tr>
        </thead>
        <tbody class="divide-y divide-border">
          <tr v-for="domain in domains" :key="domain.id" class="hover:bg-surface-hover transition-colors">
            <td class="px-6 py-4">
              <div class="flex items-center space-x-2">
                <GlobeAltIcon class="h-5 w-5 text-text-secondary" />
                <span class="text-sm font-medium text-text">*.{{ domain.base_domain }}</span>
              </div>
            </td>
            <td class="px-6 py-4">
              <span v-if="domain.wildcard_cert_path" class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium bg-green-100 text-green-800 dark:bg-green-900/30 dark:text-green-400">
                Issued
              </span>
              <span v-else class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium bg-yellow-100 text-yellow-800 dark:bg-yellow-900/30 dark:text-yellow-400">
                Not Generated
              </span>
            </td>
            <td class="px-6 py-4 text-sm text-text-secondary">
              <template v-if="domain.cert_expiry">
                {{ formatDate(domain.cert_expiry) }}
              </template>
              <template v-else>-</template>
            </td>
            <td class="px-6 py-4">
              <span :class="domain.auto_renew ? 'text-green-600 dark:text-green-400' : 'text-text-secondary'" class="text-sm">
                {{ domain.auto_renew ? 'Yes' : 'No' }}
              </span>
            </td>
            <td class="px-6 py-4">
              <span v-if="domain.is_active" class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium bg-green-100 text-green-800 dark:bg-green-900/30 dark:text-green-400">
                Active
              </span>
              <span v-else class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium bg-gray-100 text-gray-600 dark:bg-gray-800 dark:text-gray-400">
                Inactive
              </span>
            </td>
            <td class="px-6 py-4 text-right">
              <div class="flex items-center justify-end space-x-2">
                <button
                  @click="handleGenerateCert(domain)"
                  :disabled="generatingCert === domain.id"
                  class="text-sm text-primary-600 hover:text-primary-700 dark:text-primary-400 font-medium disabled:opacity-50"
                >
                  {{ generatingCert === domain.id ? 'Generating...' : 'Generate Cert' }}
                </button>
                <button
                  @click="confirmDeleteDomain(domain)"
                  class="text-sm text-red-600 hover:text-red-700 dark:text-red-400 font-medium"
                >
                  Delete
                </button>
              </div>
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <!-- Empty State -->
    <div v-else class="card p-12 text-center">
      <GlobeAltIcon class="mx-auto h-12 w-12 text-text-secondary" />
      <h3 class="mt-2 text-sm font-semibold text-text">No domains configured</h3>
      <p class="mt-1 text-sm text-text-secondary">Add a base domain to start proxying internal resources via browser.</p>
      <button @click="showAddDomain = true" class="mt-4 inline-flex items-center px-4 py-2 bg-primary-600 hover:bg-primary-700 text-white text-sm font-medium rounded-lg transition-colors">
        <PlusIcon class="h-5 w-5 mr-2" />
        Add Domain
      </button>
    </div>

    <!-- Add Domain Dialog -->
    <TransitionRoot :show="showAddDomain" as="template">
      <Dialog as="div" class="relative z-50" @close="showAddDomain = false">
        <TransitionChild
          enter="ease-out duration-300" enter-from="opacity-0" enter-to="opacity-100"
          leave="ease-in duration-200" leave-from="opacity-100" leave-to="opacity-0"
        >
          <div class="fixed inset-0 bg-black/30 backdrop-blur-sm" />
        </TransitionChild>
        <div class="fixed inset-0 overflow-y-auto">
          <div class="flex min-h-full items-center justify-center p-4">
            <TransitionChild
              enter="ease-out duration-300" enter-from="opacity-0 scale-95" enter-to="opacity-100 scale-100"
              leave="ease-in duration-200" leave-from="opacity-100 scale-100" leave-to="opacity-0 scale-95"
            >
              <DialogPanel class="w-full max-w-md transform overflow-hidden rounded-xl bg-surface p-6 shadow-xl transition-all">
                <DialogTitle class="text-lg font-semibold text-text mb-4">Add Domain</DialogTitle>
                <div class="space-y-4">
                  <div>
                    <label class="block text-sm font-medium text-text mb-1">Base Domain</label>
                    <input
                      v-model="newDomain.base_domain"
                      type="text"
                      placeholder="vpn.privycs.com"
                      class="w-full px-3 py-2 border border-border rounded-lg bg-surface text-text text-sm focus:ring-2 focus:ring-primary-500 focus:border-primary-500"
                    />
                    <p class="mt-1 text-xs text-text-secondary">Wildcard certificate will be generated for *.{{ newDomain.base_domain || 'example.com' }}</p>
                  </div>
                  <div class="flex items-center">
                    <input
                      v-model="newDomain.auto_renew"
                      type="checkbox"
                      class="h-4 w-4 text-primary-600 border-border rounded focus:ring-primary-500"
                    />
                    <label class="ml-2 text-sm text-text">Auto-renew certificate</label>
                  </div>
                </div>
                <div class="mt-6 flex justify-end space-x-3">
                  <button @click="showAddDomain = false" class="px-4 py-2 text-sm font-medium text-text-secondary hover:text-text transition-colors">
                    Cancel
                  </button>
                  <button
                    @click="handleCreateDomain"
                    :disabled="!newDomain.base_domain || saving"
                    class="px-4 py-2 bg-primary-600 hover:bg-primary-700 text-white text-sm font-medium rounded-lg transition-colors disabled:opacity-50"
                  >
                    {{ saving ? 'Creating...' : 'Create Domain' }}
                  </button>
                </div>
              </DialogPanel>
            </TransitionChild>
          </div>
        </div>
      </Dialog>
    </TransitionRoot>

    <!-- Delete Confirmation Dialog -->
    <TransitionRoot :show="showDeleteConfirm" as="template">
      <Dialog as="div" class="relative z-50" @close="showDeleteConfirm = false">
        <TransitionChild
          enter="ease-out duration-300" enter-from="opacity-0" enter-to="opacity-100"
          leave="ease-in duration-200" leave-from="opacity-100" leave-to="opacity-0"
        >
          <div class="fixed inset-0 bg-black/30 backdrop-blur-sm" />
        </TransitionChild>
        <div class="fixed inset-0 overflow-y-auto">
          <div class="flex min-h-full items-center justify-center p-4">
            <TransitionChild
              enter="ease-out duration-300" enter-from="opacity-0 scale-95" enter-to="opacity-100 scale-100"
              leave="ease-in duration-200" leave-from="opacity-100 scale-100" leave-to="opacity-0 scale-95"
            >
              <DialogPanel class="w-full max-w-md transform overflow-hidden rounded-xl bg-surface p-6 shadow-xl transition-all">
                <DialogTitle class="text-lg font-semibold text-text mb-2">Delete Domain</DialogTitle>
                <p class="text-sm text-text-secondary">
                  Are you sure you want to delete <strong>{{ domainToDelete?.base_domain }}</strong>?
                  This will also delete all associated resources.
                </p>
                <div class="mt-6 flex justify-end space-x-3">
                  <button @click="showDeleteConfirm = false" class="px-4 py-2 text-sm font-medium text-text-secondary hover:text-text transition-colors">
                    Cancel
                  </button>
                  <button
                    @click="handleDeleteDomain"
                    class="px-4 py-2 bg-red-600 hover:bg-red-700 text-white text-sm font-medium rounded-lg transition-colors"
                  >
                    Delete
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
import { ref, onMounted } from 'vue'
import { Dialog, DialogPanel, DialogTitle, TransitionRoot, TransitionChild } from '@headlessui/vue'
import { PlusIcon, GlobeAltIcon } from '@heroicons/vue/24/outline'
import { getDomains, createDomain, deleteDomain, generateCert } from '@/services/webAccessApi'
import type { WebAccessDomain } from '@/services/webAccessApi'

const domains = ref<WebAccessDomain[]>([])
const loading = ref(true)
const saving = ref(false)
const generatingCert = ref<number | null>(null)
const showAddDomain = ref(false)
const showDeleteConfirm = ref(false)
const domainToDelete = ref<WebAccessDomain | null>(null)
const newDomain = ref({ base_domain: '', auto_renew: true })

const loadDomains = async () => {
  loading.value = true
  try {
    domains.value = await getDomains()
  } catch (error) {
    console.error('Failed to load domains:', error)
  } finally {
    loading.value = false
  }
}

const handleCreateDomain = async () => {
  saving.value = true
  try {
    await createDomain(newDomain.value.base_domain, newDomain.value.auto_renew)
    showAddDomain.value = false
    newDomain.value = { base_domain: '', auto_renew: true }
    await loadDomains()
  } catch (error) {
    console.error('Failed to create domain:', error)
  } finally {
    saving.value = false
  }
}

const handleGenerateCert = async (domain: WebAccessDomain) => {
  generatingCert.value = domain.id
  try {
    await generateCert(domain.id)
    await loadDomains()
  } catch (error) {
    console.error('Failed to generate certificate:', error)
  } finally {
    generatingCert.value = null
  }
}

const confirmDeleteDomain = (domain: WebAccessDomain) => {
  domainToDelete.value = domain
  showDeleteConfirm.value = true
}

const handleDeleteDomain = async () => {
  if (!domainToDelete.value) return
  try {
    await deleteDomain(domainToDelete.value.id)
    showDeleteConfirm.value = false
    domainToDelete.value = null
    await loadDomains()
  } catch (error) {
    console.error('Failed to delete domain:', error)
  }
}

const formatDate = (dateStr: string) => {
  return new Date(dateStr).toLocaleDateString('en-US', {
    year: 'numeric', month: 'short', day: 'numeric'
  })
}

onMounted(loadDomains)
</script>

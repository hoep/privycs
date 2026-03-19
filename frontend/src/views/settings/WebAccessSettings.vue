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
    <div v-else-if="sortedDomains.length > 0">
      <!-- Pagination header -->
      <div class="flex items-center justify-between mb-3">
        <p class="text-sm text-text-secondary">
          Showing {{ ((currentPage - 1) * pageSize) + 1 }} to {{ Math.min(currentPage * pageSize, sortedDomains.length) }} of {{ sortedDomains.length }} domain(s)
        </p>
        <div v-if="totalPages > 1" class="flex items-center space-x-1">
          <button
            @click="currentPage = Math.max(1, currentPage - 1)"
            :disabled="currentPage === 1"
            class="p-1 rounded text-text-secondary hover:text-text hover:bg-surface-tertiary disabled:opacity-30 disabled:cursor-not-allowed transition-colors"
          >
            <ChevronLeftIcon class="h-5 w-5" />
          </button>
          <span class="text-sm text-text-secondary px-2">
            {{ currentPage }} / {{ totalPages }}
          </span>
          <button
            @click="currentPage = Math.min(totalPages, currentPage + 1)"
            :disabled="currentPage === totalPages"
            class="p-1 rounded text-text-secondary hover:text-text hover:bg-surface-tertiary disabled:opacity-30 disabled:cursor-not-allowed transition-colors"
          >
            <ChevronRightIcon class="h-5 w-5" />
          </button>
        </div>
      </div>

      <div class="card overflow-hidden">
        <div class="overflow-x-auto">
          <table class="min-w-full divide-y divide-border">
            <thead class="bg-surface-secondary">
              <tr>
                <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                  <button @click="sortBy('base_domain')" class="group inline-flex">
                    Domain
                    <span class="ml-2 flex-none rounded text-text-tertiary group-hover:text-text-secondary">
                      <ChevronDownIcon v-if="sortColumn === 'base_domain' && sortOrder === 'desc'" class="h-5 w-5" />
                      <ChevronUpIcon v-else-if="sortColumn === 'base_domain' && sortOrder === 'asc'" class="h-5 w-5" />
                      <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                    </span>
                  </button>
                </th>
                <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">DNS</th>
                <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">Certificate</th>
                <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                  <button @click="sortBy('cert_expiry')" class="group inline-flex">
                    Expiry
                    <span class="ml-2 flex-none rounded text-text-tertiary group-hover:text-text-secondary">
                      <ChevronDownIcon v-if="sortColumn === 'cert_expiry' && sortOrder === 'desc'" class="h-5 w-5" />
                      <ChevronUpIcon v-else-if="sortColumn === 'cert_expiry' && sortOrder === 'asc'" class="h-5 w-5" />
                      <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                    </span>
                  </button>
                </th>
                <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">Auto Renew</th>
                <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">Status</th>
                <th class="px-6 py-3 text-right text-xs font-medium text-text-secondary uppercase tracking-wider">Actions</th>
              </tr>
            </thead>
            <tbody class="bg-surface divide-y divide-border">
              <tr v-for="domain in paginatedDomains" :key="domain.id" class="hover:bg-surface-hover transition-colors">
                <td class="px-6 py-4 whitespace-nowrap">
                  <div class="flex items-center space-x-2">
                    <GlobeAltIcon class="h-5 w-5 text-text-secondary" />
                    <span class="text-sm font-medium text-text">*.{{ domain.base_domain }}</span>
                  </div>
                </td>
                <td class="px-6 py-4 whitespace-nowrap">
                  <span v-if="dnsStatus[domain.id] === 'active'" class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium bg-success-50 text-success-700 dark:bg-success-900/30 dark:text-success-400">
                    Active
                  </span>
                  <span v-else-if="dnsStatus[domain.id] === 'not_configured'" class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium bg-warning-50 text-warning-700 dark:bg-warning-900/30 dark:text-warning-400">
                    Not Set
                  </span>
                  <span v-else class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium bg-surface-secondary text-text-secondary dark:bg-surface-tertiary dark:text-text-secondary">
                    {{ dnsStatus[domain.id] || 'Checking...' }}
                  </span>
                </td>
                <td class="px-6 py-4 whitespace-nowrap">
                  <span v-if="domain.wildcard_cert_path" class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium bg-success-50 text-success-700 dark:bg-success-900/30 dark:text-success-400">
                    Issued
                  </span>
                  <span v-else class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium bg-warning-50 text-warning-700 dark:bg-warning-900/30 dark:text-warning-400">
                    Not Generated
                  </span>
                </td>
                <td class="px-6 py-4 whitespace-nowrap text-sm text-text-secondary">
                  <template v-if="domain.cert_expiry">
                    {{ formatDate(domain.cert_expiry) }}
                  </template>
                  <template v-else>-</template>
                </td>
                <td class="px-6 py-4 whitespace-nowrap">
                  <button
                    @click="toggleAutoRenew(domain)"
                    :class="domain.auto_renew ? 'bg-primary-600' : 'bg-surface-tertiary'"
                    class="relative inline-flex h-5 w-9 flex-shrink-0 cursor-pointer rounded-full border-2 border-transparent transition-colors duration-200 ease-in-out focus:outline-none focus:ring-2 focus:ring-primary-500 focus:ring-offset-2"
                    role="switch"
                    :aria-checked="domain.auto_renew"
                  >
                    <span
                      :class="domain.auto_renew ? 'translate-x-4' : 'translate-x-0'"
                      class="pointer-events-none inline-block h-4 w-4 transform rounded-full bg-white shadow ring-0 transition duration-200 ease-in-out"
                    />
                  </button>
                </td>
                <td class="px-6 py-4 whitespace-nowrap">
                  <span v-if="domain.is_active" class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium bg-success-50 text-success-700 dark:bg-success-900/30 dark:text-success-400">
                    Active
                  </span>
                  <span v-else class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium bg-surface-secondary text-text-secondary dark:bg-surface-tertiary dark:text-text-secondary">
                    Inactive
                  </span>
                </td>
                <td class="px-6 py-4 whitespace-nowrap text-right">
                  <div class="flex items-center justify-end space-x-1">
                    <button
                      @click="handleSetupDNS(domain)"
                      :disabled="settingUpDNS === domain.id"
                      class="p-1.5 rounded-md text-info-600 hover:text-info-700 hover:bg-info-50 dark:text-info-400 dark:hover:bg-info-900/20 transition-colors disabled:opacity-50"
                      :title="settingUpDNS === domain.id ? 'Setting up DNS...' : 'Setup Wildcard DNS (A + AAAA)'"
                    >
                      <ArrowPathIcon v-if="settingUpDNS === domain.id" class="h-4 w-4 animate-spin" />
                      <GlobeAmericasIcon v-else class="h-4 w-4" />
                    </button>
                    <button
                      @click="handleGenerateCert(domain)"
                      :disabled="generatingCert === domain.id"
                      class="p-1.5 rounded-md text-primary-600 hover:text-primary-700 hover:bg-primary-50 dark:text-primary-400 dark:hover:bg-primary-900/20 transition-colors disabled:opacity-50"
                      :title="generatingCert === domain.id ? 'Generating...' : 'Generate Certificate'"
                    >
                      <ArrowPathIcon v-if="generatingCert === domain.id" class="h-4 w-4 animate-spin" />
                      <ShieldCheckIcon v-else class="h-4 w-4" />
                    </button>
                    <button
                      @click="confirmDeleteDomain(domain)"
                      class="p-1.5 rounded-md text-error-600 hover:text-error-700 hover:bg-error-50 dark:text-error-400 dark:hover:bg-error-900/20 transition-colors"
                      title="Delete Domain"
                    >
                      <TrashIcon class="h-4 w-4" />
                    </button>
                  </div>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </div>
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
                    class="px-4 py-2 bg-error-600 hover:bg-error-700 text-white text-sm font-medium rounded-lg transition-colors"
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
import { ref, computed, onMounted } from 'vue'
import { Dialog, DialogPanel, DialogTitle, TransitionRoot, TransitionChild } from '@headlessui/vue'
import {
  PlusIcon,
  GlobeAltIcon,
  ChevronDownIcon,
  ChevronUpIcon,
  ChevronUpDownIcon,
  ChevronLeftIcon,
  ChevronRightIcon,
  ShieldCheckIcon,
  TrashIcon,
  ArrowPathIcon,
  GlobeAmericasIcon
} from '@heroicons/vue/24/outline'
import { getDomains, createDomain, updateDomain, deleteDomain, generateCert, setupDNS, checkDNSStatus } from '@/services/webAccessApi'
import type { WebAccessDomain } from '@/services/webAccessApi'

const domains = ref<WebAccessDomain[]>([])
const loading = ref(true)
const saving = ref(false)
const generatingCert = ref<number | null>(null)
const settingUpDNS = ref<number | null>(null)
const dnsStatus = ref<Record<number, string>>({})
const showAddDomain = ref(false)
const showDeleteConfirm = ref(false)
const domainToDelete = ref<WebAccessDomain | null>(null)
const newDomain = ref({ base_domain: '', auto_renew: true })

// Sort state
const sortColumn = ref<string | null>(null)
const sortOrder = ref<'asc' | 'desc' | null>(null)

// Pagination state
const currentPage = ref(1)
const pageSize = 10

// Sorted domains
const sortedDomains = computed(() => {
  let result = [...domains.value]
  if (sortColumn.value && sortOrder.value) {
    result.sort((a, b) => {
      const aVal = (a as any)[sortColumn.value!] || ''
      const bVal = (b as any)[sortColumn.value!] || ''
      const cmp = aVal < bVal ? -1 : aVal > bVal ? 1 : 0
      return sortOrder.value === 'asc' ? cmp : -cmp
    })
  }
  return result
})

const totalPages = computed(() => Math.ceil(sortedDomains.value.length / pageSize) || 1)

const paginatedDomains = computed(() => {
  const start = (currentPage.value - 1) * pageSize
  return sortedDomains.value.slice(start, start + pageSize)
})

const sortBy = (column: string) => {
  if (sortColumn.value === column) {
    if (sortOrder.value === 'asc') {
      sortOrder.value = 'desc'
    } else if (sortOrder.value === 'desc') {
      sortColumn.value = null
      sortOrder.value = null
    }
  } else {
    sortColumn.value = column
    sortOrder.value = 'asc'
  }
  currentPage.value = 1
}

const loadDomains = async () => {
  loading.value = true
  try {
    domains.value = await getDomains()
    // Load DNS status for each domain (parallel, non-blocking)
    domains.value.forEach(async (domain) => {
      try {
        const result = await checkDNSStatus(domain.id)
        dnsStatus.value[domain.id] = result.dns_status
      } catch {
        dnsStatus.value[domain.id] = 'unknown'
      }
    })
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

const toggleAutoRenew = async (domain: WebAccessDomain) => {
  try {
    await updateDomain(domain.id, { ...domain, auto_renew: !domain.auto_renew })
    domain.auto_renew = !domain.auto_renew
  } catch (error) {
    console.error('Failed to toggle auto-renew:', error)
  }
}

const handleSetupDNS = async (domain: WebAccessDomain) => {
  settingUpDNS.value = domain.id
  try {
    const result = await setupDNS(domain.id)
    console.log('DNS records created:', result.records)
    dnsStatus.value[domain.id] = 'active'
  } catch (error) {
    console.error('Failed to setup DNS:', error)
  } finally {
    settingUpDNS.value = null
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

<template>
  <div class="set-pane">
    <!-- Header -->
    <div class="pane-h">
      <div class="l">
        <span class="pk">[ WEB ACCESS ]</span>
        <h2>Web Access Domains</h2>
        <p>Manage base domains and wildcard certificates for browser-based access</p>
      </div>
      <div class="btnbar" style="margin:0">
        <button @click="showAddDomain = true" class="btn btn-primary btn-sm">
          <PlusIcon class="h-4 w-4" />
          Add Domain
        </button>
      </div>
    </div>

    <!-- Loading State -->
    <div v-if="loading" class="flex justify-center py-12">
      <div class="animate-spin rounded-full h-8 w-8 border-b-2" style="border-color: var(--teal)"></div>
    </div>

    <!-- Domains List -->
    <div v-else-if="sortedDomains.length > 0" class="scard">
      <div class="scard-h">
        <span class="ci"><GlobeAltIcon class="h-4 w-4" /></span>
        <b>Configured Domains</b>
        <span class="sub">{{ sortedDomains.length }} domain(s)</span>
        <div class="btnbar" style="margin-left:auto">
          <button @click="sortBy('base_domain')" class="btn btn-ghost btn-sm">
            Domain
            <ChevronDownIcon v-if="sortColumn === 'base_domain' && sortOrder === 'desc'" class="h-4 w-4" />
            <ChevronUpIcon v-else-if="sortColumn === 'base_domain' && sortOrder === 'asc'" class="h-4 w-4" />
            <ChevronUpDownIcon v-else class="h-4 w-4" />
          </button>
          <button @click="sortBy('cert_expiry')" class="btn btn-ghost btn-sm">
            Expiry
            <ChevronDownIcon v-if="sortColumn === 'cert_expiry' && sortOrder === 'desc'" class="h-4 w-4" />
            <ChevronUpIcon v-else-if="sortColumn === 'cert_expiry' && sortOrder === 'asc'" class="h-4 w-4" />
            <ChevronUpDownIcon v-else class="h-4 w-4" />
          </button>
        </div>
      </div>
      <div class="scard-b">
        <div class="set-list">
          <div v-for="domain in paginatedDomains" :key="domain.id" class="prow">
            <div class="pi"><GlobeAltIcon class="h-5 w-5" /></div>
            <div class="pm">
              <b>*.{{ domain.base_domain }}</b>
              <span>
                {{ domain.cert_expiry ? 'Expires ' + formatDate(domain.cert_expiry) : 'No certificate expiry' }}
              </span>
            </div>

            <!-- DNS status -->
            <span
              v-if="dnsStatus[domain.id] === 'active'"
              class="st active"
            >DNS Active</span>
            <span
              v-else-if="dnsStatus[domain.id] === 'not_configured'"
              class="st warn"
            >DNS Not Set</span>
            <span v-else class="st">DNS {{ dnsStatus[domain.id] || 'Checking…' }}</span>

            <!-- Certificate status -->
            <span v-if="domain.wildcard_cert_path" class="st active">Cert Issued</span>
            <span v-else class="st warn">Cert Pending</span>

            <!-- Active status -->
            <span v-if="domain.is_active" class="st active">Active</span>
            <span v-else class="st">Inactive</span>

            <!-- Auto renew toggle -->
            <div class="flex items-center gap-2">
              <span class="d">Auto Renew</span>
              <AppSwitch
                :model-value="domain.auto_renew"
                size="md"
                @update:model-value="() => toggleAutoRenew(domain)"
              />
            </div>

            <!-- Actions -->
            <div class="btnbar" style="margin:0">
              <AppTooltip :text="settingUpDNS === domain.id ? 'Setting up DNS…' : 'Setup Wildcard DNS (A + AAAA)'">
                <button
                  @click="handleSetupDNS(domain)"
                  :disabled="settingUpDNS === domain.id"
                  class="btn btn-ghost btn-sm"
                >
                  <ArrowPathIcon v-if="settingUpDNS === domain.id" class="h-4 w-4 animate-spin" />
                  <GlobeAmericasIcon v-else class="h-4 w-4" />
                </button>
              </AppTooltip>
              <AppTooltip :text="generatingCert === domain.id ? 'Generating…' : 'Generate Certificate'">
                <button
                  @click="handleGenerateCert(domain)"
                  :disabled="generatingCert === domain.id"
                  class="btn btn-ghost btn-sm"
                >
                  <ArrowPathIcon v-if="generatingCert === domain.id" class="h-4 w-4 animate-spin" />
                  <ShieldCheckIcon v-else class="h-4 w-4" />
                </button>
              </AppTooltip>
              <AppTooltip text="Delete Domain">
                <button @click="confirmDeleteDomain(domain)" class="btn btn-danger btn-sm">
                  <TrashIcon class="h-4 w-4" />
                </button>
              </AppTooltip>
            </div>
          </div>
        </div>

        <!-- Pagination footer -->
        <div class="btnbar" style="margin-top:14px">
          <span class="d">
            Showing {{ ((currentPage - 1) * pageSize) + 1 }} to {{ Math.min(currentPage * pageSize, sortedDomains.length) }} of {{ sortedDomains.length }} domain(s)
          </span>
          <span class="sp"></span>
          <template v-if="totalPages > 1">
            <button
              @click="currentPage = Math.max(1, currentPage - 1)"
              :disabled="currentPage === 1"
              class="btn btn-ghost btn-sm"
            >
              <ChevronLeftIcon class="h-4 w-4" />
            </button>
            <span class="d">{{ currentPage }} / {{ totalPages }}</span>
            <button
              @click="currentPage = Math.min(totalPages, currentPage + 1)"
              :disabled="currentPage === totalPages"
              class="btn btn-ghost btn-sm"
            >
              <ChevronRightIcon class="h-4 w-4" />
            </button>
          </template>
        </div>
      </div>
    </div>

    <!-- Empty State -->
    <div v-else class="scard">
      <div class="scard-b" style="text-align:center; padding:48px 24px">
        <GlobeAltIcon class="mx-auto h-12 w-12" style="color: var(--fg-3)" />
        <h3 class="mt-2 ttl">No domains configured</h3>
        <p class="mt-1 txt" style="color: var(--fg-3)">Add a base domain to start proxying internal resources via browser.</p>
        <div class="btnbar" style="justify-content:center; margin-top:16px">
          <button @click="showAddDomain = true" class="btn btn-primary btn-sm">
            <PlusIcon class="h-4 w-4" />
            Add Domain
          </button>
        </div>
      </div>
    </div>

    <!-- Add Domain Dialog -->
    <TransitionRoot :show="showAddDomain" as="template">
      <Dialog as="div" class="relative z-50" @close="showAddDomain = false">
        <TransitionChild
          enter="ease-out duration-300" enter-from="opacity-0" enter-to="opacity-100"
          leave="ease-in duration-200" leave-from="opacity-100" leave-to="opacity-0"
        >
          <div class="fixed inset-0 bg-overlay backdrop-blur-sm" />
        </TransitionChild>
        <div class="fixed inset-0 overflow-y-auto">
          <div class="flex min-h-full items-center justify-center p-4">
            <TransitionChild
              enter="ease-out duration-300" enter-from="opacity-0 scale-95" enter-to="opacity-100 scale-100"
              leave="ease-in duration-200" leave-from="opacity-100 scale-100" leave-to="opacity-0 scale-95"
            >
              <DialogPanel class="set-scope w-full max-w-md transform overflow-hidden rounded-xl p-6 shadow-xl transition-all" style="background: var(--card); border: 1px solid var(--line)">
                <DialogTitle class="text-lg font-semibold mb-4" style="color: var(--fg)">Add Domain</DialogTitle>
                <div class="space-y-4">
                  <div>
                    <label class="fl">Base Domain</label>
                    <input
                      v-model="newDomain.base_domain"
                      type="text"
                      placeholder="vpn.privycs.com"
                      class="inp mono"
                    />
                    <p class="fh">Wildcard certificate will be generated for *.{{ newDomain.base_domain || 'example.com' }}</p>
                  </div>
                  <div class="setrow">
                    <div class="t">
                      <b>Auto-renew certificate</b>
                    </div>
                    <AppSwitch v-model="newDomain.auto_renew" size="md" />
                  </div>
                </div>
                <div class="btnbar" style="margin-top:24px">
                  <span class="sp"></span>
                  <button @click="showAddDomain = false" class="btn btn-ghost btn-sm">
                    Cancel
                  </button>
                  <button
                    @click="handleCreateDomain"
                    :disabled="!newDomain.base_domain || saving"
                    class="btn btn-primary btn-sm"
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
          <div class="fixed inset-0 bg-overlay backdrop-blur-sm" />
        </TransitionChild>
        <div class="fixed inset-0 overflow-y-auto">
          <div class="flex min-h-full items-center justify-center p-4">
            <TransitionChild
              enter="ease-out duration-300" enter-from="opacity-0 scale-95" enter-to="opacity-100 scale-100"
              leave="ease-in duration-200" leave-from="opacity-100 scale-100" leave-to="opacity-0 scale-95"
            >
              <DialogPanel class="set-scope w-full max-w-md transform overflow-hidden rounded-xl p-6 shadow-xl transition-all" style="background: var(--card); border: 1px solid var(--line)">
                <DialogTitle class="text-lg font-semibold mb-2" style="color: var(--fg)">Delete Domain</DialogTitle>
                <p class="txt" style="color: var(--fg-3)">
                  Are you sure you want to delete <strong style="color: var(--fg)">{{ domainToDelete?.base_domain }}</strong>?
                  This will also delete all associated resources.
                </p>
                <div class="btnbar" style="margin-top:24px">
                  <span class="sp"></span>
                  <button @click="showDeleteConfirm = false" class="btn btn-ghost btn-sm">
                    Cancel
                  </button>
                  <button @click="handleDeleteDomain" class="btn btn-danger btn-sm">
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
import AppSwitch from '@/components/ui/AppSwitch.vue'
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
import AppTooltip from '@/components/ui/AppTooltip.vue'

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

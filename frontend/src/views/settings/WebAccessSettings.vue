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
          <div v-for="domain in paginatedDomains" :key="domain.id" class="prow" style="flex-wrap:wrap">
            <div class="pi"><GlobeAltIcon class="h-5 w-5" /></div>
            <div class="pm" style="flex:1 1 200px">
              <b class="block">*.{{ domain.base_domain }}</b>
              <span class="block">
                {{ domain.cert_expiry ? (isExpired(domain.cert_expiry) ? 'Expired ' : 'Expires ') + formatDate(domain.cert_expiry) : 'No certificate yet' }}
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
              <span class="d" style="font-size:12.5px">Auto Renew</span>
              <AppSwitch
                :model-value="domain.auto_renew"
                size="md"
                @update:model-value="() => toggleAutoRenew(domain)"
              />
            </div>

            <!-- Actions -->
            <div class="btnbar" style="margin:0 0 0 auto">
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
              <DialogPanel class="dlg dlg--sm">
                <div class="dlg-head">
                  <span class="gi"><GlobeAltIcon aria-hidden="true" /></span>
                  <div>
                    <span class="k"><span class="br">[</span> WEB ACCESS <span class="br">]</span></span>
                    <DialogTitle as="h2">Add Domain</DialogTitle>
                  </div>
                  <button type="button" class="x" aria-label="Close" @click="showAddDomain = false">
                    <XMarkIcon class="h-5 w-5" />
                  </button>
                </div>
                <div class="dlg-body">
                  <div class="space-y-4">
                    <div>
                      <label class="flabel">Base Domain</label>
                      <input
                        v-model="newDomain.base_domain"
                        type="text"
                        placeholder="vpn.example.com"
                        class="inp mono"
                      />
                      <p class="fhint">Wildcard certificate will be generated for *.{{ newDomain.base_domain || 'example.com' }}</p>
                    </div>
                    <div class="flex items-center justify-between gap-3">
                      <b style="color: var(--fg); font-size: 14px; font-weight: 600">Auto-renew certificate</b>
                      <AppSwitch v-model="newDomain.auto_renew" size="md" />
                    </div>
                  </div>
                </div>
                <div class="dlg-foot dlg-foot--end">
                  <button @click="showAddDomain = false" class="btn btn-ghost">
                    Cancel
                  </button>
                  <button
                    @click="handleCreateDomain"
                    :disabled="!newDomain.base_domain || saving"
                    class="btn btn-primary"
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
              <DialogPanel class="dlg dlg--sm">
                <div class="dlg-head">
                  <span class="gi"><TrashIcon aria-hidden="true" /></span>
                  <div>
                    <span class="k"><span class="br">[</span> WEB ACCESS <span class="br">]</span></span>
                    <DialogTitle as="h2">Delete Domain</DialogTitle>
                  </div>
                  <button type="button" class="x" aria-label="Close" @click="showDeleteConfirm = false">
                    <XMarkIcon class="h-5 w-5" />
                  </button>
                </div>
                <div class="dlg-body">
                  <p style="color: var(--fg-2); font-size: 14px; line-height: 1.5">
                    Are you sure you want to delete <strong style="color: var(--fg)">{{ domainToDelete?.base_domain }}</strong>?
                    This will also delete all associated resources.
                  </p>
                </div>
                <div class="dlg-foot dlg-foot--end">
                  <button @click="showDeleteConfirm = false" class="btn btn-ghost">
                    Cancel
                  </button>
                  <button @click="handleDeleteDomain" class="btn btn-danger">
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
import { tr } from '@/i18n'
import { showDate } from '@/utils/dateTime'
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
  GlobeAmericasIcon,
  XMarkIcon
} from '@heroicons/vue/24/outline'
import { getDomains, createDomain, updateDomain, deleteDomain, generateCert, setupDNS, checkDNSStatus } from '@/services/webAccessApi'
import type { WebAccessDomain } from '@/services/webAccessApi'
import AppTooltip from '@/components/ui/AppTooltip.vue'
import { useToast } from '@/composables/useToast'
import { useDialog } from '@/composables/useDialog'

const { showToast } = useToast()
const { showConfirm } = useDialog()
const errText = (e: any) => e?.message || tr('Unknown error')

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
    showToast(tr('Failed to load domains'), errText(error), 'error')
  } finally {
    loading.value = false
  }
}

const handleCreateDomain = async () => {
  saving.value = true
  try {
    await createDomain(newDomain.value.base_domain.trim().toLowerCase(), newDomain.value.auto_renew)
    showAddDomain.value = false
    newDomain.value = { base_domain: '', auto_renew: true }
    await loadDomains()
  } catch (error) {
    console.error('Failed to create domain:', error)
    showToast(tr('Failed to add domain'), errText(error), 'error')
  } finally {
    saving.value = false
  }
}

// Auto renew is certbot's renewal of the domain's certificate. Other
// services can use the same certificate (for example TURN over TLS or the
// console), so switching it off is confirmed.
const toggleAutoRenew = async (domain: WebAccessDomain) => {
  const enable = !domain.auto_renew
  if (!enable && domain.wildcard_cert_path) {
    const until = domain.cert_expiry ? formatDate(domain.cert_expiry) : tr('its expiry')
    const confirmed = await showConfirm({
      title: tr('Stop certificate renewal'),
      message: tr('certbot will no longer renew the certificate of {0}. Every service using it stops working after {1}. Continue?', [domain.base_domain, until]),
      confirmText: tr('Stop renewal'),
      danger: true
    })
    if (!confirmed) return
  }
  try {
    const updated = await updateDomain(domain.id, { ...domain, auto_renew: enable })
    // The server reports what certbot will do; fall back to the request.
    domain.auto_renew = typeof updated?.auto_renew === 'boolean' ? updated.auto_renew : enable
  } catch (error) {
    console.error('Failed to toggle auto-renew:', error)
    showToast(tr('Failed to change renewal'), errText(error), 'error')
  }
}

const handleSetupDNS = async (domain: WebAccessDomain) => {
  settingUpDNS.value = domain.id
  try {
    await setupDNS(domain.id)
    const result = await checkDNSStatus(domain.id)
    dnsStatus.value[domain.id] = result.dns_status
    showToast(tr('DNS records created'), `*.${domain.base_domain}`, 'success')
  } catch (error) {
    console.error('Failed to setup DNS:', error)
    showToast(tr('DNS setup failed'), errText(error), 'error')
  } finally {
    settingUpDNS.value = null
  }
}

const handleGenerateCert = async (domain: WebAccessDomain) => {
  generatingCert.value = domain.id
  try {
    const result = await generateCert(domain.id)
    if (result.warning) {
      showToast(tr('Certificate issued with a problem'), result.warning, 'warning')
    } else {
      showToast(tr('Certificate issued'), `*.${domain.base_domain}`, 'success')
    }
    await loadDomains()
  } catch (error) {
    console.error('Failed to generate certificate:', error)
    showToast(tr('Certificate generation failed'), errText(error), 'error')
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
    const result = await deleteDomain(domainToDelete.value.id)
    if (result.warning) {
      showToast(tr('Domain deleted with a problem'), result.warning, 'warning')
    }
    showDeleteConfirm.value = false
    domainToDelete.value = null
    await loadDomains()
  } catch (error) {
    console.error('Failed to delete domain:', error)
    showToast(tr('Failed to delete domain'), errText(error), 'error')
  }
}

const isExpired = (dateStr: string) => new Date(dateStr).getTime() < Date.now()

const formatDate = (dateStr: string) => {
  return showDate(dateStr)
}

onMounted(loadDomains)
</script>

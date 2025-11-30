<template>
  <div class="min-h-screen bg-gray-50 dark:bg-gray-900">
    <!-- Header -->
    <div class="bg-white dark:bg-gray-900 border-b border-gray-200 dark:border-gray-700">
      <div class="max-w-7xl mx-auto px-6 py-6">
        <div class="flex items-center justify-between">
          <div class="flex items-center space-x-4">
            <router-link
              to="/vpn"
              class="p-2 hover:bg-gray-100 dark:hover:bg-gray-800 rounded-lg transition-colors"
            >
              <svg class="h-5 w-5 text-gray-400" fill="none" viewBox="0 0 24 24" stroke-width="1.5" stroke="currentColor">
                <path stroke-linecap="round" stroke-linejoin="round" d="M10.5 19.5L3 12m0 0l7.5-7.5M3 12h18" />
              </svg>
            </router-link>
            <div class="flex items-center space-x-3">
              <div class="w-10 h-10 bg-purple-600 rounded-lg flex items-center justify-center">
                <svg class="w-6 h-6 text-white" fill="none" viewBox="0 0 24 24" stroke-width="1.5" stroke="currentColor">
                  <path stroke-linecap="round" stroke-linejoin="round" d="M16.5 10.5V6.75a4.5 4.5 0 10-9 0v3.75m-.75 11.25h10.5a2.25 2.25 0 002.25-2.25v-6.75a2.25 2.25 0 00-2.25-2.25H6.75a2.25 2.25 0 00-2.25 2.25v6.75a2.25 2.25 0 002.25 2.25z" />
                </svg>
              </div>
              <div>
                <h1 class="text-2xl font-semibold text-gray-900 dark:text-white">
                  PKI Management
                </h1>
                <p class="text-sm text-gray-600 dark:text-gray-400">
                  Manage Certificate Authorities and PKI infrastructure
                </p>
              </div>
            </div>
          </div>
          <div class="flex items-center space-x-3">
            <span class="inline-flex items-center rounded-md bg-indigo-50 dark:bg-indigo-900/30 px-2.5 py-1 text-xs font-medium text-indigo-700 dark:text-indigo-300 ring-1 ring-inset ring-indigo-700/10">
              OpenVPN
            </span>
            <button
              @click="showCreateModal = true"
              class="inline-flex items-center gap-x-1.5 rounded-md bg-purple-600 px-3 py-2 text-sm font-semibold text-white shadow-sm hover:bg-purple-500"
            >
              <PlusIcon class="-ml-0.5 h-5 w-5" />
              Create CA
            </button>
          </div>
        </div>
      </div>
    </div>

    <div class="max-w-7xl mx-auto px-6 py-8">
      <!-- Stats Cards -->
      <div class="grid grid-cols-1 md:grid-cols-3 gap-6 mb-8">
        <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 p-6">
          <div class="flex items-center justify-between">
            <div>
              <p class="text-sm font-medium text-gray-500 dark:text-gray-400">Certificate Authorities</p>
              <p class="mt-2 text-3xl font-bold text-gray-900 dark:text-white">{{ stats.total }}</p>
            </div>
            <div class="p-2.5 bg-purple-100 dark:bg-purple-900/30 rounded-lg">
              <svg class="h-7 w-7 text-purple-600 dark:text-purple-400" fill="none" viewBox="0 0 24 24" stroke-width="1.5" stroke="currentColor">
                <path stroke-linecap="round" stroke-linejoin="round" d="M16.5 10.5V6.75a4.5 4.5 0 10-9 0v3.75m-.75 11.25h10.5a2.25 2.25 0 002.25-2.25v-6.75a2.25 2.25 0 00-2.25-2.25H6.75a2.25 2.25 0 00-2.25 2.25v6.75a2.25 2.25 0 002.25 2.25z" />
              </svg>
            </div>
          </div>
        </div>

        <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 p-6">
          <div class="flex items-center justify-between">
            <div>
              <p class="text-sm font-medium text-gray-500 dark:text-gray-400">Certificates Issued</p>
              <p class="mt-2 text-3xl font-bold text-green-600 dark:text-green-400">{{ stats.issued }}</p>
            </div>
            <div class="p-2.5 bg-green-100 dark:bg-green-900/30 rounded-lg">
              <svg class="h-7 w-7 text-green-600 dark:text-green-400" fill="none" viewBox="0 0 24 24" stroke-width="1.5" stroke="currentColor">
                <path stroke-linecap="round" stroke-linejoin="round" d="M9 12.75L11.25 15 15 9.75M21 12a9 9 0 11-18 0 9 9 0 0118 0z" />
              </svg>
            </div>
          </div>
        </div>

        <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 p-6">
          <div class="flex items-center justify-between">
            <div>
              <p class="text-sm font-medium text-gray-500 dark:text-gray-400">Revoked</p>
              <p class="mt-2 text-3xl font-bold text-red-600 dark:text-red-400">{{ stats.revoked }}</p>
            </div>
            <div class="p-2.5 bg-red-100 dark:bg-red-900/30 rounded-lg">
              <svg class="h-7 w-7 text-red-600 dark:text-red-400" fill="none" viewBox="0 0 24 24" stroke-width="1.5" stroke="currentColor">
                <path stroke-linecap="round" stroke-linejoin="round" d="M18.364 18.364A9 9 0 005.636 5.636m12.728 12.728A9 9 0 015.636 5.636m12.728 12.728L5.636 5.636" />
              </svg>
            </div>
          </div>
        </div>
      </div>

      <!-- CAs List -->
      <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700">
        <div class="px-6 py-4 border-b border-gray-200 dark:border-gray-700">
          <h2 class="text-lg font-semibold text-gray-900 dark:text-white">Certificate Authorities</h2>
        </div>

        <div v-if="loading" class="p-12 text-center">
          <div class="inline-block h-8 w-8 animate-spin rounded-full border-4 border-solid border-purple-600 border-r-transparent"></div>
          <p class="mt-4 text-sm text-gray-500 dark:text-gray-400">Loading CAs...</p>
        </div>

        <div v-else-if="cas.length === 0" class="p-12 text-center">
          <svg class="mx-auto h-12 w-12 text-gray-400" fill="none" viewBox="0 0 24 24" stroke-width="1.5" stroke="currentColor">
            <path stroke-linecap="round" stroke-linejoin="round" d="M16.5 10.5V6.75a4.5 4.5 0 10-9 0v3.75m-.75 11.25h10.5a2.25 2.25 0 002.25-2.25v-6.75a2.25 2.25 0 00-2.25-2.25H6.75a2.25 2.25 0 00-2.25 2.25v6.75a2.25 2.25 0 002.25 2.25z" />
          </svg>
          <h3 class="mt-2 text-sm font-medium text-gray-900 dark:text-white">No Certificate Authorities</h3>
          <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">Get started by creating a new CA.</p>
          <div class="mt-6">
            <button
              @click="showCreateModal = true"
              class="inline-flex items-center rounded-md bg-purple-600 px-3 py-2 text-sm font-semibold text-white shadow-sm hover:bg-purple-500"
            >
              <PlusIcon class="-ml-0.5 mr-1.5 h-5 w-5" />
              Create CA
            </button>
          </div>
        </div>

        <div v-else class="divide-y divide-gray-200 dark:divide-gray-700">
          <div v-for="ca in cas" :key="ca.id" class="p-6 hover:bg-gray-50 dark:hover:bg-gray-700/50 transition-colors">
            <div class="flex items-start justify-between">
              <div class="flex-1">
                <router-link :to="`/vpn/openvpn/pki/cas/${ca.id}`" class="text-lg font-medium text-indigo-600 dark:text-indigo-400 hover:text-indigo-900">
                  {{ ca.name }}
                </router-link>
                <dl class="mt-2 grid grid-cols-1 gap-x-4 gap-y-2 sm:grid-cols-3">
                  <div>
                    <dt class="text-sm font-medium text-gray-500 dark:text-gray-400">Agent</dt>
                    <dd class="mt-1 text-sm text-gray-900 dark:text-gray-300">{{ ca.agent_id }}</dd>
                  </div>
                  <div>
                    <dt class="text-sm font-medium text-gray-500 dark:text-gray-400">Key Size</dt>
                    <dd class="mt-1 text-sm text-gray-900 dark:text-gray-300">{{ ca.key_size }} bit</dd>
                  </div>
                  <div>
                    <dt class="text-sm font-medium text-gray-500 dark:text-gray-400">Serial</dt>
                    <dd class="mt-1 text-sm text-gray-900 dark:text-gray-300">#{{ ca.ca_serial }}</dd>
                  </div>
                </dl>
              </div>
              <button class="ml-4 text-sm text-indigo-600 hover:text-indigo-900 dark:text-indigo-400 dark:hover:text-indigo-300">
                Manage
              </button>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- Create CA Modal -->
    <div v-if="showCreateModal" class="fixed inset-0 bg-gray-500 bg-opacity-75 flex items-center justify-center z-50 p-4">
      <div class="bg-white dark:bg-gray-800 rounded-lg max-w-2xl w-full mx-4 max-h-[90vh] overflow-y-auto">
        <div class="sticky top-0 bg-white dark:bg-gray-800 px-6 py-4 border-b border-gray-200 dark:border-gray-700">
          <div class="flex items-center justify-between">
            <h3 class="text-lg font-medium text-gray-900 dark:text-white">Create Certificate Authority</h3>
            <button @click="closeCreateModal" class="text-gray-400 hover:text-gray-500">
              <XMarkIcon class="h-6 w-6" />
            </button>
          </div>
        </div>

        <form @submit.prevent="submitCreate" class="p-6 space-y-6">
          <!-- Agent Selection -->
          <div>
            <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-2">
              Agent <span class="text-red-500">*</span>
            </label>
            <select
              v-model="formData.agent_id"
              required
              class="w-full rounded-md border-gray-300 dark:border-gray-600 bg-white dark:bg-gray-700 text-gray-900 dark:text-white shadow-sm focus:border-purple-500 focus:ring-purple-500"
            >
              <option value="">Select agent...</option>
              <option value="agent-privycs-dev">agent-privycs-dev</option>
            </select>
          </div>

          <!-- CA Name -->
          <div>
            <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-2">
              CA Name <span class="text-red-500">*</span>
            </label>
            <input
              v-model="formData.name"
              type="text"
              required
              placeholder="Privycs OpenVPN CA"
              class="w-full rounded-md border-gray-300 dark:border-gray-600 bg-white dark:bg-gray-700 text-gray-900 dark:text-white shadow-sm focus:border-purple-500 focus:ring-purple-500"
            />
          </div>

          <!-- Organization Details -->
          <div class="grid grid-cols-2 gap-4">
            <div>
              <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-2">
                Organization <span class="text-red-500">*</span>
              </label>
              <input
                v-model="formData.organization"
                type="text"
                required
                placeholder="Privycs Inc"
                class="w-full rounded-md border-gray-300 dark:border-gray-600 bg-white dark:bg-gray-700 text-gray-900 dark:text-white shadow-sm focus:border-purple-500 focus:ring-purple-500"
              />
            </div>
            <div>
              <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-2">
                Organizational Unit
              </label>
              <input
                v-model="formData.organizational_unit"
                type="text"
                placeholder="IT Security"
                class="w-full rounded-md border-gray-300 dark:border-gray-600 bg-white dark:bg-gray-700 text-gray-900 dark:text-white shadow-sm focus:border-purple-500 focus:ring-purple-500"
              />
            </div>
          </div>

          <!-- Location -->
          <div class="grid grid-cols-3 gap-4">
            <div>
              <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-2">
                Country <span class="text-red-500">*</span>
              </label>
              <input
                v-model="formData.country"
                type="text"
                required
                maxlength="2"
                placeholder="US"
                class="w-full rounded-md border-gray-300 dark:border-gray-600 bg-white dark:bg-gray-700 text-gray-900 dark:text-white shadow-sm focus:border-purple-500 focus:ring-purple-500"
              />
              <p class="mt-1 text-xs text-gray-500 dark:text-gray-400">2-letter code</p>
            </div>
            <div>
              <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-2">
                State/Province
              </label>
              <input
                v-model="formData.state"
                type="text"
                placeholder="California"
                class="w-full rounded-md border-gray-300 dark:border-gray-600 bg-white dark:bg-gray-700 text-gray-900 dark:text-white shadow-sm focus:border-purple-500 focus:ring-purple-500"
              />
            </div>
            <div>
              <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-2">
                City
              </label>
              <input
                v-model="formData.city"
                type="text"
                placeholder="San Francisco"
                class="w-full rounded-md border-gray-300 dark:border-gray-600 bg-white dark:bg-gray-700 text-gray-900 dark:text-white shadow-sm focus:border-purple-500 focus:ring-purple-500"
              />
            </div>
          </div>

          <!-- Email -->
          <div>
            <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-2">
              Email <span class="text-red-500">*</span>
            </label>
            <input
              v-model="formData.email"
              type="email"
              required
              placeholder="admin@privycs.com"
              class="w-full rounded-md border-gray-300 dark:border-gray-600 bg-white dark:bg-gray-700 text-gray-900 dark:text-white shadow-sm focus:border-purple-500 focus:ring-purple-500"
            />
          </div>

          <!-- Key Settings -->
          <div class="grid grid-cols-2 gap-4">
            <div>
              <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-2">
                Key Size <span class="text-red-500">*</span>
              </label>
              <select
                v-model.number="formData.key_size"
                required
                class="w-full rounded-md border-gray-300 dark:border-gray-600 bg-white dark:bg-gray-700 text-gray-900 dark:text-white shadow-sm focus:border-purple-500 focus:ring-purple-500"
              >
                <option :value="2048">2048 bit</option>
                <option :value="3072">3072 bit</option>
                <option :value="4096">4096 bit (recommended)</option>
              </select>
            </div>
            <div>
              <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-2">
                Validity (days) <span class="text-red-500">*</span>
              </label>
              <input
                v-model.number="formData.validity_days"
                type="number"
                required
                min="1"
                placeholder="3650"
                class="w-full rounded-md border-gray-300 dark:border-gray-600 bg-white dark:bg-gray-700 text-gray-900 dark:text-white shadow-sm focus:border-purple-500 focus:ring-purple-500"
              />
              <p class="mt-1 text-xs text-gray-500 dark:text-gray-400">Default: 10 years</p>
            </div>
          </div>

          <!-- Actions -->
          <div class="flex justify-end space-x-3 pt-4 border-t border-gray-200 dark:border-gray-700">
            <button
              type="button"
              @click="closeCreateModal"
              class="px-4 py-2 text-sm font-medium text-gray-700 dark:text-gray-300 bg-white dark:bg-gray-700 border border-gray-300 dark:border-gray-600 rounded-md hover:bg-gray-50 dark:hover:bg-gray-600"
            >
              Cancel
            </button>
            <button
              type="submit"
              :disabled="creating"
              class="px-4 py-2 text-sm font-medium text-white bg-purple-600 rounded-md hover:bg-purple-500 disabled:opacity-50 disabled:cursor-not-allowed"
            >
              {{ creating ? 'Creating CA...' : 'Create CA' }}
            </button>
          </div>
        </form>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { PlusIcon, XMarkIcon } from '@heroicons/vue/24/outline'
import { getOpenVPNCAs, createOpenVPNCA } from '@/services/openvpnApi'

const loading = ref(true)
const cas = ref([])
const showCreateModal = ref(false)
const creating = ref(false)

const formData = ref({
  agent_id: '',
  name: '',
  organization: '',
  organizational_unit: '',
  country: '',
  state: '',
  city: '',
  email: '',
  key_size: 4096,
  validity_days: 3650
})

const stats = ref({
  total: 0,
  issued: 0,
  revoked: 0
})

const loadCAs = async () => {
  try {
    loading.value = true
    const response = await getOpenVPNCAs()

    // OpenVPN API returns data directly (not wrapped)
    if (response && response.cas) {
      cas.value = response.cas || []
      stats.value.total = response.total || 0
      // Issued and revoked stats would come from additional API calls
    }
  } catch (error) {
    console.error('Failed to load OpenVPN CAs:', error)
  } finally {
    loading.value = false
  }
}

const closeCreateModal = () => {
  showCreateModal.value = false
  // Reset form
  formData.value = {
    agent_id: '',
    name: '',
    organization: '',
    organizational_unit: '',
    country: '',
    state: '',
    city: '',
    email: '',
    key_size: 4096,
    validity_days: 3650
  }
}

const submitCreate = async () => {
  try {
    creating.value = true

    await createOpenVPNCA(formData.value)

    // Success - reload CAs and close modal
    await loadCAs()
    closeCreateModal()
  } catch (error) {
    console.error('Failed to create OpenVPN CA:', error)
    alert('Failed to create CA: ' + (error.message || 'Unknown error'))
  } finally {
    creating.value = false
  }
}

onMounted(() => {
  loadCAs()
})
</script>

<template>
  <TransitionRoot as="template" :show="isOpen">
    <Dialog class="relative z-[9999]" @close="handleClose">
      <TransitionChild
        as="template"
        enter="ease-out duration-300"
        enter-from="opacity-0"
        enter-to="opacity-100"
        leave="ease-in duration-200"
        leave-from="opacity-100"
        leave-to="opacity-0"
      >
        <div class="fixed inset-0 bg-gray-500 bg-opacity-75 transition-opacity" />
      </TransitionChild>

      <div class="fixed inset-0 z-10 w-screen overflow-y-auto">
        <div class="flex min-h-full items-end justify-center p-4 text-center sm:items-center sm:p-0">
          <TransitionChild
            as="template"
            enter="ease-out duration-300"
            enter-from="opacity-0 translate-y-4 sm:translate-y-0 sm:scale-95"
            enter-to="opacity-100 translate-y-0 sm:scale-100"
            leave="ease-in duration-200"
            leave-from="opacity-100 translate-y-0 sm:scale-100"
            leave-to="opacity-0 translate-y-4 sm:translate-y-0 sm:scale-95"
          >
            <DialogPanel class="relative transform overflow-hidden rounded-lg bg-white dark:bg-gray-800 px-4 pb-4 pt-5 text-left shadow-xl transition-all sm:my-8 sm:w-full sm:max-w-3xl sm:p-6 border border-gray-200 dark:border-gray-700">
              <!-- Header -->
              <div class="flex items-start justify-between mb-6">
                <div class="flex items-center space-x-3">
                  <div class="flex-shrink-0">
                    <div class="w-10 h-10 bg-blue-600 rounded-lg flex items-center justify-center">
                      <svg class="w-6 h-6 text-white" fill="none" viewBox="0 0 24 24" stroke-width="1.5" stroke="currentColor">
                        <path stroke-linecap="round" stroke-linejoin="round" d="M9 12h3.75M9 15h3.75M9 18h3.75m3 .75H18a2.25 2.25 0 002.25-2.25V6.108c0-1.135-.845-2.098-1.976-2.192a48.424 48.424 0 00-1.123-.08m-5.801 0c-.065.21-.1.433-.1.664 0 .414.336.75.75.75h4.5a.75.75 0 00.75-.75 2.25 2.25 0 00-.1-.664m-5.8 0A2.251 2.251 0 0113.5 2.25H15c1.012 0 1.867.668 2.15 1.586m-5.8 0c-.376.023-.75.05-1.124.08C9.095 4.01 8.25 4.973 8.25 6.108V8.25m0 0H4.875c-.621 0-1.125.504-1.125 1.125v11.25c0 .621.504 1.125 1.125 1.125h9.75c.621 0 1.125-.504 1.125-1.125V9.375c0-.621-.504-1.125-1.125-1.125H8.25zM6.75 12h.008v.008H6.75V12zm0 3h.008v.008H6.75V15zm0 3h.008v.008H6.75V18z" />
                      </svg>
                    </div>
                  </div>
                  <div>
                    <DialogTitle as="h3" class="text-lg font-semibold leading-6 text-gray-900 dark:text-white">
                      Manage Whitelist & Blacklist
                    </DialogTitle>
                    <p class="text-sm text-gray-500 dark:text-gray-400">
                      Configure allowed and blocked network subnets
                    </p>
                  </div>
                </div>
                <button
                  @click="handleClose"
                  type="button"
                  class="rounded-md text-gray-400 hover:text-gray-500 dark:hover:text-gray-300 focus:outline-none transition-colors"
                >
                  <XMarkIcon class="h-6 w-6" aria-hidden="true" />
                </button>
              </div>

              <!-- Content -->
              <div class="space-y-6">
                <!-- Whitelist Section -->
                <div>
                  <div class="flex items-center justify-between mb-3">
                    <h4 class="text-sm font-semibold text-gray-900 dark:text-white flex items-center">
                      <span class="inline-flex items-center rounded-md bg-green-50 dark:bg-green-900/20 px-2 py-1 text-xs font-medium text-green-700 dark:text-green-400 ring-1 ring-inset ring-green-600/20 dark:ring-green-500/30 mr-2">
                        Allowed
                      </span>
                      Whitelist Subnets
                    </h4>
                  </div>

                  <!-- Add Whitelist Input -->
                  <div class="flex gap-2 mb-3">
                    <div class="flex-1">
                      <input
                        v-model="newWhitelistSubnet"
                        @keyup.enter="addToWhitelist"
                        type="text"
                        placeholder="e.g., 192.168.1.0/24"
                        :class="[
                          'block w-full rounded-md border-0 py-1.5 px-3 text-gray-900 dark:text-white shadow-sm ring-1 ring-inset placeholder:text-gray-400 dark:placeholder:text-gray-500 focus:ring-2 focus:ring-inset focus:ring-green-600 sm:text-sm sm:leading-6 transition-colors',
                          whitelistError ? 'ring-red-300 dark:ring-red-700 bg-red-50 dark:bg-red-900/10' : 'ring-gray-300 dark:ring-gray-600 bg-white dark:bg-gray-700'
                        ]"
                      />
                      <p v-if="whitelistError" class="mt-1 text-xs text-red-600 dark:text-red-400">
                        {{ whitelistError }}
                      </p>
                    </div>
                    <button
                      @click="addToWhitelist"
                      :disabled="loading || !newWhitelistSubnet"
                      type="button"
                      class="inline-flex items-center rounded-md bg-green-600 px-3 py-2 text-sm font-semibold text-white shadow-sm hover:bg-green-500 focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-green-600 transition-colors disabled:opacity-50 disabled:cursor-not-allowed"
                    >
                      <svg class="-ml-0.5 mr-1.5 h-5 w-5" viewBox="0 0 20 20" fill="currentColor">
                        <path d="M10.75 4.75a.75.75 0 00-1.5 0v4.5h-4.5a.75.75 0 000 1.5h4.5v4.5a.75.75 0 001.5 0v-4.5h4.5a.75.75 0 000-1.5h-4.5v-4.5z" />
                      </svg>
                      Add
                    </button>
                  </div>

                  <!-- Whitelist Items -->
                  <div v-if="config && config.allowed_subnets && config.allowed_subnets.length > 0" class="space-y-2">
                    <div
                      v-for="(subnet, index) in config.allowed_subnets"
                      :key="'whitelist-' + index"
                      class="flex items-center justify-between bg-green-50 dark:bg-green-900/10 rounded-lg px-4 py-2 border border-green-200 dark:border-green-800"
                    >
                      <span class="text-sm font-mono text-gray-900 dark:text-white">{{ subnet }}</span>
                      <button
                        @click="removeFromWhitelist(subnet)"
                        :disabled="loading"
                        type="button"
                        class="text-red-600 dark:text-red-400 hover:text-red-700 dark:hover:text-red-300 transition-colors disabled:opacity-50"
                      >
                        <XMarkIcon class="h-5 w-5" />
                      </button>
                    </div>
                  </div>
                  <p v-else class="text-sm text-gray-500 dark:text-gray-400 italic">
                    No whitelist subnets configured
                  </p>
                </div>

                <!-- Blacklist Section -->
                <div class="border-t border-gray-200 dark:border-gray-700 pt-6">
                  <div class="flex items-center justify-between mb-3">
                    <h4 class="text-sm font-semibold text-gray-900 dark:text-white flex items-center">
                      <span class="inline-flex items-center rounded-md bg-red-50 dark:bg-red-900/20 px-2 py-1 text-xs font-medium text-red-700 dark:text-red-400 ring-1 ring-inset ring-red-600/20 dark:ring-red-500/30 mr-2">
                        Blocked
                      </span>
                      Blacklist Subnets
                    </h4>
                  </div>

                  <!-- Add Blacklist Input -->
                  <div class="flex gap-2 mb-3">
                    <div class="flex-1">
                      <input
                        v-model="newBlacklistSubnet"
                        @keyup.enter="addToBlacklist"
                        type="text"
                        placeholder="e.g., 10.0.0.0/8"
                        :class="[
                          'block w-full rounded-md border-0 py-1.5 px-3 text-gray-900 dark:text-white shadow-sm ring-1 ring-inset placeholder:text-gray-400 dark:placeholder:text-gray-500 focus:ring-2 focus:ring-inset focus:ring-red-600 sm:text-sm sm:leading-6 transition-colors',
                          blacklistError ? 'ring-red-300 dark:ring-red-700 bg-red-50 dark:bg-red-900/10' : 'ring-gray-300 dark:ring-gray-600 bg-white dark:bg-gray-700'
                        ]"
                      />
                      <p v-if="blacklistError" class="mt-1 text-xs text-red-600 dark:text-red-400">
                        {{ blacklistError }}
                      </p>
                    </div>
                    <button
                      @click="addToBlacklist"
                      :disabled="loading || !newBlacklistSubnet"
                      type="button"
                      class="inline-flex items-center rounded-md bg-red-600 px-3 py-2 text-sm font-semibold text-white shadow-sm hover:bg-red-500 focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-red-600 transition-colors disabled:opacity-50 disabled:cursor-not-allowed"
                    >
                      <svg class="-ml-0.5 mr-1.5 h-5 w-5" viewBox="0 0 20 20" fill="currentColor">
                        <path d="M10.75 4.75a.75.75 0 00-1.5 0v4.5h-4.5a.75.75 0 000 1.5h4.5v4.5a.75.75 0 001.5 0v-4.5h4.5a.75.75 0 000-1.5h-4.5v-4.5z" />
                      </svg>
                      Add
                    </button>
                  </div>

                  <!-- Blacklist Items -->
                  <div v-if="config && config.blocked_subnets && config.blocked_subnets.length > 0" class="space-y-2">
                    <div
                      v-for="(subnet, index) in config.blocked_subnets"
                      :key="'blacklist-' + index"
                      class="flex items-center justify-between bg-red-50 dark:bg-red-900/10 rounded-lg px-4 py-2 border border-red-200 dark:border-red-800"
                    >
                      <span class="text-sm font-mono text-gray-900 dark:text-white">{{ subnet }}</span>
                      <button
                        @click="removeFromBlacklist(subnet)"
                        :disabled="loading"
                        type="button"
                        class="text-red-600 dark:text-red-400 hover:text-red-700 dark:hover:text-red-300 transition-colors disabled:opacity-50"
                      >
                        <XMarkIcon class="h-5 w-5" />
                      </button>
                    </div>
                  </div>
                  <p v-else class="text-sm text-gray-500 dark:text-gray-400 italic">
                    No blacklist subnets configured
                  </p>
                </div>
              </div>

              <!-- Footer -->
              <div class="mt-6 flex justify-end">
                <button
                  @click="handleClose"
                  type="button"
                  class="rounded-md bg-white dark:bg-gray-700 px-3 py-2 text-sm font-semibold text-gray-900 dark:text-gray-100 shadow-sm ring-1 ring-inset ring-gray-300 dark:ring-gray-600 hover:bg-gray-50 dark:hover:bg-gray-600 transition-colors"
                >
                  Close
                </button>
              </div>
            </DialogPanel>
          </TransitionChild>
        </div>
      </div>
    </Dialog>
  </TransitionRoot>
</template>

<script setup>
import { ref, computed } from 'vue'
import { Dialog, DialogPanel, DialogTitle, TransitionChild, TransitionRoot } from '@headlessui/vue'
import { XMarkIcon } from '@heroicons/vue/24/outline'
import { useKillSwitchStore } from '@/stores/killSwitch'

const props = defineProps({
  isOpen: {
    type: Boolean,
    required: true
  },
  interfaceId: {
    type: String,
    required: true
  }
})

const emit = defineEmits(['close', 'updated'])

const killSwitchStore = useKillSwitchStore()
const loading = ref(false)
const newWhitelistSubnet = ref('')
const newBlacklistSubnet = ref('')
const whitelistError = ref(null)
const blacklistError = ref(null)

const config = computed(() => killSwitchStore.getConfigByInterface(props.interfaceId))

function validateCIDR(cidr) {
  // Basic CIDR validation
  const cidrRegex = /^(\d{1,3}\.){3}\d{1,3}\/\d{1,2}$/
  if (!cidrRegex.test(cidr)) {
    return 'Invalid CIDR format (e.g., 192.168.1.0/24)'
  }

  const [ip, prefix] = cidr.split('/')
  const octets = ip.split('.').map(Number)

  // Validate IP octets
  if (octets.some(octet => octet < 0 || octet > 255)) {
    return 'Invalid IP address'
  }

  // Validate prefix
  const prefixNum = parseInt(prefix)
  if (prefixNum < 0 || prefixNum > 32) {
    return 'Invalid CIDR prefix (must be 0-32)'
  }

  return null
}

async function addToWhitelist() {
  whitelistError.value = null

  const error = validateCIDR(newWhitelistSubnet.value)
  if (error) {
    whitelistError.value = error
    return
  }

  if (!config.value) return

  loading.value = true
  try {
    await killSwitchStore.addWhitelistSubnet(config.value.id, newWhitelistSubnet.value)
    newWhitelistSubnet.value = ''
    emit('updated')
  } catch (err) {
    whitelistError.value = err.message || 'Failed to add subnet'
  } finally {
    loading.value = false
  }
}

async function removeFromWhitelist(subnet) {
  if (!config.value) return

  loading.value = true
  try {
    await killSwitchStore.removeWhitelistSubnet(config.value.id, subnet)
    emit('updated')
  } catch (error) {
    console.error('Failed to remove from whitelist:', error)
  } finally {
    loading.value = false
  }
}

async function addToBlacklist() {
  blacklistError.value = null

  const error = validateCIDR(newBlacklistSubnet.value)
  if (error) {
    blacklistError.value = error
    return
  }

  if (!config.value) return

  loading.value = true
  try {
    await killSwitchStore.addBlacklistSubnet(config.value.id, newBlacklistSubnet.value)
    newBlacklistSubnet.value = ''
    emit('updated')
  } catch (err) {
    blacklistError.value = err.message || 'Failed to add subnet'
  } finally {
    loading.value = false
  }
}

async function removeFromBlacklist(subnet) {
  if (!config.value) return

  loading.value = true
  try {
    await killSwitchStore.removeBlacklistSubnet(config.value.id, subnet)
    emit('updated')
  } catch (error) {
    console.error('Failed to remove from blacklist:', error)
  } finally {
    loading.value = false
  }
}

function handleClose() {
  newWhitelistSubnet.value = ''
  newBlacklistSubnet.value = ''
  whitelistError.value = null
  blacklistError.value = null
  emit('close')
}
</script>

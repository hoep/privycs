<template>
  <TransitionRoot as="template" :show="open">
    <Dialog as="div" class="relative z-50" @close="closeModal">
      <TransitionChild
        as="template"
        enter="ease-out duration-300"
        enter-from="opacity-0"
        enter-to="opacity-100"
        leave="ease-in duration-200"
        leave-from="opacity-100"
        leave-to="opacity-0"
      >
        <div class="fixed inset-0 bg-gray-500/75 dark:bg-gray-900/75 transition-opacity" />
      </TransitionChild>

      <div class="fixed inset-0 z-10 overflow-y-auto">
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
            <DialogPanel class="relative transform overflow-hidden rounded-lg bg-white dark:bg-gray-800 px-4 pb-4 pt-5 text-left shadow-xl transition-all sm:my-8 sm:w-full sm:max-w-2xl sm:p-6">
              <!-- Header -->
              <div class="absolute right-0 top-0 pr-4 pt-4">
                <button
                  type="button"
                  class="rounded-md bg-white dark:bg-gray-800 text-gray-400 hover:text-gray-500 focus:outline-none focus:ring-2 focus:ring-primary-500 focus:ring-offset-2"
                  @click="closeModal"
                >
                  <span class="sr-only">Close</span>
                  <XMarkIcon class="h-6 w-6" aria-hidden="true" />
                </button>
              </div>

              <div class="sm:flex sm:items-start">
                <div class="mx-auto flex h-12 w-12 flex-shrink-0 items-center justify-center rounded-full bg-primary-100 dark:bg-primary-900/20 sm:mx-0 sm:h-10 sm:w-10">
                  <Cog6ToothIcon class="h-6 w-6 text-primary-600 dark:text-primary-400" aria-hidden="true" />
                </div>
                <div class="mt-3 text-center sm:ml-4 sm:mt-0 sm:text-left w-full">
                  <DialogTitle as="h3" class="text-lg font-semibold leading-6 text-gray-900 dark:text-white">
                    Advanced Interface Configuration
                  </DialogTitle>
                  <div class="mt-2">
                    <p class="text-sm text-gray-500 dark:text-gray-400">
                      Configure Role and Mode for advanced WireGuard interface setup with automatic NAT configuration.
                    </p>
                  </div>
                </div>
              </div>

              <!-- Form Content -->
              <form @submit.prevent="handleSubmit" class="mt-6 space-y-6">
                <!-- Interface Role Selection -->
                <div>
                  <label class="text-base font-semibold text-gray-900 dark:text-white">Interface Role</label>
                  <p class="text-sm text-gray-500 dark:text-gray-400 mb-3">
                    Select the primary purpose of this interface
                  </p>
                  <fieldset>
                    <legend class="sr-only">Interface Role</legend>
                    <div class="space-y-3">
                      <div
                        v-for="role in roles"
                        :key="role.id"
                        class="relative flex items-start rounded-lg border p-4 cursor-pointer hover:bg-gray-50 dark:hover:bg-gray-700/50 transition-colors"
                        :class="[
                          formData.role === role.id
                            ? 'border-primary-600 dark:border-primary-500 bg-primary-50 dark:bg-primary-900/20'
                            : 'border-gray-300 dark:border-gray-600'
                        ]"
                        @click="formData.role = role.id"
                      >
                        <div class="flex h-6 items-center">
                          <input
                            :id="role.id"
                            :value="role.id"
                            v-model="formData.role"
                            name="role"
                            type="radio"
                            class="h-4 w-4 border-gray-300 text-primary-600 focus:ring-primary-600"
                          />
                        </div>
                        <div class="ml-3 flex-1">
                          <label :for="role.id" class="block text-sm font-medium text-gray-900 dark:text-white cursor-pointer">
                            {{ role.name }}
                          </label>
                          <p class="text-xs text-gray-500 dark:text-gray-400 mt-1">
                            {{ role.description }}
                          </p>
                          <div class="mt-2 flex items-center gap-2">
                            <span
                              v-if="role.natBehavior === 'always'"
                              class="inline-flex items-center rounded-md bg-green-50 dark:bg-green-900/20 px-2 py-1 text-xs font-medium text-green-700 dark:text-green-400 ring-1 ring-inset ring-green-600/20 dark:ring-green-500/20"
                            >
                              <CheckCircleIcon class="h-3 w-3 mr-1" />
                              Always NAT
                            </span>
                            <span
                              v-else-if="role.natBehavior === 'never'"
                              class="inline-flex items-center rounded-md bg-gray-50 dark:bg-gray-700 px-2 py-1 text-xs font-medium text-gray-700 dark:text-gray-300 ring-1 ring-inset ring-gray-600/20 dark:ring-gray-500/20"
                            >
                              <XCircleIcon class="h-3 w-3 mr-1" />
                              No NAT
                            </span>
                            <span
                              v-else-if="role.natBehavior === 'selective'"
                              class="inline-flex items-center rounded-md bg-blue-50 dark:bg-blue-900/20 px-2 py-1 text-xs font-medium text-blue-700 dark:text-blue-400 ring-1 ring-inset ring-blue-600/20 dark:ring-blue-500/20"
                            >
                              <AdjustmentsHorizontalIcon class="h-3 w-3 mr-1" />
                              Selective NAT
                            </span>
                          </div>
                        </div>
                      </div>
                    </div>
                  </fieldset>
                </div>

                <!-- Interface Mode Selection -->
                <div>
                  <label class="text-base font-semibold text-gray-900 dark:text-white">Interface Mode</label>
                  <p class="text-sm text-gray-500 dark:text-gray-400 mb-3">
                    Select how this interface connects to the network
                  </p>
                  <fieldset>
                    <legend class="sr-only">Interface Mode</legend>
                    <div class="space-y-3">
                      <div
                        v-for="mode in modes"
                        :key="mode.id"
                        class="relative flex items-start rounded-lg border p-4 cursor-pointer hover:bg-gray-50 dark:hover:bg-gray-700/50 transition-colors"
                        :class="[
                          formData.mode === mode.id
                            ? 'border-primary-600 dark:border-primary-500 bg-primary-50 dark:bg-primary-900/20'
                            : 'border-gray-300 dark:border-gray-600'
                        ]"
                        @click="formData.mode = mode.id"
                      >
                        <div class="flex h-6 items-center">
                          <input
                            :id="mode.id"
                            :value="mode.id"
                            v-model="formData.mode"
                            name="mode"
                            type="radio"
                            class="h-4 w-4 border-gray-300 text-primary-600 focus:ring-primary-600"
                          />
                        </div>
                        <div class="ml-3 flex-1">
                          <label :for="mode.id" class="block text-sm font-medium text-gray-900 dark:text-white cursor-pointer">
                            {{ mode.name }}
                          </label>
                          <p class="text-xs text-gray-500 dark:text-gray-400 mt-1">
                            {{ mode.description }}
                          </p>
                        </div>
                      </div>
                    </div>
                  </fieldset>
                </div>

                <!-- NAT Configuration -->
                <div class="rounded-lg border border-gray-300 dark:border-gray-600 p-4 bg-gray-50 dark:bg-gray-700/50">
                  <div class="flex items-center justify-between mb-3">
                    <div>
                      <h4 class="text-sm font-medium text-gray-900 dark:text-white">NAT Configuration</h4>
                      <p class="text-xs text-gray-500 dark:text-gray-400 mt-1">
                        {{ natConfigDescription }}
                      </p>
                    </div>
                    <span
                      class="inline-flex items-center rounded-md px-2 py-1 text-xs font-medium ring-1 ring-inset"
                      :class="natEnabled ? 'bg-green-50 dark:bg-green-900/20 text-green-700 dark:text-green-400 ring-green-600/20 dark:ring-green-500/20' : 'bg-gray-50 dark:bg-gray-700 text-gray-700 dark:text-gray-300 ring-gray-600/20 dark:ring-gray-500/20'"
                    >
                      {{ natEnabled ? 'Enabled' : 'Disabled' }}
                    </span>
                  </div>

                  <div v-if="natEnabled" class="space-y-3">
                    <div class="flex items-center justify-between">
                      <label for="ipv4-nat" class="text-sm font-medium text-gray-900 dark:text-white">
                        IPv4 NAT
                      </label>
                      <button
                        type="button"
                        :class="[
                          formData.natConfig.enableIPv4NAT ? 'bg-primary-600' : 'bg-gray-200 dark:bg-gray-700',
                          'relative inline-flex h-6 w-11 flex-shrink-0 cursor-pointer rounded-full border-2 border-transparent transition-colors duration-200 ease-in-out focus:outline-none focus:ring-2 focus:ring-primary-600 focus:ring-offset-2'
                        ]"
                        role="switch"
                        :aria-checked="formData.natConfig.enableIPv4NAT"
                        @click="formData.natConfig.enableIPv4NAT = !formData.natConfig.enableIPv4NAT"
                      >
                        <span
                          aria-hidden="true"
                          :class="[
                            formData.natConfig.enableIPv4NAT ? 'translate-x-5' : 'translate-x-0',
                            'pointer-events-none inline-block h-5 w-5 transform rounded-full bg-white shadow ring-0 transition duration-200 ease-in-out'
                          ]"
                        />
                      </button>
                    </div>

                    <div class="flex items-center justify-between">
                      <label for="ipv6-nat" class="text-sm font-medium text-gray-900 dark:text-white">
                        IPv6 NAT
                      </label>
                      <button
                        type="button"
                        :class="[
                          formData.natConfig.enableIPv6NAT ? 'bg-primary-600' : 'bg-gray-200 dark:bg-gray-700',
                          'relative inline-flex h-6 w-11 flex-shrink-0 cursor-pointer rounded-full border-2 border-transparent transition-colors duration-200 ease-in-out focus:outline-none focus:ring-2 focus:ring-primary-600 focus:ring-offset-2'
                        ]"
                        role="switch"
                        :aria-checked="formData.natConfig.enableIPv6NAT"
                        @click="formData.natConfig.enableIPv6NAT = !formData.natConfig.enableIPv6NAT"
                      >
                        <span
                          aria-hidden="true"
                          :class="[
                            formData.natConfig.enableIPv6NAT ? 'translate-x-5' : 'translate-x-0',
                            'pointer-events-none inline-block h-5 w-5 transform rounded-full bg-white shadow ring-0 transition duration-200 ease-in-out'
                          ]"
                        />
                      </button>
                    </div>
                  </div>
                </div>

                <!-- Action Buttons -->
                <div class="mt-6 flex gap-3 justify-end">
                  <button
                    type="button"
                    class="rounded-md bg-white dark:bg-gray-700 px-3 py-2 text-sm font-semibold text-gray-900 dark:text-white shadow-sm ring-1 ring-inset ring-gray-300 dark:ring-gray-600 hover:bg-gray-50 dark:hover:bg-gray-600"
                    @click="closeModal"
                  >
                    Cancel
                  </button>
                  <button
                    type="submit"
                    class="inline-flex justify-center rounded-md bg-primary-600 px-3 py-2 text-sm font-semibold text-white shadow-sm hover:bg-primary-500 focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary-600"
                  >
                    Apply Configuration
                  </button>
                </div>
              </form>
            </DialogPanel>
          </TransitionChild>
        </div>
      </div>
    </Dialog>
  </TransitionRoot>
</template>

<script setup>
import { ref, computed, watch } from 'vue'
import { Dialog, DialogPanel, DialogTitle, TransitionChild, TransitionRoot } from '@headlessui/vue'
import {
  XMarkIcon,
  Cog6ToothIcon,
  CheckCircleIcon,
  XCircleIcon,
  AdjustmentsHorizontalIcon
} from '@heroicons/vue/24/outline'

const props = defineProps({
  open: {
    type: Boolean,
    required: true
  },
  initialData: {
    type: Object,
    default: () => ({
      role: 'server',
      mode: 'server',
      natConfig: {
        enableIPv4NAT: true,
        enableIPv6NAT: false
      }
    })
  }
})

const emit = defineEmits(['close', 'submit'])

const formData = ref({
  role: props.initialData.role || 'server',
  mode: props.initialData.mode || 'server',
  natConfig: {
    enableIPv4NAT: props.initialData.natConfig?.enableIPv4NAT ?? true,
    enableIPv6NAT: props.initialData.natConfig?.enableIPv6NAT ?? false
  }
})

const roles = [
  {
    id: 'server',
    name: 'Server Role',
    description: 'VPN server providing internet access to clients. Always enables NAT for client internet routing.',
    natBehavior: 'always'
  },
  {
    id: 'routing',
    name: 'Routing Role',
    description: 'Site-to-site VPN router. Preserves source IPs, never uses NAT for transparent routing.',
    natBehavior: 'never'
  },
  {
    id: 'overlay',
    name: 'Overlay Role',
    description: 'Mesh network node. Uses selective NAT only in client mode when acting as exit node.',
    natBehavior: 'selective'
  }
]

const modes = [
  {
    id: 'server',
    name: 'Server Mode',
    description: 'Listen for incoming connections. Requires ListenPort configuration.'
  },
  {
    id: 'client',
    name: 'Client Mode',
    description: 'Connect to remote peer. Requires endpoint configuration, no listen port.'
  },
  {
    id: 'hybrid',
    name: 'Hybrid Mode',
    description: 'Both listen and connect. Requires both ListenPort and at least one peer endpoint.'
  }
]

const natEnabled = computed(() => {
  const role = formData.value.role
  const mode = formData.value.mode

  // Server role: Always NAT (all modes)
  if (role === 'server') return true

  // Routing role: Never NAT (all modes)
  if (role === 'routing') return false

  // Overlay role: Only client mode (exit node)
  if (role === 'overlay' && mode === 'client') return true

  return false
})

const natConfigDescription = computed(() => {
  const role = formData.value.role
  const mode = formData.value.mode

  if (role === 'server') {
    return 'Server role always enables NAT for internet routing'
  }

  if (role === 'routing') {
    return 'Routing role never uses NAT to preserve source IPs'
  }

  if (role === 'overlay') {
    if (mode === 'client') {
      return 'Overlay client mode enables NAT as exit node'
    }
    return 'Overlay server/hybrid mode uses pure forwarding without NAT'
  }

  return 'NAT configuration based on Role and Mode combination'
})

// Auto-adjust NAT config when role/mode changes
watch([() => formData.value.role, () => formData.value.mode], () => {
  if (natEnabled.value) {
    formData.value.natConfig.enableIPv4NAT = true
  } else {
    formData.value.natConfig.enableIPv4NAT = false
    formData.value.natConfig.enableIPv6NAT = false
  }
})

const closeModal = () => {
  emit('close')
}

const handleSubmit = () => {
  emit('submit', {
    role: formData.value.role,
    mode: formData.value.mode,
    natConfig: natEnabled.value ? formData.value.natConfig : {
      enableIPv4NAT: false,
      enableIPv6NAT: false
    }
  })
  closeModal()
}
</script>

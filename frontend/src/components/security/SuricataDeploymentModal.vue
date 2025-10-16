<template>
  <TransitionRoot appear :show="true" as="template">
    <Dialog as="div" @close="handleClose" class="relative z-50">
      <TransitionChild
        as="template"
        enter="duration-300 ease-out"
        enter-from="opacity-0"
        enter-to="opacity-100"
        leave="duration-200 ease-in"
        leave-from="opacity-100"
        leave-to="opacity-0"
      >
        <div class="fixed inset-0 bg-black bg-opacity-25" />
      </TransitionChild>

      <div class="fixed inset-0 overflow-y-auto">
        <div class="flex min-h-full items-center justify-center p-4">
          <TransitionChild
            as="template"
            enter="duration-300 ease-out"
            enter-from="opacity-0 scale-95"
            enter-to="opacity-100 scale-100"
            leave="duration-200 ease-in"
            leave-from="opacity-100 scale-100"
            leave-to="opacity-0 scale-95"
          >
            <DialogPanel class="w-full max-w-2xl transform overflow-hidden rounded-2xl bg-white dark:bg-gray-800 shadow-xl transition-all">
              <!-- Header -->
              <div class="bg-gradient-to-r from-purple-600 to-pink-600 px-6 py-4">
                <div class="flex items-center justify-between">
                  <div class="flex items-center space-x-3">
                    <ShieldExclamationIcon class="h-8 w-8 text-white" />
                    <div>
                      <DialogTitle class="text-lg font-bold text-white">
                        Deploy Suricata IDS/IPS
                      </DialogTitle>
                      <p class="text-sm text-purple-100">Install and configure Suricata on agent</p>
                    </div>
                  </div>
                  <button
                    v-if="!isInstalling"
                    @click="handleClose"
                    class="text-white hover:text-gray-200 transition-colors"
                  >
                    <XMarkIcon class="h-6 w-6" />
                  </button>
                </div>
              </div>

              <!-- Configuration Form (if not installing) -->
              <div v-if="!isInstalling && !isCompleted" class="p-6 space-y-6">
                <!-- Interface Selection -->
                <div>
                  <label class="block text-sm font-medium text-gray-900 dark:text-white mb-2">
                    Network Interface *
                  </label>
                  <Menu as="div" class="relative">
                    <MenuButton class="inline-flex w-full justify-between gap-x-1.5 rounded-md bg-white dark:bg-gray-700 px-3 py-2 text-sm font-semibold text-gray-900 dark:text-white ring-1 ring-inset ring-gray-300 dark:ring-gray-600 hover:bg-gray-50 dark:hover:bg-gray-600">
                      <span v-if="selectedInterface">{{ selectedInterface.label }}</span>
                      <span v-else class="text-gray-500 dark:text-gray-400">Select network interface...</span>
                      <ChevronDownIcon class="-mr-1 h-5 w-5 text-gray-500" aria-hidden="true" />
                    </MenuButton>
                    <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform scale-100" leave-to-class="transform opacity-0 scale-95">
                      <MenuItems class="absolute left-0 z-10 mt-2 w-full origin-top-left divide-y divide-gray-200 dark:divide-gray-700 rounded-md bg-white dark:bg-gray-800 border border-gray-200 dark:border-gray-700 shadow-lg ring-1 ring-black ring-opacity-5 focus:outline-none">
                        <div class="py-1">
                          <MenuItem v-for="iface in availableInterfaces" :key="iface.name" v-slot="{ active }">
                            <button @click="selectInterface(iface)" :class="[active ? 'bg-gray-100 dark:bg-gray-700 text-gray-900 dark:text-white' : 'text-gray-700 dark:text-gray-300', 'group flex items-center px-4 py-2 text-sm w-full text-left']">
                              <component :is="iface.icon === 'GlobeAltIcon' ? GlobeAltIcon : ServerIcon" :class="[active ? 'text-purple-600 dark:text-purple-400' : 'text-gray-500 dark:text-gray-400', 'mr-3 h-5 w-5']" aria-hidden="true" />
                              <div class="flex-1">
                                <div class="font-medium">{{ iface.label }}</div>
                                <div class="text-xs text-gray-500 dark:text-gray-400">{{ iface.description }}</div>
                              </div>
                            </button>
                          </MenuItem>
                        </div>
                      </MenuItems>
                    </transition>
                  </Menu>
                  <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">
                    Interface to monitor for network traffic
                  </p>
                </div>

                <!-- Custom Interface Input -->
                <div v-if="showCustomInterface" class="ml-4">
                  <label class="block text-sm font-medium text-gray-900 dark:text-white mb-2">
                    Custom Interface Name *
                  </label>
                  <input
                    v-model="config.customInterface"
                    type="text"
                    placeholder="e.g., ens18, enp0s8, wlp3s0"
                    class="block w-full rounded-md border-gray-300 dark:border-gray-600 dark:bg-gray-700 dark:text-white shadow-sm focus:border-purple-500 focus:ring-purple-500"
                  />
                  <p class="mt-1 text-xs text-gray-500 dark:text-gray-400">
                    Enter the exact interface name from your system
                  </p>
                </div>

                <!-- Home Network CIDR -->
                <div>
                  <div class="flex items-center justify-between mb-2">
                    <label class="block text-sm font-medium text-gray-900 dark:text-white">
                      Home Network CIDR *
                    </label>
                    <button
                      type="button"
                      @click="addRFC1918Networks"
                      class="text-xs text-purple-600 dark:text-purple-400 hover:text-purple-700 dark:hover:text-purple-300 font-medium"
                    >
                      Add RFC1918 Private Networks
                    </button>
                  </div>
                  <textarea
                    v-model="config.home_net"
                    @input="validateCIDR"
                    rows="3"
                    placeholder="10.8.0.0/24&#10;192.168.1.0/24&#10;172.16.0.0/12"
                    class="block w-full rounded-md border-gray-300 dark:border-gray-600 dark:bg-gray-700 dark:text-white shadow-sm focus:border-purple-500 focus:ring-purple-500 font-mono text-sm"
                  ></textarea>
                  <div class="mt-1 flex items-start justify-between">
                    <p class="text-sm text-gray-500 dark:text-gray-400">
                      Supports multiple CIDRs (comma or newline-separated). IPv4 & IPv6 supported.
                    </p>
                  </div>
                  <div v-if="cidrValidationError" class="mt-2 text-sm text-red-600 dark:text-red-400">
                    {{ cidrValidationError }}
                  </div>
                  <div v-else-if="config.home_net" class="mt-2 text-sm text-green-600 dark:text-green-400">
                    ✓ Valid CIDR notation
                  </div>
                </div>

                <!-- Mode Selection -->
                <div>
                  <label class="block text-sm font-medium text-gray-900 dark:text-white mb-2">
                    Operation Mode
                  </label>
                  <div class="flex space-x-4">
                    <label class="flex items-center">
                      <input
                        v-model="config.mode"
                        type="radio"
                        value="ids"
                        class="h-4 w-4 text-purple-600 border-gray-300 focus:ring-purple-500"
                      />
                      <span class="ml-2 text-sm text-gray-700 dark:text-gray-300">IDS (Detection only)</span>
                    </label>
                    <label class="flex items-center">
                      <input
                        v-model="config.mode"
                        type="radio"
                        value="ips"
                        class="h-4 w-4 text-purple-600 border-gray-300 focus:ring-purple-500"
                      />
                      <span class="ml-2 text-sm text-gray-700 dark:text-gray-300">IPS (Inline prevention)</span>
                    </label>
                  </div>
                  <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">
                    IDS mode monitors traffic, IPS mode can block threats
                  </p>
                </div>

                <!-- Validation Errors -->
                <div v-if="validationError" class="rounded-md bg-red-50 dark:bg-red-900/20 p-4">
                  <div class="flex">
                    <ExclamationTriangleIcon class="h-5 w-5 text-red-400" />
                    <div class="ml-3">
                      <p class="text-sm text-red-800 dark:text-red-300">{{ validationError }}</p>
                    </div>
                  </div>
                </div>

                <!-- Actions -->
                <div class="flex justify-end space-x-3">
                  <button
                    @click="handleClose"
                    class="px-4 py-2 text-sm font-medium text-gray-700 dark:text-gray-300 bg-white dark:bg-gray-700 border border-gray-300 dark:border-gray-600 hover:bg-gray-50 dark:hover:bg-gray-600 rounded-lg transition-colors"
                  >
                    Cancel
                  </button>
                  <button
                    @click="startInstallation"
                    :disabled="!isConfigValid"
                    class="px-4 py-2 text-sm font-semibold text-white bg-purple-600 hover:bg-purple-700 disabled:bg-gray-400 rounded-lg transition-colors"
                  >
                    Start Installation
                  </button>
                </div>
              </div>

              <!-- Installation Progress -->
              <div v-if="isInstalling || isCompleted" class="p-6 space-y-6">
                <!-- Progress Bar -->
                <div>
                  <div class="flex items-center justify-between mb-2">
                    <span class="text-sm font-medium text-gray-900 dark:text-white">Installation Progress</span>
                    <span class="text-sm font-medium text-gray-900 dark:text-white">{{ progress }}%</span>
                  </div>
                  <div class="w-full bg-gray-200 dark:bg-gray-700 rounded-full h-2">
                    <div
                      :class="[
                        installStatus === 'error' ? 'bg-red-600' : 'bg-purple-600',
                        'h-2 rounded-full transition-all duration-300'
                      ]"
                      :style="{ width: `${progress}%` }"
                    ></div>
                  </div>
                </div>

                <!-- Installation Steps -->
                <div class="space-y-2">
                  <div
                    v-for="step in installationSteps"
                    :key="step.id"
                    class="flex items-center space-x-3 p-3 rounded-lg"
                    :class="step.status === 'completed' ? 'bg-green-50 dark:bg-green-900/20' : step.status === 'in_progress' ? 'bg-purple-50 dark:bg-purple-900/20' : 'bg-gray-50 dark:bg-gray-900'"
                  >
                    <component
                      :is="getStepIcon(step.status)"
                      :class="getStepIconClass(step.status)"
                      class="h-5 w-5 flex-shrink-0"
                    />
                    <div class="flex-1 min-w-0">
                      <p class="text-sm font-medium text-gray-900 dark:text-white">{{ step.title }}</p>
                      <p v-if="step.message" class="text-xs text-gray-600 dark:text-gray-400">{{ step.message }}</p>
                    </div>
                  </div>
                </div>

                <!-- Log Output -->
                <div class="bg-gray-900 rounded-lg p-4 max-h-48 overflow-y-auto">
                  <pre class="text-xs font-mono text-green-400 whitespace-pre-wrap">{{ logOutput }}</pre>
                </div>

                <!-- Status Message -->
                <div v-if="installStatus === 'success'" class="rounded-md bg-green-50 dark:bg-green-900/20 p-4">
                  <div class="flex">
                    <CheckCircleIcon class="h-5 w-5 text-green-400" />
                    <div class="ml-3">
                      <p class="text-sm font-medium text-green-800 dark:text-green-300">
                        Suricata installed successfully!
                      </p>
                    </div>
                  </div>
                </div>

                <div v-if="installStatus === 'error'" class="rounded-md bg-red-50 dark:bg-red-900/20 p-4">
                  <div class="flex">
                    <ExclamationCircleIcon class="h-5 w-5 text-red-400" />
                    <div class="ml-3">
                      <p class="text-sm font-medium text-red-800 dark:text-red-300">
                        Installation failed: {{ errorMessage }}
                      </p>
                    </div>
                  </div>
                </div>

                <!-- Actions -->
                <div class="flex justify-end">
                  <button
                    v-if="isCompleted"
                    @click="handleComplete"
                    class="px-4 py-2 text-sm font-semibold text-white bg-purple-600 hover:bg-purple-700 rounded-lg transition-colors"
                  >
                    Close
                  </button>
                </div>
              </div>
            </DialogPanel>
          </TransitionChild>
        </div>
      </div>
    </Dialog>
  </TransitionRoot>
</template>

<script>
import { ref, computed } from 'vue'
import {
  Dialog,
  DialogPanel,
  DialogTitle,
  TransitionChild,
  TransitionRoot,
  Menu,
  MenuButton,
  MenuItems,
  MenuItem
} from '@headlessui/vue'
import {
  XMarkIcon,
  ShieldExclamationIcon,
  ExclamationTriangleIcon,
  ExclamationCircleIcon,
  CheckCircleIcon,
  ClockIcon,
  ArrowPathIcon,
  ChevronDownIcon,
  GlobeAltIcon,
  ServerIcon
} from '@heroicons/vue/24/outline'
import { installSuricata, connectToInstallProgress } from '@/services/suricataApi'
import { useToast } from '@/composables/useToast'
import { validateMultipleCIDRs, formatCIDRValidationError, getExampleCIDRs, RFC1918_PRIVATE_NETWORKS } from '@/utils/cidrValidation'

export default {
  name: 'SuricataDeploymentModal',
  components: {
    Dialog,
    DialogPanel,
    DialogTitle,
    TransitionChild,
    TransitionRoot,
    Menu,
    MenuButton,
    MenuItems,
    MenuItem,
    XMarkIcon,
    ShieldExclamationIcon,
    ExclamationTriangleIcon,
    ExclamationCircleIcon,
    CheckCircleIcon,
    ClockIcon,
    ArrowPathIcon,
    ChevronDownIcon,
    GlobeAltIcon,
    ServerIcon
  },
  props: {
    serverId: {
      type: String,
      required: true
    }
  },
  emits: ['close', 'deployed'],
  setup(props, { emit }) {
    const { showToast } = useToast()

    // Available network interfaces (common options)
    const availableInterfaces = ref([
      { name: 'eth0', label: 'eth0 (Ethernet)', icon: 'GlobeAltIcon', description: 'Primary Ethernet' },
      { name: 'wg0', label: 'wg0 (WireGuard)', icon: 'ServerIcon', description: 'WireGuard VPN' },
      { name: 'ens3', label: 'ens3 (Ethernet)', icon: 'GlobeAltIcon', description: 'Cloud Instance' },
      { name: 'enp0s3', label: 'enp0s3 (Ethernet)', icon: 'GlobeAltIcon', description: 'VirtualBox' },
      { name: 'custom', label: 'Custom Interface...', icon: 'ServerIcon', description: 'Enter manually' }
    ])

    const config = ref({
      interface: '',
      customInterface: '',
      home_net: '',
      mode: 'ids'
    })

    const selectedInterface = ref(null)
    const showCustomInterface = computed(() => selectedInterface.value?.name === 'custom')

    const isInstalling = ref(false)
    const isCompleted = ref(false)
    const installStatus = ref('pending')
    const progress = ref(0)
    const logOutput = ref('')
    const validationError = ref('')
    const cidrValidationError = ref('')
    const errorMessage = ref('')

    const exampleCIDRs = getExampleCIDRs()

    const installationSteps = ref([
      { id: 'check', title: 'System Requirements Check', status: 'pending', message: '' },
      { id: 'packages', title: 'Package Installation', status: 'pending', message: '' },
      { id: 'config', title: 'Configuration Setup', status: 'pending', message: '' },
      { id: 'rules', title: 'Rule Download', status: 'pending', message: '' },
      { id: 'service', title: 'Service Configuration', status: 'pending', message: '' },
      { id: 'verify', title: 'Installation Verification', status: 'pending', message: '' }
    ])

    // Helper function to select interface
    const selectInterface = (iface) => {
      selectedInterface.value = iface
      if (iface.name !== 'custom') {
        config.value.interface = iface.name
        config.value.customInterface = ''
      } else {
        config.value.interface = ''
      }
    }

    // Validate CIDR input
    const validateCIDR = () => {
      if (!config.value.home_net) {
        cidrValidationError.value = 'Please enter at least one CIDR notation'
        return false
      }

      const validation = validateMultipleCIDRs(config.value.home_net)
      if (!validation.valid) {
        cidrValidationError.value = formatCIDRValidationError(validation)
        return false
      }

      cidrValidationError.value = ''
      return true
    }

    // Add RFC1918 private networks
    const addRFC1918Networks = () => {
      config.value.home_net = RFC1918_PRIVATE_NETWORKS.ipv4.join(', ')
      validateCIDR()
    }

    const isConfigValid = computed(() => {
      const hasInterface = selectedInterface.value?.name === 'custom'
        ? config.value.customInterface.trim()
        : config.value.interface

      const valid = hasInterface && config.value.home_net && config.value.mode && !cidrValidationError.value

      // DEBUG: Log validation state
      console.log('[Suricata Deploy] Validation check:', {
        hasInterface,
        home_net: config.value.home_net,
        mode: config.value.mode,
        cidrError: cidrValidationError.value,
        valid
      })

      return valid
    })

    const startInstallation = async () => {
      console.log('[Suricata Deploy] startInstallation called')

      // Determine final interface value
      const finalInterface = selectedInterface.value?.name === 'custom'
        ? config.value.customInterface.trim()
        : config.value.interface

      console.log('[Suricata Deploy] Final interface:', finalInterface)

      // Validate interface
      if (!finalInterface) {
        validationError.value = 'Please select or enter a network interface'
        console.log('[Suricata Deploy] ERROR: No interface selected')
        return
      }

      // Validate CIDR
      if (!validateCIDR()) {
        validationError.value = cidrValidationError.value
        console.log('[Suricata Deploy] ERROR: CIDR validation failed:', cidrValidationError.value)
        return
      }

      console.log('[Suricata Deploy] Validation passed, starting installation...')
      validationError.value = ''
      isInstalling.value = true

      // Update config with final interface
      config.value.interface = finalInterface

      try {
        // Start installation
        const response = await installSuricata(props.serverId, config.value)

        console.log('[Suricata Deploy] Full response:', JSON.stringify(response, null, 2))
        console.log('[Suricata Deploy] response.data:', response.data)
        console.log('[Suricata Deploy] response.status:', response.status)

        if (response.status === 'success') {
          const sessionId = response.data.session_id

          // Connect to progress WebSocket
          const ws = connectToInstallProgress(sessionId)

          ws.onmessage = (event) => {
            const data = JSON.parse(event.data)

            // Update progress
            progress.value = data.progress || 0

            // Update step status
            const step = installationSteps.value.find(s => s.id === data.step)
            if (step) {
              step.status = data.status
              step.message = data.log || ''
            }

            // Update log
            if (data.log) {
              logOutput.value += data.log + '\n'
            }

            // Handle completion
            if (data.status === 'success' && data.progress === 100) {
              installStatus.value = 'success'
              isCompleted.value = true
              ws.close()
            }

            // Handle error
            if (data.status === 'error') {
              installStatus.value = 'error'
              errorMessage.value = data.error || 'Unknown error'
              isCompleted.value = true
              ws.close()
            }
          }

          ws.onerror = () => {
            installStatus.value = 'error'
            errorMessage.value = 'WebSocket connection failed'
            isCompleted.value = true
          }
        }
      } catch (error) {
        installStatus.value = 'error'
        errorMessage.value = error.message
        isCompleted.value = true
        showToast('Installation failed', 'error')
      }
    }

    const getStepIcon = (status) => {
      if (status === 'completed') return CheckCircleIcon
      if (status === 'in_progress') return ArrowPathIcon
      if (status === 'error') return ExclamationCircleIcon
      return ClockIcon
    }

    const getStepIconClass = (status) => {
      if (status === 'completed') return 'text-green-500'
      if (status === 'in_progress') return 'text-purple-500 animate-spin'
      if (status === 'error') return 'text-red-500'
      return 'text-gray-400'
    }

    const handleClose = () => {
      if (isInstalling.value && !isCompleted.value) {
        if (!confirm('Installation is in progress. Are you sure you want to close?')) {
          return
        }
      }
      emit('close')
    }

    const handleComplete = () => {
      if (installStatus.value === 'success') {
        emit('deployed')
      } else {
        emit('close')
      }
    }

    return {
      config,
      availableInterfaces,
      selectedInterface,
      showCustomInterface,
      selectInterface,
      isInstalling,
      isCompleted,
      installStatus,
      progress,
      logOutput,
      validationError,
      cidrValidationError,
      errorMessage,
      installationSteps,
      isConfigValid,
      validateCIDR,
      addRFC1918Networks,
      exampleCIDRs,
      startInstallation,
      getStepIcon,
      getStepIconClass,
      handleClose,
      handleComplete
    }
  }
}
</script>

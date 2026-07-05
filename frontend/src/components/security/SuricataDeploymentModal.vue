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
        <div class="fixed inset-0 bg-overlay" />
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
            <DialogPanel class="dlg dlg--md">
              <!-- ================= HEADER ================= -->
              <div class="dlg-head">
                <span class="gi">
                  <ShieldExclamationIcon aria-hidden="true" />
                </span>
                <div>
                  <span class="k"><span class="br">[</span> SECURITY · SURICATA IDS/IPS <span class="br">]</span></span>
                  <DialogTitle as="h3">Deploy Suricata IDS/IPS</DialogTitle>
                  <p class="sub">Install and configure Suricata on agent</p>
                </div>
                <button type="button" class="x" aria-label="Close" @click="handleClose">
                  <XMarkIcon aria-hidden="true" />
                </button>
              </div>

              <!-- ================= BODY ================= -->
              <div class="dlg-body">
                <!-- Configuration Form (if not installing) -->
                <div v-if="!isInstalling && !isCompleted" class="space-y-6">
                <!-- Interface Selection -->
                <div>
                  <label class="fl">Network Interface *</label>
                  <AppListbox
                    v-model="selectedInterfaceName"
                    :options="availableInterfaces.map(iface => ({ value: iface.name, label: iface.label }))"
                    placeholder="Select network interface..."
                  />
                  <p class="fh">Interface to monitor for network traffic</p>
                </div>

                <!-- Custom Interface Input -->
                <div v-if="showCustomInterface" class="ml-4">
                  <label class="fl">Custom Interface Name *</label>
                  <input
                    v-model="config.customInterface"
                    type="text"
                    placeholder="e.g., ens18, enp0s8, wlp3s0"
                    class="inp"
                  />
                  <p class="fh">Enter the exact interface name from your system</p>
                </div>

                <!-- Home Network CIDR -->
                <div>
                  <div class="flex items-center justify-between mb-2">
                    <label class="fl" style="margin-bottom:0">
                      Home Network CIDR *
                    </label>
                    <button
                      type="button"
                      @click="addRFC1918Networks"
                      class="text-xs text-primary-600 dark:text-primary-400 hover:text-secondary-700 dark:hover:text-secondary-300 font-medium"
                    >
                      Add RFC1918 Private Networks
                    </button>
                  </div>
                  <textarea
                    v-model="config.home_net"
                    @input="validateCIDR"
                    rows="3"
                    placeholder="10.8.0.0/24&#10;192.168.1.0/24&#10;172.16.0.0/12"
                    class="inp mono"
                  ></textarea>
                  <div class="mt-1 flex items-start justify-between">
                    <p class="fh">
                      Supports multiple CIDRs (comma or newline-separated). IPv4 & IPv6 supported.
                    </p>
                  </div>
                  <div v-if="cidrValidationError" class="mt-2 text-sm text-primary-600 dark:text-primary-400">
                    {{ cidrValidationError }}
                  </div>
                  <div v-else-if="config.home_net" class="mt-2 text-sm text-primary-600 dark:text-primary-400">
                    ✓ Valid CIDR notation
                  </div>
                </div>

                <!-- Mode Selection -->
                <div>
                  <AppRadioGroup
                    v-model="config.mode"
                    label="Operation Mode"
                    layout="inline"
                    :options="[
                      { value: 'ids', label: 'IDS (Detection only)' },
                      { value: 'ips', label: 'IPS (Inline prevention)' },
                    ]"
                  />
                  <p class="fh">IDS mode monitors traffic, IPS mode can block threats</p>
                </div>

                <!-- Validation Errors -->
                <div v-if="validationError" class="rounded-md bg-primary-50 dark:bg-primary-900/20 p-4">
                  <div class="flex">
                    <ExclamationTriangleIcon class="h-5 w-5 text-error-400" />
                    <div class="ml-3">
                      <p class="text-sm text-primary-800 dark:text-primary-300">{{ validationError }}</p>
                    </div>
                  </div>
                </div>
              </div>

                <!-- Installation Progress -->
                <div v-if="isInstalling || isCompleted" class="space-y-6">
                <!-- Progress Bar -->
                <div>
                  <div class="flex items-center justify-between mb-2">
                    <span class="text-sm font-medium text-text">Installation Progress</span>
                    <span class="text-sm font-medium text-text">{{ progress }}%</span>
                  </div>
                  <div class="w-full bg-surface-tertiary rounded-full h-2">
                    <div
                      :class="[
                        installStatus === 'error' ? 'bg-error-600' : 'bg-primary-600',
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
                    :class="step.status === 'completed' ? 'bg-primary-50 dark:bg-primary-900/20' : step.status === 'in_progress' ? 'bg-primary-50 dark:bg-primary-900/20' : 'bg-surface-secondary'"
                  >
                    <component
                      :is="getStepIcon(step.status)"
                      :class="getStepIconClass(step.status)"
                      class="h-5 w-5 flex-shrink-0"
                    />
                    <div class="flex-1 min-w-0">
                      <p class="text-sm font-medium text-text">{{ step.title }}</p>
                      <p v-if="step.message" class="text-xs text-text-secondary">{{ step.message }}</p>
                    </div>
                  </div>
                </div>

                <!-- Log Output -->
                <div class="bg-surface-tertiary dark:bg-black rounded-lg p-4 max-h-48 overflow-y-auto">
                  <pre class="text-xs font-mono text-success-400 whitespace-pre-wrap">{{ logOutput }}</pre>
                </div>

                <!-- Status Message -->
                <div v-if="installStatus === 'success'" class="rounded-md bg-primary-50 dark:bg-primary-900/20 p-4">
                  <div class="flex">
                    <CheckCircleIcon class="h-5 w-5 text-success-400" />
                    <div class="ml-3">
                      <p class="text-sm font-medium text-primary-800 dark:text-primary-300">
                        Suricata installed successfully!
                      </p>
                    </div>
                  </div>
                </div>

                <div v-if="installStatus === 'error'" class="rounded-md bg-primary-50 dark:bg-primary-900/20 p-4">
                  <div class="flex">
                    <ExclamationCircleIcon class="h-5 w-5 text-error-400" />
                    <div class="ml-3">
                      <p class="text-sm font-medium text-primary-800 dark:text-primary-300">
                        Installation failed: {{ errorMessage }}
                      </p>
                    </div>
                  </div>
                </div>

                </div>
              </div>

              <!-- ================= FOOTER ================= -->
              <div class="dlg-foot dlg-foot--end">
                <div class="foot-btns">
                  <template v-if="!isInstalling && !isCompleted">
                    <button type="button" class="btn btn-ghost" @click="handleClose">Cancel</button>
                    <button
                      type="button"
                      class="btn btn-primary"
                      :disabled="!isConfigValid"
                      @click="startInstallation"
                    >
                      Start Installation
                    </button>
                  </template>
                  <button
                    v-else-if="isCompleted"
                    type="button"
                    class="btn btn-primary"
                    @click="handleComplete"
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
import AppRadioGroup from '@/components/ui/AppRadioGroup.vue'
import AppListbox from '@/components/ui/AppListbox.vue'
import {
  Dialog,
  DialogPanel,
  DialogTitle,
  TransitionChild,
  TransitionRoot
} from '@headlessui/vue'
import {
  ShieldExclamationIcon,
  ExclamationTriangleIcon,
  ExclamationCircleIcon,
  CheckCircleIcon,
  ClockIcon,
  ArrowPathIcon,
  XMarkIcon
} from '@heroicons/vue/24/outline'
import { installSuricata, connectToInstallProgress } from '@/services/suricataApi'
import { useToast } from '@/composables/useToast'
import { useDialog } from '@/composables/useDialog'
import { validateMultipleCIDRs, formatCIDRValidationError, getExampleCIDRs, RFC1918_PRIVATE_NETWORKS } from '@/utils/cidrValidation'

export default {
  name: 'SuricataDeploymentModal',
  components: {
    Dialog,
    DialogPanel,
    DialogTitle,
    TransitionChild,
    TransitionRoot,
    ShieldExclamationIcon,
    ExclamationTriangleIcon,
    ExclamationCircleIcon,
    CheckCircleIcon,
    ClockIcon,
    ArrowPathIcon,
    XMarkIcon,
    AppRadioGroup,
    AppListbox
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
    const { showConfirm } = useDialog()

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

    // Bridge AppListbox (value = interface name) to existing selectInterface logic
    const selectedInterfaceName = computed({
      get: () => selectedInterface.value?.name || null,
      set: (name) => {
        const iface = availableInterfaces.value.find(i => i.name === name)
        if (iface) selectInterface(iface)
      }
    })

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

      return valid
    })

    const startInstallation = async () => {

      // Determine final interface value
      const finalInterface = selectedInterface.value?.name === 'custom'
        ? config.value.customInterface.trim()
        : config.value.interface


      // Validate interface
      if (!finalInterface) {
        validationError.value = 'Please select or enter a network interface'
        return
      }

      // Validate CIDR
      if (!validateCIDR()) {
        validationError.value = cidrValidationError.value
        return
      }

      validationError.value = ''
      isInstalling.value = true

      // Update config with final interface
      config.value.interface = finalInterface

      try {
        // Start installation
        const response = await installSuricata(props.serverId, config.value)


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
      if (status === 'completed') return 'text-success-500'
      if (status === 'in_progress') return 'text-secondary-500 animate-spin'
      if (status === 'error') return 'text-error-500'
      return 'text-text-secondary'
    }

    const handleClose = async () => {
      if (isInstalling.value && !isCompleted.value) {
        const confirmed = await showConfirm({
          title: 'Close Installation',
          message: 'Installation is in progress. Are you sure you want to close?',
          confirmText: 'Close',
          cancelText: 'Cancel',
          danger: true
        })
        if (!confirmed) return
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
      selectedInterfaceName,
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

<template>
  <TransitionRoot as="template" :show="open && !showSubModal">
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
        <div class="fixed inset-0 bg-overlay transition-opacity" />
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
            <DialogPanel class="relative transform overflow-hidden rounded-lg bg-surface text-left shadow-xl transition-all sm:my-8 sm:w-full sm:max-w-2xl">
              <!-- Header -->
              <div class="px-6 py-4 border-b border-border">
                <div class="flex items-center justify-between">
                  <DialogTitle as="h3" class="text-lg font-semibold text-text">
                    Create VPN Interface
                  </DialogTitle>
                  <button
                    type="button"
                    class="rounded-md text-text-secondary hover:text-text focus:outline-none focus:ring-2 focus:ring-primary-500"
                    @click="closeModal"
                  >
                    <XMarkIcon class="h-6 w-6" />
                  </button>
                </div>
                <p class="mt-1 text-sm text-text-secondary">
                  {{ currentStepDescription }}
                </p>
              </div>

              <!-- Content -->
              <div class="px-6 py-6">
                <!-- Step 1: Protocol Selection -->
                <div v-if="currentStep === 'protocol'" class="space-y-6">
                  <div>
                    <h4 class="text-sm font-medium text-text mb-4">Select VPN Protocol</h4>
                    <div class="grid grid-cols-3 gap-4">
                      <!-- WireGuard -->
                      <button
                        type="button"
                        @click="selectProtocol('wireguard')"
                        class="relative flex flex-col items-center p-5 rounded-lg border-2 transition-all hover:shadow-md"
                        :class="selectedProtocol === 'wireguard'
                          ? 'border-primary-500 bg-primary-50 dark:bg-primary-900/20'
                          : 'border-border hover:border-primary-300'"
                      >
                        <!-- WireGuard Logo -->
                        <svg class="h-10 w-10 mb-2 fill-proto-wireguard" viewBox="0 0 24 24" ><path d="M23.98 11.645S24.533 0 11.735 0C.418 0 .064 11.17.064 11.17S-1.6 24 11.997 24C25.04 24 23.98 11.645 23.98 11.645zM8.155 7.576c2.4-1.47 5.469-.571 6.618 1.638.218.419.246 1.063.108 1.503-.477 1.516-1.601 2.366-3.145 2.728.455-.39.817-.832.933-1.442a2.112 2.112 0 0 0-.364-1.677 2.14 2.14 0 0 0-2.465-.75c-.95.36-1.47 1.228-1.377 2.294.087.99.839 1.632 2.245 1.876-.21.111-.372.193-.53.281a5.113 5.113 0 0 0-1.644 1.43c-.143.192-.24.208-.458.075-2.827-1.729-3.009-6.067.078-7.956zM6.04 18.258c-.455.116-.895.286-1.359.438.227-1.532 2.021-2.943 3.539-2.782a3.91 3.91 0 0 0-.74 2.072c-.504.093-.98.155-1.44.272zM15.703 3.3c.448.017.898.01 1.347.02a2.324 2.324 0 0 1 .334.047 3.249 3.249 0 0 1-.34.434c-.16.15-.341.296-.573.069-.055-.055-.187-.042-.283-.044-.447-.005-.894-.02-1.34-.003a8.323 8.323 0 0 0-1.154.118c-.072.013-.178.25-.146.338.078.207.191.435.359.567.619.49 1.277.928 1.9 1.413.604.472 1.167.99 1.51 1.7.446.928.46 1.9.267 2.877-.322 1.63-1.147 2.98-2.483 3.962-.538.395-1.205.62-1.821.903-.543.25-1.1.465-1.644.712-.98.446-1.53 1.51-1.369 2.615.149 1.015 1.04 1.862 2.059 2.037 1.223.21 2.486-.586 2.785-1.83.336-1.397-.423-2.646-1.845-3.024l-.256-.066c.38-.17.708-.291 1.012-.458q.793-.437 1.558-.925c.15-.096.231-.096.36.014.977.846 1.56 1.898 1.724 3.187.27 2.135-.74 4.096-2.646 5.101-2.948 1.555-6.557-.215-7.208-3.484-.558-2.8 1.418-5.34 3.797-5.83 1.023-.211 1.958-.637 2.685-1.425.47-.508.697-.944.775-1.141a3.165 3.165 0 0 0 .217-1.158 2.71 2.71 0 0 0-.237-.992c-.248-.566-1.2-1.466-1.435-1.656l-2.24-1.754c-.079-.065-.168-.06-.36-.047-.23.016-.815.048-1.067-.018.204-.155.76-.38 1-.56-.726-.49-1.554-.314-2.315-.46.176-.328 1.046-.831 1.541-.888a7.323 7.323 0 0 0-.135-.822c-.03-.111-.154-.22-.263-.283-.262-.154-.541-.281-.843-.434a1.755 1.755 0 0 1 .906-.28 3.385 3.385 0 0 1 .908.088c.54.123.97.042 1.399-.324-.338-.136-.676-.26-1.003-.407a9.843 9.843 0 0 1-.942-.493c.85.118 1.671.437 2.54.32l.022-.118-2.018-.47c1.203-.11 2.323-.128 3.384.388.299.146.61.266.897.432.14.08.233.24.348.365.09.098.164.23.276.29.424.225.89.234 1.366.223l.01-.16c.479.15 1.017.702 1.017 1.105-.776 0-1.55-.003-2.325.004-.083 0-.165.061-.247.094.078.046.155.128.235.131z M14.703 2.153a.118.118 0 0 0-.016.19.179.179 0 0 0 .246.065c.075-.038.148-.078.238-.125-.072-.062-.13-.114-.19-.163-.106-.087-.193-.032-.278.033z"/></svg>
                        <span class="text-sm font-semibold text-text">WireGuard</span>
                        <span class="mt-1 text-xs text-text-secondary text-center">Modern, fast</span>
                        <div v-if="selectedProtocol === 'wireguard'" class="absolute top-2 right-2">
                          <CheckCircleIcon class="h-5 w-5 text-primary-500" />
                        </div>
                      </button>

                      <!-- OpenVPN -->
                      <button
                        type="button"
                        @click="selectProtocol('openvpn')"
                        class="relative flex flex-col items-center p-5 rounded-lg border-2 transition-all hover:shadow-md"
                        :class="selectedProtocol === 'openvpn'
                          ? 'border-primary-500 bg-primary-50 dark:bg-primary-900/20'
                          : 'border-border hover:border-primary-300'"
                      >
                        <!-- OpenVPN Logo -->
                        <svg class="h-10 w-10 mb-2 fill-proto-openvpn" viewBox="0 0 24 24" ><path d="M12 .357C5.385.357 0 5.69 0 12.254c0 4.36 2.358 8.153 5.896 10.204l.77-5.076a7.046 7.046 0 01-1.846-4.719c0-3.897 3.18-7.076 7.13-7.076 3.948 0 7.126 3.18 7.126 7.076 0 1.847-.717 3.488-1.846 4.77L18 22.51c3.59-2.05 6-5.899 6-10.258C24 5.69 18.615.357 12 .357zm-.05 8.157a3.786 3.786 0 00-3.796 3.795 3.738 3.738 0 002.461 3.54L9.13 23.643h5.64l-1.435-7.795c1.385-.564 2.41-1.898 2.41-3.54a3.786 3.786 0 00-3.795-3.794z"/></svg>
                        <span class="text-sm font-semibold text-text">OpenVPN</span>
                        <span class="mt-1 text-xs text-text-secondary text-center">Proven, flexible</span>
                        <div v-if="selectedProtocol === 'openvpn'" class="absolute top-2 right-2">
                          <CheckCircleIcon class="h-5 w-5 text-primary-500" />
                        </div>
                      </button>

                      <!-- IPSec/IKEv2 -->
                      <button
                        type="button"
                        @click="selectProtocol('ipsec')"
                        class="relative flex flex-col items-center p-5 rounded-lg border-2 transition-all hover:shadow-md"
                        :class="selectedProtocol === 'ipsec'
                          ? 'border-primary-500 bg-primary-50 dark:bg-primary-900/20'
                          : 'border-border hover:border-primary-300'"
                      >
                        <!-- Official strongSwan Swan Logo -->
                        <svg class="h-10 w-10 mb-2 fill-proto-ipsec" viewBox="0 0 80 50" ><path fill-rule="evenodd" d="M79.54,8.91c-1.1-.81-2.12-.6-3.65-.16-.36,.08-.72,.16-1.08,.24-.74-.16-1.66-.69-2.25-1.08-1.27-.86-.51-1.24-.24-2.33,.15-.61,.06-1.38-.08-1.93-.04-.2-.08-.4-.12-.6-.29-.47-1.87-1.25-2.45-1.52-1.23-.58-2.54-1.06-4.09-1.36-3.82-.74-8.23,1.19-9.35,3.45-.35,.7-.64,1.76-.48,2.73,.74,4.55,3.54,4.87,5.78,7.66,2.15,2.68,4.61,5.4,5.86,8.95,2.3,6.53-2.01,12.33-5.82,15.05-1.98,1.41-4.36,2.8-7.26,3.25,.24,.82,.48,1.63,.72,2.45,.58,1.81,.38,3.89,.32,5.82,1.87-.12,3.72-.79,5.26-1.32,8.22-2.86,12.22-8.15,15.01-16.29,1.54-4.49,.79-10.31-1.12-13.84-.72-1.33-1.67-2.43-2.57-3.57-.71-.9-2.2-2.58-3.25-3.05-.07-.08-.13-.16-.2-.24,1.42,.05,2.84,.11,4.25,.16,1.89,.29,4.02-.19,5.38-.52,1.07-.26,1.56-.25,2.09-1-.04-.53-.32-.68-.64-.92Zm-19.98,15.13c-.98-4.36-4.77-6.5-7.83-8.83-.97-.74-1.68-2.07-2.33-3.13-.77-1.27-1.91-3.78-1.52-5.98,.19-1.08,.49-2.11,.68-3.05-4.1-.23-8.77-.95-12.6-.24-8.21,1.52-13.17,6.51-16.73,12.52-1.06,1.79-2.35,3.44-3.29,5.22-.91,1.72-1.41,3.71-2.13,5.5-1.95,4.87-3.9,9.65-8.19,12.4C4.03,39.46,2.35,40.84,0,40.85v9.11c5.58,.01,11.16,.03,16.73,.04-.03-.67-.05-1.34-.08-2.01,0-3.08,.5-5.5,1.52-7.62,2.44-5.06,4.85-7.49,9.51-10.31,.92-.56,1.96-.66,3.01-1.12,1.87-.83,5.35-1.18,7.91-.68,4.06,.79,7.2,2.33,9.79,4.57,.87,.75,1.57,1.72,2.45,2.45v.08c.01-.08,.03-.16,.04-.24,1.21,.55,3.34-.89,4.05-1.36,2.72-1.81,5.62-5.21,4.61-9.71Z"/></svg>
                        <span class="text-sm font-semibold text-text">IPSec/IKEv2</span>
                        <span class="mt-1 text-xs text-text-secondary text-center">Enterprise, native</span>
                        <div v-if="selectedProtocol === 'ipsec'" class="absolute top-2 right-2">
                          <CheckCircleIcon class="h-5 w-5 text-primary-500" />
                        </div>
                      </button>
                    </div>
                  </div>
                </div>

                <!-- Step 2: Mode Selection -->
                <div v-if="currentStep === 'mode'" class="space-y-6">
                  <div>
                    <h4 class="text-sm font-medium text-text mb-4">Select Configuration Mode</h4>
                    <div class="grid grid-cols-2 gap-4">
                      <!-- Setup Wizard -->
                      <button
                        type="button"
                        @click="selectMode('wizard')"
                        class="relative flex flex-col items-center p-6 rounded-lg border-2 transition-all hover:shadow-md text-left"
                        :class="selectedMode === 'wizard'
                          ? 'border-primary-500 bg-primary-50 dark:bg-primary-900/20'
                          : 'border-border hover:border-primary-300'"
                      >
                        <div class="flex items-center justify-center h-12 w-12 rounded-full bg-primary-100 dark:bg-primary-900/30 mb-3">
                          <SparklesIcon class="h-6 w-6 text-primary-600 dark:text-primary-400" />
                        </div>
                        <span class="text-base font-semibold text-text">Setup Wizard</span>
                        <span class="mt-1 text-xs text-text-secondary text-center">Guided step-by-step configuration with recommendations</span>
                        <span class="mt-2 inline-flex items-center rounded-md bg-success-50 dark:bg-success-900/20 px-2 py-1 text-xs font-medium text-success-700 dark:text-success-400 ring-1 ring-inset ring-success-600/20">
                          Recommended
                        </span>
                        <div v-if="selectedMode === 'wizard'" class="absolute top-2 right-2">
                          <CheckCircleIcon class="h-5 w-5 text-primary-500" />
                        </div>
                      </button>

                      <!-- Expert Mode -->
                      <button
                        type="button"
                        @click="selectMode('expert')"
                        class="relative flex flex-col items-center p-6 rounded-lg border-2 transition-all hover:shadow-md text-left"
                        :class="selectedMode === 'expert'
                          ? 'border-primary-500 bg-primary-50 dark:bg-primary-900/20'
                          : 'border-border hover:border-primary-300'"
                      >
                        <div class="flex items-center justify-center h-12 w-12 rounded-full bg-secondary-100 dark:bg-secondary-900/30 mb-3">
                          <Cog6ToothIcon class="h-6 w-6 text-secondary-600 dark:text-secondary-400" />
                        </div>
                        <span class="text-base font-semibold text-text">Expert Mode</span>
                        <span class="mt-1 text-xs text-text-secondary text-center">Full control over all configuration options</span>
                        <span class="mt-2 inline-flex items-center rounded-md bg-secondary-50 dark:bg-secondary-900/20 px-2 py-1 text-xs font-medium text-secondary-700 dark:text-secondary-400 ring-1 ring-inset ring-secondary-600/20">
                          Advanced
                        </span>
                        <div v-if="selectedMode === 'expert'" class="absolute top-2 right-2">
                          <CheckCircleIcon class="h-5 w-5 text-primary-500" />
                        </div>
                      </button>
                    </div>
                  </div>
                </div>
              </div>

              <!-- Footer -->
              <div class="px-6 py-4 border-t border-border bg-surface-secondary flex justify-between">
                <button
                  v-if="currentStep !== 'protocol'"
                  type="button"
                  @click="goBack"
                  class="inline-flex items-center px-4 py-2 text-sm font-medium text-text-secondary hover:text-text transition-colors"
                >
                  <ArrowLeftIcon class="h-4 w-4 mr-2" />
                  Back
                </button>
                <div v-else></div>

                <div class="flex gap-3">
                  <button
                    type="button"
                    @click="closeModal"
                    class="inline-flex items-center px-4 py-2 text-sm font-medium text-text-secondary bg-surface border border-border rounded-md hover:bg-surface-tertiary transition-colors"
                  >
                    Cancel
                  </button>
                  <button
                    type="button"
                    @click="proceed"
                    :disabled="!canProceed"
                    class="inline-flex items-center px-4 py-2 text-sm font-medium text-white bg-primary-600 rounded-md hover:bg-primary-700 transition-colors disabled:opacity-50 disabled:cursor-not-allowed"
                  >
                    {{ currentStep === 'mode' ? 'Continue' : 'Next' }}
                    <ArrowRightIcon class="h-4 w-4 ml-2" />
                  </button>
                </div>
              </div>
            </DialogPanel>
          </TransitionChild>
        </div>
      </div>
    </Dialog>
  </TransitionRoot>

  <!-- WireGuard Setup Wizard Modal -->
  <InterfaceSetupWizard
    v-if="selectedProtocol === 'wireguard' && selectedMode === 'wizard'"
    :open="showSubModal"
    :agents="wireguardAgentIds"
    :agent-details="agents"
    :existing-interfaces="allInterfaces"
    @close="handleSubModalClose"
    @complete="handleWireGuardWizardComplete"
  />

  <!-- WireGuard Expert Mode Modal -->
  <InterfaceRoleModeModal
    v-if="selectedProtocol === 'wireguard' && selectedMode === 'expert'"
    :open="showSubModal"
    :agents="wireguardAgentIds"
    :agent-details="agents"
    :existing-interfaces="allInterfaces"
    :initial-data="{}"
    @close="handleSubModalClose"
    @submit="handleWireGuardExpertComplete"
  />

  <!-- OpenVPN Setup Wizard Modal -->
  <OpenVPNSetupWizardModal
    v-if="selectedProtocol === 'openvpn' && selectedMode === 'wizard'"
    :open="showSubModal"
    :agents="agents"
    :existing-interfaces="allInterfaces"
    @close="handleSubModalClose"
    @complete="handleOpenVPNComplete"
  />

  <!-- OpenVPN Expert Mode Modal -->
  <OpenVPNExpertModeModal
    v-if="selectedProtocol === 'openvpn' && selectedMode === 'expert'"
    :open="showSubModal"
    :agents="agents"
    :existing-interfaces="allInterfaces"
    @close="handleSubModalClose"
    @complete="handleOpenVPNComplete"
  />

  <!-- IPSec Setup Wizard Modal -->
  <IPSecSetupWizardModal
    v-if="selectedProtocol === 'ipsec' && selectedMode === 'wizard'"
    :open="showSubModal"
    :agents="agents"
    :existing-interfaces="allInterfaces"
    @close="handleSubModalClose"
    @complete="handleIPSecComplete"
  />

  <!-- IPSec Expert Mode Modal -->
  <IPSecExpertModeModal
    v-if="selectedProtocol === 'ipsec' && selectedMode === 'expert'"
    :open="showSubModal"
    :agents="agents"
    :existing-interfaces="allInterfaces"
    @close="handleSubModalClose"
    @complete="handleIPSecComplete"
  />
</template>

<script setup>
import { ref, computed, watch } from 'vue'
import {
  Dialog,
  DialogPanel,
  DialogTitle,
  TransitionRoot,
  TransitionChild
} from '@headlessui/vue'
import {
  XMarkIcon,
  CheckCircleIcon,
  SparklesIcon,
  Cog6ToothIcon,
  ArrowLeftIcon,
  ArrowRightIcon
} from '@heroicons/vue/24/outline'

// Import existing WireGuard components
import InterfaceSetupWizard from '@/components/interfaces/InterfaceSetupWizard.vue'
import InterfaceRoleModeModal from '@/components/interfaces/InterfaceRoleModeModal.vue'

// Import OpenVPN components
import OpenVPNSetupWizardModal from '@/components/vpn/openvpn/OpenVPNSetupWizardModal.vue'
import OpenVPNExpertModeModal from '@/components/vpn/openvpn/OpenVPNExpertModeModal.vue'

// Import IPSec components
import IPSecSetupWizardModal from '@/components/vpn/ipsec/IPSecSetupWizardModal.vue'
import IPSecExpertModeModal from '@/components/vpn/ipsec/IPSecExpertModeModal.vue'

const props = defineProps({
  open: {
    type: Boolean,
    required: true
  },
  agents: {
    type: Array,
    default: () => []
  },
  wireguardInterfaces: {
    type: Array,
    default: () => []
  },
  openvpnInterfaces: {
    type: Array,
    default: () => []
  },
  ipsecInterfaces: {
    type: Array,
    default: () => []
  }
})

const emit = defineEmits(['close', 'complete'])

// WireGuard InterfaceRoleModeModal expects agent IDs as strings
const wireguardAgentIds = computed(() => {
  return props.agents.map(agent => agent.id || agent.name || agent)
})

// Merge all interfaces across protocols so sub-modals can detect
// cross-protocol port and CIDR conflicts. Each entry is tagged with its
// protocol for downstream display logic.
const allInterfaces = computed(() => [
  ...props.wireguardInterfaces.map(i => ({ ...i, protocol: 'wireguard' })),
  ...props.openvpnInterfaces.map(i => ({ ...i, protocol: 'openvpn' })),
  ...props.ipsecInterfaces.map(i => ({ ...i, protocol: 'ipsec' }))
])

// State
const currentStep = ref('protocol') // 'protocol' | 'mode'
const selectedProtocol = ref(null) // 'wireguard' | 'openvpn'
const selectedMode = ref(null) // 'wizard' | 'expert'
const showSubModal = ref(false)

// Computed
const currentStepDescription = computed(() => {
  if (currentStep.value === 'protocol') {
    return 'Choose the VPN protocol for your new interface'
  }
  if (currentStep.value === 'mode') {
    const protocolNames = {
      wireguard: 'WireGuard',
      openvpn: 'OpenVPN',
      ipsec: 'IPSec/IKEv2'
    }
    const protocolName = protocolNames[selectedProtocol.value] || selectedProtocol.value
    return `Configure your ${protocolName} interface`
  }
  return ''
})

const canProceed = computed(() => {
  if (currentStep.value === 'protocol') {
    return selectedProtocol.value !== null
  }
  if (currentStep.value === 'mode') {
    return selectedMode.value !== null
  }
  return false
})

// Methods
const selectProtocol = (protocol) => {
  selectedProtocol.value = protocol
}

const selectMode = (mode) => {
  selectedMode.value = mode
}

const proceed = () => {
  if (currentStep.value === 'protocol' && selectedProtocol.value) {
    currentStep.value = 'mode'
  } else if (currentStep.value === 'mode' && selectedMode.value) {
    // Open the appropriate sub-modal
    showSubModal.value = true
  }
}

const goBack = () => {
  if (currentStep.value === 'mode') {
    currentStep.value = 'protocol'
    selectedMode.value = null
  }
}

const closeModal = () => {
  resetState()
  emit('close')
}

const resetState = () => {
  currentStep.value = 'protocol'
  selectedProtocol.value = null
  selectedMode.value = null
  showSubModal.value = false
}

const handleSubModalClose = () => {
  showSubModal.value = false
  // Return to mode selection when sub-modal is closed without completing
  currentStep.value = 'mode'
}

const handleWireGuardWizardComplete = (data) => {
  showSubModal.value = false
  emit('complete', { protocol: 'wireguard', mode: 'wizard', data })
  resetState()
}

const handleWireGuardExpertComplete = (data) => {
  showSubModal.value = false
  emit('complete', { protocol: 'wireguard', mode: 'expert', data })
  resetState()
}

const handleOpenVPNComplete = (data) => {
  showSubModal.value = false
  emit('complete', { protocol: 'openvpn', mode: selectedMode.value, data })
  resetState()
}

const handleIPSecComplete = (data) => {
  showSubModal.value = false
  emit('complete', { protocol: 'ipsec', mode: selectedMode.value, data })
  resetState()
}

// Reset state when modal opens
watch(() => props.open, (newVal) => {
  if (newVal) {
    resetState()
  }
})

// Reset transient mode/sub-modal state when the user switches protocols
// mid-flow (e.g., picked WireGuard, came back, picked OpenVPN). Keeps the
// currently-selected protocol but drops any stale wizard/expert pick so
// the next step always starts from a clean Mode selection.
watch(selectedProtocol, (newProtocol, oldProtocol) => {
  if (oldProtocol && newProtocol !== oldProtocol) {
    selectedMode.value = null
    showSubModal.value = false
  }
})
</script>

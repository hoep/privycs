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
            <DialogPanel class="relative transform overflow-hidden rounded-2xl bg-surface border border-border text-left shadow-2xl transition-all sm:my-8 sm:w-full sm:max-w-2xl">
              <!-- Header -->
              <div class="px-6 py-4 border-b border-border">
                <div class="flex items-start justify-between">
                  <div>
                    <div style="font-family:var(--mono);font-size:10px;letter-spacing:.16em;text-transform:uppercase;color:var(--teal);margin-bottom:6px">[ VPN INTERFACE ]</div>
                    <DialogTitle as="h3" class="text-lg font-semibold text-text">
                      Create VPN Interface
                    </DialogTitle>
                    <p class="mt-1 text-sm" style="color:var(--fg-3)">
                      {{ currentStepDescription }}
                    </p>
                  </div>
                  <button
                    type="button"
                    class="rounded-[8px] focus:outline-none focus:ring-2 focus:ring-[var(--teal)]"
                    style="color:var(--fg-3)"
                    @mouseover="$event.currentTarget.style.color='var(--fg)'"
                    @mouseout="$event.currentTarget.style.color='var(--fg-3)'"
                    @click="closeModal"
                  >
                    <XMarkIcon class="h-6 w-6" />
                  </button>
                </div>
              </div>

              <!-- Content -->
              <div class="px-6 py-6">
                <!-- Step 1: Protocol Selection -->
                <div v-if="currentStep === 'protocol'" class="space-y-6">
                  <div>
                    <h4 class="mb-4" style="font-size:13px;font-weight:600;color:var(--fg)">Select VPN Protocol</h4>
                    <div class="grid grid-cols-3 gap-4">
                      <!-- WireGuard -->
                      <button
                        type="button"
                        @click="selectProtocol('wireguard')"
                        class="relative flex flex-col items-center p-5 rounded-xl border transition-all"
                        :class="selectedProtocol === 'wireguard'
                          ? 'border-[var(--teal)] bg-[rgba(0,205,171,0.08)] shadow-[0_0_0_3px_rgba(0,205,171,0.14)]'
                          : 'border-border hover:border-[var(--line-teal)] hover:bg-[rgba(0,205,171,0.04)]'"
                      >
                        <ProtocolLogo protocol="wireguard" class="h-10 w-10 mb-2" />
                        <span class="text-sm font-semibold text-text">WireGuard</span>
                        <span class="mt-1 text-xs text-center" style="color:var(--fg-3)">Modern, fast</span>
                        <div v-if="selectedProtocol === 'wireguard'" class="absolute top-2 right-2">
                          <CheckCircleIcon class="h-5 w-5 text-[var(--teal)]" />
                        </div>
                      </button>

                      <!-- OpenVPN -->
                      <button
                        type="button"
                        @click="selectProtocol('openvpn')"
                        class="relative flex flex-col items-center p-5 rounded-xl border transition-all"
                        :class="selectedProtocol === 'openvpn'
                          ? 'border-[var(--teal)] bg-[rgba(0,205,171,0.08)] shadow-[0_0_0_3px_rgba(0,205,171,0.14)]'
                          : 'border-border hover:border-[var(--line-teal)] hover:bg-[rgba(0,205,171,0.04)]'"
                      >
                        <ProtocolLogo protocol="openvpn" class="h-10 w-10 mb-2" />
                        <span class="text-sm font-semibold text-text">OpenVPN</span>
                        <span class="mt-1 text-xs text-center" style="color:var(--fg-3)">Proven, flexible</span>
                        <div v-if="selectedProtocol === 'openvpn'" class="absolute top-2 right-2">
                          <CheckCircleIcon class="h-5 w-5 text-[var(--teal)]" />
                        </div>
                      </button>

                      <!-- IPSec/IKEv2 -->
                      <button
                        type="button"
                        @click="selectProtocol('ipsec')"
                        class="relative flex flex-col items-center p-5 rounded-xl border transition-all"
                        :class="selectedProtocol === 'ipsec'
                          ? 'border-[var(--teal)] bg-[rgba(0,205,171,0.08)] shadow-[0_0_0_3px_rgba(0,205,171,0.14)]'
                          : 'border-border hover:border-[var(--line-teal)] hover:bg-[rgba(0,205,171,0.04)]'"
                      >
                        <ProtocolLogo protocol="ipsec" class="h-10 w-10 mb-2" />
                        <span class="text-sm font-semibold text-text">IPSec/IKEv2</span>
                        <span class="mt-1 text-xs text-center" style="color:var(--fg-3)">Enterprise, native</span>
                        <div v-if="selectedProtocol === 'ipsec'" class="absolute top-2 right-2">
                          <CheckCircleIcon class="h-5 w-5 text-[var(--teal)]" />
                        </div>
                      </button>
                    </div>
                  </div>
                </div>

                <!-- Step 2: Mode Selection -->
                <div v-if="currentStep === 'mode'" class="space-y-6">
                  <div>
                    <h4 class="mb-4" style="font-size:13px;font-weight:600;color:var(--fg)">Select Configuration Mode</h4>
                    <div class="grid grid-cols-2 gap-4">
                      <!-- Setup Wizard -->
                      <button
                        type="button"
                        @click="selectMode('wizard')"
                        class="relative flex flex-col items-center p-6 rounded-xl border transition-all text-left"
                        :class="selectedMode === 'wizard'
                          ? 'border-[var(--teal)] bg-[rgba(0,205,171,0.08)] shadow-[0_0_0_3px_rgba(0,205,171,0.14)]'
                          : 'border-border hover:border-[var(--line-teal)] hover:bg-[rgba(0,205,171,0.04)]'"
                      >
                        <div class="flex items-center justify-center h-12 w-12 rounded-full bg-[rgba(0,205,171,0.1)] text-[var(--teal)] mb-3">
                          <SparklesIcon class="h-6 w-6" />
                        </div>
                        <span class="text-base font-semibold text-text">Setup Wizard</span>
                        <span class="mt-1 text-xs text-center" style="color:var(--fg-3)">Guided step-by-step configuration with recommendations</span>
                        <span class="mt-2 inline-flex items-center rounded-[8px] px-2 py-1 text-xs font-medium" style="background:rgba(0,205,171,0.12);color:var(--teal);border:1px solid var(--line-teal)">
                          Recommended
                        </span>
                        <div v-if="selectedMode === 'wizard'" class="absolute top-2 right-2">
                          <CheckCircleIcon class="h-5 w-5 text-[var(--teal)]" />
                        </div>
                      </button>

                      <!-- Expert Mode -->
                      <button
                        type="button"
                        @click="selectMode('expert')"
                        class="relative flex flex-col items-center p-6 rounded-xl border transition-all text-left"
                        :class="selectedMode === 'expert'
                          ? 'border-[var(--teal)] bg-[rgba(0,205,171,0.08)] shadow-[0_0_0_3px_rgba(0,205,171,0.14)]'
                          : 'border-border hover:border-[var(--line-teal)] hover:bg-[rgba(0,205,171,0.04)]'"
                      >
                        <div class="flex items-center justify-center h-12 w-12 rounded-full mb-3" style="background:var(--surface-2);color:var(--fg-3)">
                          <Cog6ToothIcon class="h-6 w-6" />
                        </div>
                        <span class="text-base font-semibold text-text">Expert Mode</span>
                        <span class="mt-1 text-xs text-center" style="color:var(--fg-3)">Full control over all configuration options</span>
                        <span class="mt-2 inline-flex items-center rounded-[8px] px-2 py-1 text-xs font-medium" style="background:var(--surface-2);color:var(--fg-3);border:1px solid var(--line)">
                          Advanced
                        </span>
                        <div v-if="selectedMode === 'expert'" class="absolute top-2 right-2">
                          <CheckCircleIcon class="h-5 w-5 text-[var(--teal)]" />
                        </div>
                      </button>
                    </div>
                  </div>
                </div>
              </div>

              <!-- Footer -->
              <div class="px-6 py-4 border-t border-border flex justify-between items-center">
                <button
                  v-if="currentStep !== 'protocol'"
                  type="button"
                  @click="goBack"
                  class="btn btn-ghost btn-sm"
                >
                  <ArrowLeftIcon class="h-4 w-4 mr-1" />
                  Back
                </button>
                <div v-else></div>

                <div class="flex gap-3">
                  <button
                    type="button"
                    @click="closeModal"
                    class="btn btn-ghost btn-sm"
                  >
                    Cancel
                  </button>
                  <button
                    type="button"
                    @click="proceed"
                    :disabled="!canProceed"
                    class="btn btn-primary btn-sm"
                    :style="!canProceed ? 'opacity:.5;cursor:not-allowed' : ''"
                  >
                    {{ currentStep === 'mode' ? 'Continue' : 'Next' }}
                    <ArrowRightIcon class="h-4 w-4 ml-1" />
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

import ProtocolLogo from '@/components/ui/ProtocolLogo.vue'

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

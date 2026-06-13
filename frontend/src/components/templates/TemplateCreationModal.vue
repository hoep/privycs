<template>
  <TransitionRoot as="template" :show="isOpen">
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
                    <div style="font-family:var(--mono);font-size:10px;letter-spacing:.16em;text-transform:uppercase;color:var(--teal);margin-bottom:6px">[ VPN TEMPLATE ]</div>
                    <DialogTitle as="h3" class="text-lg font-semibold text-text">
                      Create Template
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
                        <span class="mt-1 text-xs text-center" style="color:var(--fg-3)">Peer template</span>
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
                        <span class="mt-1 text-xs text-center" style="color:var(--fg-3)">Client template</span>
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
                        <span class="mt-1 text-xs text-center" style="color:var(--fg-3)">Connection template</span>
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
                    <h4 class="mb-4" style="font-size:13px;font-weight:600;color:var(--fg)">Select Template Type</h4>
                    <div class="grid grid-cols-2 gap-4">
                      <!-- Simple -->
                      <button
                        type="button"
                        @click="selectMode('simple')"
                        class="relative flex flex-col items-center p-6 rounded-xl border transition-all text-left"
                        :class="selectedMode === 'simple'
                          ? 'border-[var(--teal)] bg-[rgba(0,205,171,0.08)] shadow-[0_0_0_3px_rgba(0,205,171,0.14)]'
                          : 'border-border hover:border-[var(--line-teal)] hover:bg-[rgba(0,205,171,0.04)]'"
                      >
                        <div class="flex items-center justify-center h-12 w-12 rounded-full bg-[rgba(0,205,171,0.1)] text-[var(--teal)] mb-3">
                          <SparklesIcon class="h-6 w-6" />
                        </div>
                        <span class="text-base font-semibold text-text">Simple</span>
                        <span class="mt-1 text-xs text-center" style="color:var(--fg-3)">Quick setup with essential options only</span>
                        <span class="mt-2 inline-flex items-center rounded-[8px] px-2 py-1 text-xs font-medium" style="background:rgba(0,205,171,0.12);color:var(--teal);border:1px solid var(--line-teal)">
                          Recommended
                        </span>
                        <div v-if="selectedMode === 'simple'" class="absolute top-2 right-2">
                          <CheckCircleIcon class="h-5 w-5 text-[var(--teal)]" />
                        </div>
                      </button>

                      <!-- Extended -->
                      <button
                        type="button"
                        @click="selectMode('extended')"
                        class="relative flex flex-col items-center p-6 rounded-xl border transition-all text-left"
                        :class="selectedMode === 'extended'
                          ? 'border-[var(--teal)] bg-[rgba(0,205,171,0.08)] shadow-[0_0_0_3px_rgba(0,205,171,0.14)]'
                          : 'border-border hover:border-[var(--line-teal)] hover:bg-[rgba(0,205,171,0.04)]'"
                      >
                        <div class="flex items-center justify-center h-12 w-12 rounded-full mb-3" style="background:var(--surface-2);color:var(--fg-3)">
                          <Cog6ToothIcon class="h-6 w-6" />
                        </div>
                        <span class="text-base font-semibold text-text">Extended</span>
                        <span class="mt-1 text-xs text-center" style="color:var(--fg-3)">Full control with network routing options</span>
                        <span class="mt-2 inline-flex items-center rounded-[8px] px-2 py-1 text-xs font-medium" style="background:var(--surface-2);color:var(--fg-3);border:1px solid var(--line)">
                          Advanced
                        </span>
                        <div v-if="selectedMode === 'extended'" class="absolute top-2 right-2">
                          <CheckCircleIcon class="h-5 w-5 text-[var(--teal)]" />
                        </div>
                      </button>
                    </div>

                    <!-- Mode description -->
                    <div class="mt-4 p-4 rounded-xl" style="background:var(--surface-2);border:1px solid var(--line)">
                      <div v-if="selectedMode === 'simple'" class="text-sm" style="color:var(--fg-3)">
                        <p class="font-medium text-text mb-2">Simple Template includes:</p>
                        <ul class="list-disc list-inside space-y-1">
                          <li>Template name and description</li>
                          <li v-if="selectedProtocol !== 'ipsec'">Interface selection</li>
                          <li v-if="selectedProtocol !== 'ipsec'">Tunnel type (Full / Split)</li>
                          <li v-if="selectedProtocol !== 'ipsec'">Basic keepalive settings</li>
                          <li v-if="selectedProtocol === 'ipsec'">Template type (Site-to-Site / Road Warrior / Hub-Spoke)</li>
                          <li v-if="selectedProtocol === 'ipsec'">Tunnel mode (Full / Split)</li>
                          <li v-if="selectedProtocol === 'ipsec'">Authentication method</li>
                        </ul>
                      </div>
                      <div v-else-if="selectedMode === 'extended'" class="text-sm" style="color:var(--fg-3)">
                        <p class="font-medium text-text mb-2">Extended Template includes everything in Simple, plus:</p>
                        <ul class="list-disc list-inside space-y-1">
                          <li v-if="selectedProtocol === 'wireguard'">Networks behind server (AllowedIPs)</li>
                          <li v-if="selectedProtocol === 'wireguard'">Networks behind peer (client routes)</li>
                          <li v-if="selectedProtocol === 'openvpn'">Push routes (networks to client)</li>
                          <li v-if="selectedProtocol === 'openvpn'">iRoute (networks from client)</li>
                          <li v-if="selectedProtocol === 'openvpn'">DNS server configuration</li>
                          <li v-if="selectedProtocol === 'ipsec'">IKE/ESP encryption proposals</li>
                          <li v-if="selectedProtocol === 'ipsec'">Dead Peer Detection (DPD) settings</li>
                          <li v-if="selectedProtocol === 'ipsec'">Connection behavior (start/close actions)</li>
                          <li v-if="selectedProtocol === 'ipsec'">Lifetime and rekeying configuration</li>
                          <li v-if="selectedProtocol !== 'ipsec'">VPN exit routing settings (for overlay interfaces)</li>
                          <li v-if="selectedProtocol !== 'ipsec'">Bypass network configuration</li>
                        </ul>
                      </div>
                      <div v-else class="text-sm italic" style="color:var(--fg-4)">
                        Select a template type to see details
                      </div>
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
                    {{ currentStep === 'mode' ? 'Create Template' : 'Next' }}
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
</template>

<script setup>
import { ref, computed } from 'vue'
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

const props = defineProps({
  isOpen: {
    type: Boolean,
    required: true
  }
})

const emit = defineEmits(['close', 'create'])

// State
const currentStep = ref('protocol')
const selectedProtocol = ref(null)
const selectedMode = ref(null)

// Computed
const currentStepDescription = computed(() => {
  switch (currentStep.value) {
    case 'protocol':
      return 'Choose the VPN protocol for your template'
    case 'mode':
      const protocolNames = {
        wireguard: 'WireGuard',
        openvpn: 'OpenVPN',
        ipsec: 'IPSec/IKEv2'
      }
      return `Configure ${protocolNames[selectedProtocol.value] || ''} template settings`
    default:
      return ''
  }
})

const canProceed = computed(() => {
  switch (currentStep.value) {
    case 'protocol':
      return selectedProtocol.value !== null
    case 'mode':
      return selectedMode.value !== null
    default:
      return false
  }
})

// Methods
const selectProtocol = (protocol) => {
  selectedProtocol.value = protocol
}

const selectMode = (mode) => {
  selectedMode.value = mode
}

const goBack = () => {
  if (currentStep.value === 'mode') {
    currentStep.value = 'protocol'
    selectedMode.value = null
  }
}

const proceed = () => {
  if (currentStep.value === 'protocol' && selectedProtocol.value) {
    currentStep.value = 'mode'
  } else if (currentStep.value === 'mode' && selectedMode.value) {
    // Emit the selection and close
    emit('create', {
      protocol: selectedProtocol.value,
      mode: selectedMode.value
    })
    closeModal()
  }
}

const closeModal = () => {
  // Reset state
  currentStep.value = 'protocol'
  selectedProtocol.value = null
  selectedMode.value = null
  emit('close')
}
</script>

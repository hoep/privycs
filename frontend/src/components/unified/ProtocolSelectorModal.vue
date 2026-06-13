<template>
  <TransitionRoot as="template" :show="open">
    <Dialog as="div" class="relative z-50" @close="$emit('close')">
      <TransitionChild
        as="template"
        enter="ease-out duration-300"
        enter-from="opacity-0"
        enter-to="opacity-100"
        leave="ease-in duration-200"
        leave-from="opacity-100"
        leave-to="opacity-0"
      >
        <div class="fixed inset-0 bg-overlay backdrop-blur-sm" />
      </TransitionChild>

      <div class="fixed inset-0 z-10 overflow-y-auto">
        <div class="flex min-h-full items-center justify-center p-4">
          <TransitionChild
            as="template"
            enter="ease-out duration-300"
            enter-from="opacity-0 scale-95"
            enter-to="opacity-100 scale-100"
            leave="ease-in duration-200"
            leave-from="opacity-100 scale-100"
            leave-to="opacity-0 scale-95"
          >
            <DialogPanel class="w-full max-w-2xl transform overflow-hidden rounded-2xl bg-surface border border-border shadow-2xl transition-all">
              <!-- Header -->
              <div class="px-6 py-4 border-b border-border">
                <div class="flex items-start justify-between">
                  <div>
                    <div style="font-family:var(--mono);font-size:10px;letter-spacing:.16em;text-transform:uppercase;color:var(--teal);margin-bottom:6px">[ VPN CONNECTION ]</div>
                    <DialogTitle class="text-lg font-semibold text-text">{{ title }}</DialogTitle>
                    <p class="mt-1 text-sm" style="color:var(--fg-3)">{{ subtitle }}</p>
                  </div>
                  <button
                    @click="$emit('close')"
                    class="rounded-[8px] focus:outline-none focus:ring-2 focus:ring-[var(--teal)]"
                    style="color:var(--fg-3)"
                    @mouseover="$event.currentTarget.style.color='var(--fg)'"
                    @mouseout="$event.currentTarget.style.color='var(--fg-3)'"
                  >
                    <XMarkIcon class="h-6 w-6" />
                  </button>
                </div>
              </div>

              <!-- Protocol cards -->
              <div class="px-6 py-6">
                <h4 class="mb-4" style="font-size:13px;font-weight:600;color:var(--fg)">Select VPN Protocol</h4>
                <div class="grid grid-cols-3 gap-4">
                  <!-- WireGuard -->
                  <button
                    type="button"
                    @click="selectProtocol('wireguard')"
                    class="relative flex flex-col items-center p-5 rounded-xl border border-border hover:border-[var(--line-teal)] hover:bg-[rgba(0,205,171,0.04)] transition-all"
                  >
                    <ProtocolLogo protocol="wireguard" class="h-10 w-10 mb-2" />
                    <span class="text-sm font-semibold text-text">WireGuard</span>
                    <span class="mt-1 text-xs text-center" style="color:var(--fg-3)">Fast, modern</span>
                  </button>

                  <!-- OpenVPN -->
                  <button
                    type="button"
                    @click="selectProtocol('openvpn')"
                    class="relative flex flex-col items-center p-5 rounded-xl border border-border hover:border-[var(--line-teal)] hover:bg-[rgba(0,205,171,0.04)] transition-all"
                  >
                    <ProtocolLogo protocol="openvpn" class="h-10 w-10 mb-2" />
                    <span class="text-sm font-semibold text-text">OpenVPN</span>
                    <span class="mt-1 text-xs text-center" style="color:var(--fg-3)">Proven, flexible</span>
                  </button>

                  <!-- IPSec/IKEv2 -->
                  <button
                    type="button"
                    @click="selectProtocol('ipsec')"
                    class="relative flex flex-col items-center p-5 rounded-xl border border-border hover:border-[var(--line-teal)] hover:bg-[rgba(0,205,171,0.04)] transition-all"
                  >
                    <ProtocolLogo protocol="ipsec" class="h-10 w-10 mb-2" />
                    <span class="text-sm font-semibold text-text">IPSec/IKEv2</span>
                    <span class="mt-1 text-xs text-center" style="color:var(--fg-3)">Enterprise, native</span>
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
import { Dialog, DialogPanel, DialogTitle, TransitionRoot, TransitionChild } from '@headlessui/vue'
import { XMarkIcon } from '@heroicons/vue/24/outline'
import ProtocolLogo from '@/components/ui/ProtocolLogo.vue'

defineProps({
  open: {
    type: Boolean,
    required: true
  },
  title: {
    type: String,
    default: 'Select Protocol'
  },
  subtitle: {
    type: String,
    default: 'Choose the VPN protocol for the new connection'
  }
})

const emit = defineEmits(['close', 'select'])

const selectProtocol = (protocol) => {
  emit('select', protocol)
  emit('close')
}
</script>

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
            <DialogPanel class="dlg dlg--md">
              <!-- ================= HEADER ================= -->
              <div class="dlg-head">
                <span class="gi">
                  <ShieldCheckIcon aria-hidden="true" class="h-5 w-5" />
                </span>
                <div>
                  <span class="k"><span class="br">[</span> VPN CONNECTION <span class="br">]</span></span>
                  <DialogTitle as="h2">{{ title }}</DialogTitle>
                  <p class="sub">{{ subtitle }}</p>
                </div>
                <button type="button" class="x" aria-label="Close" @click="$emit('close')">
                  <XMarkIcon class="h-5 w-5" />
                </button>
              </div>

              <!-- ================= BODY ================= -->
              <div class="dlg-body">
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
import { tr } from '@/i18n'
import { Dialog, DialogPanel, DialogTitle, TransitionRoot, TransitionChild } from '@headlessui/vue'
import { XMarkIcon, ShieldCheckIcon } from '@heroicons/vue/24/outline'
import ProtocolLogo from '@/components/ui/ProtocolLogo.vue'

defineProps({
  open: {
    type: Boolean,
    required: true
  },
  title: {
    type: String,
    default: tr('Select Protocol')
  },
  subtitle: {
    type: String,
    default: tr('Choose the VPN protocol for the new connection')
  }
})

const emit = defineEmits(['close', 'select'])

const selectProtocol = (protocol) => {
  emit('select', protocol)
  emit('close')
}
</script>

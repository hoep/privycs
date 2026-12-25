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
            <DialogPanel class="dlg dlg--lg">
              <div class="dlg-head">
                <span class="gi">
                  <CommandLineIcon aria-hidden="true" />
                </span>
                <div>
                  <span class="k"><span class="br">[</span> ENROLLMENT <span class="br">]</span></span>
                  <DialogTitle as="h3">Agent Installation Command</DialogTitle>
                  <p class="sub">
                    Token: <b>{{ token?.label }}</b>
                    <template v-if="token"> &middot; Expires: {{ formatExpiry(token.expires_at) }}</template>
                  </p>
                </div>
                <button type="button" class="x" aria-label="Close" @click="$emit('close')">
                  <XMarkIcon aria-hidden="true" />
                </button>
              </div>

              <div class="dlg-body">
                <!-- Optional VPN protocols, baked into the generated script -->
                <div style="margin-bottom:20px">
                  <label class="flabel">VPN protocols on this site</label>
                  <p class="fhint" style="margin-bottom:10px">WireGuard is always installed. Choose which other protocols the installer sets up.</p>
                  <div
                    v-for="p in protocolOptions"
                    :key="p.key"
                    class="flex items-center justify-between"
                    style="padding:6px 0"
                  >
                    <span class="text-sm" style="color:var(--fg)">{{ p.label }}</span>
                    <button
                      type="button"
                      role="switch"
                      :aria-checked="protocols[p.key]"
                      :aria-label="`Install ${p.label}`"
                      :data-protocol="p.key"
                      :class="['tg', protocols[p.key] ? 'on' : '']"
                      @click="protocols[p.key] = !protocols[p.key]"
                    ></button>
                  </div>
                </div>

                <!-- One-liner -->
                <div>
                  <label class="flabel">One-liner Install</label>
                  <div class="relative">
                    <pre class="inp mono" style="white-space:pre-wrap;word-break:break-all;overflow-x:auto;margin:0">{{ installCommand }}</pre>
                    <button
                      type="button"
                      class="absolute top-2 right-2 px-3 py-1 text-xs font-medium rounded-md transition-colors"
                      style="color:var(--teal);background:rgba(0,205,171,.12)"
                      @click="copyToClipboard(installCommand)"
                    >
                      {{ copied ? 'Copied' : 'Copy' }}
                    </button>
                  </div>
                </div>

                <!-- Manual setup (collapsible) -->
                <div style="margin-top:20px">
                  <button
                    type="button"
                    class="flex items-center gap-2 text-sm"
                    style="color:var(--fg-3);background:transparent;border:0;cursor:pointer;padding:0"
                    @click="showManual = !showManual"
                  >
                    <ChevronRightIcon :class="['h-4 w-4 transition-transform', showManual ? 'rotate-90' : '']" aria-hidden="true" />
                    <span>Or manual setup</span>
                  </button>

                  <div v-if="showManual" class="space-y-3" style="margin-top:14px;padding-left:22px">
                    <div>
                      <p class="flabel" style="margin-bottom:4px">1. Download agent binary</p>
                      <p class="fhint">Place at /opt/privycs/bin/privycs-agent</p>
                    </div>
                    <div>
                      <p class="flabel" style="margin-bottom:4px">2. Write /etc/privycs/privycs.json:</p>
                      <pre class="inp mono" style="overflow-x:auto">{{ manualConfig }}</pre>
                    </div>
                    <div>
                      <p class="flabel" style="margin-bottom:4px">3. Enable and start:</p>
                      <pre class="inp mono">systemctl enable --now privycs-agent</pre>
                    </div>
                  </div>
                </div>
              </div>

              <div class="dlg-foot dlg-foot--end">
                <div class="foot-btns">
                  <button type="button" class="btn btn-primary" @click="$emit('close')">Done</button>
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
import { ref, reactive, computed } from 'vue'
import { Dialog, DialogPanel, DialogTitle, TransitionChild, TransitionRoot } from '@headlessui/vue'
import { CommandLineIcon, XMarkIcon, ChevronRightIcon } from '@heroicons/vue/24/outline'
import { useToast } from '@/composables/useToast'

const props = defineProps({
  open: { type: Boolean, default: false },
  token: { type: Object, default: null }
})

defineEmits(['close'])
const { addToast } = useToast()
const copied = ref(false)
const showManual = ref(false)

// Optional protocols for the new site. Sent as 0/1 query parameters; the
// gateway writes them into the script so it does not ask on the terminal.
const protocolOptions = [
  { key: 'openvpn', label: tr('OpenVPN') },
  { key: 'ipsec', label: tr('strongSwan (IPsec/IKEv2)') }
]
const protocols = reactive({ openvpn: true, ipsec: true })

const gatewayBaseUrl = computed(() => {
  const protocol = window.location.protocol
  const host = window.location.hostname
  return `${protocol}//${host}`
})

const wsUrl = computed(() => {
  const wsProtocol = window.location.protocol === 'https:' ? 'wss' : 'ws'
  const host = window.location.hostname
  return `${wsProtocol}://${host}/ws/agent`
})

const installCommand = computed(() => {
  if (!props.token) return ''
  // The gateway only serves the script to a caller that already holds the
  // token; quoted because "?" is a glob character (zsh aborts on no match).
  const url = `${gatewayBaseUrl.value}/api/v1/admin/enrollment-tokens/${props.token.id}/install-script?token=${encodeURIComponent(props.token.token)}` +
    `&openvpn=${protocols.openvpn ? 1 : 0}&ipsec=${protocols.ipsec ? 1 : 0}`
  return `curl -fsSL "${url}" | sudo bash`
})

const manualConfig = computed(() => {
  if (!props.token) return ''
  return JSON.stringify({
    agent: {
      enrollment_token: props.token.token,
      gateway_url: wsUrl.value
    }
  }, null, 2)
})

const formatExpiry = (dateStr) => {
  if (!dateStr) return tr('Unknown')
  const date = new Date(dateStr)
  const now = new Date()
  const diff = date.getTime() - now.getTime()
  const hours = Math.floor(diff / (1000 * 60 * 60))
  const days = Math.floor(hours / 24)

  if (diff <= 0) return tr('Expired')
  if (days > 0) return tr('{0}d {1}h remaining', [days, hours % 24])
  return tr('{0}h remaining', [hours])
}

const copyToClipboard = async (text) => {
  try {
    if (navigator.clipboard && window.isSecureContext) {
      await navigator.clipboard.writeText(text)
    } else {
      // HTTP fallback
      const textarea = document.createElement('textarea')
      textarea.value = text
      textarea.style.position = 'fixed'
      textarea.style.left = '-9999px'
      document.body.appendChild(textarea)
      textarea.select()
      document.execCommand('copy')
      document.body.removeChild(textarea)
    }
    copied.value = true
    addToast(tr('Copied to clipboard'), 'success')
    setTimeout(() => { copied.value = false }, 2000)
  } catch (err) {
    addToast(tr('Failed to copy to clipboard'), 'error')
  }
}
</script>

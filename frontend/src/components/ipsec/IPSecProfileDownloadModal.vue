<template>
  <TransitionRoot as="template" :show="open">
    <Dialog as="div" class="relative z-50" @close="close">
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
            <DialogPanel class="dlg dlg--sm">
              <div class="dlg-head">
                <span class="gi"><ArrowDownTrayIcon aria-hidden="true" /></span>
                <div>
                  <span class="k"><span class="br">[</span> DOWNLOAD PROFILE <span class="br">]</span></span>
                  <DialogTitle as="h3">Download VPN Profile</DialogTitle>
                  <p class="sub">{{ connection?.connection_name }}</p>
                </div>
                <button type="button" class="x" aria-label="Close" @click="close">
                  <XMarkIcon aria-hidden="true" />
                </button>
              </div>

              <div class="dlg-body">
              <!-- Platform Download Buttons -->
              <div class="space-y-3">
                <!-- iOS / macOS -->
                <button
                  @click="download('ios')"
                  :disabled="downloading"
                  class="w-full flex items-center justify-between dl-row disabled:opacity-50"
                >
                  <div class="flex items-center" style="gap:12px">
                    <div class="flex items-center justify-center" style="width:40px;height:40px;border-radius:10px;background:var(--surface-3)">
                      <svg style="width:22px;height:22px;color:var(--fg-2)" viewBox="0 0 24 24" fill="currentColor"><path d="M18.71 19.5c-.83 1.24-1.71 2.45-3.05 2.47-1.34.03-1.77-.79-3.29-.79-1.53 0-2 .77-3.27.82-1.31.05-2.3-1.32-3.14-2.53C4.25 17 2.94 12.45 4.7 9.39c.87-1.52 2.43-2.48 4.12-2.51 1.28-.02 2.5.87 3.29.87.78 0 2.26-1.07 3.8-.91.65.03 2.47.26 3.64 1.98-.09.06-2.17 1.28-2.15 3.81.03 3.02 2.65 4.03 2.68 4.04-.03.07-.42 1.44-1.38 2.83M13 3.5c.73-.83 1.94-1.46 2.94-1.5.13 1.17-.34 2.35-1.04 3.19-.69.85-1.83 1.51-2.95 1.42-.15-1.15.41-2.35 1.05-3.11z"/></svg>
                    </div>
                    <div class="text-left">
                      <p style="font-size:14px;font-weight:600;color:var(--fg)">iPhone / iPad / macOS</p>
                      <p style="font-size:12px;color:var(--fg-3)">.mobileconfig profile</p>
                    </div>
                  </div>
                  <div v-if="downloading === 'ios'" class="animate-spin rounded-full h-5 w-5" style="border:2px solid var(--line-2);border-bottom-color:var(--teal)"></div>
                  <ArrowDownTrayIcon v-else class="h-5 w-5" style="color:var(--fg-4)" />
                </button>

                <!-- Android -->
                <button
                  @click="download('android')"
                  :disabled="downloading"
                  class="w-full flex items-center justify-between dl-row disabled:opacity-50"
                >
                  <div class="flex items-center" style="gap:12px">
                    <div class="flex items-center justify-center" style="width:40px;height:40px;border-radius:10px;background:rgba(0,205,171,.1)">
                      <svg style="width:22px;height:22px;color:var(--ok-fg)" viewBox="0 0 24 24" fill="currentColor"><path d="M17.523 15.341a.947.947 0 0 0 0-1.887.947.947 0 0 0 0 1.887zm-11.046 0a.947.947 0 0 0 0-1.887.947.947 0 0 0 0 1.887zm11.405-6.02l1.997-3.46a.416.416 0 0 0-.152-.567.416.416 0 0 0-.568.152l-2.024 3.505A12.24 12.24 0 0 0 12 7.739c-1.836 0-3.573.415-5.135 1.152L4.84 5.446a.416.416 0 0 0-.567-.152.416.416 0 0 0-.152.567l1.997 3.46C2.688 11.186.343 14.688 0 18.84h24c-.344-4.152-2.689-7.654-6.118-9.519z"/></svg>
                    </div>
                    <div class="text-left">
                      <p style="font-size:14px;font-weight:600;color:var(--fg)">Android</p>
                      <p style="font-size:12px;color:var(--fg-3)">.sswan strongSwan profile</p>
                    </div>
                  </div>
                  <div v-if="downloading === 'android'" class="animate-spin rounded-full h-5 w-5" style="border:2px solid var(--line-2);border-bottom-color:var(--teal)"></div>
                  <ArrowDownTrayIcon v-else class="h-5 w-5" style="color:var(--fg-4)" />
                </button>

                <!-- Windows -->
                <button
                  @click="download('windows')"
                  :disabled="downloading"
                  class="w-full flex items-center justify-between dl-row disabled:opacity-50"
                >
                  <div class="flex items-center" style="gap:12px">
                    <div class="flex items-center justify-center" style="width:40px;height:40px;border-radius:10px;background:rgba(0,205,171,.1)">
                      <svg style="width:22px;height:22px;color:var(--teal)" viewBox="0 0 24 24" fill="currentColor"><path d="M0 3.449L9.75 2.1v9.451H0m10.949-9.602L24 0v11.4H10.949M0 12.6h9.75v9.451L0 20.699M10.949 12.6H24V24l-12.9-1.801"/></svg>
                    </div>
                    <div class="text-left">
                      <p style="font-size:14px;font-weight:600;color:var(--fg)">Windows</p>
                      <p style="font-size:12px;color:var(--fg-3)">.cmd auto-setup (double-click to install)</p>
                    </div>
                  </div>
                  <div v-if="downloading === 'windows'" class="animate-spin rounded-full h-5 w-5" style="border:2px solid var(--line-2);border-bottom-color:var(--teal)"></div>
                  <ArrowDownTrayIcon v-else class="h-5 w-5" style="color:var(--fg-4)" />
                </button>

                <!-- Linux -->
                <button
                  @click="download('linux')"
                  :disabled="downloading"
                  class="w-full flex items-center justify-between dl-row disabled:opacity-50"
                >
                  <div class="flex items-center" style="gap:12px">
                    <div class="flex items-center justify-center" style="width:40px;height:40px;border-radius:10px;background:rgba(255,176,32,.12)">
                      <svg style="width:22px;height:22px;color:var(--warn-fg)" viewBox="0 0 24 24" fill="currentColor"><path d="M12.504 0c-.155 0-.315.008-.48.021-4.226.333-3.105 4.807-3.17 6.298-.076 1.092-.3 1.953-1.05 3.02-.885 1.051-2.127 2.75-2.716 4.521-.278.832-.41 1.684-.287 2.489a.424.424 0 0 0-.11.135c-.26.268-.45.6-.663.839-.199.199-.485.267-.797.4-.313.136-.658.269-.864.68-.09.189-.136.394-.132.602 0 .199.027.4.055.536.058.399.116.728.04.97-.249.68-.28 1.145-.106 1.484.174.334.535.47.94.601.81.2 1.91.135 2.774.6.926.466 1.866.67 2.616.47.526-.116.97-.464 1.208-.946.587-.003 1.23-.269 2.26-.334.699-.058 1.574.267 2.577.2.025.134.063.198.114.333l.003.003c.391.778 1.113 1.368 1.884 1.43.868.074 1.741-.07 2.51-.603.24-.16.45-.378.663-.544.213-.163.45-.343.762-.534.311-.2.677-.396.9-.665.24-.287.367-.648.268-1.07-.06-.258-.202-.529-.396-.734.098-.663.166-1.347-.003-1.964-.092-.33-.263-.6-.466-.798a.654.654 0 0 0-.074-.077c.396-.59.573-1.164.588-1.734.024-.6-.189-1.2-.57-1.8-.396-.6-.93-1.2-1.528-1.8-.546-.546-.97-1.146-1.238-1.8-.27-.66-.37-1.37-.37-2.1 0-2.25.37-5.1-2.26-6.45A4.322 4.322 0 0 0 12.504 0zm-.253 1.066a3.24 3.24 0 0 1 1.447.396c2.062 1.062 1.758 3.564 1.758 5.738 0 .837.116 1.655.451 2.437.33.78.831 1.455 1.433 2.055.578.578 1.082 1.137 1.437 1.69.359.555.53 1.062.51 1.524-.012.33-.1.66-.34.98-.002-.336-.128-.676-.372-.953-.382-.437-.93-.67-1.532-.839-.598-.165-1.247-.25-1.832-.53a3.99 3.99 0 0 1-1.07-.768c-.12.06-.236.134-.36.194-.497.236-.97.335-1.45.422-.48.088-.96.16-1.431.315a4.84 4.84 0 0 0-1.266.672c-.267-.11-.518-.244-.754-.4-.473-.314-.86-.715-1.162-1.183.223-.066.476-.114.71-.243.463-.252.726-.685.83-1.255.104-.574.037-1.277-.17-2.097-.429-1.702-1.587-3.316-2.426-4.308-.674-.797-.893-1.602-.867-2.543.027-.94.328-2 .837-2.893a5.93 5.93 0 0 1 1.72-1.947A3.67 3.67 0 0 1 12.25 1.066z"/></svg>
                    </div>
                    <div class="text-left">
                      <p style="font-size:14px;font-weight:600;color:var(--fg)">Linux</p>
                      <p style="font-size:12px;color:var(--fg-3)">.sh auto-setup script (strongSwan/swanctl)</p>
                    </div>
                  </div>
                  <div v-if="downloading === 'linux'" class="animate-spin rounded-full h-5 w-5" style="border:2px solid var(--line-2);border-bottom-color:var(--teal)"></div>
                  <ArrowDownTrayIcon v-else class="h-5 w-5" style="color:var(--fg-4)" />
                </button>

                <!-- PKCS#12 Certificate Bundle -->
                <button
                  @click="download('pkcs12')"
                  :disabled="downloading"
                  class="w-full flex items-center justify-between dl-row disabled:opacity-50"
                >
                  <div class="flex items-center" style="gap:12px">
                    <div class="flex items-center justify-center" style="width:40px;height:40px;border-radius:10px;background:rgba(124,77,255,.14)">
                      <svg style="width:22px;height:22px;color:#7C4DFF" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><rect x="3" y="11" width="18" height="11" rx="2" ry="2"/><path d="M7 11V7a5 5 0 0 1 10 0v4"/></svg>
                    </div>
                    <div class="text-left">
                      <p style="font-size:14px;font-weight:600;color:var(--fg)">PKCS#12 Certificate</p>
                      <p style="font-size:12px;color:var(--fg-3)">.p12 bundle (manual setup)</p>
                    </div>
                  </div>
                  <div v-if="downloading === 'pkcs12'" class="animate-spin rounded-full h-5 w-5" style="border:2px solid var(--line-2);border-bottom-color:var(--teal)"></div>
                  <ArrowDownTrayIcon v-else class="h-5 w-5" style="color:var(--fg-4)" />
                </button>
              </div>

              <!-- The bundle is encrypted; without its password it cannot be imported. -->
              <div v-if="p12Password" class="dl-row" style="margin-top:16px" data-testid="p12-password">
                <label class="flabel">Password of the .p12 file</label>
                <div class="flex items-center" style="gap:8px">
                  <input :value="p12Password" type="text" readonly class="inp mono" aria-label="Password of the .p12 file" @focus="$event.target.select()" />
                  <button type="button" class="btn btn-ghost" @click="copyPassword">Copy</button>
                </div>
                <div class="fhint">You need it when you import the file on the device.</div>
              </div>

              <div v-if="failure" class="rounded-xl px-4 py-3" style="background:rgba(238,66,61,.1);border:1px solid rgba(238,66,61,.3);margin-top:16px" role="alert">
                <p style="color:var(--danger-fg);margin:0;font-size:13px">{{ failure }}</p>
              </div>
              </div>

              <div class="dlg-foot dlg-foot--end">
                <div class="foot-btns">
                  <button type="button" class="btn btn-ghost" @click="close">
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

<script setup>
/**
 * Download of an IPSec client's profile, one format per platform. Shows the
 * server's reason when a profile is refused, and the password of the PKCS#12
 * bundle, which only comes with the download.
 */
import { tr } from '@/i18n'
import { ref, watch } from 'vue'
import { Dialog, DialogPanel, DialogTitle, TransitionRoot, TransitionChild } from '@headlessui/vue'
import { ArrowDownTrayIcon, XMarkIcon } from '@heroicons/vue/24/outline'
import {
  downloadIPSecIOSProfile,
  downloadIPSecAndroidProfile,
  downloadIPSecWindowsProfile,
  downloadIPSecLinuxProfile,
  downloadIPSecPKCS12WithPassword,
} from '@/services/ipsecApi'
import { useToast } from '@/composables/useToast'

const props = defineProps({
  open: { type: Boolean, default: false },
  // { id, connection_name }
  connection: { type: Object, default: null },
})
const emit = defineEmits(['close'])
const { showToast } = useToast()

const downloading = ref(null)
const failure = ref('')
const p12Password = ref('')

const PROFILES = {
  ios: { load: downloadIPSecIOSProfile, suffix: '.mobileconfig' },
  android: { load: downloadIPSecAndroidProfile, suffix: '.sswan' },
  windows: { load: downloadIPSecWindowsProfile, suffix: '-vpn-setup.cmd' },
  linux: { load: downloadIPSecLinuxProfile, suffix: '-vpn-setup.sh' },
}

function reset() {
  downloading.value = null
  failure.value = ''
  p12Password.value = ''
}
watch(() => [props.open, props.connection?.id], reset)

function close() {
  reset()
  emit('close')
}

function save(blob, filename) {
  const url = window.URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = url
  a.download = filename
  document.body.appendChild(a)
  a.click()
  document.body.removeChild(a)
  window.URL.revokeObjectURL(url)
  showToast(tr('Downloaded {0}', [filename]), 'success')
}

async function download(type) {
  if (!props.connection) return
  const { id, connection_name: name } = props.connection
  downloading.value = type
  failure.value = ''
  p12Password.value = ''
  try {
    if (type === 'pkcs12') {
      const { blob, password } = await downloadIPSecPKCS12WithPassword(id)
      if (props.connection?.id !== id) return
      p12Password.value = password
      save(blob, `${name}.p12`)
    } else {
      const { load, suffix } = PROFILES[type]
      save(await load(id), name + suffix)
    }
  } catch (err) {
    console.error(`Failed to download IPSec ${type} profile:`, err)
    failure.value = (err?.message || tr('The profile could not be downloaded')).replace(/^HTTP \d+: /, '')
  } finally {
    downloading.value = null
  }
}

async function copyPassword() {
  try {
    await navigator.clipboard.writeText(p12Password.value)
    showToast(tr('Password copied'), 'success')
  } catch {
    showToast(tr('Copying is not possible here. Select the password and copy it by hand.'), 'warning')
  }
}
</script>

<style>
/* Lives under .dlg so the dlg-kit tokens resolve on the teleported
   DialogPanel. Not scoped because HeadlessUI teleports the panel to <body>. */
.dlg .dl-row {
  padding: 14px 16px;
  border: 1px solid var(--line);
  border-radius: 12px;
  background: var(--surface-2);
  transition: .15s;
}
.dlg button.dl-row:hover { border-color: var(--line-2); background: var(--surface-3); }
</style>

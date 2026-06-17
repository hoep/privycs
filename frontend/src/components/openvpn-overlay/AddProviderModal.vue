<template>
  <TransitionRoot as="template" :show="true" @after-leave="$emit('close')">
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
        <div class="fixed inset-0 ap-backdrop transition-opacity" />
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
            <DialogPanel class="set-scope ap-panel relative transform text-left transition-all sm:my-8 sm:w-full sm:max-w-2xl">
              <div class="ap-head">
                <div class="ap-icon">
                  <svg class="ap-proto-openvpn" viewBox="0 0 24 24" aria-hidden="true">
                    <path d="M12 .357C5.385.357 0 5.69 0 12.254c0 4.36 2.358 8.153 5.896 10.204l.77-5.076a7.046 7.046 0 01-1.846-4.719c0-3.897 3.18-7.076 7.13-7.076 3.948 0 7.126 3.18 7.126 7.076 0 1.847-.717 3.488-1.846 4.77L18 22.51c3.59-2.05 6-5.899 6-10.258C24 5.69 18.615.357 12 .357zm-.05 8.157a3.786 3.786 0 00-3.796 3.795 3.738 3.738 0 002.461 3.54L9.13 23.643h5.64l-1.435-7.795c1.385-.564 2.41-1.898 2.41-3.54a3.786 3.786 0 00-3.795-3.794z"/>
                  </svg>
                </div>
                <div class="ap-headtext">
                  <span class="kick">OpenVPN Overlay</span>
                  <DialogTitle as="h3" class="ttl ap-title">
                    Add OpenVPN Provider
                  </DialogTitle>
                </div>
                <button
                  @click="$emit('close')"
                  type="button"
                  class="ap-close"
                >
                  <XMarkIcon class="h-5 w-5" />
                </button>
              </div>

              <form @submit.prevent="handleSubmit" class="ap-body">
                <!-- Agent Selection -->
                <div>
                  <label class="fl">
                    Target Agent
                  </label>
                  <AppListbox
                    v-model="form.agent_id"
                    :options="agents.map(a => ({ value: a.agent_id, label: `${a.agent_id} (${a.location || 'Unknown'})` }))"
                    placeholder="Select an agent"
                  />
                  <p class="fh">
                    The agent that will manage this VPN provider
                  </p>
                </div>

                <!-- Basic Info -->
                <div class="sgrid2">
                  <div>
                    <label class="fl">
                      Provider Name
                    </label>
                    <input
                      v-model="form.name"
                      type="text"
                      required
                      class="inp"
                      placeholder="e.g., NordVPN, Mullvad"
                    />
                  </div>
                  <div>
                    <label class="fl">
                      Provider Type
                    </label>
                    <AppListbox
                      v-model="form.provider_type"
                      :options="[
                        { value: 'commercial', label: 'Commercial VPN' },
                        { value: 'self_hosted', label: 'Self-Hosted' },
                        { value: 'p2p', label: 'Peer-to-Peer' },
                      ]"
                      placeholder="Select type..."
                    />
                  </div>
                </div>

                <!-- Authentication Type -->
                <div>
                  <label class="fl">
                    Authentication Type
                  </label>
                  <AppListbox
                    v-model="form.auth_type"
                    :options="[
                      { value: 'certificate', label: 'Certificate Only' },
                      { value: 'userpass', label: 'Username/Password' },
                      { value: 'certificate_userpass', label: 'Certificate + Password' },
                    ]"
                    placeholder="Select auth type..."
                  />
                </div>

                <!-- CA Certificate -->
                <div>
                  <label class="fl">
                    CA Certificate
                  </label>
                  <textarea
                    v-model="form.ca_certificate"
                    required
                    rows="4"
                    class="inp mono ap-textarea"
                    placeholder="-----BEGIN CERTIFICATE-----
...
-----END CERTIFICATE-----"
                  ></textarea>
                </div>

                <!-- Client Certificate (optional) -->
                <div v-if="form.auth_type === 'certificate' || form.auth_type === 'certificate_userpass'">
                  <label class="fl">
                    Client Certificate
                  </label>
                  <textarea
                    v-model="form.client_certificate"
                    rows="4"
                    class="inp mono ap-textarea"
                    placeholder="-----BEGIN CERTIFICATE-----
...
-----END CERTIFICATE-----"
                  ></textarea>
                </div>

                <!-- Client Key (optional) -->
                <div v-if="form.auth_type === 'certificate' || form.auth_type === 'certificate_userpass'">
                  <label class="fl">
                    Client Private Key
                  </label>
                  <textarea
                    v-model="form.client_key"
                    rows="4"
                    class="inp mono ap-textarea"
                    placeholder="-----BEGIN PRIVATE KEY-----
...
-----END PRIVATE KEY-----"
                  ></textarea>
                </div>

                <!-- TLS Auth Key (optional) -->
                <div>
                  <label class="fl">
                    TLS Auth Key <span class="opt">(optional)</span>
                  </label>
                  <textarea
                    v-model="form.tls_auth_key"
                    rows="3"
                    class="inp mono ap-textarea"
                    placeholder="-----BEGIN OpenVPN Static key V1-----
...
-----END OpenVPN Static key V1-----"
                  ></textarea>
                  <div v-if="form.tls_auth_key" class="ap-subfield">
                    <label class="fl">
                      TLS Auth Direction
                    </label>
                    <AppListbox
                      v-model="form.tls_auth_direction"
                      :options="[
                        { value: null, label: 'None' },
                        { value: 0, label: '0 (Server)' },
                        { value: 1, label: '1 (Client)' },
                      ]"
                      placeholder="None"
                    />
                  </div>
                </div>

                <!-- Username/Password -->
                <div v-if="form.auth_type === 'userpass' || form.auth_type === 'certificate_userpass'" class="sgrid2">
                  <div>
                    <label class="fl">
                      Username
                    </label>
                    <input
                      v-model="form.username"
                      type="text"
                      class="inp"
                    />
                  </div>
                  <div>
                    <label class="fl">
                      Password
                    </label>
                    <input
                      v-model="form.password"
                      type="password"
                      class="inp"
                    />
                  </div>
                </div>

                <!-- Error Display -->
                <div v-if="error" class="ap-note ap-note--danger">
                  <ExclamationCircleIcon class="ap-note-icon" />
                  <p class="txt ap-note-text">{{ error }}</p>
                </div>

                <!-- Actions -->
                <div class="ap-btnbar">
                  <button
                    type="button"
                    @click="$emit('close')"
                    class="btn btn-ghost btn-sm"
                  >
                    Cancel
                  </button>
                  <button
                    type="submit"
                    :disabled="submitting || !form.agent_id"
                    class="btn btn-primary btn-sm"
                  >
                    <span v-if="submitting" class="ap-loading">
                      <svg class="ap-spin" fill="none" viewBox="0 0 24 24">
                        <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
                        <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
                      </svg>
                      Creating...
                    </span>
                    <span v-else>Create Provider</span>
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
import { ref, onMounted } from 'vue'
import {
  Dialog,
  DialogPanel,
  DialogTitle,
  TransitionChild,
  TransitionRoot
} from '@headlessui/vue'
import { XMarkIcon, ExclamationCircleIcon } from '@heroicons/vue/24/outline'
import * as openvpnOverlayApi from '@/services/openvpnOverlayApi'
import AppListbox from '@/components/ui/AppListbox.vue'
import gatewayService from '@/services/gateway.service'

const emit = defineEmits(['close', 'created'])

const agents = ref([])
const form = ref({
  agent_id: '',
  name: '',
  provider_type: 'commercial',
  auth_type: 'certificate',
  ca_certificate: '',
  client_certificate: '',
  client_key: '',
  tls_auth_key: '',
  tls_auth_direction: null,
  username: '',
  password: ''
})

const submitting = ref(false)
const error = ref('')

async function loadAgents() {
  try {
    const response = await gatewayService.getAgents()
    // API returns array directly, not wrapped in object
    agents.value = Array.isArray(response) ? response : (response.agents || [])
    // Auto-select first agent if only one
    if (agents.value.length === 1) {
      form.value.agent_id = agents.value[0].agent_id
    }
  } catch (err) {
    console.error('Failed to load agents:', err)
  }
}

async function handleSubmit() {
  submitting.value = true
  error.value = ''

  try {
    const data = {
      name: form.value.name,
      provider_type: form.value.provider_type,
      auth_type: form.value.auth_type,
      ca_certificate: form.value.ca_certificate
    }

    if (form.value.client_certificate) {
      data.client_certificate = form.value.client_certificate
    }
    if (form.value.client_key) {
      data.client_key = form.value.client_key
    }
    if (form.value.tls_auth_key) {
      data.tls_auth_key = form.value.tls_auth_key
      data.tls_auth_direction = form.value.tls_auth_direction
    }
    if (form.value.username) {
      data.username = form.value.username
    }
    if (form.value.password) {
      data.password = form.value.password
    }

    await openvpnOverlayApi.createProvider(form.value.agent_id, data)
    emit('created')
  } catch (err) {
    error.value = err.message || 'Failed to create provider'
  } finally {
    submitting.value = false
  }
}

onMounted(() => {
  loadAgents()
})
</script>

<style scoped>
.ap-backdrop {
  background: rgba(0, 0, 0, .55);
}

.ap-panel {
  background: var(--card);
  border: 1px solid var(--line);
  border-radius: 16px;
  padding: 22px;
  box-shadow: 0 18px 50px -12px rgba(0, 0, 0, 0.45);
}

.ap-head {
  display: flex;
  align-items: flex-start;
  gap: 14px;
}

.ap-icon {
  flex-shrink: 0;
  display: flex;
  align-items: center;
  justify-content: center;
  width: 40px;
  height: 40px;
  border-radius: 12px;
  background: rgb(var(--color-proto-openvpn) / 0.10);
  border: 1px solid rgb(var(--color-proto-openvpn) / 0.30);
}

.ap-proto-openvpn {
  width: 22px;
  height: 22px;
  fill: rgb(var(--color-proto-openvpn) / 1);
}

.ap-headtext {
  display: flex;
  flex-direction: column;
  gap: 3px;
  min-width: 0;
}

.ap-title {
  color: var(--fg);
}

.ap-close {
  margin-left: auto;
  color: var(--fg-3);
  background: transparent;
  border: 0;
  cursor: pointer;
  transition: .16s;
}

.ap-close:hover {
  color: var(--fg);
}

.ap-body {
  margin-top: 20px;
  display: flex;
  flex-direction: column;
  gap: 18px;
}

.ap-textarea {
  resize: vertical;
  min-height: 88px;
  line-height: 1.55;
}

.ap-subfield {
  margin-top: 12px;
}

.ap-note {
  display: flex;
  gap: 12px;
  padding: 14px;
  border-radius: 12px;
  border: 1px solid var(--line);
  background: var(--surface-2);
}

.ap-note-icon {
  flex-shrink: 0;
  width: 20px;
  height: 20px;
}

.ap-note-text {
  min-width: 0;
}

.ap-note--danger {
  border-color: rgba(244, 63, 94, 0.28);
  background: rgba(244, 63, 94, 0.08);
}

.ap-note--danger .ap-note-icon {
  color: var(--danger-fg);
}

.ap-btnbar {
  margin-top: 4px;
  padding-top: 18px;
  border-top: 1px solid var(--line);
  display: flex;
  justify-content: flex-end;
  gap: 10px;
}

.ap-loading {
  display: inline-flex;
  align-items: center;
}

.ap-spin {
  width: 16px;
  height: 16px;
  margin-right: 8px;
  margin-left: -2px;
  animation: ap-spin 1s linear infinite;
}

@keyframes ap-spin {
  to { transform: rotate(360deg); }
}
</style>

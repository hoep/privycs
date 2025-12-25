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
        <div class="fixed inset-0 bg-gray-500 bg-opacity-75 transition-opacity" />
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
            <DialogPanel class="relative transform overflow-hidden rounded-lg bg-white dark:bg-gray-900 px-4 pb-4 pt-5 text-left shadow-xl transition-all sm:my-8 sm:w-full sm:max-w-lg sm:p-6">
              <div>
                <div class="flex items-center justify-between mb-4">
                  <DialogTitle as="h3" class="text-lg font-semibold leading-6 text-gray-900 dark:text-white">
                    Add Exit to {{ provider.name }}
                  </DialogTitle>
                  <button
                    @click="$emit('close')"
                    class="text-gray-400 hover:text-gray-500 dark:hover:text-gray-300"
                  >
                    <XMarkIcon class="h-6 w-6" />
                  </button>
                </div>

                <form @submit.prevent="handleSubmit" class="space-y-4">
                  <!-- Exit Name -->
                  <div>
                    <label class="block text-sm font-medium text-gray-700 dark:text-gray-300">
                      Exit Name
                    </label>
                    <input
                      v-model="form.exit_name"
                      type="text"
                      required
                      class="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500 dark:bg-gray-800 dark:border-gray-600 dark:text-white sm:text-sm"
                      placeholder="e.g., US-East, Germany-Frankfurt"
                    />
                  </div>

                  <!-- Remote Host & Port -->
                  <div class="grid grid-cols-2 gap-4">
                    <div>
                      <label class="block text-sm font-medium text-gray-700 dark:text-gray-300">
                        Remote Host
                      </label>
                      <input
                        v-model="form.remote_host"
                        type="text"
                        required
                        class="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500 dark:bg-gray-800 dark:border-gray-600 dark:text-white sm:text-sm"
                        placeholder="vpn.example.com"
                      />
                    </div>
                    <div>
                      <label class="block text-sm font-medium text-gray-700 dark:text-gray-300">
                        Remote Port
                      </label>
                      <input
                        v-model.number="form.remote_port"
                        type="number"
                        required
                        min="1"
                        max="65535"
                        class="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500 dark:bg-gray-800 dark:border-gray-600 dark:text-white sm:text-sm"
                        placeholder="1194"
                      />
                    </div>
                  </div>

                  <!-- Protocol -->
                  <div>
                    <label class="block text-sm font-medium text-gray-700 dark:text-gray-300">
                      Protocol
                    </label>
                    <select
                      v-model="form.protocol"
                      class="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500 dark:bg-gray-800 dark:border-gray-600 dark:text-white sm:text-sm"
                    >
                      <option value="udp">UDP</option>
                      <option value="tcp">TCP</option>
                    </select>
                  </div>

                  <!-- Location -->
                  <div class="grid grid-cols-3 gap-4">
                    <div>
                      <label class="block text-sm font-medium text-gray-700 dark:text-gray-300">
                        Country Code
                      </label>
                      <input
                        v-model="form.country_code"
                        type="text"
                        required
                        maxlength="2"
                        class="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500 dark:bg-gray-800 dark:border-gray-600 dark:text-white sm:text-sm uppercase"
                        placeholder="US"
                      />
                    </div>
                    <div>
                      <label class="block text-sm font-medium text-gray-700 dark:text-gray-300">
                        City (optional)
                      </label>
                      <input
                        v-model="form.city"
                        type="text"
                        class="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500 dark:bg-gray-800 dark:border-gray-600 dark:text-white sm:text-sm"
                        placeholder="New York"
                      />
                    </div>
                    <div>
                      <label class="block text-sm font-medium text-gray-700 dark:text-gray-300">
                        Region (optional)
                      </label>
                      <input
                        v-model="form.region"
                        type="text"
                        class="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500 dark:bg-gray-800 dark:border-gray-600 dark:text-white sm:text-sm"
                        placeholder="NY"
                      />
                    </div>
                  </div>

                  <!-- Extra Config -->
                  <div>
                    <label class="block text-sm font-medium text-gray-700 dark:text-gray-300">
                      Extra Configuration (optional)
                    </label>
                    <textarea
                      v-model="form.extra_config"
                      rows="3"
                      class="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500 dark:bg-gray-800 dark:border-gray-600 dark:text-white sm:text-sm font-mono text-xs"
                      placeholder="Additional OpenVPN directives, one per line"
                    ></textarea>
                  </div>

                  <!-- Error Display -->
                  <div v-if="error" class="rounded-md bg-error-50 dark:bg-error-900/50 p-4">
                    <div class="flex">
                      <ExclamationCircleIcon class="h-5 w-5 text-error-400" />
                      <div class="ml-3">
                        <h3 class="text-sm font-medium text-error-800 dark:text-error-200">{{ error }}</h3>
                      </div>
                    </div>
                  </div>

                  <!-- Actions -->
                  <div class="mt-5 sm:mt-6 sm:grid sm:grid-flow-row-dense sm:grid-cols-2 sm:gap-3">
                    <button
                      type="submit"
                      :disabled="submitting"
                      class="inline-flex w-full justify-center rounded-md bg-primary-600 px-3 py-2 text-sm font-semibold text-white shadow-sm hover:bg-primary-500 focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary-600 sm:col-start-2 disabled:opacity-50"
                    >
                      <span v-if="submitting" class="flex items-center">
                        <svg class="animate-spin -ml-1 mr-2 h-4 w-4 text-white" fill="none" viewBox="0 0 24 24">
                          <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
                          <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
                        </svg>
                        Creating...
                      </span>
                      <span v-else>Add Exit</span>
                    </button>
                    <button
                      type="button"
                      @click="$emit('close')"
                      class="mt-3 inline-flex w-full justify-center rounded-md bg-white dark:bg-gray-800 px-3 py-2 text-sm font-semibold text-gray-900 dark:text-white shadow-sm ring-1 ring-inset ring-gray-300 dark:ring-gray-700 hover:bg-gray-50 dark:hover:bg-gray-700 sm:col-start-1 sm:mt-0"
                    >
                      Cancel
                    </button>
                  </div>
                </form>
              </div>
            </DialogPanel>
          </TransitionChild>
        </div>
      </div>
    </Dialog>
  </TransitionRoot>
</template>

<script setup>
import { ref } from 'vue'
import {
  Dialog,
  DialogPanel,
  DialogTitle,
  TransitionChild,
  TransitionRoot
} from '@headlessui/vue'
import { XMarkIcon, ExclamationCircleIcon } from '@heroicons/vue/24/outline'
import * as openvpnOverlayApi from '@/services/openvpnOverlayApi'

const props = defineProps({
  provider: {
    type: Object,
    required: true
  }
})

const emit = defineEmits(['close', 'created'])

const form = ref({
  exit_name: '',
  remote_host: '',
  remote_port: 1194,
  protocol: 'udp',
  country_code: '',
  city: '',
  region: '',
  extra_config: ''
})

const submitting = ref(false)
const error = ref('')

async function handleSubmit() {
  submitting.value = true
  error.value = ''

  try {
    const data = {
      provider_id: props.provider.id,
      exit_name: form.value.exit_name,
      remote_host: form.value.remote_host,
      remote_port: form.value.remote_port,
      protocol: form.value.protocol,
      country_code: form.value.country_code.toUpperCase()
    }

    if (form.value.city) {
      data.city = form.value.city
    }
    if (form.value.region) {
      data.region = form.value.region
    }
    if (form.value.extra_config) {
      data.extra_config = form.value.extra_config
    }

    await openvpnOverlayApi.createExit(data)
    emit('created')
  } catch (err) {
    error.value = err.message || 'Failed to create exit'
  } finally {
    submitting.value = false
  }
}
</script>

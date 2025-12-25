<template>
  <TransitionRoot :show="show" as="template">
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
        <div class="fixed inset-0 bg-gray-500 bg-opacity-75 dark:bg-gray-900 dark:bg-opacity-75 transition-opacity" />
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
            <DialogPanel class="relative transform overflow-hidden rounded-lg bg-white dark:bg-gray-800 px-4 pb-4 pt-5 text-left shadow-xl transition-all sm:my-8 sm:w-full sm:max-w-lg sm:p-6">
              <div>
                <div class="mx-auto flex h-12 w-12 items-center justify-center rounded-full bg-primary-100 dark:bg-primary-900/30">
                  <LinkIcon class="h-6 w-6 text-primary-600 dark:text-primary-400" />
                </div>
                <div class="mt-3 text-center sm:mt-5">
                  <DialogTitle as="h3" class="text-base font-semibold leading-6 text-gray-900 dark:text-white">
                    Link Provider to Interface
                  </DialogTitle>
                  <div class="mt-2">
                    <p class="text-sm text-gray-500 dark:text-gray-400">
                      Link <span class="font-semibold text-primary-600 dark:text-primary-400">{{ provider.provider_name }}</span> to a WireGuard interface and configure routing strategy.
                    </p>
                  </div>
                </div>
              </div>

              <div class="mt-6 space-y-4">
                <!-- Interface Selection -->
                <div>
                  <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-2">
                    Select Interface
                  </label>
                  <Listbox v-model="selectedInterface">
                    <div class="relative mt-1">
                      <ListboxButton class="relative w-full cursor-default rounded-md border border-gray-300 dark:border-gray-600 bg-white dark:bg-gray-700 py-2 pl-3 pr-10 text-left shadow-sm focus:border-primary-500 focus:outline-none focus:ring-1 focus:ring-primary-500 sm:text-sm">
                        <span v-if="selectedInterface" class="block truncate text-gray-900 dark:text-white">
                          {{ selectedInterface.interface_name }}
                        </span>
                        <span v-else class="block truncate text-gray-400">
                          Select an interface...
                        </span>
                        <span class="pointer-events-none absolute inset-y-0 right-0 flex items-center pr-2">
                          <ChevronUpDownIcon class="h-5 w-5 text-gray-400" />
                        </span>
                      </ListboxButton>
                      <transition
                        leave-active-class="transition duration-100 ease-in"
                        leave-from-class="opacity-100"
                        leave-to-class="opacity-0"
                      >
                        <ListboxOptions class="absolute z-10 mt-1 max-h-60 w-full overflow-auto rounded-md bg-white dark:bg-gray-700 py-1 text-base shadow-lg ring-1 ring-black ring-opacity-5 focus:outline-none sm:text-sm">
                          <ListboxOption
                            v-for="iface in interfaces"
                            :key="iface.id"
                            :value="iface"
                            v-slot="{ active, selected }"
                            as="template"
                          >
                            <li :class="[
                              active ? 'bg-primary-600 text-white' : 'text-gray-900 dark:text-white',
                              'relative cursor-default select-none py-2 pl-3 pr-9'
                            ]">
                              <span :class="[selected ? 'font-semibold' : 'font-normal', 'block truncate']">
                                {{ iface.interface_name }}
                              </span>
                              <span v-if="selected" :class="[
                                active ? 'text-white' : 'text-primary-600 dark:text-primary-400',
                                'absolute inset-y-0 right-0 flex items-center pr-4'
                              ]">
                                <CheckIcon class="h-5 w-5" />
                              </span>
                            </li>
                          </ListboxOption>
                        </ListboxOptions>
                      </transition>
                    </div>
                  </Listbox>
                </div>

                <!-- Routing Strategy -->
                <div>
                  <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-2">
                    Routing Strategy
                  </label>
                  <Listbox v-model="routingStrategy">
                    <div class="relative mt-1">
                      <ListboxButton class="relative w-full cursor-default rounded-md border border-gray-300 dark:border-gray-600 bg-white dark:bg-gray-700 py-2 pl-3 pr-10 text-left shadow-sm focus:border-primary-500 focus:outline-none focus:ring-1 focus:ring-primary-500 sm:text-sm">
                        <span class="block truncate text-gray-900 dark:text-white">
                          {{ strategyLabels[routingStrategy] }}
                        </span>
                        <span class="pointer-events-none absolute inset-y-0 right-0 flex items-center pr-2">
                          <ChevronUpDownIcon class="h-5 w-5 text-gray-400" />
                        </span>
                      </ListboxButton>
                      <transition
                        leave-active-class="transition duration-100 ease-in"
                        leave-from-class="opacity-100"
                        leave-to-class="opacity-0"
                      >
                        <ListboxOptions class="absolute z-10 mt-1 max-h-60 w-full overflow-auto rounded-md bg-white dark:bg-gray-700 py-1 text-base shadow-lg ring-1 ring-black ring-opacity-5 focus:outline-none sm:text-sm">
                          <ListboxOption
                            v-for="strategy in strategies"
                            :key="strategy.value"
                            :value="strategy.value"
                            v-slot="{ active, selected }"
                            as="template"
                          >
                            <li :class="[
                              active ? 'bg-primary-600 text-white' : 'text-gray-900 dark:text-white',
                              'relative cursor-default select-none py-2 pl-3 pr-9'
                            ]">
                              <div class="flex flex-col">
                                <span :class="[selected ? 'font-semibold' : 'font-normal']">
                                  {{ strategy.label }}
                                </span>
                                <span :class="[
                                  active ? 'text-primary-100' : 'text-gray-500 dark:text-gray-400',
                                  'text-xs mt-1'
                                ]">
                                  {{ strategy.description }}
                                </span>
                              </div>
                              <span v-if="selected" :class="[
                                active ? 'text-white' : 'text-primary-600 dark:text-primary-400',
                                'absolute inset-y-0 right-0 flex items-center pr-4'
                              ]">
                                <CheckIcon class="h-5 w-5" />
                              </span>
                            </li>
                          </ListboxOption>
                        </ListboxOptions>
                      </transition>
                    </div>
                  </Listbox>
                </div>

                <!-- Error Message -->
                <div v-if="error" class="rounded-md bg-error-50 dark:bg-error-900/20 p-4">
                  <div class="flex">
                    <div class="flex-shrink-0">
                      <ExclamationCircleIcon class="h-5 w-5 text-error-400" />
                    </div>
                    <div class="ml-3">
                      <p class="text-sm text-error-800 dark:text-error-200">{{ error }}</p>
                    </div>
                  </div>
                </div>
              </div>

              <div class="mt-5 sm:mt-6 sm:grid sm:grid-flow-row-dense sm:grid-cols-2 sm:gap-3">
                <button
                  type="button"
                  :disabled="!selectedInterface || linking"
                  @click="handleLink"
                  class="inline-flex w-full justify-center rounded-md bg-primary-600 px-3 py-2 text-sm font-semibold text-white shadow-sm hover:bg-primary-500 focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary-600 disabled:opacity-50 disabled:cursor-not-allowed sm:col-start-2"
                >
                  <span v-if="linking">Linking...</span>
                  <span v-else>Link Provider</span>
                </button>
                <button
                  type="button"
                  @click="$emit('close')"
                  class="mt-3 inline-flex w-full justify-center rounded-md bg-white dark:bg-gray-700 px-3 py-2 text-sm font-semibold text-gray-900 dark:text-white shadow-sm ring-1 ring-inset ring-gray-300 dark:ring-gray-600 hover:bg-gray-50 dark:hover:bg-gray-600 sm:col-start-1 sm:mt-0"
                >
                  Cancel
                </button>
              </div>
            </DialogPanel>
          </TransitionChild>
        </div>
      </div>
    </Dialog>
  </TransitionRoot>
</template>

<script setup>
import { ref, onMounted } from 'vue';
import { Dialog, DialogPanel, DialogTitle, TransitionRoot, TransitionChild, Listbox, ListboxButton, ListboxOptions, ListboxOption } from '@headlessui/vue';
import { LinkIcon, ExclamationCircleIcon, CheckIcon, ChevronUpDownIcon } from '@heroicons/vue/24/outline';
import { apiRequest } from '@/config/api';
import { linkRoutingInterfaces } from '@/services/overlayRoutingApi';

const props = defineProps({
  show: Boolean,
  provider: {
    type: Object,
    required: true
  }
});

const emit = defineEmits(['close', 'linked']);

const interfaces = ref([]);
const selectedInterface = ref(null);
const routingStrategy = ref('round-robin');
const linking = ref(false);
const error = ref(null);

const strategies = [
  { value: 'round-robin', label: 'Round Robin', description: 'Distribute traffic evenly' },
  { value: 'failover', label: 'Failover', description: 'Use first provider, failover if unavailable' },
  { value: 'geo-based', label: 'Geo-Based', description: 'Route based on peer country' },
  { value: 'manual', label: 'Manual', description: 'Manually control routing' }
];

const strategyLabels = {
  'round-robin': 'Round Robin',
  'failover': 'Failover',
  'geo-based': 'Geo-Based',
  'manual': 'Manual'
};

async function loadInterfaces() {
  try {
    const data = await apiRequest('/api/v1/interfaces', {
      method: 'GET'
    });
    interfaces.value = data.interfaces || [];
  } catch (err) {
    console.error('Failed to load interfaces:', err);
    error.value = 'Failed to load interfaces';
  }
}

async function handleLink() {
  if (!selectedInterface.value) return;

  linking.value = true;
  error.value = null;

  try {
    await linkRoutingInterfaces(selectedInterface.value.id, {
      routing_interface_ids: [props.provider.id],
      routing_strategy: routingStrategy.value,
      current_provider_id: props.provider.id
    });

    emit('linked');
  } catch (err) {
    console.error('Failed to link provider:', err);
    error.value = err.message || 'Failed to link provider to interface';
  } finally {
    linking.value = false;
  }
}

onMounted(() => {
  loadInterfaces();
});
</script>

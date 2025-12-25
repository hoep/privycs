<template>
  <div class="min-h-screen bg-gray-50 dark:bg-gray-900 py-8 px-4 sm:px-6 lg:px-8">
    <div class="max-w-7xl mx-auto">
      <!-- Header -->
      <div class="mb-8">
        <router-link
          to="/settings/routing-interfaces"
          class="inline-flex items-center text-sm font-medium text-primary-600 dark:text-primary-400 hover:text-primary-500 dark:hover:text-primary-300 mb-4"
        >
          <svg class="mr-2 h-5 w-5" fill="none" viewBox="0 0 24 24" stroke="currentColor">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M10 19l-7-7m0 0l7-7m-7 7h18" />
          </svg>
          Back to Interfaces
        </router-link>
        <h1 class="text-3xl font-bold text-gray-900 dark:text-white">
          Configure Routing Interfaces
        </h1>
        <p class="mt-2 text-sm text-gray-600 dark:text-gray-400">
          Link overlay routing interfaces to route traffic through external VPN providers
        </p>
      </div>

      <!-- Loading State -->
      <div v-if="loading" class="flex items-center justify-center py-12">
        <div class="flex flex-col items-center space-y-4">
          <div class="animate-spin rounded-full h-12 w-12 border-b-2 border-primary-600 dark:border-primary-400"></div>
          <p class="text-sm text-gray-600 dark:text-gray-400">Loading routing interfaces...</p>
        </div>
      </div>

      <!-- Error State -->
      <div v-else-if="error" class="rounded-md bg-error-50 dark:bg-error-900/20 p-4">
        <div class="flex">
          <div class="flex-shrink-0">
            <svg class="h-5 w-5 text-error-400" viewBox="0 0 20 20" fill="currentColor">
              <path fill-rule="evenodd" d="M10 18a8 8 0 100-16 8 8 0 000 16zM8.707 7.293a1 1 0 00-1.414 1.414L8.586 10l-1.293 1.293a1 1 0 101.414 1.414L10 11.414l1.293 1.293a1 1 0 001.414-1.414L11.414 10l1.293-1.293a1 1 0 00-1.414-1.414L10 8.586 8.707 7.293z" clip-rule="evenodd" />
            </svg>
          </div>
          <div class="ml-3">
            <h3 class="text-sm font-medium text-error-800 dark:text-error-200">
              Error loading routing interfaces
            </h3>
            <p class="mt-2 text-sm text-error-700 dark:text-error-300">
              {{ error }}
            </p>
          </div>
        </div>
      </div>

      <!-- Success Message -->
      <TransitionRoot
        :show="successMessage !== null"
        as="template"
        enter="transform ease-out duration-300 transition"
        enter-from="translate-y-2 opacity-0 sm:translate-y-0 sm:translate-x-2"
        enter-to="translate-y-0 opacity-100 sm:translate-x-0"
        leave="transition ease-in duration-100"
        leave-from="opacity-100"
        leave-to="opacity-0"
      >
        <div class="mb-4 rounded-md bg-success-50 dark:bg-success-900/20 p-4">
          <div class="flex">
            <div class="flex-shrink-0">
              <svg class="h-5 w-5 text-success-400" viewBox="0 0 20 20" fill="currentColor">
                <path fill-rule="evenodd" d="M10 18a8 8 0 100-16 8 8 0 000 16zm3.707-9.293a1 1 0 00-1.414-1.414L9 10.586 7.707 9.293a1 1 0 00-1.414 1.414l2 2a1 1 0 001.414 0l4-4z" clip-rule="evenodd" />
              </svg>
            </div>
            <div class="ml-3">
              <p class="text-sm font-medium text-success-800 dark:text-success-200">
                {{ successMessage }}
              </p>
            </div>
          </div>
        </div>
      </TransitionRoot>

      <!-- Main Content -->
      <div v-if="!loading && !error">
        <!-- Available Routing Interfaces -->
        <div class="mb-8">
          <h2 class="text-xl font-semibold text-gray-900 dark:text-white mb-4">
            Available Routing Interfaces
          </h2>

          <!-- Empty State -->
          <div v-if="availableInterfaces.length === 0" class="text-center py-12 bg-white dark:bg-gray-800 rounded-lg border border-gray-300 dark:border-gray-600">
            <svg class="mx-auto h-12 w-12 text-gray-400" fill="none" viewBox="0 0 24 24" stroke="currentColor">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M20 13V6a2 2 0 00-2-2H6a2 2 0 00-2 2v7m16 0v5a2 2 0 01-2 2H6a2 2 0 01-2-2v-5m16 0h-2.586a1 1 0 00-.707.293l-2.414 2.414a1 1 0 01-.707.293h-3.172a1 1 0 01-.707-.293l-2.414-2.414A1 1 0 006.586 13H4" />
            </svg>
            <h3 class="mt-2 text-sm font-medium text-gray-900 dark:text-white">No routing interfaces available</h3>
            <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">
              Import provider configurations first.
            </p>
            <div class="mt-6">
              <router-link
                to="/settings/overlay-providers"
                class="inline-flex items-center px-4 py-2 border border-transparent shadow-sm text-sm font-medium rounded-md text-white bg-primary-600 hover:bg-primary-700 dark:bg-primary-500 dark:hover:bg-primary-600 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500"
              >
                Import Provider
              </router-link>
            </div>
          </div>

          <!-- Interface Grid -->
          <div v-else class="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-3">
            <div
              v-for="iface in availableInterfaces"
              :key="iface.id"
              @click="toggleSelection(iface.id)"
              class="relative rounded-lg border-2 bg-white dark:bg-gray-800 p-4 cursor-pointer transition-all duration-200"
              :class="selectedInterfaces.includes(iface.id)
                ? 'border-primary-500 dark:border-primary-400 bg-primary-50 dark:bg-primary-900/20'
                : 'border-gray-300 dark:border-gray-600 hover:border-primary-300 dark:hover:border-primary-600'"
            >
              <div class="flex items-start">
                <div class="flex items-center h-5">
                  <input
                    type="checkbox"
                    :checked="selectedInterfaces.includes(iface.id)"
                    @click.stop="toggleSelection(iface.id)"
                    class="focus:ring-primary-500 h-4 w-4 text-primary-600 border-gray-300 rounded"
                  />
                </div>
                <div class="ml-3 flex-1">
                  <div class="flex items-center justify-between">
                    <p class="text-sm font-medium text-gray-900 dark:text-white">
                      {{ iface.interface_name }}
                    </p>
                    <span
                      class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium"
                      :class="getHealthClass(iface.health_status)"
                    >
                      {{ iface.health_status }}
                    </span>
                  </div>
                  <div class="mt-2 space-y-1 text-xs">
                    <p class="text-gray-600 dark:text-gray-400">
                      <span class="font-medium">Provider:</span> {{ iface.provider_name }}
                    </p>
                    <p v-if="iface.country_code" class="text-gray-600 dark:text-gray-400">
                      <span class="font-medium">Country:</span> {{ iface.country_code }}
                    </p>
                    <p class="text-gray-600 dark:text-gray-400 font-mono">
                      {{ iface.peer_endpoint }}
                    </p>
                    <p v-if="iface.latency_ms" class="text-gray-600 dark:text-gray-400">
                      <span class="font-medium">Latency:</span> {{ iface.latency_ms }}ms
                    </p>
                  </div>
                </div>
              </div>
            </div>
          </div>
        </div>

        <!-- Link Configuration -->
        <div v-if="selectedInterfaces.length > 0" class="bg-white dark:bg-gray-800 rounded-lg border border-gray-300 dark:border-gray-600 p-6">
          <h3 class="text-lg font-medium text-gray-900 dark:text-white mb-4">
            Link Configuration
          </h3>

          <div class="space-y-4">
            <div>
              <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-2">
                Routing Strategy
              </label>
              <Listbox v-model="routingStrategy">
                <div class="relative">
                  <ListboxButton class="relative w-full cursor-default rounded-md border border-gray-300 dark:border-gray-600 bg-white dark:bg-gray-700 py-2 pl-3 pr-10 text-left shadow-sm focus:border-primary-500 focus:outline-none focus:ring-1 focus:ring-primary-500 sm:text-sm">
                    <span class="block truncate text-gray-900 dark:text-white">{{ strategyLabels[routingStrategy] }}</span>
                    <span class="pointer-events-none absolute inset-y-0 right-0 flex items-center pr-2">
                      <svg class="h-5 w-5 text-gray-400" viewBox="0 0 20 20" fill="currentColor">
                        <path fill-rule="evenodd" d="M10 3a1 1 0 01.707.293l3 3a1 1 0 01-1.414 1.414L10 5.414 7.707 7.707a1 1 0 01-1.414-1.414l3-3A1 1 0 0110 3zm-3.707 9.293a1 1 0 011.414 0L10 14.586l2.293-2.293a1 1 0 011.414 1.414l-3 3a1 1 0 01-1.414 0l-3-3a1 1 0 010-1.414z" clip-rule="evenodd" />
                      </svg>
                    </span>
                  </ListboxButton>
                  <TransitionRoot
                    leave="transition ease-in duration-100"
                    leave-from="opacity-100"
                    leave-to="opacity-0"
                  >
                    <ListboxOptions class="absolute z-10 mt-1 max-h-60 w-full overflow-auto rounded-md bg-white dark:bg-gray-700 py-1 text-base shadow-lg ring-1 ring-black ring-opacity-5 focus:outline-none sm:text-sm">
                      <ListboxOption
                        v-for="strategy in strategies"
                        :key="strategy.value"
                        :value="strategy.value"
                        v-slot="{ active, selected }"
                        as="template"
                      >
                        <li :class="[active ? 'bg-primary-600 text-white' : 'text-gray-900 dark:text-gray-100', 'relative cursor-default select-none py-2 pl-3 pr-9']">
                          <div>
                            <span :class="[selected ? 'font-semibold' : 'font-normal', 'block truncate']">
                              {{ strategy.label }}
                            </span>
                            <span :class="[active ? 'text-primary-200' : 'text-gray-500 dark:text-gray-400', 'block text-xs']">
                              {{ strategy.description }}
                            </span>
                          </div>
                          <span v-if="selected" :class="[active ? 'text-white' : 'text-primary-600', 'absolute inset-y-0 right-0 flex items-center pr-4']">
                            <svg class="h-5 w-5" viewBox="0 0 20 20" fill="currentColor">
                              <path fill-rule="evenodd" d="M16.707 5.293a1 1 0 010 1.414l-8 8a1 1 0 01-1.414 0l-4-4a1 1 0 011.414-1.414L8 12.586l7.293-7.293a1 1 0 011.414 0z" clip-rule="evenodd" />
                            </svg>
                          </span>
                        </li>
                      </ListboxOption>
                    </ListboxOptions>
                  </TransitionRoot>
                </div>
              </Listbox>
            </div>

            <div class="flex items-center justify-between pt-4 border-t border-gray-200 dark:border-gray-600">
              <p class="text-sm text-gray-600 dark:text-gray-400">
                {{ selectedInterfaces.length }} interface{{ selectedInterfaces.length !== 1 ? 's' : '' }} selected
              </p>
              <button
                @click="linkInterfaces"
                :disabled="linking"
                class="inline-flex items-center px-4 py-2 border border-transparent shadow-sm text-sm font-medium rounded-md text-white bg-primary-600 hover:bg-primary-700 dark:bg-primary-500 dark:hover:bg-primary-600 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500 disabled:opacity-50 disabled:cursor-not-allowed"
              >
                <svg v-if="linking" class="animate-spin -ml-1 mr-2 h-4 w-4 text-white" fill="none" viewBox="0 0 24 24">
                  <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
                  <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
                </svg>
                {{ linking ? 'Linking...' : 'Link Interfaces' }}
              </button>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script>
import { ref, onMounted } from 'vue';
import { Listbox, ListboxButton, ListboxOptions, ListboxOption } from '@headlessui/vue';
import { TransitionRoot } from '@headlessui/vue';
import { listRoutingInterfaces, linkRoutingInterfaces } from '@/services/overlayRoutingApi';

export default {
  name: 'RoutingInterfaceManager',
  components: {
    Listbox,
    ListboxButton,
    ListboxOptions,
    ListboxOption,
    TransitionRoot,
  },
  props: {
    interfaceId: {
      type: Number,
      required: true,
    },
  },
  setup(props, { emit }) {
    const loading = ref(true);
    const error = ref(null);
    const availableInterfaces = ref([]);
    const selectedInterfaces = ref([]);
    const routingStrategy = ref('round-robin');
    const linking = ref(false);
    const successMessage = ref(null);

    const strategies = [
      { value: 'round-robin', label: 'Round Robin', description: 'Distribute traffic evenly across all interfaces' },
      { value: 'failover', label: 'Failover', description: 'Use first interface, failover to others if unavailable' },
      { value: 'geo-based', label: 'Geo-Based', description: 'Route traffic based on peer country' },
      { value: 'manual', label: 'Manual', description: 'Manually select which interface to use' },
    ];

    const strategyLabels = {
      'round-robin': 'Round Robin',
      'failover': 'Failover',
      'geo-based': 'Geo-Based',
      'manual': 'Manual',
    };

    async function loadRoutingInterfaces() {
      try {
        loading.value = true;
        error.value = null;
        const response = await listRoutingInterfaces();
        availableInterfaces.value = response.routing_interfaces || [];
      } catch (err) {
        console.error('Failed to load routing interfaces:', err);
        error.value = err.message;
      } finally {
        loading.value = false;
      }
    }

    function toggleSelection(interfaceId) {
      const index = selectedInterfaces.value.indexOf(interfaceId);
      if (index > -1) {
        selectedInterfaces.value.splice(index, 1);
      } else {
        selectedInterfaces.value.push(interfaceId);
      }
    }

    function getHealthClass(status) {
      const statusMap = {
        healthy: 'bg-success-100 text-success-800 dark:bg-success-900/30 dark:text-success-400',
        degraded: 'bg-warning-100 text-warning-800 dark:bg-warning-900/30 dark:text-warning-400',
        unhealthy: 'bg-error-100 text-error-800 dark:bg-error-900/30 dark:text-error-400',
        unknown: 'bg-gray-100 text-gray-800 dark:bg-gray-700 dark:text-gray-400',
      };
      return statusMap[status] || statusMap.unknown;
    }

    async function linkInterfaces() {
      try {
        linking.value = true;
        error.value = null;
        successMessage.value = null;

        const data = {
          routing_interface_ids: selectedInterfaces.value,
          routing_strategy: routingStrategy.value,
        };

        await linkRoutingInterfaces(props.interfaceId, data);

        successMessage.value = `Successfully linked ${selectedInterfaces.value.length} routing interface(s)`;
        selectedInterfaces.value = [];

        emit('linked', data);

        setTimeout(() => {
          successMessage.value = null;
        }, 5000);
      } catch (err) {
        console.error('Failed to link routing interfaces:', err);
        error.value = err.message;
      } finally {
        linking.value = false;
      }
    }

    onMounted(() => {
      loadRoutingInterfaces();
    });

    return {
      loading,
      error,
      availableInterfaces,
      selectedInterfaces,
      routingStrategy,
      linking,
      successMessage,
      strategies,
      strategyLabels,
      toggleSelection,
      getHealthClass,
      linkInterfaces,
    };
  },
};
</script>

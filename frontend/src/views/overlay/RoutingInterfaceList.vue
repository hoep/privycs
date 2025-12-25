<template>
  <div class="min-h-screen bg-gray-50 dark:bg-gray-900 py-8 px-4 sm:px-6 lg:px-8">
    <div class="max-w-7xl mx-auto">
      <!-- Header -->
      <div class="mb-8">
        <h1 class="text-3xl font-bold text-gray-900 dark:text-white">
          Routing Interface Management
        </h1>
        <p class="mt-2 text-sm text-gray-600 dark:text-gray-400">
          Configure overlay routing for your WireGuard interfaces. Link routing interfaces from the global provider pool to route traffic through external VPN providers.
        </p>
      </div>

      <!-- Loading State -->
      <div v-if="loading" class="flex items-center justify-center py-12">
        <div class="flex flex-col items-center space-y-4">
          <div class="animate-spin rounded-full h-12 w-12 border-b-2 border-primary-600 dark:border-primary-400"></div>
          <p class="text-sm text-gray-600 dark:text-gray-400">Loading interfaces...</p>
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
              Error loading interfaces
            </h3>
            <p class="mt-2 text-sm text-error-700 dark:text-error-300">
              {{ error }}
            </p>
          </div>
        </div>
      </div>

      <!-- Empty State -->
      <div v-else-if="interfaces.length === 0" class="text-center py-12">
        <svg class="mx-auto h-12 w-12 text-gray-400" fill="none" viewBox="0 0 24 24" stroke="currentColor">
          <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 12h6m-6 4h6m2 5H7a2 2 0 01-2-2V5a2 2 0 012-2h5.586a1 1 0 01.707.293l5.414 5.414a1 1 0 01.293.707V19a2 2 0 01-2 2z" />
        </svg>
        <h3 class="mt-2 text-sm font-medium text-gray-900 dark:text-white">No interfaces found</h3>
        <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">
          Create a WireGuard interface to get started.
        </p>
        <div class="mt-6">
          <router-link
            to="/servers/add"
            class="inline-flex items-center px-4 py-2 border border-transparent shadow-sm text-sm font-medium rounded-md text-white bg-primary-600 hover:bg-primary-700 dark:bg-primary-500 dark:hover:bg-primary-600 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500"
          >
            <svg class="-ml-1 mr-2 h-5 w-5" fill="none" viewBox="0 0 24 24" stroke="currentColor">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 4v16m8-8H4" />
            </svg>
            Create Interface
          </router-link>
        </div>
      </div>

      <!-- Interface Cards -->
      <div v-else>
        <div class="mb-6">
          <h2 class="text-lg font-medium text-gray-900 dark:text-white">
            Select Interface to Configure
          </h2>
        </div>

        <div class="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-3">
          <router-link
            v-for="iface in interfaces"
            :key="iface.id"
            :to="{ name: 'settings-routing-interfaces', params: { interfaceId: iface.id } }"
            class="relative rounded-lg border border-gray-300 dark:border-gray-600 bg-white dark:bg-gray-800 px-6 py-5 shadow-sm hover:border-primary-500 dark:hover:border-primary-400 hover:shadow-md transition-all duration-200"
          >
            <div class="flex items-center space-x-3">
              <div class="flex-shrink-0">
                <div class="flex items-center justify-center h-10 w-10 rounded-md bg-primary-100 dark:bg-primary-900/30 text-primary-600 dark:text-primary-400">
                  <svg class="h-6 w-6" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                    <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M13 10V3L4 14h7v7l9-11h-7z" />
                  </svg>
                </div>
              </div>
              <div class="flex-1 min-w-0">
                <p class="text-sm font-medium text-gray-900 dark:text-white truncate">
                  {{ iface.name }}
                </p>
                <p class="text-sm text-gray-500 dark:text-gray-400 truncate">
                  {{ iface.address }}
                </p>
              </div>
              <div class="flex-shrink-0">
                <svg class="h-5 w-5 text-gray-400" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                  <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 5l7 7-7 7" />
                </svg>
              </div>
            </div>

            <div class="mt-4 grid grid-cols-2 gap-4 text-xs">
              <div>
                <dt class="text-gray-500 dark:text-gray-400">Port</dt>
                <dd class="mt-1 font-mono text-gray-900 dark:text-white">{{ iface.listen_port }}</dd>
              </div>
              <div v-if="iface.peers_count !== undefined">
                <dt class="text-gray-500 dark:text-gray-400">Peers</dt>
                <dd class="mt-1 text-gray-900 dark:text-white">{{ iface.peers_count }}</dd>
              </div>
            </div>
          </router-link>
        </div>

        <!-- Info Panel -->
        <div class="mt-8 rounded-lg bg-info-50 dark:bg-info-900/20 p-6">
          <h3 class="text-base font-medium text-info-900 dark:text-info-200 mb-4">
            About Routing Interfaces
          </h3>
          <ul class="space-y-3 text-sm text-info-800 dark:text-info-300">
            <li class="flex items-start">
              <svg class="h-5 w-5 text-info-500 mr-2 flex-shrink-0 mt-0.5" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 12l2 2 4-4m6 2a9 9 0 11-18 0 9 9 0 0118 0z" />
              </svg>
              <span><strong class="font-semibold">Global Provider Pool:</strong> Import VPN provider configurations once and reuse them across multiple interfaces</span>
            </li>
            <li class="flex items-start">
              <svg class="h-5 w-5 text-info-500 mr-2 flex-shrink-0 mt-0.5" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 12l2 2 4-4m6 2a9 9 0 11-18 0 9 9 0 0118 0z" />
              </svg>
              <span><strong class="font-semibold">Routing Strategies:</strong> Choose how traffic is routed - round-robin, failover, geo-based, or manual</span>
            </li>
            <li class="flex items-start">
              <svg class="h-5 w-5 text-info-500 mr-2 flex-shrink-0 mt-0.5" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 12l2 2 4-4m6 2a9 9 0 11-18 0 9 9 0 0118 0z" />
              </svg>
              <span><strong class="font-semibold">Geo-Based Routing:</strong> Route peer traffic based on their country location</span>
            </li>
            <li class="flex items-start">
              <svg class="h-5 w-5 text-info-500 mr-2 flex-shrink-0 mt-0.5" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 12l2 2 4-4m6 2a9 9 0 11-18 0 9 9 0 0118 0z" />
              </svg>
              <span><strong class="font-semibold">Health Monitoring:</strong> Automatic health checks ensure traffic routes through healthy providers</span>
            </li>
          </ul>
        </div>
      </div>
    </div>
  </div>
</template>

<script>
import { ref, onMounted } from 'vue';
import { apiRequest } from '@/config/api';

export default {
  name: 'RoutingInterfaceList',
  setup() {
    const loading = ref(true);
    const error = ref(null);
    const interfaces = ref([]);

    async function loadInterfaces() {
      try {
        loading.value = true;
        error.value = null;

        const data = await apiRequest('/api/v1/interfaces', {
          method: 'GET'
        });

        interfaces.value = data.interfaces || [];
      } catch (err) {
        console.error('Failed to load interfaces:', err);
        error.value = err.message;
      } finally {
        loading.value = false;
      }
    }

    onMounted(() => {
      loadInterfaces();
    });

    return {
      loading,
      error,
      interfaces,
    };
  },
};
</script>

<template>
  <div class="min-h-screen bg-gray-50 dark:bg-gray-900">
    <!-- Header -->
    <div class="bg-white dark:bg-gray-900 border-b border-gray-200 dark:border-gray-700">
      <div class="max-w-7xl mx-auto px-6 py-6">
        <div class="flex items-center justify-between">
          <div class="flex items-center space-x-4">
            <div class="flex items-center space-x-3">
              <div class="w-10 h-10 bg-purple-600 rounded-lg flex items-center justify-center">
                <GlobeAltIcon class="w-6 h-6 text-white" />
              </div>
              <div>
                <h1 class="text-2xl font-semibold text-gray-900 dark:text-white">
                  Overlay Providers
                </h1>
                <p class="text-sm text-gray-600 dark:text-gray-400">
                  Manage VPN providers and interface routing
                </p>
              </div>
            </div>
          </div>
          <div class="flex items-center space-x-3">
            <button
              v-if="activeTab === 'providers'"
              @click="showImportModal = true"
              class="inline-flex items-center gap-x-1.5 rounded-md bg-indigo-600 px-3 py-2 text-sm font-semibold text-white shadow-sm hover:bg-indigo-500 dark:bg-indigo-500 dark:hover:bg-indigo-600"
            >
              <ArrowUpTrayIcon class="-ml-0.5 h-5 w-5" />
              Import Provider
            </button>
          </div>
        </div>

        <!-- Tab Navigation -->
        <div class="mt-6">
          <TabGroup @change="handleTabChange">
            <TabList class="flex space-x-1 rounded-xl bg-gray-100 dark:bg-gray-800 p-1">
              <Tab v-slot="{ selected }" class="w-full">
                <button
                  :class="[
                    'w-full rounded-lg py-2.5 text-sm font-medium leading-5',
                    'ring-white ring-opacity-60 ring-offset-2 ring-offset-indigo-400 focus:outline-none focus:ring-2',
                    selected
                      ? 'bg-white dark:bg-gray-900 text-indigo-700 dark:text-indigo-400 shadow'
                      : 'text-gray-600 dark:text-gray-400 hover:bg-white/[0.12] hover:text-gray-800 dark:hover:text-white'
                  ]"
                >
                  Provider Pool
                </button>
              </Tab>
              <Tab v-slot="{ selected }" class="w-full">
                <button
                  :class="[
                    'w-full rounded-lg py-2.5 text-sm font-medium leading-5',
                    'ring-white ring-opacity-60 ring-offset-2 ring-offset-indigo-400 focus:outline-none focus:ring-2',
                    selected
                      ? 'bg-white dark:bg-gray-900 text-indigo-700 dark:text-indigo-400 shadow'
                      : 'text-gray-600 dark:text-gray-400 hover:bg-white/[0.12] hover:text-gray-800 dark:hover:text-white'
                  ]"
                >
                  Interface Linking
                </button>
              </Tab>
              <Tab v-slot="{ selected }" class="w-full">
                <button
                  :class="[
                    'w-full rounded-lg py-2.5 text-sm font-medium leading-5',
                    'ring-white ring-opacity-60 ring-offset-2 ring-offset-indigo-400 focus:outline-none focus:ring-2',
                    selected
                      ? 'bg-white dark:bg-gray-900 text-indigo-700 dark:text-indigo-400 shadow'
                      : 'text-gray-600 dark:text-gray-400 hover:bg-white/[0.12] hover:text-gray-800 dark:hover:text-white'
                  ]"
                >
                  History
                </button>
              </Tab>
            </TabList>

            <TabPanels class="mt-6">
              <!-- Tab 1: Provider Pool -->
              <TabPanel>
                <ProviderPoolTab @import="showImportModal = true" />
              </TabPanel>

              <!-- Tab 2: Interface Linking -->
              <TabPanel>
                <InterfaceLinkingTab />
              </TabPanel>

              <!-- Tab 3: History -->
              <TabPanel>
                <HistoryTab />
              </TabPanel>
            </TabPanels>
          </TabGroup>
        </div>
      </div>
    </div>

    <!-- Import Provider Modal -->
    <ImportProviderModal v-if="showImportModal" @close="showImportModal = false" @imported="handleProviderImported" />
  </div>
</template>

<script setup>
import { ref } from 'vue';
import { TabGroup, TabList, Tab, TabPanels, TabPanel } from '@headlessui/vue';
import { GlobeAltIcon, ArrowUpTrayIcon } from '@heroicons/vue/24/outline';

import ProviderPoolTab from '@/components/overlay/ProviderPoolTab.vue';
import InterfaceLinkingTab from '@/components/overlay/InterfaceLinkingTab.vue';
import HistoryTab from '@/components/overlay/HistoryTab.vue';
import ImportProviderModal from '@/components/overlay/ImportProviderModal.vue';

const showImportModal = ref(false);
const activeTab = ref('providers');

function handleTabChange(index) {
  const tabs = ['providers', 'linking', 'history'];
  activeTab.value = tabs[index];
}

function handleProviderImported() {
  showImportModal.value = false;
  // Reload provider pool tab
}
</script>

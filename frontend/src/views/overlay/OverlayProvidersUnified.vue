<template>
  <div class="min-h-screen bg-gray-50 dark:bg-gray-900">
    <!-- Header -->
    <div class="bg-white dark:bg-gray-900 border-b border-gray-200 dark:border-gray-700">
      <div class="max-w-7xl mx-auto px-6 py-6">
        <div class="flex items-center justify-between">
          <div class="flex items-center space-x-4">
            <div class="flex items-center space-x-3">
              <div class="w-10 h-10 bg-secondary-600 rounded-lg flex items-center justify-center">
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
          <div v-if="activeTab === 'providers'" class="flex items-center space-x-3">
            <!-- Import Dropdown -->
            <Menu as="div" class="relative inline-block text-left">
              <MenuButton class="inline-flex items-center gap-x-1.5 rounded-md bg-primary-600 px-3 py-2 text-sm font-semibold text-white shadow-sm hover:bg-primary-500 dark:bg-primary-500 dark:hover:bg-primary-600">
                <ArrowUpTrayIcon class="-ml-0.5 h-5 w-5" />
                Import Provider
                <ChevronDownIcon class="-mr-1 h-5 w-5" />
              </MenuButton>
              <transition
                enter-active-class="transition ease-out duration-100"
                enter-from-class="transform opacity-0 scale-95"
                enter-to-class="transform opacity-100 scale-100"
                leave-active-class="transition ease-in duration-75"
                leave-from-class="transform opacity-100 scale-100"
                leave-to-class="transform opacity-0 scale-95"
              >
                <MenuItems class="absolute right-0 z-10 mt-2 w-56 origin-top-right rounded-md bg-white dark:bg-gray-800 shadow-lg ring-1 ring-black ring-opacity-5 focus:outline-none">
                  <div class="py-1">
                    <MenuItem v-slot="{ active }">
                      <button
                        @click="showWireGuardImport = true"
                        :class="[
                          active ? 'bg-gray-100 dark:bg-gray-700 text-gray-900 dark:text-white' : 'text-gray-700 dark:text-gray-300',
                          'group flex items-center px-4 py-2 text-sm w-full'
                        ]"
                      >
                        <div class="w-8 h-8 bg-info-100 dark:bg-info-900/30 rounded-md flex items-center justify-center mr-3">
                          <span class="text-info-600 dark:text-info-400 font-bold text-xs">WG</span>
                        </div>
                        <div class="text-left">
                          <div class="font-medium">WireGuard</div>
                          <div class="text-xs text-gray-500 dark:text-gray-400">Import .conf file</div>
                        </div>
                      </button>
                    </MenuItem>
                    <MenuItem v-slot="{ active }">
                      <button
                        @click="showOpenVPNImport = true"
                        :class="[
                          active ? 'bg-gray-100 dark:bg-gray-700 text-gray-900 dark:text-white' : 'text-gray-700 dark:text-gray-300',
                          'group flex items-center px-4 py-2 text-sm w-full'
                        ]"
                      >
                        <div class="w-8 h-8 bg-warning-100 dark:bg-warning-900/30 rounded-md flex items-center justify-center mr-3">
                          <ShieldCheckIcon class="w-5 h-5 text-warning-600 dark:text-warning-400" />
                        </div>
                        <div class="text-left">
                          <div class="font-medium">OpenVPN</div>
                          <div class="text-xs text-gray-500 dark:text-gray-400">Import .ovpn file</div>
                        </div>
                      </button>
                    </MenuItem>
                  </div>
                </MenuItems>
              </transition>
            </Menu>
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
                    'ring-white ring-opacity-60 ring-offset-2 ring-offset-primary-400 focus:outline-none focus:ring-2',
                    selected
                      ? 'bg-white dark:bg-gray-900 text-primary-700 dark:text-primary-400 shadow'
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
                    'ring-white ring-opacity-60 ring-offset-2 ring-offset-primary-400 focus:outline-none focus:ring-2',
                    selected
                      ? 'bg-white dark:bg-gray-900 text-primary-700 dark:text-primary-400 shadow'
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
                    'ring-white ring-opacity-60 ring-offset-2 ring-offset-primary-400 focus:outline-none focus:ring-2',
                    selected
                      ? 'bg-white dark:bg-gray-900 text-primary-700 dark:text-primary-400 shadow'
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

    <!-- WireGuard Import Modal -->
    <ImportProviderModal
      :show="showWireGuardImport"
      @close="showWireGuardImport = false"
      @imported="handleProviderImported"
    />

    <!-- OpenVPN Import Modal -->
    <ImportOpenVPNProviderModal
      :show="showOpenVPNImport"
      @close="showOpenVPNImport = false"
      @imported="handleProviderImported"
    />
  </div>
</template>

<script setup>
import { ref } from 'vue';
import { TabGroup, TabList, Tab, TabPanels, TabPanel, Menu, MenuButton, MenuItems, MenuItem } from '@headlessui/vue';
import { GlobeAltIcon, ArrowUpTrayIcon, ChevronDownIcon, ShieldCheckIcon } from '@heroicons/vue/24/outline';

import ProviderPoolTab from '@/components/overlay/ProviderPoolTab.vue';
import InterfaceLinkingTab from '@/components/overlay/InterfaceLinkingTab.vue';
import HistoryTab from '@/components/overlay/HistoryTab.vue';
import ImportProviderModal from '@/components/overlay/ImportProviderModal.vue';
import ImportOpenVPNProviderModal from '@/components/overlay/ImportOpenVPNProviderModal.vue';

const showWireGuardImport = ref(false);
const showOpenVPNImport = ref(false);
const activeTab = ref('providers');

function handleTabChange(index) {
  const tabs = ['providers', 'linking', 'history'];
  activeTab.value = tabs[index];
}

function handleProviderImported(result) {
  showWireGuardImport.value = false;
  showOpenVPNImport.value = false;
  // TODO: Reload provider pool tab or show success notification
  console.log('Provider imported:', result);
}
</script>

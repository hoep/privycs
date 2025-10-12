<template>
  <div class="min-h-screen bg-gray-50 dark:bg-gray-900">
    <!-- Header -->
    <div class="bg-white dark:bg-gray-900 border-b border-gray-200 dark:border-gray-700">
      <div class="max-w-7xl mx-auto px-6 py-6">
        <div class="flex items-center justify-between">
          <div class="flex items-center space-x-4">
            <div class="flex items-center space-x-3">
              <div class="w-10 h-10 bg-gradient-to-br from-blue-600 to-indigo-600 rounded-lg flex items-center justify-center">
                <Cog6ToothIcon class="w-6 h-6 text-white" />
              </div>
              <div>
                <h1 class="text-2xl font-semibold text-gray-900 dark:text-white">
                  Settings
                </h1>
                <p class="text-sm text-gray-600 dark:text-gray-400">
                  Configure system settings, SSL, OAuth and notifications
                </p>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- Content with Side Navigation -->
    <div class="max-w-7xl mx-auto px-6 py-8">
      <router-view />
    </div>
  </div>
</template>

<script setup lang="ts">
import { Cog6ToothIcon } from '@heroicons/vue/24/outline'
</script>

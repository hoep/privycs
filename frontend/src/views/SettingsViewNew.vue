<template>
  <div class="min-h-screen bg-surface-secondary">
    <!-- Header -->
    <div class="border-b border-border bg-surface">
      <div class="max-w-7xl mx-auto px-6 py-6">
        <div class="flex items-center justify-between">
          <div class="flex items-center space-x-4">
            <div class="flex items-center space-x-3">
              <div class="w-10 h-10 bg-primary-600 rounded-lg flex items-center justify-center">
                <Cog6ToothIcon class="w-6 h-6 text-white" />
              </div>
              <div>
                <h1 class="text-2xl font-semibold text-text">
                  Settings
                </h1>
                <p class="text-sm text-text-secondary">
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

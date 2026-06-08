<template>
  <div class="min-h-screen">
    <!-- Header -->
    <div class="border-b border-border bg-surface">
      <div class="max-w-7xl mx-auto px-6 py-6">
        <div class="phead">
          <div>
            <span class="k">[ SETTINGS ]</span>
            <h1>Settings</h1>
            <p class="sub">Configure system settings, SSL, OAuth and notifications</p>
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

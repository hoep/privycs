<template>
  <div class="min-h-screen">
    <!-- Modern Clean Header -->
    <div>
      <div>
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
    <div class="pb-8">
      <router-view />
    </div>
  </div>
</template>

<script setup lang="ts">
import { Cog6ToothIcon } from '@heroicons/vue/24/outline'
</script>

<template>
  <div class="min-h-screen flex">
    <!-- Left side - Login form -->
    <div class="flex-1 flex flex-col justify-center px-4 sm:px-6 lg:flex-none lg:px-20 xl:px-24">
      <div class="mx-auto w-full max-w-sm lg:w-96">
        <!-- Logo and Title -->
        <div class="text-center mb-8">
          <img
            src="/privycs.png"
            alt="Privycs"
            class="h-20 w-20 mx-auto mb-4"
          />
          <h1 class="text-3xl font-bold text-text">
            Privycs
          </h1>
          <p class="mt-2 text-sm text-primary-500 font-medium">
            Secure.Private.Simple.
          </p>
        </div>
        
        <!-- Content slot for auth forms -->
        <slot />
        
        <!-- Footer -->
        <div class="mt-8 text-center">
          <p class="text-xs text-text-tertiary">
            © {{ currentYear }} Privycs. All rights reserved.
          </p>
        </div>
      </div>
    </div>
    
    <!-- Right side - Background image -->
    <div class="hidden lg:block relative w-0 flex-1">
      <img
        src="/login.png"
        alt="Secure VPN Management"
        class="absolute inset-0 h-full w-full object-cover"
      />
      <div class="absolute inset-0 bg-gradient-to-t from-black/50 to-transparent"></div>
      
      <!-- Overlay content -->
      <div class="absolute bottom-0 left-0 right-0 p-12 text-white">
        <h2 class="text-4xl font-bold mb-4">
          Enterprise VPN Management
        </h2>
        <p class="text-lg opacity-90">
          Manage your network infrastructure with confidence.
          Built for security, designed for simplicity.
        </p>
        
        <div class="mt-8 grid grid-cols-3 gap-4">
          <div class="text-center">
            <div class="text-3xl font-bold">99.9%</div>
            <div class="text-sm opacity-75">Uptime SLA</div>
          </div>
          <div class="text-center">
            <div class="text-3xl font-bold">256-bit</div>
            <div class="text-sm opacity-75">AES Encryption</div>
          </div>
          <div class="text-center">
            <div class="text-3xl font-bold">24/7</div>
            <div class="text-sm opacity-75">Monitoring</div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'

// Get current year for copyright
const currentYear = computed(() => new Date().getFullYear())
</script>
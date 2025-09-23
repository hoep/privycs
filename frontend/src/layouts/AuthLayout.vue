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
      
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'

// Get current year for copyright
const currentYear = computed(() => new Date().getFullYear())
</script>
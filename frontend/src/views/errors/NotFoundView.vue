<template>
  <div class="min-h-screen flex items-center justify-center bg-background">
    <div class="max-w-md w-full text-center">
      <div class="mb-8">
        <img
          src="/privycs.png"
          alt="Privycs"
          class="h-16 w-16 mx-auto mb-6"
        />
        <h1 class="text-9xl font-bold text-primary-500 mb-4">404</h1>
        <h2 class="text-2xl font-semibold text-text mb-2">Page not found</h2>
        <p class="text-text-secondary">
          The page you're looking for doesn't exist or has been moved.
        </p>
      </div>
      
      <div class="space-y-4">
        <router-link
          to="/dashboard"
          class="btn btn-primary"
        >
          Back to Dashboard
        </router-link>
        
        <button
          @click="goBack"
          class="btn bg-surface hover:bg-surface-secondary text-text border border-border ml-4"
        >
          Go Back
        </button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { useRouter } from 'vue-router'

const router = useRouter()

const goBack = () => {
  window.history.length > 1 ? router.go(-1) : router.push('/dashboard')
}
</script>
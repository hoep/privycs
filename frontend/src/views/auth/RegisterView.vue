<template>
  <div class="w-full max-w-md">
    <div class="text-center mb-8">
      <h2 class="text-2xl font-bold text-text">Create your account</h2>
      <p class="mt-2 text-sm text-text-secondary">
        Join Privycs and secure your network infrastructure
      </p>
    </div>

    <form @submit.prevent="handleSubmit" class="space-y-6">
      <div class="grid grid-cols-2 gap-4">
        <div>
          <label for="firstName" class="block text-sm font-medium text-text-secondary">
            First name
          </label>
          <div class="mt-1">
            <input
              id="firstName"
              v-model="form.firstName"
              type="text"
              autocomplete="given-name"
              required
              class="input"
              placeholder="First name"
            />
          </div>
        </div>

        <div>
          <label for="lastName" class="block text-sm font-medium text-text-secondary">
            Last name
          </label>
          <div class="mt-1">
            <input
              id="lastName"
              v-model="form.lastName"
              type="text"
              autocomplete="family-name"
              required
              class="input"
              placeholder="Last name"
            />
          </div>
        </div>
      </div>

      <div>
        <label for="email" class="block text-sm font-medium text-text-secondary">
          Email address
        </label>
        <div class="mt-1">
          <input
            id="email"
            v-model="form.email"
            type="email"
            autocomplete="email"
            required
            class="input"
            placeholder="Enter your email"
          />
        </div>
      </div>

      <div>
        <label for="password" class="block text-sm font-medium text-text-secondary">
          Password
        </label>
        <div class="mt-1">
          <input
            id="password"
            v-model="form.password"
            type="password"
            autocomplete="new-password"
            required
            class="input"
            placeholder="Create a strong password"
          />
        </div>
      </div>

      <div>
        <label class="flex items-center">
          <input
            v-model="form.terms"
            type="checkbox"
            required
            class="h-4 w-4 text-primary-600 focus:ring-primary-500 border-border rounded"
          />
          <span class="ml-2 block text-sm text-text-secondary">
            I agree to the 
            <a href="#" class="text-primary-600 hover:text-primary-500">Terms of Service</a>
            and 
            <a href="#" class="text-primary-600 hover:text-primary-500">Privacy Policy</a>
          </span>
        </label>
      </div>

      <div>
        <button
          type="submit"
          class="btn btn-primary w-full"
        >
          Create Account
        </button>
      </div>

      <div class="text-center">
        <p class="text-sm text-text-secondary">
          Already have an account?
          <router-link
            to="/login"
            class="font-medium text-primary-600 hover:text-primary-500"
          >
            Sign in
          </router-link>
        </p>
      </div>
    </form>
  </div>
</template>

<script setup lang="ts">
import { reactive } from 'vue'
import type { RegisterData } from '@/types/auth'

const form = reactive<RegisterData>({
  email: '',
  password: '',
  firstName: '',
  lastName: '',
  terms: false
})

const handleSubmit = async () => {
  console.log('Register form submitted:', form)
  // TODO: Implement registration logic
}
</script>
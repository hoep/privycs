import { defineStore } from 'pinia'
import { ref, computed } from 'vue'

export const useAuthStore = defineStore('auth', () => {
    const user = ref({
        firstName: 'Alice',
        lastName: 'Admin',
        email: 'admin@privycs.com',
        avatar: null
    })

    const isAuthenticated = computed(() => true)

    return {
        user,
        isAuthenticated
    }
})

import { ref, computed, watch } from 'vue'

// Theme state
const isDark = ref(false)

// Initialize theme from localStorage or system preference
const initializeTheme = () => {
  const savedTheme = localStorage.getItem('privycs-theme')
  
  if (savedTheme) {
    isDark.value = savedTheme === 'dark'
  } else {
    // Check system preference
    isDark.value = window.matchMedia('(prefers-color-scheme: dark)').matches
  }
  
  // Apply theme to document
  applyTheme()
}

// Apply theme classes to document
const applyTheme = () => {
  const root = document.documentElement
  
  if (isDark.value) {
    root.classList.add('dark')
    root.classList.remove('light')
  } else {
    root.classList.add('light')
    root.classList.remove('dark')
  }
}

// Watch for theme changes and persist to localStorage
watch(isDark, (newValue) => {
  localStorage.setItem('privycs-theme', newValue ? 'dark' : 'light')
  applyTheme()
})

// Listen for system theme changes
window.matchMedia('(prefers-color-scheme: dark)').addEventListener('change', (e) => {
  if (!localStorage.getItem('privycs-theme')) {
    isDark.value = e.matches
  }
})

export function useTheme() {
  const toggleTheme = () => {
    isDark.value = !isDark.value
  }
  
  const setTheme = (theme) => {
    isDark.value = theme === 'dark'
  }
  
  const currentTheme = computed(() => isDark.value ? 'dark' : 'light')
  
  return {
    isDark: computed(() => isDark.value),
    currentTheme,
    toggleTheme,
    setTheme,
    initializeTheme
  }
}
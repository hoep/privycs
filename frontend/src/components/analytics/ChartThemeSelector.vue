<template>
  <div class="chart-theme-selector">
    <!-- Compact Mode (Button with Dropdown) -->
    <div v-if="compact" class="relative">
      <button
        @click="showDropdown = !showDropdown"
        class="flex items-center gap-2 px-3 py-1.5 rounded-lg border border-border bg-white dark:bg-gray-800 hover:bg-surface-secondary transition-colors"
      >
        <span class="flex gap-0.5">
          <span
            v-for="color in activeTheme?.colors?.slice(0, 4)"
            :key="color"
            class="w-2 h-2 rounded-full"
            :style="{ backgroundColor: color }"
          />
        </span>
        <span class="text-sm text-gray-600 dark:text-gray-300">{{ activeTheme?.name }}</span>
        <svg class="w-4 h-4 text-gray-400" fill="none" stroke="currentColor" viewBox="0 0 24 24">
          <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M19 9l-7 7-7-7" />
        </svg>
      </button>

      <!-- Dropdown -->
      <transition
        enter-active-class="transition ease-out duration-100"
        enter-from-class="transform opacity-0 scale-95"
        enter-to-class="transform opacity-100 scale-100"
        leave-active-class="transition ease-in duration-75"
        leave-from-class="transform opacity-100 scale-100"
        leave-to-class="transform opacity-0 scale-95"
      >
        <div
          v-if="showDropdown"
          class="absolute right-0 mt-2 w-56 rounded-lg shadow-lg bg-white dark:bg-gray-800 ring-1 ring-black/5 dark:ring-white/10 z-50"
        >
          <div class="py-1">
            <button
              v-for="theme in allThemes"
              :key="theme.id"
              @click="selectTheme(theme.id)"
              class="w-full flex items-center gap-3 px-4 py-2 text-sm hover:bg-surface-secondary transition-colors"
              :class="{ 'bg-surface-secondary/50': theme.id === activeThemeId }"
            >
              <span class="flex gap-0.5">
                <span
                  v-for="color in theme.colors.slice(0, 4)"
                  :key="color"
                  class="w-2.5 h-2.5 rounded-full"
                  :style="{ backgroundColor: color }"
                />
              </span>
              <span class="flex-1 text-left text-gray-700 dark:text-gray-200">{{ theme.name }}</span>
              <svg
                v-if="theme.id === activeThemeId"
                class="w-4 h-4 text-secondary-500"
                fill="currentColor"
                viewBox="0 0 20 20"
              >
                <path
                  fill-rule="evenodd"
                  d="M16.707 5.293a1 1 0 010 1.414l-8 8a1 1 0 01-1.414 0l-4-4a1 1 0 011.414-1.414L8 12.586l7.293-7.293a1 1 0 011.414 0z"
                  clip-rule="evenodd"
                />
              </svg>
            </button>
          </div>
        </div>
      </transition>
    </div>

    <!-- Full Mode (Card Grid) -->
    <div v-else>
      <!-- Create New Theme Button -->
      <div class="mb-4 flex items-center justify-between">
        <p class="text-sm text-gray-500 dark:text-gray-400">
          {{ allThemes.length }} themes available
        </p>
        <button
          type="button"
          @click.stop="openCreateModal"
          class="inline-flex items-center gap-2 px-3 py-1.5 text-sm font-medium text-white bg-primary-600 hover:bg-primary-700 rounded-lg transition-colors"
        >
          <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 4v16m8-8H4" />
          </svg>
          Create Theme
        </button>
      </div>

      <div class="grid grid-cols-2 sm:grid-cols-4 gap-3">
        <button
          v-for="theme in allThemes"
          :key="theme.id"
          @click="selectTheme(theme.id)"
          class="group relative p-3 rounded-lg border-2 transition-all duration-200"
          :class="[
            theme.id === activeThemeId
              ? 'border-secondary-500 dark:border-secondary-400 bg-secondary-50/50 dark:bg-secondary-900/20'
              : 'border-border hover:border-gray-300 dark:hover:border-gray-600 bg-white dark:bg-gray-800'
          ]"
        >
          <!-- Color Swatches -->
          <div class="flex justify-center gap-1 mb-2">
            <span
              v-for="(color, idx) in theme.colors"
              :key="idx"
              class="w-4 h-4 rounded-full shadow-sm"
              :style="{ backgroundColor: color }"
            />
          </div>

          <!-- Theme Name -->
          <p class="text-sm font-medium text-center text-gray-700 dark:text-gray-200">
            {{ theme.name }}
          </p>

          <!-- Description -->
          <p class="text-xs text-center text-gray-500 dark:text-gray-400 mt-0.5">
            {{ theme.description }}
          </p>

          <!-- Active Indicator -->
          <div
            v-if="theme.id === activeThemeId"
            class="absolute -top-1 -right-1 w-5 h-5 bg-secondary-500 rounded-full flex items-center justify-center"
          >
            <svg class="w-3 h-3 text-white" fill="currentColor" viewBox="0 0 20 20">
              <path
                fill-rule="evenodd"
                d="M16.707 5.293a1 1 0 010 1.414l-8 8a1 1 0 01-1.414 0l-4-4a1 1 0 011.414-1.414L8 12.586l7.293-7.293a1 1 0 011.414 0z"
                clip-rule="evenodd"
              />
            </svg>
          </div>

          <!-- User Theme Actions (Edit/Delete) -->
          <div
            v-if="theme.isUserCreated"
            class="absolute -top-1 -left-1 flex gap-1"
          >
            <button
              @click.stop="openEditModal(theme)"
              class="w-5 h-5 bg-primary-500 hover:bg-primary-600 rounded-full flex items-center justify-center transition-colors"
              title="Edit theme"
            >
              <svg class="w-3 h-3 text-white" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M15.232 5.232l3.536 3.536m-2.036-5.036a2.5 2.5 0 113.536 3.536L6.5 21.036H3v-3.572L16.732 3.732z" />
              </svg>
            </button>
            <button
              @click.stop="confirmDeleteTheme(theme)"
              class="w-5 h-5 bg-error-500 hover:bg-error-600 rounded-full flex items-center justify-center transition-colors"
              title="Delete theme"
            >
              <svg class="w-3 h-3 text-white" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M19 7l-.867 12.142A2 2 0 0116.138 21H7.862a2 2 0 01-1.995-1.858L5 7m5 4v6m4-6v6m1-10V4a1 1 0 00-1-1h-4a1 1 0 00-1 1v3M4 7h16" />
              </svg>
            </button>
          </div>

          <!-- Custom Theme Edit Icon (for the built-in custom theme) -->
          <div
            v-else-if="theme.isCustom"
            class="absolute -top-1 -left-1 w-5 h-5 bg-primary-500 rounded-full flex items-center justify-center"
            title="Customizable theme"
          >
            <svg class="w-3 h-3 text-white" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M15.232 5.232l3.536 3.536m-2.036-5.036a2.5 2.5 0 113.536 3.536L6.5 21.036H3v-3.572L16.732 3.732z" />
            </svg>
          </div>
        </button>
      </div>

      <!-- Custom Color Editor (shown when custom theme is active) -->
      <transition
        enter-active-class="transition ease-out duration-200"
        enter-from-class="opacity-0 -translate-y-2"
        enter-to-class="opacity-100 translate-y-0"
        leave-active-class="transition ease-in duration-150"
        leave-from-class="opacity-100 translate-y-0"
        leave-to-class="opacity-0 -translate-y-2"
      >
        <div
          v-if="activeThemeId === 'custom'"
          class="mt-4 p-4 rounded-lg bg-gray-50 dark:bg-gray-800/50 border border-border"
        >
          <div class="flex items-center justify-between mb-3">
            <h4 class="text-sm font-medium text-gray-700 dark:text-gray-300">
              Custom Colour Configuration
            </h4>
            <button
              @click="handleResetColors"
              class="text-xs text-gray-500 dark:text-gray-400 hover:text-error-600 dark:hover:text-error-400 transition-colors"
            >
              Reset to defaults
            </button>
          </div>

          <div class="grid grid-cols-2 sm:grid-cols-3 gap-4">
            <div
              v-for="colorDef in semanticColorDefs"
              :key="colorDef.name"
              class="flex flex-col"
            >
              <label class="text-xs font-medium text-gray-600 dark:text-gray-400 mb-1.5 capitalize">
                {{ colorDef.label }}
              </label>
              <div class="flex items-center gap-2">
                <div class="relative">
                  <input
                    type="color"
                    :value="customColors[colorDef.name]"
                    @input="(e) => handleColorChange(colorDef.name, e.target.value)"
                    class="w-10 h-10 rounded-lg border-2 border-gray-200 dark:border-gray-600 cursor-pointer appearance-none bg-transparent"
                    :style="{ backgroundColor: customColors[colorDef.name] }"
                  />
                </div>
                <div class="flex-1">
                  <input
                    type="text"
                    :value="customColors[colorDef.name]"
                    @change="(e) => handleColorChange(colorDef.name, e.target.value)"
                    maxlength="7"
                    class="w-full px-2 py-1.5 text-xs font-mono rounded border border-gray-200 dark:border-gray-600 bg-white dark:bg-gray-800 text-gray-700 dark:text-gray-300 focus:ring-1 focus:ring-primary-500 focus:border-primary-500"
                    placeholder="#000000"
                  />
                  <p class="text-[10px] text-gray-400 dark:text-gray-500 mt-0.5">
                    {{ colorDef.hint }}
                  </p>
                </div>
              </div>
            </div>
          </div>

          <!-- Live Preview -->
          <div class="mt-4 pt-4 border-t border-border">
            <p class="text-xs font-medium text-gray-600 dark:text-gray-400 mb-2">Live Preview</p>
            <div class="flex flex-wrap gap-2">
              <span
                v-for="colorDef in semanticColorDefs"
                :key="colorDef.name"
                class="px-2 py-1 rounded text-xs font-medium text-white"
                :style="{ backgroundColor: customColors[colorDef.name] }"
              >
                {{ colorDef.label }}
              </span>
            </div>
          </div>
        </div>
      </transition>
    </div>

    <!-- Create/Edit Theme Modal -->
    <Teleport to="body">
      <transition
        enter-active-class="transition ease-out duration-200"
        enter-from-class="opacity-0"
        enter-to-class="opacity-100"
        leave-active-class="transition ease-in duration-150"
        leave-from-class="opacity-100"
        leave-to-class="opacity-0"
      >
        <div
          v-if="showThemeModal"
          class="fixed inset-0 z-[9999] flex items-center justify-center p-4 bg-black/50"
          @click="handleBackdropClick"
        >
          <div
            class="card shadow-2xl w-full max-w-lg max-h-[90vh] overflow-y-auto"
            @click.stop
          >
            <!-- Modal Header -->
          <div class="px-6 py-4 border-b border-border">
            <h3 class="text-lg font-semibold text-gray-900 dark:text-white">
              {{ editingTheme ? 'Edit Theme' : 'Create New Theme' }}
            </h3>
            <p class="text-sm text-gray-500 dark:text-gray-400 mt-1">
              {{ editingTheme ? 'Modify your custom theme colours' : 'Create a new colour theme with your preferred colours' }}
            </p>
          </div>

          <!-- Modal Body -->
          <div class="px-6 py-4 space-y-4">
            <!-- Theme Name -->
            <div>
              <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-1">
                Theme Name
              </label>
              <input
                v-model="newThemeName"
                type="text"
                class="w-full px-3 py-2 rounded-lg border border-border bg-white dark:bg-gray-700 text-gray-900 dark:text-white focus:ring-2 focus:ring-primary-500 focus:border-primary-500"
                placeholder="My Custom Theme"
              />
            </div>

            <!-- Theme Description -->
            <div>
              <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-1">
                Description (optional)
              </label>
              <input
                v-model="newThemeDescription"
                type="text"
                class="w-full px-3 py-2 rounded-lg border border-border bg-white dark:bg-gray-700 text-gray-900 dark:text-white focus:ring-2 focus:ring-primary-500 focus:border-primary-500"
                placeholder="A beautiful colour palette"
              />
            </div>

            <!-- Color Pickers -->
            <div>
              <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-3">
                Theme Colours
              </label>
              <div class="grid grid-cols-2 gap-4">
                <div
                  v-for="colorDef in semanticColorDefs"
                  :key="colorDef.name"
                  class="flex items-center gap-3"
                >
                  <input
                    type="color"
                    v-model="newThemeColors[colorDef.name]"
                    class="w-10 h-10 rounded-lg border-2 border-gray-200 dark:border-gray-600 cursor-pointer"
                  />
                  <div class="flex-1">
                    <p class="text-sm font-medium text-gray-700 dark:text-gray-200">{{ colorDef.label }}</p>
                    <p class="text-xs text-gray-500 dark:text-gray-400">{{ colorDef.hint }}</p>
                  </div>
                </div>
              </div>
            </div>

            <!-- Color Preview -->
            <div class="pt-4 border-t border-border">
              <p class="text-sm font-medium text-gray-700 dark:text-gray-300 mb-2">Preview</p>
              <div class="flex gap-1">
                <span
                  v-for="colorDef in semanticColorDefs"
                  :key="colorDef.name"
                  class="flex-1 h-8 rounded"
                  :style="{ backgroundColor: newThemeColors[colorDef.name] }"
                />
              </div>
            </div>
          </div>

          <!-- Modal Footer -->
          <div class="px-6 py-4 border-t border-border flex justify-end gap-3">
            <button
              @click="closeModal"
              class="px-4 py-2 text-sm font-medium text-gray-700 dark:text-gray-300 hover:bg-surface-secondary rounded-lg transition-colors"
            >
              Cancel
            </button>
            <button
              @click="saveTheme"
              :disabled="!newThemeName.trim()"
              class="px-4 py-2 text-sm font-medium text-white bg-primary-600 hover:bg-primary-700 disabled:bg-gray-400 disabled:cursor-not-allowed rounded-lg transition-colors"
            >
              {{ editingTheme ? 'Save Changes' : 'Create Theme' }}
            </button>
          </div>
        </div>
      </div>
    </transition>
    </Teleport>

    <!-- Delete Confirmation Modal -->
    <Teleport to="body">
      <transition
        enter-active-class="transition ease-out duration-200"
        enter-from-class="opacity-0"
        enter-to-class="opacity-100"
        leave-active-class="transition ease-in duration-150"
        leave-from-class="opacity-100"
        leave-to-class="opacity-0"
      >
        <div
          v-if="showDeleteConfirm"
          class="fixed inset-0 z-[9999] flex items-center justify-center p-4 bg-black/50"
          @click.self="showDeleteConfirm = false"
        >
        <div class="card shadow-2xl w-full max-w-sm">
          <div class="p-6 text-center">
            <div class="w-12 h-12 mx-auto mb-4 rounded-full bg-error-100 dark:bg-error-900/30 flex items-center justify-center">
              <svg class="w-6 h-6 text-error-600 dark:text-error-400" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M19 7l-.867 12.142A2 2 0 0116.138 21H7.862a2 2 0 01-1.995-1.858L5 7m5 4v6m4-6v6m1-10V4a1 1 0 00-1-1h-4a1 1 0 00-1 1v3M4 7h16" />
              </svg>
            </div>
            <h3 class="text-lg font-semibold text-gray-900 dark:text-white mb-2">
              Delete Theme?
            </h3>
            <p class="text-sm text-gray-500 dark:text-gray-400 mb-6">
              Are you sure you want to delete "{{ themeToDelete?.name }}"? This action cannot be undone.
            </p>
            <div class="flex gap-3 justify-center">
              <button
                @click="showDeleteConfirm = false"
                class="px-4 py-2 text-sm font-medium text-gray-700 dark:text-gray-300 hover:bg-surface-secondary rounded-lg transition-colors"
              >
                Cancel
              </button>
              <button
                @click="executeDeleteTheme"
                class="px-4 py-2 text-sm font-medium text-white bg-error-600 hover:bg-error-700 rounded-lg transition-colors"
              >
                Delete
              </button>
            </div>
          </div>
        </div>
      </div>
    </transition>
    </Teleport>
  </div>
</template>

<script setup>
import { ref, computed, onMounted, onUnmounted } from 'vue'
import { useChartTheme } from '@/composables/useChartTheme'

const props = defineProps({
  compact: {
    type: Boolean,
    default: false
  }
})

const {
  activeThemeId,
  activeTheme,
  setTheme,
  getAllThemes,
  CHART_THEMES,
  customColors,
  setCustomColor,
  resetCustomColors,
  createTheme,
  updateUserTheme,
  deleteUserTheme,
  isUserTheme
} = useChartTheme()

const showDropdown = ref(false)
const showThemeModal = ref(false)
const showDeleteConfirm = ref(false)
const editingTheme = ref(null)
const themeToDelete = ref(null)
const modalJustOpened = ref(false)

// New theme form data
const newThemeName = ref('')
const newThemeDescription = ref('')
const newThemeColors = ref({
  primary: '#6366f1',
  secondary: '#8b5cf6',
  success: '#22c55e',
  error: '#ef4444',
  warning: '#f59e0b',
  info: '#3b82f6'
})

// Semantic color definitions with labels and hints
const semanticColorDefs = [
  { name: 'primary', label: 'Primary', hint: 'Main brand colour' },
  { name: 'secondary', label: 'Secondary', hint: 'Secondary accent' },
  { name: 'success', label: 'Success', hint: 'Positive actions' },
  { name: 'error', label: 'Error', hint: 'Errors & alerts' },
  { name: 'warning', label: 'Warning', hint: 'Warnings & cautions' },
  { name: 'info', label: 'Info', hint: 'Information & hints' }
]

const allThemes = computed(() => {
  return Object.values(CHART_THEMES)
})

function selectTheme(themeId) {
  setTheme(themeId)
  showDropdown.value = false
}

function handleColorChange(colorName, hexValue) {
  // Validate hex color format
  if (/^#[0-9A-Fa-f]{6}$/.test(hexValue)) {
    setCustomColor(colorName, hexValue)
  }
}

function handleResetColors() {
  resetCustomColors()
}

function handleBackdropClick(event) {
  // Prevent closing if modal was just opened (prevents race condition with button click)
  if (modalJustOpened.value) {
    return
  }
  // Only close if click was directly on the backdrop, not on modal content
  if (event.target === event.currentTarget) {
    closeModal()
  }
}

function openCreateModal() {
  editingTheme.value = null
  newThemeName.value = ''
  newThemeDescription.value = ''
  newThemeColors.value = {
    primary: '#6366f1',
    secondary: '#8b5cf6',
    success: '#22c55e',
    error: '#ef4444',
    warning: '#f59e0b',
    info: '#3b82f6'
  }
  // Set flag to prevent immediate closing due to click event race condition
  modalJustOpened.value = true
  showThemeModal.value = true
  // Clear the flag after event loop completes
  setTimeout(() => {
    modalJustOpened.value = false
  }, 100)
}

function openEditModal(theme) {
  editingTheme.value = theme
  newThemeName.value = theme.name
  newThemeDescription.value = theme.description || ''
  newThemeColors.value = {
    primary: theme.colors[0],
    secondary: theme.colors[1],
    success: theme.colors[2],
    error: theme.colors[3],
    warning: theme.colors[4],
    info: theme.colors[5]
  }
  // Set flag to prevent immediate closing due to click event race condition
  modalJustOpened.value = true
  showThemeModal.value = true
  // Clear the flag after event loop completes
  setTimeout(() => {
    modalJustOpened.value = false
  }, 100)
}

function closeModal() {
  showThemeModal.value = false
  editingTheme.value = null
}

function saveTheme() {
  if (!newThemeName.value.trim()) return

  if (editingTheme.value) {
    // Update existing theme
    updateUserTheme(editingTheme.value.id, {
      name: newThemeName.value.trim(),
      description: newThemeDescription.value.trim(),
      colors: newThemeColors.value
    })
  } else {
    // Create new theme
    createTheme(
      newThemeName.value.trim(),
      newThemeColors.value,
      newThemeDescription.value.trim()
    )
  }

  closeModal()
}

function confirmDeleteTheme(theme) {
  themeToDelete.value = theme
  showDeleteConfirm.value = true
}

function executeDeleteTheme() {
  if (themeToDelete.value) {
    deleteUserTheme(themeToDelete.value.id)
    themeToDelete.value = null
  }
  showDeleteConfirm.value = false
}

// Close dropdown on outside click (but NOT when modal is open)
function handleClickOutside(event) {
  // Don't do anything if modal is open - let the modal handle its own clicks
  if (showThemeModal.value || showDeleteConfirm.value) {
    return
  }
  if (!event.target.closest('.chart-theme-selector')) {
    showDropdown.value = false
  }
}

onMounted(() => {
  document.addEventListener('click', handleClickOutside)
})

onUnmounted(() => {
  document.removeEventListener('click', handleClickOutside)
})
</script>

<style scoped>
.chart-theme-selector {
  /* Container styles if needed */
}

/* Custom color input styling */
input[type="color"] {
  -webkit-appearance: none;
  padding: 0;
}

input[type="color"]::-webkit-color-swatch-wrapper {
  padding: 0;
}

input[type="color"]::-webkit-color-swatch {
  border: none;
  border-radius: 0.375rem;
}
</style>

<template>
  <div class="chart-theme-selector">
    <!-- Compact Mode (Button with Dropdown) -->
    <div v-if="compact" class="relative">
      <button
        @click="showDropdown = !showDropdown"
        class="cts-trigger"
      >
        <span class="cts-swatch-row">
          <span
            v-for="color in activeTheme?.colors?.slice(0, 4)"
            :key="color"
            class="cts-dot"
            :style="{ backgroundColor: color }"
          />
        </span>
        <span class="txt">{{ activeTheme?.name }}</span>
        <svg class="cts-caret" fill="none" stroke="currentColor" viewBox="0 0 24 24">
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
          class="cts-menu"
        >
          <div class="cts-menu-inner">
            <button
              v-for="theme in allThemes"
              :key="theme.id"
              @click="selectTheme(theme.id)"
              class="cts-menu-item"
              :class="{ on: theme.id === activeThemeId }"
            >
              <span class="cts-swatch-row">
                <span
                  v-for="color in theme.colors.slice(0, 4)"
                  :key="color"
                  class="cts-dot lg"
                  :style="{ backgroundColor: color }"
                />
              </span>
              <span class="cts-menu-name ttl">{{ theme.name }}</span>
              <svg
                v-if="theme.id === activeThemeId"
                class="cts-check"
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
      <div class="cts-fullbar">
        <p class="txt">
          {{ allThemes.length }} themes available
        </p>
        <button
          type="button"
          @click.stop="openCreateModal"
          class="btn btn-primary btn-sm"
        >
          <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 4v16m8-8H4" />
          </svg>
          Create Theme
        </button>
      </div>

      <div class="cts-grid">
        <button
          v-for="theme in allThemes"
          :key="theme.id"
          @click="selectTheme(theme.id)"
          class="cts-tile"
          :class="{ on: theme.id === activeThemeId }"
        >
          <!-- Color Swatches -->
          <div class="cts-tile-swatches">
            <span
              v-for="(color, idx) in theme.colors"
              :key="idx"
              class="cts-dot xl"
              :style="{ backgroundColor: color }"
            />
          </div>

          <!-- Theme Name -->
          <p class="ttl cts-tile-name">
            {{ theme.name }}
          </p>

          <!-- Description -->
          <p class="txt-xs cts-tile-desc">
            {{ theme.description }}
          </p>

          <!-- Active Indicator -->
          <div
            v-if="theme.id === activeThemeId"
            class="cts-badge cts-badge-active"
          >
            <svg class="w-3 h-3" fill="currentColor" viewBox="0 0 20 20">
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
            class="cts-actions"
          >
            <AppTooltip text="Edit theme">
            <button
              @click.stop="openEditModal(theme)"
              class="cts-act cts-act-edit"
            >
              <svg class="w-3 h-3" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M15.232 5.232l3.536 3.536m-2.036-5.036a2.5 2.5 0 113.536 3.536L6.5 21.036H3v-3.572L16.732 3.732z" />
              </svg>
            </button>
            </AppTooltip>
            <AppTooltip text="Delete theme">
            <button
              @click.stop="confirmDeleteTheme(theme)"
              class="cts-act cts-act-del"
            >
              <svg class="w-3 h-3" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M19 7l-.867 12.142A2 2 0 0116.138 21H7.862a2 2 0 01-1.995-1.858L5 7m5 4v6m4-6v6m1-10V4a1 1 0 00-1-1h-4a1 1 0 00-1 1v3M4 7h16" />
              </svg>
            </button>
            </AppTooltip>
          </div>

          <!-- Custom Theme Edit Icon (for the built-in custom theme) -->
          <div
            v-else-if="theme.isCustom"
            class="cts-badge cts-act-edit"
            title="Customizable theme"
          >
            <svg class="w-3 h-3" fill="none" stroke="currentColor" viewBox="0 0 24 24">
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
          class="cts-editor"
        >
          <div class="cts-editor-head">
            <h4 class="ttl">
              Custom Colour Configuration
            </h4>
            <button
              @click="handleResetColors"
              class="btn btn-ghost btn-sm"
            >
              Reset to defaults
            </button>
          </div>

          <div class="cts-editor-grid">
            <div
              v-for="colorDef in semanticColorDefs"
              :key="colorDef.name"
              class="flex flex-col"
            >
              <label class="fl cts-editor-label">
                {{ colorDef.label }}
              </label>
              <div class="flex items-center gap-2">
                <AppColorPicker
                  :model-value="customColors[colorDef.name]"
                  @update:model-value="(val) => handleColorChange(colorDef.name, val)"
                />
                <div class="flex-1">
                  <p class="fh">
                    {{ colorDef.hint }}
                  </p>
                </div>
              </div>
            </div>
          </div>

          <!-- Live Preview -->
          <div class="cts-preview">
            <p class="fl">Live Preview</p>
            <div class="flex flex-wrap gap-2">
              <span
                v-for="colorDef in semanticColorDefs"
                :key="colorDef.name"
                class="cts-chip"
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
          class="fixed inset-0 z-[9999] flex items-center justify-center p-4 bg-overlay"
          @click="handleBackdropClick"
        >
          <div
            class="set-scope cts-modal"
            @click.stop
          >
            <!-- Modal Header -->
          <div class="cts-modal-head">
            <span class="kick">{{ editingTheme ? 'Edit Theme' : 'New Theme' }}</span>
            <h3 class="ttl cts-modal-title">
              {{ editingTheme ? 'Edit Theme' : 'Create New Theme' }}
            </h3>
            <p class="txt cts-modal-sub">
              {{ editingTheme ? 'Modify your custom theme colours' : 'Create a new colour theme with your preferred colours' }}
            </p>
          </div>

          <!-- Modal Body -->
          <div class="cts-modal-body">
            <!-- Theme Name -->
            <div>
              <label class="fl">
                Theme Name
              </label>
              <input
                v-model="newThemeName"
                type="text"
                class="inp"
                placeholder="My Custom Theme"
              />
            </div>

            <!-- Theme Description -->
            <div>
              <label class="fl">
                Description <span class="opt">(optional)</span>
              </label>
              <input
                v-model="newThemeDescription"
                type="text"
                class="inp"
                placeholder="A beautiful colour palette"
              />
            </div>

            <!-- Color Pickers -->
            <div>
              <label class="fl">
                Theme Colours
              </label>
              <div class="cts-modal-colors">
                <div
                  v-for="colorDef in semanticColorDefs"
                  :key="colorDef.name"
                  class="flex items-center gap-3"
                >
                  <AppColorPicker v-model="newThemeColors[colorDef.name]" />
                  <div class="flex-1">
                    <p class="ttl">{{ colorDef.label }}</p>
                    <p class="txt-xs">{{ colorDef.hint }}</p>
                  </div>
                </div>
              </div>
            </div>

            <!-- Color Preview -->
            <div class="cts-modal-preview">
              <p class="fl">Preview</p>
              <div class="flex gap-1">
                <span
                  v-for="colorDef in semanticColorDefs"
                  :key="colorDef.name"
                  class="cts-modal-bar"
                  :style="{ backgroundColor: newThemeColors[colorDef.name] }"
                />
              </div>
            </div>
          </div>

          <!-- Modal Footer -->
          <div class="cts-modal-foot">
            <button
              @click="closeModal"
              class="btn btn-ghost btn-sm"
            >
              Cancel
            </button>
            <button
              @click="saveTheme"
              :disabled="!newThemeName.trim()"
              class="btn btn-primary btn-sm"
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
          class="fixed inset-0 z-[9999] flex items-center justify-center p-4 bg-overlay"
          @click.self="showDeleteConfirm = false"
        >
        <div class="set-scope cts-modal cts-modal-sm">
          <div class="cts-del">
            <div class="cts-del-icon">
              <svg class="w-6 h-6" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M19 7l-.867 12.142A2 2 0 0116.138 21H7.862a2 2 0 01-1.995-1.858L5 7m5 4v6m4-6v6m1-10V4a1 1 0 00-1-1h-4a1 1 0 00-1 1v3M4 7h16" />
              </svg>
            </div>
            <span class="kick danger">Confirm</span>
            <h3 class="ttl cts-del-title">
              Delete Theme?
            </h3>
            <p class="txt cts-del-text">
              Are you sure you want to delete "{{ themeToDelete?.name }}"? This action cannot be undone.
            </p>
            <div class="flex gap-3 justify-center">
              <button
                @click="showDeleteConfirm = false"
                class="btn btn-ghost btn-sm"
              >
                Cancel
              </button>
              <button
                @click="executeDeleteTheme"
                class="btn btn-danger btn-sm"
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
import { tr } from '@/i18n'
import { ref, computed, onMounted, onUnmounted } from 'vue'
import { useChartTheme } from '@/composables/useChartTheme'
import AppTooltip from '@/components/ui/AppTooltip.vue'
import AppColorPicker from '@/components/ui/AppColorPicker.vue'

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
  { name: 'primary', label: tr('Primary'), hint: tr('Main brand colour') },
  { name: 'secondary', label: tr('Secondary'), hint: tr('Secondary accent') },
  { name: 'success', label: tr('Success'), hint: tr('Positive actions') },
  { name: 'error', label: tr('Error'), hint: tr('Errors & alerts') },
  { name: 'warning', label: tr('Warning'), hint: tr('Warnings & cautions') },
  { name: 'info', label: tr('Info'), hint: tr('Information & hints') }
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

/* Token-driven text roles for parts that render outside a .set-scope ancestor
   (compact dropdown is teleported via the inline page, full grid lives in the
   page's .set-scope). Re-declare so they resolve regardless of scope. */
.chart-theme-selector .ttl { font-size: 14px; font-weight: 600; color: var(--fg); }
.chart-theme-selector .txt { font-size: 13px; color: var(--fg-2); }
.chart-theme-selector .txt-xs { font-size: 12px; color: var(--fg-3); }
.chart-theme-selector .fl { display: block; font-size: 13px; font-weight: 600; color: var(--fg); margin-bottom: 8px; }
.chart-theme-selector .fl .opt { color: var(--fg-4); font-weight: 400; }
.chart-theme-selector .fh { font-family: var(--mono); font-size: 11px; color: var(--fg-4); margin-top: 7px; }

/* ---------- shared swatch dots ---------- */
.cts-swatch-row { display: inline-flex; gap: 2px; }
.cts-dot { width: 8px; height: 8px; border-radius: 9999px; }
.cts-dot.lg { width: 10px; height: 10px; }
.cts-dot.xl { width: 16px; height: 16px; box-shadow: 0 1px 2px rgba(0, 0, 0, .25); }

/* ---------- compact trigger + dropdown ---------- */
.cts-trigger {
  display: inline-flex; align-items: center; gap: 8px;
  padding: 7px 12px; border-radius: 10px;
  border: 1px solid var(--line); background: var(--surface-2);
  color: var(--fg); transition: border-color .18s, background .18s; cursor: pointer;
}
.cts-trigger:hover { border-color: var(--line-teal); }
.cts-caret { width: 16px; height: 16px; color: var(--fg-4); }

.cts-menu {
  position: absolute; right: 0; margin-top: 8px; width: 224px; z-index: 50;
  border: 1px solid var(--line); border-radius: 14px; background: var(--card);
  box-shadow: 0 18px 44px -22px rgba(0, 0, 0, .55);
}
.cts-menu-inner { padding: 6px; }
.cts-menu-item {
  width: 100%; display: flex; align-items: center; gap: 11px;
  padding: 9px 11px; border-radius: 10px; background: transparent; border: 0;
  cursor: pointer; transition: background .16s;
}
.cts-menu-item:hover { background: rgba(255, 255, 255, .04); }
.cts-menu-item.on { background: rgba(0, 205, 171, .1); }
.cts-menu-name { flex: 1; text-align: left; }
.cts-check { width: 16px; height: 16px; color: var(--teal); flex: none; }

/* ---------- full mode: header bar + grid + tiles ---------- */
.cts-fullbar { display: flex; align-items: center; justify-content: space-between; gap: 16px; margin-bottom: 16px; }
.cts-grid { display: grid; grid-template-columns: repeat(2, 1fr); gap: 12px; }
@media (min-width: 640px) { .cts-grid { grid-template-columns: repeat(4, 1fr); } }

.cts-tile {
  position: relative; padding: 13px; border-radius: 14px;
  border: 1px solid var(--line); background: var(--card);
  transition: border-color .2s, box-shadow .2s, transform .2s; cursor: pointer; text-align: center;
}
.cts-tile:hover { border-color: var(--line-teal); transform: translateY(-2px); box-shadow: 0 14px 30px -20px rgba(0, 205, 171, .4); }
.cts-tile.on { border-color: var(--line-teal); background: rgba(0, 205, 171, .08); }
.cts-tile-swatches { display: flex; justify-content: center; gap: 4px; margin-bottom: 9px; }
.cts-tile-name { display: block; text-align: center; }
.cts-tile-desc { display: block; text-align: center; margin-top: 2px; }

.cts-badge {
  position: absolute; top: -6px; right: -6px; width: 20px; height: 20px;
  border-radius: 9999px; display: flex; align-items: center; justify-content: center;
  color: #04231d;
}
.cts-badge.cts-badge-active { background: var(--teal); }
.cts-badge.cts-act-edit { right: auto; left: -6px; background: var(--teal); }

.cts-actions { position: absolute; top: -6px; left: -6px; display: flex; gap: 4px; }
.cts-act {
  width: 20px; height: 20px; border-radius: 9999px; border: 0; cursor: pointer;
  display: flex; align-items: center; justify-content: center; transition: filter .16s;
}
.cts-act:hover { filter: brightness(1.12); }
.cts-act-edit { background: var(--teal); color: #04231d; }
.cts-act-del { background: var(--danger-fg, #ef4444); color: #fff; }

/* ---------- inline custom-colour editor ---------- */
.cts-editor { margin-top: 16px; padding: 16px; border-radius: 14px; border: 1px solid var(--line); background: var(--surface-2); }
.cts-editor-head { display: flex; align-items: center; justify-content: space-between; gap: 12px; margin-bottom: 14px; }
.cts-editor-grid { display: grid; grid-template-columns: repeat(2, 1fr); gap: 16px; }
@media (min-width: 640px) { .cts-editor-grid { grid-template-columns: repeat(3, 1fr); } }
.cts-editor-label { text-transform: capitalize; margin-bottom: 6px; }
.cts-preview { margin-top: 16px; padding-top: 16px; border-top: 1px solid var(--line); }
.cts-chip { padding: 4px 8px; border-radius: 7px; font-size: 12px; font-weight: 600; color: #fff; }

/* ---------- teleported modals (set-scope on the panel) ---------- */
.cts-modal {
  width: 100%; max-width: 32rem; max-height: 90vh; overflow-y: auto;
  background: var(--card); border: 1px solid var(--line); border-radius: 16px;
  box-shadow: 0 28px 70px -28px rgba(0, 0, 0, .65);
}
.cts-modal-sm { max-width: 24rem; }
.cts-modal-head { padding: 18px 22px; border-bottom: 1px solid var(--line); }
.cts-modal-title { display: block; font-size: 17px; margin-top: 5px; }
.cts-modal-sub { margin-top: 5px; }
.cts-modal-body { padding: 18px 22px; display: flex; flex-direction: column; gap: 16px; }
.cts-modal-colors { display: grid; grid-template-columns: repeat(2, 1fr); gap: 14px; }
.cts-modal-preview { padding-top: 16px; border-top: 1px solid var(--line); }
.cts-modal-bar { flex: 1; height: 32px; border-radius: 7px; }
.cts-modal-foot { padding: 16px 22px; border-top: 1px solid var(--line); display: flex; justify-content: flex-end; gap: 12px; }

/* delete confirm */
.cts-del { padding: 24px; text-align: center; }
.cts-del-icon {
  width: 48px; height: 48px; margin: 0 auto 14px; border-radius: 9999px;
  display: flex; align-items: center; justify-content: center;
  background: rgba(239, 68, 68, .12); color: var(--danger-fg, #ef4444);
}
.cts-del-title { display: block; font-size: 17px; margin: 6px 0 8px; }
.cts-del-text { margin-bottom: 22px; }
</style>

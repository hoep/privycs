<template>
  <!--
    Console-styled file picker. The native <input type=file> is visually hidden
    (kept only for the OS file dialog + a11y); the visible control is an on-brand
    button, so there is no browser "system" upload chrome. Shows the chosen file
    name(s).

      <AppFileButton accept=".conf,.ovpn" @change="onFiles" />
      <AppFileButton accept="image/*" label="Upload avatar" :multiple="false" @change="onFiles" />
  -->
  <div class="inline-flex items-center gap-3">
    <button
      type="button"
      :disabled="disabled"
      class="btn btn-secondary btn-sm inline-flex items-center gap-2 disabled:opacity-50 disabled:cursor-not-allowed"
      @click="open"
    >
      <ArrowUpTrayIcon class="h-4 w-4" />
      {{ label }}
    </button>
    <span v-if="fileName" class="text-xs text-[var(--fg-3)] truncate max-w-[220px]" :title="fileName">{{ fileName }}</span>
    <input
      ref="input"
      type="file"
      class="sr-only"
      :accept="accept"
      :multiple="multiple"
      @change="onChange"
    />
  </div>
</template>

<script setup>
import { tr } from '@/i18n'
import { ref } from 'vue'
import { ArrowUpTrayIcon } from '@heroicons/vue/24/outline'

const props = defineProps({
  accept: { type: String, default: '' },
  multiple: { type: Boolean, default: false },
  label: { type: String, default: tr('Choose file') },
  disabled: { type: Boolean, default: false },
})

const emit = defineEmits(['change'])

const input = ref(null)
const fileName = ref('')

const open = () => input.value?.click()

const onChange = (e) => {
  const files = e.target.files
  if (files && files.length) {
    fileName.value = files.length > 1 ? tr('{0} files', [files.length]) : files[0].name
  } else {
    fileName.value = ''
  }
  // Emit the native event so consumers keep using e.target.files exactly as before.
  emit('change', e)
}
</script>

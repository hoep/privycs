<template>
  <div class="space-y-2">
    <!-- Label -->
    <label v-if="label" class="block text-sm font-medium text-gray-900 dark:text-white">
      {{ label }}
      <span v-if="required" class="text-red-500">*</span>
    </label>

    <!-- Help Text -->
    <p v-if="helpText" class="text-xs text-gray-500 dark:text-gray-400">
      {{ helpText }}
    </p>

    <!-- Network List -->
    <div class="space-y-2">
      <div
        v-for="(network, index) in networks"
        :key="index"
        class="flex items-center gap-2"
      >
        <!-- Network Input -->
        <input
          v-model="networks[index]"
          type="text"
          :placeholder="placeholder"
          @blur="validateNetwork(index)"
          :class="[
            'flex-1 rounded-md shadow-sm sm:text-sm',
            'bg-white dark:bg-gray-700',
            'border',
            errors[index]
              ? 'border-red-300 dark:border-red-600 focus:border-red-500 focus:ring-red-500'
              : 'border-gray-300 dark:border-gray-600 focus:border-primary-500 focus:ring-primary-500',
            'text-gray-900 dark:text-white',
            'placeholder-gray-400 dark:placeholder-gray-500',
            'focus:outline-none focus:ring-1'
          ]"
        />

        <!-- Remove Button -->
        <button
          type="button"
          @click="removeNetwork(index)"
          class="inline-flex items-center justify-center rounded-md p-2 text-red-600 hover:text-red-700 dark:text-red-400 dark:hover:text-red-300 hover:bg-red-50 dark:hover:bg-red-900/20 focus:outline-none focus:ring-2 focus:ring-red-500 focus:ring-offset-2 dark:focus:ring-offset-gray-800"
          :title="'Remove network'"
        >
          <XMarkIcon class="h-5 w-5" aria-hidden="true" />
        </button>
      </div>

      <!-- Error Messages -->
      <div v-for="(error, index) in errors" :key="`error-${index}`">
        <p v-if="error" class="text-xs text-red-600 dark:text-red-400 mt-1">
          {{ error }}
        </p>
      </div>
    </div>

    <!-- Add Network Button -->
    <button
      type="button"
      @click="addNetwork"
      class="inline-flex items-center gap-2 rounded-md bg-white dark:bg-gray-700 px-3 py-2 text-sm font-semibold text-gray-900 dark:text-white shadow-sm border border-gray-300 dark:border-gray-600 hover:bg-gray-50 dark:hover:bg-gray-600 focus:outline-none focus:ring-2 focus:ring-primary-500 focus:ring-offset-2 dark:focus:ring-offset-gray-800"
    >
      <PlusIcon class="h-4 w-4" aria-hidden="true" />
      Add Network
    </button>

    <!-- Example Text -->
    <p v-if="showExample" class="text-xs text-gray-500 dark:text-gray-400 italic">
      Example: {{ example }}
    </p>
  </div>
</template>

<script setup>
import { ref, watch } from 'vue'
import { XMarkIcon, PlusIcon } from '@heroicons/vue/24/outline'

const props = defineProps({
  modelValue: {
    type: Array,
    default: () => []
  },
  label: {
    type: String,
    default: ''
  },
  helpText: {
    type: String,
    default: ''
  },
  placeholder: {
    type: String,
    default: 'e.g., 10.0.0.0/8'
  },
  required: {
    type: Boolean,
    default: false
  },
  showExample: {
    type: Boolean,
    default: true
  },
  example: {
    type: String,
    default: '10.0.0.0/8, 172.16.0.0/12, 192.168.0.0/16'
  }
})

const emit = defineEmits(['update:modelValue'])

// Local state
const networks = ref([...(props.modelValue.length > 0 ? props.modelValue : [''])])
const errors = ref({})

// Watch for external changes
watch(() => props.modelValue, (newValue) => {
  if (JSON.stringify(newValue) !== JSON.stringify(networks.value.filter(n => n))) {
    networks.value = newValue.length > 0 ? [...newValue] : ['']
  }
})

// Watch local changes and emit
watch(networks, (newNetworks) => {
  const validNetworks = newNetworks.filter(n => n.trim() !== '')
  emit('update:modelValue', validNetworks)
}, { deep: true })

// Add new network input
const addNetwork = () => {
  networks.value.push('')
}

// Remove network input
const removeNetwork = (index) => {
  if (networks.value.length === 1) {
    // Keep at least one input field
    networks.value[0] = ''
    errors.value[0] = ''
  } else {
    networks.value.splice(index, 1)
    delete errors.value[index]
  }
}

// Validate CIDR notation
const validateNetwork = (index) => {
  const network = networks.value[index]

  // Empty is allowed (will be filtered out on emit)
  if (!network || network.trim() === '') {
    delete errors.value[index]
    return
  }

  // CIDR validation regex
  const cidrPattern = /^(?:(?:25[0-5]|2[0-4][0-9]|[01]?[0-9][0-9]?)\.){3}(?:25[0-5]|2[0-4][0-9]|[01]?[0-9][0-9]?)\/(?:3[0-2]|[12]?[0-9])$/

  if (!cidrPattern.test(network.trim())) {
    errors.value[index] = 'Invalid CIDR notation (e.g., 10.0.0.0/8)'
  } else {
    delete errors.value[index]
  }
}
</script>

<template>
  <div>
    <label class="flabel" :for="id">Access until</label>
    <div class="flex items-center" style="gap:8px">
      <input :id="id" v-model="model" type="datetime-local" class="inp mono" />
      <button v-if="model" type="button" class="btn btn-ghost" @click="model = ''">No expiry</button>
    </div>
    <div class="fhint">{{ expired ? 'The access has expired. Set a later time to let the client in again.' : 'Leave empty for permanent access.' }}</div>
  </div>
</template>

<script setup>
import { computed } from 'vue'

defineProps({ id: { type: String, required: true } })
const model = defineModel({ type: String, default: '' })
const expired = computed(() => !!model.value && new Date(model.value) <= new Date())
</script>

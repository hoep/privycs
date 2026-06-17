<template>
  <TransitionRoot :show="dialog.show" as="template">
    <Dialog as="div" class="relative z-50" @close="handleCancel">
      <TransitionChild
        as="template"
        enter="ease-out duration-300"
        enter-from="opacity-0"
        enter-to="opacity-100"
        leave="ease-in duration-200"
        leave-from="opacity-100"
        leave-to="opacity-0"
      >
        <div class="dc-backdrop fixed inset-0 transition-opacity" />
      </TransitionChild>

      <div class="fixed inset-0 z-10 overflow-y-auto">
        <div class="flex min-h-full items-end justify-center p-4 text-center sm:items-center sm:p-0">
          <TransitionChild
            as="template"
            enter="ease-out duration-300"
            enter-from="opacity-0 translate-y-4 sm:translate-y-0 sm:scale-95"
            enter-to="opacity-100 translate-y-0 sm:scale-100"
            leave="ease-in duration-200"
            leave-from="opacity-100 translate-y-0 sm:scale-100"
            leave-to="opacity-0 translate-y-4 sm:translate-y-0 sm:scale-95"
          >
            <DialogPanel class="set-scope dc-panel relative transform text-left transition-all sm:my-8 sm:w-full sm:max-w-lg">
              <div class="dc-body">
                <div class="dc-head">
                  <div :class="['dc-icon', `dc-icon--${accentVariant}`]">
                    <component :is="getIcon()" class="h-5 w-5" aria-hidden="true" />
                  </div>
                  <div class="dc-headtext">
                    <DialogTitle as="h3" class="ttl dc-title">
                      {{ dialog.title }}
                    </DialogTitle>
                    <p class="txt dc-message">{{ dialog.message }}</p>
                  </div>
                </div>
              </div>
              <div class="dc-btnbar">
                <button
                  v-if="dialog.type === 'confirm'"
                  type="button"
                  class="btn btn-ghost btn-sm"
                  @click="handleCancel"
                >
                  {{ dialog.cancelText }}
                </button>
                <button
                  type="button"
                  :class="['btn btn-sm', accentVariant === 'danger' ? 'btn-danger' : 'btn-primary']"
                  @click="handleConfirm"
                >
                  {{ dialog.confirmText }}
                </button>
              </div>
            </DialogPanel>
          </TransitionChild>
        </div>
      </div>
    </Dialog>
  </TransitionRoot>
</template>

<script setup>
import { computed } from 'vue'
import { Dialog, DialogPanel, DialogTitle, TransitionChild, TransitionRoot } from '@headlessui/vue'
import { ExclamationTriangleIcon, CheckCircleIcon, XCircleIcon, InformationCircleIcon } from '@heroicons/vue/24/outline'
import { useDialog } from '@/composables/useDialog'

const { dialog } = useDialog()

const handleConfirm = () => {
  if (dialog.value.onConfirm) {
    dialog.value.onConfirm()
  }
}

const handleCancel = () => {
  if (dialog.value.onCancel) {
    dialog.value.onCancel()
  } else if (dialog.value.onConfirm) {
    // For alert dialogs, clicking outside closes them
    dialog.value.onConfirm()
  }
}

const getIcon = () => {
  if (dialog.value.confirmButtonClass.includes('red')) {
    return ExclamationTriangleIcon
  }
  if (dialog.value.confirmButtonClass.includes('green')) {
    return CheckCircleIcon
  }
  if (dialog.value.type === 'error') {
    return XCircleIcon
  }
  return InformationCircleIcon
}

const getIconBgClass = () => {
  if (dialog.value.confirmButtonClass.includes('red')) {
    return 'bg-primary-100 dark:bg-primary-900/30'
  }
  if (dialog.value.confirmButtonClass.includes('green')) {
    return 'bg-primary-100 dark:bg-primary-900/30'
  }
  return 'bg-primary-100 dark:bg-primary-900/30'
}

const getIconColorClass = () => {
  if (dialog.value.confirmButtonClass.includes('red')) {
    return 'text-primary-600 dark:text-primary-400'
  }
  if (dialog.value.confirmButtonClass.includes('green')) {
    return 'text-primary-600 dark:text-primary-400'
  }
  return 'text-primary-600 dark:text-primary-400'
}

// Console-kit accent: map the legacy confirmButtonClass / type vocabulary to a
// design-system variant (danger / success / warning / info) that drives the
// icon tint and the confirm-button style. Pure presentation — the public API
// (props/emits/slots, getIcon/getIconBgClass/getIconColorClass, useDialog
// contract) is unchanged.
const accentVariant = computed(() => {
  const cls = dialog.value.confirmButtonClass || ''
  if (cls.includes('red')) return 'danger'
  if (cls.includes('green')) return 'success'
  if (dialog.value.type === 'error') return 'danger'
  if (dialog.value.type === 'warning') return 'warning'
  return 'info'
})
</script>

<style scoped>
.dc-backdrop {
  background: rgba(0, 0, 0, 0.55);
}

.dc-panel {
  background: var(--card);
  border: 1px solid var(--line);
  border-radius: 16px;
  box-shadow: 0 18px 50px -12px rgba(0, 0, 0, 0.45);
}

.dc-body {
  padding: 22px;
}

.dc-head {
  display: flex;
  align-items: flex-start;
  gap: 14px;
}

.dc-icon {
  flex-shrink: 0;
  display: flex;
  align-items: center;
  justify-content: center;
  width: 40px;
  height: 40px;
  border-radius: 12px;
  border: 1px solid var(--line);
}

.dc-icon--danger {
  color: var(--danger-fg);
  background: rgba(238, 66, 61, 0.10);
  border-color: rgba(238, 66, 61, 0.28);
}

.dc-icon--warning {
  color: var(--warn-fg);
  background: rgba(245, 158, 11, 0.10);
  border-color: rgba(245, 158, 11, 0.28);
}

.dc-icon--success {
  color: var(--ok-fg);
  background: rgba(34, 197, 94, 0.10);
  border-color: rgba(34, 197, 94, 0.28);
}

.dc-icon--info {
  color: var(--teal);
  background: rgba(0, 205, 171, 0.10);
  border-color: var(--line-teal);
}

.dc-headtext {
  display: flex;
  flex-direction: column;
  gap: 6px;
  min-width: 0;
}

.dc-title {
  color: var(--fg);
}

.dc-message {
  color: var(--fg-2);
  line-height: 1.5;
  white-space: pre-wrap;
}

.dc-btnbar {
  display: flex;
  justify-content: flex-end;
  gap: 10px;
  padding: 0 22px 22px;
}
</style>

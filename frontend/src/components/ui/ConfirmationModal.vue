<template>
  <TransitionRoot as="template" :show="isOpen">
    <Dialog class="relative z-[9999]" @close="handleCancel">
      <TransitionChild
        as="template"
        enter="ease-out duration-300"
        enter-from="opacity-0"
        enter-to="opacity-100"
        leave="ease-in duration-200"
        leave-from="opacity-100"
        leave-to="opacity-0"
      >
        <div class="fixed inset-0 bg-overlay transition-opacity" />
      </TransitionChild>

      <div class="fixed inset-0 z-10 w-screen overflow-y-auto">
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
            <DialogPanel class="set-scope ck-panel relative transform text-left transition-all sm:my-8 sm:w-full sm:max-w-lg">
              <div class="ck-head">
                <div :class="['ck-icon', `ck-icon--${variant}`]">
                  <ExclamationTriangleIcon
                    v-if="variant === 'danger'"
                    class="h-5 w-5"
                    aria-hidden="true"
                  />
                  <ExclamationTriangleIcon
                    v-else-if="variant === 'warning'"
                    class="h-5 w-5"
                    aria-hidden="true"
                  />
                  <InformationCircleIcon
                    v-else
                    class="h-5 w-5"
                    aria-hidden="true"
                  />
                </div>
                <div class="ck-headtext">
                  <span :class="['kick', { danger: variant === 'danger' }]">{{ variant }}</span>
                  <DialogTitle as="h3" class="ttl ck-title">
                    {{ title }}
                  </DialogTitle>
                </div>
              </div>
              <p class="txt ck-message">
                {{ message }}
              </p>
              <div class="ck-btnbar">
                <button
                  type="button"
                  @click="handleCancel"
                  class="btn btn-ghost btn-sm"
                >
                  {{ cancelText }}
                </button>
                <button
                  type="button"
                  @click="handleConfirm"
                  :class="['btn btn-sm', variant === 'danger' ? 'btn-danger' : 'btn-primary']"
                >
                  {{ confirmText }}
                </button>
              </div>
            </DialogPanel>
          </TransitionChild>
        </div>
      </div>
    </Dialog>
  </TransitionRoot>
</template>

<script setup lang="ts">
import { tr } from '@/i18n'
import { Dialog, DialogPanel, DialogTitle, TransitionChild, TransitionRoot } from '@headlessui/vue'
import { ExclamationTriangleIcon, InformationCircleIcon } from '@heroicons/vue/24/outline'

interface Props {
  isOpen: boolean
  title: string
  message: string
  confirmText?: string
  cancelText?: string
  variant?: 'danger' | 'info'
}

withDefaults(defineProps<Props>(), {
  confirmText: tr('Confirm'),
  cancelText: tr('Cancel'),
  variant: 'danger'
})

const emit = defineEmits<{
  confirm: []
  cancel: []
}>()

const handleConfirm = () => {
  emit('confirm')
}

const handleCancel = () => {
  emit('cancel')
}
</script>

<!-- NOT scoped: the DialogPanel is teleported to <body> by Headless UI, so
     component-scoped styles can fail to reach it. These classes are unique to
     this modal, so global definitions are safe and apply reliably. -->
<style>
.ck-panel {
  background: var(--card);
  border: 1px solid var(--line);
  border-radius: 16px;
  padding: 22px;
  box-shadow: 0 18px 50px -12px rgba(0, 0, 0, 0.45);
}

.ck-head {
  display: flex;
  align-items: flex-start;
  gap: 14px;
  padding-bottom: 16px;
  border-bottom: 1px solid var(--line);
}

.ck-icon {
  flex-shrink: 0;
  display: flex;
  align-items: center;
  justify-content: center;
  width: 40px;
  height: 40px;
  border-radius: 12px;
  border: 1px solid var(--line);
}

.ck-icon--danger {
  color: var(--danger-fg);
  background: rgba(244, 63, 94, 0.10);
  border-color: rgba(244, 63, 94, 0.28);
}

.ck-icon--warning {
  color: var(--warn-fg);
  background: rgba(234, 179, 8, 0.10);
  border-color: rgba(234, 179, 8, 0.28);
}

.ck-icon--info {
  color: var(--teal);
  background: rgba(45, 212, 191, 0.10);
  border-color: var(--line-teal);
}

.ck-headtext {
  display: flex;
  flex-direction: column;
  gap: 3px;
  min-width: 0;
}

.kick {
  text-transform: uppercase;
  font-family: var(--mono);
  font-size: 10px;
  font-weight: 600;
  letter-spacing: .16em;
  color: var(--teal);
}
.kick.danger { color: var(--danger-fg); }

.ck-title {
  color: var(--fg);
  font-size: 16px;
  font-weight: 700;
  line-height: 1.2;
}

.ck-message {
  margin-top: 14px;
  color: var(--fg-2);
  line-height: 1.5;
}

.ck-btnbar {
  margin-top: 22px;
  display: flex;
  justify-content: flex-end;
  gap: 10px;
}
</style>

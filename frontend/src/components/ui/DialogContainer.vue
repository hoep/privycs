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
        <div class="fixed inset-0 bg-gray-500 bg-opacity-75 dark:bg-gray-900 dark:bg-opacity-80 transition-opacity" />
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
            <DialogPanel class="relative transform overflow-hidden rounded-lg bg-white dark:bg-gray-800 text-left shadow-xl transition-all sm:my-8 sm:w-full sm:max-w-lg">
              <div class="bg-white dark:bg-gray-800 px-4 pb-4 pt-5 sm:p-6 sm:pb-4">
                <div class="sm:flex sm:items-start">
                  <div :class="[
                    'mx-auto flex h-12 w-12 flex-shrink-0 items-center justify-center rounded-full sm:mx-0 sm:h-10 sm:w-10',
                    getIconBgClass()
                  ]">
                    <component :is="getIcon()" :class="['h-6 w-6', getIconColorClass()]" aria-hidden="true" />
                  </div>
                  <div class="mt-3 text-center sm:ml-4 sm:mt-0 sm:text-left flex-1">
                    <DialogTitle as="h3" class="text-base font-semibold leading-6 text-gray-900 dark:text-white">
                      {{ dialog.title }}
                    </DialogTitle>
                    <div class="mt-2">
                      <p class="text-sm text-gray-500 dark:text-gray-400 whitespace-pre-wrap">{{ dialog.message }}</p>
                    </div>
                  </div>
                </div>
              </div>
              <div class="bg-gray-50 dark:bg-gray-900 px-4 py-3 sm:flex sm:flex-row-reverse sm:px-6 gap-2">
                <button
                  type="button"
                  :class="[
                    'inline-flex w-full justify-center rounded-md px-3 py-2 text-sm font-semibold shadow-sm sm:w-auto',
                    dialog.confirmButtonClass
                  ]"
                  @click="handleConfirm"
                >
                  {{ dialog.confirmText }}
                </button>
                <button
                  v-if="dialog.type === 'confirm'"
                  type="button"
                  class="mt-3 inline-flex w-full justify-center rounded-md bg-white dark:bg-gray-700 px-3 py-2 text-sm font-semibold text-gray-900 dark:text-white shadow-sm ring-1 ring-inset ring-gray-300 dark:ring-gray-600 hover:bg-gray-50 dark:hover:bg-gray-600 sm:mt-0 sm:w-auto"
                  @click="handleCancel"
                >
                  {{ dialog.cancelText }}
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
    return 'bg-error-100 dark:bg-error-900/30'
  }
  if (dialog.value.confirmButtonClass.includes('green')) {
    return 'bg-success-100 dark:bg-success-900/30'
  }
  return 'bg-info-100 dark:bg-info-900/30'
}

const getIconColorClass = () => {
  if (dialog.value.confirmButtonClass.includes('red')) {
    return 'text-error-600 dark:text-error-400'
  }
  if (dialog.value.confirmButtonClass.includes('green')) {
    return 'text-success-600 dark:text-success-400'
  }
  return 'text-info-600 dark:text-info-400'
}
</script>

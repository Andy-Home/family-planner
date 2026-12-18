<template>
  <Teleport to="body">
    <Transition name="modal-fade">
      <div
        v-if="modelValue"
        class="fixed inset-0 z-50 flex items-end sm:items-center justify-center bg-black/50 backdrop-blur-sm p-0 sm:p-4"
        role="dialog"
        aria-modal="true"
        @click.self="close"
      >
        <div
          class="bg-white shadow-2xl w-full flex flex-col max-h-[90vh] sm:max-h-[85vh] rounded-t-2xl sm:rounded-2xl animate-fade-in"
          :class="width"
        >
          <!-- 头部（移动端可拖拽提示条） -->
          <div class="shrink-0 px-4 sm:px-6 pt-3 sm:pt-5 pb-2 sm:pb-3 border-b border-gray-100">
            <div class="sm:hidden mx-auto w-10 h-1 rounded-full bg-gray-200 mb-2" />
            <div class="flex justify-between items-center">
              <h2 class="text-lg sm:text-xl font-bold truncate pr-2">{{ title }}</h2>
              <button
                class="text-gray-400 hover:text-gray-600 text-xl leading-none p-1 -mr-1"
                aria-label="关闭"
                @click="close"
              >
                &times;
              </button>
            </div>
          </div>

          <!-- 内容（独立滚动） -->
          <div class="flex-1 overflow-y-auto px-4 sm:px-6 py-3 sm:py-4">
            <slot />
          </div>

          <!-- 底部按钮（移动端撑满、等宽） -->
          <div
            class="shrink-0 flex gap-2 sm:gap-3 justify-end px-4 sm:px-6 py-3 sm:py-4 border-t border-gray-100"
          >
            <button
              class="flex-1 sm:flex-none py-2.5 px-4 rounded-xl font-medium transition border-2 border-purple-600 text-purple-600 hover:bg-purple-600 hover:text-white"
              :disabled="loading"
              @click="close"
            >
              取消
            </button>
            <button
              class="flex-1 sm:flex-none py-2.5 px-4 rounded-xl font-medium transition flex items-center justify-center gap-2 bg-purple-600 text-white hover:bg-purple-700 shadow-md disabled:opacity-50 disabled:cursor-not-allowed"
              :disabled="loading"
              @click="$emit('confirm')"
            >
              <span
                v-if="loading"
                class="inline-block w-4 h-4 border-2 border-white/40 border-t-white rounded-full animate-spin"
              />
              {{ confirmText }}
            </button>
          </div>
        </div>
      </div>
    </Transition>
  </Teleport>
</template>

<script setup lang="ts">
withDefaults(
  defineProps<{
    modelValue: boolean
    title: string
    width?: string
    confirmText?: string
    loading?: boolean
  }>(),
  {
    width: 'max-w-md',
    confirmText: '确认',
    loading: false,
  },
)

const emit = defineEmits<{ (e: 'update:modelValue', value: boolean): void; (e: 'confirm'): void }>()

const close = () => emit('update:modelValue', false)
</script>

<style scoped>
.modal-fade-enter-active,
.modal-fade-leave-active {
  transition: opacity 0.2s ease;
}
.modal-fade-enter-from,
.modal-fade-leave-to {
  opacity: 0;
}

.animate-fade-in {
  animation: fadeIn 0.22s ease-out;
}
@keyframes fadeIn {
  from {
    opacity: 0;
    transform: translateY(8px) scale(0.98);
  }
  to {
    opacity: 1;
    transform: translateY(0) scale(1);
  }
}

/* 防止 iOS 输入聚焦时缩放 */
:deep(input),
:deep(textarea),
:deep(select) {
  font-size: 16px;
}
@media (min-width: 640px) {
  :deep(input),
  :deep(textarea),
  :deep(select) {
    font-size: 14px;
  }
}
</style>

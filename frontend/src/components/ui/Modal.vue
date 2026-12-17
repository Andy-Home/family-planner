<template>
  <Teleport to="body">
    <div
      v-if="modelValue"
      class="fixed inset-0 z-50 flex items-center justify-center bg-black/50 backdrop-blur-sm p-4"
      role="dialog"
      aria-modal="true"
      @click.self="close"
    >
      <div
        class="bg-white rounded-2xl shadow-2xl w-full max-h-[90vh] overflow-y-auto p-6 animate-fade-in"
        :class="width"
      >
        <div class="flex justify-between items-center mb-4">
          <h2 class="text-xl font-bold">
            {{ title }}
          </h2>
          <button class="text-gray-400 hover:text-gray-600 text-2xl leading-none" @click="close">
            &times;
          </button>
        </div>
        <slot />
        <div class="flex justify-end gap-3 mt-6">
          <button
            class="py-2 px-4 rounded-xl font-medium transition border-2 border-purple-600 text-purple-600 hover:bg-purple-600 hover:text-white"
            @click="close"
          >
            取消
          </button>
          <button
            class="py-2 px-4 rounded-xl font-medium transition flex items-center justify-center gap-2 bg-purple-600 text-white hover:bg-purple-700 shadow-md"
            @click="$emit('confirm')"
          >
            确认
          </button>
        </div>
      </div>
    </div>
  </Teleport>
</template>

<script setup lang="ts">
withDefaults(
  defineProps<{
    modelValue: boolean
    title: string
    width?: string
  }>(),
  {
    width: 'max-w-md',
  },
)
const emit = defineEmits<{ (e: 'update:modelValue', value: boolean): void; (e: 'confirm'): void }>()

const close = () => emit('update:modelValue', false)
</script>

<style scoped>
.animate-fade-in {
  animation: fadeIn 0.2s ease-out;
}
@keyframes fadeIn {
  from {
    opacity: 0;
    transform: scale(0.95);
  }
  to {
    opacity: 1;
    transform: scale(1);
  }
}
</style>

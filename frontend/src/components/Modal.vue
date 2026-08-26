<template>
  <div v-if="modelValue" class="fixed inset-0 bg-gray-500 bg-opacity-50 flex items-center justify-center" @click.self="close">
    <div class="bg-white rounded-lg p-6 w-96 max-w-full">
      <h3 class="text-xl font-bold mb-4">{{ title }}</h3>
      <slot></slot>
      <div class="mt-4 flex justify-end gap-2">
        <button @click="close" class="px-4 py-2 border rounded hover:bg-gray-50">取消</button>
        <button @click="$emit('confirm')" class="px-4 py-2 bg-blue-500 text-white rounded hover:bg-blue-600">确认</button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
defineProps<{
  modelValue: boolean
  title: string
}>()

// 定义事件（只能调用一次）
const emit = defineEmits<{
  (e: 'update:modelValue', value: boolean): void
  (e: 'confirm'): void
}>()

const close = () => {
  emit('update:modelValue', false)
}
</script>
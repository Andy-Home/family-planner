<template>
  <Teleport to="body">
    <Transition name="slide">
      <div
        v-if="modelValue"
        class="fixed inset-0 z-[100] bg-black/20 flex justify-end"
        @click.self="$emit('update:modelValue', false)"
      >
        <div class="w-full sm:max-w-sm bg-white h-full shadow-2xl flex flex-col">
          <div
            class="p-4 lg:p-5 border-b border-gray-100 flex justify-between items-center bg-gray-50"
          >
            <h3 class="font-bold text-gray-800">流水详情</h3>
            <button
              class="text-gray-400 hover:text-gray-700"
              @click="$emit('update:modelValue', false)"
            >
              ✕
            </button>
          </div>

          <div v-if="tx" class="flex-1 overflow-y-auto p-4 lg:p-6 space-y-4 lg:space-y-6">
            <div class="text-center">
              <div
                :class="[
                  'text-2xl lg:text-3xl font-bold',
                  tx.Type === 'income' ? 'text-green-600' : 'text-gray-900',
                ]"
              >
                {{ tx.Type === 'income' ? '+' : '-' }} ¥{{ (tx.Amount / 100).toFixed(2) }}
              </div>
              <div class="text-sm text-gray-500 mt-2">{{ tx.Note || '无备注' }}</div>
              <div class="text-xs text-gray-400 mt-1">
                {{ new Date(tx.Date).toLocaleString() }}
              </div>
            </div>

            <div class="bg-gray-50 rounded-xl p-3 lg:p-4 space-y-2">
              <div class="flex justify-between text-sm">
                <span class="text-gray-500">所属账户</span>
                <span class="font-medium">{{ tx.Account?.Name || '未知' }}</span>
              </div>
              <div class="flex justify-between text-sm">
                <span class="text-gray-500">分类</span>
                <span class="font-medium">{{ tx.Category?.Name || '未分类' }}</span>
              </div>
            </div>
          </div>

          <div class="p-3 lg:p-4 border-t border-gray-100 flex gap-3 bg-white">
            <button
              class="flex-1 py-2 lg:py-2.5 rounded-xl bg-gray-100 text-gray-700 font-medium hover:bg-gray-200"
              @click="$emit('delete', tx)"
            >
              🗑️ 删除
            </button>
            <button
              class="flex-1 py-2 lg:py-2.5 rounded-xl bg-purple-50 text-purple-600 font-medium hover:bg-purple-100"
              @click="$emit('edit', tx)"
            >
              ✏️ 修改
            </button>
          </div>
        </div>
      </div>
    </Transition>
  </Teleport>
</template>

<script setup lang="ts">
defineProps<{
  modelValue: boolean
  tx: any | null
}>()

defineEmits<{
  (e: 'update:modelValue', v: boolean): void
  (e: 'delete', tx: any): void
  (e: 'edit', tx: any): void
}>()
</script>

<style scoped>
.slide-enter-active,
.slide-leave-active {
  transition:
    transform 0.3s ease,
    opacity 0.3s ease;
}
.slide-enter-from,
.slide-leave-to {
  transform: translateX(100%);
  opacity: 0;
}
</style>

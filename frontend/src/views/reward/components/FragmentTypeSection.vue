<template>
  <div class="bg-white rounded-2xl shadow-sm border border-gray-100 p-6">
    <div class="flex items-center justify-between mb-4">
      <h2 class="text-lg font-bold">💎 碎片类型</h2>
      <div class="flex gap-2">
        <button
          class="px-3 py-1.5 rounded-lg bg-purple-50 text-purple-600 text-sm font-medium hover:bg-purple-100"
          @click="emit('open-award')"
        >
          🎁 发放
        </button>
        <button
          class="px-4 py-2 rounded-xl bg-purple-600 text-white text-sm font-medium hover:bg-purple-700"
          @click="emit('open-modal')"
        >
          ➕ 新建碎片
        </button>
      </div>
    </div>
    <div v-if="types.length === 0" class="text-center py-6 text-gray-400 text-sm">暂无碎片类型</div>
    <div v-else class="space-y-2">
      <div
        v-for="t in types"
        :key="t.ID"
        class="flex items-center gap-3 p-3 border border-gray-100 rounded-xl"
      >
        <div
          class="w-10 h-10 rounded-full flex items-center justify-center overflow-hidden flex-shrink-0"
          :style="t.IconURL ? {} : { backgroundColor: (t.Color || '#7c3aed') + '20' }"
        >
          <RewardIcon :image-url="t.IconURL" :emoji="t.Icon" size="md" />
        </div>
        <div class="flex-1">
          <div class="font-medium">{{ t.Name }}</div>
        </div>
        <button
          class="text-xs text-purple-600 hover:text-purple-800 px-2"
          @click="emit('open-modal', t)"
        >
          ✏️
        </button>
        <button
          :disabled="deletingId === t.ID"
          class="text-xs text-red-500 hover:text-red-700 px-2 disabled:opacity-50"
          @click="handleDelete(t)"
        >
          {{ deletingId === t.ID ? '...' : '🗑️' }}
        </button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import RewardIcon from '@/components/business/RewardIcon.vue'
import { deleteFragmentType, type FragmentType } from '@/api/fragment'
import { toast } from '@/composables/useToast'

defineProps<{ types: FragmentType[] }>()
const emit = defineEmits<{
  (e: 'open-modal', t?: FragmentType): void
  (e: 'open-award'): void
  (e: 'changed'): void
}>()

const deletingId = ref<number | null>(null)

async function handleDelete(t: FragmentType) {
  if (deletingId.value !== null) return
  if (!confirm(`确定删除碎片类型「${t.Name}」吗？相关的碎片流水将保留。`)) return
  deletingId.value = t.ID
  try {
    await deleteFragmentType(t.ID)
    toast.success('已删除')
    emit('changed')
  } catch (e: any) {
    toast.error('删除失败：' + (e.message || '未知错误'))
  } finally {
    deletingId.value = null
  }
}
</script>

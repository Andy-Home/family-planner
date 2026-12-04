<template>
  <div class="bg-white rounded-2xl shadow-sm border border-gray-100 p-6">
    <h2 class="text-lg font-bold mb-3">🏆 积分设置</h2>
    <div class="flex items-center gap-3">
      <span class="text-sm text-gray-600">普通待办默认积分</span>
      <input
        v-model.number="localPoints"
        type="number"
        min="0"
        class="w-24 rounded-xl border-gray-200 p-2 text-sm text-center"
      />
      <button
        :disabled="submitting"
        class="px-4 py-2 rounded-xl bg-purple-600 text-white text-sm font-medium hover:bg-purple-700 disabled:opacity-50 disabled:cursor-not-allowed"
        @click="handleSave"
      >
        {{ submitting ? '保存中...' : '保存' }}
      </button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, watch } from 'vue'
import { updateFamilySettings } from '@/api/setting'
import { toast } from '@/composables/useToast'

const props = defineProps<{ defaultPoints: number }>()
const emit = defineEmits<{ (e: 'saved', value: number): void }>()

const localPoints = ref(props.defaultPoints)
const submitting = ref(false)

watch(
  () => props.defaultPoints,
  (v) => {
    localPoints.value = v
  },
)

async function handleSave() {
  if (submitting.value) return
  if (localPoints.value < 0) {
    toast.warning('积分不能为负数')
    return
  }
  submitting.value = true
  try {
    await updateFamilySettings({ DefaultPointsPerTodo: localPoints.value })
    toast.success('已保存')
    emit('saved', localPoints.value)
  } catch (e: any) {
    toast.error('保存失败：' + (e.message || '未知错误'))
  } finally {
    submitting.value = false
  }
}
</script>

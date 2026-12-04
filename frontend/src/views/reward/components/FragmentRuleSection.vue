<template>
  <div class="bg-white rounded-2xl shadow-sm border border-gray-100 p-6">
    <div class="flex items-center justify-between mb-4">
      <h2 class="text-lg font-bold">📜 碎片规则</h2>
      <button
        class="px-4 py-2 rounded-xl bg-purple-600 text-white text-sm font-medium hover:bg-purple-700"
        @click="emit('open-modal')"
      >
        ➕ 新建规则
      </button>
    </div>
    <div v-if="rules.length === 0" class="text-center py-6 text-gray-400 text-sm">
      暂无规则，配置后完成任务时会自动掉落碎片
    </div>
    <div v-else class="space-y-2">
      <div
        v-for="r in rules"
        :key="r.ID"
        class="flex items-center gap-3 p-3 border border-gray-100 rounded-xl"
      >
        <div class="flex-1 min-w-0">
          <div class="text-sm flex items-center gap-1.5 flex-wrap">
            <span class="font-medium">{{ getTemplateTitle(r.TodoTemplateID) }}</span>
            <span class="text-gray-400">→</span>
            <span class="inline-flex items-center gap-1 text-purple-600 font-semibold">
              <RewardIcon
                :image-url="getTypeById(r.FragmentTypeID)?.IconURL"
                :emoji="getTypeById(r.FragmentTypeID)?.Icon"
                size="xs"
              />
              <span>{{ getTypeName(r.FragmentTypeID) }}</span>
              <span class="text-gray-400 font-normal">×</span>
              <span>{{ r.AmountPerCompletion }}</span>
            </span>
          </div>
        </div>
        <button
          class="text-xs text-purple-600 hover:text-purple-800 px-2"
          @click="emit('open-modal', r)"
        >
          ✏️
        </button>
        <button
          :disabled="deletingId === r.ID"
          class="text-xs text-red-500 hover:text-red-700 px-2 disabled:opacity-50"
          @click="handleDelete(r)"
        >
          {{ deletingId === r.ID ? '...' : '🗑️' }}
        </button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import RewardIcon from '@/components/business/RewardIcon.vue'
import { deleteFragmentRule, type FragmentRule, type FragmentType } from '@/api/fragment'
import type { TodoTemplate } from '@/api/todo'
import { toast } from '@/composables/useToast'

const props = defineProps<{
  rules: FragmentRule[]
  types: FragmentType[]
  templates: TodoTemplate[]
}>()
const emit = defineEmits<{
  (e: 'open-modal', r?: FragmentRule): void
  (e: 'changed'): void
}>()

const deletingId = ref<number | null>(null)

function getTemplateTitle(id: number): string {
  return props.templates.find((t) => t.ID === id)?.Title || '未知模板'
}

function getTypeById(id: number): FragmentType | null {
  return props.types.find((t) => t.ID === id) || null
}

function getTypeName(id: number): string {
  return getTypeById(id)?.Name || '未知碎片'
}

async function handleDelete(r: FragmentRule) {
  if (deletingId.value !== null) return
  if (!confirm('确定删除该碎片规则吗？')) return
  deletingId.value = r.ID
  try {
    await deleteFragmentRule(r.ID)
    toast.success('已删除')
    emit('changed')
  } catch (e: any) {
    toast.error('删除失败：' + (e.message || '未知错误'))
  } finally {
    deletingId.value = null
  }
}
</script>

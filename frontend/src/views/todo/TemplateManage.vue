<template>
  <div class="w-full space-y-4">
    <div class="flex items-center gap-2 text-sm text-gray-500">
      <router-link to="/" class="hover:text-purple-600">🏠 首页</router-link>
      <span>/</span>
      <router-link to="/todos" class="hover:text-purple-600">📝 待办事项</router-link>
      <span>/</span>
      <span class="text-gray-700 font-medium">🔁 重复任务</span>
    </div>

    <div class="bg-white rounded-2xl shadow-sm border border-gray-100 p-6">
      <div class="flex items-center justify-between mb-4">
        <h2 class="text-xl font-bold">重复任务模板</h2>
      </div>

      <div v-if="templates.length === 0" class="text-center py-12 text-gray-400">
        <div class="text-4xl mb-2">🔁</div>
        <div>暂无重复任务</div>
        <div class="text-xs mt-2">在"新建待办"时选择"重复"即可创建</div>
      </div>

      <div v-else class="space-y-2">
        <div
          v-for="tpl in templates"
          :key="tpl.ID"
          :class="[
            'p-4 border rounded-xl transition',
            tpl.Active ? 'border-gray-100 hover:bg-purple-50/30' : 'border-gray-100 bg-gray-50 opacity-60',
          ]"
        >
          <div class="flex items-start gap-3">
            <div class="w-10 h-10 rounded-full bg-purple-100 text-purple-600 flex items-center justify-center text-lg flex-shrink-0">
              🔁
            </div>
            <div class="flex-1 min-w-0">
              <div class="flex items-center gap-2 flex-wrap">
                <span class="font-medium text-gray-800">{{ tpl.Title }}</span>
                <span class="text-xs px-2 py-0.5 rounded-full bg-purple-100 text-purple-600">
                  {{ getRepeatLabel(tpl.RepeatType, tpl.RepeatInterval) }}
                </span>
                <span v-if="!tpl.Active" class="text-xs px-2 py-0.5 rounded-full bg-gray-200 text-gray-500">
                  已暂停
                </span>
              </div>
              <div v-if="tpl.Description" class="text-xs text-gray-500 mt-1">{{ tpl.Description }}</div>
            </div>
            <div class="flex items-center gap-1 flex-shrink-0">
              <button
                @click="toggleActive(tpl)"
                :class="[
                  'px-2.5 py-1.5 rounded-lg text-xs font-medium transition',
                  tpl.Active ? 'text-orange-600 bg-orange-50 hover:bg-orange-100' : 'text-green-600 bg-green-50 hover:bg-green-100',
                ]"
              >
                {{ tpl.Active ? '⏸️ 暂停' : '▶️ 启用' }}
              </button>
              <button
                @click="handleDelete(tpl)"
                class="px-2.5 py-1.5 rounded-lg text-xs font-medium text-red-600 bg-red-50 hover:bg-red-100 transition"
              >
                🗑️
              </button>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { listTemplates, updateTemplate, deleteTemplate, type TodoTemplate } from '@/api/todo'
import { getRepeatLabel } from '@/utils/priority'
import { toast } from '@/composables/useToast'

const templates = ref<TodoTemplate[]>([])

async function load() {
  templates.value = await listTemplates()
}

async function toggleActive(tpl: TodoTemplate) {
  try {
    await updateTemplate(tpl.ID, { Active: !tpl.Active })
    await load()
  } catch (e: any) {
    toast.error('操作失败：' + (e.message || '未知错误'))
  }
}

async function handleDelete(tpl: TodoTemplate) {
  if (!confirm(`确定删除重复任务「${tpl.Title}」吗？\n未完成的实例会一起删除，已完成的历史记录会保留。`)) return
  try {
    await deleteTemplate(tpl.ID)
    await load()
  } catch (e: any) {
    toast.error('删除失败：' + (e.message || '未知错误'))
  }
}

onMounted(load)
</script>
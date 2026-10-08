<template>
  <div :class="[
    'group flex items-start gap-3 p-3 rounded-xl border transition cursor-pointer',
    todo.Completed
      ? 'bg-gray-50 border-gray-100 opacity-60'
      : 'bg-white border-gray-100 hover:border-purple-200 hover:shadow-sm',
  ]" @click="$emit('edit', todo)">
    <!-- 复选框 -->
    <button @click.stop="toggle" :class="[
      'flex-shrink-0 w-5 h-5 mt-0.5 rounded-md border-2 flex items-center justify-center transition',
      todo.Completed
        ? 'bg-green-500 border-green-500 text-white'
        : 'border-gray-300 hover:border-purple-400',
    ]">
      <span v-if="todo.Completed" class="text-xs">✓</span>
    </button>

    <!-- 优先级色条 -->
    <span class="flex-shrink-0 w-1 rounded-full self-stretch mt-0.5 mb-0.5"
      :style="{ backgroundColor: priority.color }"></span>

    <!-- 内容 -->
    <div class="flex-1 min-w-0">
      <div class="flex items-start justify-between gap-2">
        <div class="flex-1 min-w-0">
          <div :class="[
            'text-sm font-medium truncate',
            todo.Completed ? 'text-gray-400 line-through' : 'text-gray-800',
          ]">
            {{ todo.Title }}
          </div>

          <!-- 分类 + 标签 -->
          <div v-if="hasMeta" class="flex flex-wrap items-center gap-1.5 mt-1.5">
            <span v-if="todo.Category" class="inline-flex items-center gap-1 text-xs px-2 py-0.5 rounded-full" :style="{
              backgroundColor: (todo.Category.Color || '#7c3aed') + '15',
              color: todo.Category.Color || '#7c3aed',
            }">
              <span v-if="todo.Category.Icon">{{ todo.Category.Icon }}</span>
              {{ todo.Category.Name }}
            </span>

            <span v-for="tag in todo.Tags || []" :key="tag.ID" class="text-xs px-2 py-0.5 rounded-full" :style="{
              backgroundColor: (tag.Color || '#636e72') + '15',
              color: tag.Color || '#636e72',
            }">
              #{{ tag.Name }}
            </span>
          </div>
        </div>

        <!-- 右侧：优先级 + 日期 + 附件 + 删除 -->
        <div class="flex flex-col items-end gap-1 flex-shrink-0">
          <div class="flex items-center gap-1.5">
            <span :class="['text-xs font-medium px-1.5 py-0.5 rounded', priority.bgClass, priority.textClass]">
              {{ priority.name }}
            </span>
            <!-- 删除按钮（hover 显示） -->
            <button @click.stop="$emit('delete', todo)"
              class="text-xs text-gray-300 hover:text-red-500 transition opacity-0 group-hover:opacity-100" title="删除">
              🗑️
            </button>
          </div>
          <span v-if="todo.HasAttachment" class="text-xs text-gray-400" title="有附件">📎</span>
          <span v-if="todo.DueDate" :class="['text-xs', isOverdue ? 'text-red-500 font-medium' : 'text-gray-400']">
            {{ formatDueDate(todo.DueDate) }}
          </span>
        </div>
      </div>

      <!-- 承担人 -->
      <div v-if="showAssignee" class="mt-1.5 text-xs text-gray-400 flex items-center gap-1">
        <span>👤</span>
        <span>{{ assigneeName }}</span>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import type { Todo } from '@/api/todo'
import type { User } from '@/api/auth'
import { getPriorityInfo } from '@/utils/priority'

const props = defineProps<{
  todo: Todo
  currentUserId: number
  familyUsers?: User[]
}>()

const emit = defineEmits<{
  (e: 'edit', todo: Todo): void
  (e: 'toggle', todo: Todo): void
  (e: 'delete', todo: Todo): void
}>()

const priority = computed(() => getPriorityInfo(props.todo.Priority))

const hasMeta = computed(() => {
  return props.todo.Category || (props.todo.Tags && props.todo.Tags.length > 0)
})

const showAssignee = computed(() => {
  return props.todo.AssigneeID !== props.currentUserId
})

const assigneeName = computed(() => {
  const u = props.familyUsers?.find(u => u.ID === props.todo.AssigneeID)
  return u ? u.DisplayName : '未知'
})

const isOverdue = computed(() => {
  if (!props.todo.DueDate || props.todo.Completed) return false
  const due = new Date(props.todo.DueDate)
  const today = new Date()
  today.setHours(0, 0, 0, 0)
  return due < today
})

function formatDueDate(dateStr: string): string {
  const d = new Date(dateStr)
  const today = new Date()
  today.setHours(0, 0, 0, 0)
  const dOnly = new Date(d)
  dOnly.setHours(0, 0, 0, 0)

  const diffDays = Math.round((dOnly.getTime() - today.getTime()) / (1000 * 60 * 60 * 24))
  if (diffDays === 0) return '今天'
  if (diffDays === 1) return '明天'
  if (diffDays === -1) return '昨天'
  if (diffDays > 1 && diffDays <= 7) return `${diffDays}天后`
  if (diffDays < -1 && diffDays >= -7) return `${-diffDays}天前`

  return `${d.getMonth() + 1}/${d.getDate()}`
}

function toggle() {
  emit('toggle', props.todo)
}
</script>
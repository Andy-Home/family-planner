<template>
  <div class="mt-3 border-t border-dashed border-gray-200 pt-3">
    <div class="flex items-center justify-between mb-2">
      <button
        class="flex items-center gap-1.5 text-xs font-medium text-gray-500 hover:text-gray-700 transition"
        @click="expanded = !expanded"
      >
        <svg
          :class="['w-3 h-3 transition-transform text-gray-400', expanded ? 'rotate-90' : '']"
          fill="none"
          stroke="currentColor"
          viewBox="0 0 24 24"
        >
          <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 5l7 7-7 7" />
        </svg>
        {{ title }}（{{ totalCount }}）
      </button>

      <!-- 批量模式下的全选按钮 -->
      <button
        v-if="bulkMode && showSelectAll"
        class="text-[10px] bg-red-100 px-2 py-0.5 rounded text-red-600 hover:bg-red-200 transition font-medium"
        @click="$emit('select-all')"
      >
        全选
      </button>
    </div>

    <div v-if="expanded" class="space-y-3 mt-3">
      <div v-for="group in groups" :key="group.userId">
        <div class="text-xs text-gray-500 mb-1.5 ml-1 flex items-center gap-1">
          <span
            class="w-2 h-2 rounded-full inline-block mr-0.5"
            :style="{ backgroundColor: getChildColor(group.userId) }"
          />
          <span>👤 {{ group.userName }}</span>
          <span class="text-gray-300">·</span>
          <span>{{ group.todos.length }} 项</span>
        </div>
        <div class="space-y-1.5">
          <TodoItem
            v-for="todo in group.todos"
            :key="todo.ID"
            :todo="todo"
            :current-user-id="currentUserId"
            :family-users="familyUsers"
            :show-checkbox="bulkMode"
            :is-checked="selectedIds?.has(todo.ID)"
            @check="$emit('check', todo.ID)"
            @view="$emit('view', todo)"
            @edit="$emit('edit', todo)"
            @toggle="$emit('toggle', todo)"
            @delete="$emit('delete', todo)"
            @postpone="$emit('postpone', todo)"
            @abandon="$emit('abandon', todo)"
          />
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import TodoItem from './TodoItem.vue'
import { getChildColor } from '@/utils/childColor'
import type { Todo } from '@/api/todo'
import type { User } from '@/api/auth'

interface Group {
  userId: number
  userName: string
  todos: Todo[]
}

defineProps<{
  title: string
  groups: Group[]
  totalCount: number
  currentUserId: number
  familyUsers: User[]
  bulkMode?: boolean
  selectedIds?: Set<number>
  showSelectAll?: boolean
}>()

defineEmits<{
  (e: 'view', todo: Todo): void
  (e: 'edit', todo: Todo): void
  (e: 'toggle', todo: Todo): void
  (e: 'delete', todo: Todo): void
  (e: 'postpone', todo: Todo): void
  (e: 'abandon', todo: Todo): void
  (e: 'check', id: number): void
  (e: 'select-all'): void
}>()

const expanded = ref(true) // 默认展开，方便查看
</script>

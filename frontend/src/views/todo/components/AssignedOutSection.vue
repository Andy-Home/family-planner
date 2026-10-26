<template>
    <div class="border-t border-dashed border-gray-200 mt-3 pt-3">
        <!-- 折叠头 -->
        <button @click="open = !open"
            class="w-full flex items-center justify-between mb-2 hover:bg-gray-50 rounded-lg px-1 py-1 transition">
            <span class="text-xs text-gray-500 font-medium flex items-center gap-1">
                📤 {{ title }}
                <span class="text-gray-400">（{{ totalCount }}）</span>
            </span>
            <span class="text-xs text-gray-400">{{ open ? '▲ 收起' : '▼ 展开' }}</span>
        </button>

        <!-- 展开内容：按孩子分组 -->
        <div v-if="open" class="space-y-3">
            <div v-for="group in groups" :key="group.userId">
                <div class="flex items-center gap-2 mb-1.5">
                    <span class="w-2 h-2 rounded-full flex-shrink-0"
                        :style="{ backgroundColor: getChildColor(group.userId) }"></span>
                    <span class="text-xs font-medium text-gray-600">{{ group.userName }}</span>
                    <span class="text-xs text-gray-400">{{ group.todos.length }}</span>
                </div>
                <div class="space-y-1.5 ml-3">
                    <TodoItem v-for="todo in group.todos" :key="todo.ID" :todo="todo" :current-user-id="currentUserId"
                        :family-users="familyUsers" :hide-assignee="true" @view="$emit('view', todo)"
                        @edit="$emit('edit', todo)" @toggle="$emit('toggle', todo)" @delete="$emit('delete', todo)"
                        @postpone="$emit('postpone', todo)" @abandon="$emit('abandon', todo)" />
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
}>()

defineEmits<{
    (e: 'view', todo: Todo): void
    (e: 'edit', todo: Todo): void
    (e: 'toggle', todo: Todo): void
    (e: 'delete', todo: Todo): void
    (e: 'postpone', todo: Todo): void
    (e: 'abandon', todo: Todo): void
}>()

const open = ref(false)
</script>
<template>
    <div class="space-y-2">
        <div v-for="item in items" :key="item.ID"
            class="group flex items-center gap-3 p-3 rounded-xl border border-gray-100 transition hover:bg-gray-50"
            :class="{ 'opacity-60 bg-gray-50/50': item.Completed }">
            <!-- 复选框 -->
            <button @click.stop="$emit('toggle', item)" :class="[
                'flex-shrink-0 w-5 h-5 rounded-md border-2 flex items-center justify-center transition',
                item.Completed
                    ? 'bg-purple-500 border-purple-500 text-white'
                    : 'border-gray-300 hover:border-purple-400',
            ]">
                <span v-if="item.Completed" class="text-xs">✓</span>
            </button>

            <!-- 内容区 -->
            <div class="flex-1 min-w-0">
                <!-- 锻炼类子任务 -->
                <template v-if="getMeta(item).type === 'workout'">
                    <div class="text-sm font-medium flex items-center gap-1.5 flex-wrap">
                        <span :class="item.Completed ? 'line-through text-gray-400' : 'text-gray-800'">
                            {{ getMeta(item).exercise }}
                        </span>
                        <span class="text-xs px-1.5 py-0.5 rounded bg-purple-50 text-purple-600 font-semibold">
                            （{{ getLevelLabel(getMeta(item).level) }}）
                        </span>
                        <span
                            :class="['text-gray-600 font-normal', item.Completed ? 'line-through text-gray-400' : '']">
                            {{ getMeta(item).sets }}组 × {{ getMeta(item).reps }}{{ getMeta(item).unit === 'seconds' ?
                            '秒' : '个' }}
                        </span>
                        <span v-if="getMeta(item).modifier" class="text-xs text-orange-500 font-normal">
                            （{{ getMeta(item).modifier === 'left' ? '左侧' : '右侧' }}）
                        </span>
                    </div>
                </template>
                <!-- 普通文本子任务 -->
                <template v-else>
                    <span :class="['text-sm', item.Completed ? 'line-through text-gray-400' : 'text-gray-800']">
                        {{ item.Title }}
                    </span>
                </template>
            </div>
        </div>
    </div>
</template>

<script setup lang="ts">
import { getLevelLabel } from '@/utils/workout'
import type { TodoItem } from '@/api/todo'

defineProps<{ items: TodoItem[] }>()
defineEmits<{
    (e: 'toggle', item: TodoItem): void;
}>()

// 安全解析 Metadata
function getMeta(item: TodoItem): any {
    if (!item.Metadata) return {}
    try {
        return JSON.parse(item.Metadata)
    } catch {
        return {}
    }
}
</script>
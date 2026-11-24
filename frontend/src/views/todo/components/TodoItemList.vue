<template>
  <div class="space-y-2">
    <div
      v-for="item in items"
      :key="item.ID"
      :class="[
        'group flex items-center gap-3 p-3 rounded-xl border transition-all duration-200',
        item.Completed
          ? 'bg-gray-50 border-gray-100 opacity-60'
          : 'bg-white border-gray-200 hover:border-purple-300 hover:shadow-sm',
        isWarmup(item) ? 'bg-orange-50/30 border-orange-100 hover:border-orange-200' : '',
      ]"
    >
      <!-- 勾选框 -->
      <button
        class="flex-shrink-0 w-5 h-5 rounded border-2 flex items-center justify-center transition-colors"
        :class="
          item.Completed
            ? 'bg-purple-500 border-purple-500 text-white'
            : 'border-gray-300 group-hover:border-purple-400 bg-white'
        "
        @click="$emit('toggle', item)"
      >
        <svg
          v-if="item.Completed"
          class="w-3.5 h-3.5"
          fill="none"
          viewBox="0 0 24 24"
          stroke="currentColor"
        >
          <path
            stroke-linecap="round"
            stroke-linejoin="round"
            stroke-width="3"
            d="M5 13l4 4L19 7"
          />
        </svg>
      </button>

      <!-- 内容区 -->
      <div class="flex-1 min-w-0 flex items-center gap-3">
        <!-- ⬇️ 统一徽标宽度，避免正式组凹陷 -->
        <span
          v-if="isWarmup(item)"
          class="flex-shrink-0 w-[64px] text-center text-[10px] text-orange-600 bg-orange-100 px-1.5 py-1 rounded font-bold tracking-wider"
        >
          热身组
        </span>
        <span
          v-else-if="isWorkoutItem(item)"
          class="flex-shrink-0 w-[64px] text-center text-[10px] text-purple-600 bg-purple-50 px-1.5 py-1 rounded font-bold tracking-wider border border-purple-100"
        >
          正式组
        </span>

        <!-- 动作描述 -->
        <span
          :class="[
            'text-sm font-medium',
            item.Completed ? 'text-gray-400 line-through' : 'text-gray-800',
          ]"
        >
          {{ getDisplayTitle(item) }}
        </span>
      </div>

      <!-- 右侧状态 -->
      <div
        v-if="!item.Completed"
        class="flex-shrink-0 text-xs font-medium text-gray-400 bg-gray-50 px-2 py-1 rounded"
      >
        待完成
      </div>
      <div v-else class="flex-shrink-0 text-xs text-green-600 flex items-center gap-1">✓ 完成</div>
    </div>
  </div>
</template>

<script setup lang="ts">
import type { TodoItem } from '@/api/todo'

defineProps<{
  items: TodoItem[]
}>()

defineEmits<{
  (e: 'toggle', item: TodoItem): void
}>()

interface WorkoutMeta {
  type?: string
  exercise?: string
  level?: number
  sets?: number
  reps?: number
  unit?: string
  modifier?: string
  isWarmup?: boolean
}

function getMeta(item: TodoItem): WorkoutMeta | null {
  try {
    return JSON.parse(item.Metadata || '{}') as WorkoutMeta
  } catch {
    return null
  }
}

function isWarmup(item: TodoItem): boolean {
  return !!getMeta(item)?.isWarmup
}

function isWorkoutItem(item: TodoItem): boolean {
  const meta = getMeta(item)
  return meta?.type === 'workout'
}

// 优化显示格式，避免直接显示后端拼接的乱糟糟的字符串
function getDisplayTitle(item: TodoItem): string {
  if (!isWorkoutItem(item)) {
    return item.Title
  }

  const meta = getMeta(item)
  if (!meta) return item.Title

  const level = meta.level || 1
  const reps = meta.reps || 0
  const unit = meta.unit === 'seconds' ? '秒' : '个'

  let modifier = ''
  if (meta.modifier === 'left') modifier = ' (左)'
  if (meta.modifier === 'right') modifier = ' (右)'

  return `${meta.exercise} 等级${level} · ${reps}${unit}${modifier}`
}
</script>

<template>
  <div @click="$emit('click')"
    class="group border border-gray-100 rounded-2xl p-4 hover:border-purple-300 hover:shadow-md transition cursor-pointer bg-white relative">
    <!-- 顶部：孩子色点 + 课程名 + 状态 -->
    <div class="flex items-center justify-between mb-3">
      <div class="flex items-center gap-2 min-w-0">
        <span class="flex-shrink-0 w-2.5 h-2.5 rounded-full" :style="{ backgroundColor: childColor }"></span>
        <h3 class="text-base font-semibold text-gray-800 truncate">
          {{ course.CourseName }}
        </h3>
        <span class="text-xs text-gray-400 flex-shrink-0">· {{ course.ChildName }}</span>
      </div>
      <span :class="badgeClass" class="text-xs font-medium px-2 py-0.5 rounded-full flex-shrink-0">
        {{ badgeText }}
      </span>
    </div>

    <!-- 四项数据 -->
    <div class="grid grid-cols-2 sm:grid-cols-4 gap-3 text-sm mb-3">
      <div class="flex items-center gap-1.5">
        <span>✅</span>
        <span class="text-gray-500 text-xs">剩余</span>
        <span class="font-semibold" :style="{ color: remainingColor }">{{ remaining }}</span>
        <span class="text-gray-400 text-xs">节</span>
      </div>
      <div class="flex items-center gap-1.5">
        <span>📥</span>
        <span class="text-gray-500 text-xs">已购</span>
        <span class="font-semibold text-gray-800">{{ purchased }}</span>
        <span class="text-gray-400 text-xs">节</span>
      </div>
      <div class="flex items-center gap-1.5">
        <span>📝</span>
        <span class="text-gray-500 text-xs">已消</span>
        <span class="font-semibold text-gray-800">{{ consumed }}</span>
        <span class="text-gray-400 text-xs">节</span>
      </div>
      <div class="flex items-center gap-1.5">
        <span>💰</span>
        <span class="text-gray-500 text-xs">花费</span>
        <span class="font-semibold text-gray-800">¥{{ spent }}</span>
      </div>
    </div>

    <!-- 进度条 -->
    <div class="flex items-center gap-2">
      <div class="flex-1 h-2 bg-gray-100 rounded-full overflow-hidden">
        <div class="h-full rounded-full transition-all"
          :style="{ width: percent + '%', backgroundColor: progressColor }"></div>
      </div>
      <span class="text-xs text-gray-500 font-medium min-w-[36px] text-right">{{ percent }}%</span>
    </div>

    <!-- 删除按钮 -->
    <button @click.stop="$emit('delete')"
      class="absolute top-3 right-3 text-gray-300 hover:text-red-500 transition text-sm opacity-0 group-hover:opacity-100">
      🗑️
    </button>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import type { Course } from '@/types/course'
import { getChildColor } from '@/utils/childColor'

const props = defineProps<{ course: Course }>()
defineEmits<{ (e: 'click'): void; (e: 'delete'): void }>()

const remaining = computed(() => props.course.RemainingHours || 0)
const purchased = computed(() => props.course.TotalHours || 0)
const consumed = computed(
  () => (props.course.TotalHours || 0) - (props.course.RemainingHours || 0)
)
const spent = computed(() => props.course.TotalPrice || 0)

const percent = computed(() => {
  if (purchased.value === 0) return 0
  return Math.max(0, Math.min(100, Math.round((remaining.value / purchased.value) * 100)))
})

const childColor = computed(() => getChildColor(props.course.ChildUserID))

const progressColor = computed(() => {
  if (remaining.value <= 0) return '#ef4444'
  if (remaining.value <= 3) return '#f59e0b'
  return '#10b981'
})

const remainingColor = computed(() => {
  if (remaining.value <= 0) return '#ef4444'
  if (remaining.value <= 3) return '#f59e0b'
  return '#10b981'
})

const badgeClass = computed(() => {
  if (remaining.value <= 0) return 'bg-red-100 text-red-600'
  if (remaining.value <= 3) return 'bg-orange-100 text-orange-600'
  return 'bg-green-100 text-green-600'
})

const badgeText = computed(() => {
  if (remaining.value <= 0) return '已用完'
  if (remaining.value <= 3) return '剩余不足'
  return '正常'
})
</script>
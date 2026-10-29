<template>
  <div
    class="group border border-gray-100 rounded-2xl p-4 hover:border-purple-300 hover:shadow-md transition cursor-pointer bg-white relative"
    @click="$emit('click')"
  >
    <!-- 顶部 -->
    <div class="flex items-center justify-between mb-3">
      <div class="flex items-center gap-2 min-w-0">
        <span
          class="w-2.5 h-2.5 rounded-full flex-shrink-0"
          :style="{ backgroundColor: childColor }"
        />
        <h3 class="text-base font-semibold text-gray-800 truncate">
          {{ course.CourseName }}
        </h3>
        <span class="text-xs text-gray-400 flex-shrink-0">· {{ course.ChildName }}</span>
      </div>
      <span
        :class="badgeClass"
        class="text-xs font-medium px-2 py-0.5 rounded-full flex-shrink-0"
      >
        {{ badgeText }}
      </span>
    </div>

    <!-- 课时卡：四项数据 -->
    <template v-if="course.CourseType === 'hourly'">
      <div class="grid grid-cols-2 sm:grid-cols-4 gap-3 text-sm mb-3">
        <div class="flex items-center gap-1.5">
          <span>✅</span>
          <span class="text-gray-500 text-xs">剩余</span>
          <span
            class="font-semibold"
            :style="{ color: remainingColor }"
          >{{ remaining }}</span>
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
      <div class="flex items-center gap-2">
        <div class="flex-1 h-2 bg-gray-100 rounded-full overflow-hidden">
          <div
            class="h-full rounded-full"
            :style="{ width: percent + '%', backgroundColor: progressColor }"
          />
        </div>
        <span class="text-xs text-gray-500 font-medium min-w-[36px] text-right">{{ percent }}%</span>
      </div>
    </template>

    <!-- 周期卡：有效期 + 打卡次数 -->
    <template v-else>
      <div class="grid grid-cols-2 gap-3 text-sm mb-3">
        <div class="flex items-center gap-1.5">
          <span>📅</span>
          <span class="text-gray-500 text-xs">剩余</span>
          <span
            class="font-semibold"
            :style="{ color: remainingColor }"
          >{{
            stats.RemainingDays
          }}</span>
          <span class="text-gray-400 text-xs">天</span>
        </div>
        <div class="flex items-center gap-1.5">
          <span>👣</span>
          <span class="text-gray-500 text-xs">已打卡</span>
          <span class="font-semibold text-gray-800">{{ stats.TotalVisits }}</span>
          <span class="text-gray-400 text-xs">次</span>
        </div>
      </div>
      <div class="flex items-center gap-2">
        <div class="flex-1 h-2 bg-gray-100 rounded-full overflow-hidden">
          <div
            class="h-full rounded-full"
            :style="{ width: stats.ProgressPct + '%', backgroundColor: progressColor }"
          />
        </div>
        <span class="text-xs text-gray-500 font-medium min-w-[36px] text-right">{{ Math.round(stats.ProgressPct) }}%</span>
      </div>
      <div class="text-xs text-gray-400 mt-1.5">
        {{ formatPeriod }}
      </div>
    </template>

    <button
      class="absolute top-3 right-3 text-gray-300 hover:text-red-500 transition text-sm opacity-0 group-hover:opacity-100"
      @click.stop="$emit('delete')"
    >
      🗑️
    </button>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import type { Course } from '@/api/course'
import { getVisitStats } from '@/api/course'
import { getChildColor } from '@/utils/childColor'

const props = defineProps<{ course: Course }>()
defineEmits<{ (e: 'click'): void; (e: 'delete'): void }>()

const stats = ref({ TotalVisits: 0, TotalDays: 0, RemainingDays: 0, ProgressPct: 0 })

const remaining = computed(() => props.course.RemainingHours || 0)
const purchased = computed(() => props.course.TotalHours || 0)
const consumed = computed(() => (props.course.TotalHours || 0) - (props.course.RemainingHours || 0))
const spent = computed(() => props.course.TotalPrice || 0)

const percent = computed(() => {
  if (purchased.value === 0) return 0
  return Math.max(0, Math.min(100, Math.round((remaining.value / purchased.value) * 100)))
})

const childColor = computed(() => getChildColor(props.course.ChildUserID))

const progressColor = computed(() => {
  if (props.course.CourseType === 'period') {
    if (stats.value.RemainingDays <= 0) return '#ef4444'
    if (stats.value.RemainingDays <= 7) return '#f59e0b'
    return '#10b981'
  }
  if (remaining.value <= 0) return '#ef4444'
  if (remaining.value <= 3) return '#f59e0b'
  return '#10b981'
})

const remainingColor = computed(() => {
  if (props.course.CourseType === 'period') {
    if (stats.value.RemainingDays <= 0) return '#ef4444'
    if (stats.value.RemainingDays <= 7) return '#f59e0b'
    return '#10b981'
  }
  if (remaining.value <= 0) return '#ef4444'
  if (remaining.value <= 3) return '#f59e0b'
  return '#10b981'
})

const badgeClass = computed(() => {
  if (props.course.CourseType === 'period') {
    if (stats.value.RemainingDays <= 0) return 'bg-red-100 text-red-600'
    if (stats.value.RemainingDays <= 7) return 'bg-orange-100 text-orange-600'
    return 'bg-green-100 text-green-600'
  }
  if (remaining.value <= 0) return 'bg-red-100 text-red-600'
  if (remaining.value <= 3) return 'bg-orange-100 text-orange-600'
  return 'bg-green-100 text-green-600'
})

const badgeText = computed(() => {
  if (props.course.CourseType === 'period') {
    if (stats.value.RemainingDays <= 0) return '已过期'
    if (stats.value.RemainingDays <= 7) return '即将到期'
    return '有效'
  }
  if (remaining.value <= 0) return '已用完'
  if (remaining.value <= 3) return '剩余不足'
  return '正常'
})

const formatPeriod = computed(() => {
  if (!props.course.PeriodStart || !props.course.PeriodEnd) return ''
  const start = new Date(props.course.PeriodStart).toLocaleDateString('zh-CN')
  const end = new Date(props.course.PeriodEnd).toLocaleDateString('zh-CN')
  return `${start} ~ ${end}`
})

onMounted(async () => {
  if (props.course.CourseType === 'period') {
    try {
      stats.value = await getVisitStats(props.course.ID)
    } catch {
      // 忽略
    }
  }
})
</script>

<template>
  <div @click="$emit('click')" class="border-2 border-gray-100 rounded-2xl p-4 hover:border-purple-300 hover:shadow-xl transition cursor-pointer bg-white relative group">
    <div class="flex justify-between items-start">
      <h3 class="text-lg font-bold text-gray-800">{{ course.CourseName }}</h3>
      <span :class="badgeClass" class="text-xs font-semibold px-3 py-1 rounded-full">
        {{ badgeText }}
      </span>
    </div>
    <div v-if="course.Teacher" class="text-sm text-gray-500 mt-1">👩‍🏫 {{ course.Teacher }}</div>
    <div class="grid grid-cols-2 sm:grid-cols-4 gap-2 mt-3 text-sm text-gray-600">
      <span>✅ 剩余 <strong class="text-gray-800" :style="{ color: remainingColor }">{{ remaining }}</strong> 节</span>
      <span>📥 已购 <strong class="text-gray-800">{{ purchased }}</strong> 节</span>
      <span>📝 已消 <strong class="text-gray-800">{{ consumed }}</strong> 节</span>
      <span>💰 花费 <strong class="text-gray-800">{{ formatPrice(spent) }}</strong></span>
    </div>
    <!-- 进度条 -->
    <div class="mt-3 flex items-center gap-2">
      <div class="flex-1 h-2.5 bg-gray-100 rounded-full overflow-hidden">
        <div class="h-full rounded-full transition-all" :style="{ width: percent + '%', background: percentColor }"></div>
      </div>
      <span class="text-xs text-gray-500 font-medium">{{ percent }}%</span>
    </div>
    <button @click.stop="$emit('delete')" class="absolute top-3 right-3 text-gray-300 hover:text-red-500 transition text-sm opacity-0 group-hover:opacity-100">🗑️</button>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import type { Course } from '@/types/course'

const props = defineProps<{ course: Course }>()
const emit = defineEmits<{ (e: 'click'): void; (e: 'delete'): void }>()

const remaining = computed(() => props.course.RemainingHours || 0)
const purchased = computed(() => props.course.TotalHours || 0)
const consumed = computed(() => (props.course.TotalHours || 0) - (props.course.RemainingHours || 0))
const spent = computed(() => props.course.TotalPrice || 0)
const percent = computed(() => {
  if (purchased.value === 0) return 0
  return Math.max(0, Math.round((remaining.value / purchased.value) * 100))
})
const percentColor = computed(() => {
  if (percent.value >= 50) return '#00b894'
  if (percent.value >= 20) return '#fdcb6e'
  return '#e17055'
})
const remainingColor = computed(() => {
  if (remaining.value <= 0) return '#e17055'
  if (remaining.value <= 5) return '#fdcb6e'
  return '#2d3436'
})
const badgeClass = computed(() => {
  if (remaining.value <= 0) return 'bg-red-100 text-red-700'
  if (remaining.value <= 5) return 'bg-yellow-100 text-yellow-700'
  return 'bg-green-100 text-green-700'
})
const badgeText = computed(() => {
  if (remaining.value <= 0) return '已用完'
  if (remaining.value <= 5) return '剩余不多'
  return '正常'
})

const formatPrice = (val: number) => '¥' + (val || 0).toFixed(0)
</script>
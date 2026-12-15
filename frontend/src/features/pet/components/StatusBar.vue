<template>
  <div class="flex items-center gap-2">
    <span class="text-sm w-6">{{ icon }}</span>
    <span class="text-xs text-gray-500 w-16">{{ label }}</span>
    <div class="flex-1 h-2 bg-gray-100 rounded-full overflow-hidden">
      <div
        class="h-full rounded-full transition-all duration-500"
        :class="colorClass"
        :style="{ width: Math.min(100, Math.max(0, value)) + '%' }"
      />
    </div>
    <span class="text-xs text-gray-600 w-12 text-right">{{ text || value + '%' }}</span>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'

const props = defineProps<{
  label: string
  value: number
  color: 'orange' | 'pink' | 'purple'
  icon: string
  text?: string
}>()

const colorClass = computed(
  () =>
    ({
      orange: 'bg-orange-400',
      pink: 'bg-pink-400',
      purple: 'bg-purple-400',
    })[props.color],
)
</script>

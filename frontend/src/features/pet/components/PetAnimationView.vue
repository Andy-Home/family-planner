<template>
  <div class="relative mx-auto" :style="{ width: size + 'px', height: size + 'px' }">
    <!-- 背景装饰 -->
    <img
      v-if="equippedBySlot('background')"
      :src="equippedBySlot('background')!.imageUrl"
      class="absolute inset-0 w-full h-full object-cover rounded-2xl"
      style="z-index: 0"
    />

    <!-- 宠物动画帧 -->
    <img
      v-if="currentImage"
      :src="currentImage"
      class="absolute inset-0 w-full h-full object-contain drop-shadow-lg select-none"
      :style="{ zIndex: 1 }"
    />
    <!-- 降级 emoji -->
    <div
      v-else
      class="w-full h-full flex items-center justify-center bg-gradient-to-br from-indigo-100 to-purple-200 rounded-full border-4 border-white shadow-xl"
      :style="{ zIndex: 1, fontSize: size * 0.5 + 'px' }"
    >
      {{ fallbackEmoji }}
    </div>

    <!-- 装饰叠加 -->
    <template v-for="eq in nonBackgroundEquipment" :key="eq.slot">
      <img
        :src="eq.imageUrl"
        class="absolute pointer-events-none object-contain select-none"
        :style="{ ...getSlotStyle(eq.slot), zIndex: 2 }"
      />
    </template>

    <!-- ⭐ 调试网格：5% 一格 -->
    <div v-if="debug" class="absolute inset-0 pointer-events-none" style="z-index: 999">
      <!-- 横线 -->
      <div
        v-for="i in 19"
        :key="'h' + i"
        class="absolute w-full border-t"
        :class="i % 2 === 0 ? 'border-red-400/60' : 'border-red-400/20'"
        :style="{ top: i * 5 + '%' }"
      />
      <!-- 竖线 -->
      <div
        v-for="i in 19"
        :key="'v' + i"
        class="absolute h-full border-l"
        :class="i % 2 === 0 ? 'border-blue-400/60' : 'border-blue-400/20'"
        :style="{ left: i * 5 + '%' }"
      />
      <!-- 中心十字线 -->
      <div class="absolute top-1/2 left-0 w-full border-t border-green-500/60" />
      <div class="absolute left-1/2 top-0 h-full border-l border-green-500/60" />
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import type { Equipment } from '../types'

const props = withDefaults(
  defineProps<{
    currentImage: string
    equipment?: Equipment[]
    slotPositions?: Record<string, Record<string, string | number>>
    fallbackEmoji?: string
    size?: number
    debug?: boolean
  }>(),
  {
    equipment: () => [],
    slotPositions: () => ({}),
    fallbackEmoji: '🐱',
    size: 240,
    debug: false,
  },
)

const nonBackgroundEquipment = computed(() =>
  props.equipment.filter((eq) => eq.slot !== 'background'),
)

function equippedBySlot(slot: string): Equipment | undefined {
  return props.equipment.find((eq) => eq.slot === slot)
}

function getSlotStyle(slot: string): Record<string, string | number> {
  return props.slotPositions[slot] || {}
}
</script>

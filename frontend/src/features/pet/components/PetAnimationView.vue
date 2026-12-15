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
      class="w-full h-full flex items-center justify-center text-8xl bg-gradient-to-br from-indigo-100 to-purple-200 rounded-full border-4 border-white shadow-xl"
      style="z-index: 1"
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
  }>(),
  {
    equipment: () => [],
    slotPositions: () => ({}),
    fallbackEmoji: '🐱',
    size: 240,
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

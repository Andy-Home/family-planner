<template>
  <div class="relative flex flex-col items-center justify-end" @click="emit('click')">
    <!-- 宠物本体（多图层） -->
    <div
      class="relative flex items-center justify-center cursor-pointer transition-all duration-300"
      :class="[
        sizeClass,
        {
          'scale-110': isBouncing,
          'scale-90 opacity-80': currentAction === 'sleep',
          'animate-shake': currentAction === 'angry',
        },
      ]"
    >
      <!-- 图层 0：背景装饰 -->
      <img
        v-if="equipmentBySlot('background')"
        :src="equipmentBySlot('background')!.imageUrl"
        class="absolute inset-0 w-full h-full object-cover rounded-full select-none pointer-events-none"
        style="z-index: 0"
      />

      <!-- 图层 1：宠物动画帧 -->
      <img
        v-if="isImageUrl(currentImage)"
        :src="currentImage"
        alt="pet"
        class="absolute inset-0 w-full h-full object-contain drop-shadow-lg select-none pointer-events-none transition-transform duration-300"
        :style="{
          transform: facing === 'left' ? 'scaleX(-1)' : 'scaleX(1)',
          zIndex: 1,
        }"
      />
      <!-- 降级：emoji -->
      <div
        v-else
        class="w-full h-full flex items-center justify-center bg-gradient-to-br from-indigo-100 to-purple-200 rounded-full border-4 border-white shadow-xl"
        :class="{
          'text-4xl': size === 'sm',
          'text-7xl': size === 'md',
          'text-9xl': size === 'lg',
        }"
        style="z-index: 1"
      >
        {{ currentAction === 'sleep' ? '💤' : fallbackEmoji }}
      </div>

      <!-- 图层 2：装备装饰（帽子/眼镜/围巾/手持） -->
      <template v-for="eq in nonBackgroundEquipment" :key="eq.slot">
        <img
          :src="eq.imageUrl"
          class="absolute pointer-events-none object-contain select-none"
          :style="{ ...getSlotStyle(eq.slot), zIndex: 2 }"
        />
      </template>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import type { Equipment } from '../types'

const props = withDefaults(
  defineProps<{
    isBouncing: boolean
    isSleeping: boolean
    mood: string
    showBubble: boolean
    bubbleText: string
    currentImage: string
    currentAction: string
    facing: 'left' | 'right'
    /** ⭐ 尺寸：桌宠 sm / 主页 md / 大屏 lg */
    size?: 'sm' | 'md' | 'lg'
    /** ⭐ 当前装备 */
    equipment?: Equipment[]
    /** ⭐ 槽位坐标（来自 species.slotPositions） */
    slotPositions?: Record<string, Record<string, string | number>>
    /** ⭐ 降级 emoji */
    fallbackEmoji?: string
  }>(),
  {
    size: 'sm',
    equipment: () => [],
    slotPositions: () => ({}),
    fallbackEmoji: '🐶',
  },
)

const emit = defineEmits<{
  (e: 'click'): void
}>()

const sizeClass = computed(
  () =>
    ({
      sm: 'w-24 h-24', // 96px
      md: 'w-48 h-48', // 192px
      lg: 'w-80 h-80', // 320px
    })[props.size],
)

const nonBackgroundEquipment = computed(() =>
  props.equipment.filter((eq) => eq.slot !== 'background'),
)

function equipmentBySlot(slot: string): Equipment | undefined {
  return props.equipment.find((eq) => eq.slot === slot)
}

function getSlotStyle(slot: string): Record<string, string | number> {
  return props.slotPositions[slot] || {}
}

function isImageUrl(s: string): boolean {
  return s.startsWith('http') || s.startsWith('/') || s.startsWith('data:')
}
</script>

<style scoped>
.fade-up-enter-active,
.fade-up-leave-active {
  transition: all 0.3s ease;
}

.fade-up-enter-from,
.fade-up-leave-to {
  opacity: 0;
  transform: translateY(10px);
}

@keyframes shake {
  0%,
  100% {
    transform: rotate(0deg);
  }

  25% {
    transform: rotate(5deg) scale(1.1);
  }

  75% {
    transform: rotate(-5deg) scale(1.1);
  }
}

.animate-shake {
  animation: shake 0.4s ease-in-out;
}
</style>

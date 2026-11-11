<!-- frontend/src/features/pet/PetModule.vue -->
<template>
  <div class="fixed bottom-30 right-30 z-[9999] flex flex-col items-end group">
    <!-- 信息面板 (Hover 时显示，或者通过点击展开) -->
    <!-- <div
      class="mb-2 bg-white/90 backdrop-blur-md px-3 py-2 rounded-xl shadow-lg border border-gray-100 text-xs text-gray-600 opacity-0 group-hover:opacity-100 transition-opacity duration-300 pointer-events-none">
      <div class="font-bold text-purple-600 mb-1 flex items-center justify-between">
        <span>{{ petStore.pet.name }}</span>
        <span class="ml-2 bg-purple-100 px-1.5 py-0.5 rounded">Lv.{{ petStore.pet.level }}</span>
      </div>
      <div class="w-32 h-1.5 bg-gray-200 rounded-full overflow-hidden">
        <div class="h-full bg-purple-500" :style="{ width: `${petStore.levelProgress}%` }"></div>
      </div>
      <div class="mt-1 text-[10px] text-gray-400">
        EXP: {{ petStore.pet.exp }} / {{ petStore.pet.maxExp }}
      </div>
    </div> -->

    <!-- 宠物本体 -->
    <div class="relative">
      <!-- 加个相对定位的容器 -->
      <PetAvatar
        :is-bouncing="isBouncing"
        :is-sleeping="petStore.isSleeping"
        :mood="petStore.pet.mood"
        :show-bubble="showBubble"
        :bubble-text="bubbleText"
        @click="interact"
      />
    </div>
  </div>
</template>

<script setup lang="ts">
import { usePetStore } from './stores/petStore'
import { usePetInteraction } from './composables/usePetInteraction'
import PetAvatar from './components/PetAvatar.vue'

const petStore = usePetStore()
const { isBouncing, showBubble, bubbleText, interact } = usePetInteraction()
</script>

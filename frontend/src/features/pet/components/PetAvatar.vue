<!-- frontend/src/features/pet/components/PetAvatar.vue -->
<template>
  <div class="relative flex flex-col items-center justify-end" @click="emit('click')">
    <!-- 气泡 -->
    <!-- <Transition name="fade-up">
      <div
        v-if="showBubble"
        class="absolute -top-16 bg-white px-3 py-1.5 rounded-2xl shadow-lg border border-gray-100 text-sm text-gray-700 whitespace-nowrap z-50"
      >
        {{ bubbleText }}
        <div
          class="absolute -bottom-1.5 left-1/2 -translate-x-1/2 w-3 h-3 bg-white border-b border-r border-gray-100 rotate-45"
        ></div>
      </div>
    </Transition> -->

    <!-- 宠物本体 -->
    <div
      class="relative w-24 h-24 flex items-center justify-center cursor-pointer transition-all duration-300"
      :class="{
        'scale-110': isBouncing,
        'scale-90 opacity-80': currentAction === 'sleep',
        'animate-shake': currentAction === 'angry',
      }"
    >
      <!-- 渲染序列帧图片 -->
      <img
        v-if="
          currentImage.startsWith('http') ||
          currentImage.startsWith('/') ||
          currentImage.startsWith('data:')
        "
        :src="currentImage"
        alt="pet"
        class="w-full h-full object-contain drop-shadow-lg select-none pointer-events-none transition-transform duration-300"
        :style="{ transform: facing === 'left' ? 'scaleX(-1)' : 'scaleX(1)' }"
      />
      <!-- 如果没有配置序列帧，作为降级方案显示 Emoji -->
      <div
        v-else
        class="w-full h-full flex items-center justify-center text-5xl bg-gradient-to-br from-indigo-100 to-purple-200 rounded-full border-4 border-white shadow-xl"
      >
        {{ currentAction === 'sleep' ? '💤' : '🐶' }}
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
defineProps<{
  isBouncing: boolean
  isSleeping: boolean
  mood: string
  showBubble: boolean
  bubbleText: string
  currentImage: string
  currentAction: string
  facing: 'left' | 'right'
}>()

const emit = defineEmits<{
  (e: 'click'): void
}>()
</script>

<style scoped>
/* 保持你的 fade-up 和 shake 动画 */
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

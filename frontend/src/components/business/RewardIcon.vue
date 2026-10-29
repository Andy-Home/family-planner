<template>
  <img
    v-if="imageUrl && !imgFailed"
    :src="imageUrl"
    :alt="alt"
    :class="['object-contain flex-shrink-0', sizeClass]"
    @error="imgFailed = true"
  >
  <span
    v-else
    :class="['flex items-center justify-center flex-shrink-0', sizeClass, emojiClass]"
  >
    {{ emoji || '💎' }}
  </span>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'

const props = withDefaults(
  defineProps<{
    imageUrl?: string
    emoji?: string
    alt?: string
    size?: 'xs' | 'sm' | 'md' | 'lg' | 'xl' | '2xl'
    emojiClass?: string
  }>(),
  {
    size: 'md',
    alt: '图标',
  },
)

const imgFailed = ref(false)

// 图片变化时重置失败标记
watch(
  () => props.imageUrl,
  () => {
    imgFailed.value = false
  },
)

const sizeClass = computed(() => {
  switch (props.size) {
    case 'xs':
      return 'w-4 h-4'
    case 'sm':
      return 'w-6 h-6'
    case 'lg':
      return 'w-12 h-12'
    case 'xl':
      return 'w-20 h-20'
    case '2xl':
      return 'w-24 h-24'
    default:
      return 'w-8 h-8'
  }
})
</script>

<!-- frontend/src/features/pet/PetModule.vue -->
<template>
  <div
    ref="petRef"
    class="fixed z-[9999] flex flex-col items-center touch-none select-none"
    :class="{ 'transition-all duration-300 ease-out': !isDragging }"
    :style="{ left: `${position.x}px`, top: `${position.y}px` }"
    @mousedown.prevent="startDrag"
    @touchstart.passive="startDrag"
  >
    <PetAvatar
      :is-bouncing="isBouncing"
      :is-sleeping="petStore.isSleeping"
      :mood="petStore.pet.mood"
      :show-bubble="showBubble"
      :bubble-text="bubbleText"
      @click="handleAvatarClick"
    />
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, onUnmounted, nextTick } from 'vue'
import { usePetStore } from './stores/petStore'
import { usePetInteraction } from './composables/usePetInteraction'
import PetAvatar from './components/PetAvatar.vue'

const petStore = usePetStore()
const { isBouncing, showBubble, bubbleText, interact } = usePetInteraction()

const petRef = ref<HTMLElement | null>(null)
const petRect = ref({ width: 80, height: 80 }) // 默认值，挂载后会更新
const EDGE_PADDING = 24 // 距离屏幕边缘的间距

// 统一使用绝对坐标
const position = ref({ x: 0, y: 0 })
const isDragging = ref(false)
const hasMoved = ref(false)
const dragStart = ref({ x: 0, y: 0 })

// 初始化位置
const initPosition = () => {
  // ⬇️ 核心修复 1：动态获取真实尺寸
  if (petRef.value) {
    petRect.value = {
      width: petRef.value.offsetWidth,
      height: petRef.value.offsetHeight,
    }
  }

  const saved = localStorage.getItem('pet_position')
  if (saved) {
    try {
      const parsed = JSON.parse(saved)
      // 验证保存的坐标是否在当前屏幕内
      if (parsed.x <= window.innerWidth && parsed.y <= window.innerHeight) {
        position.value = parsed
        return
      }
    } catch {
      /* ignore */
    }
  }

  // ⬇️ 核心修复 2：右下角初始位置计算
  position.value = {
    x: window.innerWidth - petRect.value.width - EDGE_PADDING,
    y: window.innerHeight - petRect.value.height - EDGE_PADDING,
  }
}

const getClientPos = (e: MouseEvent | TouchEvent) => {
  if ('touches' in e) {
    return { x: e.touches[0].clientX, y: e.touches[0].clientY }
  }
  return { x: (e as MouseEvent).clientX, y: (e as MouseEvent).clientY }
}

const startDrag = (e: MouseEvent | TouchEvent) => {
  // 记录按下时的起点和当前宠物的坐标
  const client = getClientPos(e)
  isDragging.value = true
  hasMoved.value = false
  dragStart.value = {
    x: client.x - position.value.x,
    y: client.y - position.value.y,
  }

  document.addEventListener('mousemove', onDrag)
  document.addEventListener('mouseup', stopDrag)
  document.addEventListener('touchmove', onDrag, { passive: false })
  document.addEventListener('touchend', stopDrag)
}

const onDrag = (e: MouseEvent | TouchEvent) => {
  if (!isDragging.value) return
  if ('touches' in e) e.preventDefault()

  const client = getClientPos(e)

  let newX = client.x - dragStart.value.x
  let newY = client.y - dragStart.value.y

  // 判断是否真的发生了位移（用于区分点击和拖拽）
  if (Math.abs(newX - position.value.x) > 3 || Math.abs(newY - position.value.y) > 3) {
    hasMoved.value = true
  }

  // 边界限制，防止拖出屏幕
  const maxX = window.innerWidth - petRect.value.width
  const maxY = window.innerHeight - petRect.value.height

  position.value = {
    x: Math.max(0, Math.min(newX, maxX)),
    y: Math.max(0, Math.min(newY, maxY)),
  }
}

const stopDrag = () => {
  if (!isDragging.value) return
  isDragging.value = false

  document.removeEventListener('mousemove', onDrag)
  document.removeEventListener('mouseup', stopDrag)
  document.removeEventListener('touchmove', onDrag)
  document.removeEventListener('touchend', stopDrag)

  // ⬇️ 把之前强制吸附的代码全部删除，只保留保存位置
  if (hasMoved.value) {
    // 保存当前位置到本地，刷新页面后依然在这个位置
    localStorage.setItem('pet_position', JSON.stringify(position.value))
  }
}

const handleAvatarClick = () => {
  if (!hasMoved.value) {
    interact()
  }
}

// 窗口大小改变时，重新校正位置
const handleResize = () => {
  const maxX = window.innerWidth - petRect.value.width
  const maxY = window.innerHeight - petRect.value.height
  position.value.x = Math.min(position.value.x, maxX)
  position.value.y = Math.min(position.value.y, maxY)
}

onMounted(() => {
  nextTick(() => {
    initPosition()
  })
  window.addEventListener('resize', handleResize)
})

onUnmounted(() => {
  stopDrag()
  window.removeEventListener('resize', handleResize)
})
</script>

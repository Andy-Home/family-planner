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
      :is-sleeping="currentAction === 'sleep'"
      :mood="petStore.pet.mood"
      :show-bubble="showBubble"
      :bubble-text="bubbleText"
      :current-image="currentImage"
      :current-action="currentAction"
      :facing="facing"
      :size="'sm'"
      :equipment="petStore.equipment"
      :slot-positions="parsedSlotPositions"
      :fallback-emoji="petStore.species?.FallbackEmoji || '🐶'"
      @click="handleAvatarClick"
    />
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, onUnmounted, nextTick, watch, computed } from 'vue'
import { usePetStore } from './stores/petStore'
import { usePetInteraction } from './composables/usePetInteraction'
import { usePetAnimation } from './composables/usePetAnimation'
import { usePetRoaming } from './composables/usePetRoaming'
import PetAvatar from './components/PetAvatar.vue'

const petStore = usePetStore()
// 原有的交互逻辑（气泡、加经验）
const { isBouncing, showBubble, bubbleText, interact } = usePetInteraction()
// 新增的动画状态机
const { currentAction, currentImage, playAction } = usePetAnimation()

// --- 拖拽与定位相关状态 ---
const petRef = ref<HTMLElement | null>(null)
// 宠物的真实尺寸，默认为 96x96 (w-24 h-24)
const petRect = ref({ width: 96, height: 96 })
const EDGE_PADDING = 24 // 距离屏幕边缘的最小间距

const position = ref({ x: 0, y: 0 }) // 绝对坐标
const isDragging = ref(false)
const hasMoved = ref(false)
const dragStart = ref({ x: 0, y: 0 })

const { isRoaming, facing, stopWalking, scheduleNextRoam } = usePetRoaming(
  () => position.value,
  (x, y) => {
    position.value.x = x
    position.value.y = y
  },
  { width: petRect.value.width, height: petRect.value.height },
  () => playAction('walk'),
  () => {
    playAction('idle')
    scheduleNextRoam()
  }, // 走完后，安排下一次
)

const parsedSlotPositions = computed<Record<string, Record<string, string | number>>>(() => {
  const raw = petStore.species?.SlotPositions
  if (!raw) return {}
  if (typeof raw === 'object') return raw // 已经是对象，直接用
  try {
    return JSON.parse(raw)
  } catch {
    return {}
  }
})
// ============ 1. 初始化与尺寸适配 ============

const initPosition = () => {
  // 动态获取实际 DOM 尺寸（防止 CSS 缩放或图片变大导致尺寸计算错误）
  if (petRef.value) {
    petRect.value = {
      width: petRef.value.offsetWidth,
      height: petRef.value.offsetHeight,
    }
  }

  // 尝试读取上次保存的位置
  const saved = localStorage.getItem('pet_position')
  if (saved) {
    try {
      const parsed = JSON.parse(saved)
      // 校验保存的位置是否在当前屏幕范围内（防止换了小显示器后宠物跑出屏幕）
      if (
        parsed.x <= window.innerWidth - petRect.value.width &&
        parsed.y <= window.innerHeight - petRect.value.height
      ) {
        position.value = parsed
        return
      }
    } catch (e) {
      console.warn('读取宠物位置失败', e)
    }
  }

  // 如果没有保存过，或者保存的位置不合法，默认放在右下角
  position.value = {
    x: window.innerWidth - petRect.value.width - EDGE_PADDING,
    y: window.innerHeight - petRect.value.height - EDGE_PADDING,
  }
}

// ============ 2. 拖拽事件处理 ============

const getClientPos = (e: MouseEvent | TouchEvent) => {
  if ('touches' in e) {
    return { x: e.touches[0].clientX, y: e.touches[0].clientY }
  }
  return { x: (e as MouseEvent).clientX, y: (e as MouseEvent).clientY }
}

const startDrag = (e: MouseEvent | TouchEvent) => {
  if (isRoaming.value) stopWalking()

  const client = getClientPos(e)
  isDragging.value = true
  hasMoved.value = false
  dragStart.value = {
    x: client.x - position.value.x,
    y: client.y - position.value.y,
  }

  // 绑定到 document 上防止鼠标移出宠物区域导致拖拽丢失
  document.addEventListener('mousemove', onDrag)
  document.addEventListener('mouseup', stopDrag)
  document.addEventListener('touchmove', onDrag, { passive: false })
  document.addEventListener('touchend', stopDrag)
}

const onDrag = (e: MouseEvent | TouchEvent) => {
  if (!isDragging.value) return
  if ('touches' in e) e.preventDefault() // 阻止移动端拖拽时页面滚动

  const client = getClientPos(e)
  let newX = client.x - dragStart.value.x
  let newY = client.y - dragStart.value.y

  // 判断是否发生了真实移动（位移 > 3px 算拖拽，否则算点击）
  if (Math.abs(newX - position.value.x) > 3 || Math.abs(newY - position.value.y) > 3) {
    hasMoved.value = true
  }

  // 边界碰撞检测（限制在屏幕内）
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

  // 如果发生了拖拽，保存当前位置到 localStorage
  if (hasMoved.value) {
    localStorage.setItem('pet_position', JSON.stringify(position.value))
  }
}

// ============ 3. 点击互动 ============

// 在 PetModule.vue 的 script setup 中
const handleAvatarClick = () => {
  if (hasMoved.value) return // 拖拽时不触发

  // 如果正在睡觉，叫醒它
  if (currentAction.value === 'sleep') {
    playAction('jump') // 惊醒跳跃
    interact()
    return
  }

  // 如果当前是待机，才触发随机动作
  if (currentAction.value === 'idle') {
    const actions = ['angry', 'eat', 'jump'] as const
    const randomAction = actions[Math.floor(Math.random() * actions.length)]
    playAction(randomAction)
    interact() // 触发气泡和经验增加
  }
}
// ============ 4. 生命周期 ============

const handleResize = () => {
  // 窗口缩放时重新计算边界，防止宠物被挤到屏幕外
  const maxX = window.innerWidth - petRect.value.width
  const maxY = window.innerHeight - petRect.value.height
  position.value.x = Math.min(position.value.x, maxX)
  position.value.y = Math.min(position.value.y, maxY)
}

watch(currentAction, (newVal) => {
  if (newVal === 'idle') {
    scheduleNextRoam()
  }
})

onMounted(async () => {
  await petStore.loadPet()
  // 必须用 nextTick 等待组件渲染完成，否则 offsetWidth 是 0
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

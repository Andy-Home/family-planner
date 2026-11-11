<template>
  <div class="relative flex flex-col items-center select-none" @click="onCanvasClick">
    <!-- 气泡 -->
    <Transition name="fade-up">
      <div
        v-if="showBubble"
        class="absolute bottom-full mb-2 bg-white px-3 py-1.5 rounded-2xl shadow-lg border border-gray-100 text-sm text-gray-700 whitespace-nowrap z-50 pointer-events-none"
      >
        {{ bubbleText }}
        <div
          class="absolute -bottom-1.5 left-1/2 -translate-x-1/2 w-3 h-3 bg-white border-b border-r border-gray-100 rotate-45"
        ></div>
      </div>
    </Transition>

    <div
      ref="canvasHost"
      class="w-[240px] h-[240px] cursor-pointer transition-opacity flex-shrink-0"
      :class="{ 'opacity-70 grayscale': isSleeping }"
    ></div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, onBeforeUnmount, watch } from 'vue'
import * as PIXI from 'pixi.js'
import type { PetMood } from '../types'

import bodyImg from '@/features/pet/assets/body.png'
import headImg from '@/features/pet/assets/head.png'
import armRImg from '@/features/pet/assets/arm-right.png'
import armLImg from '@/features/pet/assets/arm-left.png'
import legRImg from '@/features/pet/assets/leg-right.png'
import legLImg from '@/features/pet/assets/leg-left.png'

const props = defineProps<{
  isBouncing: boolean
  isSleeping: boolean
  mood: PetMood
  showBubble: boolean
  bubbleText: string
}>()

const emit = defineEmits<{
  (e: 'click'): void
}>()

const canvasHost = ref<HTMLElement | null>(null)
let app: PIXI.Application | null = null
let petContainer: PIXI.Container | null = null

let bodySprite: PIXI.Sprite
let headContainer: PIXI.Container
let armLContainer: PIXI.Container
let armRContainer: PIXI.Container

let isJumping = false
let dynamicScale = 1
let startY = 230

onMounted(async () => {
  if (!canvasHost.value) return

  app = new PIXI.Application()
  await app.init({ width: 240, height: 240, backgroundAlpha: 0, antialias: true })
  canvasHost.value.appendChild(app.canvas)

  petContainer = new PIXI.Container()
  app.stage.addChild(petContainer)

  try {
    await PIXI.Assets.load([bodyImg, headImg, armRImg, armLImg, legRImg, legLImg])

    const createSprite = (img: string) => {
      const s = PIXI.Sprite.from(img)
      s.anchor.set(0)
      return s
    }

    bodySprite = createSprite(bodyImg)
    const headSprite = createSprite(headImg)
    const armR = createSprite(armRImg)
    const armL = createSprite(armLImg)
    const legR = createSprite(legRImg)
    const legL = createSprite(legLImg)

    petContainer.addChild(legL, legR)
    petContainer.addChild(bodySprite)

    headContainer = new PIXI.Container()
    headContainer.addChild(headSprite)
    headContainer.pivot.set(512, 850)
    headContainer.position.set(512, 850)
    petContainer.addChild(headContainer)

    armLContainer = new PIXI.Container()
    armLContainer.addChild(armL)
    armLContainer.pivot.set(200, 1000)
    armLContainer.position.set(200, 1000)
    petContainer.addChild(armLContainer)

    armRContainer = new PIXI.Container()
    armRContainer.addChild(armR)
    armRContainer.pivot.set(820, 1000)
    armRContainer.position.set(820, 1000)
    petContainer.addChild(armRContainer)

    // 自动适配大小
    const bounds = petContainer.getLocalBounds()
    const maxAllowedHeight = 180 // 留出足够的空间给跳跃
    dynamicScale = maxAllowedHeight / bounds.height
    petContainer.scale.set(dynamicScale)

    petContainer.pivot.set(bounds.x + bounds.width / 2, bounds.y + bounds.height)
    petContainer.position.set(120, startY)
  } catch (error) {
    console.error('图片加载失败', error)
  }

  // --- 持续动画系统 ---
  let time = 0
  app.ticker.add(() => {
    time += 0.05

    // 呼吸（身体微浮）
    if (bodySprite) {
      bodySprite.y = Math.sin(time) * 5
      bodySprite.scale.y = 1 + Math.sin(time) * 0.015
    }

    // 摇头晃脑（幅度调小）
    if (headContainer) {
      headContainer.rotation = Math.sin(time * 0.5) * 0.03
      headContainer.y = 850 + Math.sin(time) * 5
    }

    // 手臂极其轻微的摆动（看起来像在呼吸）
    if (armLContainer && armRContainer) {
      armLContainer.rotation = Math.sin(time * 1.2) * 0.02
      armRContainer.rotation = Math.sin(time * 1.2 + Math.PI) * 0.02
    }
  })

  watch(
    () => props.isSleeping,
    (newVal) => {
      if (petContainer) petContainer.tint = newVal ? 0xaaaaaa : 0xffffff
    },
  )
})

onBeforeUnmount(() => {
  app?.destroy(true)
})

const onCanvasClick = () => {
  if (props.isSleeping) return
  emit('click')
  playJump()
}

// 极其轻微、自然的蹦一下
const playJump = () => {
  if (!petContainer || !app || isJumping) return
  isJumping = true

  let jumpTime = 0
  const jumpTicker = () => {
    jumpTime += 0.1

    // 跳跃高度从 40 降到 15，只是轻轻一蹦
    const jumpHeight = Math.sin(jumpTime) * 15
    petContainer!.y = startY - jumpHeight

    // 极度轻微的形变
    if (jumpTime > 0.1 && jumpTime < Math.PI - 0.1) {
      petContainer!.scale.y = dynamicScale * 1.02
    } else {
      petContainer!.scale.y = dynamicScale * 0.98
    }

    if (jumpTime >= Math.PI) {
      petContainer!.y = startY
      petContainer!.scale.set(dynamicScale)
      isJumping = false
      app!.ticker.remove(jumpTicker)
    }
  }
  app!.ticker.add(jumpTicker)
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
</style>

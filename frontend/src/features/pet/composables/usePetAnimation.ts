import { ref, onMounted, onUnmounted } from 'vue'
import { getPetActionsConfig } from '../assets/actions'
import type { PetAction, PetActionConfig } from '../types'

export function usePetAnimation() {
  const currentAction = ref<PetAction>('idle')
  const currentStep = ref(0)
  const currentImage = ref('')

  // ⬇️ 必须改为 setTimeout，因为每次间隔可能不同
  let frameTimer: ReturnType<typeof setTimeout> | null = null
  let actionTimer: ReturnType<typeof setTimeout> | null = null
  let configs: Record<PetAction, PetActionConfig> | null = null

  const loadConfigs = () => {
    if (!configs) configs = getPetActionsConfig()
    return configs
  }

  // 核心：递归调度下一帧
  const scheduleNextFrame = (cfg: PetActionConfig) => {
    const seq = cfg.sequence || cfg.frames.map((_, i) => i)

    // 如果当前序列已经播完
    if (currentStep.value >= seq.length) {
      if (cfg.loop) {
        currentStep.value = 0 // 从头循环
      } else {
        currentStep.value = seq.length - 1 // 非循环，停在最后一帧
        return // 不再往下调度
      }
    }

    // 1. 更新当前图片
    const frameIndex = seq[currentStep.value]
    currentImage.value = cfg.frames[frameIndex] || cfg.frames[0]

    // 2. 计算当前帧的停留时间
    let delay = cfg.frameSpeed
    if (cfg.frameSpeedOverrides && cfg.frameSpeedOverrides[frameIndex] !== undefined) {
      delay = cfg.frameSpeedOverrides[frameIndex]
    }

    // 3. 步进索引
    currentStep.value++

    // 4. 如果还需要继续（或者刚循环完），调度下一步
    if (cfg.loop || currentStep.value < seq.length) {
      frameTimer = setTimeout(() => scheduleNextFrame(cfg), delay)
    }
  }

  const playAction = (action: PetAction) => {
    const cfg = loadConfigs()[action]
    if (!cfg) return

    // 清理旧定时器
    if (frameTimer) clearTimeout(frameTimer)
    if (actionTimer) clearTimeout(actionTimer)

    // 设置新状态
    currentAction.value = action
    currentStep.value = 0

    // 启动动画调度
    scheduleNextFrame(cfg)

    // 启动总时长限制（到点回 idle）
    if (cfg.duration) {
      actionTimer = setTimeout(() => {
        stopAction()
      }, cfg.duration)
    } else if (!cfg.loop) {
      const seq = cfg.sequence || cfg.frames.map((_, i) => i)
      let totalTime = 0
      seq.forEach((frameIndex) => {
        totalTime += cfg.frameSpeedOverrides?.[frameIndex] ?? cfg.frameSpeed
      })

      // 延迟 totalTime 后切回 idle
      actionTimer = setTimeout(() => {
        stopAction()
      }, totalTime)
    }
  }

  const stopAction = () => {
    if (frameTimer) clearTimeout(frameTimer)
    if (actionTimer) clearTimeout(actionTimer)
    playAction('idle')
  }

  onMounted(() => {
    Object.values(loadConfigs()).forEach((cfg) => {
      cfg.frames.forEach((src) => {
        const img = new Image()
        img.src = src
      })
    })
    playAction('idle')
  })

  onUnmounted(() => {
    if (frameTimer) clearTimeout(frameTimer)
    if (actionTimer) clearTimeout(actionTimer)
  })

  return {
    currentAction,
    currentImage,
    playAction,
    stopAction,
  }
}

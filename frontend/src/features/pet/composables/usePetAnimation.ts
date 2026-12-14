import { ref, onMounted, onUnmounted } from 'vue'
import { getPetActionsConfig } from '../assets/actions'
import type { PetAction, PetActionConfig } from '../types'

export function usePetAnimation() {
  const currentAction = ref<PetAction>('idle')
  const currentStep = ref(0)
  const currentImage = ref('')

  let frameTimer: ReturnType<typeof setTimeout> | null = null
  let actionTimer: ReturnType<typeof setTimeout> | null = null
  let configs: Record<PetAction, PetActionConfig> | null = null

  /**
   * ⭐ actionToken：每次 playAction 递增
   * 旧的递归链看到 token 不匹配就自动退出——避免“快速切换时旧链还在跑”
   */
  let actionToken = 0

  const loadConfigs = () => {
    if (!configs) configs = getPetActionsConfig()
    return configs
  }

  const scheduleNextFrame = (cfg: PetActionConfig, token: number) => {
    // ⭐ 过期调用，直接退出
    if (token !== actionToken) return

    const seq = cfg.sequence || cfg.frames.map((_, i) => i)

    if (currentStep.value >= seq.length) {
      if (cfg.loop) {
        currentStep.value = 0
      } else {
        currentStep.value = seq.length - 1
        return
      }
    }

    const frameIndex = seq[currentStep.value]
    currentImage.value = cfg.frames[frameIndex] || cfg.frames[0]

    let delay = cfg.frameSpeed
    if (cfg.frameSpeedOverrides && cfg.frameSpeedOverrides[frameIndex] !== undefined) {
      delay = cfg.frameSpeedOverrides[frameIndex]
    }

    currentStep.value++

    if (cfg.loop || currentStep.value < seq.length) {
      frameTimer = setTimeout(() => scheduleNextFrame(cfg, token), delay)
    }
  }

  const playAction = (action: PetAction) => {
    const cfg = loadConfigs()[action]
    if (!cfg) return

    if (frameTimer) clearTimeout(frameTimer)
    if (actionTimer) clearTimeout(actionTimer)

    // ⭐ 递增 token，让旧链失效
    actionToken++
    const myToken = actionToken

    currentAction.value = action
    currentStep.value = 0

    scheduleNextFrame(cfg, myToken)

    if (cfg.duration) {
      actionTimer = setTimeout(() => stopAction(), cfg.duration)
    } else if (!cfg.loop) {
      const seq = cfg.sequence || cfg.frames.map((_, i) => i)
      let totalTime = 0
      seq.forEach((frameIndex) => {
        totalTime += cfg.frameSpeedOverrides?.[frameIndex] ?? cfg.frameSpeed
      })
      actionTimer = setTimeout(() => stopAction(), totalTime)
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
    actionToken++ // ⭐ 卸载时也让所有链失效
  })

  return {
    currentAction,
    currentImage,
    playAction,
    stopAction,
  }
}

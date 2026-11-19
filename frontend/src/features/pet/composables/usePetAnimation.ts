import { ref, computed, onMounted, onUnmounted } from 'vue'

const modules = import.meta.glob('../assets/sprites/**/*.png', { eager: true })

function getFrames(action: string): string[] {
  const prefix = `../assets/sprites/${action}/`
  return Object.keys(modules)
    .filter((key) => key.startsWith(prefix))
    .sort((a, b) => {
      const numA = parseInt(a.match(/\d+/)?.[0] || '0')
      const numB = parseInt(b.match(/\d+/)?.[0] || '0')
      return numA - numB
    })
    .map((key) => (modules[key] as any).default)
}

export type PetAction = 'idle' | 'eat' | 'angry' | 'jump' | 'sleep' | 'walk'

export function usePetAnimation() {
  const currentAction = ref<PetAction>('idle')
  const currentFrame = ref(0)

  let frameTimer: ReturnType<typeof setInterval> | null = null
  let actionTimer: ReturnType<typeof setTimeout> | null = null

  const actionsMap: Record<PetAction, string[]> = {
    idle: getFrames('idle'),
    eat: getFrames('eat'),
    sleep: getFrames('sleep'),
    walk: getFrames('walk'),
    jump: getFrames('jump'),
    angry: getFrames('angry'),
  }

  onMounted(() => {
    Object.values(actionsMap)
      .flat()
      .forEach((src) => {
        const img = new Image()
        img.src = src
      })
  })

  const currentImage = computed(() => {
    const frames = actionsMap[currentAction.value]
    if (!frames || frames.length === 0) return '🐶'
    return frames[currentFrame.value % frames.length]
  })

  const actionConfigs: Record<PetAction, { speed: number; loop: boolean; duration?: number }> = {
    // ⬇️ 加快 idle 的帧率（如果是序列帧）
    idle: { speed: 1000, loop: true },
    eat: { speed: 100, loop: true, duration: 4000 },
    walk: { speed: 150, loop: true },
    jump: { speed: 1000, loop: false, duration: 10000 },
    angry: { speed: 100, loop: false, duration: 3000 },
    sleep: { speed: 200, loop: false },
  }

  // 核心：把切换动作的逻辑抽离成一个内部方法
  const executeAction = (action: PetAction) => {
    if (frameTimer) clearInterval(frameTimer)
    if (actionTimer) clearTimeout(actionTimer)

    const frames = actionsMap[action]
    if (!frames || frames.length === 0) return

    currentAction.value = action
    currentFrame.value = 0

    const config = actionConfigs[action]

    // 启动帧动画
    if (frames.length > 1) {
      frameTimer = setInterval(() => {
        currentFrame.value++

        // 非循环动作，播到最后一张停住
        if (!config.loop && currentFrame.value >= frames.length - 1) {
          currentFrame.value = frames.length - 1
          clearInterval(frameTimer!)
        }
      }, config.speed)
    }

    // 设置持续时间，到点回 IDLE
    if (config.duration) {
      actionTimer = setTimeout(() => {
        executeAction('idle') // ⬅️ 递归调用自己，优雅地切回待机
      }, config.duration)
    }
  }

  // 暴露给外部的方法
  const playAction = (action: PetAction) => {
    if (currentAction.value === action) return
    executeAction(action)
  }

  const stopAction = () => {
    executeAction('idle')
  }

  // ⬇️ 关键：组件加载时，必须手动启动一次 idle 状态
  onMounted(() => {
    executeAction('idle')
  })

  onUnmounted(() => {
    if (frameTimer) clearInterval(frameTimer)
    if (actionTimer) clearTimeout(actionTimer)
  })

  return { currentAction, currentImage, playAction, stopAction }
}

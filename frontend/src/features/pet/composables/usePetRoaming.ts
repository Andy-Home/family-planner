import { ref, onUnmounted } from 'vue'

export function usePetRoaming(
  getCurrentPos: () => { x: number; y: number },
  setPosition: (x: number, y: number) => void,
  petSize: { width: number; height: number },
  onWalkStart: () => void,
  onWalkEnd: () => void,
) {
  const isRoaming = ref(false)
  const facing = ref<'left' | 'right'>('right')

  let roamTimer: ReturnType<typeof setTimeout> | null = null
  let animationFrameId: number | null = null

  // 停止行走
  const stopWalking = () => {
    isRoaming.value = false
    if (animationFrameId) cancelAnimationFrame(animationFrameId)
    onWalkEnd() // 通知外部动画结束
  }

  // 开始一段随机行走
  const startRandomWalk = () => {
    if (isRoaming.value) return
    isRoaming.value = true
    onWalkStart() // 通知外部播放 walk 动画

    const current = getCurrentPos()
    // 随机生成目标点（在屏幕安全范围内）
    const padding = 50
    const targetX = Math.max(
      padding,
      Math.min(window.innerWidth - petSize.width - padding, Math.random() * window.innerWidth),
    )
    const targetY = Math.max(
      padding,
      Math.min(window.innerHeight - petSize.height - padding, Math.random() * window.innerHeight),
    )

    // 判断朝向
    facing.value = targetX > current.x ? 'right' : 'left'

    // 移动速度（像素/毫秒），控制走路快慢
    const speed = 0.08
    const startTime = performance.now()
    const startX = current.x
    const startY = current.y

    const move = (now: number) => {
      if (!isRoaming.value) return

      const elapsed = now - startTime
      // 缓动函数：起步慢，中间快，最后慢
      const progress = Math.min(1, elapsed / (Math.abs(targetX - startX) / speed + 100))

      // 简单的线性插值 (Lerp)
      const newX = startX + (targetX - startX) * progress
      const newY = startY + (targetY - startY) * progress

      setPosition(newX, newY)

      if (progress < 1) {
        animationFrameId = requestAnimationFrame(move)
      } else {
        stopWalking()
      }
    }

    animationFrameId = requestAnimationFrame(move)
  }

  // 安排下一次闲逛
  const scheduleNextRoam = () => {
    if (roamTimer) clearTimeout(roamTimer)
    roamTimer = setTimeout(
      () => {
        // 如果没有被拖拽，就开始闲逛
        startRandomWalk()
      },
      Math.random() * 5000 + 5000,
    ) // 5-10秒后开始走动
  }

  onUnmounted(() => {
    if (roamTimer) clearTimeout(roamTimer)
    if (animationFrameId) cancelAnimationFrame(animationFrameId)
  })

  return { isRoaming, facing, startRandomWalk, stopWalking, scheduleNextRoam }
}

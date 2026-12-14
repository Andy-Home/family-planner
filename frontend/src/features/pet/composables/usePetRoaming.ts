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

  const stopWalking = () => {
    isRoaming.value = false
    if (animationFrameId) cancelAnimationFrame(animationFrameId)
    onWalkEnd()
  }

  const startRandomWalk = () => {
    if (isRoaming.value) return
    isRoaming.value = true
    onWalkStart()

    const current = getCurrentPos()
    const padding = 50
    const targetX = Math.max(
      padding,
      Math.min(window.innerWidth - petSize.width - padding, Math.random() * window.innerWidth),
    )
    const targetY = Math.max(
      padding,
      Math.min(window.innerHeight - petSize.height - padding, Math.random() * window.innerHeight),
    )

    facing.value = targetX > current.x ? 'right' : 'left'

    // ⭐ 欧几里得距离 + 统一速度
    const dx = targetX - current.x
    const dy = targetY - current.y
    const distance = Math.sqrt(dx * dx + dy * dy)

    // 速度：像素/毫秒——慢速闲逛
    const speed = 0.08
    const duration = distance / speed

    const startTime = performance.now()
    const startX = current.x
    const startY = current.y

    const move = (now: number) => {
      if (!isRoaming.value) return

      const elapsed = now - startTime
      const progress = Math.min(1, elapsed / duration)

      // 线性插值——X 和 Y 同步，宠物“直线走”
      const newX = startX + dx * progress
      const newY = startY + dy * progress

      setPosition(newX, newY)

      if (progress < 1) {
        animationFrameId = requestAnimationFrame(move)
      } else {
        stopWalking()
      }
    }

    animationFrameId = requestAnimationFrame(move)
  }

  const scheduleNextRoam = () => {
    if (roamTimer) clearTimeout(roamTimer)
    roamTimer = setTimeout(
      () => {
        startRandomWalk()
      },
      Math.random() * 5000 + 5000,
    )
  }

  onUnmounted(() => {
    if (roamTimer) clearTimeout(roamTimer)
    if (animationFrameId) cancelAnimationFrame(animationFrameId)
  })

  return { isRoaming, facing, startRandomWalk, stopWalking, scheduleNextRoam }
}

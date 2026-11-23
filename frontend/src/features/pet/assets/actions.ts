import type { PetAction, PetActionConfig } from '../types'

// 自动加载图片
const modules = import.meta.glob('./sprites/**/*.png', { eager: true })

function getFrames(action: PetAction): string[] {
  const prefix = `./sprites/${action}/`
  return Object.keys(modules)
    .filter((key) => key.startsWith(prefix))
    .sort((a, b) => {
      const numA = parseInt(a.match(/\d+/)?.[0] || '0')
      const numB = parseInt(b.match(/\d+/)?.[0] || '0')
      return numA - numB
    })
    .map((key) => (modules[key] as any).default)
}

// ⬇️ 核心：导出所有动作的独立配置
export const getPetActionsConfig = (): Record<PetAction, PetActionConfig> => {
  return {
    idle: {
      name: 'idle',
      frames: getFrames('idle'),
      frameSpeed: 120,
      frameSpeedOverrides: {
        3: 2000,
      },
      loop: true, // 呼吸循环
    },
    sleep: {
      name: 'sleep',
      frames: getFrames('sleep'),
      frameSpeed: 1000,
      loop: true,
    },
    walk: {
      name: 'walk',
      frames: getFrames('walk'),
      frameSpeed: 200,
      loop: true,
    },
    eat: {
      name: 'eat',
      frames: getFrames('eat'),
      frameSpeed: 100,
      loop: false,
      sequence: [0, 1, 2, 3, 4, 5, 6, 7, 8, 6, 7, 8, 6, 7, 8, 9],
      frameSpeedOverrides: {
        2: 100,
        3: 400,
        4: 400,
        6: 200,
        7: 200,
        8: 200,
        9: 400,
      },
    },
    jump: {
      name: 'jump',
      frames: getFrames('jump'),
      frameSpeed: 130,
      loop: false, // 播完一次就停住
      duration: 1500, // 停留 1.5 秒后回 idle
    },
    angry: {
      name: 'angry',
      frames: getFrames('angry'),
      frameSpeed: 60,
      frameSpeedOverrides: {
        0: 300,
        1: 300,
        2: 300,
      },
      loop: false,
      duration: 4000,
    },
  }
}

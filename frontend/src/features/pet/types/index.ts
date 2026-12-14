// frontend/src/features/pet/types/index.ts
export type PetMood = 'happy' | 'neutral' | 'sad'

export interface PetState {
  name: string
  level: number
  exp: number
  maxExp: number
  mood: PetMood
  lastInteractAt: string
}

export type PetAction = 'idle' | 'eat' | 'angry' | 'jump' | 'sleep' | 'walk'

export interface PetActionConfig {
  name: PetAction
  frames: string[] // 实际加载的图片路径
  sequence?: number[] // 自定义的播放序列
  frameSpeed: number // 默认每帧间隔 (ms)
  frameSpeedOverrides?: Record<number, number>
  loop?: boolean // 是否循环整个 sequence
  duration?: number // 动作总时长 (ms)
}

/** ⭐ 装备的装饰（简化版，给 PetAvatar 用） */
export interface Equipment {
  slot: string // 'hat' / 'glasses' / 'scarf' / 'handheld' / 'background'
  imageUrl: string // 装饰 PNG 的 URL
}

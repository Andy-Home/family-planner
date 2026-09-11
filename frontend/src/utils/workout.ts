export const EXERCISES = ['俯卧撑', '举腿', '引体向上', '深蹲', '桥', '倒立撑']

export const LEVELS = [
  { value: 1, label: '一' },
  { value: 2, label: '二' },
  { value: 3, label: '三' },
  { value: 4, label: '四' },
  { value: 5, label: '五' },
  { value: 6, label: '六' },
  { value: 7, label: '七' },
  { value: 8, label: '八' },
  { value: 9, label: '九' },
  { value: 10, label: '十' },
]

export const MODIFIERS = [
  { value: '', label: '标准' },
  { value: 'left', label: '左' },
  { value: 'right', label: '右' },
  { value: 'fast', label: '快' },
  { value: 'weak', label: '弱' },
]

export const LEVEL_WEIGHTS: Record<number, number> = {
  1: 1.0, 2: 1.5, 3: 2.5, 4: 4.0, 5: 6.0,
  6: 10.0, 7: 16.0, 8: 25.0, 9: 40.0, 10: 60.0,
}

export function calculateScore(level: number, sets: number, reps: number, modifier: string): number {
  const w = LEVEL_WEIGHTS[level] || 1
  let m = 1
  if (modifier === 'left' || modifier === 'right') m = 1.2
  else if (modifier === 'fast') m = 0.8
  else if (modifier === 'weak') m = 0.7
  return sets * reps * w * m
}

export function getLevelLabel(level: number): string {
  const found = LEVELS.find(l => l.value === level)
  return found ? found.label : String(level)
}
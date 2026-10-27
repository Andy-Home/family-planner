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

// 新权重表
export const LEVEL_WEIGHTS: Record<number, number> = {
  1: 1.0,
  2: 2.0,
  3: 4.0,
  4: 7.0,
  5: 12.0,
  6: 20.0,
  7: 33.0,
  8: 55.0,
  9: 90.0,
  10: 150.0,
}

export function calculateScore(
  level: number,
  sets: number,
  amount: number,
  unit: string,
  modifier: string,
): number {
  const w = LEVEL_WEIGHTS[level] || 1
  let m = 1
  if (modifier === 'left' || modifier === 'right') m = 1.2
  else if (modifier === 'fast') m = 0.8
  else if (modifier === 'weak') m = 0.7
  const effectiveReps = unit === 'seconds' ? amount / 6 : amount
  return sets * effectiveReps * w * m
}

export function getLevelLabel(level: number): string {
  const found = LEVELS.find((l) => l.value === level)
  return found ? found.label : String(level)
}

// 六艺各等级名称
export const LEVEL_NAMES: Record<string, Record<number, string>> = {
  俯卧撑: {
    1: '墙壁俯卧撑',
    2: '上斜俯卧撑',
    3: '膝盖俯卧撑',
    4: '半俯卧撑',
    5: '标准俯卧撑',
    6: '窄距俯卧撑',
    7: '偏重俯卧撑',
    8: '单臂半俯卧撑',
    9: '杠杆俯卧撑',
    10: '单臂俯卧撑',
  },
  举腿: {
    1: '坐姿屈膝',
    2: '平卧抬膝',
    3: '平卧屈举腿',
    4: '平卧蛙举腿',
    5: '平卧直举腿',
    6: '悬垂屈膝',
    7: '悬垂屈举腿',
    8: '悬垂蛙举腿',
    9: '悬垂半举腿',
    10: '悬垂直举腿',
  },
  引体向上: {
    1: '垂直引体',
    2: '水平引体',
    3: '折刀引体',
    4: '半引体',
    5: '标准引体',
    6: '窄距引体',
    7: '偏重引体',
    8: '单臂半引体',
    9: '单臂辅助引体',
    10: '单臂引体',
  },
  深蹲: {
    1: '肩倒立深蹲',
    2: '折刀深蹲',
    3: '支撑深蹲',
    4: '半深蹲',
    5: '标准深蹲',
    6: '窄距深蹲',
    7: '偏重深蹲',
    8: '单腿半深蹲',
    9: '单腿辅助深蹲',
    10: '单腿深蹲',
  },
  桥: {
    1: '短桥',
    2: '直桥',
    3: '高低桥',
    4: '顶桥',
    5: '半桥',
    6: '标准桥',
    7: '下行桥',
    8: '上行桥',
    9: '合桥',
    10: '铁板桥',
  },
  倒立撑: {
    1: '顶墙倒立',
    2: '乌鸦式',
    3: '靠墙倒立',
    4: '半倒立撑',
    5: '标准倒立撑',
    6: '窄距倒立撑',
    7: '偏重倒立撑',
    8: '单臂半倒立撑',
    9: '杠杆倒立撑',
    10: '单臂倒立撑',
  },
}

export function getLevelName(exercise: string, level: number): string {
  const map = LEVEL_NAMES[exercise]
  return map?.[level] || `（${getLevelLabel(level)}）`
}

// 六艺各等级中级标准（用于生成热身）
interface LevelStandard {
  level: number
  unit: 'reps' | 'seconds'
  medium: number
}

export const EXERCISE_STANDARDS: Record<string, LevelStandard[]> = {
  俯卧撑: [
    { level: 1, unit: 'reps', medium: 20 },
    { level: 2, unit: 'reps', medium: 20 },
    { level: 3, unit: 'reps', medium: 15 },
    { level: 4, unit: 'reps', medium: 12 },
    { level: 5, unit: 'reps', medium: 10 },
    { level: 6, unit: 'reps', medium: 10 },
    { level: 7, unit: 'reps', medium: 10 },
    { level: 8, unit: 'reps', medium: 8 },
    { level: 9, unit: 'reps', medium: 8 },
    { level: 10, unit: 'reps', medium: 8 },
  ],
  深蹲: [
    { level: 1, unit: 'reps', medium: 25 },
    { level: 2, unit: 'reps', medium: 20 },
    { level: 3, unit: 'reps', medium: 15 },
    { level: 4, unit: 'reps', medium: 35 },
    { level: 5, unit: 'reps', medium: 10 },
    { level: 6, unit: 'reps', medium: 10 },
    { level: 7, unit: 'reps', medium: 10 },
    { level: 8, unit: 'reps', medium: 10 },
    { level: 9, unit: 'reps', medium: 10 },
    { level: 10, unit: 'reps', medium: 10 },
  ],
  引体向上: [
    { level: 1, unit: 'reps', medium: 20 },
    { level: 2, unit: 'reps', medium: 20 },
    { level: 3, unit: 'reps', medium: 15 },
    { level: 4, unit: 'reps', medium: 11 },
    { level: 5, unit: 'reps', medium: 8 },
    { level: 6, unit: 'reps', medium: 8 },
    { level: 7, unit: 'reps', medium: 7 },
    { level: 8, unit: 'reps', medium: 6 },
    { level: 9, unit: 'reps', medium: 5 },
    { level: 10, unit: 'reps', medium: 3 },
  ],
  举腿: [
    { level: 1, unit: 'reps', medium: 25 },
    { level: 2, unit: 'reps', medium: 20 },
    { level: 3, unit: 'reps', medium: 15 },
    { level: 4, unit: 'reps', medium: 15 },
    { level: 5, unit: 'reps', medium: 10 },
    { level: 6, unit: 'reps', medium: 10 },
    { level: 7, unit: 'reps', medium: 10 },
    { level: 8, unit: 'reps', medium: 10 },
    { level: 9, unit: 'reps', medium: 10 },
    { level: 10, unit: 'reps', medium: 10 },
  ],
  桥: [
    { level: 1, unit: 'reps', medium: 25 },
    { level: 2, unit: 'reps', medium: 20 },
    { level: 3, unit: 'reps', medium: 15 },
    { level: 4, unit: 'reps', medium: 15 },
    { level: 5, unit: 'reps', medium: 15 },
    { level: 6, unit: 'reps', medium: 10 },
    { level: 7, unit: 'reps', medium: 6 },
    { level: 8, unit: 'reps', medium: 4 },
    { level: 9, unit: 'reps', medium: 3 },
    { level: 10, unit: 'reps', medium: 3 },
  ],
  倒立撑: [
    { level: 1, unit: 'seconds', medium: 60 },
    { level: 2, unit: 'seconds', medium: 30 },
    { level: 3, unit: 'seconds', medium: 60 },
    { level: 4, unit: 'reps', medium: 10 },
    { level: 5, unit: 'reps', medium: 10 },
    { level: 6, unit: 'reps', medium: 10 },
    { level: 7, unit: 'reps', medium: 10 },
    { level: 8, unit: 'reps', medium: 8 },
    { level: 9, unit: 'reps', medium: 8 },
    { level: 10, unit: 'reps', medium: 8 },
  ],
}

// 热身组数据
export interface WarmupSet {
  Level: number
  Sets: number
  Reps: number
  Unit: string
  Modifier: string
}

// 根据历史最高等级生成热身组
// 根据历史最高等级生成热身组
export function generateWarmupSets(exerciseName: string, maxLevel: number): WarmupSet[] {
  const standards = EXERCISE_STANDARDS[exerciseName]
  if (!standards) return []

  const result: WarmupSet[] = []
  const levels = [maxLevel - 2, maxLevel - 1].filter((l) => l >= 1 && l <= 10)

  for (const lv of levels) {
    const std = standards.find((s) => s.level === lv)
    if (!std) continue

    if (isUnilateral(exerciseName, lv)) {
      // 单侧动作生成左右两条
      result.push({
        Level: lv,
        Sets: 1,
        Reps: std.medium,
        Unit: std.unit,
        Modifier: 'left',
      })
      result.push({
        Level: lv,
        Sets: 1,
        Reps: std.medium,
        Unit: std.unit,
        Modifier: 'right',
      })
    } else {
      result.push({
        Level: lv,
        Sets: 1,
        Reps: std.medium,
        Unit: std.unit,
        Modifier: '',
      })
    }
  }
  return result
}

// 格式化热身描述
export function describeWarmup(exerciseName: string, maxLevel: number): string {
  const sets = generateWarmupSets(exerciseName, maxLevel)
  return (
    sets
      .map((s) => {
        const label = getLevelLabel(s.Level)
        const amount = s.Unit === 'seconds' ? `${s.Reps}秒` : `${s.Sets}×${s.Reps}`
        const mod = s.Modifier === 'left' ? '左' : s.Modifier === 'right' ? '右' : ''
        return mod ? `（${label}）${amount}（${mod}）` : `（${label}）${amount}`
      })
      .join(' + ') || '无'
  )
}

// 单侧动作集合：等级 ≥ 7 时生成左右两条
const UNILATERAL_EXERCISES = ['俯卧撑', '深蹲', '引体向上', '倒立撑']

export function isUnilateral(exerciseName: string, level: number): boolean {
  return UNILATERAL_EXERCISES.includes(exerciseName) && level >= 7
}

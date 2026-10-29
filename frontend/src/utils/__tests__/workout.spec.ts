import { describe, it, expect } from 'vitest'
import {
  calculateScore,
  getLevelLabel,
  getLevelName,
  generateWarmupSets,
  isUnilateral,
} from '@/utils/workout'

describe('calculateScore', () => {
  it('前后端算法一致性（与 Go 端 score_test 对齐）', () => {
    expect(calculateScore(1, 3, 10, 'reps', '')).toBe(30)
    expect(calculateScore(5, 2, 10, 'reps', 'left')).toBeCloseTo(288, 5)
    expect(calculateScore(1, 1, 60, 'seconds', 'fast')).toBeCloseTo(8, 5)
    expect(calculateScore(99, 1, 10, 'reps', '')).toBe(10)
    expect(calculateScore(3, 0, 0, 'reps', '')).toBe(0)
  })
})

describe('getLevelLabel', () => {
  it('1~10 返回中文数字', () => {
    expect(getLevelLabel(1)).toBe('一')
    expect(getLevelLabel(10)).toBe('十')
  })
  it('越界返回原数字', () => {
    expect(getLevelLabel(11)).toBe('11')
  })
})

describe('getLevelName', () => {
  it('已知动作返回专有名称', () => {
    expect(getLevelName('俯卧撑', 1)).toBe('墙壁俯卧撑')
    expect(getLevelName('俯卧撑', 10)).toBe('单臂俯卧撑')
  })
  it('未知动作返回兜底字符串', () => {
    expect(getLevelName('不存在的动作', 1)).toBe('（一）')
  })
})

describe('isUnilateral', () => {
  it('单侧动作等级≥7 为 true', () => {
    expect(isUnilateral('俯卧撑', 7)).toBe(true)
    expect(isUnilateral('俯卧撑', 6)).toBe(false)
    expect(isUnilateral('桥', 7)).toBe(false)
  })
})

describe('generateWarmupSets', () => {
  it('等级 5 生成等级 3、4 两组热身', () => {
    const sets = generateWarmupSets('俯卧撑', 5)
    expect(sets).toHaveLength(2)
    expect(sets[0].Level).toBe(3)
    expect(sets[1].Level).toBe(4)
  })

  it('等级 7 热身 5、6 都未到单侧，生成 2 组普通', () => {
    const sets = generateWarmupSets('俯卧撑', 7)
    expect(sets).toHaveLength(2)
    expect(sets.every((s) => s.Modifier === '')).toBe(true)
  })

  it('等级 8 热身 6 普通 + 7 单侧，生成 3 组', () => {
    const sets = generateWarmupSets('俯卧撑', 8)
    expect(sets).toHaveLength(3)
    // 等级 6 一组普通
    expect(sets.filter((s) => s.Level === 6 && s.Modifier === '')).toHaveLength(1)
    // 等级 7 左右各一组
    expect(sets.filter((s) => s.Level === 7 && s.Modifier === 'left')).toHaveLength(1)
    expect(sets.filter((s) => s.Level === 7 && s.Modifier === 'right')).toHaveLength(1)
  })

  it('等级 9 热身 7、8 都是单侧，生成 4 组', () => {
    const sets = generateWarmupSets('俯卧撑', 9)
    expect(sets).toHaveLength(4)
    expect(sets.filter((s) => s.Modifier === 'left')).toHaveLength(2)
    expect(sets.filter((s) => s.Modifier === 'right')).toHaveLength(2)
  })

  it('等级 1 无热身', () => {
    expect(generateWarmupSets('俯卧撑', 1)).toHaveLength(0)
  })

  it('未知动作返回空', () => {
    expect(generateWarmupSets('不存在的动作', 5)).toHaveLength(0)
  })
})

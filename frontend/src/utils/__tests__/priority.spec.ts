import { describe, it, expect } from 'vitest'
import { getPriorityInfo, PRIORITIES } from '@/utils/priority'

describe('getPriorityInfo', () => {
  it('返回正确的优先级对象', () => {
    expect(getPriorityInfo(0).name).toBe('不重要不紧急')
    expect(getPriorityInfo(3).name).toBe('重要且紧急')
    expect(getPriorityInfo(3).color).toBe('#ef4444')
  })

  it('传入越界或非法值时返回默认值（PRIORITIES[1]）', () => {
    // 原代码中兜底是 PRIORITIES[1]（紧急不重要）
    const fallback = PRIORITIES[1]
    expect(getPriorityInfo(99)).toEqual(fallback)
    expect(getPriorityInfo(-1)).toEqual(fallback)
  })
})

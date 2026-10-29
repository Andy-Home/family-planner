import { describe, it, expect } from 'vitest'
import { getChildColor } from '@/utils/childColor'

describe('getChildColor', () => {
  it('正常范围内的 ID 返回有效颜色', () => {
    expect(getChildColor(0)).toBe('#7c3aed')
    expect(getChildColor(1)).toBe('#ec4899')
    expect(getChildColor(7)).toBe('#8b5cf6')
  })

  it('超出数组长度的 ID 自动循环取模', () => {
    expect(getChildColor(8)).toBe(getChildColor(0))
    expect(getChildColor(100)).toBe(getChildColor(4)) // 100 % 8 = 4
  })
})

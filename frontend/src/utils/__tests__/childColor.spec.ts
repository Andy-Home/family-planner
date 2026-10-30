import { describe, it, expect } from 'vitest'
import { getChildColor } from '@/utils/childColor'

describe('getChildColor', () => {
  it('正常 ID 返回数组内对应颜色', () => {
    expect(getChildColor(0)).toBe('#7c3aed')
    expect(getChildColor(1)).toBe('#ec4899')
    expect(getChildColor(7)).toBe('#8b5cf6')
  })

  it('超出数组长度时取模循环，保证永远有颜色', () => {
    expect(getChildColor(8)).toBe(getChildColor(0))
    expect(getChildColor(100)).toBe(getChildColor(4))
  })
})

import { describe, it, expect, beforeEach, afterEach, vi } from 'vitest'
import {
  formatDateOnly,
  formatTime,
  formatRelativeDate,
  formatSmartTime,
  startOfDay,
  diffDays,
  isToday,
  isOverdue,
  getOverdueDays,
  addDays,
  toLocalDateString,
} from '@/utils/date'

// 所有依赖"当前时间"的测试，用 setSystemTime 固定到一个已知时间
const FIXED_NOW = new Date('2026-01-15T14:30:00') // 周四 14:30

beforeEach(() => {
  vi.useFakeTimers()
  vi.setSystemTime(FIXED_NOW)
})

afterEach(() => {
  vi.useRealTimers()
})

describe('formatDateOnly / formatTime', () => {
  it('格式化日期为 YYYY-MM-DD', () => {
    expect(formatDateOnly('2026-01-05')).toBe('2026-01-05')
    expect(formatDateOnly(new Date(2026, 0, 5))).toBe('2026-01-05')
  })

  it('格式化时间为 HH:mm', () => {
    expect(formatTime(new Date(2026, 0, 5, 9, 5))).toBe('09:05')
  })
})

describe('formatRelativeDate', () => {
  it('今天/明天/昨天', () => {
    expect(formatRelativeDate(FIXED_NOW)).toBe('今天')
    expect(formatRelativeDate(addDays(FIXED_NOW, 1))).toBe('明天')
    expect(formatRelativeDate(addDays(FIXED_NOW, -1))).toBe('昨天')
  })

  it('N 天后 / N 天前（1 < N ≤ 7）', () => {
    expect(formatRelativeDate(addDays(FIXED_NOW, 3))).toBe('3天后')
    expect(formatRelativeDate(addDays(FIXED_NOW, -3))).toBe('3天前')
  })

  it('7 天以上返回 M/D', () => {
    expect(formatRelativeDate(addDays(FIXED_NOW, 10))).toBe('1/25')
  })

  it('跨年返回完整日期', () => {
    expect(formatRelativeDate('2025-12-31')).toBe('2025-12-31')
  })
})

describe('formatSmartTime', () => {
  it('今天返回纯时间', () => {
    expect(formatSmartTime(FIXED_NOW)).toBe('14:30')
  })

  it('昨天带前缀', () => {
    expect(formatSmartTime(addDays(FIXED_NOW, -1))).toBe('昨天 14:30')
  })

  it('更早返回 M/D 时间', () => {
    expect(formatSmartTime(addDays(FIXED_NOW, -5))).toBe('1/10 14:30')
  })
})

describe('日期计算', () => {
  it('startOfDay 归零', () => {
    const d = startOfDay(new Date(2026, 0, 15, 14, 30, 59))
    expect(d.getHours()).toBe(0)
    expect(d.getMinutes()).toBe(0)
  })

  it('diffDays 按自然日', () => {
    expect(diffDays('2026-01-01', '2026-01-10')).toBe(9)
    expect(diffDays(new Date(2026, 0, 1, 23, 59), new Date(2026, 0, 2, 0, 1))).toBe(1)
  })
})

describe('判断', () => {
  it('isToday', () => {
    expect(isToday(FIXED_NOW)).toBe(true)
    expect(isToday(addDays(FIXED_NOW, 1))).toBe(false)
  })

  it('isOverdue 昨天是逾期', () => {
    expect(isOverdue(addDays(FIXED_NOW, -1))).toBe(true)
    expect(isOverdue(FIXED_NOW)).toBe(false)
    expect(isOverdue(null)).toBe(false)
  })

  it('getOverdueDays', () => {
    expect(getOverdueDays(addDays(FIXED_NOW, -3))).toBe(3)
    expect(getOverdueDays(FIXED_NOW)).toBe(0)
  })
})

describe('toLocalDateString', () => {
  it('不受时区跨日影响', () => {
    // 用当地时间 23:59 构造，避免 toISOString 跨日
    const d = new Date(2026, 0, 15, 23, 59)
    expect(toLocalDateString(d)).toBe('2026-01-15')
  })
})

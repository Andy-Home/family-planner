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

// 所有依赖"当前时间"的测试都把时间锁定到 2026-01-15（周四）14:30，
// 避免测试随真实日期漂移。
const FIXED_NOW = new Date('2026-01-15T14:30:00')

beforeEach(() => {
  vi.useFakeTimers()
  vi.setSystemTime(FIXED_NOW)
})

afterEach(() => {
  vi.useRealTimers()
})

describe('formatDateOnly / formatTime', () => {
  it('输出 YYYY-MM-DD 和 HH:mm，前导零补齐', () => {
    expect(formatDateOnly('2026-01-05')).toBe('2026-01-05')
    expect(formatDateOnly(new Date(2026, 0, 5))).toBe('2026-01-05')
    //'9:05 应补零成 09:05'
    expect(formatTime(new Date(2026, 0, 5, 9, 5))).toBe('09:05')
  })
})

describe('formatRelativeDate', () => {
  it('今天/明天/昨天用中文文案', () => {
    expect(formatRelativeDate(FIXED_NOW)).toBe('今天')
    expect(formatRelativeDate(addDays(FIXED_NOW, 1))).toBe('明天')
    expect(formatRelativeDate(addDays(FIXED_NOW, -1))).toBe('昨天')
  })

  it('1~7 天内用 N天后 / N天前', () => {
    expect(formatRelativeDate(addDays(FIXED_NOW, 3))).toBe('3天后')
    expect(formatRelativeDate(addDays(FIXED_NOW, -3))).toBe('3天前')
  })

  it('超过 7 天用 M/D 格式', () => {
    expect(formatRelativeDate(addDays(FIXED_NOW, 10))).toBe('1/25')
  })

  it('跨年时用完整日期，避免歧义', () => {
    expect(formatRelativeDate('2025-12-31')).toBe('2025-12-31')
  })
})

describe('formatSmartTime', () => {
  it('今天只显示时间', () => {
    expect(formatSmartTime(FIXED_NOW)).toBe('14:30')
  })

  it('昨天带"昨天"前缀', () => {
    expect(formatSmartTime(addDays(FIXED_NOW, -1))).toBe('昨天 14:30')
  })

  it('更早显示 M/D + 时间', () => {
    expect(formatSmartTime(addDays(FIXED_NOW, -5))).toBe('1/10 14:30')
  })
})

describe('日期计算', () => {
  it('startOfDay 归零时分秒', () => {
    const d = startOfDay(new Date(2026, 0, 15, 14, 30, 59))
    expect(d.getHours()).toBe(0)
    expect(d.getMinutes()).toBe(0)
  })

  it('diffDays 按自然日算，忽略时分秒', () => {
    expect(diffDays('2026-01-01', '2026-01-10')).toBe(9)
    // 23:59 → 次日 00:01 虽然只差 2 分钟，但按自然日算差 1 天
    expect(diffDays(new Date(2026, 0, 1, 23, 59), new Date(2026, 0, 2, 0, 1))).toBe(1)
  })
})

describe('时间判断', () => {
  it('isToday 忽略时分秒', () => {
    expect(isToday(FIXED_NOW)).toBe(true)
    expect(isToday(addDays(FIXED_NOW, 1))).toBe(false)
  })

  it('isOverdue 昨天算逾期，今天不算，null 不算', () => {
    expect(isOverdue(addDays(FIXED_NOW, -1))).toBe(true)
    expect(isOverdue(FIXED_NOW)).toBe(false)
    expect(isOverdue(null)).toBe(false)
  })

  it('getOverdueDays 返回逾期天数，未逾期返回 0', () => {
    expect(getOverdueDays(addDays(FIXED_NOW, -3))).toBe(3)
    expect(getOverdueDays(FIXED_NOW)).toBe(0)
  })
})

describe('toLocalDateString', () => {
  it('按本地时区输出日期，不使用 toISOString 避免跨日', () => {
    // 本地 23:59 若用 toISOString 可能变成次日，但本地格式化应仍是当天
    const d = new Date(2026, 0, 15, 23, 59)
    //必须按本地时区取日期
    expect(toLocalDateString(d)).toBe('2026-01-15')
  })
})

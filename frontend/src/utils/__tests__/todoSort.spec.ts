import { describe, it, expect, beforeEach, afterEach, vi } from 'vitest'
import type { Todo } from '@/api/todo'
import { sortByDue, sortTodos } from '@/utils/todoSort'

// 构造最小 Todo 对象，只覆盖排序相关的字段
const createTodo = (overrides: Partial<Todo>): Todo =>
  ({
    ID: Math.random(),
    Title: 'test',
    Completed: false,
    Abandoned: false,
    Priority: 0,
    DueDate: null,
    CompletedAt: null,
    AbandonedAt: null,
    CreatedAt: new Date().toISOString(),
    ...overrides,
  }) as Todo

describe('todoSort', () => {
  const FIXED_NOW = new Date('2026-01-15T10:00:00').getTime()

  beforeEach(() => {
    vi.useFakeTimers()
    vi.setSystemTime(FIXED_NOW)
  })

  afterEach(() => {
    vi.useRealTimers()
  })

  describe('sortByDue（未完成任务排序）', () => {
    it('有截止日期的排前，无截止日期的排后', () => {
      const a = createTodo({ DueDate: null })
      const b = createTodo({ DueDate: '2026-01-20T00:00:00' })
      //无日期应比有日期靠后
      expect(sortByDue(a, b)).toBeGreaterThan(0)
    })

    it('都有截止日期时按日期升序', () => {
      const a = createTodo({ DueDate: '2026-01-20T00:00:00' })
      const b = createTodo({ DueDate: '2026-01-18T00:00:00' })
      //1/20 晚于 1/18
      expect(sortByDue(a, b)).toBeGreaterThan(0)
    })

    it('同一天按优先级降序，忽略时分秒', () => {
      const a = createTodo({ DueDate: '2026-01-20T10:00:00', Priority: 1 })
      const b = createTodo({ DueDate: '2026-01-20T15:00:00', Priority: 3 })
      //同一天应比优先级，3 > 1
      expect(sortByDue(a, b)).toBeGreaterThan(0)
    })
  })

  describe('sortTodos（混合列表排序）', () => {
    it('未完成永远排在已完成/已放弃前面', () => {
      const done = createTodo({ Completed: true, CompletedAt: '2026-01-15T12:00:00' })
      const pending = createTodo({ Completed: false })
      const result = sortTodos([done, pending])
      expect(result[0]).toBe(pending)
      expect(result[1]).toBe(done)
    })

    it('已完成和已放弃混排，按处理时间降序', () => {
      const doneOld = createTodo({ Completed: true, CompletedAt: '2026-01-14T12:00:00' })
      const abandonNew = createTodo({ Abandoned: true, AbandonedAt: '2026-01-15T09:00:00' })
      const result = sortTodos([doneOld, abandonNew])
      //'1/15 晚于 1/14，应排前
      expect(result[0]).toBe(abandonNew)
      expect(result[1]).toBe(doneOld)
    })

    it('多个未完成按 sortByDue 排序（日期升序 → 优先级降序）', () => {
      const a = createTodo({ DueDate: '2026-01-25T00:00:00', Priority: 1 })
      const b = createTodo({ DueDate: '2026-01-20T00:00:00', Priority: 1 })
      const c = createTodo({ DueDate: '2026-01-20T00:00:00', Priority: 3 })
      const result = sortTodos([a, b, c])
      // 预期：c(1/20, P3) → b(1/20, P1) → a(1/25)
      expect(result[0]).toBe(c)
      expect(result[1]).toBe(b)
      expect(result[2]).toBe(a)
    })
  })
})

import { describe, it, expect, beforeEach, afterEach, vi } from 'vitest'
import type { Todo } from '@/api/todo'
import { sortByDue, sortTodos } from '@/utils/todoSort'

// 辅助函数：生成 Todo 对象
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

  describe('sortByDue (未完成任务)', () => {
    it('有 DueDate 的排前面，无 DueDate 的排后面', () => {
      const a = createTodo({ DueDate: null })
      const b = createTodo({ DueDate: '2026-01-20T00:00:00' })
      expect(sortByDue(a, b)).toBe(1) // a > b，所以 b 排前
    })

    it('都有 DueDate 时，按日期升序', () => {
      const a = createTodo({ DueDate: '2026-01-20T00:00:00' })
      const b = createTodo({ DueDate: '2026-01-18T00:00:00' })
      expect(sortByDue(a, b)).toBeGreaterThan(0) // a 晚于 b
    })

    it('同一天时，按优先级降序', () => {
      const a = createTodo({ DueDate: '2026-01-20T10:00:00', Priority: 1 })
      const b = createTodo({ DueDate: '2026-01-20T15:00:00', Priority: 3 })
      // 忽略时分秒，同一天，b 的优先级更高
      expect(sortByDue(a, b)).toBeGreaterThan(0)
    })
  })

  describe('sortTodos (混合排序)', () => {
    it('未完成永远在已完成/已放弃之前', () => {
      const done = createTodo({ Completed: true, CompletedAt: '2026-01-15T12:00:00' })
      const pending = createTodo({ Completed: false })

      const result = sortTodos([done, pending])
      expect(result[0]).toBe(pending)
      expect(result[1]).toBe(done)
    })

    it('已完成和已放弃的混排，按处理时间降序（最近的在前）', () => {
      const doneOld = createTodo({ Completed: true, CompletedAt: '2026-01-14T12:00:00' })
      const abandonNew = createTodo({ Abandoned: true, AbandonedAt: '2026-01-15T09:00:00' })

      const result = sortTodos([doneOld, abandonNew])
      expect(result[0]).toBe(abandonNew) // 1月15日 在 1月14日 之后
      expect(result[1]).toBe(doneOld)
    })

    it('多个未完成的待办，按 sortByDue 排序', () => {
      const a = createTodo({ DueDate: '2026-01-25T00:00:00', Priority: 1 })
      const b = createTodo({ DueDate: '2026-01-20T00:00:00', Priority: 1 })
      const c = createTodo({ DueDate: '2026-01-20T00:00:00', Priority: 3 })

      const result = sortTodos([a, b, c])
      // 预期顺序：c (1.20, P3) -> b (1.20, P1) -> a (1.25)
      expect(result[0]).toBe(c)
      expect(result[1]).toBe(b)
      expect(result[2]).toBe(a)
    })
  })
})

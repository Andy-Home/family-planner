import type { Todo } from '@/api/todo'
import { startOfDay } from '@/utils/date'

// ============ 工具 ============

/** 获取任务的处理时间（完成时间优先，其次放弃时间） */
export function getProcessedTime(t: Todo): number {
  if (t.Completed && t.CompletedAt) return new Date(t.CompletedAt).getTime()
  if (t.Abandoned && t.AbandonedAt) return new Date(t.AbandonedAt).getTime()
  return 0
}

// ============ 单维度排序函数 ============

/**
 * 未完成任务排序
 * 规则：DueDate 升序 → 同日期优先级降序 → 无日期排最后
 */
export function sortByDue(a: Todo, b: Todo): number {
  if (a.Completed !== b.Completed) return a.Completed ? 1 : -1

  const aHas = !!a.DueDate
  const bHas = !!b.DueDate
  if (aHas !== bHas) return aHas ? -1 : 1

  if (aHas && bHas) {
    // ★ 只比较日期部分，忽略时分秒
    const aDay = startOfDay(a.DueDate!).getTime()
    const bDay = startOfDay(b.DueDate!).getTime()
    if (aDay !== bDay) return aDay - bDay
  }
  // 同一天：按优先级降序
  return b.Priority - a.Priority
}

/**
 * 今日待办排序
 * 规则：优先级降序 → DueDate 升序 → 无日期最后 → ID 升序兜底
 */
export function sortByTodayPriority(a: Todo, b: Todo): number {
  if (a.Completed !== b.Completed) return a.Completed ? 1 : -1

  const pa = a.Priority ?? 0
  const pb = b.Priority ?? 0
  if (pa !== pb) return pb - pa

  const aHas = !!a.DueDate
  const bHas = !!b.DueDate
  if (aHas !== bHas) return aHas ? -1 : 1

  if (aHas && bHas) {
    const aDay = startOfDay(a.DueDate!).getTime()
    const bDay = startOfDay(b.DueDate!).getTime()
    if (aDay !== bDay) return aDay - bDay
  }

  return a.ID - b.ID
}

/** 已完成任务排序：完成时间降序（最近完成靠前） */
export function sortByCompletedAt(a: Todo, b: Todo): number {
  const aTime = a.CompletedAt ? new Date(a.CompletedAt).getTime() : 0
  const bTime = b.CompletedAt ? new Date(b.CompletedAt).getTime() : 0
  return bTime - aTime
}

/** 已放弃任务排序：放弃时间降序（最近放弃靠前） */
export function sortByAbandonedAt(a: Todo, b: Todo): number {
  const aTime = a.AbandonedAt ? new Date(a.AbandonedAt).getTime() : 0
  const bTime = b.AbandonedAt ? new Date(b.AbandonedAt).getTime() : 0
  return bTime - aTime
}

/** 已处理任务排序（完成 + 放弃混合）：处理时间降序 */
export function sortByProcessedTime(a: Todo, b: Todo): number {
  return getProcessedTime(b) - getProcessedTime(a)
}

/** 收集箱排序：优先级降序 → 创建时间降序 */
export function sortByInbox(a: Todo, b: Todo): number {
  if (a.Priority !== b.Priority) return b.Priority - a.Priority
  return new Date(b.CreatedAt).getTime() - new Date(a.CreatedAt).getTime()
}

// ============ 复合排序 ============

/**
 * 混合列表排序（自动按状态分流）
 * - 未完成 → sortByDue
 * - 已完成 / 已放弃 → 按处理时间降序混排
 */
export function sortTodos(todos: Todo[]): Todo[] {
  return [...todos].sort((a, b) => {
    const aDone = a.Completed || a.Abandoned
    const bDone = b.Completed || b.Abandoned

    // 未完成永远在前
    if (aDone !== bDone) return aDone ? 1 : -1

    // 都已完成/已放弃：按处理时间降序混排
    if (aDone) return sortByProcessedTime(a, b)

    // 都未完成：按 DueDate 排序
    return sortByDue(a, b)
  })
}

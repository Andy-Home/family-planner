// ============ 重复类型常量 ============

export const REPEAT_TYPES = [
  { value: 'none', label: '不重复' },
  { value: 'daily', label: '每天' },
  { value: 'weekly', label: '每周' },
  { value: 'monthly', label: '每月' },
  { value: 'weekday', label: '工作日' },
  { value: 'custom', label: '自定义' },
] as const

// 供模板选择用的重复类型（不含"不重复"）
export const TEMPLATE_REPEAT_TYPES = REPEAT_TYPES.filter(t => t.value !== 'none')

// 一周的中文名
export const WEEK_DAYS = ['日', '一', '二', '三', '四', '五', '六']

// ============ 表单类型 ============

export interface RepeatForm {
  RepeatType: string
  RepeatInterval: number
  RepeatDaysOfWeek: string
  RepeatDaysOfMonth: string
}

export const emptyRepeatForm = (): RepeatForm => ({
  RepeatType: 'none',
  RepeatInterval: 1,
  RepeatDaysOfWeek: '',
  RepeatDaysOfMonth: '',
})

// ============ 渲染辅助 ============

/**
 * 根据 RepeatForm（前端表单）生成描述文本
 * 常用于重复选择器里实时预览
 */
export function describeRepeatForm(form: RepeatForm): string {
  const t = form.RepeatType
  if (t === 'none') return '不重复'
  if (t === 'daily') return '每天'
  if (t === 'weekday') return '每个工作日（周一至周五）'
  if (t === 'custom') return `每 ${form.RepeatInterval} 天`

  if (t === 'weekly') {
    const days = form.RepeatDaysOfWeek
      .split(',')
      .filter(Boolean)
      .map(Number)
    if (days.length === 0) return '请选择周几'
    return '每周 ' + days.map(d => '周' + WEEK_DAYS[d]).join('、')
  }

  if (t === 'monthly') {
    const days = form.RepeatDaysOfMonth
      .split(',')
      .filter(Boolean)
      .map(Number)
    if (days.length === 0) return '请选择日期'
    return '每月 ' + days.map(d => `${d}号`).join('、')
  }

  return ''
}

/**
 * 根据 TodoTemplate 生成描述文本
 * 常用于模板列表里展示规则
 */
export function getRepeatLabel(tpl: {
  RepeatType: string
  RepeatInterval: number
  RepeatDaysOfWeek: string
  RepeatDaysOfMonth: string
}): string {
  return describeRepeatForm({
    RepeatType: tpl.RepeatType,
    RepeatInterval: tpl.RepeatInterval,
    RepeatDaysOfWeek: tpl.RepeatDaysOfWeek || '',
    RepeatDaysOfMonth: tpl.RepeatDaysOfMonth || '',
  })
}

// ============ 校验 ============

/**
 * 校验重复表单是否合法
 * 返回 null 表示合法，否则返回错误信息
 */
export function validateRepeatForm(form: RepeatForm): string | null {
  if (form.RepeatType === 'weekly' && !form.RepeatDaysOfWeek) {
    return '请至少选择一周中的一天'
  }
  if (form.RepeatType === 'monthly' && !form.RepeatDaysOfMonth) {
    return '请至少选择一个月中的日期'
  }
  if (form.RepeatType === 'custom' && form.RepeatInterval < 1) {
    return '自定义间隔必须大于 0'
  }
  return null
}
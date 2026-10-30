import { describe, it, expect } from 'vitest'
import { describeRepeatForm, validateRepeatForm, emptyRepeatForm } from '@/utils/repeat'

describe('describeRepeatForm', () => {
  it('简单重复类型返回固定文案', () => {
    expect(describeRepeatForm({ ...emptyRepeatForm(), RepeatType: 'none' })).toBe('不重复')
    expect(describeRepeatForm({ ...emptyRepeatForm(), RepeatType: 'daily' })).toBe('每天')
    expect(describeRepeatForm({ ...emptyRepeatForm(), RepeatType: 'weekday' })).toBe(
      '每个工作日（周一至周五）',
    )
    expect(
      describeRepeatForm({ ...emptyRepeatForm(), RepeatType: 'custom', RepeatInterval: 3 }),
    ).toBe('每 3 天')
  })

  it('每周：未选日期时提示，已选则生成中文列表', () => {
    expect(describeRepeatForm({ ...emptyRepeatForm(), RepeatType: 'weekly' })).toBe('请选择周几')
    const form = { ...emptyRepeatForm(), RepeatType: 'weekly', RepeatDaysOfWeek: '1,3,5' }
    expect(describeRepeatForm(form)).toBe('每周 周一、周三、周五')
  })

  it('每月：未选日期时提示，已选则生成"X号"列表', () => {
    expect(describeRepeatForm({ ...emptyRepeatForm(), RepeatType: 'monthly' })).toBe('请选择日期')
    const form = { ...emptyRepeatForm(), RepeatType: 'monthly', RepeatDaysOfMonth: '1,15' }
    expect(describeRepeatForm(form)).toBe('每月 1号、15号')
  })
})

describe('validateRepeatForm', () => {
  it('合法表单返回 null', () => {
    expect(validateRepeatForm(emptyRepeatForm())).toBeNull()
    expect(
      validateRepeatForm({ ...emptyRepeatForm(), RepeatType: 'weekly', RepeatDaysOfWeek: '1' }),
    ).toBeNull()
  })

  it('不合法表单返回对应业务错误信息', () => {
    expect(
      validateRepeatForm({ ...emptyRepeatForm(), RepeatType: 'weekly', RepeatDaysOfWeek: '' }),
    ).toBe('请至少选择一周中的一天')
    expect(
      validateRepeatForm({ ...emptyRepeatForm(), RepeatType: 'monthly', RepeatDaysOfMonth: '' }),
    ).toBe('请至少选择一个月中的日期')
    expect(
      validateRepeatForm({ ...emptyRepeatForm(), RepeatType: 'custom', RepeatInterval: 0 }),
    ).toBe('自定义间隔必须大于 0')
  })
})

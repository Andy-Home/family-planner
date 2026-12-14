/**
 * 统一日期格式化工具
 * 所有日期参数支持：Date | string（ISO）| number（时间戳）
 */

type DateInput = Date | string | number

// ============ 内部辅助 ============

function toDate(input: DateInput): Date {
  if (input instanceof Date) return input
  return new Date(input)
}

function pad(n: number): string {
  return String(n).padStart(2, '0')
}

// ============ 基础格式化 ============

/** YYYY-MM-DD */
export function formatDateOnly(input: DateInput): string {
  const d = toDate(input)
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}`
}

/** HH:mm */
export function formatTime(input: DateInput): string {
  const d = toDate(input)
  return `${pad(d.getHours())}:${pad(d.getMinutes())}`
}

/** HH:mm:ss */
export function formatTimeFull(input: DateInput): string {
  const d = toDate(input)
  return `${pad(d.getHours())}:${pad(d.getMinutes())}:${pad(d.getSeconds())}`
}

/** YYYY-MM-DD HH:mm */
export function formatDateTime(input: DateInput): string {
  const d = toDate(input)
  return `${formatDateOnly(d)} ${formatTime(d)}`
}

/** YYYY-MM-DD HH:mm:ss */
export function formatDateTimeFull(input: DateInput): string {
  const d = toDate(input)
  return `${formatDateOnly(d)} ${formatTimeFull(d)}`
}

// ============ 中文格式化 ============

/** 10月15日 */
export function formatMonthDay(input: DateInput): string {
  const d = toDate(input)
  return `${d.getMonth() + 1}月${d.getDate()}日`
}

/** 2026年10月15日 */
export function formatChineseDate(input: DateInput): string {
  const d = toDate(input)
  return `${d.getFullYear()}年${d.getMonth() + 1}月${d.getDate()}日`
}

/** 2026年10月15日 周三 */
export function formatFullDate(input: DateInput): string {
  const d = toDate(input)
  return `${formatChineseDate(d)} ${getWeekdayName(d)}`
}

/** 2026/10/15 14:30 */
export function formatShortDateTime(input: DateInput): string {
  const d = toDate(input)
  return `${d.getFullYear()}/${pad(d.getMonth() + 1)}/${pad(d.getDate())} ${formatTime(d)}`
}

// ============ 星期 ============

const WEEKDAY_NAMES = ['周日', '周一', '周二', '周三', '周四', '周五', '周六']

export function getWeekdayName(input: DateInput): string {
  return WEEKDAY_NAMES[toDate(input).getDay()]
}

/** 数字 0-6 */
export function getWeekdayIndex(input: DateInput): number {
  return toDate(input).getDay()
}

// ============ 相对日期 ============

/**
 * 相对日期描述
 * - 今天 / 明天 / 昨天
 * - N天后 / N天前（1 < N ≤ 7）
 * - 其他：M/D 或 YYYY-MM-DD（跨年时）
 */
export function formatRelativeDate(input: DateInput): string {
  const d = toDate(input)
  const today = startOfDay(new Date())
  const target = startOfDay(d)
  const diffDays = Math.round((target.getTime() - today.getTime()) / (1000 * 60 * 60 * 24))

  if (diffDays === 0) return '今天'
  if (diffDays === 1) return '明天'
  if (diffDays === -1) return '昨天'
  if (diffDays > 1 && diffDays <= 7) return `${diffDays}天后`
  if (diffDays < -1 && diffDays >= -7) return `${-diffDays}天前`

  // 跨年时带年份
  if (d.getFullYear() !== today.getFullYear()) {
    return formatDateOnly(d)
  }
  return `${d.getMonth() + 1}/${d.getDate()}`
}

/**
 * 完整相对时间描述
 * - 今天 14:30
 * - 明天 09:00
 * - 昨天 18:00
 * - 3天后
 * - 10/15 14:30
 * - 2025/12/31 14:30
 */
export function formatRelativeDateTime(input: DateInput): string {
  const d = toDate(input)
  const today = startOfDay(new Date())
  const target = startOfDay(d)
  const diffDays = Math.round((target.getTime() - today.getTime()) / (1000 * 60 * 60 * 24))
  const time = formatTime(d)

  if (diffDays === 0) return `今天 ${time}`
  if (diffDays === 1) return `明天 ${time}`
  if (diffDays === -1) return `昨天 ${time}`
  if (diffDays > 1 && diffDays <= 7) return `${diffDays}天后 ${time}`
  if (diffDays < -1 && diffDays >= -7) return `${-diffDays}天前 ${time}`

  if (d.getFullYear() !== today.getFullYear()) {
    return formatDateTime(d)
  }
  return `${d.getMonth() + 1}/${d.getDate()} ${time}`
}

/**
 * 智能时间显示（用于已完成/已放弃的时间戳）
 * - 今天：14:30
 * - 昨天：昨天 14:30
 * - 更早：10/15 14:30
 * - 跨年：2025/12/31 14:30
 */
export function formatSmartTime(input: DateInput): string {
  const d = toDate(input)
  const today = startOfDay(new Date())
  const target = startOfDay(d)
  const diffDays = Math.round((target.getTime() - today.getTime()) / (1000 * 60 * 60 * 24))
  const time = formatTime(d)

  if (diffDays === 0) return time
  if (diffDays === -1) return `昨天 ${time}`

  if (d.getFullYear() !== today.getFullYear()) {
    return formatDateTime(d)
  }
  return `${d.getMonth() + 1}/${d.getDate()} ${time}`
}

// ============ 日期计算 ============

/** 当天 00:00:00 */
export function startOfDay(input: DateInput): Date {
  const d = new Date(input)
  d.setHours(0, 0, 0, 0)
  return d
}

/** 当天 23:59:59.999 */
export function endOfDay(input: DateInput): Date {
  const d = new Date(input)
  d.setHours(23, 59, 59, 999)
  return d
}

/** 加 N 天 */
export function addDays(input: DateInput, days: number): Date {
  const d = new Date(input)
  d.setDate(d.getDate() + days)
  return d
}

/** 两个日期相差的天数（按自然日计算，正数表示 b 晚于 a） */
export function diffDays(a: DateInput, b: DateInput): number {
  const da = startOfDay(a).getTime()
  const db = startOfDay(b).getTime()
  return Math.round((db - da) / (1000 * 60 * 60 * 24))
}

// ============ 判断 ============

/** 是否是今天 */
export function isToday(input: DateInput): boolean {
  return startOfDay(input).getTime() === startOfDay(new Date()).getTime()
}

/** 是否是昨天 */
export function isYesterday(input: DateInput): boolean {
  return startOfDay(input).getTime() === startOfDay(addDays(new Date(), -1)).getTime()
}

/** 是否是明天 */
export function isTomorrow(input: DateInput): boolean {
  return startOfDay(input).getTime() === startOfDay(addDays(new Date(), 1)).getTime()
}

/** 是否已过期（早于今天 00:00） */
export function isOverdue(input: DateInput | null | undefined): boolean {
  if (!input) return false
  return startOfDay(input).getTime() < startOfDay(new Date()).getTime()
}

/** 逾期天数（未逾期返回 0） */
export function getOverdueDays(input: DateInput | null | undefined): number {
  if (!input) return 0
  const diff = diffDays(input, new Date()) // 今天 - 目标日期
  return diff > 0 ? diff : 0
}

// ============ 时间戳转换 ============

/** 转 ISO 字符串 */
export function toISOString(input: DateInput): string {
  return toDate(input).toISOString()
}

/** 转 date 输入框需要的 YYYY-MM-DD */
export function toDateInput(input: DateInput): string {
  return formatDateOnly(input)
}

/** 转 datetime-local 输入框需要的 YYYY-MM-DDTHH:mm */
export function toDateTimeInput(input: DateInput): string {
  const d = toDate(input)
  return `${formatDateOnly(d)}T${formatTime(d)}`
}

/**
 * 从 date 输入框字符串（YYYY-MM-DD）转 ISO（用中午 12 点避免时区跨日）
 */
export function fromDateInput(dateStr: string): string {
  if (!dateStr) return ''
  return new Date(dateStr + 'T12:00:00').toISOString()
}

/**
 * 转本地日期字符串 YYYY-MM-DD（用于提交给后端）
 * 不要用 toISOString()，会因时区跨日
 */
export function toLocalDateString(input: Date | string | number): string {
  const d = new Date(input)
  const y = d.getFullYear()
  const m = String(d.getMonth() + 1).padStart(2, '0')
  const day = String(d.getDate()).padStart(2, '0')
  return `${y}-${m}-${day}`
}

/**
 * 本地时间 → RFC3339 带时区
 * 示例：2026-12-10T12:00:00+08:00
 */
export function toIsoWithTimezone(input: DateInput): string {
  const d = toDate(input)

  const offset = -d.getTimezoneOffset()
  const sign = offset >= 0 ? '+' : '-'
  const absOffset = Math.abs(offset)

  const offsetHours = pad(Math.floor(absOffset / 60))
  const offsetMinutes = pad(absOffset % 60)

  return `${formatDateOnly(d)}T${formatTimeFull(d)}${sign}${offsetHours}:${offsetMinutes}`
}

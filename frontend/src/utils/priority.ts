// 艾森豪威尔矩阵四象限
export interface PriorityInfo {
  value: number
  name: string
  shortName: string
  color: string
  bgClass: string
  textClass: string
  borderClass: string
}

export const PRIORITIES: PriorityInfo[] = [
  {
    value: 0,
    name: '不重要不紧急',
    shortName: '低',
    color: '#3b82f6',
    bgClass: 'bg-blue-50',
    textClass: 'text-blue-600',
    borderClass: 'border-blue-200',
  },
  {
    value: 1,
    name: '紧急不重要',
    shortName: '急',
    color: '#f59e0b',
    bgClass: 'bg-orange-50',
    textClass: 'text-orange-600',
    borderClass: 'border-orange-200',
  },
  {
    value: 2,
    name: '重要不紧急',
    shortName: '重',
    color: '#7c3aed',
    bgClass: 'bg-purple-50',
    textClass: 'text-purple-600',
    borderClass: 'border-purple-200',
  },
  {
    value: 3,
    name: '重要且紧急',
    shortName: '火',
    color: '#ef4444',
    bgClass: 'bg-red-50',
    textClass: 'text-red-600',
    borderClass: 'border-red-200',
  },
]

export function getPriorityInfo(value: number): PriorityInfo {
  return PRIORITIES.find(p => p.value === value) || PRIORITIES[1]
}

export const REPEAT_TYPES = [
  { value: 'daily', label: '每天' },
  { value: 'weekly', label: '每周' },
  { value: 'monthly', label: '每月' },
  { value: 'weekday', label: '工作日' },
  { value: 'custom', label: '自定义' },
]

export function getRepeatLabel(type: string, interval?: number): string {
  if (type === 'custom') return `每 ${interval || 1} 天`
  const t = REPEAT_TYPES.find(r => r.value === type)
  return t ? t.label : ''
}
import { describe, it, expect } from 'vitest'
import {
  getTransactionTypeLabel,
  getTransactionTypeColor,
  getTransactionTypeIcon,
  isDeleted,
} from '@/utils/transaction'

describe('交易类型展示', () => {
  it('getTransactionTypeLabel 已知类型翻译为中文', () => {
    expect(getTransactionTypeLabel('add')).toBe('购买')
    expect(getTransactionTypeLabel('gift')).toBe('赠送')
    expect(getTransactionTypeLabel('consume')).toBe('消耗')
  })

  it('getTransactionTypeLabel 未知类型原样返回，便于排查', () => {
    expect(getTransactionTypeLabel('unknown')).toBe('unknown')
  })

  it('getTransactionTypeColor 按类型返回对应色系', () => {
    expect(getTransactionTypeColor('add')).toContain('green')
    //未知类型用中性色
    expect(getTransactionTypeColor('unknown')).toContain('gray')
  })

  it('getTransactionTypeIcon 按类型返回 emoji', () => {
    expect(getTransactionTypeIcon('add')).toBe('💰')
    //未知类型用通用图标
    expect(getTransactionTypeIcon('unknown')).toBe('📋')
  })
})

describe('isDeleted', () => {
  it('软删除标记为空/null 时不算删除', () => {
    expect(isDeleted(null)).toBe(false)
    expect(isDeleted(undefined as any)).toBe(false)
    expect(isDeleted('')).toBe(false)
  })

  it('有删除时间戳视为已删除', () => {
    expect(isDeleted('2026-01-01T00:00:00')).toBe(true)
  })
})
